import { afterEach, describe, expect, it, vi } from "vitest";
import { NextRequest } from "next/server";
import { GET, POST } from "@/app/api/bff/[...path]/route";

const params = (...path: string[]) => ({ params: Promise.resolve({ path }) });
const url = "http://localhost/api/bff/";
describe("Gateway-only BFF", () => {
  afterEach(() => vi.unstubAllGlobals());
  it("reports upstream failure instead of returning a seeded catalogue", async () => {
    const fetch = vi.fn().mockRejectedValue(new Error("offline"));
    vi.stubGlobal("fetch", fetch);
    const result = await GET(
      new NextRequest(url + "vacancies"),
      params("vacancies"),
    );
    expect(result.status).toBe(503);
    expect(await result.json()).not.toHaveProperty("vacancies");
    expect(fetch).toHaveBeenCalledOnce();
  });
  it("never creates a local account when Identity is unreachable", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new Error("offline")));
    const req = new NextRequest(url + "auth/login", {
      method: "POST",
      headers: { "x-csrf-token": "test", cookie: "careeria_csrf=test" },
      body: JSON.stringify({
        identifier: "user@example.invalid",
        password: "test-password",
        portalSide: "CANDIDATE",
      }),
    });
    const res = await POST(req, params("auth", "login"));
    expect(res.status).toBe(503);
    expect(res.headers.has("set-cookie")).toBe(false);
  });
  it("rejects anonymous profile requests before contacting Candidate", async () => {
    const fetch = vi.fn();
    vi.stubGlobal("fetch", fetch);
    const result = await GET(
      new NextRequest(url + "candidates/me"),
      params("candidates", "me"),
    );
    expect(result.status).toBe(401);
    expect(fetch).not.toHaveBeenCalled();
  });
});

it("confirms only returned CSRF cookies without calling account services", async () => {
  const fetch = vi.fn();
  vi.stubGlobal("fetch", fetch);
  try {
    const path = url + "session?csrf=1";
    const initial = await GET(new NextRequest(path), params("session"));
    expect(initial.headers.get("cache-control")).toContain("no-store");
    const { csrfToken, csrfConfirmed } = await initial.json();
    expect(csrfConfirmed).toBe(false);
    expect(initial.headers.get("set-cookie")).toContain(
      "careeria_csrf=" + csrfToken + ";",
    );
    expect(initial.headers.get("set-cookie")).toContain(
      "careeria_api_csrf=" + csrfToken + ";",
    );
    const backup = await GET(
      new NextRequest(path, {
        headers: { cookie: "careeria_api_csrf=" + csrfToken },
      }),
      params("session"),
    );
    expect(await backup.json()).toEqual({ csrfConfirmed: true, csrfToken });
    const confirmed = await GET(
      new NextRequest(path, {
        headers: { cookie: "careeria_csrf=" + csrfToken },
      }),
      params("session"),
    );
    expect(await confirmed.json()).toEqual({ csrfToken, csrfConfirmed: true });
    expect(confirmed.headers.has("set-cookie")).toBe(false);
    const rejected = await POST(
      new NextRequest(url + "auth/register", {
        method: "POST",
        headers: { "x-csrf-token": csrfToken },
      }),
      params("auth", "register"),
    );
    expect(rejected.status).toBe(403);
    expect(fetch).not.toHaveBeenCalled();
  } finally {
    vi.unstubAllGlobals();
  }
});
