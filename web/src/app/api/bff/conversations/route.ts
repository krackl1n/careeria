import { z } from "zod";
import { session } from "@/server/auth";
import { route, gateway, id } from "@/server/gateway";
import { links } from "@/server/hiring";

type Chat = {
  id: string;
  contextId: string;
  updatedAt: string;
  status: string;
  version: string;
  lastMessageSequence: string;
};
type Message = {
  id: string;
  content: string;
  senderId: string;
  createdAt: string;
};
const path = "/communication/conversations";
export const dynamic = "force-dynamic";

export const GET = route(async (req) => {
  const { user, accessToken } = await session();
  const chats = await gateway<{
    conversations: { conversation: Chat; lastReadSequence: string }[];
  }>(path + "?pageSize=50", accessToken);
  const index = links(user);
  const key = req.nextUrl.searchParams.get("id");
  const list = (chats.conversations || []).map(
    ({ conversation: c, lastReadSequence }) => {
      const ref = index.find((a) => a.conversationId === c.id);
      return {
        conversationId: c.id,
        participantName: ref
          ? user.id === ref.actor
            ? ref.companyName
            : ref.candidateName
          : "Диалог",
        vacancyTitle: ref?.vacancyTitle,
        readOnly: c.status !== "CONVERSATION_STATUS_ACTIVE",
        unreadCount:
          Number(c.lastMessageSequence) - Number(lastReadSequence || 0),
      };
    },
  );
  const selected = key ? list.find((c) => c.conversationId === key) : list[0];
  const page = selected
    ? await gateway<{ messages: { message: Message }[] }>(
        path + "/" + id(selected.conversationId) + "/messages?pageSize=50",
        accessToken,
      )
    : undefined;
  const messages = (page?.messages || [])
    .map(({ message: m }) => ({
      id: m.id,
      body: m.content,
      own: m.senderId === user.id,
      createdAt: m.createdAt,
    }))
    .sort((a, b) => a.createdAt.localeCompare(b.createdAt));
  return { conversations: list, selected, messages };
});
export const POST = route(async (req) => {
  const { accessToken } = await session();
  const input = z
    .object({
      conversationId: z.string().uuid(),
      body: z.string().trim().min(1).max(4000),
      operationId: z.string().uuid(),
    })
    .parse(await req.json());
  const url = path + "/" + input.conversationId;
  const { conversation } = await gateway<{ conversation: Chat }>(
    url,
    accessToken,
  );
  await gateway(url + "/messages", accessToken, {
    operationId: input.operationId,
    content: input.body,
    expectedConversationVersion: conversation.version,
  });
  return { ok: true };
});
