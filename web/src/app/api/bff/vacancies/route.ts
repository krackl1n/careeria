import { route, id } from "@/server/gateway";
import { session } from "@/server/auth";
import { entries } from "@/server/index-db";
import {
  listCompany,
  companyInfo,
  writeVacancy,
  type CompanyIndex,
} from "@/server/vacancies";

export const dynamic = "force-dynamic";
export const GET = route(async (request) => {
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

  const s =
    view === "company"
      ? await session("RECRUITER", "HIRING_MANAGER", "COMPANY_ADMIN")
      : undefined;
  const companies = entries<CompanyIndex>("company");
  let items = s
    ? await listCompany(id(s.user.companyId), s.accessToken)
    : (
        await Promise.all(companies.map((c) => listCompany(c.companyId)))
      ).flat();
  if (view === "public") {
    items = items.filter((v) => v.status === "VACANCY_STATUS_PUBLISHED");
  } else if (statusFilter) {
    items = items.filter((v) => v.status === statusFilter);
  }

  if (q) {
    items = items.filter(
      (v) =>
        v.title.toLowerCase().includes(q) ||
        v.companyName.toLowerCase().includes(q) ||
        v.description.toLowerCase().includes(q) ||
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

  return {
    vacancies: items,
    totalCount: items.length,
    companies: companies
      .filter((c) => items.some((v) => v.companyId === c.companyId))
      .map(companyInfo),
  };
});
export const POST = route(async (req) => {
  const { user, accessToken } = await session("RECRUITER", "COMPANY_ADMIN");
  return writeVacancy(user, accessToken, await req.json());
});
