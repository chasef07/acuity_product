import { expect, type Page } from "@playwright/test"
import type { RailFilter } from "../src/lib/vocabulary"

const webURL = process.env.E2E_BASE_URL ?? "http://127.0.0.1:13000"

export async function signInAs(page: Page, email: string, name: string, path = "/workspace?view=work") {
  const response = await page.request.post(`${webURL}/api/test/session`, {
    data: { email, name },
  })
  expect(response.ok()).toBeTruthy()
  await page.goto(path)
}

export function patientRow(page: Page, phone: string) {
  return page.locator(`[data-testid="patient-row"][data-phone="${phone}"]`)
}

export async function showPatientTask(page: Page, phone: string) {
  const row = patientRow(page, phone)
  await expect(row).toBeVisible()
  await expect(async () => {
    await expect(page.getByTestId("patient-list-updated")).toHaveText("")
    const top = await row.getAttribute("data-task-id", { timeout: 1_000 })
    const shown = page.locator(
      `[data-testid="context-panel"][data-state="open"] [data-expanded="true"][data-patient-task-id="${top}"]`,
    )
    if (await shown.count() === 0) await row.getByRole("button").click({ timeout: 1_000 })
    await expect(shown).toBeVisible({ timeout: 2_000 })
  }).toPass({ timeout: 15_000 })
}

export function railFilter(page: Page, filter: RailFilter) {
  return page.getByRole("group", { name: "Filter patients", exact: true }).locator(`[data-filter="${filter}"]`)
}

export async function openAgentPage(page: Page, name: string) {
  const home = page.getByRole("navigation", { name: "Workspace" }).getByRole("button", { name: "Home", exact: true })
  const destination = page.getByRole("navigation", { name: "Manage agent" }).getByRole("button", { name, exact: true })
  await expect(async () => {
    if (await home.getAttribute("aria-expanded") !== "true") await home.click()
    await expect(destination).toBeInViewport({ ratio: 1, timeout: 500 })
    await destination.click({ timeout: 1000 })
  }).toPass({ timeout: 10_000 })
}

export async function selectCommandCenterPage(page: Page, name: "Calls" | "Summary" | "Breakdowns" | "Tools" | "Cost" | "Judges") {
  const commandCenter = page.getByRole("navigation", { name: "Workspace", exact: true }).getByRole("button", { name: "Command Center", exact: true })
  const destination = page.getByRole("navigation", { name: "Command Center", exact: true }).getByRole("button", { name, exact: true })
  await expect(async () => {
    if (await commandCenter.getAttribute("aria-expanded") !== "true") await commandCenter.click()
    await expect(destination).toBeInViewport({ ratio: 1, timeout: 500 })
    await destination.click({ timeout: 1000 })
  }).toPass({ timeout: 10_000 })
}

export async function selectAnalyticsPage(page: Page, name: "Bookings" | "Call volume" | "Duration" | "Staff") {
  const analytics = page.getByRole("navigation", { name: "Workspace", exact: true }).getByRole("button", { name: "Analytics", exact: true })
  const destination = page.getByRole("navigation", { name: "Analytics", exact: true }).getByRole("button", { name, exact: true })
  await expect(async () => {
    if (await analytics.getAttribute("aria-expanded") !== "true") await analytics.click()
    await expect(destination).toBeInViewport({ ratio: 1, timeout: 500 })
    await destination.click({ timeout: 1000 })
  }).toPass({ timeout: 10_000 })
}
