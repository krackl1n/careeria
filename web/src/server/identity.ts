import { acceptInvitation } from "./membership";
import { revision } from "@/domain/legal";
import { z } from "zod";
import { NextRequest, NextResponse } from "next/server";
import { api, GatewayError, checkGatewayHealth } from "./gateway";
import {
  secureCookies,
  attachSessionCookies,
  clearSessionCookies,
  generateCsrfToken,
  generatePkcePair,
  seal,
  open,
  CSRF_COOKIE_NAME,
  requestCsrfToken,
  setApiCsrf,
  PKCE_COOKIE_NAME,
  type ServerSessionPayload,
} from "./session";
import type { SessionUser, CompanyMemberRole } from "@/domain/types";
import {
  loginFormSchema,
  registerFormSchema,
  otpVerificationSchema,
} from "@/domain/schemas";

const client_id = process.env.OAUTH_CLIENT_ID || "careeria-web-bff";
const redirect_uri =
  process.env.OAUTH_REDIRECT_URI ||
  "http://localhost:3000/api/bff/auth/callback";
const scopes = ["openid", "profile", "email", "phone"];
type Pending = {
  id: string;
  verifier: string;
  state: string;
  expires: number;
  employer: boolean;
  company?: string;
  remember: boolean;
  step?: string;
};
type AuthResult = { context: { nextStep: Record<string, unknown> } };
type Tokens = {
  access_token: string;
  expires_in: number;
  refresh_token?: string;
};
type Member = { companyId: string; role: string; status: string };
async function memberships(token: string) {
  const { members } = await api<{ members: Member[] }>(
    "/api/v1/me/memberships",
    token,
  );
  return members
    .filter((m) => m.status === "MEMBER_STATUS_ACTIVE")
    .map((m) => ({
      companyId: m.companyId,
      companyRole: m.role.replace(/^MEMBER_ROLE_/, "") as CompanyMemberRole,
    }));
}
async function createCompany(
  token: string,
  name: string,
  createRequestId: string,
) {
  const result = await api<{ company: { id: string } }>(
    "/api/v1/companies",
    token,
    {
      createRequestId,
      details: { name },
    },
  );
  return result.company.id;
}
async function userInfo(
  token: string,
  employer: boolean,
  company?: string,
  selected?: string,
) {
  const u = await api<{
    sub: string;
    given_name?: string;
    family_name?: string;
    name?: string;
    middle_name?: string;
    city?: string;
    phone_number?: string;
    email?: string;
    email_verified?: boolean;
  }>("/oauth2/userinfo", token);
  if (!u.sub)
    throw new GatewayError(401, "Identity не подтвердил пользователя");
  const displayName =
    [u.given_name, u.middle_name, u.family_name]
      .map((v) => v?.trim())
      .filter(Boolean)
      .join(" ") ||
    u.name ||
    u.email ||
    "Пользователь";
  const user: SessionUser = {
    id: u.sub,
    subject: u.sub,
    displayName,
    givenName: u.given_name || "",
    familyName: u.family_name || "",
    email: u.email || "",
    middleName: u.middle_name,
    city: u.city,
    phoneNumber: u.phone_number,
    initials: displayName
      .split(" ")
      .slice(0, 2)
      .map((s) => s[0])
      .join(""),
    emailVerified: !!u.email_verified,
    role: "CANDIDATE",
    assuranceLevel: "SELF_DECLARED",
  };
  if (employer) {
    if (company)
      selected = await createCompany(token, company, crypto.randomUUID());
    const members = await memberships(token);
    const membership = selected
      ? members.find((m) => m.companyId === selected)
      : members[0];
    if (
      !membership ||
      !["OWNER", "ADMIN", "RECRUITER", "HIRING_MANAGER"].includes(
        membership.companyRole,
      )
    )
      throw new GatewayError(403, "Нет активного членства в компании");
    const { companyRole, companyId } = membership;
    const { company: org } = await api<{
      company: { details: { name: string } };
    }>("/api/v1/companies/" + companyId, token);
    return {
      ...user,
      companyId,
      companyRole,
      companyName: org.details.name,
      role:
        companyRole === "OWNER" || companyRole === "ADMIN"
          ? ("COMPANY_ADMIN" as const)
          : companyRole,
    };
  }
  try {
    const result = await api<{ profile: { profile: { candidateId: string } } }>(
      "/api/v1/candidates/me/profile",
      token,
    );
    user.candidateId = result.profile.profile.candidateId;
  } catch (e) {
    if (!(e instanceof GatewayError && e.status === 404)) throw e;
    const result = await api<{ profile: { candidateId: string } }>(
      "/api/v1/candidates",
      token,
      {
        createRequestId: crypto.randomUUID(),
        details: { displayName, location: u.city, timezone: "Europe/Moscow" },
      },
    );
    user.candidateId = result.profile.candidateId;
  }
  return user;
}

async function beginAuthorization() {
  const { codeVerifier, codeChallenge, state } = generatePkcePair();
  const query = new URLSearchParams({
    response_type: "code",
    client_id,
    redirect_uri,
    scope: scopes.join(" "),
    state,
    code_challenge: codeChallenge,
    code_challenge_method: "S256",
  });
  const { authorization_transaction_id: id } = await api<{
    authorization_transaction_id: string;
  }>("/oauth2/authorize?" + query);
  return { id, codeVerifier, state };
}

export async function authenticate(req: NextRequest, action: string) {
  const input = await req.json();
  let pending: Pending;
  let result: AuthResult;
  const auth = "/api/v1/authentication/";
  if (
    (action === "register" || action === "google") &&
    input?.termsRevision !== revision
  )
    throw new GatewayError(
      400,
      "Примите действующую редакцию пользовательского соглашения",
    );
  if (action === "google") {
    if (!process.env.GOOGLE_CLIENT_ID)
      throw new GatewayError(404, "Вход через Google не подключён");
    const { id, codeVerifier, state } = await beginAuthorization();
    const response = NextResponse.json({
      nonce: id,
      clientId: process.env.GOOGLE_CLIENT_ID,
    });
    const flow: Pending = {
      id,
      verifier: codeVerifier,
      state,
      expires: Date.now() + 600000,
      remember: false,
      employer: false,
      step: "google",
    };
    response.cookies.set(PKCE_COOKIE_NAME, seal(flow, PKCE_COOKIE_NAME), {
      httpOnly: true,
      secure: secureCookies(),
      sameSite: "lax",
      path: "/",
      maxAge: 600,
    });
    return response;
  }
  if (action === "continue") {
    const flow = open<Pending>(
      req.cookies.get(PKCE_COOKIE_NAME)?.value,
      PKCE_COOKIE_NAME,
    );
    if (!flow || flow.expires < Date.now())
      throw new GatewayError(401, "Срок входа истёк. Войдите заново.");
    pending = flow;
    const id = { authorizationTransactionId: pending.id };
    if (flow.step === "google") {
      if (
        typeof input.credential !== "string" ||
        input.credential.length > 8192
      )
        throw new GatewayError(400, "Не получено подтверждение Google");
      result = await api(auth + "google", undefined, {
        ...id,
        idToken: input.credential,
      });
    } else if (
      flow.step === "emailVerification" ||
      flow.step === "phoneVerification"
    ) {
      const { code } = otpVerificationSchema.parse(input);
      try {
        result = await api(
          auth +
            "verification/" +
            (flow.step === "emailVerification" ? "email" : "phone"),
          undefined,
          { ...id, code },
        );
      } catch (err) {
        if (
          err instanceof GatewayError &&
          err.message === "incorrect verification code"
        )
          throw new GatewayError(
            400,
            "Код не подходит. Введите код из последнего сообщения.",
          );
        if (
          err instanceof GatewayError &&
          err.message.includes("verification challenge is not available")
        )
          throw new GatewayError(
            400,
            "Код больше не действует. Запросите новый.",
          );
        throw err;
      }
    } else if (flow.step === "mfaEnrollment" && input.confirm === true) {
      result = await api(auth + "mfa/enrollment:skip", undefined, id);
    } else if (flow.step === "consent" && input.confirm === true) {
      result = await api(auth + "consent:grant", undefined, {
        ...id,
        grantedScopes: scopes,
        remember: flow.remember,
      });
    } else throw new GatewayError(400, "Требуется подтверждение");
  } else {
    const data =
      action === "register"
        ? registerFormSchema.parse(input)
        : loginFormSchema.parse(input);
    const register = "role" in data;
    if (
      register &&
      (data.role === "RECRUITER" ||
        (data.role === "COMPANY_ADMIN" && !data.companyName))
    )
      throw new GatewayError(400, "Для регистрации компании укажите название");
    const { id, codeVerifier, state } = await beginAuthorization();
    pending = {
      id,
      verifier: codeVerifier,
      state,
      expires: Date.now() + 600000,
      remember: register ? false : data.rememberMe,
      employer: register
        ? data.role === "COMPANY_ADMIN"
        : data.portalSide === "EMPLOYER",
      company:
        register && data.role === "COMPANY_ADMIN"
          ? data.companyName
          : undefined,
    };
    const credentials = register
      ? {
          email: data.email,
          profile: {
            givenName: data.givenName,
            familyName: data.familyName,
            middleName: data.middleName || undefined,
            city: data.city || undefined,
            contactPhone: data.phoneNumber || undefined,
          },
        }
      : data.identifier.includes("@")
        ? { email: data.identifier }
        : { phoneNumber: data.identifier };
    try {
      result = await api(
        register ? "/api/v1/registration" : auth + "password",
        undefined,
        {
          authorizationTransactionId: id,
          password: data.password,
          ...credentials,
        },
      );
    } catch (err) {
      if (
        err instanceof GatewayError &&
        err.message === "registration contact already exists"
      )
        throw new GatewayError(
          409,
          "Этот адрес уже используется. Войдите в личный кабинет.",
        );
      if (err instanceof GatewayError && err.message === "invalid credentials")
        throw new GatewayError(
          401,
          "Проверьте адрес и пароль. Если вы не подтвердили почту, зарегистрируйтесь заново с тем же адресом.",
        );
      throw err;
    }
  }
  const next = result.context.nextStep;
  if (!next.ready) {
    const step = Object.keys(next)[0];
    if (
      ![
        "emailVerification",
        "phoneVerification",
        "consent",
        "mfaEnrollment",
      ].includes(step)
    )
      throw new GatewayError(
        403,
        "Для входа нужен дополнительный способ подтверждения",
      );
    const response = NextResponse.json({ step });
    response.cookies.set(
      PKCE_COOKIE_NAME,
      seal({ ...pending, step }, PKCE_COOKIE_NAME),
      {
        httpOnly: true,
        secure: secureCookies(),
        sameSite: "lax",
        path: "/",
        maxAge: 600,
      },
    );
    return response;
  }
  const continued = await api<{ redirect_uri: string }>(
    "/oauth2/authorize/continue",
    undefined,
    { authorization_transaction_id: pending.id },
  );
  const url = new URL(continued.redirect_uri);
  const code = url.searchParams.get("code");
  if (
    !code ||
    url.origin + url.pathname !== redirect_uri ||
    url.searchParams.get("state") !== pending.state
  )
    throw new GatewayError(401, "Ошибка проверки OAuth");
  const tokens = await api<Tokens>("/oauth2/token", undefined, {
    grant_type: "authorization_code",
    code,
    client_id,
    redirect_uri,
    code_verifier: pending.verifier,
  });
  const user = await userInfo(
    tokens.access_token,
    pending.employer,
    pending.company,
  );
  const response = NextResponse.json({ user });
  response.cookies.delete(PKCE_COOKIE_NAME);
  attachSessionCookies(
    response,
    {
      user,
      issuedAt: Date.now(),
      sessionId: crypto.randomUUID(),
      accessToken: tokens.access_token,
      refreshToken: tokens.refresh_token,
      accessTokenExpiresAt: Date.now() + Number(tokens.expires_in) * 1000,
    },
    pending.remember,
  );
  return response;
}

export async function sessionRoute(
  req: NextRequest,
  session: ServerSessionPayload | null,
) {
  const token = session?.accessToken;
  if (req.method === "DELETE") {
    const response = NextResponse.json({ authenticated: false });
    clearSessionCookies(response);
    try {
      if (session?.refreshToken)
        await api("/oauth2/revoke", undefined, {
          token: session.refreshToken,
          client_id,
          token_type_hint: "refresh_token",
        });
      if (token) await api("/api/v1/session/logout", token, undefined, "POST");
    } catch (e) {
      if (!(e instanceof GatewayError && e.status === 401)) {
        const failure = NextResponse.json(
          { error: { message: "Не удалось завершить сеанс Identity" } },
          { status: 503 },
        );
        clearSessionCookies(failure);
        return failure;
      }
    }
    return response;
  }
  if (req.method === "POST" && token && session) {
    const input = await req.json();
    let workspace = input.workspace;
    if (input.action === "accept_invitation")
      workspace = await acceptInvitation(token, input.code);
    if (input.action === "create_company") {
      const data = z
        .object({
          name: z.string().trim().min(1, "Укажите название компании").max(200),
          requestId: z.string().uuid(),
          termsRevision: z.literal(revision),
        })
        .parse(input);
      workspace = await createCompany(token, data.name, data.requestId);
    }
    if (
      typeof workspace !== "string" ||
      (workspace !== "personal" &&
        !z.string().uuid().safeParse(workspace).success)
    )
      throw new GatewayError(400, "Укажите рабочее пространство");
    const user = await userInfo(
      token,
      workspace !== "personal",
      undefined,
      workspace,
    );
    const response = NextResponse.json({ user });
    attachSessionCookies(response, { ...session, user });
    return response;
  }
  const current = requestCsrfToken(req);
  const csrfToken = current || generateCsrfToken();
  function sessionResponse(payload: Record<string, unknown>) {
    const response = NextResponse.json({
      ...payload,
      csrfToken,
      csrfConfirmed: Boolean(current),
    });
    response.headers.set("Cache-Control", "private, no-store");
    if (!current)
      response.cookies.set(CSRF_COOKIE_NAME, csrfToken, {
        secure: secureCookies(),
        sameSite: "lax",
        path: "/",
      });
    return response;
  }

  // Registration must not depend on loading a previous account's workspaces.
  if (req.method === "GET" && req.nextUrl.searchParams.get("csrf") === "1") {
    const response = sessionResponse({});
    // A legacy cookie with the root path may prevent its replacement.
    if (!current) setApiCsrf(response, csrfToken);
    return response;
  }
  const workspaces = token
    ? await Promise.all(
        (await memberships(token)).map(async ({ companyId }) => {
          const { company } = await api<{
            company: { details: { name: string } };
          }>("/api/v1/companies/" + companyId, token);
          return { value: companyId, label: company.details.name };
        }),
      )
    : [];
  if (token) workspaces.unshift({ value: "personal", label: "Личный кабинет" });
  return sessionResponse({
    googleEnabled: Boolean(process.env.GOOGLE_CLIENT_ID),
    authenticated: !!token,
    expiresAt: session?.accessTokenExpiresAt,
    user: session?.user ?? null,
    gatewayMode: "gateway",
    gatewayConnected: await checkGatewayHealth(),
    workspaces,
    invitations: [],
  });
}
