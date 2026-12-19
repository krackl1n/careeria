import { descriptionContent } from "@/domain/vacancy-content";
import { NextRequest, NextResponse } from "next/server";
import type { SessionUser, Vacancy } from "@/domain/types";
import { api, GatewayError } from "./gateway";
import { vacancyBuilderSchema } from "@/domain/schemas";

type Card = Pick<Vacancy, "companyId" | "vacancyId"> & {
  publishedAt?: string;
  companyName?: string;
  details: Pick<
    Vacancy,
    | "title"
    | "specialization"
    | "seniority"
    | "description"
    | "workFormat"
    | "location"
    | "employmentType"
    | "skills"
    | "compensation"
  > & { requiredExperience?: string };
};
type Row = {
  publicVacancy?: Card;
  companyVacancy?: {
    createdAt?: string;
    updatedAt?: string;
    card: Card;
    authorId: string;
    status: Vacancy["status"];
    version: string;
  };
};
function vacancy(row: Row, user?: SessionUser): Vacancy {
  const internal = row.companyVacancy;
  const card = internal?.card || row.publicVacancy;
  if (!card) throw new GatewayError(502, "Некорректный ответ Vacancy");
  const d = card.details;
  const pay = d.compensation;
  const companyName =
    (user?.companyId === card.companyId && user.companyName) ||
    card.companyName ||
    "Работодатель";
  return {
    vacancyId: card.vacancyId,
    companyId: card.companyId,
    companyName,
    companyCode: companyName
      .split(/\s+/)
      .slice(0, 2)
      .map((word) => word[0])
      .join("")
      .toUpperCase(),
    companyVerified: false,
    authorId: internal?.authorId || "",
    authorName: "",
    department: "",
    status: internal?.status || "VACANCY_STATUS_PUBLISHED",
    version: Number(internal?.version || 0),
    ...d,
    skills: d.skills || [],
    compensation: {
      currency: pay?.currency || "RUB",
      period: pay?.period || "COMPENSATION_PERIOD_UNSPECIFIED",
      taxBasis: pay?.taxBasis || "TAX_BASIS_UNSPECIFIED",
      minimum: Number(pay?.minimum) || undefined,
      maximum: Number(pay?.maximum) || undefined,
    },
    requiredExperienceYears: Number(d.requiredExperience) || 0,
    seniority: d.seniority || "SENIORITY_LEVEL_UNSPECIFIED",
    specialization: d.specialization || "UNSPECIFIED",
    badges: [],
    responsibilities: [],
    conditions: [],
    pipelineStages: [],
    applicationsCount: 0,
    daysInWork: 0,
    targetDaysToFill: 0,
    publishedAt: card.publishedAt,
    createdAt: internal?.createdAt || card.publishedAt || "",
    updatedAt: internal?.updatedAt || card.publishedAt || "",
  };
}
export async function listVacancies(token?: string, user?: SessionUser) {
  const path = user?.companyId
    ? "/api/v1/companies/" +
      user.companyId +
      "/vacancies?view=VACANCY_VIEW_COMPANY&"
    : "/api/v1/vacancies?";
  const rows: Vacancy[] = [];
  let cursor = "";
  do {
    const page = await api<{ vacancies: Row[]; nextPageToken: string }>(
      path + "page_size=50&page_token=" + encodeURIComponent(cursor),
      token,
    );
    rows.push(...page.vacancies.map((r) => vacancy(r, user)));
    cursor = page.nextPageToken;
  } while (cursor && rows.length < 5000);
  return rows;
}
export async function getVacancy(
  id: string,
  token?: string,
  user?: SessionUser,
) {
  const response = await api<{ vacancy: Row }>(
    "/api/v1/vacancies/" +
      id +
      "?view=" +
      (user?.companyId ? "VACANCY_VIEW_COMPANY" : "VACANCY_VIEW_PUBLIC"),
    token,
  );
  return vacancy(response.vacancy, user);
}
export async function vacancies(
  request: NextRequest,
  id?: string,
  token?: string,
  user?: SessionUser,
) {
  if (request.method !== "GET") {
    if (!user?.companyId || !token)
      throw new GatewayError(403, "Нужна роль в компании");
    const raw = await request.json();
    const path = "/api/v1/vacancies/" + id;
    if (id && raw.lifecycleAction) {
      if (
        !["publish", "archive", "restore", "close"].includes(
          raw.lifecycleAction,
        )
      )
        throw new GatewayError(400, "Неизвестная операция");
      await api(path + "/" + raw.lifecycleAction, token, {
        expectedVersion:
          raw.expectedVersion || (await getVacancy(id, token, user)).version,
      });
    } else {
      const data = vacancyBuilderSchema.parse(raw);
      const {
        title,
        description,
        skills,
        location,
        workFormat,
        employmentType,
      } = data;
      const cleaned = descriptionContent(description);
      const details = {
        requiredExperience: String(data.requiredExperienceYears),
        seniority: data.seniority,
        specialization: data.specialization,
        title,
        description: cleaned.rich ? cleaned.html : description,
        skills,
        location,
        workFormat,
        employmentType,
        compensation: {
          minimum: String(data.salaryMin),
          maximum: String(data.salaryMax),
          taxBasis: data.taxBasis,
          currency: "RUB",
          period: "COMPENSATION_PERIOD_MONTH",
        },
      };
      if (id)
        await api(
          path,
          token,
          {
            ...details,
            expectedVersion:
              raw.expectedVersion ||
              (await getVacancy(id, token, user)).version,
            updateMask:
              "title,description,requiredExperience,seniority,specialization,skills,location,workFormat,employmentType,compensation",
          },
          "PATCH",
        );
      else
        id = (
          await api<{ vacancyId: string }>(
            "/api/v1/companies/" + user.companyId + "/vacancies",
            token,
            { details, createRequestId: crypto.randomUUID() },
          )
        ).vacancyId;
      if (raw.publish === true) {
        const saved = await getVacancy(id, token, user);
        if (saved.status === "VACANCY_STATUS_DRAFT") {
          try {
            await api("/api/v1/vacancies/" + id + "/publish", token, {
              expectedVersion: saved.version,
            });
          } catch (e) {
            throw new GatewayError(
              e instanceof GatewayError ? e.status : 503,
              "Черновик сохранён. Публикация не удалась, повторите её из списка вакансий.",
            );
          }
        } else if (saved.status !== "VACANCY_STATUS_PUBLISHED")
          throw new GatewayError(
            409,
            "Эту вакансию нельзя опубликовать из редактора",
          );
      }
    }
  }
  if (id)
    return NextResponse.json({
      vacancy: await getVacancy(
        id,
        token,
        request.method === "GET" &&
          new URL(request.url).searchParams.get("view") === "public"
          ? undefined
          : user,
      ),
      checklists: [],
    });
  const { searchParams } = new URL(request.url);
  const q = (searchParams.get("q") || "").trim().toLowerCase();
  const location = (searchParams.get("location") || "").trim().toLowerCase();
  const specialization = searchParams.get("specialization") || "";
  const seniorities = searchParams.getAll("seniority").filter(Boolean);
  const workFormats = searchParams.getAll("workFormat").filter(Boolean);
  const minSalary = Number(searchParams.get("minSalary") || "0");
  const withSalaryOnly = searchParams.get("withSalaryOnly") === "true";
  const sort = searchParams.get("sort") || "relevance";
  const view = searchParams.get("view") || "public";
  const statusFilter = searchParams.get("status") || "";

  if (view !== "public" && !user?.companyId)
    throw new GatewayError(403, "Нужна роль в компании");
  let items = await listVacancies(token, view === "public" ? undefined : user);
  if (view === "public") {
    items = items.filter((v) => v.status === "VACANCY_STATUS_PUBLISHED");
  } else if (statusFilter) {
    items = items.filter((v) => v.status === statusFilter);
  }

  if (searchParams.has("maxExperience")) {
    const max = Number(searchParams.get("maxExperience"));
    if (!Number.isInteger(max) || max < 0 || max > 50)
      throw new GatewayError(400, "Укажите опыт от 0 до 50 лет");
    items = items.filter((v) => v.requiredExperienceYears <= max);
  }
  if (q) {
    items = items.filter(
      (v) =>
        v.title.toLowerCase().includes(q) ||
        v.companyName.toLowerCase().includes(q) ||
        descriptionContent(v.description).text.toLowerCase().includes(q) ||
        v.skills.some((s) => s.displayName.toLowerCase().includes(q)),
    );
  }

  if (location && location !== "все") {
    const tokens = location
      .split(",")
      .map((t) => t.trim())
      .filter(Boolean);
    if (tokens.length > 0) {
      items = items.filter((v) =>
        tokens.some(
          (tok) =>
            v.location.toLowerCase().includes(tok) ||
            (tok.includes("удален") && v.workFormat === "WORK_FORMAT_REMOTE"),
        ),
      );
    }
  }

  if (specialization) {
    items = items.filter((v) => v.specialization === specialization);
  }

  if (seniorities.length > 0) {
    items = items.filter((v) => seniorities.includes(v.seniority));
  }

  if (workFormats.length > 0) {
    items = items.filter((v) => workFormats.includes(v.workFormat));
  }

  if (withSalaryOnly) {
    items = items.filter((v) =>
      Boolean(v.compensation.minimum || v.compensation.maximum),
    );
  }

  if (minSalary > 0) {
    items = items.filter(
      (v) =>
        (v.compensation.maximum ?? v.compensation.minimum ?? 0) >= minSalary,
    );
  }

  if (sort === "date") {
    items.sort((a, b) =>
      (b.publishedAt || b.createdAt).localeCompare(
        a.publishedAt || a.createdAt,
      ),
    );
  } else if (sort === "salary") {
    items.sort(
      (a, b) =>
        (b.compensation.maximum ?? b.compensation.minimum ?? 0) -
        (a.compensation.maximum ?? a.compensation.minimum ?? 0),
    );
  }

  return NextResponse.json({
    vacancies: items,
    totalCount: items.length,
    checklists: [],
    companies: [],
  });
}
