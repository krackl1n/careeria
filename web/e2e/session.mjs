import { readFileSync } from "node:fs";
const baseURL = "http://127.0.0.1:13000";
export async function login(browser, index, portalSide = "CANDIDATE") {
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
