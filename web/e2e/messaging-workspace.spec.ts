import { expect, test, type Page, type Route } from "@playwright/test"

import { patientRow, railFilter, showPatientTask, signInAs } from "./support"

const telnyxFixtureURL =
  process.env.E2E_TELNYX_FIXTURE_URL ?? "http://127.0.0.1:19000"
const portalURL = process.env.E2E_PORTAL_API_URL ?? "http://127.0.0.1:18080"
const provisioningOutput = process.env.E2E_PROVISIONING_OUTPUT

test("mobile phone search keeps Call visible across multiple offices", async ({
  page,
}) => {
  test.skip(!provisioningOutput, "E2E_PROVISIONING_OUTPUT is required")
  await page.setViewportSize({ width: 390, height: 844 })
  await signInAs(page, "admin@abita.test", "Fixture Admin")
  await page.getByRole("button", { name: "Work", exact: true }).click()

  let releaseTimeline = () => {}
  const timelineGate = new Promise<void>((resolve) => {
    releaseTimeline = resolve
  })
  const delayedTimeline = async (route: Route) => {
    await timelineGate
    await route.continue()
  }
  await page.route(/\/v1\/engagements\/timeline\/query/, delayedTimeline)

  const searchInput = page.getByLabel("Search tasks, names, or phone")
  const submitButton = page.getByRole("button", { name: "Search" })
  await expect(submitButton).toBeVisible()
  await searchInput.fill("7275550188")
  await submitButton.click()
  await page.keyboard.press("Escape")

  const heading = page.getByRole("heading", { name: "(727) 555-0188" })
  await expect(heading).toBeVisible()
  await expect(
    page.getByRole("status", { name: "Loading conversation" }),
  ).toBeVisible()
  releaseTimeline()
  await expect(page.getByText("No activity yet", { exact: true })).toBeVisible()
  await page.unroute(/\/v1\/engagements\/timeline\/query/, delayedTimeline)
  await expect(page.getByLabel("Sender office")).toBeVisible()
  await expect(page.getByRole("button", { name: "More patient actions" })).toBeVisible()
  for (const width of [390, 360]) {
    await page.setViewportSize({ width, height: 844 })
    await expect(heading).toBeVisible()
    await expect
      .poll(() => heading.evaluate((element) => element.scrollWidth <= element.clientWidth))
      .toBe(true)
  }
  const callButton = page.getByRole("button", { name: "Call", exact: true })
  await expect(callButton).toBeInViewport({ ratio: 1 })
})

test("appointment verification stays open until shared completion and can be reopened", async ({ page, browser }) => {
  test.skip(!provisioningOutput, "E2E_PROVISIONING_OUTPUT is required")
  await signInAs(page, "messaging@abita.test", "Fixture Messaging Staff")
  const sourceCallId = "shared-appointment-verification"
  await createAIAppointmentReview(page, sourceCallId, new Date(Date.now() - 8 * 24 * 60 * 60 * 1000))
  const { token } = await (await page.request.get("/api/auth/token")).json()
  let task!: { id: string; title: string }
  await expect.poll(async () => {
    const response = await page.request.post(`${portalURL}/v1/tasks/query`, {
      headers: { authorization: `Bearer ${token}` },
      data: { practiceId: (await (await page.request.get(`${portalURL}/v1/access`, { headers: { authorization: `Bearer ${token}` } })).json()).practices[0].id, state: "OPEN", responsibility: "all", limit: 50 },
    })
    const data = await response.json()
    task = data.items?.find((item: { sourceCallId?: string }) => item.sourceCallId === sourceCallId)
    return Boolean(task)
  }).toBe(true)
  await page.reload()
  const row = page.locator(`[data-task-id="${task.id}"]`)
  await expect(row).toBeVisible()
  await showPatientTask(page, "+17275550188")
  await expect(page.getByRole("button", { name: "Verify", exact: true })).toBeVisible()
  await railFilter(page, "appointments").click()
  await expect(railFilter(page, "appointments")).toHaveAttribute("aria-pressed", "true")
  await expect(row).toBeVisible()
  const secondContext = await browser.newContext()
  try {
    const second = await secondContext.newPage()
    await signInAs(second, "selected@abita.test", "Second Synthetic Staff")
    const secondRow = second.locator(`[data-task-id="${task.id}"]`)
    await expect(secondRow).toBeVisible()
    await showPatientTask(second, "+17275550188")
    await railFilter(second, "appointments").click()
    await expect(secondRow).toBeVisible()
    await page.getByRole("button", { name: "Verify", exact: true }).click()
    await expect(row).toHaveCount(0)
    await expect(secondRow).toHaveCount(0)
    await expect(second.getByText("Completed for everyone with access.")).toBeVisible()
    const completedContext = page.getByRole("complementary", { name: "Task context" })
    await expect(completedContext.getByText("Completed for everyone with access.")).toBeVisible()
    await expect(page.getByTestId("patient-row")).toHaveCount(0)
    await page.getByRole("button", { name: "Recently completed", exact: true }).click()
    await expect(row).toBeVisible()
    await expect(completedContext).toBeVisible()
    await page.getByRole("button", { name: "Reopen", exact: true }).click()
    await expect(secondRow).toBeVisible()
  } finally {
    await secondContext.close()
  }
})

test("an AI call without appointment actions stays call-first", async ({
  page,
}) => {
  test.skip(!provisioningOutput, "E2E_PROVISIONING_OUTPUT is required")
  await signInAs(page, "messaging@abita.test", "Fixture Messaging Staff")
  await expect(page.getByTestId("mounted-workspace")).toBeVisible()
  await createAINoAppointmentCall(page)
  const followUp = await page.request.post(`${portalURL}/v1/tasks`, {
    headers: { authorization: "Bearer synthetic-production-token" },
    data: {
      callId: "messaging-no-appointment-call", callerPhone: "+17275550187",
      category: "documentation", idempotencyKey: "history-paperwork",
      message: "Caller also requested paperwork.", summary: "Confirm office paperwork",
      officeKey: "spring-hill", officePhone: "+17275550101", source: "agent", urgency: "normal",
    },
  })
  expect([200, 201]).toContain(followUp.status())

  const searchInput = page.getByLabel("Search tasks, names, or phone")
  await searchInput.fill("7275550187")
  await searchInput.press("Enter")

  const outboundText = "We’re open until 4:30 PM today."
  await page
    .getByRole("textbox", { name: "Message", exact: true })
    .fill(outboundText)
  await page.getByRole("button", { name: "Send message" }).click()
  const outboundMessage = page
    .getByRole("article")
    .filter({ hasText: outboundText })
  await expect(outboundMessage.getByText("Sent", { exact: true })).toBeVisible()
  await expect(outboundMessage.locator('[data-slot="message-sender"]')).toContainText(/^messaging@abita\.test · \d/)

  const inboundText = "Perfect, thank you!"
  await sendInbound(page, "messaging-no-appointment-inbound", inboundText, "+17275550187")
  const inboundMessage = page
    .getByRole("article")
    .filter({ hasText: inboundText })
  await expect(inboundMessage).toBeVisible()

  const activity = page.getByRole("region", { name: "Conversation activity" })
  const callRow = activity.locator("button[aria-expanded]")
  const callItem = callRow.locator("xpath=..")
  const linkedTask = page.getByRole("button", { name: "View task: Confirm office paperwork" })
  await expect(callRow).toHaveCount(1)
  await expect(callRow).toContainText("Called in · Caller asked about office hours")
  await expect(callRow).toContainText("Task created")
  await expect(callRow).not.toContainText("No appointment actions")
  await expect(linkedTask).toHaveCount(0)
  await callRow.click()
  await expect(callRow).toHaveAttribute("aria-expanded", "true")
  await expect(linkedTask).toBeVisible()
  await expect(callItem).not.toContainText("AI took a message")
  await expect(callItem).not.toContainText("transferred")
  await expect(callItem).toContainText("Confirm office paperwork · Open")
  await activity.getByRole("button", { name: "View AI call", exact: true }).click()
  await expect(callRow).toHaveAttribute("aria-current", "true")

  const callContext = page.getByRole("complementary", {
    name: "AI call context",
  })
  await expect(callContext).toBeVisible()
  await expect(
    callContext.getByRole("heading", { name: "AI call", exact: true }),
  ).toBeVisible()
  await expect(callContext).toContainText("Caller asked about office hours.")
  await expect(callContext).not.toContainText("No appointment actions")

  await linkedTask.click()
  const taskContext = page.getByRole("complementary", { name: "Task context" })
  await taskContext.getByRole("button", { name: "Complete", exact: true }).click()
  await expect(callItem).toContainText(/Confirm office paperwork · Done, by \S+@\S+/)
  await expect(page.getByText(/Task completed by \S+@\S+ ·/)).toBeVisible()
})

test("messaging sends, receives, and keeps exact-phone correspondence in one workspace", async ({ page }) => {
  test.skip(!provisioningOutput, "E2E_PROVISIONING_OUTPUT is required")
  await signInAs(page, "messaging@abita.test", "Fixture Messaging Staff")
  await expect(page.getByTestId("mounted-workspace")).toBeVisible()
  const messageBox = page.getByRole("textbox", { name: "Message", exact: true })
  const send = async (text: string) => {
    await messageBox.fill(text)
    await page.getByRole("button", { name: "Send message" }).click()
  }

  await openNumberInbox(page, "7275550199")
  await page.locator('input[type="file"]').setInputFiles({
    name: "fixture-photo.png",
    mimeType: "image/png",
    buffer: Buffer.from(
      "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
      "base64",
    ),
  })
  await expect(
    page.getByRole("form", { name: "Message composer" }).locator('[data-slot="attachment"]'),
  ).toHaveAttribute("data-state", "idle")
  const outgoingText = "Your records are ready for pickup."
  await send(outgoingText)
  const outgoing = page.getByRole("article").filter({ hasText: outgoingText })
  await expect(outgoing.getByText("Sent", { exact: true })).toBeVisible()
  const previewButton = outgoing.getByRole("button", { name: "Preview fixture-photo.png" })
  await expect(previewButton.getByRole("img", { name: "fixture-photo.png" })).toBeVisible()
  await previewButton.click()
  const imagePreview = page.getByRole("dialog", { name: "fixture-photo.png", exact: true })
  await expect(imagePreview.getByRole("img", { name: "fixture-photo.png" })).toBeVisible()
  await page.keyboard.press("Escape")
  await expect(imagePreview).toBeHidden()

  const providerMessages = await page.request.get(`${telnyxFixtureURL}/fixture/messages`, {
    headers: { authorization: "Bearer fixture-control" },
  })
  const { data: sentToProvider } = (await providerMessages.json()) as {
    data: Array<{ id: string; text: string }>
  }
  const providerMessage = sentToProvider.find((message) => message.text === outgoingText)
  expect(providerMessage).toEqual(
    expect.objectContaining({
      from: "+17275550101",
      to: "+17275550199",
      messaging_profile_id: "fixture-messaging-profile-1",
      media_urls: [expect.stringContaining("/v1/provider/messaging-media/")],
    }),
  )
  const delivery = await page.request.post(
    `${telnyxFixtureURL}/fixture/messages/${providerMessage!.id}/status`,
    {
      headers: { authorization: "Bearer fixture-control" },
      data: { status: "delivered" },
    },
  )
  expect(delivery.ok()).toBeTruthy()
  await expect(outgoing.getByText("Delivered", { exact: true })).toBeVisible()

  const secondText = "Keep this second conversation selected."
  await openNumberInbox(page, "(727) 555-0198")
  await send(secondText)
  await expect(
    page.getByRole("article").filter({ hasText: secondText }).getByText("Sent", { exact: true }),
  ).toBeVisible()

  const inboundText = "Please call me about the pickup time."
  await sendInbound(page, "messaging-inbound", inboundText)
  const texter = patientRow(page, "+17275550199")
  await expect(texter.getByTestId("patient-row-reason")).toHaveText(inboundText)
  const inbound = page.getByRole("article").filter({ hasText: inboundText })
  await expect(inbound).toHaveCount(0)
  await expect(page.getByRole("article").filter({ hasText: secondText })).toBeVisible()
  await showPatientTask(page, "+17275550199")
  await expect(inbound).toBeVisible()
  await expect(outgoing).toBeVisible()
  await expect(page.getByRole("article").filter({ hasText: secondText })).toHaveCount(0)

  await inbound.hover()
  await inbound.getByRole("button", { name: "Create task" }).click()
  await page.getByRole("button", { name: /View task: Follow up on text/ }).click()
  const taskContext = page.getByRole("complementary", { name: "Task context" })
  const followUp = taskContext.getByRole("heading", { name: "Follow up on text", exact: true })
  await expect(followUp).toBeVisible()
  await expect(texter.getByTestId("patient-row-count")).toHaveText("2 open")

  await page.reload()
  await expect(page).toHaveURL(/\/workspace\?task=[^&]+$/)
  await expect(page.getByRole("heading", { name: "(727) 555-0199", exact: true })).toBeVisible()
  await expect(followUp).toBeVisible()
  await expect(inbound).toBeVisible()
  const taskReply = "I will call you with the pickup time."
  await send(taskReply)
  await expect(page.getByRole("article").filter({ hasText: taskReply })).toBeVisible()
  await taskContext.getByRole("button", { name: "Complete", exact: true }).click()
  await taskContext.getByRole("button", { name: "Reopen", exact: true }).click()
  await expect(taskContext.getByRole("button", { name: "Complete", exact: true })).toBeVisible()
  await expect(texter.getByTestId("patient-row-reason")).toHaveText("Follow up on text")

  await sendInbound(page, "messaging-stop", "STOP")
  const blocked = page.getByText("Outbound messaging is blocked after STOP")
  await expect(blocked).toBeVisible()
  await expect(messageBox).toBeDisabled()
  await sendInbound(page, "messaging-start", "START")
  await expect(messageBox).toBeEnabled()
  await expect(blocked).toBeHidden()
})

async function openNumberInbox(
  page: Page,
  phone: string,
) {
  await page.getByLabel("Search tasks, names, or phone").fill(phone)
  await page.getByLabel("Search tasks, names, or phone").press("Enter")
  await expect(page.getByRole("heading", { name: `(727) 555-${phone.slice(-4)}`, exact: true })).toBeVisible()
}

async function sendInbound(
  page: Page,
  eventID: string,
  text: string,
  from = "+17275550199",
) {
  const response = await page.request.post(
    `${telnyxFixtureURL}/fixture/message-inbound`,
    {
      headers: { authorization: "Bearer fixture-control" },
      data: {
        eventId: eventID,
        providerMessageId: `provider-${eventID}`,
        from,
        to: "+17275550101",
        text,
      },
    },
  )
  expect(response.ok()).toBeTruthy()
}

async function createAIAppointmentReview(page: Page, sourceCallId = "messaging-booking-review", occurredAt = new Date()) {
  const startedAt = new Date(occurredAt.getTime() - 60_000)
  const response = await page.request.post(`${portalURL}/v1/ai/interactions`, {
    headers: { authorization: "Bearer synthetic-production-token" },
    data: {
      kind: "CLOSEOUT",
      officeKey: "spring-hill",
      sourceCallId,
      callerPhone: "+17275550188",
      officePhone: "+17275550101",
      startedAt: startedAt.toISOString(),
      endedAt: occurredAt.toISOString(),
      status: "COMPLETED",
      summary: "Caller booked an appointment.",
      closeoutPayload: { callId: sourceCallId },
      appointmentOutcome: {
        action: "BOOKED",
        occurredAt: occurredAt.toISOString(),
        newAppointmentId: "messaging-booking",
        bookingResult: {
          status: "booked",
          appointmentId: "messaging-booking",
        },
      },
    },
  })
  expect([200, 201]).toContain(response.status())
}

async function createAINoAppointmentCall(page: Page) {
  const endedAt = new Date()
  const startedAt = new Date(endedAt.getTime() - 90_000)
  const response = await page.request.post(`${portalURL}/v1/ai/interactions`, {
    headers: { authorization: "Bearer synthetic-production-token" },
    data: {
      kind: "CLOSEOUT",
      officeKey: "spring-hill",
      sourceCallId: "messaging-no-appointment-call",
      callerPhone: "+17275550187",
      officePhone: "+17275550101",
      startedAt: startedAt.toISOString(),
      endedAt: endedAt.toISOString(),
      status: "COMPLETED",
      summary: "Caller asked about office hours.",
      closeoutPayload: { callId: "messaging-no-appointment-call" },
    },
  })
  expect([200, 201]).toContain(response.status())
}


test("staff replies complete text conversations and new texts return to the inbox", async ({ page }) => {
  test.skip(!provisioningOutput, "E2E_PROVISIONING_OUTPUT is required")
  await signInAs(page, "messaging@abita.test", "Fixture Messaging Staff")
  const phone = "+15550509999"
  await sendInbound(page, "review-version-first", "Initial synthetic question", phone)
  await railFilter(page, "texts").click()
  const row = patientRow(page, phone)
  await expect(row).toBeVisible({ timeout: 30_000 })
  await expect(row.getByTestId("patient-row-name")).toHaveText("(555) 050-9999")
  await expect(row.getByTestId("patient-row-reason")).toHaveText("Initial synthetic question")
  await showPatientTask(page, phone)
  await expect(page.getByTestId("patient-identity")).toContainText("(555) 050-9999")
  await expect(page.getByRole("button", { name: "Mark done", exact: true })).toBeVisible()
  await page.getByRole("textbox", { name: "Message", exact: true }).fill("Here is the answer to your synthetic question.")
  await page.getByRole("button", { name: "Send message", exact: true }).click()
  await expect(page.getByRole("article").filter({ hasText: "Here is the answer to your synthetic question." }).getByText("Sent", { exact: true })).toBeVisible()
  await expect(row).toHaveCount(0)
  await expect(page.getByRole("button", { name: "Reopen", exact: true })).toBeVisible()
  await sendInbound(page, "review-version-second", "Another synthetic question", phone)
  await expect(row).toBeVisible()
  await showPatientTask(page, phone)
  const reviewID = await row.getAttribute("data-task-id")
  await page.getByRole("button", { name: "Mark done", exact: true }).click()
  await expect(row).toHaveCount(0)
  await page.getByRole("button", { name: "Recently completed", exact: true }).click()
  const completedReview = page.locator(`[data-task-id="${reviewID}"]`)
  await expect(completedReview).toBeVisible()
  await page.getByRole("button", { name: "Reopen", exact: true }).click()
  await expect(row).toHaveAttribute("data-task-id", reviewID!)
})
