import { chromium } from "playwright";
import assert from "node:assert/strict";
const browser = await chromium.launch({ channel: process.env.CHROME_CHANNEL });
const baseURL = "http://127.0.0.1:13000";
try {
  const page = await browser.newPage({ baseURL });
  page.setDefaultTimeout(12000);
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  const inspect = async (name) => {
    for (const width of [1366, 1024, 390]) {
      await page.setViewportSize({ width, height: 900 });
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - innerWidth,
      );
      if (process.env.PREVIEW && width !== 1024)
        await page.screenshot({ path: "/tmp/" + name + width + ".png" });
      assert.equal(overflow, 0, name + " " + width);
    }
  };
  await page.goto("/help", { waitUntil: "networkidle" });
  await page.getByRole("button", { name: "Понятно", exact: true }).click();
  await inspect("help");
  console.log("FAQ", await page.locator("details").count());
  await page.getByRole("searchbox").fill("не пришел код");
  await page.getByText("Что делать, если код из письма не пришёл?").waitFor();
  await page.getByRole("searchbox").fill("cookie");
  await page.locator("summary").first().click();
  await page.locator('main a[href="/legal/cookies"]').waitFor();
  await page.getByRole("button", { name: "Разработчикам" }).click();
  await page.locator("summary").first().click();
  await page.getByText("Документация API", { exact: true }).click();
  await page.getByRole("heading", { name: "Careeria API" }).waitFor();
  await inspect("developers");
  await page.getByRole("tab", { name: "JavaScript" }).click();
  await page.getByRole("button", { name: "Выполнить запрос" }).click();
  await page.getByText(/HTTP 200/).waitFor();
  const spec = await (
    await page.request.get("/openapi/careeria.swagger.json")
  ).json();
  assert.ok(spec.paths["/api/v1/vacancies"].get);
  const first = await (
    await page.request.get("/api/v1/vacancies?pageSize=1")
  ).json();
  const next = await (
    await page.request.get(
      "/api/v1/vacancies?pageSize=1&pageToken=" +
        encodeURIComponent(first.nextPageToken),
    )
  ).json();
  assert.equal(first.vacancies.length, 1);
  assert.notEqual(
    first.vacancies[0].publicVacancy.vacancyId,
    next.vacancies[0].publicVacancy.vacancyId,
  );
  await page.getByText("Открыть Swagger UI").click();
  await page.locator(".opblock-tag").first().waitFor();
  console.log(
    "Swagger",
    Object.keys(spec.paths).length,
    await page.locator(".opblock-tag").count(),
  );
  await page.locator(".opblock-tag").first().click();
  await page.locator(".opblock-summary").first().waitFor();
  await page.goto("/developers/swagger?section=oauth");
  await page.locator(".opblock-summary").first().waitFor();
  assert.ok(
    (await page.locator(".opblock-tag").first().innerText()).includes("OAuth2"),
  );
  assert.deepEqual(errors, []);
  console.log("PASS");
} finally {
  await browser.close();
}
