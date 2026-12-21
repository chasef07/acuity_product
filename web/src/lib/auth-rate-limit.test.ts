import assert from "node:assert/strict"
import test from "node:test"

import { betterAuth } from "better-auth"

import { authRateLimitOptions } from "./auth-rate-limit.ts"

test("the token limit permits ten simultaneous requests for 30 office users", () => {
  assert.deepEqual(authRateLimitOptions(), {
    enabled: true,
    customRules: {
      "/token": { window: 10, max: 300 },
    },
  })
})

test("test-session mode still rate limits Better Auth sign-in", async () => {
  const previous = process.env.AUTH_ALLOW_TEST_SESSION
  process.env.AUTH_ALLOW_TEST_SESSION = "true"
  try {
    const auth = betterAuth({
      baseURL: "http://127.0.0.1:13000",
      secret: "synthetic-rate-limit-secret-0123456789",
      rateLimit: authRateLimitOptions(),
      logger: { disabled: true },
      telemetry: { enabled: false },
    })
    const statuses: number[] = []
    for (let attempt = 0; attempt < 4; attempt += 1) {
      const response = await auth.handler(
        new Request("http://127.0.0.1:13000/api/auth/sign-in/social", {
          method: "POST",
          headers: {
            "content-type": "application/json",
            "x-forwarded-for": "203.0.113.7",
          },
          body: JSON.stringify({ provider: "google" }),
        }),
      )
      statuses.push(response.status)
    }
    assert.equal(statuses.at(-1), 429, statuses.join(","))
    assert.ok(statuses.slice(0, 3).every((status) => status !== 429), statuses.join(","))
  } finally {
    if (previous === undefined) delete process.env.AUTH_ALLOW_TEST_SESSION
    else process.env.AUTH_ALLOW_TEST_SESSION = previous
  }
})
