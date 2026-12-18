
import { denied, applicationIds } from "../access";
import { NextRequest, NextResponse } from "next/server";
import { chatMessageSchema } from "@/domain/schemas";
import { getServerSession, verifyCsrfRequest } from "../session";
import { appendStoreChatMessage, getStore } from "../store";

export const dynamic = "force-dynamic";

async function handleGET() {
  const store = getStore();
  const user = getServerSession()?.user;
  if (!user) return denied();
  const ids = applicationIds(user);
  return NextResponse.json({
    conversations: store.conversations
      .filter((c) => c.applicationId && ids.has(c.applicationId))
      .map((c) => {
        const a = store.applications.find(
          (a) => a.applicationId === c.applicationId,
        );
        return user.role !== "CANDIDATE" && a
          ? {
              ...c,
              participantName: a.candidateName,
              participantInitials: a.candidateInitials,
            }
          : c;
      }),
  });
}

async function handlePOST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const session = getServerSession();
  const sender = session?.user;
  if (!sender) return denied();
  const raw = await request.json().catch(() => ({}));

  const conv = getStore().conversations.find(
    (c) => c.conversationId === raw?.conversationId,
  );
  if (!conv?.applicationId || !applicationIds(sender).has(conv.applicationId))
    return denied();
  if (conv.readOnly) return denied("Диалог закрыт", 409);
  if (raw.action === "react") {
    const msg = conv?.messages.find((m) => m.messageId === raw.messageId);
    if (msg) {
      const emoji = String(raw.emoji || "👍");
      const found = msg.reactions.find((r) => r.emoji === emoji);
      if (found) found.count += 1;
      else msg.reactions.push({ emoji, count: 1 });
    }
    return GET();
  }

  const parsed = chatMessageSchema.safeParse({ body: raw?.body });
  if (!parsed.success) {
    return NextResponse.json(
      {
        error: {
          code: "INVALID_MESSAGE",
          message: parsed.error.issues[0]?.message || "Введите сообщение",
        },
      },
      { status: 400 },
    );
  }

  const res = appendStoreChatMessage({
    conversationId: conv.conversationId,
    sender,
    body: parsed.data.body,
  });

  if (!res.ok) {
    return NextResponse.json(
      { error: { code: "CHAT_READ_ONLY", message: res.error } },
      { status: 409 },
    );
  }

  return NextResponse.json({ message: res.message }, { status: 201 });
}

export const GET = handleGET;

export const POST = handlePOST;
