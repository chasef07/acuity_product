type TokenRequest = typeof fetch

type GoogleIdentityTokenSource = {
  audience: string
  request?: TokenRequest
  onCloudRun?: () => boolean
  now?: () => number
}

const metadataIdentityURL =
  "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/identity"
const refreshBeforeExpiryMilliseconds = 5 * 60_000

export function createGoogleIdentityTokenSource({
  audience,
  request = fetch,
  onCloudRun = () => Boolean(process.env.K_SERVICE),
  now = Date.now,
}: GoogleIdentityTokenSource): () => Promise<string | undefined> {
  let cached: { token: string; refreshAt: number } | undefined

  return async () => {
    if (!onCloudRun()) return undefined
    if (cached && now() < cached.refreshAt) return cached.token

    const url = new URL(metadataIdentityURL)
    url.searchParams.set("audience", audience)
    url.searchParams.set("format", "full")
    const response = await request(url, {
      headers: { "Metadata-Flavor": "Google" },
      signal: AbortSignal.timeout(1_000),
    }).catch(() => undefined)
    if (!response?.ok) return undefined
    const token = (await response.text().catch(() => "")).trim()
    const expiresAt = tokenExpiry(token)
    if (!expiresAt) return undefined
    cached = { token, refreshAt: expiresAt - refreshBeforeExpiryMilliseconds }
    return token
  }
}

function tokenExpiry(token: string): number | undefined {
  const payload = token.split(".")[1]
  if (!payload) return undefined
  try {
    const claims = JSON.parse(Buffer.from(payload, "base64url").toString("utf8")) as {
      exp?: unknown
    }
    return typeof claims.exp === "number" ? claims.exp * 1_000 : undefined
  } catch {
    return undefined
  }
}
