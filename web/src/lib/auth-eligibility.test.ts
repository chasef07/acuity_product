import assert from "node:assert/strict"
import test from "node:test"

import { createUserEligibilityGate } from "./auth-eligibility.ts"

type Captured = { authorization: string | null; body: string; url: string }

function capture(status: number, requests: Captured[]): typeof fetch {
  return async (url, init) => {
    requests.push({
      authorization: new Headers(init?.headers).get("authorization"),
      body: String(init?.body),
      url: String(url),
    })
    return new Response(null, { status })
  }
}

test("Better Auth user creation is allowed only when Access approves the email", async () => {
  for (const [status, eligible] of [
    [204, true],
    [401, false],
    [403, false],
    [429, false],
    [503, false],
  ] as const) {
    const requests: Captured[] = []
    const gate = createUserEligibilityGate({
      portalAPIURL: "https://portal.example",
      request: capture(status, requests),
    })

    assert.equal(await gate({ email: "staff@example.test" }), eligible, String(status))
    assert.deepEqual(requests, [
      {
        authorization: null,
        body: JSON.stringify({ email: "staff@example.test" }),
        url: "https://portal.example/v1/access/sign-up-eligibility",
      },
    ])
  }
})

test("the web server presents its Google identity token to Access", async () => {
  const requests: Captured[] = []
  const gate = createUserEligibilityGate({
    portalAPIURL: "https://portal.example",
    identityToken: async () => "synthetic.identity.token",
    request: capture(204, requests),
  })

  assert.equal(await gate({ email: "staff@example.test" }), true)
  assert.equal(requests[0]?.authorization, "Bearer synthetic.identity.token")
})

test("an unavailable identity token still asks Access without a credential", async () => {
  for (const identityToken of [
    async () => undefined,
    async () => {
      throw new Error("metadata server unavailable")
    },
  ]) {
    const requests: Captured[] = []
    const gate = createUserEligibilityGate({
      portalAPIURL: "https://portal.example",
      identityToken,
      request: capture(204, requests),
    })

    assert.equal(await gate({ email: "staff@example.test" }), true)
    assert.equal(requests[0]?.authorization, null)
  }
})
