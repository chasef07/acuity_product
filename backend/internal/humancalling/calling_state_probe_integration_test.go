package humancalling_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type databaseWork struct {
	queries      int
	roundTrips   int
	transactions int
	statements   []tracedStatement
}

func (work *databaseWork) TraceQueryStart(
	ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData,
) context.Context {
	work.roundTrips++
	switch command, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(data.SQL)), " "); command {
	case "begin":
		work.transactions++
	case "rollback", "commit":
	default:
		work.queries++
		work.statements = append(work.statements, tracedStatement{sql: data.SQL, args: data.Args})
	}
	return ctx
}

func (*databaseWork) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (work *databaseWork) TraceBatchStart(
	ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData,
) context.Context {
	work.roundTrips++
	return ctx
}

func (work *databaseWork) TraceBatchQuery(_ context.Context, _ *pgx.Conn, data pgx.TraceBatchQueryData) {
	work.queries++
	work.statements = append(work.statements, tracedStatement{sql: data.SQL, args: data.Args})
}

func (*databaseWork) TraceBatchEnd(context.Context, *pgx.Conn, pgx.TraceBatchEndData) {}

type probeFixture struct {
	t             *testing.T
	owner         *pgxpool.Pool
	portal        *pgxpool.Pool
	work          *databaseWork
	calling       *humancalling.Module
	uncached      func() *humancalling.Module
	authorization access.Authorization
	staff, other  access.Identity
	now           time.Time
	voicemailID   string
}

func newProbeFixture(t *testing.T) *probeFixture {
	t.Helper()
	ctx := context.Background()
	db := testdb.Open(t)
	fixture := &probeFixture{
		t: t, owner: db.Owner, work: &databaseWork{},
		now: time.Date(2026, 12, 21, 16, 0, 0, 0, time.UTC),
	}
	clock := func() time.Time { return fixture.now }
	authorization, identities := provisionConcurrentStaff(
		t, db.Owner, access.New(db.As(testdb.Portal), clock), fixture.now, "probe", 2,
	)
	fixture.authorization, fixture.staff, fixture.other = authorization, identities[0], identities[1]
	config := db.As(testdb.Portal).Config()
	config.MaxConns = 1
	config.ConnConfig.Tracer = fixture.work
	portal, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(portal.Close)
	fixture.portal = portal
	newModule := func(pool *pgxpool.Pool) *humancalling.Module {
		return humancalling.New(pool, access.New(pool, clock), nil, humancalling.Config{
			HandoffTokenKey: []byte("synthetic-probe-key"),
		}, clock)
	}
	fixture.calling = newModule(portal)
	fixture.uncached = func() *humancalling.Module { return newModule(db.As(testdb.Portal)) }
	fixture.exec(`
		INSERT INTO human_calling_softphone_leases (
			user_subject, session_id, lease_expires_at, readiness_updated_at,
			desired_available, registered, microphone_ready, audio_ready, session_healthy
		) VALUES ($1, 'probe-session', $2, $3, true, true, true, true, true)
	`, fixture.staff.Subject, fixture.now.Add(time.Hour), fixture.now)
	fixture.voicemailID = fixture.insertCall(authorization.Practice.ID, authorization.Locations[0].ID, "VOICEMAIL")
	return fixture
}

func (fixture *probeFixture) exec(sql string, arguments ...any) {
	fixture.t.Helper()
	if _, err := fixture.owner.Exec(context.Background(), sql, arguments...); err != nil {
		fixture.t.Fatal(err)
	}
}

func (fixture *probeFixture) queryID(sql string, arguments ...any) string {
	fixture.t.Helper()
	var id string
	if err := fixture.owner.QueryRow(context.Background(), sql, arguments...).Scan(&id); err != nil {
		fixture.t.Fatal(err)
	}
	return id
}

func (fixture *probeFixture) insertCall(practiceID, locationID, outcome string) string {
	fixture.t.Helper()
	return fixture.queryID(`
		WITH call AS (
			INSERT INTO human_calling_calls (
				practice_id, location_id, direction, entry_point,
				terminal_outcome, ended_at, created_at, updated_at
			) VALUES ($1, $2, 'INBOUND', 'STANDALONE', NULLIF($3, ''),
				CASE WHEN $3 <> '' THEN $4::timestamptz END, $4, $4)
			RETURNING id
		), leg AS (
			INSERT INTO human_calling_call_legs (
				call_id, role, sequence, state, ended_at, created_at, updated_at
			)
			SELECT id, 'CALLER', 1, 'ENDED', $4, $4, $4 FROM call
		)
		SELECT id::text FROM call
	`, practiceID, locationID, outcome, fixture.now)
}

func (fixture *probeFixture) insertStaffLeg(callID, state string) {
	fixture.t.Helper()
	fixture.exec(`
		INSERT INTO human_calling_call_legs (
			call_id, role, sequence, staff_subject, state,
			answered_at, bridge_pending_at, bridged_at, created_at, updated_at
		) VALUES ($1, 'STAFF', 2, $2, $3,
			CASE WHEN $3 = 'BRIDGED' THEN $4::timestamptz END,
			CASE WHEN $3 = 'BRIDGED' THEN $4::timestamptz END,
			CASE WHEN $3 = 'BRIDGED' THEN $4::timestamptz END, $4, $4)
	`, callID, fixture.staff.Subject, state, fixture.now)
}

func (fixture *probeFixture) insertPractice(name string) (practiceID, locationID string) {
	fixture.t.Helper()
	practiceID = fixture.queryID(`
		INSERT INTO access_practices (provisioning_key, name) VALUES ($1, $1) RETURNING id::text
	`, name)
	locationID = fixture.queryID(`
		INSERT INTO access_locations (practice_id, provisioning_key, name)
		VALUES ($1, 'main', 'Main') RETURNING id::text
	`, practiceID)
	return practiceID, locationID
}

func (fixture *probeFixture) poll(etag string) (humancalling.CallingState, bool, databaseWork) {
	fixture.t.Helper()
	*fixture.work = databaseWork{}
	state, notModified, err := fixture.calling.ReadCallingStateConditionally(
		context.Background(), fixture.staff, etag,
	)
	if err != nil {
		fixture.t.Fatal(err)
	}
	return state, notModified, *fixture.work
}

func (fixture *probeFixture) currentETag() string {
	fixture.t.Helper()
	state, _, err := fixture.uncached().ReadCallingStateConditionally(
		context.Background(), fixture.staff, "",
	)
	if err != nil {
		fixture.t.Fatal(err)
	}
	return state.ETag
}

func (fixture *probeFixture) warm() string {
	fixture.t.Helper()
	state, _, _ := fixture.poll("")
	if _, notModified, work := fixture.poll(state.ETag); !notModified || work.queries != 1 {
		fixture.t.Fatalf("warm poll: notModified=%t queries=%d, want one query", notModified, work.queries)
	}
	return state.ETag
}

func TestUnchangedCallingStatePollRunsOneQuery(t *testing.T) {
	fixture := newProbeFixture(t)
	first, _, full := fixture.poll("")
	if first.Voicemail == nil || !first.Softphone.Available {
		t.Fatalf("fixture state = %+v, want an available softphone and a voicemail", first)
	}
	if full.queries != 9 || full.roundTrips != 3 || full.transactions != 1 {
		t.Fatalf("full read = %+v, want 9 queries in 3 round trips", full)
	}
	for range 5 {
		fixture.now = fixture.now.Add(4 * time.Second)
		fixture.exec(`
			UPDATE human_calling_softphone_leases SET
				lease_expires_at = $2, readiness_updated_at = $3, version = version + 1
			WHERE user_subject = $1
		`, fixture.staff.Subject, fixture.now.Add(time.Hour), fixture.now)
		_, notModified, work := fixture.poll(first.ETag)
		if !notModified || work.queries != 1 || work.roundTrips != 1 || work.transactions != 0 {
			t.Fatalf("unchanged poll: notModified=%t work=%+v, want one query, one round trip, no transaction",
				notModified, work)
		}
	}

	fixture.exec(`UPDATE human_calling_calls SET disposition_at = $2 WHERE id = $1`, fixture.voicemailID, fixture.now)
	changed, notModified, work := fixture.poll(first.ETag)
	if notModified || changed.Voicemail != nil || work.queries != 10 || work.roundTrips != 4 {
		t.Fatalf("changed poll: notModified=%t voicemail=%v work=%+v, want the probe and the full read",
			notModified, changed.Voicemail, work)
	}
}

func TestCallingStateProbeReportsEveryChangeOnTheNextPoll(t *testing.T) {
	fixture := newProbeFixture(t)
	practice, location := fixture.authorization.Practice.ID, fixture.authorization.Locations[0].ID
	membershipID := fixture.queryID(`
		SELECT id::text FROM access_memberships WHERE user_subject = $1
	`, fixture.staff.Subject)
	hiddenLocation := fixture.queryID(`
		INSERT INTO access_locations (practice_id, provisioning_key, name)
		VALUES ($1, 'second', 'Second') RETURNING id::text
	`, practice)
	otherPractice, otherLocation := fixture.insertPractice("another practice")
	idleCall := fixture.insertCall(practice, location, "")
	ringingCall := fixture.insertCall(practice, location, "")
	fixture.insertStaffLeg(ringingCall, "RINGING")
	var commandID, outsideCall string

	for _, step := range []struct {
		name     string
		change   func()
		occupied bool
	}{
		{name: "voicemail Call version", change: func() {
			fixture.exec(`UPDATE human_calling_calls SET updated_at = updated_at WHERE id = $1`, fixture.voicemailID)
		}},
		{name: "voicemail greeting command added", change: func() {
			commandID = fixture.queryID(`
				INSERT INTO human_calling_provider_commands (call_id, action, target_id, state)
				VALUES ($1, 'SPEAK_VOICEMAIL', 'synthetic', 'PENDING') RETURNING id::text
			`, idleCall)
			fixture.exec(`UPDATE human_calling_calls SET updated_at = $2 WHERE id = $1`,
				idleCall, fixture.now.Add(time.Minute))
		}},
		{name: "voicemail command failed", change: func() {
			fixture.exec(`UPDATE human_calling_provider_commands SET state = 'FAILED' WHERE id = $1`, commandID)
		}},
		{name: "new voicemail Call", change: func() {
			fixture.now = fixture.now.Add(time.Second)
			fixture.insertCall(practice, hiddenLocation, "VOICEMAIL")
		}},
		{name: "voicemail dispositioned", change: func() {
			fixture.exec(`UPDATE human_calling_calls SET disposition_at = $1 WHERE location_id = $2`,
				fixture.now, hiddenLocation)
		}},
		{name: "Location renamed", change: func() {
			fixture.exec(`UPDATE access_locations SET name = 'Renamed' WHERE id = $1`, location)
		}},
		{name: "role changed to Admin", change: func() {
			fixture.exec(`UPDATE access_memberships SET role = 'ADMIN' WHERE id = $1`, membershipID)
		}},
		{name: "role changed back to Staff", change: func() {
			fixture.exec(`UPDATE access_memberships SET role = 'STAFF' WHERE id = $1`, membershipID)
		}},
		{name: "Location scope selected without Locations", change: func() {
			fixture.exec(`UPDATE access_memberships SET location_scope = 'SELECTED' WHERE id = $1`, membershipID)
		}},
		{name: "Location granted", change: func() {
			fixture.exec(`
				INSERT INTO access_membership_locations (membership_id, practice_id, location_id)
				VALUES ($1, $2, $3)
			`, membershipID, practice, location)
		}},
		{name: "Location revoked", change: func() {
			fixture.exec(`DELETE FROM access_membership_locations WHERE membership_id = $1`, membershipID)
		}},
		{name: "Location scope restored", change: func() {
			fixture.exec(`UPDATE access_memberships SET location_scope = 'ALL' WHERE id = $1`, membershipID)
		}},
		{name: "Platform Operator granted", change: func() {
			fixture.exec(`
				INSERT INTO access_platform_operators (email, user_subject) VALUES ($1, $2)
			`, fixture.staff.Email, fixture.staff.Subject)
		}},
		{name: "Practice order changed", change: func() {
			fixture.exec(`UPDATE access_practices SET name = 'zzz practice' WHERE id = $1`, otherPractice)
		}},
		{name: "voicemail in a newly visible Practice", change: func() {
			fixture.now = fixture.now.Add(time.Second)
			fixture.insertCall(otherPractice, otherLocation, "VOICEMAIL")
		}},
		{name: "Platform Operator removed", change: func() {
			fixture.exec(`DELETE FROM access_platform_operators WHERE user_subject = $1`, fixture.staff.Subject)
		}},
		{name: "microphone lost", change: func() {
			fixture.exec(`UPDATE human_calling_softphone_leases SET microphone_ready = false WHERE user_subject = $1`,
				fixture.staff.Subject)
		}},
		{name: "microphone restored", change: func() {
			fixture.exec(`UPDATE human_calling_softphone_leases SET microphone_ready = true WHERE user_subject = $1`,
				fixture.staff.Subject)
		}},
		{name: "softphone taken over", change: func() {
			fixture.exec(`UPDATE human_calling_softphone_leases SET session_id = 'second' WHERE user_subject = $1`,
				fixture.staff.Subject)
		}},
		{name: "lease expired", change: func() {
			fixture.exec(`UPDATE human_calling_softphone_leases SET lease_expires_at = $2 WHERE user_subject = $1`,
				fixture.staff.Subject, fixture.now)
		}},
		{name: "lease renewed", change: func() {
			fixture.exec(`UPDATE human_calling_softphone_leases SET lease_expires_at = $2 WHERE user_subject = $1`,
				fixture.staff.Subject, fixture.now.Add(time.Hour))
		}},
		{name: "occupied by a Call outside the staff member's Practices", change: func() {
			outsideCall = fixture.insertCall(otherPractice, otherLocation, "")
			fixture.insertStaffLeg(outsideCall, "ANSWERED")
		}},
		{name: "outside Call ended", occupied: true, change: func() {
			fixture.exec(`
				UPDATE human_calling_call_legs SET state = 'ENDED', ended_at = $2
				WHERE call_id = $1 AND role = 'STAFF'
			`, outsideCall, fixture.now)
		}},
		{name: "offer rings", change: func() {
			fixture.exec(`
				INSERT INTO human_calling_provider_commands (call_id, action, state, sent_at)
				VALUES ($1, 'START_RING_WINDOW', 'SENT', $2)
			`, ringingCall, fixture.now)
		}},
	} {
		t.Run(step.name, func(t *testing.T) {
			initial, _, _ := fixture.poll("")
			before := initial.ETag
			if !step.occupied {
				before = fixture.warm()
			}
			step.change()
			want := fixture.currentETag()
			if want == before {
				t.Fatal("the change does not alter Calling state")
			}
			state, notModified, _ := fixture.poll(before)
			if notModified || state.ETag != want {
				t.Fatalf("poll after the change: notModified=%t, matches a fresh read=%t",
					notModified, state.ETag == want)
			}
		})
	}
}

func TestCallingStateProbeSeesWritersThatCommitAfterThePoll(t *testing.T) {
	fixture := newProbeFixture(t)
	ctx := context.Background()
	begin := func() pgx.Tx {
		tx, err := fixture.owner.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = tx.Rollback(ctx) })
		return tx
	}
	otherCall := fixture.insertCall(
		fixture.authorization.Practice.ID, fixture.authorization.Locations[0].ID, "MISSED",
	)
	early := begin()
	if _, err := early.Exec(ctx, `UPDATE human_calling_calls SET disposition_at = $2 WHERE id = $1`,
		fixture.voicemailID, fixture.now); err != nil {
		t.Fatal(err)
	}
	etag := fixture.warm()
	fixture.exec(`UPDATE human_calling_calls SET updated_at = $2 WHERE id = $1`, otherCall, fixture.now)
	if _, notModified, _ := fixture.poll(etag); !notModified {
		t.Fatal("uncommitted disposition was reported")
	}
	if _, notModified, work := fixture.poll(etag); !notModified || work.queries != 1 {
		t.Fatalf("poll with an open writer: notModified=%t queries=%d, want one query", notModified, work.queries)
	}
	if err := early.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	state, notModified, _ := fixture.poll(etag)
	if notModified || state.Voicemail != nil {
		t.Fatalf("poll after the older writer committed: notModified=%t voicemail=%v", notModified, state.Voicemail)
	}
}

func TestCallingStateProbeIgnoresOtherPractices(t *testing.T) {
	fixture := newProbeFixture(t)
	practiceID, locationID := fixture.insertPractice("unrelated practice")
	etag := fixture.warm()
	fixture.insertCall(practiceID, locationID, "VOICEMAIL")
	if _, notModified, work := fixture.poll(etag); !notModified || work.queries != 1 {
		t.Fatalf("poll after another Practice's Call: notModified=%t queries=%d, want one query",
			notModified, work.queries)
	}
}

func TestCallingStateProbeFallsBackToTheFullRead(t *testing.T) {
	assertFullRead := func(t *testing.T, fixture *probeFixture, etag string, queries int) {
		t.Helper()
		if _, notModified, work := fixture.poll(etag); !notModified || work.queries != queries {
			t.Fatalf("poll: notModified=%t queries=%d, want an unchanged full read of %d",
				notModified, work.queries, queries)
		}
	}
	t.Run("a minute after the last full read", func(t *testing.T) {
		fixture := newProbeFixture(t)
		etag := fixture.warm()
		fixture.now = fixture.now.Add(59 * time.Second)
		if _, _, work := fixture.poll(etag); work.queries != 1 {
			t.Fatalf("poll within the minute ran %d queries, want 1", work.queries)
		}
		fixture.now = fixture.now.Add(time.Second)
		assertFullRead(t, fixture, etag, 9)
		if _, _, work := fixture.poll(etag); work.queries != 1 {
			t.Fatalf("poll after the full read ran %d queries, want 1", work.queries)
		}
	})
	for _, state := range []string{"RINGING", "BRIDGED"} {
		t.Run("while a Call is "+state, func(t *testing.T) {
			fixture := newProbeFixture(t)
			callID := fixture.insertCall(
				fixture.authorization.Practice.ID, fixture.authorization.Locations[0].ID, "",
			)
			fixture.insertStaffLeg(callID, state)
			fixture.exec(`
				INSERT INTO human_calling_provider_commands (call_id, action, state, sent_at)
				VALUES ($1, 'START_RING_WINDOW', 'SENT', $2)
			`, callID, fixture.now)
			current, _, _ := fixture.poll("")
			if len(current.Ringing) == 0 && current.Bridged == nil {
				t.Fatalf("%s fixture shows no Call: %+v", state, current)
			}
			assertFullRead(t, fixture, current.ETag, 9)
		})
	}
	t.Run("for an ETag from another instance", func(t *testing.T) {
		fixture := newProbeFixture(t)
		assertFullRead(t, fixture, fixture.currentETag(), 9)
	})
	t.Run("denies a revoked membership", func(t *testing.T) {
		fixture := newProbeFixture(t)
		etag := fixture.warm()
		fixture.exec(`UPDATE access_memberships SET revoked_at = $2 WHERE user_subject = $1`,
			fixture.staff.Subject, fixture.now)
		if _, _, err := fixture.calling.ReadCallingStateConditionally(
			context.Background(), fixture.staff, etag,
		); !errors.Is(err, humancalling.ErrDenied) {
			t.Fatalf("poll after revocation: err=%v, want ErrDenied", err)
		}
	})
}

func TestCallingStateProbeUsesTheChangeIndex(t *testing.T) {
	fixture := newProbeFixture(t)
	ctx := context.Background()
	fixture.exec(`
		INSERT INTO human_calling_calls (
			practice_id, location_id, direction, entry_point, terminal_outcome, ended_at, changed_xid
		)
		SELECT $1, $2, 'INBOUND', 'STANDALONE', 'RESOLVED', now(), (n % 500)::text::xid8
		FROM generate_series(1, 10000) n
	`, fixture.authorization.Practice.ID, fixture.authorization.Locations[0].ID)
	fixture.exec(`ANALYZE human_calling_calls`)
	state, _, _ := fixture.poll("")
	_, _, work := fixture.poll(state.ETag)
	if len(work.statements) != 1 {
		t.Fatalf("probe ran %d statements, want 1", len(work.statements))
	}
	connection, err := fixture.owner.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Release()
	for _, mode := range []string{"force_custom_plan", "force_generic_plan"} {
		if _, err := connection.Exec(ctx, "SET plan_cache_mode = "+mode); err != nil {
			t.Fatal(err)
		}
		var rawPlan []byte
		if err := connection.QueryRow(ctx,
			"EXPLAIN (FORMAT JSON) "+work.statements[0].sql, work.statements[0].args...,
		).Scan(&rawPlan); err != nil {
			t.Fatal(err)
		}
		var plans []struct {
			Plan planNode `json:"Plan"`
		}
		if err := json.Unmarshal(rawPlan, &plans); err != nil || len(plans) != 1 {
			t.Fatalf("decode probe plan: %v", err)
		}
		if slices.Contains(plans[0].Plan.sequentialScans(), "human_calling_calls") ||
			!strings.Contains(string(rawPlan), "human_calling_calls_changed_xid_idx") {
			t.Errorf("%s: probe does not use the change index: %s", mode, rawPlan)
		}
	}
	if _, err := connection.Exec(ctx, "RESET plan_cache_mode"); err != nil {
		t.Fatal(err)
	}
}

func TestCallingStateProbeCoversEveryColumnTheFullReadUses(t *testing.T) {
	fixture := newProbeFixture(t)
	ctx := context.Background()
	_, _, full := fixture.poll("")
	views := make([]string, 0, len(full.statements))
	for index, statement := range full.statements {
		sql := statement.sql
		for position := len(statement.args); position > 0; position-- {
			value := statement.args[position-1]
			if moment, ok := value.(time.Time); ok {
				value = moment.Format(time.RFC3339)
			}
			literal := "'" + strings.ReplaceAll(fmt.Sprint(value), "'", "''") + "'"
			sql = strings.ReplaceAll(sql, fmt.Sprintf("$%d", position), literal)
		}
		view := fmt.Sprintf("calling_state_read_%d", index)
		fixture.exec("CREATE VIEW " + view + " AS SELECT count(*) FROM (" + sql + ") statement")
		views = append(views, view)
	}
	rows, err := fixture.owner.Query(ctx, `
		WITH RECURSIVE used AS (
			SELECT relation.oid, 0::smallint AS attribute, relation.relkind
			FROM pg_class relation WHERE relation.relname = ANY($1)
			UNION
			SELECT target.oid, dependency.refobjsubid::smallint, target.relkind
			FROM used
			JOIN pg_rewrite rule ON rule.ev_class = used.oid AND used.relkind = 'v'
			JOIN pg_depend dependency
				ON dependency.classid = 'pg_rewrite'::regclass AND dependency.objid = rule.oid
				AND dependency.refclassid = 'pg_class'::regclass
				AND dependency.refobjid <> used.oid
			JOIN pg_class target ON target.oid = dependency.refobjid
		)
		SELECT used.oid::regclass::text, attribute.attname::text
		FROM used
		JOIN pg_attribute attribute
			ON attribute.attrelid = used.oid AND attribute.attnum = used.attribute
		WHERE used.relkind = 'r' AND used.attribute > 0
	`, views)
	if err != nil {
		t.Fatal(err)
	}
	used, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (string, error) {
		var table, column string
		err := row.Scan(&table, &column)
		return table + "." + column, err
	})
	if err != nil {
		t.Fatal(err)
	}
	const (
		callTrigger = "any update of a Call sets changed_xid"
		touch       = "human_calling_*_touch_call triggers set the Call's changed_xid"
		notQuiet    = "only matters while a Call rings, is active, or is occupied, when every poll is a full read"
		probed      = "read by callingStateInputsQuery"
	)
	covered := map[string]string{}
	for _, source := range []struct{ table, columns, reason string }{
		{"human_calling_calls", `caller_phone destination_phone direction disposition_at disposition_outcome
			id location_id practice_id source_handoff_id terminal_outcome updated_at version`, callTrigger},
		{"human_calling_call_legs", `answered_at bridged_at call_id created_at id role sequence
			staff_subject state`, touch},
		{"human_calling_call_legs", "staff_session_id updated_at", notQuiet},
		{"human_calling_provider_commands", "action call_id call_leg_id created_at id sent_at state", touch},
		{"human_calling_staff_transfers", `bridge_observed_at call_id completed_at created_at customer_leg_id
			expires_at failure_code handoff_note id location_id practice_id provider_command_id
			recipient_subject requested_by_subject source_staff_leg_id state target_answered_at
			target_staff_leg_id`, touch},
		{"human_calling_handoffs", "display_name id transfer_reason", notQuiet},
		{"human_calling_softphone_leases", `audio_ready desired_available lease_expires_at microphone_ready
			registered session_healthy session_id user_subject`, probed},
		{"access_locations", "id name practice_id", probed},
		{"access_membership_locations", "location_id membership_id", probed},
		{"access_memberships", "id location_scope practice_id revoked_at role user_subject", probed},
		{"access_memberships", "email", notQuiet},
		{"access_platform_operators", "email id user_subject", probed},
		{"access_practices", "id name", probed},
	} {
		for _, column := range strings.Fields(source.columns) {
			covered[source.table+"."+column] = source.reason
		}
	}
	for _, column := range used {
		if covered[column] == "" {
			t.Errorf("the full Calling state read uses %s; make the probe detect its changes, then list it here", column)
		}
		delete(covered, column)
	}
	for column, reason := range covered {
		t.Errorf("the full Calling state read no longer uses %s (%s); remove it here", column, reason)
	}
}
