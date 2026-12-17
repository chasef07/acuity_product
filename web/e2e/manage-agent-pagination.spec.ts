import { randomUUID } from "node:crypto"
import { expect, test, type Route } from "@playwright/test"
import type { AgentCall } from "../src/lib/api/generated/types.gen"
import { openAgentPage, signInAs } from "./support"

test("changing call filters cancels old pages without unlocking the current page", async ({ page }) => {
  const call = (phone: string): AgentCall => ({
    id: randomUUID(),
    locationId: randomUUID(),
    phone,
    startedAt: new Date().toISOString(),
    appointmentActions: [],
    transferred: false,
    issueFlagged: false,
  })
  const first = call("+15555550101")
  const stale = call("+15555550102")
  const flagged = call("+15555550103")
  const nextFlagged = call("+15555550104")
  const fresh = call("+15555550105")
  const newest = call("+15555550106")
  const last = call("+15555550107")
  const pending = new Map<string, Route>()
  const pageRequests: string[] = []
  let all = { calls: [first], nextCursor: "all-page-1" }
  await page.route("**/v1/agent-calls/query", async (route) => {
    const body = route.request().postDataJSON()
    if (body.knowledgeGapOnly || body.insuranceGapOnly) {
      await route.fulfill({ json: { calls: [], nextCursor: "" } })
      return
    }
    if (body.cursor) {
      pageRequests.push(body.cursor)
      pending.set(body.cursor, route)
      return
    }
    await route.fulfill({ json: body.flaggedOnly ? { calls: [flagged], nextCursor: "flagged-page" } : all })
  })
  await signInAs(page, "selected@abita.test", "Synthetic Staff")
  await openAgentPage(page, "Calls")
  const more = page.getByRole("button", { name: "Load more calls", exact: true })
  const loading = page.getByRole("button", { name: /Loading…$/ })
  const filter = page.getByRole("button", { name: "Flagged calls", exact: true })
  await more.click()
  await expect.poll(() => pending.has("all-page-1")).toBe(true)
  await filter.click()
  await more.click()
  await expect.poll(() => pending.has("flagged-page")).toBe(true)
  await pending.get("all-page-1")!.fulfill({ json: { calls: [stale], nextCursor: "" } })
  await expect(loading).toBeDisabled()
  await expect(more).toHaveCount(0)
  await pending.get("flagged-page")!.fulfill({ json: { calls: [nextFlagged], nextCursor: "" } })
  await expect(page.getByRole("button", { name: /Open call from/ })).toHaveCount(2)
  expect(pageRequests.filter(cursor => cursor === "flagged-page")).toHaveLength(1)

  all = { calls: [fresh], nextCursor: "all-page-2" }
  await filter.click()
  await expect(page.getByRole("button", { name: /Open call from \(555\) 555-0105/ })).toBeVisible()
  await more.click()
  await expect.poll(() => pending.has("all-page-2")).toBe(true)
  all = { calls: [newest], nextCursor: "all-page-3" }
  await filter.click()
  await expect(page.getByRole("button", { name: /Open call from \(555\) 555-0103/ })).toBeVisible()
  await filter.click()
  await expect(page.getByRole("button", { name: /Open call from \(555\) 555-0106/ })).toBeVisible()
  await pending.get("all-page-2")!.fulfill({ json: { calls: [stale], nextCursor: "" } })
  await more.click()
  await expect.poll(() => pending.has("all-page-3")).toBe(true)
  await pending.get("all-page-3")!.fulfill({ json: { calls: [last], nextCursor: "" } })
  await expect(page.getByRole("button", { name: /Open call from \(555\) 555-0107/ })).toBeVisible()
  await expect(page.getByRole("button", { name: /Open call from/ })).toHaveCount(2)
})
