
import { denied } from "../../access";
import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import {
  calculateVacancyMatchScore,
  maskCandidateContacts,
} from "@/domain/policies";
import { getServerSession, verifyCsrfRequest } from "../../session";
import { getStore } from "../../store";

async function handleGET(
  request: NextRequest,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const store = getStore();
  const session = getServerSession();
  const viewerCompanyId = session?.user?.companyId;
  const { searchParams } = new URL(request.url);
  const vacancyId = searchParams.get("vacancyId") || "vac-go-senior";

  const candidate = store.candidates.find((c) => c.candidateId === params.id);
  if (!candidate) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Кандидат не найден" } },
      { status: 404 },
    );
  }

  const viewer = session?.user;
  if (
    !viewer ||
    (viewer.candidateId !== candidate.candidateId &&
      (!viewerCompanyId ||
        !["HIRING_MANAGER", "RECRUITER"].includes(viewer.role) ||
        (candidate.visibility !== "PROFILE_VISIBILITY_RECRUITERS" &&
          !store.applications.some(
            (a) =>
              a.candidateId === candidate.candidateId &&
              a.companyId === viewerCompanyId,
          ))))
  )
    return denied();
  const targetVacancy =
    store.vacancies.find(
      (v) =>
        v.vacancyId === vacancyId &&
        v.status === "VACANCY_STATUS_PUBLISHED" &&
        (!viewerCompanyId || viewerCompanyId === v.companyId),
    ) ??
    store.vacancies.find(
      (v) =>
        v.status === "VACANCY_STATUS_PUBLISHED" &&
        v.companyId === viewerCompanyId,
    );
  const isSelf =
    session?.user?.candidateId === candidate.candidateId &&
    searchParams.get("preview") !== "employer";
  const masked = maskCandidateContacts(candidate, viewerCompanyId, isSelf);

  return NextResponse.json({
    candidate: {
      ...candidate,
      contactsUnlockedForCompanyIds: undefined,
      resumes: undefined,
      identityId: undefined,
      phone: masked.phone,
      email: masked.email,
      telegram: masked.telegram,
      github: masked.github,
      contactsUnlocked: masked.unlocked,
      shortlisted: Boolean(
        viewerCompanyId &&
        targetVacancy?.companyId === viewerCompanyId &&
        store.shortlists?.get(vacancyId)?.has(candidate.candidateId),
      ),
      matchScore: targetVacancy
        ? calculateVacancyMatchScore(candidate, targetVacancy)
        : 0,
      matchedVacancy: targetVacancy,
    },
    vacancies: store.vacancies.filter(
      (v) =>
        v.status === "VACANCY_STATUS_PUBLISHED" &&
        v.companyId === viewerCompanyId,
    ),
  });
}

async function handlePOST(
  request: NextRequest,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user;
  if (actor?.role !== "RECRUITER" || !actor.companyId) {
    return NextResponse.json(
      { error: { message: "Войдите как рекрутер компании" } },
      { status: 403 },
    );
  }
  const raw = await request.json().catch(() => ({}));
  const action = raw?.action as string | undefined;

  const candidate = store.candidates.find((c) => c.candidateId === params.id);
  if (!candidate) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Кандидат не найден" } },
      { status: 404 },
    );
  }

  if (
    candidate.visibility !== "PROFILE_VISIBILITY_RECRUITERS" &&
    !store.applications.some(
      (a) =>
        a.companyId === actor.companyId &&
        a.candidateId === candidate.candidateId,
    )
  )
    return denied();
  if (
    action === "invite_to_vacancy" ||
    action === "shortlist" ||
    action === "remove_shortlist"
  ) {
    const vacancy = store.vacancies.find(
      (v) =>
        v.vacancyId === raw?.vacancyId &&
        v.companyId === actor.companyId &&
        v.status === "VACANCY_STATUS_PUBLISHED",
    );
    if (!vacancy)
      return NextResponse.json(
        { error: { message: "Выберите открытую вакансию своей компании" } },
        { status: 400 },
      );

    if (action !== "invite_to_vacancy") {
      const lists = (store.shortlists ??= new Map<string, Set<string>>());
      const list = lists.get(vacancy.vacancyId) ?? new Set<string>();
      const add = action === "shortlist";
      if (add) list.add(candidate.candidateId);
      else list.delete(candidate.candidateId);
      lists.set(vacancy.vacancyId, list);
      return NextResponse.json({
        ok: true,
        message: add
          ? "Кандидат добавлен в шорт-лист"
          : "Кандидат удалён из шорт-листа",
      });
    }

    store.notifications.unshift({
      id: `notif-${crypto.randomUUID().slice(0, 8)}`,
      recipientRole: "CANDIDATE",
      contactRequest: {
        candidateId: candidate.candidateId,
        companyId: actor.companyId,
        status: "pending",
      },
      title: `Приглашение на вакансию «${vacancy.title}»`,
      body: `Рекрутер ${actor.displayName} (${vacancy.companyName}) пригласил вас рассмотреть вакансию.`,
      category: "APPLICATION",
      href: `/vacancies/${vacancy.vacancyId}`,
      read: false,
      createdAt: "Только что",
    });

    store.auditEvents.unshift({
      companyId: actor.companyId,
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
      contactRequest: {
        candidateId: candidate.candidateId,
        companyId: actor.companyId,
        status: "pending",
      },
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

export const GET = handleGET;

export const POST = handlePOST;
