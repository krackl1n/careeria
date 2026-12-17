import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { registerFormSchema } from "@/domain/schemas";
import { attachSessionCookies, verifyCsrfRequest } from "@/server/session";
import { registerStoreUser } from "@/server/store";

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const rawBody = await request.json().catch(() => null);
  const parsed = registerFormSchema.safeParse(rawBody);
  if (!parsed.success) {
    return NextResponse.json(
      {
        error: {
          code: "INVALID_ARGUMENT",
          message: parsed.error.issues[0]?.message || "Проверьте поля регистрации",
        },
      },
      { status: 400 }
    );
  }

  const user = registerStoreUser(parsed.data);
  const response = NextResponse.json({ authenticated: true, user }, { status: 201 });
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
