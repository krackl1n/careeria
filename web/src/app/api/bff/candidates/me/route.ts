import { route } from "@/server/gateway";
import { self, profile, update, change } from "@/server/candidates";

export const dynamic = "force-dynamic";

export const GET = route(async () => {
  const { user, token, own } = await self();
  return { profile: await profile(user, token, own) };
});
export const PATCH = route(async (req) => update(await req.json()));
export const POST = route(async (req) => change(await req.json()));
