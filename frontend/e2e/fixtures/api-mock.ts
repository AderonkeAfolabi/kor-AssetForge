import { Page } from "@playwright/test";

export const MOCK_ASSETS = [
  {
    id: "asset-1",
    name: "Downtown Commercial Tower",
    symbol: "DCT",
    total_supply: 1000000,
    price_per_token: 100,
    asset_type: "real_estate",
    status: "active",
  },
];

/**
 * Intercepts backend API requests during E2E tests so tests run deterministically
 * without requiring a live backend server.
 */
export async function mockBackendApi(page: Page): Promise<void> {
  await page.route("**/health", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ status: "ok" }),
    });
  });

  await page.route("**/api/v1/assets**", async (route) => {
    const method = route.request().method();
    if (method === "POST") {
      await route.fulfill({
        status: 201,
        contentType: "application/json",
        body: JSON.stringify(MOCK_ASSETS[0]),
      });
      return;
    }
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ assets: MOCK_ASSETS, total: MOCK_ASSETS.length }),
    });
  });

  await page.route("**/api/v1/marketplace/**", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ listings: [], total: 0 }),
    });
  });
}
