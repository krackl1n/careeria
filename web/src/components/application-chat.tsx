"use client";
import { useEffect, useRef, useState } from "react";
import { Send } from "lucide-react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { JobApplication, Conversation } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { Button } from "./ui/button";
import { Card } from "./ui/card";
import { Textarea } from "./ui/textarea";
import { useAppUi, useSessionQuery } from "./providers";

export function ApplicationChat({ app }: { app: JobApplication }) {
  const { data: session } = useSessionQuery();
  const { notify } = useAppUi();
  const qc = useQueryClient();
  const [body, setBody] = useState("");
  const { data, isPending, isError, refetch } = useQuery<{
    conversations: Conversation[];
  }>({
    queryKey: ["bff", "conversations", session?.user?.id, app.vacancyId],
    queryFn: () =>
      bffFetch("/api/bff/conversations?vacancyId=" + app.vacancyId),
    refetchInterval: 4000,
  });
  const chat = data?.conversations[0];
  const log = useRef<HTMLDivElement>(null);
  const last = chat?.messages.at(-1)?.messageId;
  useEffect(() => {
    if (log.current) log.current.scrollTop = log.current.scrollHeight;
  }, [last]);
  const prefix =
    chat?.vacancyTitle === app.vacancyTitle &&
    chat.companyName === app.companyName
      ? ""
      : "По вакансии «" + app.vacancyTitle + "»\n";
  const send = useMutation({
    mutationFn: () =>
      bffFetch("/api/bff/conversations", {
        json: {
          ...(prefix || !chat
            ? { vacancyId: app.vacancyId }
            : { conversationId: chat.conversationId }),
          body: prefix + body.trim(),
        },
      }),
    onSuccess: () => {
      setBody("");
      return qc.invalidateQueries({ queryKey: ["bff", "conversations"] });
    },
    onError: (e) => notify(e.message, "error"),
  });
  return (
    <Card className="min-w-0 gap-0 overflow-hidden py-0 lg:col-span-6">
      <header className="border-b p-5">
        <h2 className="font-semibold">
          {app.companyName || "Чат с работодателем"}
        </h2>
        <p className="text-sm text-muted-foreground">
          {chat
            ? chat.participantName + " · Общий диалог с рекрутером"
            : app.vacancyTitle}
        </p>
      </header>
      <div
        ref={log}
        role="log"
        className="h-64 space-y-3 overflow-y-auto p-4 text-sm"
      >
        {isPending ? (
          "Загружаем переписку…"
        ) : isError && !data ? (
          <div>
            Не удалось открыть переписку.{" "}
            <Button variant="link" onClick={() => refetch()}>
              Повторить
            </Button>
          </div>
        ) : !last ? (
          <p className="text-muted-foreground">
            Задайте вопрос об условиях работы или следующем этапе отбора. Ответ
            появится здесь и в сообщениях.
          </p>
        ) : (
          chat?.messages.map((m) => (
            <div
              key={m.messageId}
              className={
                "w-fit max-w-[88%] rounded-2xl px-4 py-2 [overflow-wrap:anywhere] " +
                (m.senderId === session?.user?.id
                  ? "ml-auto bg-primary text-primary-foreground"
                  : "bg-muted")
              }
            >
              <div className="mb-1 text-xs opacity-80">
                {m.senderName} ·{" "}
                {new Date(m.createdAt).toLocaleString("ru-RU", {
                  day: "numeric",
                  month: "short",
                  hour: "2-digit",
                  minute: "2-digit",
                })}
              </div>
              <p className="whitespace-pre-wrap">{m.body}</p>
            </div>
          ))
        )}
      </div>
      <form
        className="mt-auto flex items-end gap-2 border-t p-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (body.trim() && !send.isPending && data && !chat?.readOnly)
            send.mutate();
        }}
      >
        <Textarea
          aria-label="Сообщение работодателю"
          className="min-h-10 max-h-32"
          rows={1}
          placeholder={
            chat?.readOnly ? "Диалог закрыт" : "Сообщение работодателю"
          }
          value={body}
          onChange={(e) => setBody(e.target.value)}
          maxLength={4000 - prefix.length}
          disabled={send.isPending || !data || chat?.readOnly}
          onKeyDown={(e) => {
            if (
              e.key === "Enter" &&
              !e.shiftKey &&
              !e.nativeEvent.isComposing
            ) {
              e.preventDefault();
              e.currentTarget.form?.requestSubmit();
            }
          }}
        />
        <Button
          size="icon"
          aria-label="Отправить сообщение"
          disabled={!body.trim() || send.isPending || !data || chat?.readOnly}
        >
          <Send />
        </Button>
      </form>
    </Card>
  );
}
