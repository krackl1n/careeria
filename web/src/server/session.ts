import crypto from "crypto";
import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";
import { lookup, put, remove } from "./index-db";
import type { SessionUser } from "@/domain/types";

export const SESSION_COOKIE_NAME = "careeria_session";
export const CSRF_COOKIE_NAME = "careeria_csrf";
export const PKCE_COOKIE_NAME = "careeria_pkce";

export interface ServerSessionPayload {
  sessionId: string;
  user: SessionUser;
  accessToken?: string;
  refreshToken?: string;
  accessTokenExpiresAt?: number;
  issuedAt: number;
  expiresAt?: number;
}

function getSessionSecret(): string {
  const key = process.env.BFF_SESSION_SECRET;
  if (key && key.length >= 32) return key;
  if (process.env.NODE_ENV === "test")
    return "test-only-session-signing-key-not-for-production";
  throw new Error("BFF_SESSION_SECRET must contain at least 32 characters");
}

function signPayload(encodedPayload: string): string {
  return crypto
    .createHmac("sha256", getSessionSecret())
    .update(encodedPayload)
    .digest("base64url");
}

export function encodeSignedSession(payload: ServerSessionPayload): string {
  const json = JSON.stringify({ sessionId: payload.sessionId });

  const encoded = Buffer.from(json, "utf8").toString("base64url");
  const signature = signPayload(encoded);
  return `${encoded}.${signature}`;
}

export function decodeSignedSession(
  token: string | undefined,
): ServerSessionPayload | null {
  if (!token) return null;
  const parts = token.split(".");
  if (parts.length !== 2) return null;
  const [encoded, signature] = parts;
  const expectedSig = signPayload(encoded);

  const sigBuf = Buffer.from(signature);
  const expBuf = Buffer.from(expectedSig);
  if (
    sigBuf.length !== expBuf.length ||
    !crypto.timingSafeEqual(sigBuf, expBuf)
  ) {
    return null;
  }

  try {
    const json = Buffer.from(encoded, "base64url").toString("utf8");
    const { sessionId } = JSON.parse(json);
    return lookup<ServerSessionPayload>("session", sessionId) ?? null;
  } catch {
    return null;
  }
}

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

export function saveSession(session: ServerSessionPayload) {
  put(
    "session",
    session.sessionId,
    session,
    session.expiresAt || Date.now() + 86400000,
  );
}

export function forgetSession(id: string) {
  remove("session", id);
}

export function getServerSession(): ServerSessionPayload | null {
  const cookieStore = cookies();
  const raw = cookieStore.get(SESSION_COOKIE_NAME)?.value;
  return decodeSignedSession(raw);
}

export function getOrCreateCsrfToken(): string {
  const cookieStore = cookies();
  return cookieStore.get(CSRF_COOKIE_NAME)?.value || generateCsrfToken();
}

export function attachSessionCookies(
  response: NextResponse,
  session: ServerSessionPayload,
  rememberMe = true,
): string {
  const csrfToken = generateCsrfToken();
  const isProd = process.env.BFF_SECURE_COOKIES !== "false";
  const maxAge = rememberMe ? 60 * 60 * 24 * 7 : 60 * 60 * 8;

  session.expiresAt = Date.now() + maxAge * 1000;
  const signed = encodeSignedSession(session);
  saveSession(session);
  response.cookies.set(SESSION_COOKIE_NAME, signed, {
    httpOnly: true,
    secure: isProd,
    sameSite: "lax",
    path: "/",
    maxAge,
  });

  response.cookies.set(CSRF_COOKIE_NAME, csrfToken, {
    httpOnly: false,
    secure: isProd,
    sameSite: "lax",
    path: "/",
    maxAge,
  });

  return csrfToken;
}

export function clearSessionCookies(response: NextResponse): void {
  response.cookies.delete(SESSION_COOKIE_NAME);
  response.cookies.delete(CSRF_COOKIE_NAME);
  response.cookies.delete(PKCE_COOKIE_NAME);
}

export function verifyCsrfRequest(request: NextRequest): NextResponse | null {
  const method = request.method.toUpperCase();
  if (method === "GET" || method === "HEAD" || method === "OPTIONS") {
    return null;
  }

  const cookieToken = request.cookies.get(CSRF_COOKIE_NAME)?.value;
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
