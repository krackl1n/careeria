import { NextResponse } from "next/server";
import { cookies } from "next/headers";
import type { SessionUser, UserRole } from "@/domain/types";
import { ApiError, gateway, id, optional } from "./gateway";
import { grant, ownerRights, platformRights, roles } from "./access";
import {
  getServerSession,
  saveSession,
  forgetSession,
  attachSessionCookies,
  generatePkcePair,
  PKCE_COOKIE_NAME,
  type ServerSessionPayload,
} from "./session";
import { lookup, put, remove } from "./index-db";
import {
  loginFormSchema,
  otpVerificationSchema,
  registerFormSchema,
} from "@/domain/schemas";

const client_id = process.env.OAUTH_CLIENT_ID || "careeria-web-3000";
const redirect_uri =
  process.env.OAUTH_REDIRECT_URI ||
  "http://localhost:3000/api/bff/auth/callback";
type Tokens = {
  access_token: string;
  refresh_token: string;
  expires_in: number;
};
type Context = {
  nextStep: Record<string, unknown>;
  identity: {
    subject: string;
    email: string;
    emailVerified: boolean;
    profile?: { givenName: string; familyName: string };
  };
};
type Flow = ReturnType<typeof generatePkcePair> & {
  transaction: string;
  role: UserRole;
  companyName?: string;
  remember: boolean;
  subject?: string;
};
type Session = ServerSessionPayload & { accessToken: string };
const shared = globalThis as typeof globalThis & {
  sessionRefreshes?: Map<string, Promise<Session>>;
};
const refreshing = (shared.sessionRefreshes ??= new Map<
  string,
  Promise<Session>
>());

function tokenFields(tokens: Tokens) {
  return {
    accessToken: tokens.access_token,
    refreshToken: tokens.refresh_token,
    accessTokenExpiresAt: Date.now() + Number(tokens.expires_in) * 1000,
  };
}
async function refresh(s: ServerSessionPayload) {
  try {
    const tokens = await gateway<Tokens>("/oauth2/token", undefined, {
      client_id,
      grant_type: "refresh_token",
      refresh_token: s.refreshToken,
    });
    const updated = { ...s, ...tokenFields(tokens) };
    if (!lookup("session", s.sessionId))
      throw new ApiError(401, "Сессия завершена");
    saveSession(updated);
    return updated;
  } catch (e) {
    if (e instanceof ApiError && e.status < 500) {
      forgetSession(s.sessionId);
      throw new ApiError(401, "Войдите снова");
    }
    throw e;
  } finally {
    refreshing.delete(s.sessionId);
  }
}
export async function session(...allowed: UserRole[]): Promise<Session> {
  const s = getServerSession();
  if (!s?.accessToken) throw new ApiError(401, "Войдите в личный кабинет");
  if (allowed.length && !allowed.includes(s.user.role))
    throw new ApiError(403, "Недостаточно прав для этого действия");
  if (s.user.companyId) {
    const company = lookup<{ companyName: string }>(
      "company",
      s.user.companyId,
    );
    if (company) s.user.companyName = company.companyName;
  }
  if ((s.accessTokenExpiresAt || 0) > Date.now() + 30000) return s as Session;
  const pending = refreshing.get(s.sessionId) || refresh(s);
  refreshing.set(s.sessionId, pending);
  return pending;
}
export async function logout() {
  const s = getServerSession();
  if (!s) return;
  forgetSession(s.sessionId);
  await Promise.allSettled([
    gateway("/session/logout", s.accessToken, {}),
    gateway("/oauth2/revoke", undefined, {
      client_id,
      token: s.refreshToken,
      token_type_hint: "refresh_token",
    }),
  ]);
}

export async function start(input: unknown, register: boolean) {
  const pkce = generatePkcePair();
  const values = register
    ? registerFormSchema.parse(input)
    : loginFormSchema.parse(input);
  const registering = "email" in values;
  if (registering && values.role !== "CANDIDATE" && !values.companyName?.trim())
    throw new ApiError(400, "Укажите название компании");
  const query = new URLSearchParams({
    client_id,
    redirect_uri,
    response_type: "code",
    scope: "openid profile",
    state: pkce.state,
    code_challenge: pkce.codeChallenge,
    code_challenge_method: "S256",
  });
  const { authorization_transaction_id: transaction } = await gateway<{
    authorization_transaction_id: string;
  }>("/oauth2/authorize?" + query);
  const flow: Flow = {
    ...pkce,
    transaction,
    role: registering
      ? values.role
      : values.portalSide === "CANDIDATE"
        ? "CANDIDATE"
        : "RECRUITER",
    companyName: registering ? values.companyName : undefined,
    remember: registering || values.rememberMe,
  };
  const credentials = registering
    ? {
        email: values.email,
        profile: {
          givenName: values.givenName,
          familyName: values.familyName,
          middleName: values.middleName || undefined,
        },
      }
    : { email: values.identifier };
  const { context } = await gateway<{ context: Context }>(
    registering ? "/registration" : "/authentication/password",
    undefined,
    {
      ...credentials,
      authorizationTransactionId: transaction,
      password: values.password,
    },
  );
  flow.subject = id(context.identity.subject);
  if (registering)
    put(
      "registration",
      flow.subject,
      {
        role: flow.role,
        companyName: flow.companyName,
        request: crypto.randomUUID(),
      },
      Date.now() + 86400000,
    );
  if (context.nextStep.emailVerification) {
    const key = crypto.randomUUID();
    put("challenge", key, flow, Date.now() + 600000);
    const res = NextResponse.json({ verification: true });
    res.cookies.set(PKCE_COOKIE_NAME, key, {
      httpOnly: true,
      secure: process.env.BFF_SECURE_COOKIES !== "false",
      sameSite: "lax",
      maxAge: 600,
      path: "/",
    });
    return res;
  }
  return finish(flow, context);
}

export async function verify(input: unknown) {
  const { code } = otpVerificationSchema.parse(input);
  const key = cookies().get(PKCE_COOKIE_NAME)?.value || "";
  const flow = lookup<Flow>("challenge", key);
  if (!flow) throw new ApiError(400, "Срок кода истёк. Войдите заново.");
  const { context } = await gateway<{ context: Context }>(
    "/authentication/verification/email",
    undefined,
    { authorizationTransactionId: flow.transaction, code },
  );
  const response = await finish(flow, context);
  remove("challenge", key);
  return response;
}

async function finish(flow: Flow, ctx: Context) {
  const txn = { authorizationTransactionId: flow.transaction };
  const step = async (path: string, extra = {}) =>
    (
      await gateway<{ context: Context }>(
        "/authentication/" + path,
        undefined,
        { ...txn, ...extra },
      )
    ).context;
  if (ctx.nextStep.mfaEnrollment) ctx = await step("mfa/enrollment:skip");
  if (ctx.nextStep.consent)
    ctx = await step("consent:grant", {
      grantedScopes: ["openid", "profile"],
      remember: false,
    });
  if (!ctx.nextStep.ready || !ctx.identity.emailVerified)
    throw new ApiError(403, "Требуется дополнительное подтверждение входа");
  const result = await gateway<{ redirect_uri: string }>(
    "/oauth2/authorize/continue",
    undefined,
    { authorization_transaction_id: flow.transaction },
  );
  const url = new URL(result.redirect_uri);
  if (
    url.origin + url.pathname !== redirect_uri ||
    url.searchParams.get("state") !== flow.state ||
    !url.searchParams.get("code")
  )
    throw new ApiError(401, "Неверное состояние входа");
  const tokens = await gateway<Tokens>("/oauth2/token", undefined, {
    client_id,
    redirect_uri,
    grant_type: "authorization_code",
    code: url.searchParams.get("code"),
    code_verifier: flow.codeVerifier,
  });
  const info = await gateway<{
    sub: string;
    given_name: string;
    family_name: string;
  }>("/oauth2/userinfo", tokens.access_token);
  const sub = id(info.sub);
  if (ctx.identity.subject !== sub || flow.subject !== sub)
    throw new ApiError(401, "Не удалось подтвердить сессию");
  const givenName = info.given_name || ctx.identity.profile?.givenName || "",
    familyName = info.family_name || ctx.identity.profile?.familyName || "";
  const user: SessionUser = {
    id: sub,
    subject: sub,
    email: ctx.identity.email,
    emailVerified: true,
    role: flow.role,
    givenName,
    familyName,
    displayName: [givenName, familyName].join(" ").trim() || ctx.identity.email,
    initials: (givenName.slice(0, 1) + familyName.slice(0, 1)).toUpperCase(),
    assuranceLevel: "SELF_DECLARED",
  };
  const pending = lookup<{
    role: UserRole;
    companyName?: string;
    request: string;
  }>("registration", sub);
  const token = tokens.access_token;
  await grant(sub, "platform:careeria", platformRights);
  if (pending && pending.role !== "CANDIDATE") {
    await grant(sub, "platform:careeria", ["create_company"]);
    const created = await gateway<{
      company: { id: string; details: { name: string } };
      owner: { identityId: string };
    }>("/companies", token, {
      createRequestId: pending.request,
      details: { name: pending.companyName },
    });
    if (created.owner.identityId !== sub)
      throw new ApiError(403, "Не удалось подтвердить владельца");
    const companyId = id(created.company.id);
    put("company", companyId, {
      companyId,
      companyName: created.company.details.name,
      owner: sub,
    });
    put("employer", sub, {
      companyId,
      companyName: created.company.details.name,
      companyRole: "OWNER",
    });
  }
  const employer = lookup<
    Pick<SessionUser, "companyId" | "companyName" | "companyRole">
  >("employer", sub);
  if (employer) {
    Object.assign(user, employer);
    if (user.companyRole === "OWNER")
      await grant(sub, "company:" + id(user.companyId), ownerRights);
    await grant(sub, "platform:careeria", ["search_candidates"]);
    if (flow.role === "RECRUITER" && !roles(user).includes(flow.role))
      user.role = roles(user)[0];
  }
  if (flow.role === "CANDIDATE") {
    const own = await optional(
      gateway<{ profile: { profile: { candidateId: string } } }>(
        "/candidates/me/profile",
        token,
      ),
    );
    const profile =
      own?.profile.profile ||
      (
        await gateway<{ profile: { candidateId: string } }>(
          "/candidates",
          token,
          {
            createRequestId: pending?.request || crypto.randomUUID(),
            details: {
              displayName: user.displayName,
              timezone: "Europe/Moscow",
            },
          },
        )
      ).profile;
    user.candidateId = id(profile.candidateId);
    await grant(sub, "candidate:" + user.candidateId, [
      "apply",
      "view_session",
    ]);
  }
  if (!roles(user).includes(user.role))
    throw new ApiError(
      403,
      "У аккаунта нет рабочего места работодателя. Войдите как соискатель.",
    );
  remove("registration", sub);
  const old = getServerSession();
  if (old) forgetSession(old.sessionId);
  const res = NextResponse.json({ user });
  res.cookies.delete(PKCE_COOKIE_NAME);
  attachSessionCookies(
    res,
    {
      sessionId: crypto.randomUUID(),
      user,
      ...tokenFields(tokens),
      issuedAt: Date.now(),
    },
    flow.remember,
  );
  return res;
}
