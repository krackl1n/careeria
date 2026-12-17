import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import {
  calculateVacancyMatchScore,
  maskCandidateContacts,
} from "@/domain/policies";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import { getPersonaUser, getStore } from "@/server/store";

export async function GET(
  request: NextRequest,
  { params }: { params: { id: string } }
) {
  const store = getStore();
  const session = getServerSession();
  const viewerCompanyId = session?.user?.companyId || "comp-careeria";
  const { searchParams } = new URL(request.url);
  const vacancyId = searchParams.get("vacancyId") || "vac-go-senior";

  const candidate = store.candidates.find((c) => c.candidateId === params.id);
  if (!candidate) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Кандидат не найден" } },
      { status: 404 }
    );
  }

  const targetVacancy =
    store.vacancies.find((v) => v.vacancyId === vacancyId) ?? store.vacancies[0];
  const isSelf = session?.user?.candidateId === candidate.candidateId;
  const masked = maskCandidateContacts(candidate, viewerCompanyId, isSelf);

  return NextResponse.json({
    candidate: {
      ...candidate,
      phone: masked.phone,
      email: masked.email,
      telegram: masked.telegram,
      github: masked.github,
      contactsUnlocked: masked.unlocked,
      matchScore: targetVacancy
        ? calculateVacancyMatchScore(candidate, targetVacancy)
        : 95,
      matchedVacancy: targetVacancy,
    },
    vacancies: store.vacancies.filter(
      (v) => v.status === "VACANCY_STATUS_PUBLISHED"
    ),
  });
}

export async function POST(
  request: NextRequest,
  { params }: { params: { id: string } }
) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user ?? getPersonaUser("RECRUITER");
  const raw = await request.json().catch(() => ({}));
  const action = raw?.action as string | undefined;

  const candidate = store.candidates.find((c) => c.candidateId === params.id);
  if (!candidate) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Кандидат не найден" } },
      { status: 404 }
    );
  }

  if (action === "invite_to_vacancy") {
    const vacancy =
      store.vacancies.find((v) => v.vacancyId === raw?.vacancyId) ??
      store.vacancies[0];
    const companyId = actor.companyId || vacancy.companyId;

    if (!candidate.contactsUnlockedForCompanyIds.includes(companyId)) {
      candidate.contactsUnlockedForCompanyIds.push(companyId);
    }

    store.notifications.unshift({
      id: `notif-${crypto.randomUUID().slice(0, 8)}`,
      recipientRole: "CANDIDATE",
      title: `Приглашение на вакансию «${vacancy.title}»`,
      body: `Рекрутер ${actor.displayName} (${vacancy.companyName}) пригласил вас рассмотреть вакансию.`,
      category: "APPLICATION",
      href: `/vacancies/${vacancy.vacancyId}`,
      read: false,
      createdAt: "Только что",
    });

    store.auditEvents.unshift({
      id: `aud-${crypto.randomUUID().slice(0, 8)}`,
      actorName: actor.displayName,
      actorInitials: actor.initials,
      actorRole: actor.role,
      category: "STAGE_CHANGE",
      badgeLabel: "Инвайт в базе",
      summary: `${actor.displayName} отправил(а) приглашение на вакансию «${vacancy.title}» кандидату ${candidate.displayName}`,
      targetId: candidate.candidateId,
      occurredAt: "Только что",
    });

    return NextResponse.json({
      ok: true,
      message: `Приглашение на вакансию «${vacancy.title}» отправлено соискателю.`,
    });
  }

  if (action === "request_contacts") {
    store.notifications.unshift({
      id: `notif-${crypto.randomUUID().slice(0, 8)}`,
      recipientRole: "CANDIDATE",
      title: "Запрос на открытие контактных данных (152-ФЗ)",
      body: `${actor.companyName || "Работодатель"} запрашивает разрешение на просмотр ваших прямых контактов.`,
      category: "SYSTEM",
      href: "/candidate/profile",
      read: false,
      createdAt: "Только что",
    });
    return NextResponse.json({
      ok: true,
      message:
        "Запрос на раскрытие контактов отправлен кандидату согласно политике 152-ФЗ.",
    });
  }

  return NextResponse.json({ ok: true });
}
