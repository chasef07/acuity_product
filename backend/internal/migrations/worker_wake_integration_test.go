package migrations_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/testdb"
	"github.com/jackc/pgx/v5"
)

func TestEveryWorkerQueueWakesTheWorkerOnInsert(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	rows, err := db.Owner.Query(ctx, `
		SELECT trigger.tgrelid::regclass::text
		FROM pg_trigger trigger
		JOIN pg_proc function ON function.oid = trigger.tgfoid
		WHERE function.proname = 'worker_wake'
			AND NOT trigger.tgisinternal
			AND trigger.tgenabled = 'O'
			AND trigger.tgtype = 5
		ORDER BY 1
	`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"ai_interaction_receipts",
		"human_calling_provider_commands",
		"human_calling_provider_receipts",
		"messaging_attachments",
		"messaging_provider_commands",
		"messaging_provider_receipts",
		"work_task_acknowledgements",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("tables that wake the worker after each inserted row = %v, want %v", got, want)
	}
}

func TestAnEnqueuedProviderReceiptNotifiesTheWorkerOnce(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	listener, err := pgx.ConnectConfig(ctx, db.As(testdb.Worker).Config().ConnConfig.Copy())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close(context.Background()) })
	if _, err := listener.Exec(ctx, "LISTEN acuity_worker_wake"); err != nil {
		t.Fatal(err)
	}
	wakes := func() int {
		count := 0
		for {
			waitContext, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
			notification, err := listener.WaitForNotification(waitContext)
			cancel()
			if errors.Is(err, context.DeadlineExceeded) || (err != nil && waitContext.Err() != nil) {
				return count
			}
			if err != nil {
				t.Fatalf("wait for worker wake: %v", err)
			}
			if notification.Payload != "" {
				t.Fatalf("worker wake payload = %q, want none", notification.Payload)
			}
			count++
		}
	}
	enqueue := func() {
		t.Helper()
		if _, err := db.As(testdb.Provider).Exec(ctx, `
			INSERT INTO human_calling_provider_receipts (
				event_id, event_type, signature_timestamp, raw_body
			)
			VALUES ('synthetic-wake', 'call.initiated', 1, '{}')
			ON CONFLICT (event_id) DO NOTHING
		`); err != nil {
			t.Fatal(err)
		}
	}

	enqueue()
	if got := wakes(); got != 1 {
		t.Fatalf("worker wakes after a provider receipt was enqueued = %d, want 1", got)
	}
	enqueue()
	if got := wakes(); got != 0 {
		t.Fatalf("worker wakes after a duplicate provider receipt = %d, want 0", got)
	}
	if _, err := db.As(testdb.Worker).Exec(ctx, `
		UPDATE human_calling_provider_receipts SET state = 'PROCESSING' WHERE event_id = 'synthetic-wake'
	`); err != nil {
		t.Fatal(err)
	}
	if got := wakes(); got != 0 {
		t.Fatalf("worker wakes after the worker claimed a receipt = %d, want 0", got)
	}
}
