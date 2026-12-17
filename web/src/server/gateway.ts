import { NextRequest, NextResponse } from "next/server";
import { ZodError, z } from "zod";
import { verifyCsrfRequest } from "./session";

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public requestId?: string,
  ) {
    super(message);
  }
}

export function id(value: unknown): string {
  return z.string().uuid().parse(value);
}

export async function gateway<T>(
  path: string,
  token?: string,
  data?: unknown,
  verb?: string,
): Promise<T> {
  const requestId = crypto.randomUUID();
  const url = (process.env.API_GATEWAY_URL || "http://127.0.0.1:8080").replace(
    /\/+$/,
    "",
  );
  const headers = new Headers({
    Accept: "application/json",
    "X-Request-ID": requestId,
  });
  if (token) headers.set("Authorization", "Bearer " + token);
  if (data !== undefined) headers.set("Content-Type", "application/json");
  try {
    const res = await fetch(
      url +
        (path.startsWith("/oauth2/") || path.startsWith("/.")
          ? ""
          : "/api/v1") +
        path,
      {
        method: verb || (data === undefined ? "GET" : "POST"),
        headers,
        body: JSON.stringify(data),
        cache: "no-store",
        redirect: "manual",
        signal: AbortSignal.timeout(20000),
      },
    );
    const text = await res.text();
    const body = text ? JSON.parse(text) : {};
    if (
      !res.ok &&
      !(res.status === 302 && path.startsWith("/oauth2/authorize"))
    ) {
      const reason = body?.error?.message || body?.message;
      throw new ApiError(
        res.status,
        res.status >= 500
          ? "Сервис временно недоступен. Повторите попытку."
          : reason || "Не удалось выполнить запрос",
        res.headers.get("x-request-id") || requestId,
      );
    }
    return body as T;
  } catch (error) {
    if (error instanceof ApiError) throw error;
    throw new ApiError(503, "Нет ответа от API Gateway", requestId);
  }
}

export async function optional<T>(promise: Promise<T>) {
  try {
    return await promise;
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) return null;
    throw e;
  }
}

type Handler = (
  request: NextRequest,
  context: { params: { id: string } },
) => Promise<unknown>;

export function route(handler: Handler) {
  return async (request: NextRequest, context: { params: { id: string } }) => {
    const denied = verifyCsrfRequest(request);
    if (denied) return denied;
    try {
      const result = await handler(request, context);
      const response =
        result instanceof NextResponse ? result : NextResponse.json(result);
      response.headers.set("Cache-Control", "private, no-store");
      return response;
    } catch (e) {
      let status = 500,
        message = "Ошибка приложения",
        requestId;
      if (e instanceof ApiError) ({ status, message, requestId } = e);
      else if (e instanceof ZodError) {
        status = 400;
        message = e.issues[0].message;
      } else if (e instanceof SyntaxError) {
        status = 400;
        message = "Некорректный запрос";
      } else
        console.error(
          "BFF request failed",
          request.nextUrl.pathname,
          e instanceof Error ? e.name : "unknown",
        );
      return NextResponse.json({ error: { message }, requestId }, { status });
    }
  };
}
