import { ApiError, gateway, id } from "./gateway";
import { entries, lookup, put } from "./index-db";
import { grant, vacancyRights } from "./access";
import { vacancyBuilderSchema } from "@/domain/schemas";
import type {
  Vacancy,
  VacancyStatus,
  CompanyProfile,
  SessionUser,
} from "@/domain/types";
import { z } from "zod";

export type CompanyIndex = {
  companyId: string;
  companyName: string;
  owner: string;
  description?: string;
  website?: string;
};
type Details = Pick<
  Vacancy,
  | "title"
  | "description"
  | "workFormat"
  | "location"
  | "employmentType"
  | "skills"
  | "compensation"
>;
type Card = {
  vacancyId: string;
  companyId: string;
  publishedAt: string;
  details: Details;
};
type Representation = {
  publicVacancy?: Card;
  companyVacancy?: {
    card: Card;
    status: VacancyStatus;
    createdAt: string;
    updatedAt: string;
    version: string;
    authorId: string;
  };
};
type Extras = Pick<Vacancy, "specialization" | "seniority" | "department">;

export function companyInfo(c: CompanyIndex): CompanyProfile {
  return {
    companyId: c.companyId,
    name: c.companyName,
    code: c.companyName.slice(0, 2).toUpperCase(),
    description: c.description || "",
    website: c.website || "",
    verified: false,
    accreditedIt: false,
    legalName: c.companyName,
    inn: "",
    ogrn: "",
    industry: "",
    headquarters: "",
    employeesRange: "",
    departments: [],
  };
}

function mapVacancy(row: Representation): Vacancy {
  const internal = row.companyVacancy;
  const card = internal?.card || row.publicVacancy;
  if (!card) throw new ApiError(502, "Сервис не вернул вакансию");
  const { companyId, vacancyId, details: d, publishedAt } = card;
  const extra = lookup<Extras>("vacancy", vacancyId);
  const c = lookup<CompanyIndex>("company", companyId);
  const createdAt = internal?.createdAt || publishedAt;
  const salary = d.compensation;
  return {
    vacancyId,
    companyId,
    companyName: c?.companyName || "Работодатель",
    companyCode: (c?.companyName || "HR").slice(0, 2).toUpperCase(),
    companyVerified: false,
    department: extra?.department || "",
    seniority: extra?.seniority || "SENIORITY_LEVEL_UNSPECIFIED",
    specialization: extra?.specialization || "SOFTWARE_DEV",
    ...d,
    location: d.location || "",
    skills: d.skills || [],
    employmentType: d.employmentType || "EMPLOYMENT_TYPE_UNSPECIFIED",
    authorId: internal?.authorId || "",
    authorName: "",
    status: internal?.status || "VACANCY_STATUS_PUBLISHED",
    version: Number(internal?.version || 0),
    responsibilities: [],
    conditions: [],
    requiredExperienceYears: 0,
    compensation: {
      ...salary,
      minimum: Number(salary?.minimum) || undefined,
      maximum: Number(salary?.maximum) || undefined,
      currency: salary?.currency || "RUB",
      period: "COMPENSATION_PERIOD_MONTH",
      taxBasis: salary?.taxBasis || "TAX_BASIS_UNSPECIFIED",
    },
    badges: [],
    pipelineStages: ["Отклик", "Отбор", "Собеседование", "Оффер"],
    applicationsCount: internal
      ? entries<{ vacancyId: string }>("application").filter(
          (a) => a.vacancyId === vacancyId,
        ).length
      : 0,
    targetDaysToFill: 0,
    daysInWork: Math.floor((Date.now() - Date.parse(createdAt)) / 86400000),
    createdAt,
    publishedAt,
    updatedAt: internal?.updatedAt || createdAt,
  };
}
export async function vacancy(key: string, token?: string) {
  const { vacancy } = await gateway<{ vacancy: Representation }>(
    `/vacancies/${id(key)}?view=VACANCY_VIEW_${token ? "COMPANY" : "PUBLIC"}`,
    token,
  );
  return mapVacancy(vacancy);
}

export async function listCompany(companyId: string, token?: string) {
  const result: Vacancy[] = [];
  let cursor = "";
  do {
    const query = new URLSearchParams({
      view: token ? "VACANCY_VIEW_COMPANY" : "VACANCY_VIEW_PUBLIC",
      pageSize: "50",
    });
    if (cursor) query.set("pageToken", cursor);
    const page = await gateway<{
      vacancies: Representation[];
      nextPageToken?: string;
    }>(`/companies/${id(companyId)}/vacancies?${query}`, token);
    result.push(...(page.vacancies || []).map(mapVacancy));
    cursor = page.nextPageToken || "";
  } while (cursor);
  return result;
}
type Change = { vacancyId: string; version: string; status?: VacancyStatus };
export async function writeVacancy(
  user: SessionUser,
  token: string,
  raw: Record<string, unknown>,
  key?: string,
) {
  const companyId = id(user.companyId);
  const current = key ? await vacancy(key, token) : null;
  if (current && current.companyId !== companyId)
    throw new ApiError(404, "Вакансия не найдена");
  const path = "/vacancies/" + key;
  if (current && raw.lifecycleAction) {
    const action = z
      .enum(["publish", "archive", "restore", "close"])
      .parse(raw.lifecycleAction);
    return gateway(path + "/" + action, token, {
      expectedVersion: raw.version || current.version,
    });
  }
  const input = vacancyBuilderSchema.parse(raw);
  const {
    title,
    description,
    location,
    workFormat,
    employmentType,
    skills,
    seniority,
    specialization,
    department,
  } = input;
  const details = {
    title,
    description,
    location,
    workFormat,
    employmentType,
    skills,
    compensation: {
      currency: "RUB",
      minimum: String(input.salaryMin),
      maximum: String(input.salaryMax),
      taxBasis: input.taxBasis,
      period: "MONTH",
    },
  };
  const action = current
    ? await gateway<Change>(
        path,
        token,
        {
          ...details,
          expectedVersion: raw.version || current.version,
          updateMask: Object.keys(details).join(","),
        },
        "PATCH",
      )
    : await gateway<Change>("/companies/" + companyId + "/vacancies", token, {
        details,
        createRequestId: raw.requestId
          ? id(raw.requestId)
          : crypto.randomUUID(),
      });
  const vacancyId = id(action.vacancyId);
  put("vacancy", vacancyId, {
    seniority,
    specialization,
    department,
    authorId:
      current?.authorId ||
      lookup<{ authorId: string }>("vacancy", vacancyId)?.authorId ||
      user.id,
  });
  if (!current) await grant(user.id, "vacancy:" + vacancyId, vacancyRights);
  if (
    raw.publish === true &&
    (current?.status ?? action.status) === "VACANCY_STATUS_DRAFT"
  ) {
    await gateway("/vacancies/" + vacancyId + "/publish", token, {
      expectedVersion: action.version,
    });
  }
  return { vacancy: await vacancy(vacancyId, token) };
}
