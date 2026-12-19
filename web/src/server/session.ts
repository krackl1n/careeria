import { readFileSync } from "node:fs";
import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import type { SessionUser } from "@/domain/types";

export function secureCookies() {
  return (
    process.env.NODE_ENV === "production" &&
    process.env.BFF_COOKIE_SECURE !== "false"
  );
}

export const SESSION_COOKIE_NAME = "careeria_session";
export const CSRF_COOKIE_NAME = "careeria_csrf";
const API_CSRF_COOKIE = "careeria_api_csrf";
export function requestCsrfToken(req: NextRequest) {
  return (
    req.cookies.get(CSRF_COOKIE_NAME)?.value ||
    req.cookies.get(API_CSRF_COOKIE)?.value
  );
}
export function setApiCsrf(response: NextResponse, token: string) {
  response.cookies.set(API_CSRF_COOKIE, token, {
    httpOnly: true,
    secure: secureCookies(),
    sameSite: "lax",
    path: "/api/bff",
    maxAge: token ? 600 : 0,
  });
}
export const PKCE_COOKIE_NAME = "careeria_pkce";

export interface ServerSessionPayload {
  sessionId: string;
  user: SessionUser;
  accessToken?: string;
  refreshToken?: string;
  accessTokenExpiresAt?: number;
  issuedAt: number;
}

const testKey = crypto.randomBytes(32);
function key() {
  if (process.env.NODE_ENV === "test") return testKey;
  const secret =
    process.env.BFF_SESSION_SECRET ||
    readFileSync("/run/secrets/session", "utf8").trim();
  if (secret.length < 32) throw Error("Missing session secret");
  return crypto.createHash("sha256").update(secret).digest();
}
export function seal(value: unknown, purpose: string) {
  const iv = crypto.randomBytes(12);
  const cipher = crypto.createCipheriv("aes-256-gcm", key(), iv);
  cipher.setAAD(Buffer.from(purpose));
  return Buffer.concat([
    iv,
    cipher.update(JSON.stringify(value)),
    cipher.final(),
    cipher.getAuthTag(),
  ]).toString("base64url");
}
export function open<T>(token: string | undefined, purpose: string): T | null {
  if (!token) return null;
  try {
    const buf = Buffer.from(token, "base64url");
    if (buf.toString("base64url") !== token || buf.length < 29) return null;
    const decipher = crypto.createDecipheriv(
      "aes-256-gcm",
      key(),
      buf.subarray(0, 12),
    );
    decipher.setAAD(Buffer.from(purpose));
    decipher.setAuthTag(buf.subarray(-16));
    return JSON.parse(
      Buffer.concat([
        decipher.update(buf.subarray(12, -16)),
        decipher.final(),
      ]).toString(),
    );
  } catch {
    return null;
  }
}
export const encodeSignedSession = (payload: ServerSessionPayload) =>
  seal(payload, SESSION_COOKIE_NAME);
export const decodeSignedSession = (token: string | undefined) =>
  open<ServerSessionPayload>(token, SESSION_COOKIE_NAME);

export function generateCsrfToken(): string {
  return crypto.randomBytes(24).toString("base64url");
}

export function generatePkcePair(): {
  codeVerifier: string;
  codeChallenge: string;
  state: string;
} {
  const codeVerifier = crypto.randomBytes(32).toString("base64url");
  const codeChallenge = crypto
    .createHash("sha256")
    .update(codeVerifier)
    .digest("base64url");
  const state = crypto.randomBytes(16).toString("base64url");
  return { codeVerifier, codeChallenge, state };
}

export function attachSessionCookies(
  response: NextResponse,
  session: ServerSessionPayload,
  rememberMe = true,
): string {
  const signed = encodeSignedSession(session);
  const csrfToken = generateCsrfToken();
  const secure = secureCookies();
  const maxAge = rememberMe ? 60 * 60 * 24 * 7 : 60 * 60 * 8;

  response.cookies.set(SESSION_COOKIE_NAME, signed, {
    httpOnly: true,
    secure,
    sameSite: "lax",
    path: "/",
    maxAge,
  });

  response.cookies.set(CSRF_COOKIE_NAME, csrfToken, {
    httpOnly: false,
    secure,
    sameSite: "lax",
    path: "/",
    maxAge,
  });

  setApiCsrf(response, "");
  return csrfToken;
}

export function clearSessionCookies(response: NextResponse): void {
  response.cookies.delete(SESSION_COOKIE_NAME);
  response.cookies.delete(CSRF_COOKIE_NAME);
  setApiCsrf(response, "");
  response.cookies.delete(PKCE_COOKIE_NAME);
}

export function verifyCsrfRequest(request: NextRequest): NextResponse | null {
  const method = request.method.toUpperCase();
  if (method === "GET" || method === "HEAD" || method === "OPTIONS") {
    return null;
  }

  const cookieToken = requestCsrfToken(request);
  const headerToken = request.headers.get("x-csrf-token");

  if (!cookieToken || !headerToken || cookieToken !== headerToken) {
    return NextResponse.json(
      {
        error: {
          code: "CSRF_TOKEN_MISMATCH",
          message:
            "Ошибка проверки CSRF-токена. Обновите страницу и повторите действие.",
        },
        request_id: crypto.randomUUID(),
      },
      { status: 403 },
    );
  }
  return null;
}
