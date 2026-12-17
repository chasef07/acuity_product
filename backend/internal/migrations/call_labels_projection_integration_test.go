package migrations_test

import (
	"context"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/testdb"
)

func TestCallLabelsProjectionValidatesSuppliedClassificationAndReplacesStaleLabels(t *testing.T) {
	pool := testdb.Open(t).Owner
	ctx := context.Background()
	var practice, location string
	if err := pool.QueryRow(ctx, `INSERT INTO access_practices(provisioning_key,name) VALUES('label-projection','Synthetic') RETURNING id::text`).Scan(&practice); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO access_locations(practice_id,provisioning_key,name) VALUES($1,'main','Main') RETURNING id::text`, practice).Scan(&location); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := pool.QueryRow(ctx, `INSERT INTO ai_interactions(service_subject,practice_id,location_id,source_call_id,phone,office_phone,started_at,status,lifecycle_stage) VALUES('agent',$1,$2,'projection','+15555550101','+15555550102',now(),'IN_PROGRESS',1) RETURNING id::text`, practice, location).Scan(&id); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, classification, intent, outcome, status, reason string }{
		{"complete", `{"version":"call-labels-v1","model":"typesafe/jev-1.14","status":"complete","intent":"office_information","outcome":"resolved","answers":{"intent":"supplied"}}`, "office_information", "resolved", "complete", ""},
		{"incomplete", `{"version":"call-labels-v1","model":"typesafe/jev-1.14","status":"incomplete","intent":"billing_question","reason":"outcome_unavailable"}`, "billing_question", "", "failed", "outcome_unavailable"},
		{"partial outcome", `{"version":"call-labels-v1","model":"typesafe/jev-1.14","status":"incomplete","outcome":"transferred"}`, "", "transferred", "failed", "classification_incomplete"},
		{"invalid taxonomy", `{"version":"call-labels-v1","model":"typesafe/jev-1.14","status":"complete","intent":"invented","outcome":"abandoned"}`, "", "abandoned", "failed", "invalid_classification"},
		{"invalid outcome", `{"version":"call-labels-v1","model":"typesafe/jev-1.14","status":"complete","intent":"other","outcome":"invented"}`, "other", "", "failed", "invalid_classification"},
		{"invalid status", `{"version":"call-labels-v1","model":"typesafe/jev-1.14","status":"pending","intent":"other","outcome":"resolved"}`, "", "", "failed", "invalid_classification"},
		{"invalid version", `{"version":"unknown","model":"typesafe/jev-1.14","status":"complete","intent":"other","outcome":"resolved"}`, "", "", "failed", "invalid_classification"},
		{"skipped", `{"version":"call-labels-v1","model":"typesafe/jev-1.14","status":"skipped","reason":"empty_transcript"}`, "", "", "skipped", "empty_transcript"},
		{"jury complete", `{"version":"call-labels-v2","model":"jury","status":"complete","intent":"office_information","outcome":"resolved","answers":{"typesafe/jev-1.14":{"intent":"supplied"}}}`, "office_information", "resolved", "complete", ""},
		{"jury incomplete", `{"version":"call-labels-v2","model":"jury","status":"incomplete","intent":"billing_question","reason":"outcome_no_quorum"}`, "billing_question", "", "failed", "outcome_no_quorum"},
		{"jury skipped", `{"version":"call-labels-v2","model":"jury","status":"skipped","reason":"no_user_messages"}`, "", "", "skipped", "no_user_messages"},
		{"jury version with single model", `{"version":"call-labels-v2","model":"typesafe/jev-1.14","status":"complete","intent":"other","outcome":"resolved"}`, "", "", "failed", "invalid_classification"},
		{"single version with jury model", `{"version":"call-labels-v1","model":"jury","status":"complete","intent":"other","outcome":"resolved"}`, "", "", "failed", "invalid_classification"},
		{"scalar", `17`, "", "", "failed", "invalid_classification"},
		{"missing", ``, "", "", "skipped", "classification_not_supplied"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			closeout := `{"evaluation":{}}`
			if c.classification != "" {
				closeout = `{"evaluation":{"classification":` + c.classification + `}}`
			}
			if _, err := pool.Exec(ctx, `UPDATE ai_interactions SET lifecycle_stage=3,status='COMPLETED',ended_at=now(),closeout_payload=$2 WHERE id=$1`, id, []byte(closeout)); err != nil {
				t.Fatal(err)
			}
			var intent, outcome, status, reason string
			var updated time.Time
			if err := pool.QueryRow(ctx, `SELECT COALESCE(intent,''),COALESCE(outcome,''),status,COALESCE(error_code,''),updated_at FROM ai_interaction_classifications WHERE interaction_id=$1`, id).Scan(&intent, &outcome, &status, &reason, &updated); err != nil {
				t.Fatal(err)
			}
			if intent != c.intent || outcome != c.outcome || status != c.status || reason != c.reason {
				t.Fatalf("projection=%s %s %s %s", intent, outcome, status, reason)
			}
			if _, err := pool.Exec(ctx, `UPDATE ai_interactions SET closeout_payload=$2,transcript='{"items":[]}' WHERE id=$1`, id, []byte(closeout)); err != nil {
				t.Fatal(err)
			}
			var repeated time.Time
			if err := pool.QueryRow(ctx, `SELECT updated_at FROM ai_interaction_classifications WHERE interaction_id=$1`, id).Scan(&repeated); err != nil || !repeated.Equal(updated) {
				t.Fatalf("duplicate changed projection: %s %s %v", updated, repeated, err)
			}
		})
	}
}
