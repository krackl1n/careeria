import {
  monthNumber,
  currentMonth,
  experienceMonths,
} from "@/domain/experience";
import { renderResume } from "./resume-document";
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
  preferences?: {
    compensation?: { minimum: string };
    workFormats?: CandidateProfile["preferredFormats"];
  };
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
    details: {
      compensation?: { minimum: string };
      workFormats?: CandidateProfile["preferredFormats"];
    };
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
    expectedSalaryNet: Number(card.preferences?.compensation?.minimum || 0),
    currency: "RUB",
    preferredFormats: card.preferences?.workFormats ?? [],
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
  return downloadResumeVersion(version, resume.title, token);
}
export async function downloadResumeVersion(
  version: string,
  title: string,
  token: string,
  applicationId?: string,
) {
  const scope = applicationId
    ? "?application_id=" + encodeURIComponent(applicationId)
    : "";
  const { url } = await api<{ url: string }>(
    "/api/v1/resume-versions/" + version + "/download-url" + scope,
    token,
  );
  const file = await fileTransfer(url, "GET");
  return new Response(file.body, {
    headers: {
      "Content-Type": "application/octet-stream",
      "Content-Disposition":
        "attachment; filename=resume." +
        (title.toLowerCase().endsWith(".pdf") ? "pdf" : "docx") +
        (applicationId
          ? "; filename*=UTF-8''" +
            encodeURIComponent(title.replace(/[\\/]/g, "_")).replace(
              /'/g,
              "%27",
            )
          : ""),
      "Cache-Control": "private, no-store",
    },
  });
}
async function upload(
  file: FormDataEntryValue | null,
  base: string,
  token: string,
  p: Profile,
) {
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
  if (action === "update_about") {
    const { about } = z
      .object({ about: z.string().trim().max(2000) })
      .parse(raw);
    await api(
      base,
      token,
      {
        expectedVersion: expectedProfileVersion,
        details: { about },
        updateMask: "about",
      },
      "PATCH",
    );
    return;
  }
  if (action === "set_search_status") {
    const { searchStatus } = z
      .object({ searchStatus: candidateProfileUpdateSchema.shape.searchStatus })
      .parse(raw);
    await api(
      base + "/search-status",
      token,
      { expectedVersion: expectedProfileVersion, searchStatus },
      "PUT",
    );
    return;
  }
  if (
    ["add_education", "update_education", "remove_education"].includes(action)
  ) {
    const key = z
      .object({
        educationId: z.string().uuid().optional(),
        version: z.number().optional(),
      })
      .parse(raw);
    const resource = base + "/educations";
    const item =
      action === "add_education"
        ? undefined
        : (p.educations ?? []).find((e) => e.educationId === key.educationId);
    if (action !== "add_education" && !item)
      throw new GatewayError(404, "Запись не найдена");
    if (item && Number(item.version) !== key.version)
      throw new GatewayError(409, "Запись изменилась. Обновите профиль.");
    if (item && action === "remove_education") {
      const query = new URLSearchParams({
        expected_profile_version: expectedProfileVersion,
        expected_version: item.version,
      });
      await api(
        resource + "/" + item.educationId + "?" + query,
        token,
        undefined,
        "DELETE",
      );
      return;
    }
    const details = z
      .object({
        fieldOfStudy: z.string().trim().max(300).optional(),
        institution: z.string().trim().min(1).max(300),
        degree: z.string().trim().max(200),
        program: z.string().trim().max(300),
      })
      .parse(raw);
    if (item)
      await api(
        resource + "/" + item.educationId,
        token,
        {
          expectedProfileVersion,
          expectedVersion: item.version,
          details: { ...item.details, ...details },
        },
        "PUT",
      );
    else
      await api(resource, token, {
        expectedProfileVersion,
        createRequestId: crypto.randomUUID(),
        details,
      });
    return;
  }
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
  if (
    action === "update_skill" ||
    action === "add_skill" ||
    action === "remove_skill"
  ) {
    const skills = [...(p.skills?.skills ?? [])];
    if (action !== "remove_skill") {
      let index = skills.length;
      if (action === "update_skill") {
        const { originalKey } = z
          .object({ originalKey: z.string() })
          .parse(raw);
        index = skills.findIndex((s) => s.skillKey === originalKey);
        if (index < 0) throw new GatewayError(404, "Навык не найден");
        skills.splice(index, 1);
      }
      const { displayName, selfAssessedLevel } = addSkillSchema.parse(raw);
      const skillKey = displayName
        .normalize("NFKC")
        .toLowerCase()
        .replace(/\s+/gu, "-");
      if (skills.some((s) => s.skillKey === skillKey))
        throw new GatewayError(409, "Этот навык уже есть в профиле");
      skills.splice(index, 0, { skillKey, displayName, selfAssessedLevel });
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
  if (
    ["add_experience", "update_experience", "remove_experience"].includes(
      action,
    )
  ) {
    const target =
      action === "add_experience"
        ? null
        : z
            .object({
              experienceId: z.string().uuid(),
              version: z.number().int().positive(),
            })
            .parse(raw);
    const path =
      base + "/experiences" + (target ? "/" + target.experienceId : "");
    if (
      target &&
      !p.experiences?.some((e) => e.experienceId === target.experienceId)
    )
      throw new GatewayError(404, "Запись не найдена");
    if (action === "remove_experience" && target) {
      const query = new URLSearchParams({
        expected_profile_version: expectedProfileVersion,
        expected_version: String(target.version),
      });
      await api(path + "?" + query, token, undefined, "DELETE");
      return;
    }
    const {
      companyName,
      title,
      description,
      startYear,
      startMonth,
      endYear,
      endMonth,
    } = addExperienceSchema.parse(raw);
    const month =
      endMonth ?? (endYear === currentMonth().year ? currentMonth().month : 12);
    const details = {
      companyName,
      title,
      description,
      startedOn: { year: startYear, month: startMonth, day: 1 },
      endedOn: endYear
        ? {
            year: endYear,
            month,
            day: new Date(Date.UTC(endYear, month, 0)).getUTCDate(),
          }
        : undefined,
    };
    if (target)
      await api(
        path,
        token,
        {
          expectedProfileVersion,
          expectedVersion: String(target.version),
          details,
        },
        "PUT",
      );
    else
      await api(path, token, {
        expectedProfileVersion,
        createRequestId: crypto.randomUUID(),
        details,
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

function timeline(p: Pick<Profile, "experiences" | "educations">) {
  const experiences = (p.experiences ?? [])
    .map((e) => ({
      ...e.details,
      experienceId: e.experienceId,
      version: Number(e.version),
      tags: [],
    }))
    .sort(
      (a, b) =>
        Number(!b.endedOn) - Number(!a.endedOn) ||
        monthNumber(b.endedOn ?? b.startedOn) -
          monthNumber(a.endedOn ?? a.startedOn) ||
        monthNumber(b.startedOn) - monthNumber(a.startedOn),
    );
  return {
    experiences,
    totalExperienceYears: Math.floor(experienceMonths(experiences) / 12),
    educations: (p.educations || []).map((e) => ({
      ...e.details,
      educationId: e.educationId,
      version: Number(e.version),
    })),
  };
}
function presentation(p: Profile) {
  return {
    ...view({
      ...p.profile,
      skills: p.skills?.skills,
      preferences: p.preferences?.details,
    }),
    ...timeline(p),
  };
}
export async function candidateCard(id: string, token: string) {
  const { profile } = await api<{
    profile: { card: Card } & Pick<Profile, "experiences" | "educations">;
  }>("/api/v1/candidates/" + id, token);
  return { ...view(profile.card), ...timeline(profile) };
}

export async function candidates(
  req: NextRequest,
  id: string | undefined,
  token: string,
  user: SessionUser,
) {
  if (id !== "me" && req.method === "GET") {
    if (id) {
      if (id === user.candidateId) {
        const p = await own(token);
        return NextResponse.json({
          candidate: presentation(p),
          vacancies: [],
        });
      }
      return NextResponse.json({
        candidate: await candidateCard(id, token),
        vacancies: [],
      });
    }
    const candidates: Card[] = [];
    let cursor = "";
    do {
      const page = await api<{ candidates?: Card[]; nextPageToken?: string }>(
        "/api/v1/candidates?page_size=100&page_token=" +
          encodeURIComponent(cursor),
        token,
      );
      candidates.push(...(page.candidates ?? []));
      cursor = page.nextPageToken ?? "";
    } while (cursor);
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
  if (
    req.method === "GET" &&
    req.nextUrl.searchParams.get("format") === "pdf"
  ) {
    const pdf = await renderResume(presentation(p));
    return new Response(new Uint8Array(pdf), {
      headers: {
        "Content-Type": "application/pdf",
        "Content-Disposition": "attachment; filename=resume.pdf",
        "Cache-Control": "private, no-store",
      },
    });
  }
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
        data.expectedSalaryNet ||
      (data.preferredFormats &&
        JSON.stringify(data.preferredFormats) !==
          JSON.stringify(p.preferences?.details?.workFormats ?? []))
    )
      await update("/preferences", {
        expectedProfileVersion: p.profile.version,
        expectedVersion: p.preferences?.version || "0",
        details: {
          ...p.preferences?.details,
          workFormats:
            data.preferredFormats ?? p.preferences?.details?.workFormats,
          compensation: {
            minimum: String(data.expectedSalaryNet),
            currency: "RUB",
            period: "COMPENSATION_PERIOD_MONTH",
          },
        },
      });
  } else if (req.method === "POST") {
    if (req.headers.get("content-type")?.startsWith("multipart/form-data"))
      uploaded = await upload(
        (await req.formData()).get("file"),
        base,
        token,
        p,
      );
    else {
      const body = await req.json();
      if (body.action === "generate_resume") {
        const pdf = await renderResume(presentation(p));
        const title = (
          p.profile.details.headline || p.profile.details.displayName
        )
          .replace(/[^a-zA-Zа-яА-ЯёЁ0-9 ._-]/gu, "")
          .trim()
          .slice(0, 70);
        uploaded = await upload(
          new File([new Uint8Array(pdf)], "Резюме " + title + ".pdf", {
            type: "application/pdf",
          }),
          base,
          token,
          p,
        );
      } else await profileAction(body, base, token, p);
    }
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
    middleName: user.middleName,
    email: user.email,
    skills: p.skills?.skills || [],
    preferredFormats: p.preferences?.details?.workFormats || [],
    expectedSalaryNet: Number(
      p.preferences?.details?.compensation?.minimum || 0,
    ),
    ...timeline(p),
    resumes: items,
  };
  return NextResponse.json({ profile, resume: uploaded });
}
