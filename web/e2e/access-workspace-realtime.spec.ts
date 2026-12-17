import { spawn } from "node:child_process"
import { writeFile } from "node:fs/promises"
import { createServer } from "node:net"

import { expect, test, type BrowserContext, type Page } from "@playwright/test"

import { signInAs } from "./support"

const webURL = process.env.E2E_BASE_URL ?? "http://127.0.0.1:13000"
const portalURL =
  process.env.E2E_PORTAL_API_URL ?? "http://127.0.0.1:18080"
const realtimeURL =
  process.env.E2E_REALTIME_URL ?? "http://127.0.0.1:18081"
const provisioningOutput = process.env.E2E_PROVISIONING_OUTPUT
const replacementRealtimePIDFile =
  process.env.E2E_REALTIME_REPLACEMENT_PID_FILE

test("workspace authority, realtime reconnect, operator changes, and unavailable states", async ({
  browser,
  page,
}) => {
  test.skip(!provisioningOutput, "E2E_PROVISIONING_OUTPUT is required")

  await installControlledReconnectBackoff(page)
  const customerContext = page.context()
  await abortFirstRealtimeRequest(page)
  await test.step("provisioned Admin receives an authenticated session", async () => {
    await signInAs(page, "admin@abita.test", "Fixture Admin")
    await expectNoOpenTasks(page)
    const workspaceSelector = page.getByRole("button", {
      name: "Workspace selector",
    })
    await expect(workspaceSelector).toHaveAttribute("title", /Abita Eye Group/)
    await expect(workspaceSelector).toHaveAttribute("title", /All offices/)
    await expect(page.locator('[data-testid="mounted-workspace"][data-connection="connected"]')).toBeVisible()
    await expect(page.getByRole("button", { name: "Analytics", exact: true })).toBeVisible()
    await expect(page.getByRole("button", { name: "Command Center", exact: true })).toHaveCount(0)
  })

  await test.step("cross-Location expansion is denied without protected data", async () => {
    const token = await accessToken(page)
    const response = await page.request.get(
      `${portalURL}/v1/workspace?practiceId=00000000-0000-0000-0000-000000000001&locationId=00000000-0000-0000-0000-000000000002`,
      {
        headers: {
          authorization: `Bearer ${token}`,
          origin: webURL,
        },
      },
    )
    expect(response.status()).toBe(403)
    const body = await response.json()
    expect(body).toEqual({
      error: expect.objectContaining({
        code: "ACCESS_DENIED",
        retryable: false,
      }),
    })
    expect(JSON.stringify(body)).not.toContain("Abita Eye Group")
  })

  const customerState = await customerContext.storageState()
  const secondCustomerContext = await browser.newContext({
    storageState: customerState,
  })
  await installControlledReconnectBackoff(secondCustomerContext)
  const secondCustomerPage = await secondCustomerContext.newPage()
  await abortFirstRealtimeRequest(secondCustomerPage)
  await secondCustomerPage.goto("/workspace?view=work")
  await expectNoOpenTasks(secondCustomerPage)
  await expect(
    secondCustomerPage.locator('[data-testid="mounted-workspace"][data-connection="connected"]'),
  ).toBeVisible()
  await test.step("both established browsers recover from realtime instance death", async () => {
    const realtimePID = Number(process.env.E2E_REALTIME_PID)
    const runtimeBinary = process.env.E2E_RUNTIME_BINARY
    expect(Number.isInteger(realtimePID)).toBeTruthy()
    expect(runtimeBinary).toBeTruthy()
    let firstBrowserRefetches = 0
    let secondBrowserRefetches = 0
    page.on("request", (request) => {
      if (request.url().startsWith(`${portalURL}/v1/workspace`)) {
        firstBrowserRefetches += 1
      }
    })
    secondCustomerPage.on("request", (request) => {
      if (request.url().startsWith(`${portalURL}/v1/workspace`)) {
        secondBrowserRefetches += 1
      }
    })

    await Promise.all([page, secondCustomerPage].map(shortenReconnectBackoff))

    process.kill(realtimePID, "SIGKILL")
    await expect(
      page.locator('[data-testid="mounted-workspace"][data-connection="degraded"]'),
    ).toBeVisible()
    await expect(
      secondCustomerPage.locator('[data-testid="mounted-workspace"][data-connection="degraded"]'),
    ).toBeVisible()

    const realtimeEndpoint = new URL(realtimeURL)
    const realtimePort = Number(realtimeEndpoint.port)
    expect(Number.isInteger(realtimePort)).toBeTruthy()
    await expect
      .poll(() => canListen(realtimeEndpoint.hostname, realtimePort), {
        message: `realtime port ${realtimeEndpoint.hostname}:${realtimePort} was not released`,
        timeout: 5_000,
      })
      .toBe(true)

    const replacementRealtime = spawn(runtimeBinary!, [], {
      env: {
        ...process.env,
        ACUITY_RUNTIME_ROLE: "realtime",
        DATABASE_URL: process.env.E2E_DATABASE_URL,
        DATABASE_POOL_MAX: "3",
        DATABASE_ACQUIRE_TIMEOUT_MS: "1500",
        HTTP_PORT: String(realtimePort),
        BROWSER_ORIGIN: webURL,
        BETTER_AUTH_JWKS_URL: `${webURL}/api/auth/jwks`,
        BETTER_AUTH_ISSUER: webURL,
        PORTAL_API_AUDIENCE: portalURL,
        REALTIME_HEARTBEAT_SECONDS: "2",
        REALTIME_STREAM_SECONDS: "30",
        REALTIME_STREAM_JITTER_SECONDS: "5",
        REALTIME_REVALIDATE_SECONDS: "2",
        REALTIME_RECONNECT_MIN_MS: "100",
        REALTIME_RECONNECT_MAX_SECONDS: "2",
      },
      stdio: ["ignore", "inherit", "inherit"],
    })
    expect(replacementRealtime.pid).toBeTruthy()
    expect(replacementRealtimePIDFile).toBeTruthy()
    await writeFile(
      replacementRealtimePIDFile!,
      String(replacementRealtime.pid),
      "utf8",
    )
    replacementRealtime.unref()
    const readinessURL = new URL("/health/ready", realtimeEndpoint).toString()
    await expect
      .poll(
        async () => {
          if (
            replacementRealtime.exitCode !== null ||
            replacementRealtime.signalCode !== null
          ) {
            return `exited: ${replacementRealtime.exitCode ?? replacementRealtime.signalCode}`
          }
          try {
            const response = await fetch(readinessURL)
            return response.ok ? "ready" : `HTTP ${response.status}`
          } catch (error) {
            return error instanceof Error ? error.message : String(error)
          }
        },
        {
          message: "replacement realtime runtime did not become ready",
          timeout: 10_000,
        },
      )
      .toBe("ready")

    await Promise.all([
      expect(page.locator('[data-testid="mounted-workspace"][data-connection="connected"]')).toBeVisible({ timeout: 20_000 }),
      expect(
        secondCustomerPage.locator('[data-testid="mounted-workspace"][data-connection="connected"]'),
      ).toBeVisible({ timeout: 20_000 }),
    ])
    expect(firstBrowserRefetches).toBeGreaterThan(0)
    expect(secondBrowserRefetches).toBeGreaterThan(0)
  })

  const operatorContext = await browser.newContext()
  const operatorPage = await operatorContext.newPage()
  await test.step("Platform Operator change reaches a connected Admin, and only the Operator is offered Command Center", async () => {
    await signInAs(operatorPage, "founder@acuity.test", "Fixture Founder")
    await expectNoOpenTasks(operatorPage)
    const initialVersion = Number(
      await page.getByTestId("mounted-workspace").getAttribute(
        "data-workspace-version",
      ),
    )
    const operatorToken = await accessToken(operatorPage)
    const accessResponse = await operatorPage.request.get(
      `${portalURL}/v1/access`,
      { headers: { authorization: `Bearer ${operatorToken}` } },
    )
    expect(accessResponse.ok()).toBeTruthy()
    const access = (await accessResponse.json()) as {
      practices: Array<{
        id: string
        name: string
        locations: Array<{ id: string; name: string }>
      }>
    }
    const operatorPractice = access.practices.find(
      (practice) => practice.name === "Abita Eye Group",
    )
    expect(operatorPractice?.id).toBeTruthy()
    const mutation = await operatorPage.request.post(
      `${portalURL}/v1/practices/${operatorPractice!.id}/locations`,
      {
        headers: {
          authorization: `Bearer ${operatorToken}`,
          origin: webURL,
        },
        data: {
          key: "fixture-location-7",
          name: "Fixture Location 7",
        },
      },
    )
    expect(mutation.status()).toBe(201)
    await expect
      .poll(async () =>
        Number(
          await page.getByTestId("mounted-workspace").getAttribute(
            "data-workspace-version",
          ),
        ),
      )
      .toBeGreaterThan(initialVersion)

    await expect(operatorPage.getByRole("button", { name: "Command Center" })).toBeVisible()
  })

  await test.step("persisted theme, outage, and denied access", async () => {
    await page.goto("/workspace?view=work")
    await expectNoOpenTasks(page)
    await page.getByRole("button", { name: "Account menu" }).click()
    await page.getByRole("button", { name: "Dark", exact: true }).click()
    await expect(page.locator("html")).toHaveClass(/dark/)
    await page.reload()
    await expect(page.locator("html")).toHaveClass(/dark/)

    const authenticatedState = await page.context().storageState()
    const unavailableContext = await browser.newContext({
      storageState: authenticatedState,
    })
    const unavailablePage = await unavailableContext.newPage()
    await unavailablePage.route(`${portalURL}/v1/access`, (route) =>
      route.abort(),
    )
    await unavailablePage.goto("/workspace")
    await expect(
      unavailablePage.getByText("Workspace temporarily disconnected"),
    ).toBeVisible()
    await unavailableContext.close()

    const deniedContext = await browser.newContext({
      storageState: authenticatedState,
    })
    const deniedPage = await deniedContext.newPage()
    await deniedPage.route(`${portalURL}/v1/access`, (route) =>
      route.fulfill({
        status: 403,
        contentType: "application/json",
        body: JSON.stringify({
          error: {
            code: "ACCESS_DENIED",
            message: "The requested access is not available.",
            correlationId: "browser-evidence",
            retryable: false,
          },
        }),
      }),
    )
    await deniedPage.goto("/workspace")
    await expect(deniedPage.getByText("Workspace access unavailable")).toBeVisible()
    await deniedContext.close()
  })

  await operatorContext.close()
  await secondCustomerContext.close()
})

async function accessToken(page: Page): Promise<string> {
  const response = await page.request.get(`${webURL}/api/auth/token`)
  expect(response.ok()).toBeTruthy()
  return ((await response.json()) as { token: string }).token
}

async function expectNoOpenTasks(page: Page) {
  const patients = page.getByRole("group", { name: "Patients with open work", exact: true })
  await expect(patients).toBeVisible()
  await expect(patients.getByText("Nothing waiting here.")).toBeVisible()
  await expect(page.getByTestId("patient-work-footer")).toHaveText("0 patients need you")
}

async function abortFirstRealtimeRequest(page: Page) {
  let aborted = false
  await page.route(`${realtimeURL}/v1/events**`, async (route) => {
    if (!aborted) {
      aborted = true
      await route.abort()
      return
    }
    await route.continue()
  })
}

async function installControlledReconnectBackoff(
  target: Page | BrowserContext,
) {
  await target.addInitScript(() => {
    const state = globalThis as typeof globalThis & {
      __acuityReconnectBackoff?: { enabled: boolean }
    }
    const originalRandom = Math.random
    state.__acuityReconnectBackoff = { enabled: false }
    Math.random = () =>
      state.__acuityReconnectBackoff?.enabled ? 0.05 : originalRandom()
  })
}

async function shortenReconnectBackoff(page: Page) {
  await page.evaluate(() => {
    const state = globalThis as typeof globalThis & {
      __acuityReconnectBackoff?: { enabled: boolean }
    }
    if (!state.__acuityReconnectBackoff) {
      throw new Error("reconnect backoff control is unavailable")
    }
    state.__acuityReconnectBackoff.enabled = true
  })
}

function canListen(host: string, port: number): Promise<boolean> {
  return new Promise((resolve) => {
    const server = createServer()
    server.once("error", () => resolve(false))
    server.listen({ host, port, exclusive: true }, () => {
      server.close((error) => resolve(!error))
    })
  })
}
