package httpapi

import "context"

type GoogleCallerIdentity = googleCallerIdentity

type googleValidatorFunc func(context.Context, string, string) (googleCallerIdentity, error)

func (validate googleValidatorFunc) Validate(ctx context.Context, token, audience string) (googleCallerIdentity, error) {
	return validate(ctx, token, audience)
}

func NewSignUpEligibilityAuthorizerWithValidator(
	audience string,
	serviceAccount string,
	validate func(context.Context, string, string) (GoogleCallerIdentity, error),
) *SignUpEligibilityAuthorizer {
	return newSignUpEligibilityAuthorizer(audience, serviceAccount, googleValidatorFunc(validate))
}
