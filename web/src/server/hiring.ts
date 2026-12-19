import { createHash } from "node:crypto";
import { z } from "zod";
import { candidateCard, downloadResumeVersion } from "./candidates";
import { interviewSummary, type InterviewRow } from "./interview";
import { NextRequest, NextResponse } from "next/server";
import type { JobApplication, JobOffer, SessionUser } from "@/domain/types";
import { api, GatewayError } from "./gateway";
import { getVacancy, listVacancies } from "./vacancies";
import { renderOffer } from "./offer-document";
import { stageTransitionSchema } from "@/domain/schemas";
import { hiringMetrics } from "@/domain/hiring-metrics";
const base = "/api/v1/hiring/applications";
type Row = {
  submissionRevision?: string;
  vacancyTitle?: string;
  companyId?: string;
  companyName?: string;
  reviewStatus?: JobApplication["reviewStatus"];
  reviewVacancyTitle?: string;
  resumeId?: string;
  resumeVersionId?: string;
  resumeTitle?: string;
  coverLetter?: string;
  id: string;
  vacancyId: string;
  candidateId: string;
  currentStage: string;
  version: string;
  createdAt: string;
  updatedAt: string;
};
type Offer = {
  id: string;
  compensation: string;
  grade: string;
  version: string;
  status: string;
  currency: string;
  expiresAt: string;
  createdAt: string;
  updatedAt: string;
};
function application(row: Row, user: SessionUser): JobApplication {
  const mine = user.candidateId === row.candidateId;
  return {
    applicationId: row.id,
    resumeId: row.resumeId || undefined,
    resumeVersionId: row.resumeVersionId || undefined,
    resumeFilename: row.resumeTitle || undefined,
    resumeDownloadable:
      !!row.resumeVersionId && row.currentStage !== "PIPELINE_STAGE_WITHDRAWN",
    coverLetter: row.coverLetter || undefined,
    applicationCode: row.id.slice(0, 8),
    vacancyId: row.vacancyId,
    submissionRevision: row.submissionRevision,
    vacancyTitle:
      row.vacancyTitle || row.reviewVacancyTitle || "Вакансия недоступна",
    companyId: row.companyId || user.companyId || "",
    companyName: row.companyName || user.companyName || "",
    department: "",
    candidateId: row.candidateId,
    candidateName: mine ? user.displayName : "Соискатель",
    candidateInitials: mine ? user.initials : "",
    candidateHeadline: "",
    candidateExperienceYears: 0,
    candidateSkills: [],
    source: "",
    currentStage: row.currentStage.replace(
      /^PIPELINE_STAGE_/,
      "",
    ) as JobApplication["currentStage"],
    matchScore: 0,
    waitingHours: Math.max(
      0,
      Math.floor((Date.now() - Date.parse(row.updatedAt)) / 3600000),
    ),
    reviewStatus: row.reviewStatus || undefined,
    managerApproved: row.reviewStatus === "APPROVED",
    transitions: [],
    appliedAt: row.createdAt,
    updatedAt: row.updatedAt,
  };
}
async function addCandidate(app: JobApplication, token: string) {
  try {
    const card = await candidateCard(app.candidateId, token);
    app.candidateName = card.displayName;
    app.candidateInitials = card.initials;
    app.candidateHeadline = card.headline || "";
    app.candidateSkills = card.skills.map((skill) => skill.displayName);
  } catch (error) {
    if (!(error instanceof GatewayError && [403, 404].includes(error.status)))
      throw error;
    app.candidateName = "Соискатель";
  }
}
async function offerFor(app: JobApplication, token: string) {
  const { offer: o } = await api<{ offer: Offer }>(
    base + "/" + app.applicationId + "/offer",
    token,
  );
  const offer: JobOffer = {
    offerId: o.id,
    offerNumber:
      "OFF-" +
      createHash("sha256")
        .update(o.id)
        .digest("hex")
        .slice(0, 12)
        .toUpperCase(),
    applicationId: app.applicationId,
    candidateId: app.candidateId,
    vacancyId: app.vacancyId,
    companyName: app.companyName,
    positionTitle: app.vacancyTitle + " · " + o.grade,
    department: "",
    salaryNet: Number(o.compensation),
    currency: o.currency,
    workFormatLabel: "",
    startDate: "",
    expiresAt: o.expiresAt,
    benefits: [],
    status: o.status.replace(/^OFFER_STATUS_/, "") as JobOffer["status"],
    digitalSignatureVerified: false,
    managerApproved: false,
    createdAt: o.createdAt,
    updatedAt: o.updatedAt,
  };
  return { ...offer, version: o.version };
}
async function list(token: string, user: SessionUser, req: NextRequest) {
  const manager = user.companyRole === "HIRING_MANAGER" && user.companyId;
  let vacancies =
    manager || user.candidateId ? [] : await listVacancies(token, user);
  let loadedCatalog = false;
  const vacancyId = req.nextUrl.searchParams.get("vacancyId");
  const scopes = manager
    ? ["review_company_id=" + manager]
    : user.candidateId
      ? ["candidate_id=" + user.candidateId]
      : vacancies
          .filter((v) => !vacancyId || v.vacancyId === vacancyId)
          .map((v) => "vacancy_id=" + v.vacancyId);
  const applications: JobApplication[] = [];
  const offers: JobOffer[] = [];
  for (const scope of scopes) {
    let cursor = "";
    do {
      const result = await api<{ applications: Row[]; nextPageToken: string }>(
        base + "?" + scope + "&page_token=" + encodeURIComponent(cursor),
        token,
      );
      for (const row of result.applications) {
        if (vacancyId && row.vacancyId !== vacancyId) continue;
        const app = application(row, user);
        if (
          !manager &&
          user.candidateId &&
          !loadedCatalog &&
          (!row.companyName || !row.vacancyTitle)
        ) {
          vacancies = await listVacancies(token, user);
          loadedCatalog = true;
        }
        const vacancy =
          user.candidateId && row.companyName && row.vacancyTitle
            ? undefined
            : vacancies.find((v) => v.vacancyId === row.vacancyId);
        if (vacancy) {
          app.vacancyTitle = vacancy.title;
          app.companyId = vacancy.companyId;
          app.companyName = vacancy.companyName;
        }
        if (
          ["OFFER_PENDING", "OFFER_ACCEPTED", "HIRED"].includes(
            app.currentStage,
          )
        ) {
          const offer = await offerFor(app, token);
          offers.push(offer);
          app.offerId = offer.offerId;
        }
        applications.push(app);
      }
      cursor = result.nextPageToken;
    } while (cursor);
  }
  if (user.companyId && !manager) {
    for (let i = 0; i < applications.length; i += 6)
      await Promise.all(
        applications.slice(i, i + 6).map((app) => addCandidate(app, token)),
      );
  }
  return { applications, offers, vacancies };
}
async function meetings(app: JobApplication, token: string) {
  const { interviews } = await api<{ interviews: InterviewRow[] }>(
    base + "/" + app.applicationId + "/interviews",
    token,
  );
  return interviews.map((row) => interviewSummary(row, app));
}
export async function hiring(
  req: NextRequest,
  path: string[],
  token: string,
  user: SessionUser,
) {
  const [area, id, sub] = path;
  if (area === "interviews" && id) {
    const target = "/api/v1/hiring/interviews/" + id;
    if (sub === "join" && req.method === "POST") {
      const access = await api<{ joinUrl: string; token: string }>(
        target + "/access",
        token,
      );
      return NextResponse.json({ url: access.joinUrl, token: access.token });
    }
    const { interview } = await api<{ interview: InterviewRow }>(target, token);
    if (sub === "finish" && req.method === "POST") {
      if (!user.companyId)
        throw new GatewayError(
          403,
          "Только интервьюер может завершить встречу",
        );
      const { score, notes } = z
        .object({
          score: z.number().int().min(1).max(5),
          notes: z.string().trim().min(3).max(2000),
        })
        .parse(await req.json());
      let expectedVersion = interview.version;
      if (
        !interview.feedback.some((f) => f.interviewerIdentityId === user.id)
      ) {
        await api(target + "/feedback", token, {
          score,
          notes,
          expectedVersion,
        });
        expectedVersion = (
          await api<{ interview: InterviewRow }>(target, token)
        ).interview.version;
      }
      await api(target + "/complete", token, { expectedVersion });
      return NextResponse.json({ completed: true });
    }
    if (req.method === "GET" && !sub) {
      const { application: row } = await api<{ application: Row }>(
        base + "/" + interview.applicationId,
        token,
      );
      return NextResponse.json({
        interview: interviewSummary(interview, application(row, user)),
        employer: !!user.companyId,
      });
    }
    throw new GatewayError(404, "Операция недоступна");
  }
  if (!id && req.method === "GET") {
    const data = await list(token, user, req);
    if (req.nextUrl.searchParams.get("scope") === "analytics")
      return NextResponse.json(
        hiringMetrics(data.applications, data.vacancies, data.offers, []),
      );
    const interviews = (
      await Promise.all(
        data.applications
          .filter((a) => a.currentStage === "INTERVIEW")
          .map(async (app) => {
            const items = await meetings(app, token);
            const scheduled = items.find((i) => i.status === "SCHEDULED");
            if (scheduled) {
              app.interviewId = scheduled.interviewId;
              app.nextInterviewLabel = "Открыть встречу";
            }
            return items;
          }),
      )
    ).flat();
    return NextResponse.json({ ...data, interviews });
  }
  if (area !== "applications")
    throw new GatewayError(501, "Операция интервью недоступна");
  if (!id && req.method === "POST" && user.candidateId) {
    const { vacancyId, resumeId, resumeVersionId, coverLetter } = z
      .object({
        vacancyId: z.string().uuid(),
        resumeId: z.string().uuid().optional(),
        resumeVersionId: z.string().uuid().optional(),
        coverLetter: z.string().max(4000).optional(),
      })
      .parse(await req.json());
    if (!!resumeId !== !!resumeVersionId)
      throw new GatewayError(400, "Выберите проверенную версию резюме заново");
    const result = await api<{ applicationId: string }>(base, token, {
      vacancyId,
      resumeId,
      resumeVersionId,
      coverLetter,
      candidateId: user.candidateId,
    });
    return NextResponse.json(
      {
        ...result,
        application: { applicationId: result.applicationId, vacancyId },
      },
      { status: 201 },
    );
  }
  if (!id) throw new GatewayError(403, "Нужен профиль кандидата");
  const target = base + "/" + id;
  const get = async () =>
    (await api<{ application: Row }>(target, token)).application;
  let row = await get();
  if (sub === "resume" && req.method === "GET") {
    if (!row.resumeVersionId || !row.resumeTitle || row.id !== id)
      throw new GatewayError(404, "В отклике нет резюме");
    return downloadResumeVersion(
      row.resumeVersionId,
      row.resumeTitle,
      token,
      row.id,
    );
  }
  if (req.method === "PATCH") {
    const data = await req.json();
    const expectedVersion = row.version;
    if (
      data.action === "edit_submission" ||
      data.action === "hide_submission"
    ) {
      if (!user.candidateId || user.candidateId !== row.candidateId)
        throw new GatewayError(403, "Отклик недоступен");
      const expectedRevision = z
        .string()
        .regex(/^[1-9]\d*$/)
        .parse(data.expectedRevision);
      const changes =
        data.action === "hide_submission"
          ? { hide: true }
          : z
              .object({
                coverLetter: z.string().trim().max(4000),
                resumeId: z.string().uuid().optional(),
                resumeVersionId: z.string().uuid().optional(),
              })
              .parse(data);
      await api(
        target + "/submission",
        token,
        { expectedRevision, ...changes },
        "PATCH",
      );
      return NextResponse.json({ saved: true });
    }
    if (
      ["request_review", "manager_approve", "manager_decline"].includes(
        data.action,
      )
    ) {
      const decision =
        data.action === "request_review"
          ? "REQUESTED"
          : data.action === "manager_approve"
            ? "APPROVED"
            : "DECLINED";
      const result = await api<{ application: Row }>(
        target + "/review",
        token,
        { expectedVersion, decision },
      );
      return NextResponse.json({
        application: application(result.application, user),
      });
    }
    if (data.action === "withdraw")
      await api(target + "/withdraw", token, {
        expectedVersion,
        reason: data.reason,
      });
    else if (
      data.action === "accept_offer" ||
      data.action === "decline_offer"
    ) {
      const offer = await offerFor(application(row, user), token);
      const decline = data.action === "decline_offer";
      await api(
        "/api/v1/hiring/offers/" +
          offer.offerId +
          (decline ? "/decline" : "/accept"),
        token,
        {
          expectedVersion: offer.version,
          expectedApplicationVersion: expectedVersion,
          reason: decline ? data.reason || "Отказ кандидата" : undefined,
        },
      );
    } else if (data.action === "create_offer") {
      if (
        typeof data.grade !== "string" ||
        !data.grade.trim() ||
        !Number.isSafeInteger(data.salaryNet) ||
        data.salaryNet <= 0 ||
        typeof data.expiresAt !== "string" ||
        !(Date.parse(data.expiresAt) >= Date.now() + 86400000)
      )
        throw new GatewayError(
          400,
          "Укажите грейд, положительный оклад и срок действия не менее 24 часов",
        );
      const { offerId } = await api<{ offerId: string }>(
        target + "/offers",
        token,
        {
          expectedApplicationVersion: expectedVersion,
          compensation: String(data.salaryNet),
          currency: "RUB",
          grade: data.grade,
          expiresAt: data.expiresAt,
        },
      );
      const { offer } = await api<{ offer: Offer }>(
        "/api/v1/hiring/offers/" + offerId,
        token,
      );
      await api("/api/v1/hiring/offers/" + offerId + "/send", token, {
        expectedVersion: offer.version,
      });
    } else if (!data.action) {
      const { toStage, reason, rejectCode, scheduledAt, meetingFormat } =
        stageTransitionSchema.parse(data);
      if (toStage === "INTERVIEW") {
        if (!user.companyId || row.reviewStatus !== "APPROVED")
          throw new GatewayError(
            403,
            "Сначала согласуйте интервью с руководителем",
          );
        if (!scheduledAt || Date.parse(scheduledAt) <= Date.now())
          throw new GatewayError(400, "Укажите будущее время встречи");
        const location =
          meetingFormat === "ONSITE"
            ? z.string().trim().min(3).max(400).parse(data.location)
            : undefined;
        const { transitions } = await api<{
          transitions: { changedBy: string; toStage: string }[];
        }>(target + "/history", token);
        const applicant = transitions.find(
          (t) => t.toStage === "PIPELINE_STAGE_APPLIED",
        )?.changedBy;
        if (!applicant)
          throw new GatewayError(
            409,
            "Не удалось определить участника отклика",
          );
        const existing = await meetings(application(row, user), token);
        if (!existing.some((i) => i.status === "SCHEDULED")) {
          await api(target + "/interviews", token, {
            interviewType: "INTERVIEW_TYPE_TECHNICAL",
            format: "MEETING_FORMAT_" + meetingFormat,
            location,
            scheduledStartAt: scheduledAt,
            scheduledEndAt: new Date(
              Date.parse(scheduledAt) + 3600000,
            ).toISOString(),
            participants: [
              {
                identityId: user.id,
                role: "PARTICIPANT_ROLE_LEAD_INTERVIEWER",
              },
              { identityId: applicant, role: "PARTICIPANT_ROLE_CANDIDATE" },
            ],
          });
        }
      }
      if (toStage === "REJECTED")
        await api(target + "/reject", token, {
          expectedVersion,
          code: "REJECT_CODE_" + rejectCode,
          comment: reason,
        });
      else
        await api(
          target + "/stage",
          token,
          { expectedVersion, stage: "PIPELINE_STAGE_" + toStage, reason },
          "PATCH",
        );
    } else throw new GatewayError(501, "Операция Hiring не подключена");
    row = await get();
  }
  const app = application(row, user);
  const vacancy =
    row.companyName && row.vacancyTitle && row.companyId
      ? null
      : await getVacancy(row.vacancyId, token, user).catch((err) => {
          if (err instanceof GatewayError && [403, 404].includes(err.status))
            return null;
          throw err;
        });
  if (vacancy) {
    app.vacancyTitle = vacancy.title;
    app.companyName = vacancy.companyName;
    app.companyId = vacancy.companyId;
  }
  if (user.companyId) await addCandidate(app, token);
  const offer =
    sub === "offer" ||
    ["OFFER_PENDING", "OFFER_ACCEPTED", "HIRED"].includes(app.currentStage)
      ? await offerFor(app, token)
      : undefined;
  if (offer) app.offerId = offer.offerId;
  if (sub === "offer" && offer) {
    const pdf = await renderOffer(app, offer, offer.status !== "DRAFT");
    return new Response(new Uint8Array(pdf), {
      headers: {
        "Content-Type": "application/pdf",
        "Content-Disposition":
          'attachment; filename="' + offer.offerNumber + '.pdf"',
        "Cache-Control": "private, no-store",
      },
    });
  }
  const history = await api<{
    transitions: {
      id: string;
      fromStage: string;
      toStage: string;
      changedAt: string;
      changedBy: string;
      reason: string;
    }[];
  }>(target + "/history", token);
  return NextResponse.json({
    application: {
      ...app,
      transitions: history.transitions.map((r) => ({
        ...r,
        actorId: r.changedBy,
        occurredAt: r.changedAt,
        reason:
          r.reason === "application submitted"
            ? "Отклик отправлен работодателю"
            : r.reason,
        actorName: r.changedBy === user.id ? "Вы" : "Команда подбора",
        fromStage: r.fromStage.replace(/^PIPELINE_STAGE_/, ""),
        toStage: r.toStage.replace(/^PIPELINE_STAGE_/, ""),
      })),
    },
    offer,
    interview:
      app.currentStage === "INTERVIEW"
        ? (await meetings(app, token)).find((i) => i.status === "SCHEDULED")
        : undefined,
  });
}
