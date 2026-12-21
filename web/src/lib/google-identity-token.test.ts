import assert from "node:assert/strict"
import test from "node:test"

import { createGoogleIdentityTokenSource } from "./google-identity-token.ts"

function syntheticToken(expiresAtSeconds: number, marker: string): string {
  const encode = (value: object) => Buffer.from(JSON.stringify(value)).toString("base64url")
  return `${encode({ alg: "RS256" })}.${encode({ exp: expiresAtSeconds, marker })}.signature`
}

test("outside Cloud Run no identity token is requested", async () => {
  let requests = 0
  const token = createGoogleIdentityTokenSource({
    audience: "https://api.example",
    onCloudRun: () => false,
    request: async () => {
      requests += 1
      return new Response("unused")
    },
  })

  assert.equal(await token(), undefined)
  assert.equal(requests, 0)
})

test("on Cloud Run the metadata server issues a cached token for the portal audience", async () => {
  let clock = 1_000_000_000_000
  const issued: Array<{ flavor: string | null; url: string }> = []
  const token = createGoogleIdentityTokenSource({
    audience: "https://api.example",
    onCloudRun: () => true,
    now: () => clock,
    request: async (url, init) => {
      issued.push({
        flavor: new Headers(init?.headers).get("metadata-flavor"),
        url: String(url),
      })
      return new Response(syntheticToken(clock / 1_000 + 3_600, `token-${issued.length}`))
    },
  })

  const first = await token()
  assert.equal(await token(), first)
  assert.equal(issued.length, 1)
  assert.deepEqual(issued[0], {
    flavor: "Google",
    url: "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/identity?audience=https%3A%2F%2Fapi.example&format=full",
  })

  clock += 56 * 60_000
  const refreshed = await token()
  assert.equal(issued.length, 2)
  assert.notEqual(refreshed, first)
})

test("a failed or malformed metadata response yields no token", async () => {
  for (const respond of [
    async () => new Response("denied", { status: 403 }),
    async () => new Response("not-a-jwt"),
    async () => {
      throw new Error("metadata server unreachable")
    },
  ]) {
    const token = createGoogleIdentityTokenSource({
      audience: "https://api.example",
      onCloudRun: () => true,
      request: respond,
    })
    assert.equal(await token(), undefined)
  }
})
