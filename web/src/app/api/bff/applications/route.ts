import { session } from "@/server/auth";
import { route } from "@/server/gateway";
import { apply, links, readApplication } from "@/server/hiring";

export const dynamic = "force-dynamic";

export const GET = route(async (req) => {
  const s = await session();
  const vacancyId = req.nextUrl.searchParams.get("vacancyId");
  const list = links(s.user).filter(
    (link) => !vacancyId || link.vacancyId === vacancyId,
  );
  return {
    applications: await Promise.all(
      list.map((link) => readApplication(link, s.accessToken)),
    ),
  };
});
export const POST = route(async (req) =>
  apply(await session("CANDIDATE"), await req.json()),
);
