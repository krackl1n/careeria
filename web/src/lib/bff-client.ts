export class BffClientError extends Error {
  code: string;
  status: number;

  constructor(message: string, code = "BFF_ERROR", status = 400) {
    super(message);
    this.name = "BffClientError";
    this.code = code;
    this.status = status;
  }
}

export function readCsrfCookie(): string {
  if (typeof document === "undefined") return "";
  const cookie = document.cookie
    .split(/;\s*/)
    .reverse()
    .find((item) => item.startsWith("careeria_csrf="));
  return cookie?.slice("careeria_csrf=".length) ?? "";
}

const sessionPath = "/api/bff/session";
let pendingSession: Promise<Response> | undefined;
async function loadSession() {
  pendingSession ??= fetch(sessionPath, {
    credentials: "same-origin",
    cache: "no-store",
  }).finally(() => {
    pendingSession = undefined;
  });
  return (await pendingSession).clone();
}

let pendingCsrf: Promise<string> | undefined;
function refreshCsrf() {
  pendingCsrf ??= resolveCsrf().finally(() => {
    pendingCsrf = undefined;
  });
  return pendingCsrf;
}

export async function resolveCsrf(): Promise<string> {
  if (pendingSession) {
    await pendingSession;
    const token = readCsrfCookie();
    if (token) return token;
  }
  // An API-scoped or HttpOnly cookie is sent to the BFF even when the
  // registration page cannot see it. Confirm the round trip before POST.
  for (let attempt = 0; attempt < 2; attempt++) {
    const response = await fetch(sessionPath + "?csrf=1", {
      credentials: "same-origin",
      cache: "no-store",
    });
    const data = await response.json().catch(() => null);
    if (!response.ok || typeof data?.csrfToken !== "string" || !data.csrfToken)
      throw new BffClientError(
        data?.error?.message ||
          "Сервис авторизации недоступен. Повторите попытку.",
        "SESSION_UNAVAILABLE",
        response.ok ? 502 : response.status,
      );
    if (data.csrfConfirmed || readCsrfCookie() === data.csrfToken)
      return data.csrfToken;
  }
  throw new BffClientError(
    "Браузер не сохранил или не отправил cookie для входа. Проверьте настройки сайта.",
    "CSRF_UNAVAILABLE",
    403,
  );
}

export async function bffFetch<T>(
  path: string,
  init?: RequestInit & { json?: unknown },
): Promise<T> {
  const method = (
    init?.method || (init?.json !== undefined ? "POST" : "GET")
  ).toUpperCase();
  const headers = new Headers(init?.headers);
  headers.set("Accept", "application/json");

  if (init?.json !== undefined) {
    headers.set("Content-Type", "application/json");
  }

  const write = method !== "GET" && method !== "HEAD";
  if (write)
    headers.set("X-CSRF-Token", readCsrfCookie() || (await refreshCsrf()));
  const body =
    init?.json !== undefined ? JSON.stringify(init.json) : init?.body;
  const send = () =>
    path === sessionPath && !init && !readCsrfCookie()
      ? loadSession()
      : fetch(path, {
          ...init,
          method,
          headers,
          credentials: "same-origin",
          body,
        });
  let response = await send();
  // Only the BFF's pre-handler rejection is safe to retry. Never replay
  // workspace mutations under a potentially different session.
  if (
    method === "POST" &&
    path.startsWith("/api/bff/auth/") &&
    init?.json !== undefined &&
    response.status === 403 &&
    (
      await response
        .clone()
        .json()
        .catch(() => null)
    )?.error?.code === "CSRF_TOKEN_MISMATCH"
  ) {
    headers.set("X-CSRF-Token", await refreshCsrf());
    response = await send();
  }
  const text = await response.text();
  const data = text ? JSON.parse(text) : {};

  if (!response.ok) {
    if (
      response.status === 401 &&
      data?.error?.code === "SESSION_EXPIRED" &&
      typeof window !== "undefined"
    )
      window.dispatchEvent(new Event("careeria:expired"));
    const errMsg =
      data?.error?.message || `Ошибка запроса (${response.status})`;
    const errCode = data?.error?.code || "HTTP_ERROR";
    throw new BffClientError(errMsg, errCode, response.status);
  }

  return data as T;
}
