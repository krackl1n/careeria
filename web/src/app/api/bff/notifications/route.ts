import { session } from "@/server/auth";
import { gateway, route } from "@/server/gateway";
import { lookup, put } from "@/server/index-db";

export const dynamic = "force-dynamic";

export const GET = route(async () => {
  const { user, accessToken } = await session();
  const { notifications } = await gateway<{
    notifications: {
      id: string;
      title: string;
      body: string;
      createdAt: string;
    }[];
  }>("/notifications/inbox?pageSize=50", accessToken);
  const since = lookup<number>("lastRead", user.id) || 0;
  const items = (notifications || []).map((n) => ({
    ...n,
    read: Date.parse(n.createdAt) <= since,
    createdAt: new Date(n.createdAt).toLocaleString("ru-RU"),
    href: "/invitations",
  }));
  return {
    notifications: items,
    unreadCount: items.filter((n) => !n.read).length,
  };
});
export const PATCH = route(async () => {
  const { user } = await session();
  put("lastRead", user.id, Date.now());
  return { ok: true };
});
