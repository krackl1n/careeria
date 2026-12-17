import { session } from "@/server/auth";
import { route } from "@/server/gateway";
import { change, detail } from "@/server/hiring";

export const dynamic = "force-dynamic";

export const GET = route(async (_, { params }) =>
  detail(await session(), params.id),
);
export const PATCH = route(async (req, { params }) =>
  change(await session(), params.id, await req.json()),
);
