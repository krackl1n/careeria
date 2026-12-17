const assert = require("node:assert/strict");
const { chromium } = require("playwright-core");
const url = "http://localhost:" + (process.env.WEB_PORT || "3000");
const mailpit =
  "http://localhost:" + (process.env.MAILPIT_HTTP_PUBLISHED_PORT || "8025");
async function tab(b) {
  const p = await b.newPage({
    viewport: { width: 1440, height: 950 },
    locale: "ru-RU",
  });
  p.setDefaultTimeout(18000);
  p.on("pageerror", (err) => console.error(err.message));
  p.on("response", (response) => {
    if (
      response.status() >= 400 &&
      !(response.url().endsWith("/auth/persona") && response.status() === 403)
    )
      console.error(response.status(), new URL(response.url()).pathname);
  });
  return p;
}
const crypto = require("node:crypto");
const stamp = crypto.randomBytes(6).toString("hex");
const title = "Инженер автоматизации " + stamp;

async function click(p, label) {
  await p.getByRole("button", { name: label, exact: true }).first().click();
}
async function wait(p, label) {
  await p
    .getByText(label, { exact: false })
    .first()
    .waitFor({ timeout: 18000 });
}
async function checkCatalog(page, visible) {
  const res = await page.request.get(url + "/api/bff/vacancies", {
    params: { q: title },
  });
  assert.equal(res.status(), 200);
  const { vacancies } = await res.json();
  assert.equal(
    vacancies.some((v) => v.title === title),
    visible,
    "Vacancy visibility in public catalog",
  );
}

async function checkArchive(employer) {
  await checkCatalog(employer, true);
  await employer.getByTitle("В архив", { exact: true }).click();
  await employer
    .getByRole("button", { name: "Восстановить", exact: true })
    .waitFor();
  await checkCatalog(employer, false);
  await click(employer, "Восстановить");
  await employer.getByTitle("Закрыть вакансию").waitFor();
  await checkCatalog(employer, true);
  console.log("PASS archive and restore");
}

async function checkClosed(employer) {
  await employer.goto(url + "/recruiter/vacancies");
  await employer.getByTitle("Закрыть вакансию").click();
  await employer.getByText("Закрыта", { exact: true }).waitFor();
  await employer.reload();
  await employer.getByText("Закрыта", { exact: true }).waitFor();
  assert.equal(
    await employer.getByRole("button", { name: "Восстановить" }).count(),
    0,
  );
  await checkCatalog(employer, false);
  const { vacancies } = await (
    await employer.request.get(url + "/api/bff/vacancies?view=company")
  ).json();
  const closed = vacancies.find((v) => v.title === title);
  assert.equal(closed.status, "VACANCY_STATUS_CLOSED");
  const csrf = (await employer.context().cookies(url)).find(
    (c) => c.name === "careeria_csrf",
  );
  const response = await employer.request.patch(
    url + "/api/bff/vacancies/" + closed.vacancyId,
    {
      headers: { "X-CSRF-Token": csrf.value },
      data: { lifecycleAction: "restore", version: closed.version },
    },
  );
  assert.equal(response.status(), 400, "Attempt to restore a closed vacancy");
  await checkCatalog(employer, false);
  console.log("PASS closed vacancy cannot be restored");
}

async function checkEducation(candidate) {
  const institution = "Университет " + stamp;
  await candidate.getByText("Добавить образование", { exact: true }).click();
  await candidate.fill("input[name=institution]", institution);
  await candidate.fill("input[name=degree]", "Бакалавр");
  await candidate.fill("input[name=fieldOfStudy]", "Информатика");
  await click(candidate, "Сохранить образование");
  await wait(candidate, institution);
  await candidate.reload();
  await wait(candidate, institution);
  await wait(candidate, "Разрабатываю сервисы на Go");
  await candidate.getByText("Удаленно", { exact: true }).waitFor();
  candidate.once("dialog", (dialog) => dialog.accept());
  await click(candidate, "Удалить образование");
  await candidate
    .getByText(institution, { exact: false })
    .waitFor({ state: "detached" });
  console.log("PASS education add, reload, delete and profile preferences");
}

async function signup(
  p,
  employer,
  prefix = employer ? "company" : "candidate",
) {
  await p.goto(url + "/register");
  const email = prefix + stamp + "@example.invalid";
  if (employer) await click(p, "Рекрутер");
  const password = crypto.randomBytes(16).toString("hex") + "X!1";
  for (const [k, v] of Object.entries({
    email,
    password,
    givenName: employer ? "Ольга" : "Антон",
    familyName: "Тестов",
    ...(employer ? { companyName: "Студия " + stamp } : {}),
  })) {
    await p.fill("input[name=" + k + "]", v);
  }
  await click(p, "Создать учётную запись");
  await wait(p, "Подтвердите почту");
  for (let i = 0; i < 35; i++) {
    const response = await fetch(mailpit + "/api/v1/search?query=to:" + email);
    const { messages } = await response.json();
    if (messages.length) {
      const code = messages[0].Snippet.match(/\b\d{6}\b/)[0];
      await p.fill("input[name=code]", code);
      break;
    }
    await p.waitForTimeout(600);
  }
  if (!(await p.inputValue("input[name=code]")))
    throw new Error("Mailpit did not receive a verification code");
  await click(p, "Подтвердить");
  await p.waitForURL(/\/(recruiter|candidate)\//, { timeout: 16000 });
  console.log("PASS signup", prefix);
  return { email, password };
}
async function checkInvitation(employer, peer, applicationId) {
  const { email } = await signup(peer, false, "teammate");
  const denied = await peer.request.get(
    url + "/api/bff/applications/" + applicationId,
  );
  assert.equal(
    denied.status(),
    404,
    "Application is visible to an unrelated account",
  );
  console.log("PASS unrelated user denied");

  await peer.goto(url + "/candidate/settings");
  const identity = peer.locator("main code").first();
  await identity.waitFor();
  const identityId = await identity.innerText();
  assert.match(identityId, /^[0-9a-f-]{36}$/);
  await employer.getByLabel("Рабочее место").selectOption("COMPANY_ADMIN");
  await employer.fill("input[name=identityId]", identityId);
  await click(employer, "Пригласить");
  await wait(employer, "Ожидает ответа");
  const { invitations } = await (
    await employer.request.get(url + "/api/bff/admin")
  ).json();
  const invitation = invitations.find(
    (item) => item.inviteeIdentityId === identityId,
  );
  assert.ok(invitation, "No invitation for employee");
  let delivered = false;
  for (let n = 0; n < 40 && !delivered; n++) {
    const response = await fetch(mailpit + "/api/v1/search?query=to:" + email);
    const { messages } = await response.json();
    delivered = messages.some((message) =>
      message.Snippet.includes(invitation.id),
    );
    if (!delivered) await peer.waitForTimeout(500);
  }
  assert.ok(delivered, "Missing invitation email");
  await peer.reload();
  await click(peer, "Уведомления");
  await peer
    .locator('a[href="/invitations"]')
    .filter({ hasText: invitation.id })
    .click();
  await click(peer, "Принять приглашение");
  await wait(peer, "Вы в команде");
  await employer.reload();
  await employer.getByText("Принято", { exact: true }).waitFor();
  await peer.goto(url + "/candidate/settings");
  await peer.getByLabel("Рабочее место").selectOption("RECRUITER");
  await peer.waitForURL(/recruiter\/vacancies/);
  await wait(peer, title);
  console.log(
    "PASS invitation by email and in-app, team membership and workspace switch",
  );
}
(async () => {
  const b = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH || "/usr/bin/chromium",
  });
  try {
    const employer = await tab(b);
    const candidate = await tab(b);

    const creds = await signup(employer, true);
    await employer.goto(url + "/recruiter/vacancies/new");
    const draftTitle = "Черновик " + stamp;
    const publishedTitle = "Специалист " + stamp;
    await employer.fill("input[name=title]", draftTitle);
    await click(employer, "Сохранить черновик");
    await wait(employer, draftTitle);
    await employer.getByRole("link", { name: "Конструктор" }).click();
    await employer.fill("input[name=title]", publishedTitle);
    await click(employer, "Опубликовать вакансию");
    await wait(employer, publishedTitle);
    await employer.getByText("Опубликована", { exact: true }).waitFor();
    await employer.getByRole("link", { name: "Конструктор" }).click();
    await employer.fill("input[name=title]", title);
    await click(employer, "Сохранить изменения");
    await wait(employer, title);
    console.log("PASS publish");
    await checkArchive(employer);

    await signup(candidate, false);
    await wait(candidate, "Редактировать профиль");
    await click(candidate, "Редактировать профиль");
    for (const [k, v] of Object.entries({
      headline: "Инженер",
      location: "Москва",
      expectedSalaryNet: "135000",
    }))
      await candidate.fill("input[name=" + k + "]", v);
    await candidate.check('input[value="WORK_FORMAT_REMOTE"]');
    await candidate.fill(
      'textarea[name="about"]',
      "Разрабатываю сервисы на Go",
    );
    await click(candidate, "Сохранить изменения");
    await wait(candidate, "Изменения профиля");
    console.log("PASS profile");
    await checkEducation(candidate);
    await candidate.setInputFiles("input[type=file]", {
      name: "resume.pdf",
      mimeType: "application/pdf",
      buffer: Buffer.from("%PDF-1.4\n%sample document\n%%EOF"),
    });
    await wait(candidate, "Резюме загружено");
    console.log("PASS resume");
    const saved = candidate.waitForResponse(
      (r) =>
        r.url().includes("/api/bff/candidates/me") &&
        r.request().method() !== "GET" &&
        r.ok(),
    );
    await candidate
      .getByText("Показывать профиль рекрутерам", { exact: true })
      .click();
    await saved;
    await candidate.goto(url + "?q=" + encodeURIComponent(title));
    await candidate.getByText(title, { exact: true }).first().click();
    await candidate
      .locator("select:has(option:text('Без файла'))")
      .selectOption({ index: 1 });
    await click(candidate, "Откликнуться на вакансию");
    await candidate.waitForURL(/applications\//);
    await wait(candidate, "История отклика");
    await candidate.fill(
      'input[aria-label="Сообщение"]',
      "Готов обсудить вакансию",
    );
    await click(candidate, "Отправить сообщение");
    await wait(candidate, "Готов обсудить вакансию");
    console.log("PASS apply & send");

    await employer.goto(url + "/recruiter/pipeline");
    await wait(employer, "Готов обсудить вакансию");
    await wait(employer, "Скачать резюме");
    const appUrl = candidate.url();
    const fileOK = await employer.evaluate(async (key) => {
      const csrf = document.cookie.match(/careeria_csrf=([^;]+)/)[1];
      const res = await fetch("/api/bff/applications/" + key, {
        method: "PATCH",
        headers: { "X-CSRF-Token": csrf, "Content-Type": "application/json" },
        body: JSON.stringify({ action: "download" }),
      });
      if (!res.ok) return false;
      const { url } = await res.json();
      const file = await fetch(url);
      return file.ok && (await file.text()).startsWith("%PDF");
    }, appUrl.split("/").pop());
    if (!fileOK) throw Error("Missing PDF");
    console.log("PASS download");

    await click(employer, "Начать отбор");
    await click(employer, "Перевести на интервью");
    const d = new Date(Date.now() + 3600000);
    const t = new Date(+d - d.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, 16);
    await employer.fill("input[name=start]", t);
    await click(employer, "Назначить встречу");
    await employer
      .getByText(/Открыть встречу/)
      .first()
      .click();
    await click(employer, "Войти в видеокомнату");
    await candidate.goto(employer.url());
    await candidate
      .getByRole("button", { name: "Войти в видеокомнату" })
      .click();
    await Promise.all(
      [employer, candidate].map((page) =>
        page.locator(".lk-participant-tile").nth(1).waitFor({ timeout: 18000 }),
      ),
    );
    console.log("PASS LiveKit two participants");
    await candidate.goto(appUrl);
    await employer.fill("input[name=notes]", "Отличные навыки");
    await click(employer, "Сохранить оценку");
    await click(employer, "Завершить интервью");
    await wait(employer, "Собеседование завершено");
    console.log("PASS interview");
    const view = await candidate.evaluate(
      async (key) => (await fetch("/api/bff/applications/" + key)).json(),
      appUrl.split("/").pop(),
    );
    if (
      !view.interviews.length ||
      JSON.stringify(view).includes("Отличные навыки")
    )
      throw Error("Interview privacy");
    console.log("PASS interview privacy");
    await employer.goto(url + "/recruiter/pipeline");
    await employer.fill("input[name=salary]", "167000");
    await employer.fill("input[name=grade]", "Middle");
    await click(employer, "Отправить оффер");
    await wait(employer, "Предложение отправлено");
    console.log("PASS offer");

    await candidate.reload();
    await click(candidate, "Принять оффер");
    await wait(candidate, "Оффер принят");
    console.log("PASS accept");

    await employer.reload();
    await click(employer, "Подтвердить найм");
    await wait(employer, "Принят в штат");

    await candidate.reload();
    await wait(candidate, "История отклика");
    const k = candidate.url().split("/").pop();
    const result = await candidate.evaluate(
      (k) =>
        fetch("/api/bff/applications/" + k)
          .then((r) => r.json())
          .then((x) => x.application.currentStage),
      k,
    );

    if (result !== "HIRED") throw Error("Stage");

    await employer
      .locator('button[title="Выйти из аккаунта"]:visible')
      .first()
      .click();
    await employer.waitForURL(url + "/");
    await employer.goto(url + "/login");
    await click(employer, "Работодатель");
    await employer.fill("input[name=identifier]", creds.email);
    await employer.fill("input[name=password]", creds.password);
    await click(employer, "Войти в систему");
    await employer.waitForURL(/recruiter\//);
    await employer.goto(url + "/recruiter/pipeline");
    await wait(employer, "Принят в штат");
    console.log("PASS login");
    await checkClosed(employer);
    const unauthenticated = await b.newContext();
    const response = await unauthenticated.request.get(
      url + "/api/bff/applications/" + k,
    );
    if (response.status() !== 401)
      throw Error("Private application accessible without session");
    const denied = await employer.request.post(url + "/api/bff/auth/persona", {
      data: { role: "RECRUITER" },
    });
    if (denied.status() !== 403) throw Error("Missing CSRF guard");
    const forbidden = await candidate.evaluate(async () => {
      const csrf = document.cookie.match(/careeria_csrf=([^;]+)/)[1];
      return (
        await fetch("/api/bff/auth/persona", {
          method: "POST",
          headers: { "X-CSRF-Token": csrf, "Content-Type": "application/json" },
          body: JSON.stringify({ role: "COMPANY_ADMIN" }),
        })
      ).status;
    });
    if (forbidden !== 403) throw Error("Candidate role escalation");
    console.log("PASS authentication, CSRF and role checks");
    await checkInvitation(employer, await tab(b), k);
    console.log("STAGE", result);
  } finally {
    await b.close();
  }
})().catch((err) => {
  console.error(err);
  process.exitCode = 1;
});
