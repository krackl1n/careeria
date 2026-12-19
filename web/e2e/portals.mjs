import { chromium } from "playwright";
import assert from "node:assert/strict";
import { login } from "./session.mjs";
const browser = await chromium.launch();
try {
  const { page, call } = await login(browser, "09");
  const employer = await login(browser, "01", "EMPLOYER");
  const candidate = (await call("session")).user;
  const owner = (await employer.call("session")).user;
  const applied = (await call("applications")).applications;
  const vacancy = (await call("vacancies?view=public")).vacancies.find(
    (v) =>
      v.companyName === owner.companyName &&
      !applied.some((a) => a.vacancyId === v.vacancyId),
  );
  assert.ok(vacancy);
  const question = "Можно ли пройти собеседование онлайн?";
  const existing = (await call("conversations")).conversations.find(
    (c) => c.participantName === owner.displayName,
  );
  const previous = existing?.messages.length ?? 0;
  const answer = "Да, встречу проведём по видеосвязи.";
  await page.goto("/candidate/messages", { waitUntil: "networkidle" });
  await page.getByText("Понятно", { exact: true }).click();
  if (!(await call("conversations")).conversations.length)
    await page.getByText("Пока нет переписки").waitFor();
  assert.equal(
    await page.getByRole("button", { name: "Написать HR" }).count(),
    0,
  );
  await page.goto("/vacancies/" + vacancy.vacancyId, {
    waitUntil: "networkidle",
  });
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
  assert.equal((await page.locator(".workspace-sidebar").boundingBox()).y, 0);
  await page.getByRole("button", { name: "Написать HR" }).click();
  await page.getByLabel("Вопрос рекрутеру").fill(question);
  await page.getByRole("button", { name: "Отправить сообщение" }).click();
  await page.waitForURL(/candidate\/messages/);
  await page
    .getByRole("log")
    .getByText(question, { exact: false })
    .last()
    .waitFor();
  assert.equal(
    (await call("conversations")).conversations.find(
      (c) => c.participantName === owner.displayName,
    ).messages.length,
    previous + 1,
  );
  await employer.page.goto("/admin/messages", { waitUntil: "networkidle" });
  await employer.page.getByText("Понятно", { exact: true }).click();
  await employer.page
    .getByRole("button", { name: new RegExp(candidate.displayName) })
    .click();
  await employer.page
    .getByRole("log")
    .getByText(question, { exact: false })
    .last()
    .waitFor();
  await employer.page.getByPlaceholder("Введите сообщение...").fill(answer);
  await employer.page
    .getByRole("button", { name: "Отправить", exact: true })
    .click();
  await page
    .getByRole("log")
    .getByText(answer)
    .nth(existing?.messages.filter((m) => m.body === answer).length ?? 0)
    .waitFor();
  const thread = (await call("conversations")).conversations.find(
    (c) => c.participantName === owner.displayName,
  );
  assert.equal(thread.messages.at(-1).body, answer);
  assert.equal(thread.companyName, owner.companyName);
  assert.equal(thread.vacancyTitle, vacancy.title);
  const stranger = await login(browser, "08");
  await stranger.call(
    "conversations",
    { conversationId: thread.conversationId, body: "Нет доступа" },
    404,
  );
  assert.equal(
    (await call("applications")).applications.length,
    applied.length,
  );
  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByRole("button", { name: "Меню профиля" }).click();
  await page.getByText(candidate.email, { exact: true }).waitFor();
  assert.equal(
    await page.evaluate(() => document.documentElement.scrollWidth),
    390,
  );
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "Меню", exact: true }).click();
  await page.getByRole("dialog").getByText("Мои отклики").click();
  await page.waitForURL(/candidate\/applications$/);
  const search = page.getByLabel("Поиск откликов");
  await search.fill("несуществующая должность 987654321");
  await page.getByRole("button", { name: "Сбросить фильтры" }).click();
  await search.fill(applied[0].companyName);
  await page
    .getByRole("link", { name: new RegExp("Открыть отклик") })
    .first()
    .waitFor();
  assert.equal(
    await page.evaluate(() => document.documentElement.scrollWidth),
    390,
  );
  await page.goto("/candidate/applications/" + applied[0].applicationId, {
    waitUntil: "networkidle",
  });
  const heading = await page.locator("h1").first().innerText();
  assert.ok(heading.includes(applied[0].vacancyTitle));
  assert.doesNotMatch(heading, /[0-9a-f]{8}-[0-9a-f]{4}-/i);
  await page.getByLabel("Сообщение работодателю").waitFor();
  await page.context().clearCookies({ name: "careeria_session" });
  await page.goto("/candidate/profile");
  await page.waitForURL((url) => url.pathname === "/");
  const recipient = await login(browser, "23");
  const { profile } = await recipient.call("candidates/me");
  await employer.page.goto("/recruiter/talents/" + profile.candidateId, {
    waitUntil: "networkidle",
  });
  const crumbs = employer.page.getByRole("navigation", {
    name: "Хлебные крошки",
  });
  await crumbs.getByRole("link", { name: "База талантов" }).waitFor();
  assert.doesNotMatch(await crumbs.innerText(), /[0-9a-f]{8}-[0-9a-f]{4}-/i);
  const intro = "Здравствуйте! Обсудим условия и формат работы?";
  await employer.page
    .getByRole("button", { name: "Написать кандидату" })
    .click();
  const composer = employer.page.getByRole("dialog");
  await composer.getByRole("textbox").fill(intro);
  await composer.getByRole("button", { name: "Отправить" }).click();
  await employer.page.waitForURL(/admin\/messages/);
  await employer.page.getByRole("log").getByText(intro).last().waitFor();
  const received = (await recipient.call("conversations")).conversations.find(
    (c) => c.participantName === owner.displayName,
  );
  assert.equal(received?.companyName, owner.companyName);
  assert.equal(received?.messages.at(-1)?.body, intro);
  console.log("PASS employer writes from candidate profile");
  console.log(
    "PASS direct chat before application, reply, navigation, profile and application title",
  );
} finally {
  await browser.close();
}
