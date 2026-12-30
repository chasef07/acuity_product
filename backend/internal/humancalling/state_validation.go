package humancalling

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/jackc/pgx/v5"
)

const (
	callingStateFullReadInterval = time.Minute
	callingStateChangeScanLimit  = 100
)

type callingStateInputs struct {
	snapshot     string
	accessDigest string
	leased       bool
	sessionID    string
	owner        bool
	available    bool
}

func (inputs callingStateInputs) sameExceptSnapshot(other callingStateInputs) bool {
	inputs.snapshot = other.snapshot
	return inputs == other
}

type callingStateValidation struct {
	etag   string
	inputs callingStateInputs
	readAt time.Time
}

type callingStateActor struct{ subject, email string }

type callingStateValidations struct {
	mutex   sync.Mutex
	byActor map[callingStateActor]callingStateValidation
}

func (validations *callingStateValidations) load(
	identity access.Identity, etag string, now time.Time,
) (callingStateValidation, bool) {
	validations.mutex.Lock()
	defer validations.mutex.Unlock()
	validation, found := validations.byActor[callingStateActor{identity.Subject, identity.Email}]
	if !found || validation.etag != etag || validation.expired(now) {
		return callingStateValidation{}, false
	}
	return validation, true
}

func (validations *callingStateValidations) store(
	identity access.Identity, validation callingStateValidation,
) {
	validations.mutex.Lock()
	defer validations.mutex.Unlock()
	if validations.byActor == nil {
		validations.byActor = map[callingStateActor]callingStateValidation{}
	}
	for actor, existing := range validations.byActor {
		if existing.expired(validation.readAt) {
			delete(validations.byActor, actor)
		}
	}
	validations.byActor[callingStateActor{identity.Subject, identity.Email}] = validation
}

func (validation callingStateValidation) expired(now time.Time) bool {
	return now.Sub(validation.readAt) >= callingStateFullReadInterval
}

func (m *Module) probeCallingState(
	ctx context.Context,
	identity access.Identity,
	previous callingStateInputs,
	now time.Time,
) (callingStateInputs, bool, error) {
	subject, email := access.OperationalAccessDigestArguments(identity)
	current, _, callsChanged, err := scanCallingStateInputs(m.database.QueryRow(
		ctx, callingStateInputsQuery(callsChangedSinceSnapshot),
		subject, email, now, previous.snapshot, callingStateChangeScanLimit,
	))
	if err != nil {
		return callingStateInputs{}, false, err
	}
	return current, !callsChanged && current.sameExceptSnapshot(previous), nil
}

var callsChangedSinceSnapshot = `(
		SELECT count(*) = $5 OR COALESCE(bool_or(
			NOT pg_visible_in_snapshot(recent.changed_xid, $4::text::pg_snapshot)
			AND (
				recent.practice_id IN (` + operationalPracticesQuery + `)
				OR EXISTS (
					SELECT 1 FROM human_calling_call_legs leg
					WHERE leg.call_id = recent.id AND leg.staff_subject = $1
				)
			)
		), false)
		FROM (
			SELECT call.id, call.practice_id, call.changed_xid
			FROM human_calling_calls call
			WHERE call.changed_xid >= pg_snapshot_xmin($4::text::pg_snapshot)
			ORDER BY call.changed_xid DESC
			LIMIT $5
		) recent
	)`

func callingStateInputsQuery(callsChanged string) string {
	return `
		SELECT pg_current_snapshot()::text, ` + access.OperationalAccessDigest + `,
			lease.user_subject IS NOT NULL,
			COALESCE(lease.session_id, ''),
			lease.lease_expires_at,
			COALESCE(lease.lease_expires_at > $3, false),
			COALESCE(lease.desired_available AND lease.registered
				AND lease.microphone_ready AND lease.audio_ready
				AND lease.session_healthy AND lease.lease_expires_at > $3, false),
			` + callsChanged + `
		FROM (VALUES (true)) actor (present)
		LEFT JOIN human_calling_softphone_leases lease ON lease.user_subject = $1
	`
}

func scanCallingStateInputs(row pgx.Row) (callingStateInputs, time.Time, bool, error) {
	var inputs callingStateInputs
	var leaseExpiresAt *time.Time
	var callsChanged bool
	if err := row.Scan(
		&inputs.snapshot, &inputs.accessDigest, &inputs.leased, &inputs.sessionID,
		&leaseExpiresAt, &inputs.owner, &inputs.available, &callsChanged,
	); err != nil {
		return callingStateInputs{}, time.Time{}, false, fmt.Errorf("read Calling state inputs: %w", err)
	}
	if leaseExpiresAt == nil {
		return inputs, time.Time{}, callsChanged, nil
	}
	return inputs, *leaseExpiresAt, callsChanged, nil
}
