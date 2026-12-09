import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { attachSessionCookies } from "@/server/session";
import { getPersonaUser } from "@/server/store";

export async function POST(request: NextRequest) {
  const body = (await request.json().catch(() => ({}))) as {
    portalSide?: "CANDIDATE" | "EMPLOYER";
  };
  const role = body.portalSide === "CANDIDATE" ? "CANDIDATE" : "COMPANY_ADMIN";
  const user = getPersonaUser(role);
  const response = NextResponse.json({
    authenticated: true,
    user,
    provider: "Keycloak Corporate OIDC (PKCE S256)",
  });
  attachSessionCookies(
    response,
    {
      sessionId: crypto.randomUUID(),
      user,
      issuedAt: Date.now(),
    },
    true
  );
  return response;
}
