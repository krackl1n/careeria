import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { calculateVacancyMatchScore } from "@/domain/policies";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import { getPersonaUser, getStore } from "@/server/store";

export async function GET(request: NextRequest) {
  const store = getStore();
  const session = getServerSession();
  const { searchParams } = new URL(request.url);
  const scope = searchParams.get("scope") || "all";
  const vacancyId = searchParams.get("vacancyId") || "";

  let items = [...store.applications];

  if (scope === "candidate") {
    const candId = session?.user?.candidateId || "cand-sokolov";
    items = items.filter((a) => a.candidateId === candId);
  } else if (vacancyId) {
    items = items.filter((a) => a.vacancyId === vacancyId);
  }

  return NextResponse.json({
    applications: items,
    offers: store.offers,
    interviews: store.interviews,
    vacancies: store.vacancies,
  });
}

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user ?? getPersonaUser("CANDIDATE");
  const raw = await request.json().catch(() => ({}));

  const vacancy = store.vacancies.find((v) => v.vacancyId === raw?.vacancyId);
  if (!vacancy) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Вакансия не найдена" } },
      { status: 404 }
    );
  }

  const candidate =
    store.candidates.find((c) => c.candidateId === (actor.candidateId || "cand-sokolov")) ??
    store.candidates[0];

  const existing = store.applications.find(
    (a) =>
      a.vacancyId === vacancy.vacancyId &&
      a.candidateId === candidate.candidateId &&
      a.currentStage !== "WITHDRAWN"
  );
  if (existing) {
    return NextResponse.json({
      application: existing,
      alreadyApplied: true,
    });
  }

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
        senderId: "usr-rec-romanova",
        senderName: vacancy.authorName,
        senderInitials: "ЕР",
        senderRole: "RECRUITER",
        body: `Здравствуйте, ${candidate.givenName}! Ваш отклик на вакансию «${vacancy.title}» зарегистрирован. Мы дадим развёрнутый ответ в течение 24 часов.`,
        reactions: [],
        readByRecipient: false,
        createdAt: now,
      },
    ],
  });

  return NextResponse.json({ application: created }, { status: 201 });
}
