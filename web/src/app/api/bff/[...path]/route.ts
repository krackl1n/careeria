import { NextRequest, NextResponse } from "next/server";
import { ZodError } from "zod";
import { authenticate, sessionRoute } from "@/server/identity";
import {
  decodeSignedSession,
  SESSION_COOKIE_NAME,
  verifyCsrfRequest,
} from "@/server/session";
import { GatewayError } from "@/server/gateway";
import { domain } from "@/server/domain";

async function route(
  req: NextRequest,
  { params }: { params: Promise<{ path: string[] }> },
) {
  const csrf = verifyCsrfRequest(req);
  if (csrf) return csrf;
  const { path } = await params;
  try {
    if (
      req.method === "POST" &&
      path.length === 2 &&
      path[0] === "auth" &&
      ["login", "register", "continue", "google"].includes(path[1])
    )
      return await authenticate(req, path[1]);
    const raw = decodeSignedSession(
      req.cookies.get(SESSION_COOKIE_NAME)?.value,
    );
    const session =
      raw?.accessToken && (raw.accessTokenExpiresAt ?? 0) > Date.now()
        ? raw
        : null;
    if (
      path.join("/") === "session" &&
      ["GET", "DELETE", "POST"].includes(req.method)
    ) {
      const result = await sessionRoute(
        req,
        req.method === "DELETE" ? raw : session,
      );
      if (
        !session &&
        req.method === "GET" &&
        req.cookies.has(SESSION_COOKIE_NAME)
      )
        result.cookies.delete(SESSION_COOKIE_NAME);
      return result;
    }
    if (!session && !(path[0] === "vacancies" && req.method === "GET"))
      throw new GatewayError(401, "Войдите в систему");
    if (
      path[1] &&
      path[1] !== "me" &&
      !/^[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$/i.test(path[1])
    )
      throw new GatewayError(400, "Некорректный идентификатор");
    return await domain(req, path, session);
  } catch (e) {
    if (e instanceof GatewayError) {
      const expired = e.status === 401 && path[0] !== "auth";
      const response = NextResponse.json(
        {
          error: {
            message: e.message,
            code: expired ? "SESSION_EXPIRED" : undefined,
          },
          requestId: e.requestId,
        },
        { status: e.status },
      );
      if (expired) response.cookies.delete(SESSION_COOKIE_NAME);
      return response;
    }
    if (e instanceof SyntaxError || e instanceof ZodError)
      return NextResponse.json(
        {
          error: {
            message:
              e instanceof ZodError
                ? e.issues[0]?.message
                : "Некорректный запрос",
          },
        },
        { status: 400 },
      );
    console.error(
      "BFF request failed",
      e instanceof Error ? e.name : "unknown",
    );
    return NextResponse.json(
      { error: { message: "Не удалось обработать ответ сервиса" } },
      { status: 502 },
    );
  }
}
export { route as GET, route as POST, route as PATCH, route as DELETE };
