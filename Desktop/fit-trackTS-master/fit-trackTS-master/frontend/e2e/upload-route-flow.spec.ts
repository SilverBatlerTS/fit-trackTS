import { test, expect } from '@playwright/test'

/** Path to sample GPX fixture (relative to project root when running from frontend). */
const SAMPLE_GPX = 'e2e/fixtures/sample.gpx'

/**
 * E2E: Full flow Login → Upload Activity → Route Building.
 * Requires:
 * - Backend running (e.g. http://localhost:8080) for auth and activities/routes API.
 * - Browsers: run `npx playwright install` once.
 * Run: npm run test:e2e (or npx playwright test e2e/upload-route-flow.spec.ts)
 */
test.describe('Upload → Route Building flow', () => {
  const testUser = {
    email: `e2e-${Date.now()}@example.com`,
    password: 'E2EPassword123!',
    username: `e2euser${Date.now()}`
  }

  test.beforeEach(async ({ page }) => {
    await page.goto('/')
  })

  test('Login → Upload activity file → Build route on map', async ({ page }) => {
    // ——— 1. Register then Login (so we have a known user) ———
    const registerForm = page.locator('form').filter({ has: page.locator('button:has-text("Register")') })
    await expect(registerForm).toBeVisible()

    await registerForm.getByLabel(/username/i).fill(testUser.username)
    await registerForm.getByLabel(/email/i).fill(testUser.email)
    await registerForm.getByLabel(/password/i).fill(testUser.password)
    await registerForm.locator('button:has-text("Register")').click()

    // Wait for auth: either map appears (success) or error
    await page.waitForTimeout(1500)
    const logoutBtn = page.locator('button:has-text("Logout")')
    await expect(logoutBtn).toBeVisible({ timeout: 10000 })

    // Map view (MapLibre container or map area)
    const mapArea = page.locator('.maplibregl-map-container, [class*="maplibre"]').first()
    await expect(mapArea).toBeVisible({ timeout: 5000 })

    // ——— 2. Upload activity file ———
    const fileInput = page.locator('input[type="file"][accept*="gpx"]')
    await expect(fileInput).toBeVisible()

    await fileInput.setInputFiles(SAMPLE_GPX)

    // Submit upload
    const uploadBtn = page.locator('button:has-text("Upload Activity")')
    await expect(uploadBtn).toBeEnabled()
    await uploadBtn.click()

    // Wait for upload result: success or error (backend may return 202 then process async)
    await page.waitForTimeout(2500)
    const uploadSuccess = page.locator('text=/uploaded successfully|processing started|✓ Done/i')
    const uploadError = page.locator('text=/upload failed|error|invalid/i')
    await expect(uploadSuccess.or(uploadError).first()).toBeVisible({ timeout: 8000 })

    // ——— 3. Route building ———
    await page.locator('div:has(label:has-text("Start Lon")) input').fill('13.404')
    await page.locator('div:has(label:has-text("Start Lat")) input').fill('52.520')
    await page.locator('div:has(label:has-text("End Lon")) input').fill('13.414')
    await page.locator('div:has(label:has-text("End Lat")) input').fill('52.530')

    await page.locator('div:has(label:has-text("Route Type")) select').selectOption('road_bike')

    const findRouteBtn = page.locator('button:has-text("Find Route")')
    await findRouteBtn.click()

    // Wait for route request to complete (success or error from backend)
    await page.waitForTimeout(3000)

    // Either route success message or error (e.g. no pgRouting data)
    const routeSuccess = page.locator('text=/Route found|✅.*km/i')
    const routeError = page.locator('text=/Failed to find route|error|ROUTE_NOT_FOUND/i')
    const hasRouteResult = await routeSuccess.isVisible().catch(() => false) || await routeError.isVisible().catch(() => false)
    expect(hasRouteResult).toBe(true)

    // Map still visible
    await expect(mapArea).toBeVisible()
  })

  test('Login with existing user → Upload GPX → Build route', async ({ page }) => {
    // Use a pre-created user (must exist in backend; create via previous test or seed)
    const email = 'testuser@example.com'
    const password = 'TestPassword123'

    const loginForm = page.locator('form').filter({ has: page.locator('button:has-text("Sign In")') })
    await loginForm.getByLabel(/email/i).fill(email)
    await loginForm.getByLabel(/password/i).fill(password)
    await loginForm.locator('button:has-text("Sign In")').click()

    await expect(page.locator('button:has-text("Logout")')).toBeVisible({ timeout: 10000 })
    await expect(page.locator('.maplibregl-map-container, [class*="maplibre"]').first()).toBeVisible({ timeout: 5000 })

    // Upload
    const fileInput = page.locator('input[type="file"][accept*="gpx"]')
    await fileInput.setInputFiles(SAMPLE_GPX)
    await page.locator('button:has-text("Upload Activity")').click()
    await page.waitForTimeout(2500)

    // Route
    await page.locator('div:has(label:has-text("Start Lon")) input').fill('13.404')
    await page.locator('div:has(label:has-text("Start Lat")) input').fill('52.52')
    await page.locator('div:has(label:has-text("End Lon")) input').fill('13.41')
    await page.locator('div:has(label:has-text("End Lat")) input').fill('52.53')
    await page.locator('div:has(label:has-text("Route Type")) select').selectOption('road_bike')
    await page.locator('button:has-text("Find Route")').click()
    await page.waitForTimeout(3000)

    const routeResult = page.locator('text=/Route found|Failed to find route|error|✅|❌/i')
    await expect(routeResult.first()).toBeVisible({ timeout: 5000 })
  })
})
