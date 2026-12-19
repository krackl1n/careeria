
import { readFile } from "../../../objects";
import { NextRequest, NextResponse } from "next/server";
import { getServerSession, verifyCsrfRequest } from "../../../session";
import { getStore, appendStoreChatMessage } from "../../../store";
import { applicationIds, denied } from "../../../access";

function context(id: string) {
  const user = getServerSession()?.user;
  const conv = getStore().conversations.find((c) => c.conversationId === id);
  if (
    user &&
    conv?.applicationId &&
    applicationIds(user).has(conv.applicationId)
  )
    return { user, conv };
}
type Context = { params: Promise<{ id: string }> };
async function handleGET(req: NextRequest, route: Context) {
  const params = await route.params;
  const ctx = context(params.id);
  if (!ctx) return denied();
  const id = req.nextUrl.searchParams.get("message");
  const msg = ctx.conv.messages.find((m) => m.messageId === id);
  const file = msg && (await readFile(getStore(), msg.messageId));
  if (!file || !msg?.attachmentName) return denied("Файл не найден", 404);
  return new Response(file, {
    headers: {
      "Cache-Control": "private, no-store",
      "Content-Type": "application/octet-stream",
      "Content-Disposition":
        "attachment; filename*=UTF-8''" +
        encodeURIComponent(msg.attachmentName).replace(/'/g, "%27"),
    },
  });
}
async function handlePOST(req: NextRequest, route: Context) {
  const params = await route.params;
  const csrf = verifyCsrfRequest(req);
  if (csrf) return csrf;
  const ctx = context(params.id);
  if (!ctx) return denied();
  const max = 50 * 1024 * 1024;
  if (Number(req.headers.get("content-length")) > max + 65536)
    return denied("Файл больше 50 МБ", 413);
  const file = (await req.formData().catch(() => null))?.get("file");
  if (
    !file ||
    typeof file === "string" ||
    !file.size ||
    file.size > max ||
    !/[.](pdf|docx|png|jpe?g|txt)$/i.test(file.name)
  )
    return denied("Выберите PDF, DOCX, TXT, PNG или JPEG до 50 МБ", 400);
  const result = appendStoreChatMessage({
    sender: ctx.user,
    conversationId: params.id,
    body: "Вложение",
    attachmentName: file.name,
  });
  if (!result.message) return denied(result.error, 409);
  const store = getStore();
  (store.files ??= new Map<string, Blob>()).set(result.message.messageId, file);
  result.message.attachmentSizeLabel = Math.ceil(file.size / 1024) + " КБ";
  return NextResponse.json({ message: result.message }, { status: 201 });
}

export const GET = handleGET;

export const POST = handlePOST;
