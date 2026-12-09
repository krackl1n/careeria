import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { loginFormSchema } from "@/domain/schemas";
import { callApiGateway } from "@/server/gateway";
import {
  attachSessionCookies,
  generatePkcePair,
  verifyCsrfRequest,
} from "@/server/session";
import { authenticateStoreUser, getPersonaUser } from "@/server/store";

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const rawBody = await request.json().catch(() => null);
  const parsed = loginFormSchema.safeParse(rawBody);
  if (!parsed.success) {
    return NextResponse.json(
      {
        error: {
          code: "INVALID_ARGUMENT",
          message: parsed.error.issues[0]?.message || "Проверьте введённые данные",
        },
      },
      { status: 400 }
    );
  }

  const { identifier, password, portalSide, rememberMe } = parsed.data;
  const isEmail = identifier.includes("@");

  // 1. Attempt real OAuth2/PKCE + Identity Service Password Auth via Go API Gateway
  const pkce = generatePkcePair();
  const clientId = process.env.OAUTH_CLIENT_ID || "careeria-web-bff";
  const redirectUri =
    process.env.OAUTH_REDIRECT_URI || "http://localhost:3000/api/bff/auth/callback";

  const authzRes = await callApiGateway<{
    authorization_transaction_id?: string;
  }>({
    method: "GET",
    path: `/oauth2/authorize?response_type=code&client_id=${encodeURIComponent(clientId)}&redirect_uri=${encodeURIComponent(redirectUri)}&scope=${encodeURIComponent("openid profile email offline_access")}&state=${encodeURIComponent(pkce.state)}&code_challenge=${encodeURIComponent(pkce.codeChallenge)}&code_challenge_method=S256`,
  });

  let accessToken: string | undefined;
  let refreshToken: string | undefined;
  let expiresIn = 900;

  if (authzRes.ok && authzRes.data?.authorization_transaction_id) {
    const txId = authzRes.data.authorization_transaction_id;
    const pwRes = await callApiGateway<{
      context?: {
        identity?: {
          subject?: string;
          email?: string;
          emailVerified?: boolean;
          profile?: { givenName?: string; familyName?: string; middleName?: string };
        };
      };
    }>({
      method: "POST",
      path: "/api/v1/authentication/password",
      body: {
        authorizationTransactionId: txId,
        ...(isEmail ? { email: identifier } : { phoneNumber: identifier }),
        password,
      },
    });

    if (pwRes.ok) {
      const contRes = await callApiGateway<{ redirect_uri?: string }>({
        method: "POST",
        path: "/oauth2/authorize/continue",
        body: { authorization_transaction_id: txId },
      });

      const redirectTarget = contRes.data?.redirect_uri;
      const code = redirectTarget
        ? new URL(redirectTarget, "http://localhost:3000").searchParams.get("code")
        : null;

      if (code) {
        const tokenRes = await callApiGateway<{
          access_token?: string;
          refresh_token?: string;
          expires_in?: number;
        }>({
          method: "POST",
          path: "/oauth2/token",
          body: {
            grant_type: "authorization_code",
            client_id: clientId,
            code,
            redirect_uri: redirectUri,
            code_verifier: pkce.codeVerifier,
          },
        });
        if (tokenRes.ok && tokenRes.data?.access_token) {
          accessToken = tokenRes.data.access_token;
          refreshToken = tokenRes.data.refresh_token;
          expiresIn = tokenRes.data.expires_in ?? 900;
        }
      }
    }
  }

  // 2. Resolve user identity (from store or default role persona)
  const user =
    authenticateStoreUser(identifier, password, portalSide) ??
    (portalSide === "EMPLOYER"
      ? getPersonaUser("RECRUITER")
      : getPersonaUser("CANDIDATE"));

  const response = NextResponse.json({
    authenticated: true,
    user,
  });

  const csrfToken = attachSessionCookies(
    response,
    {
      sessionId: crypto.randomUUID(),
      user,
      accessToken,
      refreshToken,
      accessTokenExpiresAt: Date.now() + expiresIn * 1000,
      issuedAt: Date.now(),
    },
    rememberMe
  );

  response.headers.set("x-csrf-token", csrfToken);
  return response;
}
