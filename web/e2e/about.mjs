import assert from "node:assert/strict";
import { chromium } from "playwright";
const browser = await chromium.launch();
try {
  for (const width of [1366, 390]) {
    const page = await browser.newPage({
      baseURL: "http://127.0.0.1:13000",
      viewport: { width, height: 860 },
      deviceScaleFactor: width > 600 ? 0.37 : 0.5,
      reducedMotion: "reduce",
    });
    page.setDefaultTimeout(7500);
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.goto("/about", { waitUntil: "networkidle" });
    await page.getByText("Понятно", { exact: true }).click();
    if (width < 600) await page.getByLabel("Переключить тему").first().click();
    const vacancy = page.getByRole("link", { name: "Открыть вакансию" });
    const first = await vacancy.getAttribute("href");
    await page.getByLabel("Следующая вакансия").click();
    assert.notEqual(await vacancy.getAttribute("href"), first);
    await page.getByRole("tab", { name: "Python" }).click();
    await page.getByText("main.py").waitFor();
    await page.getByRole("button", { name: "125 + 63" }).click();
    assert.equal(await page.locator("output").innerText(), "188");
    await page.locator("summary").first().click();
    await page.locator("details[open] p").waitFor();
    const sizes = await page.evaluate(() => [
      document.documentElement.scrollWidth,
      document.documentElement.scrollHeight,
    ]);
    console.log(width, sizes);
    assert.equal(sizes[0], width);
    assert.ok(sizes[1] > 3500);
    assert.deepEqual(errors, []);
    await page.evaluate(() => window.scrollTo(0, 0));
    if (process.env.ABOUT_SHOTS)
      await page.screenshot({
        path: "/tmp/ab" + width + ".png",
        fullPage: true,
      });
    await page.close();
  }
} finally {
  await browser.close();
}
