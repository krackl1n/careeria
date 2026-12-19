import { chromium } from "playwright";
import { login } from "./session.mjs";

const browser = await chromium.launch({
  args: [
    "--use-fake-device-for-media-stream",
    "--use-fake-ui-for-media-stream",
  ],
});

try {
  const candidate = await login(browser, "08");
  const reviewer = await login(browser, "00", "EMPLOYER");
  const other = await login(browser, "09");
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
    if (await page.locator("footer").count()) throw Error("unexpected footer");
    await page.getByText("Подключиться к комнате").click();
    await page.getByText("Видеосвязь подключена").waitFor();
    await page.getByRole("button", { name: "Лайвкодинг" }).click();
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
  await candidate.page.locator(".cm-content").click();
  await candidate.page.keyboard.insertText(code);
  await reviewer.page.waitForFunction(
    (value) =>
      Array.from(
        document.querySelectorAll(".cm-line"),
        (l) => l.textContent,
      ).join("\n") === value,
    code,
  );
  await reviewer.page.locator(".cm-content").click();
  await reviewer.page.keyboard.press("ControlOrMeta+a");
  await reviewer.page.keyboard.press("ArrowRight");
  await reviewer.page.keyboard.insertText("\n// OK");
  await candidate.page.waitForFunction(
    (value) =>
      Array.from(
        document.querySelectorAll(".cm-line"),
        (l) => l.textContent,
      ).join("\n") === value,
    code + "\n// OK",
  );
  console.log("Bidirectional editing passed");
  await Promise.all(
    [candidate, reviewer].map(async ({ page }, index) => {
      await page.locator(".cm-content").press("ControlOrMeta+a");
      await page.keyboard.press(index ? "ArrowRight" : "ArrowLeft");
      await page.keyboard.insertText(index ? "!" : "// start\n");
    }),
  );
  const merged = "// start\n" + code + "\n// OK!";
  const waitForMerged = (page) =>
    page.waitForFunction(
      (value) =>
        Array.from(
          document.querySelectorAll(".cm-line"),
          (l) => l.textContent,
        ).join("\n") === value,
      merged,
    );
  await Promise.all([
    waitForMerged(candidate.page),
    waitForMerged(reviewer.page),
  ]);
  console.log("Concurrent editing passed");
  await reviewer.page.reload();
  await reviewer.page.getByText("Подключиться к комнате").click();
  await reviewer.page.getByRole("button", { name: "Лайвкодинг" }).click();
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
    await candidate.page.locator(".cm-content").click();
    await candidate.page.keyboard.insertText(source);
    await reviewer.page.waitForFunction(
      (value) =>
        Array.from(
          document.querySelectorAll(".cm-line"),
          (l) => l.textContent,
        ).join("\n") === value,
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
