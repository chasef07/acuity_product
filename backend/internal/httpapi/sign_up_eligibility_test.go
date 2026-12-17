package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/api"
	"github.com/chasef07/acuity_product/backend/internal/authn"
)

type failingAuthenticator struct{ err error }

func (adapter failingAuthenticator) Authenticate(context.Context, string) (access.Identity, error) {
	return access.Identity{}, adapter.err
}

func TestSigningKeyOutageIsRetryableWhileInvalidCredentialsAreUnauthenticated(t *testing.T) {
	for name, scenario := range map[string]struct {
		err       error
		status    int
		retryable bool
	}{
		"keys unavailable":   {authn.ErrKeysUnavailable, http.StatusServiceUnavailable, true},
		"invalid credential": {authn.ErrInvalidCredential, http.StatusUnauthorized, false},
		"wrapped outage":     {errors.Join(errors.New("fetch"), authn.ErrKeysUnavailable), http.StatusServiceUnavailable, true},
	} {
		server := &Server{role: "portal-api", config: Config{RequestTimeout: time.Second}, authenticator: failingAuthenticator{scenario.err}}
		request := httptest.NewRequest(http.MethodGet, "/v1/access", nil)
		request.Header.Set("Authorization", "Bearer synthetic-token")
		response := httptest.NewRecorder()
		server.withRequestMetadata(api.Handler(server)).ServeHTTP(response, request)
		var envelope api.ErrorEnvelope
		if response.Code != scenario.status || json.Unmarshal(response.Body.Bytes(), &envelope) != nil || envelope.Error.Retryable != scenario.retryable {
			t.Errorf("%s status = %d, body = %s", name, response.Code, response.Body.String())
		}
	}
}
