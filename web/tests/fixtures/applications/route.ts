
import { denied, canReadApplication, interviewView } from "../access";
import { hiringMetrics } from "@/domain/hiring-metrics";
import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { calculateVacancyMatchScore } from "@/domain/policies";
import { getServerSession, verifyCsrfRequest } from "../session";
import { getStore } from "../store";

async function handleGET(request: NextRequest) {
  const store = getStore();
  const session = getServerSession();
  const { searchParams } = new URL(request.url);
  const scope = searchParams.get("scope") || "all";
  const vacancyId = searchParams.get("vacancyId") || "";

  const user = session?.user;
  if (
    !user ||
    (scope === "candidate" && user.role !== "CANDIDATE") ||
    user.role === "COMPANY_ADMIN"
  )
    return denied();
  const items = store.applications.filter(
    (a) =>
      canReadApplication(user, a) && (!vacancyId || a.vacancyId === vacancyId),
  );
  if (scope === "analytics") {
    if (user.role !== "RECRUITER") return denied();
    return NextResponse.json(
      hiringMetrics(
        items,
        store.vacancies.filter((v) => v.companyId === user.companyId),
        store.offers,
        store.conversations,
      ),
    );
  }
  const ids = new Set(items.map((a) => a.applicationId));

  return NextResponse.json({
    applications: items.map((a) => ({
      ...a,
      resumeDownloadable: Boolean(
        a.resumeId &&
        (store.files?.has(a.resumeId) || store.objects?.has(a.resumeId)),
      ),
    })),
    offers: store.offers.filter((o) => ids.has(o.applicationId)),
    interviews: store.interviews
      .filter((i) => ids.has(i.applicationId))
      .map((i) => interviewView(user, i)),
    vacancies: store.vacancies.filter((v) =>
      user.role === "CANDIDATE"
        ? items.some((a) => a.vacancyId === v.vacancyId)
        : v.companyId === user.companyId,
    ),
  });
}

async function handlePOST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user;
  const candidate = store.candidates.find(
    (c) => c.candidateId === actor?.candidateId,
  );
  if (actor?.role !== "CANDIDATE" || !candidate)
    return NextResponse.json(
      { error: { message: "Для отклика войдите как соискатель" } },
      { status: 403 },
    );
  const raw = await request.json().catch(() => ({}));

  const vacancy = store.vacancies.find((v) => v.vacancyId === raw?.vacancyId);
  if (!vacancy) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Вакансия не найдена" } },
      { status: 404 },
    );
  }

  if (vacancy.status !== "VACANCY_STATUS_PUBLISHED")
    return NextResponse.json(
      { error: { message: "Вакансия закрыта для откликов" } },
      { status: 409 },
    );
  const existing = store.applications.find(
    (a) =>
      a.vacancyId === vacancy.vacancyId &&
      a.candidateId === candidate.candidateId &&
      a.currentStage !== "WITHDRAWN",
  );
  if (existing) {
    return NextResponse.json({
      application: existing,
      alreadyApplied: true,
    });
  }

  if (
    raw?.resumeId &&
    !candidate.resumes.some((r) => r.resumeId === raw.resumeId)
  )
    return denied("Резюме не найдено", 404);
  const chosenResume =
    candidate.resumes.find((r) => r.resumeId === raw?.resumeId) ??
    candidate.resumes.find((r) => r.isPrimary) ??
    candidate.resumes[0];

  if (!candidate.contactsUnlockedForCompanyIds.includes(vacancy.companyId)) {
    candidate.contactsUnlockedForCompanyIds.push(vacancy.companyId);
  }

  const appId = `app-${crypto.randomUUID().slice(0, 8)}`;
  const now = new Date().toISOString();
  const created = {
    applicationId: appId,
    applicationCode: `#APP-2026-${Math.floor(520 + Math.random() * 450)}`,
    vacancyId: vacancy.vacancyId,
    vacancyTitle: vacancy.title,
    companyId: vacancy.companyId,
    companyName: vacancy.companyName,
    department: vacancy.department,
    candidateId: candidate.candidateId,
    candidateName: candidate.displayName,
    candidateInitials: candidate.initials,
    candidateHeadline: candidate.headline,
    candidateExperienceYears: candidate.totalExperienceYears,
    candidateSkills: candidate.skills.slice(0, 4).map((s) => s.displayName),
    resumeId: chosenResume?.resumeId,
    resumeFilename: chosenResume?.title,
    source: "Отклик с сайта • Только что",
    currentStage: "APPLIED" as const,
    matchScore: calculateVacancyMatchScore(candidate, vacancy),
    waitingHours: 0,
    managerApproved: false,
    transitions: [
      {
        id: `tr-${crypto.randomUUID().slice(0, 8)}`,
        applicationId: appId,
        fromStage: null,
        toStage: "APPLIED" as const,
        actorId: actor.id,
        actorName: actor.displayName,
        actorRole: actor.role,
        reason: raw?.coverLetter
          ? `Отклик кандидата: ${String(raw.coverLetter).slice(0, 200)}`
          : "Подан отклик через публичный каталог вакансий",
        occurredAt: now,
      },
    ],
    appliedAt: now,
    updatedAt: now,
  };

  store.applications.unshift(created);
  store.notifications.unshift({
    id: crypto.randomUUID(),
    recipientRole: "RECRUITER",
    companyId: vacancy.companyId,
    category: "APPLICATION",
    title: "Новый отклик",
    body: candidate.displayName + " • " + vacancy.title,
    href: "/recruiter/pipeline",
    createdAt: now,
    read: false,
  });
  vacancy.applicationsCount += 1;

  store.conversations.unshift({
    conversationId: `conv-${appId}`,
    contextType: "APPLICATION",
    applicationId: appId,
    vacancyTitle: vacancy.title,
    companyName: vacancy.companyName,
    participantName: vacancy.authorName,
    participantInitials: "ЕР",
    participantSubtitle: "Ведущий IT-рекрутер • Ответ в течение 24 ч",
    participantOnline: true,
    readOnly: false,
    unreadCount: 0,
    updatedAt: now,
    messages: [
      {
        messageId: `msg-${crypto.randomUUID().slice(0, 8)}`,
        conversationId: `conv-${appId}`,
        senderId: vacancy.authorId,
        senderName: vacancy.authorName,
        senderInitials: "ЕР",
        senderRole: "RECRUITER",
        automatic: true,
        body: `Здравствуйте, ${candidate.givenName}! Ваш отклик на вакансию «${vacancy.title}» зарегистрирован. Мы дадим развёрнутый ответ в течение 24 часов.`,
        reactions: [],
        readByRecipient: false,
        createdAt: now,
      },
    ],
  });

  return NextResponse.json({ application: created }, { status: 201 });
}

export const GET = handleGET;

export const POST = handlePOST;
