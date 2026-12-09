import { NextRequest, NextResponse } from "next/server";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import { getStore } from "@/server/store";

export async function GET() {
  const store = getStore();
  const session = getServerSession();
  const role = session?.user?.role;
  const items = role
    ? store.notifications.filter((n) => n.recipientRole === role)
    : store.notifications;

  return NextResponse.json({
    notifications: items,
    unreadCount: items.filter((n) => !n.read).length,
  });
}

export async function PATCH(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const store = getStore();
  const session = getServerSession();
  const role = session?.user?.role;

  for (const n of store.notifications) {
    if (!role || n.recipientRole === role) {
      n.read = true;
    }
  }
  return NextResponse.json({ ok: true });
}
