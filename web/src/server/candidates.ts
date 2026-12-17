import { ApiError, gateway, id } from "./gateway";
import { put, remove } from "./index-db";
import { session } from "./auth";
import {
  addExperienceSchema,
  addSkillSchema,
  candidateProfileUpdateSchema,
} from "@/domain/schemas";
import type {
  CandidateProfile,
  CandidateSkill,
  WorkExperience,
  Education,
  Resume,
  ResumeVersion,
  SessionUser,
} from "@/domain/types";
import { z } from "zod";

interface Details {
  displayName: string;
  location: string;
  headline: string;
  about: string;
  timezone: string;
}
type Entity = Pick<
  CandidateProfile,
  | "candidateId"
  | "identityId"
  | "version"
  | "searchStatus"
  | "visibility"
  | "contactVisibility"
  | "updatedAt"
> & { details: Details };
type Preferences = {
  compensation?: { minimum: string; currency: string };
  workFormats: CandidateProfile["preferredFormats"];
};
interface Own {
  profile: Entity;
  skills: { skills: CandidateSkill[]; version: string };
  preferences: { version: string; details: Preferences };
  resumePreference: { version: string; primaryResumeId?: string };
  experiences: {
    experienceId: string;
    details: WorkExperience;
    version: number;
  }[];
  educations: { educationId: string; details: Education; version: number }[];
}
export type Card = {
  candidateId: string;
  details: Details;
  skills: CandidateSkill[];
  preferences: Preferences;
  searchStatus: string;
};
export type DocumentView = Pick<Own, "experiences" | "educations"> & {
  card: Card;
};
export async function self() {
  const { user, accessToken: token } = await session("CANDIDATE");
  const { profile: own } = await gateway<{ profile: Own }>(
    "/candidates/me/profile",
    token,
  );
  if (
    own.profile.identityId !== user.id ||
    own.profile.candidateId !== user.candidateId
  )
    throw new ApiError(403, "Недоступный профиль");
  return { user, token, own, path: "/candidates/" + id(user.candidateId) };
}
type Version = ResumeVersion & {
  verifiedMetadata?: { mimeType: string; sizeBytes: string };
};
export async function profile(
  user: SessionUser,
  token: string,
  own: Own,
): Promise<CandidateProfile> {
  const p = own.profile;
  const { resumes } = await gateway<{ resumes: Resume[] }>(
    "/candidates/" + p.candidateId + "/resumes?pageSize=50",
    token,
  );
  const active = await Promise.all(
    (resumes || []).map(async (r) => {
      const { resumeVersions } = await gateway<{ resumeVersions: Version[] }>(
        "/resumes/" + r.resumeId + "/versions?pageSize=50",
        token,
      );
      const versions = (resumeVersions || []).map((v) => ({
        ...v,
        sizeBytes: Number(v.verifiedMetadata?.sizeBytes || 0),
        mimeType: v.verifiedMetadata?.mimeType || "",
      }));
      return {
        ...r,
        versions,
        isPrimary: own.resumePreference.primaryResumeId === r.resumeId,
      };
    }),
  );
  const experiences = (own.experiences || []).map((e) => ({
    ...e.details,
    experienceId: e.experienceId,
    version: e.version,
    tags: [],
  }));
  const years = experiences.reduce(
    (n, e) =>
      n +
      Math.max(
        0,
        (e.endedOn?.year || new Date().getFullYear()) - e.startedOn.year,
      ),
    0,
  );
  const pref = own.preferences?.details;
  return {
    ...p,
    ...p.details,
    version: Number(p.version),
    publicCode: p.candidateId.slice(-8),
    familyName: user.familyName,
    givenName: user.givenName,
    initials: user.initials,
    totalExperienceYears: years,
    expectedSalaryNet: Number(pref?.compensation?.minimum || 0),
    currency: pref?.compensation?.currency || "RUB",
    preferredFormats: pref?.workFormats || [],
    noticePeriodLabel: "",
    englishLevel: "",
    phone: user.phoneNumber || "",
    email: user.email,
    telegram: "",
    github: "",
    contactsUnlockedForCompanyIds: [],
    skills: own.skills?.skills || [],
    experiences,
    educations: (own.educations || []).map((e) => ({
      ...e.details,
      educationId: e.educationId,
      version: e.version,
    })),
    resumes: active,
  };
}
export async function update(input: Record<string, unknown>) {
  const { token, own, path } = await self();
  const p = own.profile;
  let expectedVersion = p.version;
  if (input.version && String(input.version) !== String(p.version))
    throw new ApiError(409, "Профиль обновлён. Перезагрузите страницу.");
  const attrs = z
    .object({
      searchStatus: z.enum([
        "JOB_SEARCH_STATUS_OPEN_TO_WORK",
        "JOB_SEARCH_STATUS_OPEN_TO_OFFERS",
        "JOB_SEARCH_STATUS_NOT_LOOKING",
      ]),
      visibility: z.enum([
        "PROFILE_VISIBILITY_PRIVATE",
        "PROFILE_VISIBILITY_RECRUITERS",
      ]),
      contactVisibility: z.enum([
        "CONTACT_VISIBILITY_HIDDEN",
        "CONTACT_VISIBILITY_AUTHORIZED_RECRUITERS",
      ]),
    })
    .parse(input);
  const change = async (suffix: string, body: object, verb: string) => {
    const result = await gateway<{ profile: Entity }>(
      path + suffix,
      token,
      { expectedVersion, ...body },
      verb,
    );
    expectedVersion = result.profile.version;
  };
  if (input.detailsChanged) {
    const {
      displayName,
      headline,
      location,
      about,
      expectedSalaryNet,
      preferredFormats,
    } = candidateProfileUpdateSchema.parse(input);
    await change(
      "",
      {
        details: { displayName, headline, location, about },
        updateMask: "displayName,headline,location,about",
      },
      "PATCH",
    );
    if (
      Number(own.preferences.details?.compensation?.minimum || 0) !==
        expectedSalaryNet ||
      (preferredFormats &&
        preferredFormats.join() !==
          (own.preferences.details?.workFormats || []).join())
    ) {
      const res = await gateway<{ profileVersion: number }>(
        path + "/preferences",
        token,
        {
          expectedProfileVersion: expectedVersion,
          expectedVersion: own.preferences.version,
          details: {
            ...own.preferences.details,
            workFormats:
              preferredFormats ?? own.preferences.details?.workFormats,
            compensation: {
              minimum: String(expectedSalaryNet),
              currency: "RUB",
              period: "COMPENSATION_PERIOD_MONTH",
            },
          },
        },
        "PUT",
      );
      expectedVersion = res.profileVersion;
    }
  }
  if (attrs.searchStatus !== p.searchStatus)
    await change("/search-status", { searchStatus: attrs.searchStatus }, "PUT");
  if (
    attrs.visibility !== p.visibility ||
    attrs.contactVisibility !== p.contactVisibility
  )
    await change(
      "/visibility",
      {
        visibility: attrs.visibility,
        contactVisibility: attrs.contactVisibility,
      },
      "PUT",
    );
  if (attrs.visibility === "PROFILE_VISIBILITY_RECRUITERS")
    put("discoverable", p.candidateId, p.candidateId);
  else remove("discoverable", p.candidateId);
  return { ok: true };
}
export async function change(input: Record<string, unknown>) {
  const { token, own, path } = await self();
  const expectedProfileVersion = own.profile.version;
  const action = input.action;
  if (action === "add_skill" || action === "remove_skill") {
    const skills = (own.skills.skills || []).map(
      ({ displayName, skillKey, selfAssessedLevel }) => ({
        displayName,
        skillKey,
        selfAssessedLevel,
      }),
    );
    if (action === "add_skill") {
      const { displayName, selfAssessedLevel } = addSkillSchema.parse(input);
      const skillKey = displayName.toLowerCase().replace(/\s+/g, "-");
      if (skills.some((s) => s.skillKey === skillKey))
        throw new ApiError(409, "Навык уже указан");
      skills.push({ displayName, skillKey, selfAssessedLevel });
    }
    return gateway(
      path + "/skills",
      token,
      {
        expectedProfileVersion,
        expectedVersion: own.skills.version,
        skills: skills.filter(
          (s) => action !== "remove_skill" || s.skillKey !== input.skillKey,
        ),
      },
      "PUT",
    );
  }
  if (action === "add_education") {
    const details = z
      .object({
        institution: z
          .string()
          .trim()
          .min(1, "Укажите учебное заведение")
          .max(300),
        program: z.string().trim().max(300).optional(),
        degree: z.string().trim().max(200).optional(),
        fieldOfStudy: z.string().trim().max(300).optional(),
      })
      .parse(input);
    return gateway(path + "/educations", token, {
      details,
      expectedProfileVersion,
      createRequestId: crypto.randomUUID(),
    });
  }
  if (action === "remove_experience" || action === "remove_education") {
    const recordId = id(input.id);
    const experience = action === "remove_experience";
    const item = experience
      ? own.experiences.find((e) => e.experienceId === recordId)
      : own.educations.find((e) => e.educationId === recordId);
    if (!item) throw new ApiError(404, "Запись не найдена");
    const params = new URLSearchParams({
      expectedVersion: String(item.version),
      expectedProfileVersion: String(expectedProfileVersion),
    });
    return gateway(
      path +
        (experience ? "/experiences/" : "/educations/") +
        recordId +
        "?" +
        params,
      token,
      undefined,
      "DELETE",
    );
  }
  if (action === "add_experience") {
    const x = addExperienceSchema.parse(input);
    const details = {
      title: x.title,
      companyName: x.companyName,
      description: x.description,
      startedOn: { year: x.startYear, month: 1, day: 1 },
      endedOn: x.endYear ? { year: x.endYear, month: 12, day: 31 } : undefined,
    };
    return gateway(path + "/experiences", token, {
      expectedProfileVersion,
      createRequestId: crypto.randomUUID(),
      details,
    });
  }
  if (action === "upload_resume") {
    const filename = z.string().trim().min(1).max(200).parse(input.filename);
    return gateway(path + "/resumes/uploads", token, {
      expectedProfileVersion,
      operationId: crypto.randomUUID(),
      title: filename,
      language: "ru",
      originalFilename: filename,
    });
  }
  if (action === "complete" || action === "cancel") {
    return gateway(
      path + "/resume-versions/" + id(input.versionId) + "/" + action,
      token,
      {
        expectedProfileVersion:
          action === "complete" ? expectedProfileVersion : undefined,
        expectedVersion: input.version,
      },
    );
  }
  const resumeId = id(input.resumeId);
  const { resume, activeVersion } = await gateway<{
    resume: Resume;
    activeVersion?: Version;
  }>("/resumes/" + resumeId, token);
  if (resume.candidateId !== own.profile.candidateId)
    throw new ApiError(404, "Резюме не найдено");
  if (action === "set_primary_resume" && activeVersion)
    return gateway(
      path + "/primary-resume",
      token,
      {
        expectedProfileVersion,
        resumeId,
        expectedVersion: own.resumePreference.version,
        expectedResumeVersion: resume.version,
        expectedDocumentVersion: activeVersion.version,
      },
      "PUT",
    );
  if (action === "delete_resume")
    return gateway(
      path +
        "/resumes/" +
        resumeId +
        `?expectedProfileVersion=${expectedProfileVersion}&expectedVersion=${resume.version}&expectedPreferenceVersion=${own.resumePreference.version}`,
      token,
      undefined,
      "DELETE",
    );
  if (action === "download" && activeVersion)
    return gateway(
      "/resume-versions/" + id(activeVersion.resumeVersionId) + "/download-url",
      token,
    );
  throw new ApiError(400, "Действие недоступно");
}
