import assert from "node:assert/strict"
import test from "node:test"

import { createMediaReports } from "./media-report.ts"

test("media reports send each reason once, keep a failed read's report first, and stay bounded", () => {
  const reports = createMediaReports()
  assert.equal(reports.take(), undefined)

  reports.add("no_inbound_audio")
  reports.add("attach_failed")
  const first = reports.take()
  assert.equal(first, "reason=no_inbound_audio")
  reports.restore(first)
  assert.equal(reports.take(), "reason=no_inbound_audio")
  assert.equal(reports.take(), "reason=attach_failed")
  assert.equal(reports.take(), undefined)

  for (let count = 0; count < 20; count += 1) reports.add("network")
  let sent = 0
  while (reports.take()) sent += 1
  assert.equal(sent, 8)

  reports.add("provider")
  reports.reset()
  assert.equal(reports.take(), undefined)
})
