import assert from "node:assert/strict";
import { chromium } from "playwright";
import { execFileSync } from "node:child_process";

const browser = await chromium.launch({ channel: process.env.CHROME_CHANNEL });
const baseURL = "http://127.0.0.1:13000";
const newPage = async (employer, hiddenCookie = false) => {
  const page = await browser.newPage({
    baseURL,
    viewport: { width: 390, height: 844 },
  });
  if (hiddenCookie)
    await page.context().addCookies([
      {
        name: "careeria_csrf",
        value: crypto.randomUUID().replaceAll("-", ""),
        domain: new URL(baseURL).hostname,
        path: employer ? "/api" : "/",
        httpOnly: !employer,
        sameSite: "Lax",
      },
    ]);
  page.setDefaultTimeout(15000);
  await page.goto(employer ? "/register?role=company" : "/register", {
    waitUntil: "networkidle",
  });
  await page.getByRole("button", { name: "Понятно", exact: true }).click();
  return page;
};
async function submit(
  page,
  action,
  locator = page.locator("form button[type=submit]").last(),
) {
  const [response] = await Promise.all([
    page.waitForResponse(
      (r) => r.url().endsWith("/auth/" + action) && r.status() !== 403,
    ),
    locator.click(),
  ]);
  const body = await response.json();
  console.log(
    action,
    response.status(),
    body.step || body.user?.role || body.error?.message,
  );
  return { body, status: response.status() };
}
async function register(page, values) {
  for (const [name, value] of Object.entries(values))
    await page.locator("input[name=" + name + "]").fill(value);
  await page.getByRole("checkbox").first().click();
  assert.equal((await submit(page, "register")).body.step, "emailVerification");
}
async function post(page, action, data) {
  const cookies = await page.context().cookies();
  const token = cookies.find((c) => c.name === "careeria_csrf").value;
  return (
    await page.request.post("/api/bff/auth/" + action, {
      headers: { "X-CSRF-Token": token },
      data,
    })
  ).status();
}
try {
  for (const employer of [false, true]) {
    const email = "replace-" + crypto.randomUUID() + "@example.test";
    const password = crypto.randomUUID() + "Aa1!";
    const firstPassword = crypto.randomUUID() + "Bb2!";
    const companyName = "Команда " + crypto.randomUUID().slice(0, 6);
    const values = {
      email,
      password,
      givenName: "Анна",
      familyName: "Тестова",
      middleName: "Ивановна",
      city: "Казань",
      phoneNumber: "+7 999 123-45-67",
      ...(employer ? { companyName } : {}),
    };
    const first = await newPage(employer);
    const mail = async (previous) => {
      for (let i = 0; i < 15; i++) {
        await first.waitForTimeout(500);
        const current = execFileSync("make", ["-s", "mail"], {
          cwd: "..",
          encoding: "utf8",
          env: { ...process.env, EMAIL: email },
        }).trim();
        if (current !== previous) return current;
      }
      throw Error("No new verification email");
    };
    await register(first, {
      ...values,
      password: firstPassword,
      givenName: "Пётр",
    });
    const old = await mail();
    const login = (secret) =>
      post(first, "login", {
        identifier: email,
        password: secret,
        portalSide: employer ? "EMPLOYER" : "CANDIDATE",
        rememberMe: false,
      });
    assert.equal(await login(firstPassword), 401);
    const page = await newPage(employer, true);
    assert.equal(
      await page.evaluate(() => document.cookie.includes("careeria_csrf=")),
      false,
    );
    const statuses = [];
    page.on("response", (r) => {
      if (r.url().endsWith("/auth/register")) statuses.push(r.status());
    });
    await page.route(
      "**/api/bff/auth/register",
      (route) =>
        route.continue({
          headers: { ...route.request().headers(), "x-csrf-token": "stale" },
        }),
      { times: 1 },
    );
    const request = page.waitForRequest("**/api/bff/auth/register");
    await register(page, values);
    assert.deepEqual(statuses, [403, 200]);
    const replacement = await mail(old);
    assert.equal(
      await post(first, "continue", { code: old, confirm: true }),
      400,
    );
    const resend = page.getByRole("button", { name: "Отправить код ещё раз" });
    assert.equal(
      (await submit(page, "register", resend)).body.step,
      "emailVerification",
    );
    const latest = await mail(replacement);
    const otp = page.locator("#verification-code");
    await otp.fill(replacement);
    assert.equal((await submit(page, "continue")).status, 400);
    await otp.fill(latest);
    let result = await submit(page, "continue");
    for (let i = 0; i < 2 && result.body.step; i++) {
      await otp.waitFor({ state: "detached" });
      result = await submit(page, "continue");
    }
    assert.equal(
      result.body.user?.role,
      employer ? "COMPANY_ADMIN" : "CANDIDATE",
    );
    assert.equal(result.body.user.middleName, values.middleName);
    assert.equal(result.body.user.city, values.city);
    assert.equal(result.body.user.phoneNumber, "+79991234567");
    if (employer) assert.equal(result.body.user.companyName, companyName);
    await page.waitForURL(employer ? /\/admin/ : /\/candidate\//);
    assert.equal(
      await post(first, "register", {
        ...(await request).postDataJSON(),
        password: firstPassword,
      }),
      409,
    );
    assert.equal(await login(firstPassword), 401);
    assert.equal(await login(password), 200);
    console.log(
      "PASS replacement, activation and CSRF recovery",
      employer ? "company" : "candidate",
    );
    await first.close();
    await page.close();
  }
} finally {
  await browser.close();
}
