import { session } from "@/server/auth";
import { route } from "@/server/gateway";
import { links, getInterviews } from "@/server/hiring";

export const dynamic = "force-dynamic";

export const GET = route(async () => {
  const { user, accessToken } = await session();
  const batches = await Promise.all(
    links(user).map(async (link) =>
      (await getInterviews(link.applicationId, accessToken)).map(
        (interview) => ({
          ...interview,
          candidateName: link.candidateName,
          vacancyTitle: link.vacancyTitle,
        }),
      ),
    ),
  );
  return { interviews: batches.flat() };
});
