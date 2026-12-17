package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/api"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/interaction"
	"github.com/chasef07/acuity_product/backend/internal/messaging"
	"github.com/chasef07/acuity_product/backend/internal/work"
)

func TestDomainErrorResponses(t *testing.T) {
	const (
		invalid     = "The request is invalid."
		denied      = "The requested access is not available."
		unavailable = "A required dependency is unavailable."
	)
	server := &Server{}
	for _, scenario := range []struct {
		name    string
		err     error
		status  int
		code    string
		message string
	}{
		{"access denied", access.ErrDenied, 403, "ACCESS_DENIED", denied},
		{"access location conflict", access.ErrLocationConflict, 409, "LOCATION_CONFLICT", "This Location key already belongs to a Location with a different name."},
		{"calling occupied", humancalling.ErrOccupied, 409, "CALL_OCCUPIED", "Another Call is pending or active."},
		{"calling ineligible", humancalling.ErrIneligible, 403, "ACCESS_DENIED", denied},
		{"calling expired", humancalling.ErrExpired, 409, "CALL_CONFLICT", "The Call state changed. Refresh and try again."},
		{"work denied", work.ErrDenied, 403, "ACCESS_DENIED", denied},
		{"work conflict", work.ErrConflict, 409, "TASK_CONFLICT", "The Task state changed. Refresh and try again."},
		{"interaction conflict", interaction.ErrConflict, 409, "INTERACTION_CONFLICT", "The source call conflicts with the stored Interaction."},
		{"messaging blocked", messaging.ErrBlocked, 409, "MESSAGE_BLOCKED", "This conversation has opted out of outbound Messages."},
		{"messaging conflict", messaging.ErrConflict, 409, "MESSAGE_CONFLICT", "The Message state changed. Refresh and try again."},
		{"unknown error", errors.New("synthetic outage"), 503, "UNAVAILABLE", unavailable},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			for _, err := range []error{scenario.err, fmt.Errorf("wrapped: %w", scenario.err)} {
				response := httptest.NewRecorder()
				server.writeDomainError(response, httptest.NewRequest(http.MethodPost, "/", nil), err)
				var envelope api.ErrorEnvelope
				if decodeErr := json.Unmarshal(response.Body.Bytes(), &envelope); decodeErr != nil {
					t.Fatalf("decode response: %v", decodeErr)
				}
				if response.Code != scenario.status || envelope.Error.Code != scenario.code ||
					envelope.Error.Message != scenario.message ||
					envelope.Error.Retryable != (scenario.status == http.StatusServiceUnavailable) {
					t.Fatalf("%v answered %d %+v", err, response.Code, envelope.Error)
				}
			}
		})
	}
}
