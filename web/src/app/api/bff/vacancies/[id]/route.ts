import { route } from "@/server/gateway";
import { session } from "@/server/auth";
import { lookup } from "@/server/index-db";
import {
  vacancy,
  companyInfo,
  writeVacancy,
  type CompanyIndex,
} from "@/server/vacancies";

export const dynamic = "force-dynamic";

export const GET = route(async (req, { params }) => {
  const s =
    req.nextUrl.searchParams.get("view") === "company"
      ? await session("RECRUITER", "COMPANY_ADMIN")
      : undefined;
  const item = await vacancy(params.id, s?.accessToken);
  const c = lookup<CompanyIndex>("company", item.companyId);
  return { vacancy: item, company: c && companyInfo(c) };
});
export const PATCH = route(async (req, { params }) => {
  const s = await session("RECRUITER", "COMPANY_ADMIN");
  return writeVacancy(s.user, s.accessToken, await req.json(), params.id);
});
