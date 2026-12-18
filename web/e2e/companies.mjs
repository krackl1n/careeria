import { chromium } from "playwright";
import assert from "node:assert/strict";
const browser = await chromium.launch();
try {
  for (const width of [1366, 390]) {
    const page = await browser.newPage({
      baseURL: "http://127.0.0.1:13000",
      viewport: { width, height: 900 },
    });
    page.setDefaultTimeout(8000);
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    const check = async () =>
      assert.ok(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
        "Horizontal overflow",
      );
    await page.goto("/companies", { waitUntil: "networkidle" });
    await page.getByRole("button", { name: "Понятно", exact: true }).click();
    const cards = page.locator('main a[href^="/companies/"]');
    await cards.first().waitFor();
    const name = await cards.first().locator("h2").innerText();
    await check();
    if (process.env.PREVIEW)
      await page.screenshot({ path: "/tmp/catalog" + width + ".png" });
    const search = page.getByRole("searchbox");
    await search.fill("нет такой компании 1234567");
    await page.getByText("Сбросить фильтры").click();
    await search.fill(name);
    await page.getByRole("combobox", { name: "Город" }).click();
    await page.getByRole("option").first().click();
    await cards.first().click();
    await page.locator("article").first().waitFor();
    await page.getByRole("heading", { level: 1, name, exact: true }).waitFor();
    assert.equal(await page.locator("h1").innerText(), name);
    await check();
    if (process.env.PREVIEW)
      await page.screenshot({ path: "/tmp/profile" + width + ".png" });
    const skill = page.locator("main button[aria-pressed]").first();
    const count = Number(await skill.locator("span").last().innerText());
    await skill.click();
    assert.equal(await page.locator("article").count(), count);
    await skill.click();
    const bookmark = page.locator("article button").first();
    await bookmark.click();
    assert.equal(await bookmark.getAttribute("aria-pressed"), "true");
    await page.locator("article a").first().click();
    await page.locator('main a[href^="/companies/"]').first().click();
    await page.getByRole("heading", { level: 1, name, exact: true }).waitFor();
    assert.equal(await page.locator("h1").innerText(), name);
    assert.equal(await bookmark.getAttribute("aria-pressed"), "true");
    await page.getByText("Все компании", { exact: true }).click();
    await cards.first().waitFor();
    assert.deepEqual(errors, []);
    console.log("PASS companies", width);
    await page.close();
  }
} finally {
  await browser.close();
}
