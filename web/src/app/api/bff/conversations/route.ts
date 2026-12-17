import { NextRequest, NextResponse } from "next/server";
import { chatMessageSchema } from "@/domain/schemas";
import { getServerSession, verifyCsrfRequest } from "@/server/session";
import {
  appendStoreChatMessage,
  getPersonaUser,
  getStore,
} from "@/server/store";

export const dynamic = "force-dynamic";

export async function GET() {
  const store = getStore();
  return NextResponse.json({ conversations: store.conversations });
}

export async function POST(request: NextRequest) {
  const csrfError = verifyCsrfRequest(request);
  if (csrfError) return csrfError;

  const session = getServerSession();
  const sender = session?.user ?? getPersonaUser("CANDIDATE");
  const raw = await request.json().catch(() => ({}));

  if (raw?.action === "react") {
    const store = getStore();
    const conv = store.conversations.find(
      (c) => c.conversationId === raw.conversationId
    );
    const msg = conv?.messages.find((m) => m.messageId === raw.messageId);
    if (msg) {
      const emoji = String(raw.emoji || "👍");
      const found = msg.reactions.find((r) => r.emoji === emoji);
      if (found) found.count += 1;
      else msg.reactions.push({ emoji, count: 1 });
    }
    return NextResponse.json({ conversations: store.conversations });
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
      { status: 400 }
    );
  }

  const res = appendStoreChatMessage({
    conversationId: String(raw?.conversationId || "conv-481"),
    sender,
    body: parsed.data.body,
    attachmentName: raw?.attachmentName ? String(raw.attachmentName) : undefined,
  });

  if (!res.ok) {
    return NextResponse.json(
      { error: { code: "CHAT_READ_ONLY", message: res.error } },
      { status: 409 }
    );
  }

  return NextResponse.json({ message: res.message }, { status: 201 });
}
