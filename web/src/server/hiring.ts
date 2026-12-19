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
    vacancyTitle: "Вакансия недоступна",
    companyId: user.companyId || "",
    companyName: user.companyName || "",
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
    managerApproved: false,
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
    positionTitle: o.grade,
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
  const vacancies = await listVacancies(token, user);
  const vacancyId = req.nextUrl.searchParams.get("vacancyId");
  const scopes = user.candidateId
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
        const vacancy = vacancies.find((v) => v.vacancyId === row.vacancyId);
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
  if (user.companyId) {
    for (let i = 0; i < applications.length; i += 6)
      await Promise.all(
        applications.slice(i, i + 6).map((app) => addCandidate(app, token)),
      );
  }
  return { applications, offers, vacancies };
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
    if (req.method === "GET" && !sub)
      return NextResponse.json(await api(target, token));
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
          .filter((a) => user.companyId && a.currentStage === "INTERVIEW")
          .map(async (a) =>
            (
              await api<{ interviews: InterviewRow[] }>(
                base + "/" + a.applicationId + "/interviews",
                token,
              )
            ).interviews.map((row) => interviewSummary(row, a)),
          ),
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
      const { toStage, reason, rejectCode } = stageTransitionSchema.parse(data);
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
  const vacancy = await getVacancy(row.vacancyId, token, user).catch((err) => {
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
        actorName: r.changedBy === user.id ? "Вы" : "Команда подбора",
        fromStage: r.fromStage.replace(/^PIPELINE_STAGE_/, ""),
        toStage: r.toStage.replace(/^PIPELINE_STAGE_/, ""),
      })),
    },
    offer,
  });
}
