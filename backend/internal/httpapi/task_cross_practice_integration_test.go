package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/api"
	"github.com/chasef07/acuity_product/backend/internal/httpapi"
	"github.com/chasef07/acuity_product/backend/internal/testaccess"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/google/uuid"
)

func TestTaskHTTPInterfaceDeniesAnotherPracticesTasks(t *testing.T) {
	db := testdb.Open(t)
	pool := db.Owner
	ctx := context.Background()
	now := time.Date(2026, time.July, 30, 12, 0, 0, 0, time.UTC)
	accessModule := access.New(db.As(testdb.Portal), func() time.Time { return now })
	if _, err := access.New(pool, func() time.Time { return now }).Provision(ctx, access.Provisioning{
		Environment: "test",
		RequestedBy: "cross-practice-task-http-test",
		Practices: []access.PracticeProvision{
			{
				Key:  "owning-practice",
				Name: "Owning Practice",
				Locations: []access.LocationProvision{{
					Key:             "owning-location",
					Name:            "Owning Location",
					AbitaOfficeKeys: []string{"owning-office"},
				}},
				AccessGrants: []access.AccessGrantProvision{{
					Key:           "owning-staff",
					Email:         "owner@synthetic.test",
					Role:          access.RoleStaff,
					LocationScope: access.LocationScopeAll,
				}},
			},
			{
				Key:       "foreign-practice",
				Name:      "Foreign Practice",
				Locations: []access.LocationProvision{{Key: "foreign-location", Name: "Foreign Location"}},
				AccessGrants: []access.AccessGrantProvision{{
					Key:           "foreign-admin",
					Email:         "foreign@synthetic.test",
					Role:          access.RoleAdmin,
					LocationScope: access.LocationScopeAll,
				}},
			},
		},
	}); err != nil {
		t.Fatalf("provision cross-practice Task fixture: %v", err)
	}
	owner := access.Identity{Subject: "owning-staff-subject", Email: "owner@synthetic.test", EmailVerified: true}
	foreign := access.Identity{Subject: "foreign-admin-subject", Email: "foreign@synthetic.test", EmailVerified: true}
	owning := testaccess.Activate(t, accessModule, owner)
	testaccess.Activate(t, accessModule, foreign)

	workModule := work.New(db.As(testdb.Portal), accessModule, func() time.Time { return now })
	createTask := func(key string) work.Task {
		t.Helper()
		task, _, err := workModule.CreateAITask(ctx, work.CreateAITaskCommand{
			Service: access.ServiceIdentity{
				Subject:       "synthetic-agent",
				PracticeID:    owning.Practice.ID,
				LocationScope: access.LocationScopeAll,
				Capabilities:  []access.ServiceCapability{access.ServiceCapabilityCreateTask},
			},
			OfficeKey:      "owning-office",
			OfficePhone:    "+12025550100",
			SourceCallID:   key,
			IdempotencyKey: key,
			Phone:          "+12025550123",
			Summary:        "Synthetic " + key,
			Message:        "Synthetic follow-up",
			Category:       work.TaskCategoryMedication,
			Urgency:        work.TaskUrgencyNormal,
		})
		if err != nil {
			t.Fatalf("create %s Task: %v", key, err)
		}
		return task
	}
	open := createTask("open-task")
	closed := createTask("closed-task")
	closed, err := workModule.CompleteTask(ctx, work.CompleteTaskCommand{Identity: owner, TaskID: closed.ID, ExpectedVersion: closed.Version, Reason: work.CloseReasonDone})
	if err != nil {
		t.Fatalf("close fixture Task: %v", err)
	}

	handler, err := newPortalHandler(
		t,
		httpapi.Config{AllowedOrigins: []string{"http://localhost:3000"}, AcquireTimeout: 500 * time.Millisecond, RequestTimeout: 5 * time.Second},
		db.As(testdb.Portal),
		accessModule,
		staticAuthenticator{"owner-token": owner, "foreign-token": foreign},
	)
	if err != nil {
		t.Fatalf("new cross-practice Task HTTP adapter: %v", err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	readAs := func(token string, task work.Task) (int, api.Task) {
		t.Helper()
		response := request(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+task.ID, token, nil)
		if response.StatusCode != http.StatusOK {
			defer response.Body.Close()
			return response.StatusCode, api.Task{}
		}
		var body api.Task
		decode(t, response, &body)
		return http.StatusOK, body
	}
	if status, _ := readAs("owner-token", open); status != http.StatusOK {
		t.Fatalf("owning staff read = %d, want 200", status)
	}

	encode := func(body map[string]any) []byte {
		encoded, _ := json.Marshal(body)
		return encoded
	}
	missingID := uuid.NewString()
	for _, scenario := range []struct {
		name   string
		method string
		path   string
		body   []byte
	}{
		{"read foreign Task", http.MethodGet, "/v1/tasks/" + open.ID, nil},
		{"rename foreign Task", http.MethodPut, "/v1/tasks/" + open.ID + "/title", encode(map[string]any{"expectedVersion": open.Version, "title": "Foreign rename"})},
		{"complete foreign Task", http.MethodPost, "/v1/tasks/" + open.ID + "/complete", encode(map[string]any{"expectedVersion": open.Version})},
		{"reopen foreign Task", http.MethodPost, "/v1/tasks/" + closed.ID + "/reopen", encode(map[string]any{"expectedVersion": closed.Version})},
		{"read missing Task", http.MethodGet, "/v1/tasks/" + missingID, nil},
		{"rename missing Task", http.MethodPut, "/v1/tasks/" + missingID + "/title", encode(map[string]any{"expectedVersion": 1, "title": "Missing rename"})},
		{"complete missing Task", http.MethodPost, "/v1/tasks/" + missingID + "/complete", encode(map[string]any{"expectedVersion": 1})},
		{"reopen missing Task", http.MethodPost, "/v1/tasks/" + missingID + "/reopen", encode(map[string]any{"expectedVersion": 1})},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			response := request(t, server.Client(), scenario.method, server.URL+scenario.path, "foreign-token", scenario.body)
			defer response.Body.Close()
			if response.StatusCode != http.StatusForbidden {
				t.Fatalf("status = %d, want 403: %s", response.StatusCode, readBody(t, response))
			}
		})
	}

	for _, unchanged := range []struct {
		task  work.Task
		state api.TaskState
	}{{open, api.TaskStateOPEN}, {closed, api.TaskStateCOMPLETED}} {
		status, current := readAs("owner-token", unchanged.task)
		if status != http.StatusOK ||
			current.Version != unchanged.task.Version ||
			current.State != unchanged.state ||
			current.Title != unchanged.task.Title {
			t.Fatalf("denied commands changed Task %s: status=%d %#v", unchanged.task.ID, status, current)
		}
	}
}
