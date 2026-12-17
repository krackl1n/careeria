import crypto from "crypto";
import { NextRequest, NextResponse } from "next/server";
import { vacancyBuilderSchema } from "@/domain/schemas";
import { callApiGateway } from "@/server/gateway";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import { getPersonaUser, getStore, upsertStoreVacancy } from "@/server/store";

export async function GET(request: NextRequest) {
  const store = getStore();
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

  let items = [...store.vacancies];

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
        v.skills.some((s) => s.displayName.toLowerCase().includes(q))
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
            (tok.includes("удален") && v.workFormat === "WORK_FORMAT_REMOTE")
        )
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
    items = items.filter(
      (v) => Boolean(v.compensation.minimum || v.compensation.maximum)
    );
  }

  if (minSalary > 0) {
    items = items.filter(
      (v) => (v.compensation.maximum ?? v.compensation.minimum ?? 0) >= minSalary
    );
  }

  if (sort === "date") {
    items.sort((a, b) =>
      (b.publishedAt || b.createdAt).localeCompare(a.publishedAt || a.createdAt)
    );
  } else if (sort === "salary") {
    items.sort(
      (a, b) =>
        (b.compensation.maximum ?? b.compensation.minimum ?? 0) -
        (a.compensation.maximum ?? a.compensation.minimum ?? 0)
    );
  }

  return NextResponse.json({
    vacancies: items,
    totalCount: items.length,
    checklists: store.checklists,
    companies: store.companies,
  });
}

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const session = getServerSession();
  const actor = session?.user ?? getPersonaUser("RECRUITER");
  const raw = await request.json().catch(() => null);
  const publish = Boolean(raw?.publish);

  const parsed = vacancyBuilderSchema.safeParse(raw);
  if (!parsed.success) {
    return NextResponse.json(
      {
        error: {
          code: "INVALID_ARGUMENT",
          message:
            parsed.error.issues[0]?.message || "Проверьте обязательные поля вакансии",
        },
      },
      { status: 400 }
    );
  }

  // Forward to Go API Gateway VacancyService when connected
  if (session?.accessToken && actor.companyId) {
    await callApiGateway({
      method: "POST",
      path: `/api/v1/companies/${actor.companyId}/vacancies`,
      accessToken: session.accessToken,
      body: {
        createRequestId: crypto.randomUUID(),
        details: {
          title: parsed.data.title,
          description: parsed.data.description,
          location: parsed.data.location,
          workFormat: parsed.data.workFormat,
          employmentType: parsed.data.employmentType,
          skills: parsed.data.skills,
          compensation: {
            minimum: parsed.data.salaryMin,
            maximum: parsed.data.salaryMax,
            currency: "RUB",
            period: "COMPENSATION_PERIOD_MONTH",
            taxBasis: parsed.data.taxBasis,
          },
        },
      },
    });
  }

  const res = upsertStoreVacancy({
    actor,
    publish,
    input: parsed.data,
  });

  if (!res.ok) {
    return NextResponse.json(
      { error: { code: "FAILED_PRECONDITION", message: res.error } },
      { status: 400 }
    );
  }

  return NextResponse.json({ vacancy: res.vacancy }, { status: 201 });
}
