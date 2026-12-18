
import { denied, canReadApplication, interviewView } from "../../access";
import { digest, readFile } from "../../objects";
import type { JobOffer } from "@/domain/types";
import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { checkOfferEligibility } from "@/domain/policies";
import { createOfferSchema, stageTransitionSchema } from "@/domain/schemas";
import { getServerSession, verifyCsrfRequest } from "../../session";
import {
  getStore,
  appendStoreChatMessage,
  transitionStoreApplication,
} from "../../store";

async function handleGET(
  _request: NextRequest,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const store = getStore();
  const application = store.applications.find(
    (a) => a.applicationId === params.id,
  );
  if (!application) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Заявка не найдена" } },
      { status: 404 },
    );
  }

  const viewer = getServerSession()?.user;
  if (!viewer || !canReadApplication(viewer, application)) return denied();
  const offer = store.offers.find(
    (o) =>
      o.applicationId === application.applicationId &&
      o.offerId === application.offerId,
  );
  const conversation = store.conversations.find(
    (c) => c.applicationId === application.applicationId,
  );
  const interview = store.interviews.find(
    (iv) =>
      iv.applicationId === application.applicationId &&
      iv.interviewId === application.interviewId,
  );

  return NextResponse.json({
    application,
    offer,
    conversation,
    interview: interview && interviewView(viewer, interview),
  });
}

async function handlePATCH(
  request: NextRequest,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const raw = await request.json().catch(() => ({}));
  const action = raw?.action as string | undefined;

  const application = store.applications.find(
    (a) => a.applicationId === params.id,
  );
  if (!application) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Заявка не найдена" } },
      { status: 404 },
    );
  }

  const actor = session?.user;
  if (!actor || !canReadApplication(actor, application)) return denied();
  const candidateAction = [
    "accept_offer",
    "decline_offer",
    "withdraw",
    "confirm_slot",
    "decline_slot",
  ].includes(action ?? "");
  const managerAction =
    action === "manager_approve" ||
    (!action && raw?.toStage === "REJECTED" && actor.role === "HIRING_MANAGER");
  if (
    actor.role !==
    (candidateAction
      ? "CANDIDATE"
      : managerAction
        ? "HIRING_MANAGER"
        : "RECRUITER")
  )
    return denied();
  const conv = store.conversations.find(
    (c) => c.applicationId === application.applicationId,
  );
  const postMessage = (body: string) =>
    conv &&
    appendStoreChatMessage({
      conversationId: conv.conversationId,
      sender: actor,
      body,
    });
  if (action === "reschedule") {
    const iv = store.interviews.find(
      (i) =>
        i.applicationId === application.applicationId &&
        i.interviewId === raw.interviewId &&
        i.interviewId === application.interviewId,
    );
    if (
      !iv ||
      iv.status !== "SCHEDULED" ||
      application.currentStage !== "INTERVIEW" ||
      !conv ||
      conv.readOnly
    )
      return denied("Встречу нельзя перенести", 409);
    const time = Date.parse(raw.scheduledAt);
    if (!Number.isFinite(time) || time <= Date.now())
      return denied("Выберите время в будущем", 400);
    iv.scheduledAt = new Date(time).toISOString();
    iv.confirmation = "PENDING";
    const label =
      new Date(time).toLocaleString("ru-RU", {
        timeZone: "Europe/Moscow",
        dateStyle: "medium",
        timeStyle: "short",
      }) + " МСК";
    application.nextInterviewLabel = label;
    for (const msg of conv.messages)
      if (msg.interviewWidget?.interviewId === iv.interviewId)
        delete msg.interviewWidget;
    const invitation = postMessage(
      "Предлагаю новое время встречи. Подтвердите его в чате.",
    );
    if (invitation?.message)
      invitation.message.interviewWidget = {
        interviewId: iv.interviewId,
        scheduledLabel: label,
        completed: false,
      };
    store.notifications.unshift({
      id: crypto.randomUUID(),
      recipientRole: "CANDIDATE",
      candidateId: application.candidateId,
      category: "INTERVIEW",
      title: "Перенос встречи",
      body: label,
      read: false,
      createdAt: new Date().toISOString(),
      href: "/candidate/applications/" + application.applicationId,
    });
    return NextResponse.json({ scheduledAt: iv.scheduledAt });
  }
  if (action === "confirm_slot" || action === "decline_slot") {
    const iv = store.interviews.find(
      (i) =>
        i.applicationId === application.applicationId &&
        i.interviewId === raw.interviewId &&
        i.interviewId === application.interviewId,
    );
    if (
      !iv ||
      iv.scheduledAt !== raw.scheduledAt ||
      iv.confirmation !== "PENDING" ||
      iv.status !== "SCHEDULED" ||
      application.currentStage !== "INTERVIEW"
    )
      return denied("Приглашение больше не активно", 409);
    const accept = action === "confirm_slot";
    if (accept && Date.parse(iv.scheduledAt) <= Date.now())
      return denied("Время встречи прошло", 409);
    iv.confirmation = accept ? "CONFIRMED" : "DECLINED";
    const body =
      (accept ? "Время подтверждено" : "Прошу предложить другое время") +
      " • " +
      application.nextInterviewLabel;
    postMessage(body);
    store.notifications.unshift({
      id: crypto.randomUUID(),
      recipientRole: "RECRUITER",
      companyId: application.companyId,
      category: "INTERVIEW",
      title: application.candidateName,
      body,
      read: false,
      createdAt: new Date().toISOString(),
      href: "/recruiter/calendar",
    });
    return NextResponse.json({ confirmation: iv.confirmation });
  }
  if (action === "manager_approve") {
    if (
      !["SCREENING", "TECH_ASSESSMENT"].includes(application.currentStage) ||
      application.managerApproved
    )
      return denied("Заявка не ожидает согласования", 409);
    store.notifications.unshift({
      id: crypto.randomUUID(),
      recipientRole: "RECRUITER",
      companyId: application.companyId,
      category: "APPLICATION",
      title: "Согласован допуск к интервью",
      body: application.candidateName,
      read: false,
      createdAt: new Date().toISOString(),
      href: "/recruiter/pipeline",
    });
    application.managerApproved = true;
    application.managerApprovalNote = `Согласован руководителем (${actor.familyName} ✓)`;
    application.updatedAt = new Date().toISOString();

    store.auditEvents.unshift({
      companyId: actor.companyId,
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
    if (
      !application.managerApproved ||
      application.currentStage !== "INTERVIEW"
    )
      return denied("Оффер недоступен на этом этапе", 409);
    const parsedOffer = createOfferSchema.safeParse(raw);
    if (!parsedOffer.success) {
      return NextResponse.json(
        {
          error: {
            code: "INVALID_ARGUMENT",
            message:
              parsedOffer.error.issues[0]?.message ||
              "Проверьте условия оффера",
          },
        },
        { status: 400 },
      );
    }

    if (
      !/^\d{4}-\d{2}-\d{2}$/.test(parsedOffer.data.startDate) ||
      !Number.isFinite(Date.parse(parsedOffer.data.startDate)) ||
      parsedOffer.data.startDate < new Date().toISOString().slice(0, 10)
    )
      return denied("Проверьте дату выхода", 400);
    const appInterviews = store.interviews.filter(
      (iv) =>
        iv.applicationId === application.applicationId &&
        iv.interviewId === application.interviewId,
    );
    const eligibility = checkOfferEligibility(
      application.currentStage,
      appInterviews,
    );
    if (!eligibility.eligible) {
      return NextResponse.json(
        { error: { code: "OFFER_NOT_ELIGIBLE", message: eligibility.reason } },
        { status: 409 },
      );
    }

    const offerId = `off-${crypto.randomUUID().slice(0, 8)}`;
    const offerNumber = `OFF-${new Date().getFullYear()}-${offerId.slice(4).toUpperCase()}`;
    const now = new Date().toISOString();
    const offer: JobOffer = {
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
      expiresAt: new Date(Date.now() + 7 * 86400000).toLocaleDateString(
        "ru-RU",
      ),
      benefits:
        store.vacancies.find((v) => v.vacancyId === application.vacancyId)
          ?.conditions ?? [],
      digitalSignatureVerified: false,
      managerApproved: true,
      status: "SENT" as const,
      createdAt: now,
      updatedAt: now,
    };

    const result = transitionStoreApplication({
      applicationId: application.applicationId,
      toStage: "OFFER_PENDING",
      actor,
      reason: "Отправлен оффер № " + offerNumber,
    });
    if (!result.ok) return denied(result.error, 409);
    store.offers.unshift(offer);
    application.offerId = offerId;
    postMessage(
      "Предложение о работе № " + offerNumber + " доступно в карточке отклика.",
    );
    return NextResponse.json({ application, offer });
  }

  if (action === "accept_offer" || action === "decline_offer") {
    const offer = store.offers.find(
      (o) =>
        o.applicationId === application.applicationId &&
        o.offerId === application.offerId,
    );
    if (
      !offer ||
      offer.status !== "SENT" ||
      application.currentStage !== "OFFER_PENDING"
    )
      return denied("Оффер больше не ожидает ответа", 409);
    if (offer.signedPdfSha256) {
      if (Date.now() >= Date.parse(offer.createdAt) + 7 * 86400000)
        return denied("Срок действия оффера истёк", 409);
      const file = await readFile(store, offer.offerId);
      if (
        !file ||
        digest(Buffer.from(await file.arrayBuffer())) !== offer.signedPdfSha256
      )
        return denied("Не удалось проверить документ", 409);
    }
    const res = transitionStoreApplication({
      applicationId: application.applicationId,
      toStage: action === "accept_offer" ? "OFFER_ACCEPTED" : "INTERVIEW",
      actor,
      reason:
        action === "accept_offer"
          ? "Кандидат принял предложение о работе"
          : "Кандидат отклонил текущие условия оффера — возврат на согласование условий",
    });

    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "CONFLICT", message: res.error } },
        { status: 409 },
      );
    }

    offer.status = action === "accept_offer" ? "ACCEPTED" : "DECLINED";
    offer.updatedAt = new Date().toISOString();
    postMessage(
      action === "accept_offer"
        ? "Принимаю предложение о работе"
        : "Отклоняю предложение о работе",
    );
    return NextResponse.json({ application: res.application, offer });
  }

  if (action === "withdraw") {
    if (application.currentStage === "OFFER_ACCEPTED")
      return denied("Оффер уже принят", 409);
    const res = transitionStoreApplication({
      applicationId: application.applicationId,
      toStage: "WITHDRAWN",
      actor,
      reason: "Соискатель отозвал свой отклик",
    });
    if (!res.ok) {
      return NextResponse.json(
        { error: { code: "CONFLICT", message: res.error } },
        { status: 409 },
      );
    }
    const conv = store.conversations.find(
      (c) => c.applicationId === application.applicationId,
    );
    if (conv) conv.readOnly = true;
    return NextResponse.json({ application: res.application });
  }

  // Standard FSM stage transition from Kanban board
  const parsed = stageTransitionSchema.safeParse(raw);
  if (!parsed.success) {
    return NextResponse.json(
      {
        error: {
          code: "INVALID_ARGUMENT",
          message:
            parsed.error.issues[0]?.message ||
            "Укажите параметры перехода этапа",
        },
      },
      { status: 400 },
    );
  }

  if (
    application.currentStage === "OFFER_ACCEPTED" ||
    action ||
    ["OFFER_PENDING", "OFFER_ACCEPTED", "HIRED", "WITHDRAWN"].includes(
      parsed.data.toStage,
    )
  )
    return denied("Для перехода требуется отдельное решение", 409);
  const res = transitionStoreApplication({
    applicationId: application.applicationId,
    toStage: parsed.data.toStage,
    actor,
    reason: parsed.data.reason,
    rejectCode: parsed.data.rejectCode,
    scheduledAt: parsed.data.scheduledAt,
    notifyCandidate: parsed.data.notifyCandidate,
    notifyManager: parsed.data.notifyManager,
    meetingFormat: parsed.data.meetingFormat,
    interviewers: parsed.data.interviewers,
    comment: parsed.data.comment,
  });

  if (!res.ok) {
    return NextResponse.json(
      { error: { code: "FSM_CONFLICT", message: res.error } },
      { status: 409 },
    );
  }

  return NextResponse.json({ application: res.application });
}

export const GET = handleGET;

export const PATCH = handlePATCH;
