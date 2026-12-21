type EligibilityRequest = typeof fetch
type IdentityToken = () => Promise<string | undefined>

type SignUpEligibility = {
  email: string
  portalAPIURL: string
  identityToken?: IdentityToken
  request?: EligibilityRequest
}

type UserEligibilityGate = {
  portalAPIURL: string
  identityToken?: IdentityToken
  request?: EligibilityRequest
}

export function createUserEligibilityGate({
  portalAPIURL,
  identityToken,
  request = fetch,
}: UserEligibilityGate) {
  return async (user: { email: string }): Promise<boolean> =>
    isSignUpEligible({
      email: user.email,
      portalAPIURL,
      identityToken,
      request,
    })
}

export async function isSignUpEligible({
  email,
  portalAPIURL,
  identityToken,
  request = fetch,
}: SignUpEligibility): Promise<boolean> {
  const headers: Record<string, string> = { "content-type": "application/json" }
  const token = await identityToken?.().catch(() => undefined)
  if (token) headers.authorization = `Bearer ${token}`
  const response = await request(
    `${portalAPIURL}/v1/access/sign-up-eligibility`,
    {
      method: "POST",
      headers,
      body: JSON.stringify({ email }),
      signal: AbortSignal.timeout(2_000),
    }
  ).catch(() => undefined)

  return response?.ok === true
}
