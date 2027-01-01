package humancalling_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
)

type callingStateObservation struct {
	name  string
	state humancalling.CallingState
	body  string
}

func observeCallingState(
	t *testing.T,
	calling *humancalling.Module,
	identity access.Identity,
	name string,
	previous *callingStateObservation,
) callingStateObservation {
	t.Helper()
	ctx := context.Background()
	var conditionallyNotModified bool
	if previous != nil {
		var err error
		_, conditionallyNotModified, err = calling.ReadCallingStateConditionally(ctx, identity, previous.state.ETag)
		if err != nil {
			t.Fatalf("%s: conditional Calling state: %v", name, err)
		}
	}
	state, notModified, err := calling.ReadCallingStateConditionally(ctx, identity, "")
	if err != nil || notModified {
		t.Fatalf("%s: full Calling state notModified=%t err=%v", name, notModified, err)
	}
	stable := state
	stable.ETag = ""
	stable.Softphone.LeaseExpiresAt = time.Time{}
	body, err := json.Marshal(stable)
	if err != nil {
		t.Fatal(err)
	}
	current := callingStateObservation{name: name, state: state, body: string(body)}
	if previous == nil {
		return current
	}
	unchanged := current.body == previous.body
	if conditionallyNotModified != unchanged || (current.state.ETag == previous.state.ETag) != unchanged {
		t.Errorf("%s: body unchanged=%t, notModified=%t, ETag unchanged=%t",
			name, unchanged, conditionallyNotModified, current.state.ETag == previous.state.ETag)
	}
	return current
}

func assertETagsMatchExactlyWhenBodiesMatch(t *testing.T, observations []callingStateObservation) {
	t.Helper()
	for index, first := range observations {
		for _, second := range observations[index+1:] {
			sameBody := first.body == second.body
			sameETag := first.state.ETag == second.state.ETag
			if sameBody != sameETag {
				t.Errorf("%s vs %s: same body=%t, same ETag=%t",
					first.name, second.name, sameBody, sameETag)
			}
		}
	}
}

func TestCallingStateWithoutLeaseOmitsStaffCalls(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	now := time.Date(2026, 10, 22, 16, 30, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	accessModule := access.New(db.As(testdb.Portal), clock)
	authorization, identities := provisionConcurrentStaff(t, db.Owner, accessModule, now, "no-lease", 1)
	staff := identities[0]
	calling := humancalling.New(db.As(testdb.Portal), accessModule, nil, humancalling.Config{}, clock)
	if _, err := db.Owner.Exec(ctx, `
		WITH call AS (
			INSERT INTO human_calling_calls (
				practice_id, location_id, direction, entry_point, created_at, updated_at
			) VALUES ($1, $2, 'INBOUND', 'STANDALONE', $3, $3)
			RETURNING id
		)
		INSERT INTO human_calling_call_legs (
			call_id, role, sequence, staff_subject, state,
			answered_at, bridge_pending_at, bridged_at, created_at, updated_at
		)
		SELECT call.id, leg.role, leg.sequence, leg.staff_subject, 'BRIDGED', $3, $3, $3, $3, $3
		FROM call
		CROSS JOIN (VALUES ('CALLER', 1, NULL), ('STAFF', 2, $4)) leg (role, sequence, staff_subject)
	`, authorization.Practice.ID, authorization.Locations[0].ID, now, staff.Subject); err != nil {
		t.Fatal(err)
	}

	unleased, _, err := calling.ReadCallingStateConditionally(ctx, staff, "")
	if err != nil {
		t.Fatal(err)
	}
	if unleased.Softphone != (humancalling.SoftphoneState{}) || unleased.Bridged != nil {
		t.Fatalf("Calling state without a lease exposed Staff Calls: softphone=%+v bridged=%+v",
			unleased.Softphone, unleased.Bridged)
	}
	if _, err := calling.AcquireSoftphone(ctx, staff, "no-lease-session", false); err != nil {
		t.Fatal(err)
	}
	leased, _, err := calling.ReadCallingStateConditionally(ctx, staff, unleased.ETag)
	if err != nil {
		t.Fatal(err)
	}
	if leased.Bridged == nil || leased.Softphone.ActiveCallID != leased.Bridged.CallID {
		t.Fatalf("leased Calling state: softphone=%+v bridged=%+v", leased.Softphone, leased.Bridged)
	}
}
