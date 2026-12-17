package migrations_test

import (
	"context"
	"testing"

	"github.com/chasef07/acuity_product/backend/internal/migrations"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
)

func TestBookingConversionMigrationClassifiesCompletedSearches(t *testing.T) {
	pool := testdb.OpenThrough(t, "0053_cover_precise_booking_analytics.sql")
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
 INSERT INTO access_practices(id,provisioning_key,name)
 VALUES('00000000-0000-0000-0000-000000000201','invocation-conversion','Synthetic');
 INSERT INTO access_locations(id,practice_id,provisioning_key,name)
 VALUES('00000000-0000-0000-0000-000000000202','00000000-0000-0000-0000-000000000201','location','Synthetic');
 INSERT INTO ai_interactions(
   id,service_subject,practice_id,location_id,source_call_id,phone,office_phone,
   started_at,ended_at,status,lifecycle_stage,appointment_outcome,transcript,closeout_payload)
 SELECT id,'migration-fixture','00000000-0000-0000-0000-000000000201',
   '00000000-0000-0000-0000-000000000202',source_call_id,'+15555550199',
   '+15555550100',now()-interval '1 day',now()-interval '23 hours','COMPLETED',3,
   appointment_outcome,transcript::jsonb,closeout_payload::jsonb
 FROM (VALUES
   ('00000000-0000-0000-0000-000000000203'::uuid,'booking','INDETERMINATE','{"items":[{"type":"function_call","name":"get_availability","call_id":"booking-search"},{"type":"function_call_output","call_id":"booking-search","is_error":false}]}','{}'),
   ('00000000-0000-0000-0000-000000000204'::uuid,'reschedule','RESCHEDULE','{"items":[{"type":"function_call","name":"get_availability","call_id":"reschedule-search"},{"type":"function_call_output","call_id":"reschedule-search","is_error":false}]}','{}'),
   ('00000000-0000-0000-0000-000000000205'::uuid,'cancellation','CANCELLATION','{"items":[{"type":"function_call","name":"get_availability","call_id":"cancellation-search"},{"type":"function_call_output","call_id":"cancellation-search","is_error":false}]}','{}'),
   ('00000000-0000-0000-0000-000000000206'::uuid,'versioned-blocked','INDETERMINATE','{"items":[{"type":"function_call","name":"get_availability","call_id":"blocked-search"}]}','{"bookingAnalyticsVersion":1,"domainOutcomes":[]}')
 ) AS calls(id,source_call_id,appointment_outcome,transcript,closeout_payload);
 INSERT INTO ai_interactions(
   id,service_subject,practice_id,location_id,source_call_id,phone,office_phone,
   started_at,ended_at,status,lifecycle_stage,appointment_outcome,new_appointment_id,
   booking_result,transcript,closeout_payload)
 VALUES(
   '00000000-0000-0000-0000-000000000207','migration-fixture',
   '00000000-0000-0000-0000-000000000201','00000000-0000-0000-0000-000000000202',
   'partial','+15555550199','+15555550100',now()-interval '1 day',
   now()-interval '23 hours','COMPLETED',3,'PARTIAL','synthetic-appointment',
   '{"status":"booked","appointmentId":"synthetic-appointment","appointmentTypeName":"New Adult Medical"}',
   '{"items":[{"type":"function_call","name":"get_availability","call_id":"partial-search"},{"type":"function_call_output","call_id":"partial-search","is_error":false}]}','{}');
 INSERT INTO ai_interactions(
   id,service_subject,practice_id,location_id,source_call_id,phone,office_phone,
   started_at,ended_at,status,lifecycle_stage,appointment_outcome,
   transcript,closeout_payload)
 VALUES(
   '00000000-0000-0000-0000-000000000208','migration-fixture',
   '00000000-0000-0000-0000-000000000201','00000000-0000-0000-0000-000000000202',
   'versioned-success-without-invocation','+15555550199','+15555550100',
   now()-interval '1 day',now()-interval '23 hours','COMPLETED',3,'INDETERMINATE',
   '{"items":[]}',
   '{"bookingAnalyticsVersion":1,"domainOutcomes":[{"outcome":"availability_searched","status":"success","evidence":{"intent":"booking","patientGroup":"existing"}}]}');
 INSERT INTO ai_interactions(
   id,service_subject,practice_id,location_id,source_call_id,phone,office_phone,
   started_at,ended_at,status,lifecycle_stage,appointment_outcome,transcript,closeout_payload)
 VALUES
  ('00000000-0000-0000-0000-000000000209','migration-fixture',
   '00000000-0000-0000-0000-000000000201','00000000-0000-0000-0000-000000000202',
   'new-sequence','+15555550199','+15555550100',now()-interval '1 day',
   now()-interval '23 hours','COMPLETED',3,'INDETERMINATE',
   '{"items":[{"type":"function_call","name":"add_patient","call_id":"new-patient"},{"type":"function_call","name":"get_availability","call_id":"new-search"},{"type":"function_call_output","call_id":"new-search","is_error":false}]}','{}'),
  ('00000000-0000-0000-0000-000000000210','migration-fixture',
   '00000000-0000-0000-0000-000000000201','00000000-0000-0000-0000-000000000202',
   'failed-search','+15555550199','+15555550100',now()-interval '1 day',
   now()-interval '23 hours','COMPLETED',3,'INDETERMINATE',
   '{"items":[{"type":"function_call","name":"get_availability","call_id":"failed-search"},{"type":"function_call_output","call_id":"failed-search","is_error":true}]}','{}'),
  ('00000000-0000-0000-0000-000000000211','migration-fixture',
   '00000000-0000-0000-0000-000000000201','00000000-0000-0000-0000-000000000202',
   'historical-new-sequence','+15555550199','+15555550100',now()-interval '1 day',
   now()-interval '23 hours','COMPLETED',3,'INDETERMINATE',
   '{"items":[{"type":"message","role":"user","content":["Synthetic"]}]}',
   '{"toolExecutions":[{"callId":"patient","toolName":"add_patient","status":"success"},{"callId":"search","toolName":"get_availability","status":"success"}]}');
 `); err != nil {
		t.Fatal(err)
	}
	var searched int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_interactions WHERE booking_searched`).Scan(&searched); err != nil {
		t.Fatal(err)
	}
	if searched != 6 {
		t.Fatalf("precise-era searched calls = %d, want 6", searched)
	}
	var group string
	if err := pool.QueryRow(ctx, `SELECT booking_patient_group FROM ai_interactions WHERE source_call_id='partial'`).Scan(&group); err != nil {
		t.Fatal(err)
	}
	if group != "new" {
		t.Fatalf("precise-era partial group = %q, want new", group)
	}
	var precise bool
	if err := pool.QueryRow(ctx, `SELECT booking_search_precise, booking_patient_group FROM ai_interactions WHERE source_call_id='versioned-success-without-invocation'`).Scan(&precise, &group); err != nil {
		t.Fatal(err)
	}
	if !precise || group != "existing" {
		t.Fatalf("precise-era versioned success = precise %v, group %q; want true, existing", precise, group)
	}
	if err := migrations.Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_interactions WHERE booking_searched`).Scan(&searched); err != nil {
		t.Fatal(err)
	}
	if searched != 4 {
		t.Fatalf("completed booking searches = %d, want 4", searched)
	}
	var appointmentChanges int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_interactions WHERE source_call_id IN ('reschedule', 'cancellation') AND booking_searched`).Scan(&appointmentChanges); err != nil {
		t.Fatal(err)
	}
	if appointmentChanges != 0 {
		t.Fatalf("appointment-change calls in conversion denominator = %d, want 0", appointmentChanges)
	}
	if err := pool.QueryRow(ctx, `SELECT booking_patient_group FROM ai_interactions WHERE source_call_id='partial'`).Scan(&group); err != nil {
		t.Fatal(err)
	}
	if group != "existing" {
		t.Fatalf("restored partial group = %q, want existing", group)
	}
	if err := pool.QueryRow(ctx, `SELECT booking_patient_group FROM ai_interactions WHERE source_call_id='new-sequence'`).Scan(&group); err != nil {
		t.Fatal(err)
	}
	if group != "new" {
		t.Fatalf("new-patient sequence group = %q, want new", group)
	}
	if err := pool.QueryRow(ctx, `SELECT booking_patient_group FROM ai_interactions WHERE source_call_id='historical-new-sequence'`).Scan(&group); err != nil {
		t.Fatal(err)
	}
	if group != "new" {
		t.Fatalf("historical new-patient sequence group = %q, want new", group)
	}
	var invalidSearches int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_interactions WHERE source_call_id IN ('failed-search', 'versioned-blocked') AND booking_searched`).Scan(&invalidSearches); err != nil {
		t.Fatal(err)
	}
	if invalidSearches != 0 {
		t.Fatalf("failed or incomplete calls in conversion denominator = %d, want 0", invalidSearches)
	}
	if _, err := pool.Exec(ctx, `UPDATE ai_interactions SET transcript='{"items":[{"type":"function_call","name":"get_availability","call_id":"search"},{"type":"function_call_output","call_id":"search","is_error":"false"}]}' WHERE source_call_id='failed-search'`); err != nil {
		t.Fatal(err)
	}
	var malformedSearched bool
	if err := pool.QueryRow(ctx, `SELECT booking_searched FROM ai_interactions WHERE source_call_id='failed-search'`).Scan(&malformedSearched); err != nil || malformedSearched {
		t.Fatalf("malformed output counted as successful: %v, error %v", malformedSearched, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE ai_interactions SET transcript='{"items":[{"type":"function_call","name":"get_availability","call_id":"search"},{"type":"function_call_output","call_id":"search","is_error":false},{"type":"function_call","name":"add_patient","call_id":"patient"}]}' WHERE source_call_id='booking'`); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT booking_patient_group FROM ai_interactions WHERE source_call_id='booking'`).Scan(&group); err != nil || group != "existing" {
		t.Fatalf("later patient tool changed prior search group: %q, error %v", group, err)
	}
	var unclassifiedSearches int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_interactions WHERE booking_searched AND booking_patient_group NOT IN ('new', 'existing')`).Scan(&unclassifiedSearches); err != nil {
		t.Fatal(err)
	}
	if unclassifiedSearches != 0 {
		t.Fatalf("unclassified completed searches = %d, want 0", unclassifiedSearches)
	}
	var invocation bool
	if err := pool.QueryRow(ctx, `SELECT booking_searched, booking_patient_group FROM ai_interactions WHERE source_call_id='versioned-success-without-invocation'`).Scan(&invocation, &group); err != nil {
		t.Fatal(err)
	}
	if invocation || group != "unknown" {
		t.Fatalf("restored versioned success = searched %v, group %q; want false, unknown", invocation, group)
	}
}
