import { afterEach, expect, it, vi } from "vitest";
import { bffFetch } from "../src/lib/bff-client";

afterEach(() => {
  vi.unstubAllGlobals();
});

it("shares the initial session request with a concurrent form submission", async () => {
  const doc = { cookie: "" };
  vi.stubGlobal("document", doc);
  const send = vi.fn(async (path: string, init: RequestInit) => {
    if (path === "/api/bff/session") {
      await Promise.resolve();
      doc.cookie = "careeria_csrf=fresh";
      return Response.json({ authenticated: false });
    }
    expect(new Headers(init.headers).get("x-csrf-token")).toBe("fresh");
    return Response.json({ ok: true });
  });
  vi.stubGlobal("fetch", send);
  await expect(
    Promise.all([
      bffFetch("/api/bff/session"),
      bffFetch("/api/bff/auth/register", { json: {} }),
    ]),
  ).resolves.toEqual([{ authenticated: false }, { ok: true }]);
  expect(send).toHaveBeenCalledTimes(2);
});

it.each([
  ["/api/bff/auth/login", "CSRF_TOKEN_MISMATCH", 2],
  ["/api/bff/auth/login", "FORBIDDEN", 1],
  ["/api/bff/companies", "CSRF_TOKEN_MISMATCH", 1],
] as const)("limits retries for %s with %s", async (path, code, expected) => {
  vi.stubGlobal("document", { cookie: "careeria_csrf=present" });
  let writes = 0;
  vi.stubGlobal("fetch", async (url: string) => {
    if (url === "/api/bff/session?csrf=1")
      return Response.json({ csrfToken: "present", csrfConfirmed: true });
    writes++;
    return Response.json({ error: { code } }, { status: 403 });
  });
  await expect(bffFetch(path, { json: {} })).rejects.toMatchObject({
    code,
    status: 403,
  });
  expect(writes).toBe(expected);
});
it("does not submit credentials when cookies are unavailable", async () => {
  vi.stubGlobal("document", { cookie: "" });
  const send = vi.fn(async (url: string) => {
    expect(url).toBe("/api/bff/session?csrf=1");
    return Response.json({ csrfToken: "new", csrfConfirmed: false });
  });
  vi.stubGlobal("fetch", send);
  await expect(
    bffFetch("/api/bff/auth/login", { json: {} }),
  ).rejects.toMatchObject({ code: "CSRF_UNAVAILABLE" });
  expect(send).toHaveBeenCalledTimes(2);
});

it("uses the token seen by the API when the registration page cannot read its cookie", async () => {
  vi.stubGlobal("document", { cookie: "" });
  const send = vi.fn(async (path: string, init: RequestInit) => {
    if (path === "/api/bff/session?csrf=1")
      return Response.json({ csrfToken: "confirmed", csrfConfirmed: true });
    expect(new Headers(init.headers).get("x-csrf-token")).toBe("confirmed");
    return Response.json({ step: "emailVerification" });
  });
  vi.stubGlobal("fetch", send);
  await expect(
    bffFetch("/api/bff/auth/register", { json: {} }),
  ).resolves.toEqual({ step: "emailVerification" });
  expect(send).toHaveBeenCalledTimes(2);
});
it("distinguishes an unavailable service from blocked cookies", async () => {
  vi.stubGlobal("document", { cookie: "" });
  vi.stubGlobal(
    "fetch",
    async () => new Response("Unavailable", { status: 503 }),
  );
  await expect(
    bffFetch("/api/bff/auth/register", { json: {} }),
  ).rejects.toMatchObject({ code: "SESSION_UNAVAILABLE", status: 503 });
});
