import { session } from "@/server/auth";
import { ApiError, gateway, id, route } from "@/server/gateway";
import { getInterviews, linkFor } from "@/server/hiring";
import { lookup } from "@/server/index-db";
import { z } from "zod";

export const dynamic = "force-dynamic";

export const GET = route(async (req, { params }) => {
  const s = await session();
  const key = id(params.id);
  const appId = lookup<string>("interview", key);
  if (!appId) throw new ApiError(404, "Собеседование не найдено");
  const link = linkFor(appId, s.user);
  const interviews = await getInterviews(appId, s.accessToken);
  const interview = interviews.find((i) => i.id === key);
  if (!interview) throw new ApiError(404, "Собеседование не найдено");
  if (req.nextUrl.searchParams.has("access"))
    return gateway("/hiring/interviews/" + key + "/access", s.accessToken);
  return {
    interview,
    vacancyTitle: link.vacancyTitle,
    candidateName: link.candidateName,
  };
});
export const POST = route(async (req, { params }) => {
  const s = await session("RECRUITER", "HIRING_MANAGER", "COMPANY_ADMIN");
  const key = id(params.id);
  const appId = lookup<string>("interview", key);
  if (!appId) throw new ApiError(404, "Собеседование не найдено");
  linkFor(appId, s.user);
  const input = z
    .object({
      action: z.enum(["feedback", "complete", "cancel"]),
      version: z.string(),
      score: z.number().int().min(1).max(5).optional(),
      notes: z.string().optional(),
    })
    .parse(await req.json());
  const extra =
    input.action === "feedback"
      ? { score: input.score, notes: input.notes }
      : input.action === "cancel"
        ? { reason: input.notes || "Отменено работодателем" }
        : {};
  return gateway(
    "/hiring/interviews/" + key + "/" + input.action,
    s.accessToken,
    { expectedVersion: input.version, ...extra },
  );
});
