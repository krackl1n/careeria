import { NextRequest, NextResponse } from "next/server";
import { vacancyBuilderSchema } from "@/domain/schemas";
import { callApiGateway } from "@/server/gateway";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import { getPersonaUser, getStore, upsertStoreVacancy } from "@/server/store";

export async function GET(
  _request: NextRequest,
  { params }: { params: { id: string } }
) {
  const store = getStore();
  const vacancy = store.vacancies.find((v) => v.vacancyId === params.id);
  if (!vacancy) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Вакансия не найдена" } },
      { status: 404 }
    );
  }
  const company = store.companies.find((c) => c.companyId === vacancy.companyId);
  return NextResponse.json({ vacancy, company, checklists: store.checklists });
}

export async function PATCH(
  request: NextRequest,
  { params }: { params: { id: string } }
) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const actor = session?.user ?? getPersonaUser("RECRUITER");
  const raw = await request.json().catch(() => null);

  const existing = store.vacancies.find((v) => v.vacancyId === params.id);
  if (!existing) {
    return NextResponse.json(
      { error: { code: "NOT_FOUND", message: "Вакансия не найдена" } },
      { status: 404 }
    );
  }

  // Lifecycle action shortcut: publish / close / archive / restore
  if (raw?.lifecycleAction) {
    const action = raw.lifecycleAction as
      | "publish"
      | "close"
      | "archive"
      | "restore";

    if (session?.accessToken) {
      await callApiGateway({
        method: "POST",
        path: `/api/v1/vacancies/${params.id}/${action}`,
        accessToken: session.accessToken,
        body: { expectedVersion: existing.version },
      });
    }

    if (action === "publish") {
      existing.status = "VACANCY_STATUS_PUBLISHED";
      existing.publishedAt = new Date().toISOString();
      existing.badges = ["Активная вакансия"];
    } else if (action === "close") {
      existing.status = "VACANCY_STATUS_CLOSED";
    } else if (action === "archive") {
      existing.status = "VACANCY_STATUS_ARCHIVED";
    } else if (action === "restore") {
      existing.status = "VACANCY_STATUS_PUBLISHED";
    }
    existing.version += 1;
    existing.updatedAt = new Date().toISOString();
    return NextResponse.json({ vacancy: existing });
  }

  const parsed = vacancyBuilderSchema.safeParse(raw);
  if (!parsed.success) {
    return NextResponse.json(
      {
        error: {
          code: "INVALID_ARGUMENT",
          message: parsed.error.issues[0]?.message || "Ошибка валидации полей вакансии",
        },
      },
      { status: 400 }
    );
  }

  const res = upsertStoreVacancy({
    vacancyId: params.id,
    actor,
    publish: Boolean(raw?.publish),
    input: parsed.data,
  });

  if (!res.ok) {
    return NextResponse.json(
      { error: { code: "FAILED_PRECONDITION", message: res.error } },
      { status: 400 }
    );
  }

  return NextResponse.json({ vacancy: res.vacancy });
}
