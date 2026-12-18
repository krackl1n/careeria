
import { NextRequest, NextResponse } from "next/server";
import { getServerSession, verifyCsrfRequest } from "../session";
import { getStore } from "../store";
import type { SessionUser } from "@/domain/types";

function inbox(user?: SessionUser) {
  return getStore().notifications.filter(
    (n) =>
      n.recipientRole === user?.role &&
      (user?.role === "CANDIDATE"
        ? (n.contactRequest?.candidateId ?? n.candidateId ?? "cand-sokolov") ===
          user.candidateId
        : (n.companyId ?? "comp-careeria") === user?.companyId),
  );
}

async function handleGET() {
  const items = inbox(getServerSession()?.user);
  return NextResponse.json({
    notifications: items,
    unreadCount: items.filter((n) => !n.read).length,
  });
}

async function handlePATCH(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;
  const user = getServerSession()?.user;
  const items = inbox(user);
  const body = await request.json().catch(() => null);
  if (body?.action === "respond") {
    const item = items.find((n) => n.id === body.id);
    const consent = item?.contactRequest;
    const candidate = getStore().candidates.find(
      (c) => c.candidateId === user?.candidateId,
    );
    if (
      !item ||
      !consent ||
      !candidate ||
      user?.role !== "CANDIDATE" ||
      typeof body.accept !== "boolean"
    ) {
      return NextResponse.json(
        { error: { message: "Запрос недоступен" } },
        { status: 403 },
      );
    }
    if (consent.status !== "pending")
      return NextResponse.json(
        { error: { message: "Ответ уже сохранён" } },
        { status: 409 },
      );
    if (
      body.accept &&
      !candidate.contactsUnlockedForCompanyIds.includes(consent.companyId)
    ) {
      candidate.contactsUnlockedForCompanyIds.push(consent.companyId);
    }
    consent.status = body.accept ? "accepted" : "declined";
    item.read = true;
  } else if (body && Object.keys(body).length === 0) {
    for (const n of items) n.read = true;
  } else
    return NextResponse.json(
      { error: { message: "Некорректный запрос" } },
      { status: 400 },
    );
  return NextResponse.json({ ok: true });
}

export const GET = handleGET;

export const PATCH = handlePATCH;
