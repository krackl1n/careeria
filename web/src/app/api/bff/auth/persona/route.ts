import { session } from "@/server/auth";
import { ApiError, route } from "@/server/gateway";
import { saveSession } from "@/server/session";
import { roles } from "@/server/access";

export const POST = route(async (request) => {
  const s = await session();
  const { role } = await request.json();
  if (!roles(s.user).includes(role))
    throw new ApiError(403, "Это рабочее место недоступно");
  s.user.role = role;
  saveSession(s);
  return { user: s.user, authenticated: true };
});
