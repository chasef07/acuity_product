import assert from "node:assert/strict"
import test, { type TestContext } from "node:test"
import { act, type ReactNode } from "react"
import { JSDOM } from "jsdom"
import { renderToStaticMarkup } from "react-dom/server"

import { clearAccessToken } from "../../lib/auth-client.ts"
import { MessageComposer } from "./message-composer.tsx"

test("MessageComposer shows Send & close only when open Tasks are present", () => {
  const withoutTasks = renderToStaticMarkup(
    <MessageComposer
      threadID="thread-1"
      practiceID="practice-1"
      locationID="location-1"
      destination="+15551234567"
      disabled={false}
      disabledReason=""
      onSent={() => {}}
    />,
  )
  assert.equal(withoutTasks.includes('data-testid="send-and-close"'), false)

  const withOneTask = renderToStaticMarkup(
    <MessageComposer
      threadID="thread-1"
      practiceID="practice-1"
      locationID="location-1"
      destination="+15551234567"
      disabled={false}
      disabledReason=""
      openTaskCount={1}
      onCloseTasks={async () => undefined}
      onSent={() => {}}
    />,
  )
  assert.match(withOneTask, /Send &amp; close Task/)

  const withManyTasks = renderToStaticMarkup(
    <MessageComposer
      threadID="thread-1"
      practiceID="practice-1"
      locationID="location-1"
      destination="+15551234567"
      disabled={false}
      disabledReason=""
      openTaskCount={3}
      onCloseTasks={async () => undefined}
      onSent={() => {}}
    />,
  )
  assert.match(withManyTasks, /Send &amp; close 3/)
})

test("Send & close sends the message and invokes onCloseTasks", async (t) => {
  const page = await harness(t)
  const previousAPIURL = process.env.NEXT_PUBLIC_PORTAL_API_URL
  process.env.NEXT_PUBLIC_PORTAL_API_URL = "http://portal.test"
  clearAccessToken()
  t.after(() => {
    clearAccessToken()
    if (previousAPIURL === undefined) delete process.env.NEXT_PUBLIC_PORTAL_API_URL
    else process.env.NEXT_PUBLIC_PORTAL_API_URL = previousAPIURL
  })

  const sentBodies: string[] = []
  let closeCalls = 0
  t.mock.method(globalThis, "fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url
    if (url === "/api/auth/token") return Response.json({ token: "synthetic-token" })
    const rawBody =
      init?.body !== undefined
        ? String(init.body)
        : input instanceof Request
          ? await input.clone().text()
          : "{}"
    const payload = JSON.parse(rawBody) as { body: string }
    sentBodies.push(payload.body)
    return Response.json({
      message: {
        id: "msg-1",
        threadId: "thread-1",
        direction: "OUTBOUND",
        body: payload.body,
        status: "QUEUED",
        createdAt: "2026-08-30T14:00:00Z",
      },
    })
  })

  let sentCount = 0
  await page.render(
    <MessageComposer
      threadID="thread-1"
      practiceID="practice-1"
      locationID="location-1"
      destination="+15551234567"
      disabled={false}
      disabledReason=""
      openTaskCount={2}
      onCloseTasks={async () => {
        closeCalls += 1
        return undefined
      }}
      onSent={() => {
        sentCount += 1
      }}
    />,
  )

  const textarea = page.host.querySelector<HTMLTextAreaElement>("textarea")!
  await act(async () => {
    textarea.focus()
    Object.getOwnPropertyDescriptor(window.HTMLTextAreaElement.prototype, "value")!.set!.call(
      textarea,
      "Your appointment is confirmed.",
    )
    textarea.dispatchEvent(new window.Event("input", { bubbles: true }))
  })

  const button = page.host.querySelector<HTMLButtonElement>('[data-testid="send-and-close"]')!
  assert.equal(button.disabled, false)
  await act(async () => {
    button.click()
    await new Promise((resolve) => setTimeout(resolve, 20))
  })

  assert.deepEqual(sentBodies, ["Your appointment is confirmed."])
  assert.equal(sentCount, 1)
  assert.equal(closeCalls, 1)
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
    MouseEvent: { configurable: true, value: dom.window.MouseEvent },
    getComputedStyle: { configurable: true, value: dom.window.getComputedStyle.bind(dom.window) },
    IS_REACT_ACT_ENVIRONMENT: { configurable: true, value: true },
  })
  Object.defineProperty(dom.window, "matchMedia", {
    configurable: true,
    value: () => ({ matches: false, addEventListener() {}, removeEventListener() {} }),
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
