import assert from "node:assert/strict"
import test from "node:test"
import { homeDay } from "./home-greeting.ts"

test("Home uses New York midnight, including daylight saving transitions", () => {
  for (const [instant, day] of [
    ["2026-10-18T03:59:59Z", "2026-10-17"],
    ["2026-10-18T04:00:00Z", "2026-10-18"],
    ["2026-03-08T06:59:59Z", "2026-03-08"],
    ["2026-03-08T07:00:00Z", "2026-03-08"],
    ["2026-11-01T05:59:59Z", "2026-11-01"],
    ["2026-11-01T06:00:00Z", "2026-11-01"],
    ["2027-01-01T04:59:59Z", "2026-12-31"],
    ["2027-01-01T05:00:00Z", "2027-01-01"],
  ]) assert.equal(homeDay(new Date(instant)), day)
})
