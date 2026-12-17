import { session } from "@/server/auth";
import { ApiError, gateway, id, route } from "@/server/gateway";
import { z } from "zod";

export const dynamic = "force-dynamic";

export const GET = route(async (req) => {
  const { user, accessToken: token } = await session();
  if (user.role === "CANDIDATE") {
    const key = req.nextUrl.searchParams.get("session");
    return gateway(
      key
        ? "/assessment/sessions/" + id(key)
        : "/assessment/me/sessions?pageSize=50",
      token,
    );
  }
  return gateway(
    "/assessment/companies/" + id(user.companyId) + "/templates?pageSize=50",
    token,
  );
});
export const POST = route(async (req) => {
  const { user, accessToken: token } = await session();
  const body = await req.json();
  if (user.role === "CANDIDATE") {
    const path = "/assessment/sessions/" + id(body.sessionId);
    const version = z.string().regex(/^\d+$/).parse(body.version);
    if (body.action === "submit")
      return gateway(path + "/submissions", token, {
        expectedSessionVersion: version,
        taskId: id(body.taskId),
        createRequestId: crypto.randomUUID(),
        sourceCode: body.sourceCode,
        language: body.language,
      });
    const action = z.enum(["start", "finalize"]).parse(body.action);
    return gateway(path + "/" + action, token, { expectedVersion: version });
  }
  if (!user.companyId) throw new ApiError(403, "Нужна компания");
  const title = z.string().trim().min(1).max(200).parse(body.title);
  if (body.id)
    return gateway(
      "/assessment/templates/" + id(body.id),
      token,
      { title, expectedVersion: body.version },
      "PATCH",
    );
  return gateway("/assessment/templates", token, {
    title,
    companyId: user.companyId,
    createRequestId: crypto.randomUUID(),
  });
});
