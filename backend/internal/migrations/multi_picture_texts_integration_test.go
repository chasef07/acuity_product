package migrations_test

import (
	"context"
	"testing"

	"github.com/chasef07/acuity_product/backend/internal/migrations"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
)

func TestMultiPictureTextMigrationHoldsDroppedTextsForTheNewWorker(t *testing.T) {
	ctx := context.Background()
	pool := testdb.OpenThrough(t, "0128_worker_wake.sql")
	if _, err := pool.Exec(ctx, `
 INSERT INTO messaging_provider_receipts(event_id,event_type,received_at,signature_timestamp,raw_body,state,projected_at,projection_error_code) VALUES
  ('dropped','message.received','2026-12-16T22:53:44Z',0,'x','FAILED','2026-12-16T22:53:45Z','INVALID_PROVIDER_EVENT'),
  ('too-old','message.received','2026-10-01T00:00:00Z',0,'x','FAILED','2026-10-01T00:00:01Z','INVALID_PROVIDER_EVENT'),
  ('delivery','message.finalized','2026-12-16T22:53:44Z',0,'x','FAILED','2026-12-16T22:53:45Z','INVALID_PROVIDER_EVENT'),
  ('applied','message.received','2026-12-16T22:53:44Z',0,'x','APPLIED','2026-12-16T22:53:45Z',NULL);
 `); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for event, want := range map[string]string{"dropped": "PROCESSING", "too-old": "FAILED", "delivery": "FAILED", "applied": "APPLIED"} {
		var state string
		var claimableNow, claimableLater bool
		if err := pool.QueryRow(ctx, `
			SELECT state,
				state='PENDING' OR (state='PROCESSING' AND processing_started_at <= now() - interval '30 seconds'),
				state='PENDING' OR (state='PROCESSING' AND processing_started_at <= now() + interval '31 minutes' - interval '30 seconds')
			FROM messaging_provider_receipts WHERE event_id=$1
		`, event).Scan(&state, &claimableNow, &claimableLater); err != nil {
			t.Fatal(err)
		}
		if state != want || claimableNow || claimableLater != (want == "PROCESSING") {
			t.Errorf("%s = %s, claimable now %t, later %t; want %s", event, state, claimableNow, claimableLater, want)
		}
	}
}
