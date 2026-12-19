import { chromium, request } from "playwright";
import assert from "node:assert/strict";
const browser = await chromium.launch({ channel: process.env.CHROME_CHANNEL });
const baseURL = "http://127.0.0.1:13000";
try {
  for (const blocked of [true, false]) {
    const page = await browser.newPage({ baseURL });
    let submissions = 0;
    page.setDefaultTimeout(7500);
    page.on("request", (r) => {
      if (r.url().endsWith("/auth/register")) submissions++;
    });
    await page.route("**/api/bff/session*", async (route) => {
      const req = route.request();
      const api = await request.newContext();
      try {
        const upstream = await api.get(req.url(), {
          headers: { cookie: (await req.headerValue("cookie")) || "" },
        });
        const backup = upstream
          .headersArray()
          .find(
            (h) =>
              h.name.toLowerCase() === "set-cookie" &&
              h.value.startsWith("careeria_api_csrf="),
          );
        const headers = { "content-type": "application/json" };
        if (backup && !blocked) headers["set-cookie"] = backup.value;
        await route.fulfill({
          status: upstream.status(),
          headers,
          body: await upstream.body(),
        });
      } finally {
        await api.dispose();
      }
    });
    await page.goto("/register", { waitUntil: "networkidle" });
    await page.getByRole("button", { name: "Понятно", exact: true }).click();
    for (const [name, value] of Object.entries({
      email: "recovery-" + crypto.randomUUID() + "@example.test",
      password: crypto.randomUUID() + "Aa1!",
      givenName: "Анна",
      familyName: "Тестова",
    }))
      await page.locator("input[name=" + name + "]").fill(value);
    await page.getByRole("checkbox").first().click();
    await page.locator("form button[type=submit]").last().click();
    if (blocked) {
      await page.getByRole("button", { name: "Проверить cookie" }).click();
      await page.getByText(/по-прежнему недоступны/).waitFor();
      assert.equal(submissions, 0);
      await page.unrouteAll();
      await page.getByRole("button", { name: "Проверить cookie" }).click();
      await page.getByText(/Cookie получены/).waitFor();
    } else {
      await page.locator("#verification-code").waitFor();
      assert.equal(submissions, 1);
    }
    await page.close();
    console.log(
      "PASS",
      blocked ? "blocked cookies and recovery" : "API-only cookie",
    );
  }
} finally {
  await browser.close();
}
