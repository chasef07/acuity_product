package httpapi_test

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
	"github.com/chasef07/acuity_product/backend/internal/httpapi"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/interaction"
	"github.com/chasef07/acuity_product/backend/internal/messaging"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/chasef07/acuity_product/backend/internal/workspace"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

const (
	signUpAudience        = "https://api.synthetic.test"
	allowedWebCaller      = "web-runtime@synthetic-project.iam.gserviceaccount.com"
	googleIssuer          = "https://accounts.google.com"
	eligibleSignUpEmail   = "eligible@synthetic.test"
	unknownSignUpEmail    = "unknown@synthetic.test"
	allowedCallerToken    = "allowed-caller-id-token"
	otherCallerToken      = "other-caller-id-token"
	unverifiedCallerToken = "unverified-caller-id-token"
	foreignIssuerToken    = "foreign-issuer-id-token"
	stalledCallerToken    = "stalled-caller-id-token"
)

func syntheticGoogleValidator(t *testing.T) func(context.Context, string, string) (httpapi.GoogleCallerIdentity, error) {
	return func(ctx context.Context, token, audience string) (httpapi.GoogleCallerIdentity, error) {
		if audience != signUpAudience {
			t.Errorf("ID token audience = %q, want %q", audience, signUpAudience)
			return httpapi.GoogleCallerIdentity{}, errors.New("audience mismatch")
		}
		switch token {
		case allowedCallerToken:
			return httpapi.GoogleCallerIdentity{Issuer: googleIssuer, Email: allowedWebCaller, EmailVerified: true}, nil
		case otherCallerToken:
			return httpapi.GoogleCallerIdentity{Issuer: googleIssuer, Email: "other-runtime@synthetic-project.iam.gserviceaccount.com", EmailVerified: true}, nil
		case unverifiedCallerToken:
			return httpapi.GoogleCallerIdentity{Issuer: googleIssuer, Email: allowedWebCaller}, nil
		case stalledCallerToken:
			if _, bounded := ctx.Deadline(); !bounded {
				t.Error("ID token validation ran without a deadline")
				return httpapi.GoogleCallerIdentity{}, errors.New("unbounded validation")
			}
			<-ctx.Done()
			return httpapi.GoogleCallerIdentity{}, ctx.Err()
		case foreignIssuerToken:
			return httpapi.GoogleCallerIdentity{Issuer: "https://issuer.synthetic.test", Email: allowedWebCaller, EmailVerified: true}, nil
		}
		return httpapi.GoogleCallerIdentity{}, errors.New("invalid ID token")
	}
}

func TestSignUpEligibilityRequiresTheAllowedWebCallerOnlyWhenConfigured(t *testing.T) {
	db := testdb.Open(t)
	pool := db.Owner
	now := time.Date(2026, time.July, 30, 12, 0, 0, 0, time.UTC)
	accessModule := access.New(db.As(testdb.Portal), func() time.Time { return now })
	if _, err := access.New(pool, func() time.Time { return now }).Provision(context.Background(), access.Provisioning{
		Environment: "test",
		RequestedBy: "sign-up-caller-test",
		Practices: []access.PracticeProvision{{
			Key:       "sign-up-practice",
			Name:      "Sign-up Practice",
			Locations: []access.LocationProvision{{Key: "sign-up-location", Name: "Sign-up Location"}},
			AccessGrants: []access.AccessGrantProvision{{
				Key:           "sign-up-staff",
				Email:         eligibleSignUpEmail,
				Role:          access.RoleStaff,
				LocationScope: access.LocationScopeAll,
			}},
		}},
	}); err != nil {
		t.Fatalf("provision sign-up fixture: %v", err)
	}
	serviceAuthenticator, err := access.NewServiceAuthenticator(access.ServiceCredential{
		Token: "unused-service-token",
		Identity: access.ServiceIdentity{
			Subject:       "unused-service",
			PracticeID:    "00000000-0000-0000-0000-000000000001",
			LocationScope: access.LocationScopeAll,
			Capabilities:  []access.ServiceCapability{access.ServiceCapabilityCreateTask},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	portal := func(allowedServiceAccount string) *httptest.Server {
		t.Helper()
		portalPool := db.As(testdb.Portal)
		handler, err := httpapi.NewPortal(
			httpapi.Config{AllowedOrigins: []string{"http://localhost:3000"}, AcquireTimeout: 500 * time.Millisecond},
			portalPool,
			httpapi.PortalDependencies{
				Access:               accessModule,
				Authenticator:        staticAuthenticator{},
				Calling:              humancalling.New(portalPool, accessModule, httpCallingProvider{}, humancalling.Config{}, nil),
				Interactions:         interaction.New(portalPool, accessModule, nil),
				Messaging:            messaging.New(portalPool, accessModule, work.New(portalPool, accessModule, nil), nil, messaging.Config{}, nil),
				Work:                 work.New(portalPool, accessModule, nil),
				Workspace:            workspace.New(portalPool, accessModule),
				ServiceAuthenticator: serviceAuthenticator,
				SignUpCallers: httpapi.NewSignUpEligibilityAuthorizerWithValidator(
					signUpAudience, allowedServiceAccount, syntheticGoogleValidator(t),
				),
			},
		)
		if err != nil {
			t.Fatalf("new sign-up HTTP adapter: %v", err)
		}
		server := httptest.NewServer(handler)
		t.Cleanup(server.Close)
		return server
	}
	open := portal("")
	enforced := portal(allowedWebCaller)

	for _, scenario := range []struct {
		name   string
		server *httptest.Server
		token  string
		email  string
		want   int
		within time.Duration
	}{
		{"unenforced accepts a call without a token", open, "", eligibleSignUpEmail, http.StatusNoContent, 0},
		{"unenforced ignores an invalid token", open, "not-a-google-token", eligibleSignUpEmail, http.StatusNoContent, 0},
		{"unenforced still denies an unknown email", open, "", unknownSignUpEmail, http.StatusForbidden, 0},
		{"enforced rejects a call without a token", enforced, "", eligibleSignUpEmail, http.StatusUnauthorized, 0},
		{"enforced rejects an invalid token", enforced, "not-a-google-token", eligibleSignUpEmail, http.StatusUnauthorized, 0},
		{"enforced rejects another service account", enforced, otherCallerToken, eligibleSignUpEmail, http.StatusUnauthorized, 0},
		{"enforced rejects an unverified email claim", enforced, unverifiedCallerToken, eligibleSignUpEmail, http.StatusUnauthorized, 0},
		{"enforced rejects a non-Google issuer", enforced, foreignIssuerToken, eligibleSignUpEmail, http.StatusUnauthorized, 0},
		{"enforced hides unknown emails from unauthenticated callers", enforced, "", unknownSignUpEmail, http.StatusUnauthorized, 0},
		{"enforced admits the web caller for an eligible email", enforced, allowedCallerToken, eligibleSignUpEmail, http.StatusNoContent, 0},
		{"enforced web caller still sees an unknown email denied", enforced, allowedCallerToken, unknownSignUpEmail, http.StatusForbidden, 0},
		{"unenforced continues the lookup when validation stalls", open, stalledCallerToken, eligibleSignUpEmail, http.StatusNoContent, time.Second},
		{"unenforced still denies an unknown email when validation stalls", open, stalledCallerToken, unknownSignUpEmail, http.StatusForbidden, time.Second},
		{"enforced rejects when validation stalls", enforced, stalledCallerToken, eligibleSignUpEmail, http.StatusUnauthorized, 2 * time.Second},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			body, _ := json.Marshal(api.SignUpEligibilityRequest{Email: openapi_types.Email(scenario.email)})
			started := time.Now()
			response := request(t, scenario.server.Client(), http.MethodPost,
				scenario.server.URL+"/v1/access/sign-up-eligibility", scenario.token, body)
			elapsed := time.Since(started)
			defer response.Body.Close()
			if scenario.within > 0 && elapsed > scenario.within {
				t.Fatalf("response took %s, want within %s", elapsed, scenario.within)
			}
			if response.StatusCode != scenario.want {
				t.Fatalf("status = %d, want %d: %s", response.StatusCode, scenario.want, readBody(t, response))
			}
		})
	}
}
