import { afterEach, expect, it, vi } from "vitest";
import { GET as vacancies } from "@/app/api/v1/vacancies/route";
import { GET as asset } from "@/app/developers/assets/[name]/route";
import { GET as spec } from "@/app/openapi/careeria.swagger.json/route";

afterEach(() => {
  vi.unstubAllGlobals();
});
it("forwards only public paging parameters and no account credentials", async () => {
  const fetch = vi.fn(async (_url: string, _init: RequestInit) =>
    Response.json({ vacancies: [] }),
  );
  vi.stubGlobal("fetch", fetch);
  const result = await vacancies(
    new Request(
      "http://localhost/api/v1/vacancies?pageSize=2&pageToken=foo%2Bbar&view=private",
      {
        headers: { cookie: "session=private", authorization: "Bearer private" },
      },
    ),
  );
  expect(result.status).toBe(200);
  const [url, init] = fetch.mock.calls[0];
  expect(new URL(url).pathname + new URL(url).search).toBe(
    "/api/v1/vacancies?pageSize=2&pageToken=foo%2Bbar",
  );
  expect(init.headers).toBeUndefined();
  expect(init.redirect).toBe("error");
  expect(
    (
      await vacancies(
        new Request("http://localhost/api/v1/vacancies?pageSize=101"),
      )
    ).status,
  ).toBe(400);
  expect(fetch).toHaveBeenCalledOnce();
});
it("limits Swagger resources and reports gateway failures", async () => {
  const fetch = vi.fn().mockRejectedValue(new Error("offline"));
  vi.stubGlobal("fetch", fetch);
  const result = await asset(new Request("http://localhost/"), {
    params: Promise.resolve({ name: "not-an-asset" }),
  });
  expect(result.status).toBe(404);
  expect(fetch).not.toHaveBeenCalled();
  expect((await spec()).status).toBe(503);
});
