import { NextRequest, NextResponse } from "next/server";
import {
  calculateVacancyMatchScore,
  maskCandidateContacts,
} from "@/domain/policies";
import { getServerSession } from "@/server/session";
import { getStore } from "@/server/store";

export async function GET(request: NextRequest) {
  const store = getStore();
  const session = getServerSession();
  const viewerCompanyId = session?.user?.companyId || "comp-careeria";

  const { searchParams } = new URL(request.url);
  const q = (searchParams.get("q") || "").trim().toLowerCase();
  const status = searchParams.get("searchStatus") || "";
  const vacancyId = searchParams.get("vacancyId") || "vac-go-senior";

  const targetVacancy =
    store.vacancies.find((v) => v.vacancyId === vacancyId) ?? store.vacancies[0];

  let list = store.candidates.filter(
    (c) => c.visibility === "PROFILE_VISIBILITY_RECRUITERS"
  );

  if (q) {
    list = list.filter(
      (c) =>
        c.displayName.toLowerCase().includes(q) ||
        c.headline.toLowerCase().includes(q) ||
        c.location.toLowerCase().includes(q) ||
        c.skills.some((s) => s.displayName.toLowerCase().includes(q))
    );
  }

  if (status) {
    list = list.filter((c) => c.searchStatus === status);
  }

  const items = list.map((c) => {
    const masked = maskCandidateContacts(c, viewerCompanyId, false);
    const matchScore = targetVacancy
      ? calculateVacancyMatchScore(c, targetVacancy)
      : 90;
    return {
      ...c,
      phone: masked.phone,
      email: masked.email,
      telegram: masked.telegram,
      github: masked.github,
      contactsUnlocked: masked.unlocked,
      matchScore,
      matchedVacancyTitle: targetVacancy?.title,
    };
  });

  return NextResponse.json({
    candidates: items,
    vacancies: store.vacancies.filter(
      (v) => v.status === "VACANCY_STATUS_PUBLISHED"
    ),
  });
}
