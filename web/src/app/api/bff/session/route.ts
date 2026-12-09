import { NextRequest, NextResponse } from "next/server";
import type { BffSessionResponse } from "@/domain/types";
import { checkGatewayHealth, callApiGateway, getBffMode } from "@/server/gateway";
import {
  CSRF_COOKIE_NAME,
  clearSessionCookies,
  generateCsrfToken,
  getServerSession,
  verifyCsrfRequest,
} from "@/server/session";

export async function GET(request: NextRequest) {
  const session = getServerSession();
  const gatewayConnected = await checkGatewayHealth();
  const mode = getBffMode();

  let csrfToken = request.cookies.get(CSRF_COOKIE_NAME)?.value;
  const shouldSetCookie = !csrfToken;
  if (!csrfToken) {
    csrfToken = generateCsrfToken();
  }

  const payload: BffSessionResponse = {
    authenticated: Boolean(session?.user),
    user: session?.user ?? null,
    csrfToken,
    gatewayMode:
      mode === "demo"
        ? "demo"
        : gatewayConnected
          ? "gateway"
          : "auto-fallback",
    gatewayConnected,
  };

  const response = NextResponse.json(payload);
  if (shouldSetCookie) {
    response.cookies.set(CSRF_COOKIE_NAME, csrfToken, {
      httpOnly: false,
      secure: process.env.NODE_ENV === "production",
      sameSite: "lax",
      path: "/",
      maxAge: 60 * 60 * 24 * 7,
    });
  }
  return response;
}

export async function DELETE(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const session = getServerSession();
  if (session?.accessToken) {
    await callApiGateway({
      method: "POST",
      path: "/api/v1/session/logout",
      accessToken: session.accessToken,
    });
  }

  const response = NextResponse.json({ ok: true });
  clearSessionCookies(response);
  return response;
}
