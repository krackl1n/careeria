import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { inviteCompanyMemberSchema } from "@/domain/schemas";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import {
  getPersonaUser,
  getStore,
  updateStoreCompanyMemberRole,
} from "@/server/store";

export const dynamic = "force-dynamic";

export async function GET() {
  const store = getStore();
  return NextResponse.json({
    company: store.companies[0],
    members: store.companyMembers,
    hrisConfig: store.hrisConfig,
    auditEvents: store.auditEvents,
  });
}

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user ?? getPersonaUser("COMPANY_ADMIN");
  const raw = await request.json().catch(() => ({}));
  const action = raw?.action as string | undefined;

  if (action === "invite_member") {
    const parsed = inviteCompanyMemberSchema.safeParse(raw);
    if (!parsed.success) {
      return NextResponse.json(
        {
          error: {
            code: "INVALID_ARGUMENT",
            message: parsed.error.issues[0]?.message || "Проверьте поля приглашения",
          },
        },
        { status: 400 }
      );
    }

    const parts = parsed.data.fullName.split(/\s+/);
    const initials = `${parts[0]?.[0] ?? "С"}${parts[1]?.[0] ?? "К"}`.toUpperCase();
    const member = {
      memberId: `mem-${crypto.randomUUID().slice(0, 8)}`,
      identityId: `usr-${crypto.randomUUID().slice(0, 8)}`,
      fullName: parsed.data.fullName,
      initials,
      department: parsed.data.department,
      email: parsed.data.email,
      role: parsed.data.role,
      accessibleDepartments: parsed.data.accessibleDepartments,
      status: "ACTIVE" as const,
      joinedAt: new Date().toISOString(),
    };
    store.companyMembers.push(member);

    store.auditEvents.unshift({
      id: `aud-${crypto.randomUUID().slice(0, 8)}`,
      actorName: actor.displayName,
      actorInitials: actor.initials,
      actorRole: actor.role,
      category: "ROLE_CHANGE",
      badgeLabel: "Приглашение",
      summary: `${actor.displayName} добавил сотрудника ${member.fullName} с ролью «${member.role}»`,
      targetId: member.memberId,
      occurredAt: "Только что",
    });

    return NextResponse.json({ member }, { status: 201 });
  }

  if (action === "sync_hris_now") {
    store.hrisConfig.lastSyncAt = "Только что";
    const queuedApps = store.applications.filter(
      (a) => a.currentStage === "OFFER_ACCEPTED"
    );
    for (const app of queuedApps) {
      app.currentStage = "HIRED";
      app.hrisSyncStatus = "SYNCED_1C";
      app.hrisDocumentNumber = `№ПР-00${Math.floor(420 + Math.random() * 400)}`;
      store.hrisConfig.lastTransferredSummary = `Последняя передача: Сотрудник ${app.candidateName} — Прием в штат • Только что • Документ ${app.hrisDocumentNumber}`;
    }

    store.hrisConfig.deliveries.unshift({
      deliveryId: `wh-del-${Math.floor(500 + Math.random() * 499)}`,
      direction: "OUTBOUND",
      eventType: "hris.sync.manual_trigger",
      subjectLabel:
        queuedApps.length > 0
          ? `Передано карточек принятых сотрудников: ${queuedApps.length}`
          : "Двусторонняя сверка кадровых статусов 1С:ЗУП КОРП",
      documentNumber: `№СВ-${Math.floor(100 + Math.random() * 899)}`,
      httpStatus: 200,
      status: "DELIVERED",
      attempts: 1,
      signatureValid: true,
      occurredAt: "Только что",
    });

    store.auditEvents.unshift({
      id: `aud-${crypto.randomUUID().slice(0, 8)}`,
      actorName: actor.displayName,
      actorInitials: actor.initials,
      actorRole: actor.role,
      category: "HRIS_SYNC",
      badgeLabel: "Синхронизация 1С",
      summary: `${actor.displayName} выполнил синхронизацию с «1С:Зарплата и управление персоналом (КОРП)» — ошибок: 0`,
      occurredAt: "Только что",
    });

    return NextResponse.json({ hrisConfig: store.hrisConfig });
  }

  if (action === "redrive_webhook") {
    const target = store.hrisConfig.deliveries.find(
      (d) => d.deliveryId === raw?.deliveryId
    );
    if (target) {
      target.status = "DELIVERED";
      target.httpStatus = 200;
      target.attempts += 1;
      target.occurredAt = "Только что (Redrive)";
    }
    return NextResponse.json({ hrisConfig: store.hrisConfig });
  }

  if (action === "rotate_signing_key") {
    const suffix = crypto.randomBytes(3).toString("hex");
    store.hrisConfig.signingKeyFingerprint = `whsec_sha256_${suffix}...a91f (Standard Webhooks HMAC-SHA256)`;
    store.auditEvents.unshift({
      id: `aud-${crypto.randomUUID().slice(0, 8)}`,
      actorName: actor.displayName,
      actorInitials: actor.initials,
      actorRole: actor.role,
      category: "SECURITY",
      badgeLabel: "Ротация ключа",
      summary: `${actor.displayName} выполнил ротацию криптографического ключа HMAC-SHA256 кадровых вебхуков`,
      occurredAt: "Только что",
    });
    return NextResponse.json({ hrisConfig: store.hrisConfig });
  }

  return NextResponse.json({ ok: true });
}

export async function PATCH(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user ?? getPersonaUser("COMPANY_ADMIN");
  const raw = await request.json().catch(() => ({}));

  if (raw?.action === "update_member_role") {
    const res = updateStoreCompanyMemberRole({
      memberId: String(raw.memberId),
      role: raw.role,
      status: raw.status,
      actor,
    });
    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "OWNER_INVARIANT", message: res.error } },
        { status: 409 }
      );
    }
    return NextResponse.json({ member: res.member });
  }

  if (raw?.action === "update_hris_settings") {
    if (typeof raw.exportOnOfferAccepted === "boolean") {
      store.hrisConfig.exportOnOfferAccepted = raw.exportOnOfferAccepted;
    }
    if (typeof raw.importHireConfirmation === "boolean") {
      store.hrisConfig.importHireConfirmation = raw.importHireConfirmation;
    }
    if (typeof raw.endpointUrl === "string" && raw.endpointUrl.startsWith("https://")) {
      store.hrisConfig.endpointUrl = raw.endpointUrl;
    }
    return NextResponse.json({ hrisConfig: store.hrisConfig });
  }

  if (raw?.action === "update_company_profile") {
    const company = store.companies[0];
    if (typeof raw.name === "string" && raw.name.trim()) company.name = raw.name.trim();
    if (typeof raw.description === "string") company.description = raw.description.trim();
    if (typeof raw.website === "string") company.website = raw.website.trim();
    if (typeof raw.headquarters === "string") company.headquarters = raw.headquarters.trim();
    return NextResponse.json({ company });
  }

  return NextResponse.json({ ok: true });
}
