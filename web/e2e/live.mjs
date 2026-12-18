import { chromium } from "playwright";
import { readFileSync } from "node:fs";

const browser = await chromium.launch({
  args: [
    "--use-fake-device-for-media-stream",
    "--use-fake-ui-for-media-stream",
  ],
});
const baseURL = "http://127.0.0.1:13000";
async function login(index, portalSide = "CANDIDATE") {
  const { email, password } = JSON.parse(
    readFileSync("../.local/workspace/demo/account-" + index + ".json", "utf8"),
  );
  const context = await browser.newContext({ baseURL });
  const page = await context.newPage();
  page.on("response", async (r) => {
    if (r.url().includes("/submissions")) {
      const result = await r.json().catch(() => ({}));
      console.log(
        "submission",
        r.status(),
        result.submission?.status ?? result.error?.code,
      );
    }
  });
  page.setDefaultTimeout(20000);
  page.on("pageerror", (error) =>
    console.error(error.name, error.message.slice(0, 120)),
  );
  page.on("response", (response) => {
    if (response.status() >= 400)
      console.error(response.status(), new URL(response.url()).pathname);
  });
  await context.request.get("/api/bff/session");
  async function call(path, body, expected = 200) {
    const csrf = (await context.cookies()).find(
      (c) => c.name === "careeria_csrf",
    ).value;
    const r = await context.request.fetch("/api/bff/" + path, {
      method: body ? "POST" : "GET",
      headers: { "x-csrf-token": csrf },
      data: body,
    });
    const result = await r.json();
    if (r.status() !== expected)
      throw new Error(path + " " + r.status() + " " + result.error?.message);
    return result;
  }
  let result = await call("auth/login", {
    identifier: email,
    password,
    portalSide,
  });
  for (let i = 0; i < 3 && result.step; i++)
    result = await call("auth/continue", { confirm: true });
  console.log(index, result.user.role);
  for (const area of ["applications", "conversations", "assessments"]) {
    const data = await call(area);
    console.log(index, area, data[area].length);
  }
  return { page, call };
}
try {
  const candidate = await login("08");
  const reviewer = await login("00", "EMPLOYER");
  const other = await login("09");
  const { session } = (await candidate.call("assessments")).assessments.find(
    (item) =>
      item.overview.title === "Пары посылок" &&
      ["SESSION_STATUS_IN_PROGRESS", "SESSION_STATUS_SCHEDULED"].includes(
        item.session.status,
      ),
  );
  const path = "assessments/" + session.id;
  await other.call(path, undefined, 404);
  if (session.status === "SESSION_STATUS_SCHEDULED")
    await candidate.call(path + "/start", { expectedVersion: session.version });
  await other.call(path + "/live-coding", {}, 404);
  for (const { page } of [candidate, reviewer]) {
    await page.goto("/live/" + session.id);
    await page.getByText("Понятно", { exact: true }).click();
    await page.getByText("Подключиться к комнате").click();
    await page.getByText("Видеосвязь подключена").waitFor();
  }
  for (const { page } of [candidate, reviewer])
    await page.getByText("В комнате · 2").waitFor();
  console.log("Both peers joined");
  await candidate.page.getByText("Камера", { exact: true }).click();
  await reviewer.page.waitForFunction(() =>
    Array.from(document.querySelectorAll("video")).some(
      (video) => video.videoWidth > 0,
    ),
  );
  console.log("Remote video received");
  const code =
    'package main\nimport "fmt"\nfunc main(){var x,y int;fmt.Scan(&x,&y);fmt.Println(x+y)}';
  await candidate.page.locator("textarea").fill(code);
  await reviewer.page.waitForFunction(
    (value) => document.querySelector("textarea")?.value === value,
    code,
  );
  await reviewer.page.locator("textarea").fill(code + "\n// OK");
  await candidate.page.waitForFunction(
    (value) => document.querySelector("textarea")?.value === value,
    code + "\n// OK",
  );
  console.log("Bidirectional editing passed");
  await Promise.all(
    [candidate, reviewer].map(({ page }, index) =>
      page.locator("textarea").evaluate((input, atEnd) => {
        const pos = atEnd ? input.value.length : 0;
        input.setRangeText(atEnd ? "!" : "// start\n", pos, pos);
        input.dispatchEvent(new Event("input", { bubbles: true }));
      }, Boolean(index)),
    ),
  );
  const merged = "// start\n" + code + "\n// OK!";
  const waitForMerged = (page) =>
    page.waitForFunction(
      (value) => document.querySelector("textarea")?.value === value,
      merged,
    );
  await Promise.all([
    waitForMerged(candidate.page),
    waitForMerged(reviewer.page),
  ]);
  console.log("Concurrent editing passed");
  await reviewer.page.reload();
  await reviewer.page.getByText("Подключиться к комнате").click();
  await reviewer.page.getByText("В комнате · 2").waitFor();
  await waitForMerged(reviewer.page);
  console.log("Rejoin sync passed");
  await candidate.page.getByText("Проверить решение на Go").click();
  await candidate.page.getByText("Все тесты пройдены").waitFor();
  console.log("Go solution passed");
  for (const [name, source] of [
    ["Python 3.11", "print(sum(map(int,input().split())))"],
    [
      "JavaScript · QuickJS",
      "console.log(readline().split(' ').reduce((a,b)=>a+Number(b),0))",
    ],
  ]) {
    await reviewer.page.getByRole("combobox", { name: "Язык решения" }).click();
    await reviewer.page.getByRole("option", { name, exact: true }).click();
    await candidate.page
      .getByRole("button", { name: "Проверить решение на " + name })
      .waitFor();
    await candidate.page.locator("textarea").fill(source);
    await reviewer.page.waitForFunction(
      (value) => document.querySelector("textarea").value === value,
      source,
    );
    await candidate.page
      .getByText("Все тесты пройдены")
      .waitFor({ state: "detached" });
    await candidate.page.getByText("Проверить решение на " + name).click();
    await candidate.page.getByText("Все тесты пройдены").waitFor();
    console.log(name, "passed");
  }
  await candidate.page.getByRole("combobox", { name: "Язык решения" }).click();
  await candidate.page.getByRole("option", { name: "Go", exact: true }).click();
  await Promise.all([
    waitForMerged(candidate.page),
    waitForMerged(reviewer.page),
  ]);
  console.log("Language switch restored both drafts");
} finally {
  await browser.close();
}
