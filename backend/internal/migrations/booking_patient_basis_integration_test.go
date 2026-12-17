package migrations_test

import (
	"context"
	"testing"

	"github.com/chasef07/acuity_product/backend/internal/testdb"
)

func TestBookingPatientBasisUsesOutcomesAndPhoneEvidence(t *testing.T) {
	pool := testdb.Open(t).Owner
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
 INSERT INTO access_practices(id,provisioning_key,name) VALUES('00000000-0000-0000-0000-000000000101','classification','Synthetic');
 INSERT INTO access_locations(id,practice_id,provisioning_key,name) VALUES('00000000-0000-0000-0000-000000000102','00000000-0000-0000-0000-000000000101','location','Synthetic');
 INSERT INTO ai_interactions(id,service_subject,practice_id,location_id,source_call_id,phone,office_phone,started_at,ended_at,status,lifecycle_stage,appointment_outcome,new_appointment_id,booking_result,closeout_payload)
 VALUES('00000000-0000-0000-0000-000000000103','fixture','00000000-0000-0000-0000-000000000101','00000000-0000-0000-0000-000000000102','classification','+15555550199','+15555550100',now()-interval '1 day',now()-interval '23 hours','COMPLETED',3,'BOOKING','synthetic-appointment','{"status":"booked"}','{"toolExecutions":[{"toolName":"get_availability","status":"success"}]}');
 `); err != nil {
		t.Fatal(err)
	}

	var insertedBasis string
	if err := pool.QueryRow(ctx, `SELECT booking_patient_basis FROM ai_interactions WHERE source_call_id='classification'`).Scan(&insertedBasis); err != nil {
		t.Fatal(err)
	}
	if insertedBasis != "assumed_new" {
		t.Fatalf("new insert missing telemetry: basis=%s want=assumed_new", insertedBasis)
	}

	for _, tc := range []struct{ name, payload, want string }{
		{"new closeout missing telemetry assumes new", `{"toolExecutions":[{"toolName":"get_availability","status":"success"}]}`, "assumed_new"},
		{"native no match overrides historical search assumption", `{"phoneLookup":{"status":"no_match"},"toolExecutions":[{"toolName":"get_availability","status":"success"}]}`, "assumed_new"},
		{"explicit creation overrides historical search assumption", `{"toolExecutions":[{"outputClass":"patient_created","status":"success"},{"toolName":"get_availability","status":"success"}]}`, "confirmed_new"},
		{"legacy verified output", `{"toolExecutions":[{"outputClass":"patient_verified","status":"success"}]}`, "confirmed_existing"},
		{"legacy failed verification", `{"toolExecutions":[{"outputClass":"patient_verified","status":"failed"}]}`, "assumed_new"},
		{"legacy switch overrides earlier creation", `{"toolExecutions":[{"outputClass":"patient_created","status":"success"},{"outputClass":"patient_switched","status":"success"}]}`, "confirmed_existing"},
		{"modern evidence is authoritative", `{"domainOutcomes":[],"toolExecutions":[{"outputClass":"patient_verified","status":"success"}]}`, "assumed_new"},
		{"missing assumes new", `{}`, "assumed_new"},
		{"single phone record", `{"phoneLookup":{"status":"verified"}}`, "phone_match"},
		{"multiple phone records", `{"phoneLookup":{"status":"multiple_matches"}}`, "phone_match"},
		{"failed phone lookup", `{"phoneLookup":{"status":"lookup_failed"}}`, "assumed_new"},
		{"tool failure is not verification", `{"domainOutcomes":[{"outcome":"patient_verified","status":"failed"}]}`, "assumed_new"},
		{"successful verification", `{"domainOutcomes":[{"outcome":"patient_verified","status":"success"}]}`, "confirmed_existing"},
		{"superseded verification", `{"domainOutcomes":[{"outcome":"patient_verified","status":"success","evidence":{"superseded":true}}]}`, "assumed_new"},
		{"creation before verification stays new", `{"domainOutcomes":[{"outcome":"patient_created","status":"success"},{"outcome":"patient_verified","status":"success"}]}`, "confirmed_new"},
		{"identity no-match overrides household", `{"phoneLookup":{"status":"verified"},"domainOutcomes":[{"outcome":"patient_not_found","status":"success"}]}`, "assumed_new"},
		{"successful switch confirms intended existing patient", `{"phoneLookup":{"status":"verified"},"domainOutcomes":[{"outcome":"patient_verified","status":"success"},{"outcome":"patient_switched","status":"success"}]}`, "confirmed_existing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, `UPDATE ai_interactions SET closeout_payload=$1::jsonb WHERE source_call_id='classification'`, tc.payload); err != nil {
				t.Fatal(err)
			}
			var basis string
			if err := pool.QueryRow(ctx, `SELECT booking_patient_basis FROM ai_interactions WHERE source_call_id='classification'`).Scan(&basis); err != nil {
				t.Fatal(err)
			}
			if basis != tc.want {
				t.Fatalf("basis=%s want=%s", basis, tc.want)
			}
		})
	}
}
