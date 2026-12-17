import { session } from "@/server/auth";
import { gateway, id, route } from "@/server/gateway";
import type { DocumentView } from "@/server/candidates";

export const dynamic = "force-dynamic";

export const GET = route(async (_, { params }) => {
  const { accessToken } = await session(
    "RECRUITER",
    "HIRING_MANAGER",
    "COMPANY_ADMIN",
  );
  return gateway<{ profile: DocumentView }>(
    "/candidates/" + id(params.id),
    accessToken,
  );
});
