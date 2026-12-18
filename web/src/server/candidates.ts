import { NextRequest, NextResponse } from "next/server";
import type {
  CandidateProfile,
  WorkExperience,
  Education,
  Resume,
  ResumeVersion,
  SessionUser,
} from "@/domain/types";
import { api, GatewayError } from "./gateway";
import { z } from "zod";
import {
  addSkillSchema,
  addExperienceSchema,
  candidateProfileUpdateSchema,
} from "@/domain/schemas";

type ResumeRecord = Resume & { lifecycle: string };
type Details = Pick<
  CandidateProfile,
  "displayName" | "about" | "location" | "headline" | "timezone"
>;
type Card = {
  candidateId: string;
  details: Details;
  skills?: CandidateProfile["skills"];
  searchStatus: string;
};
type Profile = {
  profile: Card & {
    identityId: string;
    version: string;
    visibility: string;
    contactVisibility: string;
  };
  skills?: { skills: CandidateProfile["skills"]; version: string };
  preferences?: {
    details: { compensation?: { minimum: string }; workFormats?: string[] };
    version: string;
  };
  experiences?: {
    experienceId: string;
    details: Omit<WorkExperience, "version" | "experienceId" | "tags">;
    version: string;
  }[];
  educations?: {
    educationId: string;
    details: Omit<Education, "version" | "educationId">;
    version: string;
  }[];
  resumePreference?: { primaryResumeId?: string; version: string };
};
const own = async (token: string) =>
  (await api<{ profile: Profile }>("/api/v1/candidates/me/profile", token))
    .profile;
function view(card: Card) {
  return {
    candidateId: card.candidateId,
    publicCode: card.candidateId.slice(0, 8),
    ...card.details,
    initials: card.details.displayName
      .split(" ")
      .map((s) => s[0])
      .slice(0, 2)
      .join(""),
    skills: card.skills || [],
    searchStatus: card.searchStatus,
    expectedSalaryNet: 0,
    currency: "RUB",
    preferredFormats: [],
    totalExperienceYears: 0,
    phone: "",
    email: "",
    telegram: "",
    github: "",
    experiences: [],
    educations: [],
    resumes: [],
    contactsUnlockedForCompanyIds: [],
  };
}
async function resumeVersions(id: string, token: string) {
  const { resumeVersions } = await api<{
    resumeVersions: (ResumeVersion & {
      verifiedMetadata?: { sizeBytes: string; mimeType: string };
    })[];
  }>("/api/v1/resumes/" + id + "/versions?page_size=50", token);
  return resumeVersions.map((v) => ({
    ...v,
    sizeBytes: Number(v.verifiedMetadata?.sizeBytes || 0),
    mimeType: v.verifiedMetadata?.mimeType || "",
  }));
}
async function fileTransfer(
  raw: string,
  method: "GET" | "PUT",
  headers?: Record<string, string>,
  body?: File,
) {
  const url = new URL(raw);
  if (
    url.origin !==
      (process.env.FILE_TRANSFER_ORIGIN || "http://seaweedfs:9000") ||
    !url.searchParams.has("X-Amz-Signature")
  )
    throw new GatewayError(502, "Некорректная ссылка File Service");
  const result = await fetch(url, {
    method,
    headers,
    body,
    redirect: "error",
    cache: "no-store",
    signal: AbortSignal.timeout(60000),
  });
  if (!result.ok) throw new GatewayError(502, "Ошибка передачи файла");
  return result;
}
export async function downloadResume(id: string, token: string) {
  const { resume } = await api<{ resume: ResumeRecord }>(
    "/api/v1/resumes/" + id,
    token,
  );
  if (resume.lifecycle === "RESUME_LIFECYCLE_DELETED")
    throw new GatewayError(404, "Резюме удалено");
  const version =
    resume.activeVersionId ||
    (await resumeVersions(id, token)).find(
      (v) => v.status === "RESUME_VERSION_STATUS_READY",
    )?.resumeVersionId;
  if (!version) throw new GatewayError(409, "Нет проверенной версии резюме");
  const { url } = await api<{ url: string }>(
    "/api/v1/resume-versions/" + version + "/download-url",
    token,
  );
  const file = await fileTransfer(url, "GET");
  return new Response(file.body, {
    headers: {
      "Content-Type": "application/octet-stream",
      "Content-Disposition": "attachment; filename=resume-" + id,
      "Cache-Control": "private, no-store",
    },
  });
}
async function upload(
  req: NextRequest,
  base: string,
  token: string,
  p: Profile,
) {
  const file = (await req.formData()).get("file");
  if (!(file instanceof File) || !file.size || file.size > 32 * 1024 * 1024)
    throw new GatewayError(400, "Выберите файл до 32 МБ");
  type Upload = {
    upload: { url: string; method: string; headers: Record<string, string> };
    resumeVersion: ResumeVersion;
    profileVersion: string;
    resume: Resume;
  };
  const begin = await api<Upload>(base + "/resumes/uploads", token, {
    expectedProfileVersion: p.profile.version,
    operationId: crypto.randomUUID(),
    title: file.name,
    language: "ru",
    originalFilename: file.name,
  });
  if (begin.upload.method !== "PUT")
    throw new GatewayError(502, "Неверный метод загрузки");
  await fileTransfer(begin.upload.url, "PUT", begin.upload.headers, file);
  let current = begin;
  for (let n = 0; n < 40; n++) {
    current = await api<Upload>(
      base +
        "/resume-versions/" +
        current.resumeVersion.resumeVersionId +
        "/complete",
      token,
      {
        expectedProfileVersion: current.profileVersion,
        expectedVersion: current.resumeVersion.version,
      },
    );
    if (current.resumeVersion.status === "RESUME_VERSION_STATUS_READY")
      return current.resume;
    if (
      ![
        "RESUME_VERSION_STATUS_CHECKING",
        "RESUME_VERSION_STATUS_UPLOADING",
      ].includes(current.resumeVersion.status)
    )
      throw new GatewayError(422, "Файл отклонён проверкой");
    await new Promise((resolve) => setTimeout(resolve, 1000));
  }
  throw new GatewayError(504, "Проверка файла ещё не завершена");
}

async function profileAction(
  raw: unknown,
  base: string,
  token: string,
  p: Profile,
) {
  const { action } = z.object({ action: z.string() }).parse(raw);
  const expectedProfileVersion = p.profile.version;
  if (action === "hide_contacts" || action === "set_visibility") {
    const visibility =
      action === "set_visibility"
        ? z
            .object({
              visibility: candidateProfileUpdateSchema.shape.visibility,
            })
            .parse(raw).visibility
        : p.profile.visibility;
    await api(
      base + "/visibility",
      token,
      {
        expectedVersion: expectedProfileVersion,
        visibility,
        contactVisibility:
          action === "hide_contacts"
            ? "CONTACT_VISIBILITY_HIDDEN"
            : p.profile.contactVisibility,
      },
      "PUT",
    );
    return;
  }
  if (action === "add_skill" || action === "remove_skill") {
    const skills = [...(p.skills?.skills ?? [])];
    if (action === "add_skill") {
      const { displayName, selfAssessedLevel } = addSkillSchema.parse(raw);
      const skillKey = displayName
        .normalize("NFKC")
        .toLowerCase()
        .replace(/\s+/gu, "-");
      if (skills.some((s) => s.skillKey === skillKey))
        throw new GatewayError(409, "Этот навык уже есть в профиле");
      skills.push({ skillKey, displayName, selfAssessedLevel });
    } else {
      const { skillKey } = z.object({ skillKey: z.string().min(1) }).parse(raw);
      const index = skills.findIndex((s) => s.skillKey === skillKey);
      if (index < 0) throw new GatewayError(404, "Навык не найден");
      skills.splice(index, 1);
    }
    await api(
      base + "/skills",
      token,
      {
        expectedProfileVersion,
        expectedVersion: p.skills?.version ?? "0",
        skills,
      },
      "PUT",
    );
    return;
  }
  if (action === "add_experience") {
    const { companyName, title, description, startYear, endYear } =
      addExperienceSchema.parse(raw);
    if (endYear && endYear < startYear)
      throw new GatewayError(400, "Год окончания раньше начала работы");
    await api(base + "/experiences", token, {
      expectedProfileVersion,
      createRequestId: crypto.randomUUID(),
      details: {
        companyName,
        title,
        description,
        startedOn: { year: startYear, month: 1, day: 1 },
        endedOn: endYear ? { year: endYear, month: 12, day: 31 } : undefined,
      },
    });
    return;
  }
  if (action === "set_primary_resume" || action === "delete_resume") {
    const { resumeId } = z.object({ resumeId: z.string().uuid() }).parse(raw);
    const { resume } = await api<{ resume: ResumeRecord }>(
      "/api/v1/resumes/" + resumeId,
      token,
    );
    if (resume.candidateId !== p.profile.candidateId)
      throw new GatewayError(404, "Резюме не найдено");
    const preference = p.resumePreference?.version ?? "0";
    if (action === "delete_resume") {
      const query = new URLSearchParams({
        expected_profile_version: expectedProfileVersion,
        expected_version: String(resume.version),
        expected_preference_version: preference,
      });
      await api(
        base + "/resumes/" + resumeId + "?" + query,
        token,
        undefined,
        "DELETE",
      );
      return;
    }
    const active = (await resumeVersions(resumeId, token)).find(
      (v) =>
        v.resumeVersionId === resume.activeVersionId &&
        v.status === "RESUME_VERSION_STATUS_READY",
    );
    if (!active)
      throw new GatewayError(
        409,
        "Для выбора основного резюме нужна проверенная версия",
      );
    await api(
      base + "/primary-resume",
      token,
      {
        resumeId,
        expectedProfileVersion,
        expectedVersion: preference,
        expectedResumeVersion: resume.version,
        expectedDocumentVersion: active.version,
      },
      "PUT",
    );
    return;
  }
  throw new GatewayError(400, "Неизвестная операция профиля");
}

export async function candidateCard(id: string, token: string) {
  const { profile } = await api<{ profile: { card: Card } }>(
    "/api/v1/candidates/" + id,
    token,
  );
  return view(profile.card);
}

export async function candidates(
  req: NextRequest,
  id: string | undefined,
  token: string,
  user: SessionUser,
) {
  if (id !== "me" && req.method === "GET") {
    if (id) {
      return NextResponse.json({ candidate: await candidateCard(id, token) });
    }
    const { candidates } = await api<{ candidates: Card[] }>(
      "/api/v1/candidates?page_size=50",
      token,
    );
    return NextResponse.json({
      candidates: candidates.map(view),
      totalCount: candidates.length,
    });
  }
  if (id !== "me" || !user.candidateId)
    throw new GatewayError(403, "Нужен профиль кандидата");
  const base = "/api/v1/candidates/" + user.candidateId;
  let p = await own(token);
  let uploaded: Resume | undefined;
  if (req.method === "PATCH") {
    const data = candidateProfileUpdateSchema.parse(await req.json());
    const {
      displayName,
      headline,
      about,
      location,
      searchStatus,
      visibility,
      contactVisibility,
    } = data;
    const update = async (
      path: string,
      body: object,
      method: "PATCH" | "PUT" = "PUT",
    ) => {
      await api(
        base + path,
        token,
        { expectedVersion: p.profile.version, ...body },
        method,
      );
      p = await own(token);
    };
    if (
      p.profile.visibility !== visibility ||
      p.profile.contactVisibility !== contactVisibility
    )
      await update("/visibility", { visibility, contactVisibility });
    if (p.profile.searchStatus !== searchStatus)
      await update("/search-status", { searchStatus });
    await update(
      "",
      {
        details: { displayName, headline, about, location },
        updateMask: "displayName,headline,about,location",
      },
      "PATCH",
    );
    if (
      Number(p.preferences?.details?.compensation?.minimum) !==
      data.expectedSalaryNet
    )
      await update("/preferences", {
        expectedProfileVersion: p.profile.version,
        expectedVersion: p.preferences?.version || "0",
        details: {
          ...p.preferences?.details,
          compensation: {
            minimum: String(data.expectedSalaryNet),
            currency: "RUB",
            period: "COMPENSATION_PERIOD_MONTH",
          },
        },
      });
  } else if (req.method === "POST") {
    if (req.headers.get("content-type")?.startsWith("multipart/form-data"))
      uploaded = await upload(req, base, token, p);
    else await profileAction(await req.json(), base, token, p);
    p = await own(token);
  }
  const { resumes } = await api<{ resumes: ResumeRecord[] }>(
    base + "/resumes?page_size=50",
    token,
  );
  const items = await Promise.all(
    resumes
      .filter((r) => r.lifecycle !== "RESUME_LIFECYCLE_DELETED")
      .map(async (r) => {
        const versions = await resumeVersions(r.resumeId, token);
        return {
          ...r,
          versions,
          isPrimary: p.resumePreference?.primaryResumeId === r.resumeId,
          downloadable: versions.some(
            (v) => v.status === "RESUME_VERSION_STATUS_READY",
          ),
        };
      }),
  );
  const profile = {
    ...view(p.profile),
    ...p.profile,
    ...p.profile.details,
    version: Number(p.profile.version),
    givenName: user.givenName,
    familyName: user.familyName,
    email: user.email,
    skills: p.skills?.skills || [],
    preferredFormats: p.preferences?.details?.workFormats || [],
    expectedSalaryNet: Number(
      p.preferences?.details?.compensation?.minimum || 0,
    ),
    experiences: (p.experiences || []).map((e) => ({
      ...e.details,
      experienceId: e.experienceId,
      version: Number(e.version),
      tags: [],
    })),
    educations: (p.educations || []).map((e) => ({
      ...e.details,
      educationId: e.educationId,
      version: Number(e.version),
    })),
    resumes: items,
  };
  return NextResponse.json({ profile, resume: uploaded });
}
