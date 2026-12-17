package migrations_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/migrations"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestForwardMigrationsAreRepeatableAndExposeCurrentSchema(t *testing.T) {
	pool := testdb.Open(t).Owner
	ctx := context.Background()
	if err := migrations.Apply(ctx, pool); err != nil {
		t.Fatalf("repeat migrations: %v", err)
	}

	files, err := filepath.Glob("sql/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("read migration sources: %v", err)
	}
	wantNames := make([]string, 0, len(files))
	for _, file := range files {
		wantNames = append(wantNames, filepath.Base(file))
	}
	rows, err := pool.Query(ctx, `SELECT name FROM schema_migrations ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var appliedNames []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		appliedNames = append(appliedNames, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(appliedNames, wantNames) {
		t.Fatalf("applied migrations = %v, want %v", appliedNames, wantNames)
	}
	var retiredBookingSearchColumns int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema='public' AND table_name='ai_interactions'
			AND column_name IN ('booking_search_known', 'booking_search_precise')
	`).Scan(&retiredBookingSearchColumns); err != nil {
		t.Fatal(err)
	}
	if retiredBookingSearchColumns != 0 {
		t.Fatalf("retired booking search columns remain: %d", retiredBookingSearchColumns)
	}
	var bookingAnalyticsIndex string
	if err := pool.QueryRow(ctx, `
		SELECT indexdef FROM pg_indexes
		WHERE schemaname='public' AND indexname='ai_interactions_booking_analytics_idx'
	`).Scan(&bookingAnalyticsIndex); err != nil {
		t.Fatalf("read booking analytics index: %v", err)
	}
	if !strings.Contains(bookingAnalyticsIndex, "booking_patient_basis") || strings.Contains(bookingAnalyticsIndex, "booking_patient_group") {
		t.Fatalf("booking analytics index does not cover the columns the report reads: %s", bookingAnalyticsIndex)
	}
	var retiredBookingFactsIndex bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass('public.ai_interactions_booking_facts_idx') IS NOT NULL`).Scan(&retiredBookingFactsIndex); err != nil || retiredBookingFactsIndex {
		t.Fatalf("retired booking facts index remains: %v %v", retiredBookingFactsIndex, err)
	}
	var pendingInteractionReceiptIndex string
	if err := pool.QueryRow(ctx, `
		SELECT indexdef FROM pg_indexes
		WHERE schemaname = 'public'
			AND indexname = 'ai_interaction_pending_receipts_idx'
	`).Scan(&pendingInteractionReceiptIndex); err != nil {
		t.Fatalf("read pending AI Interaction receipt index: %v", err)
	}
	for _, fragment := range []string{"kind", "START", "OUTCOME_CHECKPOINT", "CLOSEOUT"} {
		if !strings.Contains(pendingInteractionReceiptIndex, fragment) {
			t.Errorf("pending AI Interaction receipt index omits %q: %s",
				fragment, pendingInteractionReceiptIndex)
		}
	}
	var recordingRetentionIndex string
	if err := pool.QueryRow(ctx, `
		SELECT indexdef FROM pg_indexes
		WHERE schemaname = 'public'
			AND indexname = 'human_calling_call_recordings_retention_idx'
	`).Scan(&recordingRetentionIndex); err != nil {
		t.Fatalf("read connected recording retention index: %v", err)
	}
	for _, fragment := range []string{
		"(content_expires_at, next_deletion_attempt_at, updated_at, call_id)",
		"audio_state = 'READY'::text",
	} {
		if !strings.Contains(recordingRetentionIndex, fragment) {
			t.Errorf("connected recording retention index omits %q: %s",
				fragment, recordingRetentionIndex)
		}
	}
	var recordingReconciliationIndex string
	if err := pool.QueryRow(ctx, `
		SELECT indexdef FROM pg_indexes
		WHERE schemaname = 'public'
			AND indexname = 'human_calling_call_recordings_reconciliation_idx'
	`).Scan(&recordingReconciliationIndex); err != nil {
		t.Fatalf("read connected recording reconciliation index: %v", err)
	}
	for _, fragment := range []string{
		"(next_reconciliation_attempt_at, updated_at, call_id)",
		"audio_state = 'PROCESSING'::text",
	} {
		if !strings.Contains(recordingReconciliationIndex, fragment) {
			t.Errorf("connected recording reconciliation index omits %q: %s",
				fragment, recordingReconciliationIndex)
		}
	}
	var staleCommandIndex string
	if err := pool.QueryRow(ctx, `
		SELECT indexdef FROM pg_indexes
		WHERE schemaname = 'public'
			AND indexname = 'human_calling_stale_leg_commands_idx'
	`).Scan(&staleCommandIndex); err != nil {
		t.Fatalf("read stale CallLeg command index: %v", err)
	}
	for _, fragment := range []string{
		"(call_leg_id, created_at, id)",
		"INCLUDE (action, payload)",
		"call_leg_id IS NOT NULL",
		"state = ANY (ARRAY['SENDING'::text, 'SENT'::text, 'AMBIGUOUS'::text])",
	} {
		if !strings.Contains(staleCommandIndex, fragment) {
			t.Errorf("stale CallLeg command index omits %q: %s", fragment, staleCommandIndex)
		}
	}
	for name, fragments := range map[string][]string{
		"human_calling_ready_commands_idx": {
			"(next_attempt_at, created_at, id)",
			"INCLUDE (call_id, call_leg_id, action, depends_on_command_id)",
			"state = 'PENDING'::text",
		},
		"human_calling_interrupted_commands_idx": {
			"(updated_at, id)",
			"INCLUDE (call_id, call_leg_id, action, created_at)",
			"call_id IS NOT NULL",
			"state = 'SENDING'::text",
		},
		"human_calling_interrupted_credential_commands_idx": {
			"(updated_at, id)",
			"call_id IS NULL",
			"CREATE_CREDENTIAL",
			"DISABLE_CREDENTIAL",
			"state = 'SENDING'::text",
		},
		"human_calling_open_calls_idx": {
			"(id)",
			"terminal_outcome IS NULL",
		},
		"human_calling_terminal_leg_commands_idx": {
			"(call_leg_id)",
			"call_leg_id IS NOT NULL",
			"HANGUP_LEG",
			"state = 'FAILED'::text",
		},
		"human_calling_ambiguous_credential_commands_idx": {
			"(updated_at, id)",
			"state = 'AMBIGUOUS'::text",
			"CREATE_CREDENTIAL",
			"DISABLE_CREDENTIAL",
		},
		"human_calling_provider_commands_call_leg_idx": {
			"(call_leg_id)",
			"call_leg_id IS NOT NULL",
		},
	} {
		var definition string
		if err := pool.QueryRow(ctx, `
			SELECT indexdef FROM pg_indexes
			WHERE schemaname = 'public' AND indexname = $1
		`, name).Scan(&definition); err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for _, fragment := range fragments {
			if !strings.Contains(definition, fragment) {
				t.Errorf("%s omits %q: %s", name, fragment, definition)
			}
		}
	}
	var callingStateValidatorIndex string
	if err := pool.QueryRow(ctx, `
		SELECT indexdef FROM pg_indexes
		WHERE schemaname = 'public'
			AND indexname = 'human_calling_state_active_practice_idx'
	`).Scan(&callingStateValidatorIndex); err != nil {
		t.Fatalf("read Calling state validator index: %v", err)
	}
	for _, fragment := range []string{
		"(practice_id, id)",
		"terminal_outcome IS NULL",
		"disposition_at IS NULL",
		"'ENDED'::text",
		"'VOICEMAIL'::text",
	} {
		if !strings.Contains(callingStateValidatorIndex, fragment) {
			t.Errorf("Calling state validator index omits %q: %s",
				fragment, callingStateValidatorIndex)
		}
	}
	var messageThreadActivityIndex string
	if err := pool.QueryRow(ctx, `
		SELECT indexdef FROM pg_indexes
		WHERE schemaname = 'public'
			AND indexname = 'messaging_threads_phone_activity_idx'
	`).Scan(&messageThreadActivityIndex); err != nil {
		t.Fatalf("read Message Thread activity index: %v", err)
	}
	if !strings.Contains(
		messageThreadActivityIndex,
		"(practice_id, location_id, external_phone, id)",
	) {
		t.Fatalf("Message Thread activity index = %s", messageThreadActivityIndex)
	}

	for _, relation := range []string{
		"ai_interaction_receipts",
		"ai_interactions",
		"access_calling_scopes",
		"access_operational_scopes",
		"access_grants",
		"access_grant_locations",
		"human_calling_handoffs",
		"human_calling_calls",
		"human_calling_call_legs",
		"human_calling_call_recordings",
		"human_calling_provider_commands",
		"human_calling_provider_receipts",
		"human_calling_projected_facts",
		"human_calling_rejected_provider_legs",
		"human_calling_timeline",
		"human_calling_location_voice_numbers",
		"human_calling_outbound_voice_fallbacks",
		"human_calling_voicemails",
		"work_task_interactions",
		"work_recovery_reconciliation_queue",
		"work_recovery_resolution_checkpoints",
	} {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, relation).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Errorf("current relation %s is missing", relation)
		}
	}
	for _, relation := range []string{
		"access_invitation_locations",
		"access_invitations",
		"access_support_sessions",
		"ai_call_review_assignments",
		"ai_call_review_pools",
		"ai_call_reviews",
		"ai_interaction_attention",
		"ai_interaction_manual_tags",
		"ai_manual_tags",
		"human_calling_connection_attempts",
		"human_calling_recordings",
		"messaging_thread_unreads",
	} {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, relation).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists {
			t.Errorf("legacy relation %s still exists", relation)
		}
	}

	var legacyColumns, commandLegColumns int
	if err := pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE
				(table_name = 'human_calling_calls' AND column_name IN (
					'state', 'offer_deadline', 'connection_deadline', 'claimant_subject',
					'winner_subject', 'claimant_session_id', 'current_attempt_id',
					'caller_call_control_id', 'caller_call_leg_id', 'call_session_id',
					'destination_call_control_id', 'destination_call_leg_id', 'connected_at'
			)) OR (table_name = 'human_calling_handoffs' AND column_name = 'token_hash')
			OR (table_name = 'access_audit_events' AND column_name = 'support_session_id')
			),
			count(*) FILTER (WHERE table_name = 'human_calling_provider_commands'
				AND column_name IN ('call_leg_id', 'peer_call_leg_id'))
		FROM information_schema.columns
		WHERE table_schema = 'public'
	`).Scan(&legacyColumns, &commandLegColumns); err != nil {
		t.Fatal(err)
	}
	if legacyColumns != 0 || commandLegColumns != 2 {
		t.Fatalf("legacy calling columns = %d, command CallLeg columns = %d", legacyColumns, commandLegColumns)
	}
	var legacyVoicemailColumns int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'human_calling_voicemails'
			AND column_name IN (
				'provider_recording_url', 'object_key', 'content_type', 'byte_size',
				'copy_attempts', 'next_copy_at', 'copied_at'
			)
	`).Scan(&legacyVoicemailColumns); err != nil {
		t.Fatal(err)
	}
	if legacyVoicemailColumns != 0 {
		t.Fatalf("legacy voicemail copy columns = %d, want 0", legacyVoicemailColumns)
	}
}

func TestConcurrentStaffDialMigrationEnforcesActiveCommandLanes(t *testing.T) {
	pool := testdb.Open(t).Owner
	ctx := context.Background()
	now := time.Date(2026, time.August, 19, 19, 0, 0, 0, time.UTC)
	const (
		practice  = "00000000-0000-0000-0000-000000003801"
		location  = "00000000-0000-0000-0000-000000003802"
		call      = "00000000-0000-0000-0000-000000003803"
		firstLeg  = "00000000-0000-0000-0000-000000003804"
		secondLeg = "00000000-0000-0000-0000-000000003805"
	)
	if _, err := pool.Exec(ctx, `
		INSERT INTO access_practices (id, provisioning_key, name)
		VALUES ($1, 'concurrent-dial-migration', 'Concurrent Dial Migration')
	`, practice); err != nil {
		t.Fatalf("seed concurrent Staff Dial Practice: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO access_locations (id, practice_id, provisioning_key, name)
		VALUES ($2, $1, 'office', 'Office')
	`, practice, location); err != nil {
		t.Fatalf("seed concurrent Staff Dial Location: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO human_calling_calls (
			id, practice_id, location_id, direction, entry_point,
			created_at, updated_at
		) VALUES ($3, $1, $2, 'INBOUND', 'STANDALONE', $4, $4)
	`, practice, location, call, now); err != nil {
		t.Fatalf("seed concurrent Staff Dial Call: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO human_calling_call_legs (
			id, call_id, role, sequence, staff_subject, state,
			created_at, updated_at
		) VALUES
			($2, $1, 'STAFF', 1, 'staff-one', 'PENDING', $4, $4),
			($3, $1, 'STAFF', 1, 'staff-two', 'PENDING', $4, $4)
	`, call, firstLeg, secondLeg, now); err != nil {
		t.Fatalf("seed concurrent Staff Dial CallLegs: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO human_calling_provider_commands (
			call_id, call_leg_id, action, target_id, state,
			created_at, next_attempt_at, updated_at
		) VALUES
			($1, $2, 'DIAL_STAFF', 'first', 'SENDING', $4, $4, $4),
			($1, $3, 'DIAL_STAFF', 'second', 'SENDING', $4, $4, $4)
	`, call, firstLeg, secondLeg, now); err != nil {
		t.Fatalf("allow independent active Staff Dials: %v", err)
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO human_calling_provider_commands (
			call_id, call_leg_id, action, target_id, state,
			created_at, next_attempt_at, updated_at
		) VALUES ($1, $2, 'DIAL_STAFF', 'duplicate', 'AMBIGUOUS', $3, $3, $3)
	`, call, firstLeg, now)
	assertUniqueViolation(t, err, "duplicate active Staff Dial for one CallLeg")

	if _, err := pool.Exec(ctx, `
		UPDATE human_calling_provider_commands SET state = 'SENT'
		WHERE call_id = $1
	`, call); err != nil {
		t.Fatalf("finish Staff Dials: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO human_calling_provider_commands (
			call_id, call_leg_id, action, target_id, state,
			created_at, next_attempt_at, updated_at
		) VALUES ($1, $2, 'STOP_RING_WINDOW', 'stop', 'SENDING', $3, $3, $3)
	`, call, firstLeg, now); err != nil {
		t.Fatalf("seed active non-Dial command: %v", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO human_calling_provider_commands (
			call_id, call_leg_id, action, target_id, state,
			created_at, next_attempt_at, updated_at
		) VALUES ($1, $2, 'BRIDGE', 'bridge', 'SENDING', $3, $3, $3)
	`, call, secondLeg, now)
	assertUniqueViolation(t, err, "second active non-Dial command for one Call")

	if _, err := pool.Exec(ctx, `
		UPDATE human_calling_provider_commands SET state = 'AMBIGUOUS'
		WHERE call_id = $1 AND action = 'STOP_RING_WINDOW'
	`, call); err != nil {
		t.Fatalf("mark Stop ring-window ambiguous: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO human_calling_provider_commands (
			call_id, call_leg_id, action, target_id, state,
			created_at, next_attempt_at, updated_at
		) VALUES ($1, $2, 'TRANSFER_STAFF', 'transfer', 'SENDING', $3, $3, $3)
	`, call, secondLeg, now); err != nil {
		t.Fatalf("send transfer beside an ambiguous ring window: %v", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO human_calling_provider_commands (
			call_id, call_leg_id, action, target_id, state,
			created_at, next_attempt_at, updated_at
		) VALUES ($1, $2, 'BRIDGE', 'uncertain-bridge', 'AMBIGUOUS', $3, $3, $3)
	`, call, secondLeg, now)
	assertUniqueViolation(t, err, "ambiguous non-ring-window command beside an active one")
}

func assertUniqueViolation(t *testing.T, err error, operation string) {
	t.Helper()
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) || postgresError.Code != "23505" {
		t.Fatalf("%s error = %v, want PostgreSQL unique violation", operation, err)
	}
}

func TestProviderReceiptRetryConstraintsRemainEnforced(t *testing.T) {
	pool := testdb.Open(t).Owner
	ctx := context.Background()
	now := time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
	assertViolation := func(eventID, state string, attempts int, last, quarantined *time.Time, constraint string) {
		t.Helper()
		_, err := pool.Exec(ctx, `
			INSERT INTO human_calling_provider_receipts (
				event_id, event_type, occurred_at, received_at, signature_timestamp,
				raw_body, state, projection_attempts, last_attempt_at, quarantined_at
			) VALUES ($1, 'call.answered', $2, $2, $3, '{}'::bytea, $4, $5, $6, $7)
		`, eventID, now, now.Unix(), state, attempts, last, quarantined)
		var databaseError *pgconn.PgError
		if !errors.As(err, &databaseError) || databaseError.ConstraintName != constraint {
			t.Fatalf("insert %s error = %v, want %s", eventID, err, constraint)
		}
	}
	assertViolation("missing-attempt-time", "PENDING", 1, nil, nil,
		"human_calling_provider_receipts_attempt_visibility_check")
	assertViolation("missing-quarantine-time", "QUARANTINED", 0, nil, nil,
		"human_calling_provider_receipts_quarantine_check")
}
