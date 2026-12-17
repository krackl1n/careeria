import { verify } from "@/server/auth";
import { route } from "@/server/gateway";

export const POST = route(async (request) => verify(await request.json()));
