import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { checkOfferEligibility } from "@/domain/policies";
import { createOfferSchema, stageTransitionSchema } from "@/domain/schemas";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import {
  getPersonaUser,
  getStore,
  transitionStoreApplication,
} from "@/server/store";

export async function GET(
  _request: NextRequest,
  { params }: { params: { id: string } }
) {
  const store = getStore();
  const application = store.applications.find(
    (a) => a.applicationId === params.id
  );
  if (!application) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Заявка не найдена" } },
      { status: 404 }
    );
  }

  const offer = store.offers.find(
    (o) =>
      o.applicationId === application.applicationId ||
      o.offerId === application.offerId
  );
  const conversation =
    store.conversations.find(
      (c) => c.applicationId === application.applicationId
    ) ?? store.conversations[0];
  const interview = store.interviews.find(
    (iv) =>
      iv.applicationId === application.applicationId ||
      iv.interviewId === application.interviewId
  );

  return NextResponse.json({
    application,
    offer,
    conversation,
    interview,
  });
}

export async function PATCH(
  request: NextRequest,
  { params }: { params: { id: string } }
) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const raw = await request.json().catch(() => ({}));
  const action = raw?.action as string | undefined;

  const application = store.applications.find(
    (a) => a.applicationId === params.id
  );
  if (!application) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Заявка не найдена" } },
      { status: 404 }
    );
  }

  if (action === "manager_approve") {
    const actor = session?.user ?? getPersonaUser("HIRING_MANAGER");
    application.managerApproved = true;
    application.managerApprovalNote = `Согласован руководителем (${actor.familyName} ✓)`;
    application.updatedAt = new Date().toISOString();

    store.auditEvents.unshift({
      id: `aud-${crypto.randomUUID().slice(0, 8)}`,
      actorName: actor.displayName,
      actorInitials: actor.initials,
      actorRole: actor.role,
      category: "APPROVAL",
      badgeLabel: "Согласование",
      summary: `${actor.displayName} утвердил анкету кандидата ${application.candidateName} для допуска к тех. интервью`,
      targetId: application.applicationId,
      occurredAt: "Только что",
    });

    return NextResponse.json({ application });
  }

  if (action === "create_offer") {
    const actor = session?.user ?? getPersonaUser("RECRUITER");
    const parsedOffer = createOfferSchema.safeParse(raw);
    if (!parsedOffer.success) {
      return NextResponse.json(
        {
          error: {
            code: "INVALID_ARGUMENT",
            message: parsedOffer.error.issues[0]?.message || "Проверьте условия оффера",
          },
        },
        { status: 400 }
      );
    }

    const appInterviews = store.interviews.filter(
      (iv) =>
        iv.applicationId === application.applicationId ||
        iv.interviewId === application.interviewId
    );
    const eligibility = checkOfferEligibility(
      application.currentStage,
      appInterviews
    );
    if (!eligibility.eligible) {
      return NextResponse.json(
        { error: { code: "OFFER_NOT_ELIGIBLE", message: eligibility.reason } },
        { status: 409 }
      );
    }

    const offerId = `off-${crypto.randomUUID().slice(0, 8)}`;
    const offerNumber = `OFF-2026-${Math.floor(905 + Math.random() * 90)}`;
    const now = new Date().toISOString();
    const offer = {
      offerId,
      offerNumber,
      applicationId: application.applicationId,
      vacancyId: application.vacancyId,
      candidateId: application.candidateId,
      positionTitle: parsedOffer.data.positionTitle,
      companyName: application.companyName,
      department: parsedOffer.data.department,
      salaryNet: parsedOffer.data.salaryNet,
      currency: "RUB",
      workFormatLabel: parsedOffer.data.workFormatLabel,
      startDate: parsedOffer.data.startDate,
      expiresAt: "25 декабря 2026 г.",
      benefits: [
        "ДМС со стоматологией",
        "Годовой бонус до 20%",
        "Техника Apple / ThinkPad",
        "Обучение за счет компании",
      ],
      signedPdfFilename: `Offer_${offerNumber}.pdf`,
      signedPdfSizeLabel: "1.4 МБ",
      digitalSignatureVerified: true,
      managerApproved: true,
      status: "SENT" as const,
      createdAt: now,
      updatedAt: now,
    };

    store.offers.unshift(offer);
    application.offerId = offerId;

    if (application.currentStage === "INTERVIEW") {
      transitionStoreApplication({
        applicationId: application.applicationId,
        toStage: "OFFER_PENDING",
        actor,
        reason: `Сформирован и отправлен цифровой оффер № ${offerNumber}`,
      });
    }

    return NextResponse.json({ application, offer });
  }

  if (action === "accept_offer" || action === "decline_offer") {
    const actor = session?.user ?? getPersonaUser("CANDIDATE");
    const offer = store.offers.find(
      (o) =>
        o.applicationId === application.applicationId ||
        o.offerId === application.offerId
    );
    if (offer) {
      offer.status = action === "accept_offer" ? "ACCEPTED" : "DECLINED";
      offer.updatedAt = new Date().toISOString();
    }

    const res = transitionStoreApplication({
      applicationId: application.applicationId,
      toStage: action === "accept_offer" ? "OFFER_ACCEPTED" : "INTERVIEW",
      actor,
      reason:
        action === "accept_offer"
          ? "Кандидат принял предложение о работе — инициирована передача карточки в 1С:ЗУП"
          : "Кандидат отклонил текущие условия оффера — возврат на согласование условий",
    });

    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "CONFLICT", message: res.error } },
        { status: 409 }
      );
    }

    return NextResponse.json({ application: res.application, offer });
  }

  if (action === "withdraw") {
    const actor = session?.user ?? getPersonaUser("CANDIDATE");
    const res = transitionStoreApplication({
      applicationId: application.applicationId,
      toStage: "WITHDRAWN",
      actor,
      reason: "Соискатель отозвал свой отклик",
    });
    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "CONFLICT", message: res.error } },
        { status: 409 }
      );
    }
    const conv = store.conversations.find(
      (c) => c.applicationId === application.applicationId
    );
    if (conv) conv.readOnly = true;
    return NextResponse.json({ application: res.application });
  }

  // Standard FSM stage transition from Kanban board
  const actor = session?.user ?? getPersonaUser("RECRUITER");
  const parsed = stageTransitionSchema.safeParse(raw);
  if (!parsed.success) {
    return NextResponse.json(
      {
        error: {
          code: "INVALID_ARGUMENT",
          message: parsed.error.issues[0]?.message || "Укажите параметры перехода этапа",
        },
      },
      { status: 400 }
    );
  }

  const res = transitionStoreApplication({
    applicationId: application.applicationId,
    toStage: parsed.data.toStage,
    actor,
    reason: parsed.data.reason,
    rejectCode: parsed.data.rejectCode,
    interviewDateLabel: parsed.data.interviewDateLabel,
    meetingFormat: parsed.data.meetingFormat,
    interviewers: parsed.data.interviewers,
    comment: parsed.data.comment,
  });

  if (!res.ok) {
    return NextResponse.json(
      { error: { code: "FSM_CONFLICT", message: res.error } },
      { status: 409 }
    );
  }

  return NextResponse.json({ application: res.application });
}
