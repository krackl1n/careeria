import { languages } from "@/domain/languages";
import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import { api, GatewayError } from "./gateway";

const uuid = z.string().uuid();
const version = z.string().regex(/^[1-9]\d{0,18}$/);
const solution = z.object({
  createRequestId: uuid,
  taskId: uuid,
  language: z.enum(languages),
  sourceCode: z
    .string()
    .min(1)
    .refine((code) => Buffer.byteLength(code) <= 262144),
  expectedSessionVersion: version,
});

export async function assessmentSession(
  req: NextRequest,
  path: string[],
  token: string,
) {
  const [, id, action, attempt] = path;
  const base = "/api/v1/assessment/sessions/" + uuid.parse(id);
  if (req.method === "GET") {
    if (path.length === 2) return NextResponse.json(await api(base, token));
    if (path.length === 4 && action === "submissions")
      return NextResponse.json(
        await api(base + "/submissions/" + uuid.parse(attempt), token),
      );
  }
  if (req.method === "POST" && path.length === 3) {
    if (action === "live-coding")
      return NextResponse.json(
        await api(base + "/live-coding/access", token, {}),
      );
    if (action === "start" || action === "finalize") {
      const body = z
        .object({ expectedVersion: version })
        .parse(await req.json());
      return NextResponse.json(await api(base + "/" + action, token, body));
    }
    if (action === "submissions")
      return NextResponse.json(
        await api(
          base + "/submissions",
          token,
          solution.parse(await req.json()),
        ),
      );
  }
  throw new GatewayError(404, "Операция оценивания не найдена");
}
