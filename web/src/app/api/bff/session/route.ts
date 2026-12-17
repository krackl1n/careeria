import { NextResponse } from "next/server";
import {
  CSRF_COOKIE_NAME,
  clearSessionCookies,
  generateCsrfToken,
  getServerSession,
} from "@/server/session";
import { session, logout } from "@/server/auth";
import { roles } from "@/server/access";
import { ApiError, gateway, route } from "@/server/gateway";

export const dynamic = "force-dynamic";

export const GET = route(async (req) => {
  let user = null;
  try {
    if (getServerSession()) {
      const current = await session();
      await gateway("/session", current.accessToken);
      user = current.user;
    } else await gateway("/.well-known/openid-configuration");
  } catch (e) {
    if (!(e instanceof ApiError) || e.status !== 401) throw e;
  }
  const token = req.cookies.get(CSRF_COOKIE_NAME)?.value || generateCsrfToken();
  const res = NextResponse.json({
    authenticated: !!user,
    user,
    roles: user ? roles(user) : [],
    csrfToken: token,
    gatewayMode: "gateway",
    gatewayConnected: true,
  });
  if (!user && getServerSession()) clearSessionCookies(res);
  res.cookies.set(CSRF_COOKIE_NAME, token, {
    sameSite: "lax",
    path: "/",
    secure: process.env.BFF_SECURE_COOKIES !== "false",
    maxAge: 604800,
  });
  return res;
});
export const DELETE = route(async () => {
  await logout();
  const res = NextResponse.json({ ok: true });
  clearSessionCookies(res);
  return res;
});
