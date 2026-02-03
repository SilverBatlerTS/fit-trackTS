import { test, expect } from '@playwright/test'

test.describe('FitTrack E2E - Critical User Flows', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('http://localhost:5173')
  })

  test('should register new user and login', async ({ page }) => {
    // Register flow
    const emailInput = page.locator('input[type="email"]').first()
    const passwordInput = page.locator('input[type="password"]').first()
    const registerBtn = page.locator('button:has-text("Register")')

    await emailInput.fill('testuser@example.com')
    await passwordInput.fill('TestPassword123')
    await registerBtn.click()

    // Wait for auth to complete
    await page.waitForURL('**', { timeout: 5000 })

    // Verify authenticated state
    const logoutBtn = page.locator('button:has-text("Logout")')
    await expect(logoutBtn).toBeVisible()
  })

  test('should login with existing credentials', async ({ page }) => {
    const emailInput = page.locator('form').first().locator('input[type="email"]')
    const passwordInput = page.locator('form').first().locator('input[type="password"]')
    const loginBtn = page.locator('button:has-text("Sign In")')

    await emailInput.fill('testuser@example.com')
    await passwordInput.fill('TestPassword123')
    await loginBtn.click()

    // Wait for redirect to map
    await page.waitForSelector('[class*="maplibre"]', { timeout: 5000 })

    // Verify map is visible
    const mapContainer = page.locator('[class*="maplibre"]')
    await expect(mapContainer).toBeVisible()
  })

  test('should build a route from start to end point', async ({ page }) => {
    // First login
    await page.fill('input[type="email"]', 'testuser@example.com')
    await page.fill('input[type="password"]', 'TestPassword123')
    await page.click('button:has-text("Sign In")')

    await page.waitForSelector('[class*="maplibre"]', { timeout: 5000 })

    // Fill route builder form
    await page.fill('input[placeholder*="Start Latitude"]', '52.520')
    await page.fill('input[placeholder*="Start Longitude"]', '13.404')
    await page.fill('input[placeholder*="End Latitude"]', '52.530')
    await page.fill('input[placeholder*="End Longitude"]', '13.414')

    // Select route type
    const routeTypeSelect = page.locator('select, [role="combobox"]').first()
    await routeTypeSelect.selectOption('road_bike')

    // Find route
    const findRouteBtn = page.locator('button:has-text("Find Route")')
    await findRouteBtn.click()

    // Wait for route response
    await page.waitForTimeout(2000)

    // Verify route geometry is drawn on map (look for SVG line or similar)
    const routeLine = page.locator('svg path, canvas')
    await expect(routeLine).toBeVisible()
  })

  test('should display error on invalid route parameters', async ({ page }) => {
    // Login first
    await page.fill('input[type="email"]', 'testuser@example.com')
    await page.fill('input[type="password"]', 'TestPassword123')
    await page.click('button:has-text("Sign In")')

    await page.waitForSelector('[class*="maplibre"]', { timeout: 5000 })

    // Try to find route with invalid coordinates
    await page.fill('input[placeholder*="Start Latitude"]', 'invalid')
    const findRouteBtn = page.locator('button:has-text("Find Route")')
    await findRouteBtn.click()

    // Should show error
    const errorMsg = page.locator('text=/error|invalid/i')
    await expect(errorMsg).toBeVisible({ timeout: 2000 })
  })

  test('should logout and redirect to login screen', async ({ page }) => {
    // Login first
    await page.fill('input[type="email"]', 'testuser@example.com')
    await page.fill('input[type="password"]', 'TestPassword123')
    await page.click('button:has-text("Sign In")')

    await page.waitForSelector('[class*="maplibre"]', { timeout: 5000 })

    // Logout
    const logoutBtn = page.locator('button:has-text("Logout")')
    await logoutBtn.click()

    // Verify back to login screen
    const loginForm = page.locator('form').first()
    await expect(loginForm).toBeVisible()

    // Token should be removed from localStorage
    const token = await page.evaluate(() => localStorage.getItem('ft_access_token'))
    expect(token).toBeNull()
  })
})
