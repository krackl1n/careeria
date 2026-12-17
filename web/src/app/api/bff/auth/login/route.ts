import { start } from "@/server/auth";
import { route } from "@/server/gateway";

export const POST = route(async (request) =>
  start(await request.json(), false),
);
