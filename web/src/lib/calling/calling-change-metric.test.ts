import assert from "node:assert/strict"
import test from "node:test"

import type { CallingState } from "../api/generated/types.gen.ts"
import { createCallingChangeMetric } from "./calling-change-metric.ts"

const covered = { hidden: false, covered: true }

test("a hint that trails the poll that found the change is late, not missed, and credits only that change", () => {
  const metric = createCallingChangeMetric()
  metric.observe(metric.beginRead(0, covered), idle())

  metric.observe(metric.beginRead(10_000, covered), ringing())
  metric.signal("hint", 10_150)
  const next = metric.beginRead(10_250, covered)
  metric.observe(next, idle())
  assert.equal(next.report, "discovery=late_hint;hints=covered;tab=visible;offer=ringing")
  assert.equal(
    metric.beginRead(12_251, covered).report,
    "discovery=missed;hints=covered;tab=visible;offer=ringing",
  )

  const inFlight = metric.beginRead(20_000, covered)
  metric.signal("hint", 20_050)
  metric.observe(inFlight, ringing())
  assert.equal(
    metric.beginRead(20_500, covered).report,
    "discovery=late_hint;hints=covered;tab=visible;offer=ringing",
  )
})

function idle(softphone: Partial<CallingState["softphone"]> = {}): CallingState {
  return {
    softphone: {
      sessionId: "session-1",
      leaseExpiresAt: "2026-08-27T00:01:00Z",
      owner: true,
      available: false,
      activeCallId: "",
      pendingOutcomeCallId: "",
      ...softphone,
    },
    ringing: [],
    staffTransfers: [],
    callingPracticeIds: ["practice-1"],
  }
}

function ringing(): CallingState {
  return {
    ...idle(),
    ringing: [{
      callId: "call-1",
      callLegId: "leg-1",
      mediaToken: "media-1",
      practiceId: "practice-1",
      locationId: "location-1",
      locationName: "Main",
      displayName: "Caller",
      phone: "",
      transferReason: "",
      state: "RINGING",
      version: 1,
      createdAt: "2026-08-27T00:00:00Z",
      deadline: "2026-08-27T00:00:20Z",
      offerKind: "INBOUND_OFFER",
      staffTransferId: "",
      originatorEmail: "",
      handoffNote: "",
    }],
  }
}
