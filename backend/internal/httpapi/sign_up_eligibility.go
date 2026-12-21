package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/api"
	"google.golang.org/api/idtoken"
)

const (
	googleServiceAccountIssuer     = "https://accounts.google.com"
	signUpCallerObserveTimeout     = 500 * time.Millisecond
	signUpCallerEnforcementTimeout = 1500 * time.Millisecond
)

type googleCallerIdentity struct {
	Issuer        string
	Email         string
	EmailVerified bool
}

type googleIDTokenValidator interface {
	Validate(context.Context, string, string) (googleCallerIdentity, error)
}

type googleOIDCValidator struct{}

func (googleOIDCValidator) Validate(ctx context.Context, token, audience string) (googleCallerIdentity, error) {
	payload, err := idtoken.Validate(ctx, token, audience)
	if err != nil {
		return googleCallerIdentity{}, err
	}
	email, _ := payload.Claims["email"].(string)
	emailVerified, _ := payload.Claims["email_verified"].(bool)
	return googleCallerIdentity{
		Issuer:        payload.Issuer,
		Email:         email,
		EmailVerified: emailVerified,
	}, nil
}

type SignUpEligibilityAuthorizer struct {
	audience       string
	serviceAccount string
	validator      googleIDTokenValidator
}

func NewSignUpEligibilityAuthorizer(audience, serviceAccount string) *SignUpEligibilityAuthorizer {
	return newSignUpEligibilityAuthorizer(audience, serviceAccount, googleOIDCValidator{})
}

func newSignUpEligibilityAuthorizer(
	audience string,
	serviceAccount string,
	validator googleIDTokenValidator,
) *SignUpEligibilityAuthorizer {
	return &SignUpEligibilityAuthorizer{
		audience:       audience,
		serviceAccount: strings.TrimSpace(serviceAccount),
		validator:      validator,
	}
}

func (a *SignUpEligibilityAuthorizer) Enforced() bool {
	return a != nil && a.serviceAccount != ""
}

type signUpCallerCheck struct {
	tokenPresent bool
	googleSigned bool
	allowed      bool
}

func (a *SignUpEligibilityAuthorizer) inspect(r *http.Request) signUpCallerCheck {
	const bearerPrefix = "Bearer "
	authorization := r.Header.Get("Authorization")
	if !strings.HasPrefix(authorization, bearerPrefix) {
		return signUpCallerCheck{}
	}
	token := strings.TrimPrefix(authorization, bearerPrefix)
	if token == "" || strings.Contains(token, " ") {
		return signUpCallerCheck{}
	}
	check := signUpCallerCheck{tokenPresent: true}
	if a == nil || a.validator == nil || a.audience == "" {
		return check
	}
	timeout := signUpCallerObserveTimeout
	if a.Enforced() {
		timeout = signUpCallerEnforcementTimeout
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	identity, err := a.validator.Validate(ctx, token, a.audience)
	if err != nil || ctx.Err() != nil {
		return check
	}
	check.googleSigned = identity.Issuer == googleServiceAccountIssuer && identity.EmailVerified
	check.allowed = check.googleSigned && a.serviceAccount != "" && identity.Email == a.serviceAccount
	return check
}

func (server *Server) signUpCallerAllowed(w http.ResponseWriter, r *http.Request) bool {
	check := server.signUpCallers.inspect(r)
	if !server.signUpCallers.Enforced() {
		slog.Info(
			"sign_up_eligibility_caller",
			"enforced", false,
			"token_present", check.tokenPresent,
			"google_signed", check.googleSigned,
		)
		return true
	}
	if !check.allowed {
		slog.Warn(
			"sign_up_eligibility_caller_rejected",
			"token_present", check.tokenPresent,
			"google_signed", check.googleSigned,
		)
		server.writeError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "A valid credential is required.", false)
		return false
	}
	return true
}

func (server *Server) InspectSignUpEligibility(w http.ResponseWriter, r *http.Request) {
	if !server.portalOnly(w, r) {
		return
	}
	if !server.signUpCallerAllowed(w, r) {
		return
	}
	var body api.SignUpEligibilityRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	if err := server.access.InspectSignUpEligibility(ctx, string(body.Email)); err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
