import assert from "node:assert/strict";
import { chromium } from "playwright";
const browser = await chromium.launch();
try {
  const page = await browser.newPage({
    baseURL: "http://127.0.0.1:13000",
    viewport: { width: 390, height: 844 },
    reducedMotion: "reduce",
  });
  page.setDefaultTimeout(8000);
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const checkWidth = async () =>
    assert.ok(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
  await page.goto("/");
  const notice = page.getByRole("complementary", {
    name: "Использование cookie",
  });
  await notice.getByText("Понятно").click();
  await page.reload({ waitUntil: "networkidle" });
  assert.equal(await notice.count(), 0);
  await page.getByRole("button", { name: "Фильтры" }).click();
  await page.getByRole("combobox", { name: "Мой опыт" }).click();
  await Promise.all([
    page.waitForResponse((r) => r.url().includes("maxExperience=0") && r.ok()),
    page.getByRole("option", { name: "Без опыта" }).click(),
  ]);
  const jobs = page.locator("article.job-card");
  await jobs.first().waitFor();
  assert.ok(
    (await jobs.allTextContents()).every((t) => t.includes("Без опыта")),
  );
  assert.equal(
    await jobs.first().evaluate((e) => getComputedStyle(e).animationName),
    "none",
  );
  await checkWidth();
  await jobs
    .first()
    .getByRole("button", { name: "Сохранить вакансию" })
    .click();
  await page.reload();
  await page.getByRole("button", { name: /Сохранённые · 1/ }).click();
  await jobs.first().waitFor();
  assert.equal(await jobs.count(), 1);
  await jobs.first().locator("h2 a").click();
  await page.getByRole("button", { name: "Сохранено", exact: true }).click();
  await page.getByRole("button", { name: "Сохранить", exact: true }).waitFor();
  await checkWidth();
  const response = await page.request.get("/api/bff/vacancies?q=Меридиан");
  const example = (await response.json()).vacancies.find(
    (v) => v.title === "Backend-разработчик Go" && v.companyName === "Меридиан",
  );
  assert.ok(example, "Run make seed first");
  await page.goto("/vacancies/" + example.vacancyId);
  await page.getByText("От 3 лет", { exact: true }).waitFor();
  const frame = page.frameLocator('iframe[title="Страница работодателя"]');
  await frame.getByText("Преимущества").waitFor();
  await frame.getByText(/Задача с инженером/).click();
  await frame.getByText(/В общем редакторе/).waitFor();
  await checkWidth();
  await page.getByText("Похожие вакансии").waitFor();
  await page.getByText("Показать карту").click();
  await page.locator(".leaflet-tile-loaded").first().waitFor();
  await page.getByText("Скрыть карту").click();
  await page.setViewportSize({ width: 1280, height: 940 });
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await page.waitForFunction(
    () => document.querySelector("iframe")?.offsetHeight > 1000,
  );
  if (process.env.SCREENSHOT)
    await page.locator("iframe").screenshot({ path: process.env.SCREENSHOT });
  await page.goto("/about");
  await page.getByRole("button", { name: "Приостановить анимацию" }).click();
  await page.getByRole("button", { name: /Собеседование/ }).click();
  await page.getByText("Решайте вместе").waitFor();
  await page.setViewportSize({ width: 360, height: 800 });
  await checkWidth();
  assert.deepEqual(errors, []);
  console.log(
    "PASS cookie, experience, reduced motion, bookmarks, rich sample, mobile layout",
  );
} finally {
  await browser.close();
}
