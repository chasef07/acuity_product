import { expect, test } from "@playwright/test"

test("mobile menu opens as a dropdown with grouped links", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto("/")

  const banner = page.getByRole("banner")
  await expect(banner.getByRole("navigation", { name: "Main navigation" })).toBeHidden()
  const menuButton = banner.getByRole("button", { name: "Open menu" })
  await menuButton.click()
  const menu = banner.getByRole("navigation", { name: "Mobile navigation" })
  await expect(menu).toBeVisible()
  for (const group of ["Platform", "Integrations", "Company"]) {
    await expect(menu.getByRole("button", { name: group })).toBeVisible()
  }
  await expect(menu.getByRole("link", { name: "Blog", exact: true })).toBeVisible()
  await expect(menu.getByRole("link", { name: "Build with us", exact: true })).toBeVisible()

  await menu.getByRole("button", { name: "Platform" }).click()
  await menu.getByRole("link", { name: /^Acuity Systems/ }).click()
  await expect(page).toHaveURL(/\/platform\/systems$/)
  await expect(menu).toBeHidden()

  await banner.getByRole("button", { name: "Open menu" }).click()
  await page.keyboard.press("Escape")
  await expect(menu).toBeHidden()
  await expect(banner.getByRole("button", { name: "Open menu" })).toBeFocused()
})

test("retired commercial routes and their legacy aliases return 404", async ({
  request,
}) => {
  for (const route of [
    "/ai-receptionist-vs-medical-answering-service",
    "/case-studies/ophthalmology-patient-access",
    "/specialties/ophthalmology",
  ]) {
    expect((await request.get(route, { maxRedirects: 0 })).status()).toBe(404)
  }
})

test("legacy SEO routes redirect only to equivalent current pages", async ({ request }) => {
  const redirects = [
    ["/about", "/who-we-are"],
    ["/advancedmd-ai-receptionist", "/integrations/advancedmd"],
    ["/partners/advancedmd", "/integrations/advancedmd"],
    ["/partners", "/integrations"],
    ["/partnerships", "/integrations"],
    ["/integrations/stedi", "/integrations"],
    ["/method", "/platform/strategy"],
    ["/ai-receptionist-for-ophthalmology", "/ai-receptionist"],
    ["/ophthalmology-answering-service", "/ai-receptionist"],
    ["/after-hours-answering-service-ophthalmology", "/ai-receptionist"],
    ["/insights/best-ai-answering-service-ophthalmology", "/ai-receptionist"],
    ["/insights/ai-receptionist-vs-traditional-answering-service", "/ai-receptionist"],
    ["/faq", "/ai-receptionist"],
  ] as const

  for (const [source, destination] of redirects) {
    const response = await request.get(source, { maxRedirects: 0 })
    expect(response.status()).toBe(308)
    expect(response.headers().location).toBe(destination)
    expect((await request.get(destination)).status()).toBe(200)
  }

  const campaignRedirect = await request.get(
    "/advancedmd-ai-receptionist?utm_source=marketplace",
    { maxRedirects: 0 },
  )
  expect(campaignRedirect.status()).toBe(308)
  expect(campaignRedirect.headers().location).toBe(
    "/integrations/advancedmd?utm_source=marketplace",
  )

  for (const route of [
    "/insights",
    "/press",
    "/blog/database-is-your-brain",
    "/insights/how-ai-can-improve-front-desk-efficiency",
    "/insights/hidden-cost-of-missed-calls-ophthalmology",
    "/insights/after-hours-call-capture-ophthalmology",
    "/insights/ai-receptionists-first-layer-of-triage-eye-care",
  ]) {
    expect((await request.get(route, { maxRedirects: 0 })).status()).toBe(404)
  }
})

test("public responses include conservative browser security headers", async ({ request }) => {
  const response = await request.get("/")
  expect(response.headers()["strict-transport-security"]).toBe("max-age=31536000")
  expect(response.headers()["x-content-type-options"]).toBe("nosniff")
  expect(response.headers()["referrer-policy"]).toBe("strict-origin-when-cross-origin")
  expect(response.headers()["permissions-policy"]).toBe(
    "camera=(), geolocation=(), payment=()",
  )
})

test("public pages expose canonical metadata and browser identity assets", async ({
  page,
  request,
}) => {
  const publicPages = [
    "/",
    "/ai-receptionist",
    "/integrations",
    "/integrations/advancedmd",
    "/platform/agents",
    "/platform/systems",
    "/platform/teammates",
    "/platform/deployment",
    "/platform/strategy",
    "/who-we-are",
    "/work-with-us",
    "/security",
    "/privacy-policy",
    "/terms-of-service",
  ].map((route) => ({ route, canonical: route === "/" ? "https://acuityhealth.io" : `https://acuityhealth.io${route}` }))

  const titles = new Set<string>()
  for (const { route, canonical } of publicPages) {
    await page.goto(route)
    await expect(page.locator('meta[name="description"]')).toHaveAttribute("content", /.+/)
    await expect(page.locator('link[rel="canonical"]')).toHaveAttribute("href", canonical)
    await expect(page.locator('meta[name="robots"]')).toHaveAttribute("content", "index, follow")
    await expect(page.locator('meta[property="og:title"]')).toHaveAttribute("content", /.+/)
    await expect(page.locator('meta[property="og:description"]')).toHaveAttribute("content", /.+/)
    await expect(page.locator('meta[property="og:image"]')).toHaveAttribute(
      "content",
      /\/opengraph-image/,
    )
    await expect(page.locator('meta[name="twitter:card"]')).toHaveAttribute(
      "content",
      "summary_large_image",
    )
    await expect(page.locator('meta[name="twitter:image"]')).toHaveAttribute(
      "content",
      /\/opengraph-image/,
    )
    await expect(page.locator('link[rel="manifest"]')).toHaveAttribute(
      "href",
      "/manifest.webmanifest",
    )
    await expect(page.locator('link[rel="apple-touch-icon"]')).toHaveAttribute(
      "href",
      "/apple-touch-icon.png",
    )
    await expect(page).toHaveTitle(/.+/)
    titles.add(await page.title())
  }
  expect(titles.size).toBe(publicPages.length)

  await page.goto("/sign-in")
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute(
    "content",
    /noindex, nofollow/,
  )

  const missingPage = await page.goto("/definitely-not-a-public-page")
  expect(missingPage?.status()).toBe(404)
  const missingPageRobots = page.locator('meta[name="robots"]')
  await expect(missingPageRobots).toHaveCount(1)
  await expect(missingPageRobots).toHaveAttribute("content", "noindex")

  const robots = await request.get("/robots.txt")
  expect(robots.ok()).toBe(true)
  const robotsText = await robots.text()
  expect(robotsText).toContain("Allow: /")
  expect(robotsText).toContain("Disallow: /api/")
  expect(robotsText).toContain("Disallow: /workspace")
  expect(robotsText).toContain("Sitemap: https://acuityhealth.io/sitemap.xml")

  const sitemap = await request.get("/sitemap.xml")
  expect(sitemap.ok()).toBe(true)
  expect(sitemap.headers()["content-type"]).toContain("application/xml")
  const sitemapXml = await sitemap.text()
  expect(sitemapXml).toContain('<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"')
  for (const { route, canonical } of publicPages) {
    const sitemapUrl = route === "/" ? `${canonical}/` : canonical
    expect(sitemapXml).toContain(`<loc>${sitemapUrl}</loc>`)
  }
  expect(sitemapXml).not.toContain("/sign-in")
  expect(sitemapXml).not.toContain("/workspace")

  for (const asset of [
    { route: "/favicon.ico", contentType: "image/x-icon" },
    { route: "/icon.svg", contentType: "image/svg+xml" },
    { route: "/favicon-32x32.png", contentType: "image/png" },
    { route: "/favicon-16x16.png", contentType: "image/png" },
    { route: "/apple-touch-icon.png", contentType: "image/png" },
    { route: "/manifest.webmanifest", contentType: "application/manifest+json" },
    { route: "/opengraph-image", contentType: "image/png" },
  ]) {
    const response = await request.get(asset.route)
    expect(response.ok()).toBe(true)
    expect(response.headers()["content-type"]).toContain(asset.contentType)
    expect((await response.body()).byteLength).toBeGreaterThan(0)
  }

  const manifest = await request.get("/manifest.webmanifest")
  const manifestJson = await manifest.json()
  expect(manifestJson.icons).toEqual(
    expect.arrayContaining([
      expect.objectContaining({ src: "/icon-192x192.png", sizes: "192x192" }),
      expect.objectContaining({ src: "/icon-512x512.png", sizes: "512x512" }),
      expect.objectContaining({ src: "/icon-maskable-512x512.png", purpose: "maskable" }),
    ]),
  )

  await page.goto("/")
  const structuredData = await page
    .locator('script[type="application/ld+json"]')
    .textContent()
  expect(structuredData).not.toBeNull()
  const schema = JSON.parse(structuredData ?? "{}")
  expect(schema["@context"]).toBe("https://schema.org")
  expect(schema["@graph"]).toEqual(
    expect.arrayContaining([
      expect.objectContaining({
        "@type": "Organization",
        name: "Acuity Health",
        legalName: "Data Buddies Solutions LLC",
        url: "https://acuityhealth.io",
        sameAs: expect.arrayContaining([
          "https://www.linkedin.com/company/acuityhealth/",
          "https://www.advancedmd.com/integrations/marketplace/acuity-health/",
        ]),
      }),
      expect.objectContaining({
        "@type": "WebSite",
        name: "Acuity Health",
        url: "https://acuityhealth.io",
      }),
    ]),
  )
})

test("working-session form submits to Formspree and confirms in place", async ({ page }) => {
  let submittedPayload = ""
  await page.route("https://formspree.io/f/xgaevpbr", async (route) => {
    const request = route.request()
    submittedPayload = request.postData() ?? ""
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ ok: true }),
    })
  })

  await page.goto("/work-with-us")

  await expect(page.getByText(/may use this information to respond/)).toBeVisible()
  await expect(
    page.locator("#conversation").getByRole("link", { name: "Privacy Policy" }),
  ).toHaveAttribute("href", "/privacy-policy")

  await page.getByLabel("Your name").fill("Taylor Example")
  await page.getByLabel("Work email").fill("taylor@example.com")
  await page.getByLabel("Role").fill("Practice administrator")
  await page.getByLabel("Number of locations").fill("4")
  await page.getByLabel("Practice").fill("Example Medical Group")
  await page.getByLabel("EMR / PM system").fill("AdvancedMD")
  await page
    .getByLabel("Which patient-access workflow should we focus on?")
    .fill("New-patient scheduling")
  await page
    .getByLabel("Which KPIs or operational impact should we improve?")
    .fill("Time to appointment and call abandonment")
  await expect(page.getByLabel("How did you hear about us?")).toHaveValue("")
  await page.getByLabel("How did you hear about us?").selectOption("LinkedIn")

  await page.getByRole("button", { name: "Request a working session" }).click()
  await expect(
    page.getByText("Thanks. We’ll review the workflow and follow up shortly."),
  ).toBeVisible()
  await expect(page).toHaveURL(/\/work-with-us$/)
  for (const value of [
    "Taylor Example",
    "taylor@example.com",
    "Practice administrator",
    "4",
    "Example Medical Group",
    "AdvancedMD",
    "New-patient scheduling",
    "Time to appointment and call abandonment",
    "LinkedIn",
  ]) {
    expect(submittedPayload).toContain(value)
  }
  expect(submittedPayload).toContain('name="emrPmSystem"')
})

const marketplaceCampaign =
  "utm_source=advancedmd_marketplace&utm_medium=referral&utm_campaign=amd_marketplace"

for (const { name, landing, cta } of [
  {
    name: "Marketplace section",
    landing: "/integrations/advancedmd",
    cta: "Request a working session",
  },
  {
    name: "hero",
    landing: `/integrations/advancedmd?${marketplaceCampaign}`,
    cta: "Discuss AdvancedMD",
  },
]) {
  test(`AdvancedMD Marketplace visitors using the ${name} submit a tagged form`, async ({ page }) => {
    let submittedPayload = ""
    await page.route("https://formspree.io/f/xgaevpbr", async (route) => {
      submittedPayload = route.request().postData() ?? ""
      await route.fulfill({ status: 200, json: { ok: true } })
    })

    await page.goto(landing, { referer: "https://www.advancedmd.com/" })
    await page.getByRole("main").getByRole("link", { name: cta }).click()
    await expect(page).toHaveURL(`/work-with-us?${marketplaceCampaign}`)
    await expect(page.getByLabel("How did you hear about us?")).toHaveValue("AdvancedMD Marketplace")

    await page.getByLabel("Your name").fill("Taylor Example")
    await page.getByLabel("Work email").fill("taylor@example.com")
    await page.getByLabel("Role").fill("Practice administrator")
    await page.getByLabel("Number of locations").fill("4")
    await page.getByLabel("Practice").fill("Example Medical Group")
    await page
      .getByLabel("Which patient-access workflow should we focus on?")
      .fill("New-patient scheduling")
    await page
      .getByLabel("Which KPIs or operational impact should we improve?")
      .fill("Time to appointment")
    await page.getByRole("button", { name: "Request a working session" }).click()
    await expect(
      page.getByText("Thanks. We’ll review the workflow and follow up shortly."),
    ).toBeVisible()

    for (const [field, value] of [
      ["leadSource", "AdvancedMD Marketplace"],
      ["utm_source", "advancedmd_marketplace"],
      ["utm_medium", "referral"],
      ["utm_campaign", "amd_marketplace"],
      ["referrer", "https://www.advancedmd.com/"],
    ]) {
      expect(submittedPayload).toContain(`name="${field}"\r\n\r\n${value}\r\n`)
    }
  })
}

test("the landing campaign follows every working-session link on the AdvancedMD page", async ({
  page,
}) => {
  await page.goto(`/integrations/advancedmd?${marketplaceCampaign}&other=ignored`)
  const tagged = `/work-with-us?${marketplaceCampaign}`
  const footer = page.getByRole("contentinfo")
  for (const link of [
    page.getByRole("banner").getByRole("link", { name: "Build with us" }),
    page.getByRole("main").getByRole("link", { name: "Build with us" }),
    footer.getByRole("link", { name: "Build with us" }),
    footer.getByRole("link", { name: "Work With Us", exact: true }),
  ]) {
    await expect(link).toHaveAttribute("href", tagged)
  }

  await page.setViewportSize({ width: 390, height: 844 })
  await page.getByRole("button", { name: "Open menu" }).click()
  await page
    .getByRole("navigation", { name: "Mobile navigation" })
    .getByRole("link", { name: "Build with us" })
    .click()
  await expect(page).toHaveURL(tagged)
  await expect(page.getByLabel("How did you hear about us?")).toHaveValue("AdvancedMD Marketplace")
})
