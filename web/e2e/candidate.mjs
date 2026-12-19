import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { chromium } from "playwright";

const browser = await chromium.launch();
try {
  const page = await browser.newPage({
    baseURL: "http://127.0.0.1:13000",
    viewport: { width: 390, height: 844 },
  });
  const failures = [];
  page.on("pageerror", (error) => failures.push(error.message));
  page.on("response", (response) => {
    const path = new URL(response.url()).pathname;
    if (path.startsWith("/api/bff/") && response.status() >= 400)
      failures.push(response.status() + " " + path);
  });
  const employer = process.argv.includes("--company");
  const email = "browser" + crypto.randomUUID() + "@example.test";
  if (employer) {
    await page.goto("/companies", { waitUntil: "networkidle" });
    await page.getByText("Зарегистрировать организацию").click();
    await page
      .locator("#field-companyName")
      .fill("Клуб " + crypto.randomUUID().slice(0, 8));
  } else await page.goto("/register", { waitUntil: "networkidle" });
  await page.getByRole("button", { name: "Понятно", exact: true }).click();
  for (const [name, value] of Object.entries({
    familyName: "Тестов",
    givenName: "Иван",
    email,
    password: crypto.randomUUID() + "A1!",
  })) {
    await page.locator('input[name="' + name + '"]').fill(value);
  }
  const submit = async (action) => {
    const response = page.waitForResponse(
      (r) =>
        new URL(r.url()).pathname === "/api/bff/auth/" + action &&
        r.request().method() === "POST",
    );
    await page.locator("button[type=submit]").last().click();
    assert.ok((await response).ok(), "Identity rejected " + action);
  };
  assert.ok(await page.locator("form button[type=submit]").last().isDisabled());
  await page.getByRole("checkbox").first().click();
  await submit("register");
  const input = page.locator("#verification-code");
  await input.waitFor();
  const code = execFileSync("make", ["-s", "mail"], {
    cwd: "..",
    encoding: "utf8",
    env: { ...process.env, EMAIL: email },
  }).trim();
  await input.fill(code);
  await submit("continue");
  await input.waitFor({ state: "hidden" });
  for (let i = 0; i < 2; i++) {
    const prompt = page.getByText(/Разрешить Careeria|Отложить настройку/);
    if (!(await prompt.isVisible())) break;
    const question = await prompt.innerText();
    await submit("continue");
    await page
      .getByText(question, { exact: true })
      .waitFor({ state: "hidden" });
  }
  await page.waitForURL(employer ? /\/admin/ : /\/candidate\//);
  const routes = employer
    ? [
        "/admin/company",
        "/recruiter/vacancies",
        "/recruiter/pipeline",
        "/recruiter/analytics",
        "/recruiter/calendar",
        "/recruiter/vacancies/new",
        "/companies",
        "/legal/terms",
        "/legal/privacy",
        "/legal/cookies",
      ]
    : ["profile", "assessments", "messages", "applications", "calendar"].map(
        (name) => "/candidate/" + name,
      );
  for (const route of routes) {
    await page.goto(route, { waitUntil: "networkidle" });
    assert.equal(new URL(page.url()).pathname, route);
    await page.locator("h1").first().waitFor();
    assert.equal(
      await page.evaluate(() => document.documentElement.scrollWidth),
      390,
      route,
    );
    const empty = {
      "/candidate/messages": "Пока нет переписки",
      "/candidate/applications": "Вы ещё не откликались",
      "/candidate/assessments": "Заданий пока нет",
      "/candidate/calendar": "Встреч пока нет",
      "/recruiter/calendar": "Встреч пока нет",
      "/recruiter/vacancies": "Добавьте первую вакансию",
      "/recruiter/analytics": "Пока нет данных для отчёта",
      "/recruiter/pipeline": "Нет опубликованных вакансий",
    };
    if (empty[route])
      await page
        .getByText(empty[route], { exact: true })
        .waitFor({ timeout: 5000 });
    if (route === "/candidate/profile") {
      await page.getByText("Какими инструментами вы пользуетесь?").waitFor();
      const change = async (name, method = "POST", role = "button") => {
        const result = page.waitForResponse(
          (r) =>
            r.url().endsWith("/candidates/me") &&
            r.request().method() === method,
          { timeout: 55000 },
        );
        await page.getByRole(role, { name, exact: true }).click();
        const response = await result;
        assert.ok(response.ok(), (await response.json()).error?.message);
      };
      await page.getByRole("combobox", { name: "Статус поиска" }).click();
      await change("Рассматриваю предложения", "POST", "option");
      await page.getByRole("button", { name: "Редактировать профиль" }).click();
      await page.getByText("Тестов", { exact: true }).waitFor();
      await page.getByText("Иван", { exact: true }).waitFor();
      await page.locator("#field-headline").fill("Инженер данных");
      await page.locator("#field-location").fill("Казань");
      await page.locator("#field-expectedSalaryNet").fill("125000");
      await page
        .getByLabel("О себе", { exact: true })
        .fill("Разрабатываю сервисы обработки данных.");
      await page.getByRole("button", { name: "Удаленно" }).click();
      await change("Сохранить изменения", "PATCH");
      await page.getByRole("button", { name: "Добавить образование" }).click();
      await page.getByLabel("Учебное заведение").fill("Казанский университет");
      await change("Сохранить образование");
      const click = (name) =>
        page.getByRole("button", { name, exact: true }).click();
      await click("Добавить место работы");
      const dialog = page.getByRole("dialog");
      await dialog.getByLabel("Компания", { exact: true }).fill("Бюро данных");
      await dialog.getByLabel("Должность").fill("Аналитик");
      const pick = async (group, field, option) => {
        await dialog
          .getByRole("group", { name: group, exact: true })
          .getByRole("combobox", { name: field })
          .click();
        await page.getByRole("option", { name: option, exact: true }).click();
      };
      await click("Сохранить опыт");
      await dialog.getByText("Выберите месяц и год начала работы").waitFor();
      await pick("Начало работы", "Год", "2020");
      await pick("Начало работы", "Месяц", "Март");
      await dialog.getByRole("checkbox").click();
      await pick("Окончание работы", "Год", "2022");
      await pick("Окончание работы", "Месяц", "Май");
      await change("Сохранить опыт");
      await click("Изменить опыт в Бюро данных");
      await dialog.getByLabel("Должность").fill("Старший аналитик");
      await change("Сохранить опыт");
      await dialog.waitFor({ state: "hidden" });
      const pdf = await page.request.get("/api/bff/candidates/me?format=pdf");
      assert.equal((await pdf.body()).subarray(0, 5).toString(), "%PDF-");
      await change("Сохранить в профиле");

      await page.reload({ waitUntil: "networkidle" });
      await page.getByText("Казанский университет").waitFor();
      await page.getByText("Разрабатываю сервисы обработки данных.").waitFor();
      await page.getByText(/Казань · Удаленно/).waitFor();
      await page.getByText("Как видит работодатель").click();
      await page.getByText("Казанский университет").waitFor();
      await page.getByText("Старший аналитик").waitFor();
      await page
        .getByText(/2 года 3 месяца/)
        .first()
        .waitFor();
      await page.goto("/candidate/profile", { waitUntil: "networkidle" });
      await click("Удалить опыт в Бюро данных");
      await change("Удалить");
      await page.getByText("Старший аналитик").waitFor({ state: "detached" });
    }
    if (route === "/admin/company") {
      assert.equal(
        await page.getByRole("progressbar").getAttribute("aria-valuenow"),
        "25",
      );
    }
    if (route === "/candidate/applications") {
      const endpoint = "**/api/bff/applications?scope=candidate";
      await page.route(endpoint, (route) => route.abort());
      await page.reload();
      await page
        .getByText("Не удалось загрузить данные")
        .waitFor({ timeout: 15000 });
      assert.equal(await page.getByText(empty[route]).count(), 0);
      await page.unroute(endpoint);
      await page.getByRole("button", { name: "Повторить" }).click();
      await page.getByText(empty[route]).waitFor();
    }
    console.log("PASS", route);
  }
  if (employer) {
    await page.goto("/recruiter/vacancies/new", { waitUntil: "networkidle" });
    const title = "Инженер по обработке данных";
    await page.locator("#field-title").fill(title);
    await page.locator("#field-location").fill("Казань");
    await page.getByLabel("Зарплата от").fill("120000");
    await page.getByLabel("Зарплата до").fill("150000");
    await page.locator("#field-experience").fill("3");
    await page
      .locator("#field-description")
      .fill(
        "Команда разрабатывает инструменты анализа и проверки качества данных.",
      );
    await page.getByRole("button", { name: "Добавить пример" }).click();
    await page.getByRole("tab", { name: "Предпросмотр" }).click();
    await page.locator('[role="tabpanel"]:visible h2').first().waitFor();
    await page.getByRole("button", { name: "HTML", exact: true }).click();
    const source = page.getByLabel("HTML описания");
    assert.match(await source.inputValue(), /Команда разрабатывает/);
    await source.fill((await source.inputValue()) + "<script>hidden</script>");
    await page.getByRole("button", { name: "Применить оформление" }).click();
    assert.doesNotMatch(
      await page.locator("#field-description").innerHTML(),
      /hidden/,
    );
    await page.getByRole("button", { name: "HTML", exact: true }).click();
    await page.getByRole("button", { name: "Открыть шаблон страницы" }).click();
    await page.frameLocator("iframe").getByText("Преимущества").waitFor();
    await source.fill(
      (await source.inputValue())
        .replace(
          "<article>",
          '<article data-office="Офис на набережной" data-lat="55.79" data-lon="49.12">',
        )
        .replace(
          "</body>",
          '<script>alert(1)</script><img src="https://example.invalid/a.jpg" onerror="alert(1)"></body>',
        ),
    );
    await page.getByRole("button", { name: "Применить оформление" }).click();
    await page.getByRole("tab", { name: "Предпросмотр" }).click();
    await page.frameLocator("iframe").getByText("Преимущества").waitFor();
    for (const skill of ["SQL", "Go"]) {
      const input = page.getByLabel("Новый навык...");
      await input.fill(skill);
      await input.press("Enter");
    }
    await page
      .getByRole("button", { name: "Опубликовать вакансию" })
      .first()
      .click({ timeout: 5000 });
    await page.waitForURL("**/recruiter/vacancies", { timeout: 8000 });
    await page.getByText(title, { exact: true }).waitFor();
    const edit = await page
      .locator('a[href$="/edit"]')
      .first()
      .getAttribute("href");
    const id = edit.split("/").at(-2);
    await page.goto("/vacancies/" + id, { waitUntil: "networkidle" });
    await page.frameLocator("iframe").getByText("Преимущества").waitFor();
    await page.getByText("Офис на набережной", { exact: true }).waitFor();
    await page.getByText("Показать карту").click();
    await page.locator(".leaflet-overlay-pane path").first().waitFor();
    await page.goto(edit, { waitUntil: "networkidle" });
    const html = await page.getByLabel("Исходный код страницы").inputValue();
    assert.match(html, /<style>/);
    assert.doesNotMatch(html, /alert\(1\)|onerror|<script/);
    await page.goto("/recruiter/vacancies", { waitUntil: "networkidle" });
    await page.getByTitle("Закрыть вакансию").click();
    await page.getByTitle("Закрыть вакансию").waitFor({ state: "detached" });
    console.log("PASS publish and close from browser");
  }
  assert.deepEqual(failures, []);
} finally {
  await browser.close();
}
