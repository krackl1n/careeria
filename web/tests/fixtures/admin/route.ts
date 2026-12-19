
import { denied } from "../access";
import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { inviteCompanyMemberSchema } from "@/domain/schemas";
import { getServerSession, verifyCsrfRequest } from "../session";
import {
  getStore,
  pendingInvitations,
  resolveInvitation,
  updateStoreCompanyMemberRole,
} from "../store";

export const dynamic = "force-dynamic";

function tenant() {
  const store = getStore();
  const actor = getServerSession()?.user;
  if (actor?.role !== "COMPANY_ADMIN" || !actor.companyId) return;
  const company = store.companies.find((c) => c.companyId === actor.companyId);
  const hrisConfig =
    actor.companyId === "comp-careeria"
      ? store.hrisConfig
      : store.companyIntegrations?.get(actor.companyId);
  if (!company || !hrisConfig) return;
  const belongs = (item: { companyId?: string }) =>
    (item.companyId ?? "comp-careeria") === company.companyId;
  return {
    actor,
    company,
    hrisConfig,
    members: [
      ...store.companyMembers.filter(
        (m) => belongs(m) && m.status !== "REMOVED",
      ),
      ...pendingInvitations().filter(belongs),
    ],
    auditEvents: store.auditEvents.filter(belongs),
  };
}
async function handleGET() {
  const data = tenant();
  if (!data) return denied();
  const { company, members, auditEvents, hrisConfig } = data;
  return NextResponse.json({ company, members, auditEvents, hrisConfig });
}

async function handlePOST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const raw = await request.json().catch(() => ({}));
  const data = tenant();
  if (!data) return denied();
  const { actor } = data;

  const action = raw?.action as string | undefined;

  if (action === "simulate_hris") {
    const cfg = data.hrisConfig;
    const count = cfg.exportOnOfferAccepted
      ? store.applications.filter(
          (a) =>
            a.companyId === actor.companyId &&
            a.currentStage === "OFFER_ACCEPTED",
        ).length
      : 0;
    const at = new Date().toISOString();
    cfg.simulation = {
      count,
      at,
      exportEnabled: cfg.exportOnOfferAccepted,
      importEnabled: cfg.importHireConfirmation,
    };
    store.auditEvents.unshift({
      id: crypto.randomUUID(),
      companyId: actor.companyId,
      actorName: actor.displayName,
      actorInitials: actor.initials,
      actorRole: actor.role,
      category: "HRIS_SYNC",
      badgeLabel: "Демо 1С",
      summary: `Проверка обмена • подготовлено карточек: ${count}. Данные не отправлялись.`,
      occurredAt: at,
    });
    return NextResponse.json({ simulation: cfg.simulation });
  }
  if (action === "revoke_invitation")
    return resolveInvitation(raw.memberId, actor, false)
      ? NextResponse.json({ ok: true })
      : denied("Приглашение больше не действует", 409);
  if (action === "invite_member") {
    const parsed = inviteCompanyMemberSchema.safeParse(raw);
    if (!parsed.success) {
      return NextResponse.json(
        {
          error: {
            code: "INVALID_ARGUMENT",
            message:
              parsed.error.issues[0]?.message || "Проверьте поля приглашения",
          },
        },
        { status: 400 },
      );
    }

    if (
      data.members.some(
        (m) => m.email.toLowerCase() === parsed.data.email.toLowerCase(),
      )
    )
      return denied("Сотрудник уже добавлен", 409);
    const user = Object.values(store.users).find(
      (u) => u.email.toLowerCase() === parsed.data.email.toLowerCase(),
    );
    if (!user)
      return denied("Пользователь с этим email не зарегистрирован", 404);
    const member = {
      companyId: data.company.companyId,
      memberId: crypto.randomUUID(),
      identityId: user.id,
      fullName: user.displayName,
      initials: user.initials,
      expiresAt: new Date(Date.now() + 7 * 86400000).toISOString(),
      department: parsed.data.department,
      email: parsed.data.email,
      role: parsed.data.role,
      accessibleDepartments: parsed.data.accessibleDepartments,
      status: "INVITED" as const,
      joinedAt: new Date().toISOString(),
    };
    (store.invitations ??= []).push(member);

    store.auditEvents.unshift({
      companyId: actor.companyId,
      id: `aud-${crypto.randomUUID().slice(0, 8)}`,
      actorName: actor.displayName,
      actorInitials: actor.initials,
      actorRole: actor.role,
      category: "ROLE_CHANGE",
      badgeLabel: "Приглашение",
      summary: `${actor.displayName} пригласил ${member.fullName} с ролью «${member.role}»`,
      targetId: member.memberId,
      occurredAt: "Только что",
    });

    return NextResponse.json({ member }, { status: 201 });
  }

  if (
    ["sync_hris_now", "redrive_webhook", "rotate_signing_key"].includes(
      action ?? "",
    )
  )
    return denied("Кадровый сервис не подключён. Изменения не внесены.", 503);
  return denied("Неизвестная операция", 400);
}

async function handlePATCH(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const raw = await request.json().catch(() => ({}));
  const data = tenant();
  if (!data) return denied();
  const { actor } = data;

  if (
    raw?.action === "update_member_role" ||
    raw?.action === "grant_ownership"
  ) {
    const target = data.members.find((m) => m.memberId === raw.memberId);
    if (raw.action === "grant_ownership") {
      if (
        actor.companyRole !== "OWNER" ||
        target?.status !== "ACTIVE" ||
        target.role === "OWNER" ||
        raw.role !== "OWNER" ||
        raw.status !== undefined
      )
        return denied("Нельзя назначить владельца");
    } else if (raw.role === "OWNER" && target?.role !== "OWNER")
      return denied("Используйте назначение владельца");
    if (
      !["OWNER", "ADMIN", "RECRUITER", "HIRING_MANAGER"].includes(raw.role) ||
      !Number.isInteger(raw.version) ||
      (raw.status !== undefined &&
        !["REMOVED", "ACTIVE", "SUSPENDED"].includes(raw.status))
    )
      return denied("Некорректные роль или статус", 400);
    const res = updateStoreCompanyMemberRole({
      memberId: String(raw.memberId),
      role: raw.role,
      status: raw.status,
      version: raw.version,
      actor,
    });
    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "MEMBERSHIP_CONFLICT", message: res.error } },
        { status: 409 },
      );
    }
    return NextResponse.json({ member: res.member });
  }

  if (raw?.action === "update_hris_settings") {
    if (typeof raw.exportOnOfferAccepted === "boolean") {
      data.hrisConfig.exportOnOfferAccepted = raw.exportOnOfferAccepted;
    }
    if (typeof raw.importHireConfirmation === "boolean") {
      data.hrisConfig.importHireConfirmation = raw.importHireConfirmation;
    }
    if (
      typeof raw.endpointUrl === "string" &&
      raw.endpointUrl.startsWith("https://")
    ) {
      data.hrisConfig.endpointUrl = raw.endpointUrl;
    }
    return NextResponse.json({ hrisConfig: data.hrisConfig });
  }

  if (raw?.action === "update_company_profile") {
    const company = data.company;
    if (typeof raw.name === "string" && raw.name.trim())
      company.name = raw.name.trim();
    if (typeof raw.description === "string")
      company.description = raw.description.trim();
    if (typeof raw.website === "string") company.website = raw.website.trim();
    if (typeof raw.headquarters === "string")
      company.headquarters = raw.headquarters.trim();
    return NextResponse.json({ company });
  }

  return denied("Неизвестная операция", 400);
}

export const GET = handleGET;

export const POST = handlePOST;

export const PATCH = handlePATCH;
