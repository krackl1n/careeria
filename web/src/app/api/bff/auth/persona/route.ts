import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import {
  attachSessionCookies,
  clearSessionCookies,
  verifyCsrfRequest,
} from "@/server/session";
import { getPersonaUser } from "@/server/store";

const personaSwitchSchema = z.object({
  role: z.enum([
    "GUEST",
    "CANDIDATE",
    "RECRUITER",
    "HIRING_MANAGER",
    "COMPANY_ADMIN",
  ]),
});

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const body = await request.json().catch(() => null);
  const parsed = personaSwitchSchema.safeParse(body);
  if (!parsed.success) {
    return NextResponse.json(
      { error: { code: "INVALID_ROLE", message: "Некорректная роль" } },
      { status: 400 }
    );
  }

  if (parsed.data.role === "GUEST") {
    const response = NextResponse.json({ authenticated: false, user: null });
    clearSessionCookies(response);
    return response;
  }

  const user = getPersonaUser(parsed.data.role);
  const response = NextResponse.json({ authenticated: true, user });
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
