import assert from "node:assert/strict"
import test, { type TestContext } from "node:test"
import { act, type ComponentProps, type ReactNode } from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { JSDOM } from "jsdom"

import type { CallingCall, StaffTaskCloseReason, Task } from "../../lib/api/generated/types.gen.ts"
import { clearAccessToken } from "../../lib/auth-client.ts"
import { DataProvider } from "../../lib/data/provider.tsx"
import { useLiveRefresh } from "../../lib/data/queries.ts"
import { PatientActionsView, PatientIdentityView } from "./patient-bar.tsx"
import { PatientTasksPanelView } from "./patient-tasks-panel.tsx"
import { TaskCallAction } from "./task-call-action.tsx"
import { type PatientTasksPlacement, TaskCallContext } from "./task-call-context.tsx"

const now = Date.parse("2026-08-30T15:00:00Z")

function openTask(name: string, overrides: Partial<Task> = {}): Task {
  return {
    id: `task-${name}`,
    practiceId: "practice-1",
    locationId: "location-north",
    locationName: "North Office",
    phone: "+15551234567",
    title: `Synthetic ${name} request`,
    category: "insurance",
    state: "OPEN",
    origin: "ABITA_AI",
    urgency: "normal",
    createdBy: { kind: "SERVICE", subject: "abita" },
    createdAt: "2026-08-30T12:00:00Z",
    version: 1,
    updatedAt: "2026-08-30T12:00:00Z",
    relatedInteractionCount: 0,
    interactions: [],
    ...overrides,
  }
}

const fiveTasks = [
  openTask("first"),
  openTask("second", { urgency: "high_priority", createdAt: "2026-08-30T14:30:00Z" }),
  openTask("third", { locationId: "location-south", locationName: "South Office", category: "medication" }),
  openTask("fourth", {
    locationId: "location-south",
    locationName: "South Office",
    category: undefined,
    origin: "MISSED_CALL_RECOVERY",
    createdAt: "2026-08-28T12:00:00Z",
  }),
  openTask("fifth", { category: undefined, origin: "INBOUND_MESSAGE_REVIEW" }),
]

const closedTask: Task = {
  ...openTask("closed"),
  state: "COMPLETED",
  closeReason: "NOT_NEEDED",
  completedBy: { kind: "HUMAN", subject: "user-1", email: "ines@abita.test" },
  completedAt: "2026-08-30T13:00:00Z",
  version: 2,
}

type ViewProps = ComponentProps<typeof PatientTasksPanelView>

function ready(
  openTasks: Task[],
  closedToday: Task[] = [],
  rest: { names?: string[]; openTaskCount?: number } = {},
): ViewProps["summary"] {
  return {
    status: "ready",
    data: { names: [], openTasks, openTaskCount: openTasks.length, closedToday, ...rest },
    refreshing: false,
  }
}

function view(overrides: Partial<ViewProps> = {}) {
  return (
    <PatientTasksPanelView
      summary={ready([])}
      completion={{ pending: [], errors: {} }}
      reopening=""
      onComplete={() => {}}
      onOpen={() => {}}
      onReopen={() => {}}
      onRetry={() => {}}
      {...overrides}
    />
  )
}

function rows(markup: string) {
  return markup.split('data-testid="patient-task-row"').slice(1)
}

test("five open Tasks at two offices are all listed in the order given", (t) => {
  t.mock.method(Date, "now", () => now)
  const markup = renderToStaticMarkup(view({ summary: ready(fiveTasks) }))
  const listed = rows(markup)
  assert.match(markup, /<h2[^>]*>Open Tasks<\/h2><span[^>]*>5<\/span>/)
  assert.deepEqual(
    listed.map((row) => /<span class="truncate">([^<]*)<\/span>/.exec(row)?.[1]),
    fiveTasks.map((task) => task.title),
  )
  assert.equal(listed.filter((row) => row.includes("North Office")).length, 3)
  assert.equal(listed.filter((row) => row.includes("South Office")).length, 2)
  assert.match(listed[1], /Urgent/)
  assert.match(listed[3], /Missed-call follow-up · South Office/)
  assert.match(listed[3], />2d<\/time>/)
  assert.match(listed[4], /Incoming text · North Office/)
  assert.doesNotMatch(listed[4], /Mark done|Close as/, "a text review offers no tick or close menu, as in the rail")
  assert.doesNotMatch(listed[4], /<button/, "a text review title is text, because selecting it would close the panel")
  assert.match(listed[4], /Synthetic fifth request/)
  assert.doesNotMatch(markup, /Nothing open/)
})

test("a Task done today is checked and struck through, names its reason and who closed it, and offers Reopen", () => {
  const markup = renderToStaticMarkup(view({
    summary: ready([fiveTasks[0]], [closedTask, { ...closedTask, id: "task-auto", title: "Synthetic expired request", closeReason: "EXPIRED", completedBy: { kind: "SERVICE", subject: "task-expiry" } }]),
    reopenFailure: { taskID: "task-closed", message: "The Task could not be reopened." },
  }))
  const closed = markup.slice(markup.indexOf("Done today"))
  assert.match(closed, /<p class="[^"]*\bline-through\b[^"]*">Synthetic closed request</)
  assert.match(closed, /Not needed, by ines@abita\.test/)
  assert.match(closed, /Expired, automatically/)
  assert.match(closed, /<button[^>]*aria-label="Reopen Task: Synthetic closed request"[^>]*>Reopen<\/button>/)
  assert.match(closed, /role="alert"[^>]*>The Task could not be reopened\./)
})

test("Close all is offered for two or more open Tasks and names how many when the list is capped", () => {
  const closeAll = (markup: string) => new JSDOM(markup).window.document.querySelector('[data-testid="close-all-tasks"]')
  const onCloseAll = () => {}
  assert.equal(closeAll(renderToStaticMarkup(view({ summary: ready([fiveTasks[0]]), onCloseAll }))), null, "one Task needs no Close all")
  assert.equal(closeAll(renderToStaticMarkup(view({ summary: ready(fiveTasks) }))), null, "no handler, no button")
  const all = closeAll(renderToStaticMarkup(view({ summary: ready(fiveTasks), onCloseAll })))
  assert.equal(all?.textContent, "Close all")
  assert.equal(all?.getAttribute("aria-haspopup"), "menu", "it asks why the Tasks closed")
  assert.equal(closeAll(renderToStaticMarkup(view({ summary: ready(fiveTasks, [], { openTaskCount: 12 }), onCloseAll })))?.textContent, "Close these 5")
  const failed = renderToStaticMarkup(view({ summary: ready(fiveTasks), onCloseAll, closeAllFailure: "A Task changed elsewhere, so nothing was closed." }))
  assert.match(failed, /role="alert"[^>]*>A Task changed elsewhere, so nothing was closed\./)
})

test("a selected Task opens in place in the list, and a Task not in the list opens above it", (t) => {
  t.mock.method(Date, "now", () => now)
  const [first, second] = fiveTasks
  const detail = <p>detail of the selected Task</p>
  const inPlace = renderToStaticMarkup(view({ summary: ready(fiveTasks), expanded: { task: second, content: detail } }))
  assert.match(inPlace, /<h2[^>]*>Open Tasks<\/h2><span[^>]*>5<\/span>/)
  assert.equal(rows(inPlace).length, 4, "the selected Task's row gives way to its detail")
  const order = [first.title, "detail of the selected Task", fiveTasks[2].title].map((text) => inPlace.indexOf(text))
  assert.deepEqual([...order].sort((x, y) => x - y), order, "the detail sits where the row was")
  assert.match(inPlace, new RegExp(`data-patient-task-id="${second.id}"[^>]*data-expanded="true"`))

  const completed = { ...first, state: "COMPLETED" as const }
  const above = renderToStaticMarkup(view({ summary: ready(fiveTasks.slice(1)), expanded: { task: completed, content: detail } }))
  assert.equal(rows(above).length, 4)
  assert.ok(above.indexOf("detail of the selected Task") < above.indexOf(second.title), "a Task that left the list stays on top")

  const loading = renderToStaticMarkup(view({ summary: { status: "loading" }, expanded: { task: first, content: detail } }))
  assert.ok(loading.includes("detail of the selected Task"), "the selected Task does not wait for the list")
})

function manyTasks(count: number) {
  return Array.from({ length: count }, (_, index) => openTask(`number ${index + 1}`))
}

test("a long list shows eight rows until asked for all, and says when the server held some back", async (t) => {
  const page = await harness(t)
  const toggle = () => [...page.host.querySelectorAll("button")].find((button) => /^Show /.test(button.textContent ?? ""))
  const shown = () => page.host.querySelectorAll('[data-testid="patient-task-row"]').length

  await page.render(view({ summary: ready(manyTasks(8)) }))
  assert.equal(shown(), 8)
  assert.equal(toggle(), undefined, "eight Tasks need no toggle")

  await page.render(view({ summary: ready(manyTasks(12)) }))
  assert.equal(shown(), 8)
  assert.equal(toggle()?.textContent, "Show all 12")
  assert.doesNotMatch(page.host.textContent ?? "", /Showing/)
  await act(async () => toggle()!.click())
  assert.equal(shown(), 12)
  assert.equal(toggle()?.textContent, "Show fewer")
  assert.doesNotMatch(page.host.textContent ?? "", /Showing/, "nothing is held back when every Task was returned")
  await act(async () => toggle()!.click())
  assert.equal(shown(), 8)

  await page.render(view({ summary: ready(manyTasks(50), [], { openTaskCount: 63 }) }))
  assert.match(page.host.innerHTML, /<h2[^>]*>Open Tasks<\/h2><span[^>]*>63<\/span>/)
  assert.equal(shown(), 8)
  assert.equal(toggle()?.textContent, "Show 50 of 63")
  await act(async () => toggle()!.click())
  assert.equal(shown(), 50)
  assert.equal(toggle()?.textContent, "Show fewer")
  assert.match(page.host.textContent ?? "", /Showing 50 of 63/)
  assert.doesNotMatch(page.host.textContent ?? "", /\ball\b/i, "a capped list never claims to be all of them")
  await act(async () => toggle()!.click())
})

test("on a call the titles are text, and the call's own Task comes first with its marker", (t) => {
  t.mock.method(Date, "now", () => now)
  const markup = renderToStaticMarkup(view({ summary: ready(fiveTasks), callTaskID: "task-fourth", onOpen: undefined }))
  const listed = rows(markup)
  assert.deepEqual(
    listed.map((row) => /<span class="truncate">([^<]*)<\/span>/.exec(row)?.[1]),
    [fiveTasks[3], fiveTasks[0], fiveTasks[1], fiveTasks[2], fiveTasks[4]].map((task) => task.title),
  )
  assert.match(listed[0], />This call</)
  assert.equal(listed.filter((row) => row.includes("This call")).length, 1)
  assert.doesNotMatch(markup, /aria-label="Open Task:/, "nothing in the list navigates away from the call")
  assert.match(listed[0], /aria-label="Mark done: Synthetic fourth request"/)
  assert.match(listed[0], /aria-label="Close as: Synthetic fourth request"/)
  const elsewhere = renderToStaticMarkup(view({ summary: ready(fiveTasks) }))
  assert.doesNotMatch(elsewhere, /This call/)
})

test("a shared phone names the caller on each Task that has one", () => {
  const dolores = openTask("first", { callerName: "Dolores Reyes" })
  const marco = openTask("second", { callerName: "Marco Reyes" })
  const unnamed = openTask("third")
  const shared = rows(renderToStaticMarkup(view({
    summary: ready([dolores, marco, unnamed], [], { names: ["Marco Reyes", "Dolores Reyes"] }),
  })))
  assert.match(shared[0], /Dolores Reyes · Insurance/)
  assert.match(shared[1], /Marco Reyes · Insurance/)
  assert.doesNotMatch(shared[2], /Reyes/)
  const single = rows(renderToStaticMarkup(view({
    summary: ready([dolores], [], { names: ["Dolores Reyes"] }),
  })))
  assert.doesNotMatch(single[0], /Dolores Reyes/, "one name is already in the conversation header")
})

test("a failed or stale read is said, with a way to retry", () => {
  const failure = { kind: "unavailable", retryable: true } as const
  const failed = renderToStaticMarkup(view({ summary: { status: "failed", failure } }))
  assert.match(failed, /role="alert"[^>]*>This patient&#x27;s open Tasks could not be loaded\./)
  assert.match(failed, />Retry<\/button>/)
  const stale = renderToStaticMarkup(view({
    summary: {
      status: "ready",
      data: { names: [], openTasks: fiveTasks, openTaskCount: 5, closedToday: [] },
      refreshing: false,
      refreshFailure: failure,
    },
  }))
  assert.match(stale, /This list could not be refreshed\./)
  assert.equal(rows(stale).length, 5)
})

test("each tick saves on its own: only a saving row is disabled and each failure is reported on its row", () => {
  const three = fiveTasks.slice(0, 3)
  const disabled = (markup: string) =>
    [...new JSDOM(markup).window.document.querySelectorAll('[data-testid="patient-task-row"]')].map((row) =>
      [...row.querySelectorAll("button:disabled")].map((button) => button.getAttribute("aria-label")?.split(":")[0]))
  const saving = renderToStaticMarkup(view({
    summary: ready(three),
    completion: { pending: ["task-first", "task-third"], errors: {} },
  }))
  const pending = rows(saving)
  assert.match(pending[0], /aria-label="Mark done: Synthetic first request"[^>]*aria-busy="true"/)
  assert.match(pending[2], /aria-label="Mark done: Synthetic third request"[^>]*aria-busy="true"/)
  assert.deepEqual(disabled(saving), [["Mark done", "Close as"], [], ["Mark done", "Close as"]])
  assert.doesNotMatch(pending[1], /aria-busy/)
  const reported = renderToStaticMarkup(view({
    summary: ready(three),
    completion: {
      pending: ["task-first"],
      errors: { "task-second": "This Task changed elsewhere.", "task-third": "Task completion is temporarily unavailable." },
    },
  }))
  const failed = rows(reported)
  assert.doesNotMatch(failed[0], /role="alert"/)
  assert.match(failed[1], /role="alert"[^>]*>This Task changed elsewhere\./)
  assert.match(failed[2], /role="alert"[^>]*>Task completion is temporarily unavailable\./)
  assert.deepEqual(disabled(reported), [["Mark done", "Close as"], [], []])
})

test("a text review and an appointment check each offer Open for their own Task when no call is live", async (t) => {
  const page = await harness(t)
  const text = fiveTasks[4]
  const check = openTask("check", { category: "appointments", origin: "APPOINTMENT_REVIEW" })
  const opened: string[] = []
  const render = (overrides: Partial<ViewProps>) => page.render(view({
    summary: ready([fiveTasks[0], text, check]),
    onOpen: (task) => opened.push(task.id),
    ...overrides,
  }))
  const controls = () => [...page.host.querySelectorAll('[data-testid="patient-task-row"]')].map((row) =>
    [...row.querySelectorAll("button")].map((button) => button.getAttribute("aria-label")))
  const reviewControls = (task: Task) => controls()[[fiveTasks[0], text, check].indexOf(task)]

  await render({ opensReviews: true })
  assert.deepEqual(reviewControls(text), ["Open Task: Synthetic fifth request"], "a text review has no tick or close menu, only Open")
  assert.deepEqual(reviewControls(check), ["Open Task: Synthetic check request"])
  for (const review of [text, check]) {
    const open = page.host.querySelector<HTMLButtonElement>(`button[aria-label="Open Task: ${review.title}"]`)!
    assert.equal(open.textContent, "Open")
    assert.equal(open.closest("li")?.querySelector('[data-testid="patient-task-title"]')?.textContent, review.title, "the title stays text")
    await act(async () => open.click())
  }
  assert.deepEqual(opened, [text.id, check.id])

  await render({ opensReviews: true, expanded: { task: text, content: <p>the open text review</p> } })
  assert.equal(page.host.querySelector(`button[aria-label="Open Task: ${text.title}"]`), null, "the review that is already open shows in place, with nothing to open")
  assert.ok(page.host.querySelector(`button[aria-label="Open Task: ${check.title}"]`))

  await render({ opensReviews: false })
  assert.deepEqual([reviewControls(text), reviewControls(check)], [[], []], "during a live call a review is text")
  assert.equal(controls()[0].includes("Open Task: Synthetic first request"), true, "other titles follow their own rule")

  await render({ opensReviews: true, onOpen: undefined })
  assert.deepEqual(controls().flat().filter((label) => label?.startsWith("Open Task")), [], "beside a call nothing opens")
})

test("the tick, the title and Reopen each report the Task they belong to", async (t) => {
  const page = await harness(t)
  const completed: [string, StaffTaskCloseReason][] = []
  const opened: string[] = []
  const reopened: string[] = []
  await page.render(view({
    summary: ready(fiveTasks.slice(0, 2), [closedTask]),
    onComplete: (task, reason) => completed.push([task.id, reason]),
    onOpen: (task) => opened.push(task.id),
    onReopen: (task) => reopened.push(task.id),
  }))
  const button = (label: string) => page.host.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!
  await act(async () => button("Mark done: Synthetic second request").click())
  await act(async () => button("Open Task: Synthetic second request").click())
  await act(async () => button("Reopen Task: Synthetic closed request").click())
  assert.deepEqual(completed, [["task-second", "DONE"]])
  assert.deepEqual(opened, ["task-second"])
  assert.deepEqual(reopened, ["task-closed"])
})

test("focus stays in the panel when a ticked Task leaves it", async (t) => {
  const page = await harness(t)
  const [first, second, third] = fiveTasks
  const render = (openTasks: Task[], pendingTaskID = "") => page.render(view({
    summary: ready(openTasks),
    completion: { pending: pendingTaskID ? [pendingTaskID] : [], errors: {} },
  }))
  const tick = (task: Task) => page.host.querySelector<HTMLButtonElement>(`button[aria-label="Mark done: ${task.title}"]`)!
  const focused = () => document.activeElement?.getAttribute("data-patient-task-id") ?? document.activeElement?.getAttribute("aria-label")
  const complete = async (closed: Task, before: Task[], after: Task[]) => {
    await act(async () => {
      tick(closed).focus()
      tick(closed).click()
    })
    await render(before, closed.id)
    await render(after)
  }
  await render([first, second, third])
  await complete(second, [first, second, third], [first, third])
  assert.equal(focused(), third.id, "the next Task takes focus")
  await complete(third, [first, third], [first])
  assert.equal(focused(), first.id, "the previous Task takes focus after the last one")
  await complete(first, [first], [])
  assert.equal(focused(), "Open Tasks", "the panel takes focus when no Task is left")
})

const call: CallingCall = {
  id: "call-1",
  practiceId: "practice-1",
  locationId: "location-north",
  locationName: "North Office",
  direction: "INBOUND",
  entryPoint: "STANDALONE",
  state: "CONNECTED",
  phone: "+15551234567",
  phoneSource: "Telnyx",
  displayName: "Dolores Reyes",
  nameSource: "Abita",
  transferReason: "",
  reasonSource: "",
  providerTermination: "",
  endRequested: false,
  callerId: "+15550000000",
  retryAllowed: false,
  version: 1,
  recoveryTask: { id: "task-fourth", title: "Synthetic fourth request", state: "OPEN", relatedInteractionCount: 1 },
}

function context(overrides: Partial<ComponentProps<typeof TaskCallContext>>) {
  const asked: [string, PatientTasksPlacement][] = []
  const markup = renderToStaticMarkup(
    <DataProvider>
      <TaskCallContext
        task={undefined}
        activeCall={undefined}
        callControlsShowing={false}
        view="none"
        onTaskUpdated={() => {}}
        onOpenTask={() => {}}
        onReturnToCall={() => {}}
        patientTasks={(phone, placement) => {
          asked.push([phone, placement])
          return <p>patient tasks for {phone}</p>
        }}
        {...overrides}
      />
    </DataProvider>,
  )
  return { markup, asked }
}

test("a call shows the caller's Tasks under its header, above the recording and details", () => {
  const recorded = {
    ...call,
    transferReason: "Needs a staff response",
    recording: { audioState: "PROCESSING", durationSeconds: 0 } as const,
  }
  const { markup, asked } = context({ activeCall: recorded, view: "call" })
  assert.deepEqual(asked, [[call.phone, { beside: "call", callTaskID: "task-fourth" }]], "the recovery Task is the call's own")
  const at = (text: string) => {
    const index = markup.indexOf(text)
    assert.notEqual(index, -1, `${text} is shown`)
    return index
  }
  assert.ok(at("Dolores Reyes") < at("patient tasks for"))
  assert.ok(at("Needs a staff response") < at("patient tasks for"))
  assert.ok(at(">Open Task</button>") < at("patient tasks for"))
  assert.ok(at("patient tasks for") < at("Call recording"), "the list sits above the recording")
  assert.ok(at("patient tasks for") < at(">Details<"), "and above the call details")
  assert.doesNotMatch(markup, /Synthetic fourth request/)
  assert.match(markup, />Open Task<\/button>/)
  const returning = context({ activeCall: { ...call, recoveryTask: undefined }, view: "call", task: fiveTasks[0] })
  assert.match(returning.markup, /Back to Task<\/button>/)
  const placed = context({ activeCall: { ...call, recoveryTask: undefined, entryPoint: "TASK", taskId: "task-second" }, view: "call" })
  assert.deepEqual(placed.asked, [[call.phone, { beside: "call", callTaskID: "task-second" }]], "an outbound call belongs to the Task it was placed from")
  const standalone = context({ activeCall: { ...call, recoveryTask: undefined }, view: "call" })
  assert.deepEqual(standalone.asked, [[call.phone, { beside: "call", callTaskID: undefined }]])
})

test("a selected Task opens in place inside the patient's Task list, and a text review leaves the list closed", () => {
  const task = fiveTasks[0]
  const single = context({ task, view: "task" })
  assert.equal(single.asked.length, 1)
  const [phone, placement] = single.asked[0]
  assert.equal(phone, task.phone)
  assert.ok(placement.beside === "task" && placement.expanded, "the list is asked to open the Task")
  assert.equal(placement.expanded.task, task)
  const detail = renderToStaticMarkup(<DataProvider>{placement.expanded.content}</DataProvider>)
  assert.match(detail, /aria-label="Focused Task"/)
  assert.ok(detail.indexOf('aria-label="Complete"') < detail.indexOf(task.title), "the completion circle leads the title")
  assert.ok(detail.indexOf(task.title) < detail.indexOf(">Details<"))
  assert.match(single.markup, /^<div class="[^"]*\bmin-w-0\b/, "the column cannot be widened by its content")

  const text = fiveTasks[4]
  assert.deepEqual(context({ task: text, view: "task" }).asked, [[text.phone, { beside: "task" }]], "a text is reviewed in the conversation")
  assert.deepEqual(context({}).asked, [])
})

type HeaderProps = Partial<ComponentProps<typeof PatientIdentityView>> & Partial<ComponentProps<typeof PatientActionsView>>

const engagementNorth = { phone: "+15551234567", locations: [{ id: "location-north", name: "North Office" }] }
const readyCalling = {
  callingOccupied: false,
  outboundPending: false,
  ownsSoftphone: true,
  mediaState: "ready",
  startOutbound: async () => undefined,
} satisfies NonNullable<HeaderProps["calling"]>

function headerView(props: HeaderProps = {}) {
  const shared = { engagement: engagementNorth, practiceID: "practice-1", route: "location-north", ...props }
  return (
    <DataProvider>
      <header>
        <PatientIdentityView onRoute={() => {}} {...shared} />
        <PatientActionsView
          patientTasksOpen={false}
          onPatientTasks={() => {}}
          calling={readyCalling}
          {...shared}
        />
      </header>
    </DataProvider>
  )
}

function header(props: HeaderProps = {}) {
  return renderToStaticMarkup(headerView(props)).split("</header>")[0]
}

function caller(names: string[], openTaskCount = 0) {
  return { names, openTaskCount }
}

test("the top bar names the patient by the one known name, else the number, with the number, office and Call", () => {
  const unnamed = header({ caller: caller([]) })
  assert.match(unnamed, /<h1[^>]*>\(555\) 123-4567<\/h1>/)
  assert.equal(header(), unnamed)
  assert.match(unnamed, />· <\/span>North Office</)
  assert.match(unnamed, /aria-label="Copy phone number"/)
  assert.match(unnamed, /<button[^>]*title="Call \(555\) 123-4567"[^>]*>.*Call<\/button>/)
  assert.doesNotMatch(unnamed, /Used by/)

  const named = header({ caller: caller(["Dolores Reyes"]) })
  assert.match(named, /<h1[^>]*>Dolores Reyes<\/h1>/)
  assert.ok(named.indexOf("Dolores Reyes") < named.indexOf("(555) 123-4567"), "the number follows the name")

  const shared = header({ caller: caller(["Dolores Reyes", "Marco Reyes"]) })
  assert.match(shared, /<h1[^>]*>\(555\) 123-4567<\/h1>/)
  assert.match(shared, /data-testid="shared-phone-names"[^>]*>Used by Dolores Reyes, Marco Reyes</)
  assert.match(header({ caller: caller(["Dolores Reyes"]), callName: "Marco Reyes" }), />Used by Dolores Reyes, Marco Reyes</)
  assert.match(header({ caller: caller(["Dolores Reyes"]), callName: "dolores reyes" }), /<h1[^>]*>Dolores Reyes<\/h1>/)
})

test("a patient seen at several offices picks the office in the top bar, and Call waits for one", () => {
  const offices = { phone: "+15551234567", locations: [{ id: "location-north", name: "North Office" }, { id: "location-south", name: "South Office" }] }
  const unchosen = header({ engagement: offices, route: "" })
  assert.match(unchosen, /aria-label="Sender office"/)
  assert.match(unchosen, /<button[^>]*disabled=""[^>]*title="Call|<button[^>]*title="Call[^"]*"[^>]*disabled=""/)
  const chosen = header({ engagement: offices, route: "location-south" })
  assert.doesNotMatch(chosen, /<button[^>]*title="Call[^"]*"[^>]*disabled=""|<button[^>]*disabled=""[^>]*title="Call/)
  const action = header({ callAction: () => <button type="button">Call this Task</button> })
  assert.match(action, />Call this Task</)
  assert.doesNotMatch(action, /title="Call \(555\)/, "a Task's own call replaces the plain Call")
})

test("the chosen office reaches Call, and a Task call failure shows under the actions", async (t) => {
  const page = await harness(t)
  const offices = { phone: "+15551234567", locations: [{ id: "location-north", name: "North Office" }, { id: "location-south", name: "South Office" }] }
  const chosen: string[] = []
  const started: string[] = []
  const calling = { ...readyCalling, startOutbound: async (locationID: string) => { started.push(locationID); return undefined } }
  const render = (route: string) => page.render(headerView({ engagement: offices, route, onRoute: (id: string) => chosen.push(id), calling }))
  await render("")
  const office = page.host.querySelector<HTMLSelectElement>('select[aria-label="Sender office"]')!
  await act(async () => {
    office.value = "location-south"
    office.dispatchEvent(new window.Event("change", { bubbles: true }))
  })
  assert.deepEqual(chosen, ["location-south"])
  await render("location-south")
  const call = [...page.host.querySelectorAll("button")].find((button) => button.textContent?.trim() === "Call")!
  await act(async () => call.click())
  assert.deepEqual(started, ["location-south"])

  const failed = header({ callAction: () => <button type="button">Call this Task</button>, callError: "This Task cannot be called right now." })
  assert.match(failed, /role="alert"[^>]*>This Task cannot be called right now\.</)
})

test("Task and direct calls explain the same browser and audio blockers", () => {
  const taskAction = (blockedReason: string | undefined) => (
    <TaskCallAction task={fiveTasks[0]} blockedReason={blockedReason} pending={false} onCall={() => {}} />
  )
  for (const [change, reason] of [
    [{ callingOccupied: true }, "Finish the current call first."],
    [{ ownsSoftphone: false }, "Connect calling in this browser."],
    [{ mediaState: "registering" }, "Connecting call audio…"],
    [{ mediaState: "reconnecting" }, "Reconnecting call audio…"],
    [{ mediaState: "unavailable" }, "Reconnect call audio."],
  ] as const) {
    for (const callAction of [undefined, taskAction]) {
      const markup = header({ calling: { ...readyCalling, ...change }, callAction })
      const doc = JSDOM.fragment(markup)
      const button = doc.querySelector<HTMLButtonElement>('button[title^="Call"]')!
      assert.equal(button.disabled, true)
      const status = doc.getElementById(button.getAttribute("aria-describedby")!)!
      assert.equal(status.getAttribute("role"), "status")
      assert.equal(status.textContent, reason)
      assert.doesNotMatch(markup, /Checking Call route|not enabled for this account/)
    }
  }
  assert.match(header({ callAction: taskAction }), /Checking Call route/)
})

test("Task dialing requires an eligible route even when audio is ready", async (t) => {
  const page = await harness(t)
  const previousAPIURL = process.env.NEXT_PUBLIC_PORTAL_API_URL
  process.env.NEXT_PUBLIC_PORTAL_API_URL = "http://portal.test"
  clearAccessToken()
  t.after(() => {
    clearAccessToken()
    if (previousAPIURL === undefined) delete process.env.NEXT_PUBLIC_PORTAL_API_URL
    else process.env.NEXT_PUBLIC_PORTAL_API_URL = previousAPIURL
  })
  const reads: string[] = []
  t.mock.method(globalThis, "fetch", async (input: RequestInfo | URL) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url
    if (url === "/api/auth/token") return Response.json({ token: "synthetic-token" })
    const path = new URL(url).pathname
    reads.push(path)
    return Response.json({ eligible: path.includes("task-second"), reason: "No outbound route." })
  })
  const calls: string[] = []
  const render = (task: Task, ownsSoftphone: boolean) => page.render(headerView({
    route: "",
    calling: { ...readyCalling, ownsSoftphone },
    callAction: (blockedReason) => (
      <TaskCallAction key={task.id} task={task} blockedReason={blockedReason} pending={false} onCall={(item) => calls.push(item.id)} />
    ),
  }))
  const button = () => page.host.querySelector<HTMLButtonElement>('button[title="Call this Task"]')!
  const settle = async () => {
    for (let i = 0; i < 50 && page.host.textContent?.includes("Checking Call route"); i++) {
      await act(async () => new Promise((resolve) => setTimeout(resolve, 0)))
    }
  }
  await render(fiveTasks[0], false)
  assert.deepEqual(reads, [])
  await render(fiveTasks[0], true)
  await settle()
  assert.match(page.host.textContent ?? "", /No outbound route/)
  assert.ok(button().disabled)
  await render(fiveTasks[1], true)
  await settle()
  assert.equal(button().disabled, false)
  await act(async () => button().click())
  await render(fiveTasks[1], false)
  assert.ok(button().disabled)
  await act(async () => button().click())
  assert.deepEqual(calls, [fiveTasks[1].id])
  assert.deepEqual(reads, ["/v1/calling/tasks/task-first/eligibility", "/v1/calling/tasks/task-second/eligibility"])
})

test("the header reopens the patient panel, naming the open Tasks when there are some", async (t) => {
  const button = (markup: string) => /<button[^>]*aria-pressed="(true|false)"[^>]*>(?:<svg.*?<\/svg>)?(?:<span[^>]*>)?([^<]*open Tasks?)(?:<\/span>)?<\/button>/.exec(markup)
  const toggle = (markup: string) => /<button[^>]*aria-pressed="(true|false)"[^>]*>(?:<svg.*?<\/svg>)?(?:<span[^>]*>)?([^<]*)(?:<\/span>)?<\/button>/.exec(markup)?.[2]
  assert.equal(toggle(header({ caller: caller([], 0) })), "Patient", "the patient panel can always be reopened")
  assert.equal(toggle(header()), "Patient")
  assert.equal(button(header({ caller: caller([], 1) }))?.[2], "1 open Task")
  assert.equal(button(header({ caller: caller([], 5) }))?.[2], "5 open Tasks")
  assert.equal(button(header({ caller: caller([], 5) }))?.[1], "false")
  assert.equal(button(header({ caller: caller([], 5), patientTasksOpen: true }))?.[1], "true")

  const page = await harness(t)
  let activated = 0
  await page.render(headerView({ caller: caller([], 5), onPatientTasks: () => { activated += 1 } }))
  const control = [...page.host.querySelectorAll("button")].find((item) => item.textContent?.trim() === "5 open Tasks")!
  await act(async () => control.click())
  assert.equal(activated, 1)
})

test("closing one Task prompts to close remaining sibling Tasks for the same patient", async (t) => {
  const page = await harness(t)
  const [first, second] = fiveTasks
  const closedAll: Array<{ ids: string[]; reason: StaffTaskCloseReason }> = []
  const render = (tasks: Task[]) =>
    page.render(
      view({
        summary: ready(tasks),
        onCloseAll: (remaining, reason) =>
          closedAll.push({ ids: remaining.map((task) => task.id), reason }),
      }),
    )
  await render([first, second])
  assert.equal(page.host.querySelector('[data-testid="sibling-tasks-prompt"]'), null)
  const markDone = page.host.querySelector<HTMLButtonElement>('button[aria-label="Mark done: Synthetic first request"]')!
  await act(async () => markDone.click())
  await render([second])
  const prompt = page.host.querySelector<HTMLElement>('[data-testid="sibling-tasks-prompt"]')!
  assert.ok(prompt)
  assert.match(prompt.textContent ?? "", /1 other open Task for this patient\./)
  const closeItToo = [...prompt.querySelectorAll("button")].find(
    (button) => button.textContent?.trim() === "Close it too",
  )!
  await act(async () => closeItToo.click())
  assert.deepEqual(closedAll, [{ ids: [second.id], reason: "DONE" }])
  assert.equal(page.host.querySelector('[data-testid="sibling-tasks-prompt"]'), null)
})

function LiveDetail({ revision, children }: { revision: number; children: ReactNode }) {
  useLiveRefresh({ workspaceVersion: 0, detailRevision: revision })
  return children
}

test("a completion that failed or conflicted re-reads the summary, so no stale row remains", async (t) => {
  const page = await harness(t)
  const previousAPIURL = process.env.NEXT_PUBLIC_PORTAL_API_URL
  process.env.NEXT_PUBLIC_PORTAL_API_URL = "http://portal.test"
  clearAccessToken()
  t.after(() => {
    clearAccessToken()
    if (previousAPIURL === undefined) delete process.env.NEXT_PUBLIC_PORTAL_API_URL
    else process.env.NEXT_PUBLIC_PORTAL_API_URL = previousAPIURL
  })
  const [stale, kept] = fiveTasks
  let openTasks = [stale, kept]
  let reads = 0
  t.mock.method(globalThis, "fetch", async (input: RequestInfo | URL) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url
    if (url === "/api/auth/token") return Response.json({ token: "synthetic-token" })
    assert.match(url, /\/v1\/engagements\/%2B15551234567\/summary\?/)
    reads += 1
    return Response.json({
      phone: "+15551234567", displayName: "", names: [], openTasks, openTaskCount: openTasks.length, closedToday: [],
    })
  })
  const { PatientTasksPanel } = await import("./patient-tasks-panel.tsx")
  const render = (revision: number, completion: ViewProps["completion"]) => page.render(
    <DataProvider>
      <LiveDetail revision={revision}>
        <PatientTasksPanel
          practiceID="practice-1"
          phone="+15551234567"
          completion={completion}
          onComplete={() => {}}
          onTaskUpdated={() => {}}
        />
      </LiveDetail>
    </DataProvider>,
  )
  const listed = () => [...page.host.querySelectorAll('[data-testid="patient-task-row"]')].map((row) => row.getAttribute("data-patient-task-id"))
  const settle = async (ready: () => boolean) => {
    for (let attempt = 0; attempt < 50 && !ready(); attempt++) {
      await act(async () => new Promise((resolve) => setTimeout(resolve, 0)))
    }
    assert.ok(ready(), "condition was not reached")
  }

  await render(1, { pending: [], errors: {} })
  await settle(() => listed().length === 2)
  assert.equal(reads, 1)

  openTasks = [kept]
  await render(2, { pending: [], errors: { [stale.id]: "This Task changed elsewhere." } })
  await settle(() => listed().length === 1)
  assert.equal(reads, 2, "the failed completion's detail revision re-read the summary")
  assert.deepEqual(listed(), [kept.id])
})

async function harness(t: TestContext) {
  const dom = new JSDOM("<!doctype html><html><body></body></html>", { url: "http://localhost/workspace" })
  Object.defineProperties(globalThis, {
    window: { configurable: true, value: dom.window },
    document: { configurable: true, value: dom.window.document },
    navigator: { configurable: true, value: dom.window.navigator },
    HTMLElement: { configurable: true, value: dom.window.HTMLElement },
    Element: { configurable: true, value: dom.window.Element },
    Node: { configurable: true, value: dom.window.Node },
    getComputedStyle: { configurable: true, value: dom.window.getComputedStyle.bind(dom.window) },
    IS_REACT_ACT_ENVIRONMENT: { configurable: true, value: true },
  })
  const host = document.createElement("div")
  document.body.append(host)
  const { createRoot } = await import("react-dom/client")
  const root = createRoot(host)
  t.after(async () => {
    await act(async () => root.unmount())
    dom.window.close()
  })
  return { host, render: (node: ReactNode) => act(async () => root.render(node)) }
}
