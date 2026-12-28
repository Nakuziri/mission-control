import { test, expect } from '@playwright/test';

test.describe('Mission Control Dashboard', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to the local dev server (simulated or actual)
    await page.goto('http://localhost:3000');
  });

  test('should display active agents in the grid', async ({ page }) => {
    const activeGrid = page.locator('h2:has-text("Active Missions")');
    await expect(activeGrid).toBeVisible();
    // Verify at least one card exists (assuming mock data is present)
    const cards = page.locator('.grid > div');
    expect(cards.count()).toBeGreaterThan(0);
  });

  test('should open the detail drawer on card click', async ({ page }) => {
    const firstCard = page.locator('.grid > div').first();
    await firstCard.click();

    const drawer = page.locator('text=Mission Name'); // Replace with actual dynamic name
    await expect(drawer).toBeVisible();
    await page.keyboard.press('Escape');
  });

  test('should move complete agents to archives', async ({ page }) => {
    // This test would involve injecting a pulse with status="complete"
    // and asserting that the card moves to the Archive section.
  });
});
