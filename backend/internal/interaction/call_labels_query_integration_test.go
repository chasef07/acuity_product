package interaction

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/testaccess"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
)

func TestCallLabelsQueriesFilterBeforePaginationAndPreserveScope(t *testing.T) {
	db := testdb.Open(t)
	pool := db.Owner
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	am := access.New(db.As(testdb.Portal), func() time.Time { return now })
	staff := access.Identity{Subject: "labels-staff", Email: "staff@labels.test", EmailVerified: true}
	operator := access.Identity{Subject: "labels-operator", Email: "operator@labels.test", EmailVerified: true}
	_, err := access.New(pool, func() time.Time { return now }).Provision(ctx, access.Provisioning{Environment: "test", RequestedBy: "test", PlatformOperators: []string{operator.Email}, Practices: []access.PracticeProvision{{Key: "labels", Name: "Synthetic Practice", Locations: []access.LocationProvision{{Key: "allowed", Name: "Allowed"}, {Key: "denied", Name: "Denied"}}, AccessGrants: []access.AccessGrantProvision{{Key: "staff", Email: staff.Email, Role: access.RoleStaff, LocationScope: access.LocationScopeSelected, SelectedLocationKeys: []string{"allowed"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	testaccess.Activate(t, am, staff)
	testaccess.Activate(t, am, operator)
	var practice, allowed, denied string
	if err := pool.QueryRow(ctx, `SELECT p.id::text, max(l.id::text) FILTER(WHERE l.provisioning_key='allowed'), max(l.id::text) FILTER(WHERE l.provisioning_key='denied') FROM access_practices p JOIN access_locations l ON l.practice_id=p.id WHERE p.provisioning_key='labels' GROUP BY p.id`).Scan(&practice, &allowed, &denied); err != nil {
		t.Fatal(err)
	}
	insert := func(location, source string, minutes int, intent, outcome string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO ai_interactions(service_subject,practice_id,location_id,source_call_id,phone,office_phone,started_at,ended_at,status,lifecycle_stage) VALUES('agent',$1,$2,$3,'+15555550111','+15555550100',$4,$5,'COMPLETED',3) RETURNING id::text`, practice, location, source, now.Add(-time.Duration(minutes)*time.Minute), now).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if intent != "" {
			if _, err := pool.Exec(ctx, `UPDATE ai_interactions SET closeout_payload=jsonb_build_object('evaluation',jsonb_build_object('classification',jsonb_build_object('version','call-labels-v1','model','typesafe/jev-1.14','status','complete','intent',$2::text,'outcome',$3::text))) WHERE id=$1`, id, intent, outcome); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	legacy := insert(allowed, "legacy", 1, "", "")
	insert(allowed, "different-intent", 2, "insurance_question", "resolved")
	first := insert(allowed, "first-match", 3, "existing_patient_booking", "resolved")
	insert(allowed, "different-outcome", 4, "existing_patient_booking", "abandoned")
	second := insert(allowed, "second-match", 5, "existing_patient_booking", "resolved")
	forbidden := insert(denied, "forbidden", 1, "existing_patient_booking", "resolved")
	m := New(db.As(testdb.Portal), am, func() time.Time { return now })
	cmd := QueryAnalyticsCommand{Identity: staff, PracticeID: practice, Range: AnalyticsRange7Days, Limit: 1, Intent: "existing_patient_booking", Outcome: "resolved"}
	page, err := m.QueryAgentCalls(ctx, QueryAgentCallsCommand{QueryAnalyticsCommand: cmd})
	if err != nil || len(page.Calls) != 1 || page.Calls[0].ID != first || page.NextCursor == "" {
		t.Fatalf("filtered staff first page: %+v %v", page, err)
	}
	if page.Calls[0].Intent == nil || *page.Calls[0].Intent != "existing_patient_booking" || page.Calls[0].Outcome == nil || *page.Calls[0].Outcome != "resolved" || page.Calls[0].LabelingStatus == nil || *page.Calls[0].LabelingStatus != "complete" {
		t.Fatalf("public labels missing: %+v", page.Calls[0])
	}
	cmd.Cursor = page.NextCursor
	page, err = m.QueryAgentCalls(ctx, QueryAgentCallsCommand{QueryAnalyticsCommand: cmd})
	if err != nil || len(page.Calls) != 1 || page.Calls[0].ID != second || page.NextCursor != "" {
		t.Fatalf("filtered staff continuation: %+v %v", page, err)
	}
	changed := cmd
	changed.Outcome = "abandoned"
	if _, err = m.QueryAgentCalls(ctx, QueryAgentCallsCommand{QueryAnalyticsCommand: changed}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("customer cursor reused across outcomes: %v", err)
	}
	changed = cmd
	changed.Intent = "insurance_question"
	if _, err = m.QueryAgentCalls(ctx, QueryAgentCallsCommand{QueryAnalyticsCommand: changed}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("customer cursor reused across intents: %v", err)
	}
	if _, err = m.ReadAgentCall(ctx, staff, forbidden); !errors.Is(err, ErrDenied) {
		t.Fatalf("staff detail scope: %v", err)
	}
	detail, err := m.ReadAgentCall(ctx, staff, first)
	if err != nil || detail.Call.Intent == nil || *detail.Call.Intent != "existing_patient_booking" {
		t.Fatalf("customer detail labels: %+v %v", detail, err)
	}
	raw, _ := json.Marshal(detail)
	if strings.Contains(string(raw), "probabilities") || strings.Contains(string(raw), "promptVersion") || strings.Contains(string(raw), "lastError") {
		t.Fatalf("private labeling evidence leaked: %s", raw)
	}
	old, err := m.ReadAgentCall(ctx, staff, legacy)
	if err != nil || old.Call.Intent != nil || old.Call.Outcome != nil || old.Call.LabelingStatus != nil {
		t.Fatalf("legacy labels fabricated: %+v %v", old, err)
	}
	cmd.Identity = operator
	cmd.Cursor = ""
	cmd.LocationID = allowed
	analytics, err := m.QueryAnalytics(ctx, cmd)
	if err != nil || len(analytics.Calls) != 1 || analytics.Calls[0].ID != first || analytics.NextCursor == "" {
		t.Fatalf("filtered operator first page: %+v %v", analytics, err)
	}
	if analytics.Summary == nil || analytics.Summary.TotalCalls != 5 {
		t.Fatalf("table filters changed full-scope summary: %+v", analytics.Summary)
	}
	if analytics.Calls[0].Intent == nil || *analytics.Calls[0].Intent != "existing_patient_booking" {
		t.Fatalf("operator table labels: %+v", analytics.Calls[0])
	}
	cmd.Cursor = analytics.NextCursor
	analytics, err = m.QueryAnalytics(ctx, cmd)
	if err != nil || len(analytics.Calls) != 1 || analytics.Calls[0].ID != second || analytics.NextCursor != "" {
		t.Fatalf("filtered operator continuation: %+v %v", analytics, err)
	}
	changed = cmd
	changed.Outcome = "abandoned"
	if _, err = m.QueryAnalytics(ctx, changed); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("operator cursor reused across outcomes: %v", err)
	}
	opDetail, err := m.ReadOperatorAnalytics(ctx, operator, first)
	if err != nil || opDetail.Intent == nil || *opDetail.Intent != "existing_patient_booking" || opDetail.Outcome == nil || *opDetail.Outcome != "resolved" {
		t.Fatalf("operator detail labels: %+v %v", opDetail, err)
	}
}
