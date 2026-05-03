import { test, expect } from '@playwright/test'

test.describe('Dashboard', () => {
  test('homepage loads successfully', async ({ page }) => {
    await page.goto('/')
    await expect(page).toHaveTitle(/Incident/i)
  })

  test('can navigate to incidents', async ({ page }) => {
    await page.goto('/')
    // This test will be expanded once the dashboard pages are complete
    await expect(page).toBeDefined()
  })
})