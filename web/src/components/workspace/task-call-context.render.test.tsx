import assert from "node:assert/strict"
import test from "node:test"
import { renderToStaticMarkup } from "react-dom/server"

import { TaskCallContext } from "./task-call-context.tsx"
import { DataProvider } from "../../lib/data/provider.tsx"
import type { Task } from "../../lib/api/generated/types.gen.ts"

const task: Task = {
  id: "task-1",
  practiceId: "practice-1",
  locationId: "location-1",
  locationName: "Downtown",
  phone: "+15551234567",
  title: "Review booked appointment",
  category: "optical",
  callerName: "Alex Example",
  state: "OPEN",
  origin: "APPOINTMENT_REVIEW",
  urgency: "normal",
  createdBy: { kind: "HUMAN", subject: "user-1" },
  createdAt: "2026-08-30T12:00:00Z",
  version: 1,
  updatedAt: "2026-08-30T12:00:00Z",
  relatedInteractionCount: 0,
  interactions: [],
}

function panel(props: Partial<Parameters<typeof TaskCallContext>[0]>) {
  return renderToStaticMarkup(
    <DataProvider>
      <TaskCallContext
        task={task}
        activeCall={undefined}
        callControlsShowing={false}
        view="task"
        onTaskUpdated={() => {}}
        onReturnToCall={() => {}}
        onOpenTask={() => {}}
        patientTasks={(_, placement) => placement.beside === "task" ? placement.expanded?.content : null}
        {...props}
      />
    </DataProvider>,
  )
}

test("a completed Task names why it closed and who closed it", () => {
  const completed = {
    ...task,
    origin: "ABITA_AI",
    state: "COMPLETED",
    completedAt: "2026-08-30T13:00:00Z",
  } as const
  const staff = { kind: "HUMAN", subject: "user-1", email: "ines@abita.test" } as const
  for (const [closeReason, summary] of [
    ["DONE", "Done, by ines@abita.test"],
    ["NOT_NEEDED", "Not needed, by ines@abita.test"],
    ["UNREACHABLE", "Couldn&#x27;t reach, by ines@abita.test"],
  ] as const) {
    const markup = panel({ task: { ...completed, completedBy: staff, closeReason } })
    assert.ok(markup.includes(summary), `${closeReason} reads "${summary}"`)
    assert.doesNotMatch(markup, /Close as/)
  }
  const expired = panel({
    task: { ...completed, completedBy: { kind: "SERVICE", subject: "task-expiry" }, closeReason: "EXPIRED" },
  })
  assert.ok(expired.includes("Expired, automatically"))
  const anonymous = { kind: "HUMAN", subject: "user-1" } as const
  assert.ok(panel({ task: { ...completed, completedBy: anonymous, closeReason: "NOT_NEEDED" } }).includes("Not needed, by the team"))
  const withoutReason = panel({ task: { ...completed, completedBy: staff } })
  assert.ok(withoutReason.includes("Completed by ines@abita.test"), "a Task closed before reasons were recorded reads as it did")
  assert.doesNotMatch(withoutReason, /undefined/)
  assert.ok(panel({ task: { ...completed, completedBy: anonymous } }).includes("Completed by the team"))
})
