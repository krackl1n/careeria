import type {
  ApplicationData,
  ApplicationRow,
  Interview,
  Offer,
} from "@/domain/hiring";
import type { PipelineStage, SessionUser } from "@/domain/types";
import { z } from "zod";
import { grant } from "./access";
import { ApiError, gateway, id, optional } from "./gateway";
import { entries, lookup, put } from "./index-db";
import { vacancy, type CompanyIndex } from "./vacancies";

type Link = Omit<
  ApplicationRow,
  "currentStage" | "version" | "appliedAt" | "updatedAt"
> & {
  actor: string;
  recruiter: string;
  conversationId?: string;
  resumeVersionId?: string;
};
type Application = {
  candidateId: string;
  vacancyId: string;
  currentStage: string;
  version: string;
  createdAt: string;
  updatedAt: string;
};
type Caller = { user: SessionUser; accessToken: string };
const apps = "/hiring/applications";

function allowed(link: Link, user: SessionUser) {
  return user.role === "CANDIDATE"
    ? link.actor === user.id && link.candidateId === user.candidateId
    : link.companyId === user.companyId && link.recruiter === user.id;
}

export function linkFor(key: string, user: SessionUser) {
  const link = lookup<Link>("application", id(key));
  if (!link || !allowed(link, user))
    throw new ApiError(404, "Отклик не найден");
  return link;
}

export function links(user: SessionUser) {
  return entries<Link>("application").filter((link) => allowed(link, user));
}

export async function readApplication(
  link: Link,
  token: string,
): Promise<ApplicationRow> {
  const { application: a } = await gateway<{ application: Application }>(
    apps + "/" + link.applicationId,
    token,
  );
  if (a.candidateId !== link.candidateId || a.vacancyId !== link.vacancyId)
    throw new ApiError(404, "Отклик не найден");
  const {
    resumeVersionId: _resume,
    actor: _actor,
    recruiter: _recruiter,
    conversationId: _conversation,
    ...fields
  } = link;
  return {
    ...fields,
    version: a.version,
    currentStage: a.currentStage.replace(
      "PIPELINE_STAGE_",
      "",
    ) as PipelineStage,
    appliedAt: a.createdAt,
    updatedAt: a.updatedAt,
  };
}

async function provision(link: Link, token: string) {
  const resource = "application:" + link.applicationId;
  await grant(link.actor, resource, [
    "view_application",
    "respond_offer",
    "withdraw_application",
    "view_offer",
  ]);
  await grant(link.recruiter, resource, [
    "view_application",
    "manage_application",
    "manage_offer",
    "manage_interview",
    "view_offer",
  ]);
  if (link.resumeVersionId) {
    await grant(link.recruiter, "candidate:" + link.candidateId, [
      "view_candidate_profile",
    ]);
    await grant(link.recruiter, "resume_version:" + link.resumeVersionId, [
      "download_candidate_resume",
    ]);
  }
  if (!link.conversationId) {
    const { conversation } = await gateway<{ conversation: { id: string } }>(
      "/communication/context-conversations",
      token,
      {
        type: "CONVERSATION_TYPE_APPLICATION",
        contextId: link.applicationId,
        operationId: link.applicationId,
        participantIdentityIds: [link.actor, link.recruiter],
      },
    );
    link.conversationId = id(conversation.id);
    put("application", link.applicationId, link);
  }
}

export async function apply(
  { user, accessToken: token }: Caller,
  body: unknown,
) {
  const input = z
    .object({
      vacancyId: z.string().uuid(),
      coverLetter: z.string().trim().max(4000).optional(),
      resumeId: z.string().uuid().optional(),
    })
    .parse(body);
  const existing = links(user).find((a) => a.vacancyId === input.vacancyId);
  if (existing) {
    await provision(existing, token);
    return {
      application: await readApplication(existing, token),
      alreadyApplied: true,
    };
  }
  const v = await vacancy(input.vacancyId);
  const company = lookup<CompanyIndex>("company", v.companyId);
  if (!company) throw new ApiError(409, "Компания ещё не подключена к сайту");
  const recruiter =
    lookup<{ authorId: string }>("vacancy", v.vacancyId)?.authorId ||
    company.owner;
  if (
    company.owner === user.id ||
    recruiter === user.id ||
    user.companyId === v.companyId
  )
    throw new ApiError(403, "Нельзя откликнуться на свою вакансию");
  const { profile } = await gateway<{
    profile: {
      profile: {
        candidateId: string;
        identityId: string;
        visibility: string;
        details: { displayName: string };
      };
    };
  }>("/candidates/me/profile", token);
  const candidateId = id(profile.profile.candidateId);
  if (
    candidateId !== user.candidateId ||
    profile.profile.identityId !== user.id
  )
    throw new ApiError(403, "Чужой профиль");
  let resumeFilename, resumeVersionId;
  if (input.resumeId) {
    const { resume } = await gateway<{
      resume: { candidateId: string; title: string; activeVersionId?: string };
    }>("/resumes/" + input.resumeId, token);
    if (resume.candidateId !== candidateId || !resume.activeVersionId)
      throw new ApiError(400, "Выберите готовое резюме");
    if (profile.profile.visibility !== "PROFILE_VISIBILITY_RECRUITERS")
      throw new ApiError(
        400,
        "Для передачи резюме откройте профиль для рекрутеров или оставьте отклик без файла",
      );
    resumeVersionId = id(resume.activeVersionId);
    resumeFilename = resume.title;
  }
  await grant(user.id, "vacancy:" + v.vacancyId, ["apply"]);
  const result = await gateway<{ applicationId: string }>(apps, token, {
    vacancyId: v.vacancyId,
    candidateId,
  });
  const key = id(result.applicationId);
  const link: Link = {
    applicationId: key,
    applicationCode: "#" + key.slice(-8),
    vacancyId: v.vacancyId,
    vacancyTitle: v.title,
    companyId: v.companyId,
    companyName: v.companyName,
    department: v.department,
    candidateId,
    candidateName: profile.profile.details.displayName,
    actor: user.id,
    recruiter,
    coverLetter: input.coverLetter,
    resumeFilename,
    resumeVersionId,
  };
  put("application", key, link);
  await provision(link, token);
  return { application: await readApplication(link, token) };
}

export async function getInterviews(key: string, token: string) {
  const result = await gateway<{ interviews: Interview[] }>(
    apps + "/" + key + "/interviews",
    token,
  );
  return result.interviews || [];
}
const getOffer = (key: string, token: string) =>
  optional(gateway<{ offer: Offer }>(apps + "/" + key + "/offer", token));

export async function detail(
  { user, accessToken: token }: Caller,
  key: string,
): Promise<ApplicationData> {
  const link = linkFor(key, user);
  const [application, history, interviews, offer] = await Promise.all([
    readApplication(link, token),
    gateway<Pick<ApplicationData, "transitions">>(
      apps + "/" + key + "/history",
      token,
    ),
    getInterviews(key, token),
    getOffer(key, token),
  ]);
  return {
    application,
    transitions: history.transitions || [],
    interviews,
    conversationId: link.conversationId,
    offer:
      user.role === "CANDIDATE" && offer?.offer.status === "OFFER_STATUS_DRAFT"
        ? undefined
        : offer?.offer,
  };
}

export async function change(
  { user, accessToken: token }: Caller,
  key: string,
  raw: Record<string, unknown>,
) {
  const link = linkFor(key, user);
  const path = apps + "/" + key;
  const action = z.string().parse(raw.action);
  if (action === "download" && link.resumeVersionId) {
    await readApplication(link, token);
    return gateway(
      "/resume-versions/" + id(link.resumeVersionId) + "/download-url",
      token,
    );
  }
  const expectedVersion = z.string().regex(/^\d+$/).parse(raw.version);
  const reason = z
    .string()
    .max(1000)
    .parse(raw.reason || "");
  if (user.role === "CANDIDATE") {
    if (action === "withdraw")
      return gateway(path + "/withdraw", token, {
        expectedVersion,
        reason: reason || "Отзыв кандидатом",
      });
    if (action !== "accept" && action !== "decline")
      throw new ApiError(403, "Доступно только работодателю");
  } else {
    if (action === "reject")
      return gateway(path + "/reject", token, {
        expectedVersion,
        code: "REJECT_CODE_NOT_QUALIFIED",
        comment: reason || "Отказ по результатам отбора",
      });
    if (action === "stage") {
      const stage = z
        .enum(["SCREENING", "TECH_ASSESSMENT", "INTERVIEW", "HIRED"])
        .parse(raw.stage);
      return gateway(
        path + "/stage",
        token,
        {
          expectedVersion,
          stage: "PIPELINE_STAGE_" + stage,
          reason: reason || "Решение работодателя",
        },
        "PATCH",
      );
    }
    if (action === "schedule") {
      const start = z.string().datetime().parse(raw.start);
      const result = await gateway<{ interviewId: string }>(
        path + "/interviews",
        token,
        {
          format: raw.online
            ? "MEETING_FORMAT_ONLINE_LIVEKIT"
            : "MEETING_FORMAT_ONSITE",
          interviewType: "INTERVIEW_TYPE_TECHNICAL",
          scheduledStartAt: start,
          scheduledEndAt: new Date(Date.parse(start) + 3600000).toISOString(),
          location: raw.online
            ? undefined
            : z.string().trim().min(1).parse(raw.location),
          participants: [
            { identityId: user.id, role: "PARTICIPANT_ROLE_LEAD_INTERVIEWER" },
            { identityId: link.actor, role: "PARTICIPANT_ROLE_CANDIDATE" },
          ],
        },
      );
      const interviewId = id(result.interviewId);
      put("interview", interviewId, key);
      await grant(link.actor, "interview:" + interviewId, ["access_interview"]);
      await grant(user.id, "interview:" + interviewId, [
        "access_interview",
        "submit_feedback",
      ]);
      return result;
    }
    if (action === "createOffer") {
      const compensation = z.coerce.number().int().positive().parse(raw.salary);
      const result = await gateway<{ offerId: string }>(
        path + "/offers",
        token,
        {
          expectedApplicationVersion: expectedVersion,
          compensation: String(compensation),
          currency: "RUB",
          grade: z.string().trim().min(1).parse(raw.grade),
          expiresAt: new Date(Date.now() + 7 * 86400000).toISOString(),
        },
      );
      return gateway("/hiring/offers/" + id(result.offerId) + "/send", token, {
        expectedVersion: "1",
      });
    }
    if (action !== "send" && action !== "revoke")
      throw new ApiError(403, "Действие недоступно");
  }
  const offer = (await getOffer(key, token))?.offer;
  if (!offer || offer.id !== raw.offerId)
    throw new ApiError(409, "Оффер изменился");
  return gateway("/hiring/offers/" + id(offer.id) + "/" + action, token, {
    expectedVersion: raw.offerVersion,
    expectedApplicationVersion: action === "send" ? undefined : expectedVersion,
    reason:
      action === "decline" || action === "revoke"
        ? reason || "Предложение отклонено"
        : undefined,
  });
}
