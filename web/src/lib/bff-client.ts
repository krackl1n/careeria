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
  const match = document.cookie.match(/(?:^|;\s*)careeria_csrf=([^;]+)/);
  return match ? decodeURIComponent(match[1]) : "";
}

export async function bffFetch<T>(
  path: string,
  init?: RequestInit & { json?: unknown }
): Promise<T> {
  const method = (init?.method || (init?.json !== undefined ? "POST" : "GET")).toUpperCase();
  const headers = new Headers(init?.headers);
  headers.set("Accept", "application/json");

  if (init?.json !== undefined) {
    headers.set("Content-Type", "application/json");
  }

  if (method !== "GET" && method !== "HEAD") {
    let csrf = readCsrfCookie();
    if (!csrf) {
      await fetch("/api/bff/session", { credentials: "same-origin" });
      csrf = readCsrfCookie();
    }
    if (csrf) {
      headers.set("X-CSRF-Token", csrf);
    }
  }

  const response = await fetch(path, {
    ...init,
    method,
    headers,
    credentials: "same-origin",
    body: init?.json !== undefined ? JSON.stringify(init.json) : init?.body,
  });

  const text = await response.text();
  const data = text ? JSON.parse(text) : {};

  if (!response.ok) {
    const errMsg =
      data?.error?.message || `Ошибка запроса (${response.status})`;
    const errCode = data?.error?.code || "HTTP_ERROR";
    throw new BffClientError(errMsg, errCode, response.status);
  }

  return data as T;
}
