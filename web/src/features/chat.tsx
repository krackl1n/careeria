"use client";
import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Send } from "lucide-react";
import { bffFetch } from "@/lib/bff-client";

type Room = {
  conversationId: string;
  participantName: string;
  vacancyTitle: string;
  readOnly: boolean;
};
type Inbox = {
  conversations: Room[];
  selected?: Room;
  messages: { id: string; body: string; own: boolean; createdAt: string }[];
};

export function Chat({ conversationId }: { conversationId?: string }) {
  const [selected, select] = useState("");
  const key = conversationId || selected;
  const [body, setBody] = useState("");
  const bottom = useRef<HTMLDivElement>(null);
  const qc = useQueryClient();
  const { data, error, isLoading } = useQuery({
    queryKey: ["bff", "conversations", key],
    queryFn: () =>
      bffFetch<Inbox>("/api/bff/conversations" + (key ? "?id=" + key : "")),
    refetchInterval: 4000,
  });
  const send = useMutation({
    mutationFn: (payload: unknown) =>
      bffFetch("/api/bff/conversations", { json: payload }),
    onSuccess: async () => {
      setBody("");
      await qc.invalidateQueries({ queryKey: ["bff", "conversations"] });
    },
  });
  const active = data?.selected;
  const last = data?.messages.at(-1)?.id;
  useEffect(() => {
    const el = bottom.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [last]);
  if (error) return <p role="alert">{error.message}</p>;
  if (isLoading) return <p className="muted">Загрузка диалогов…</p>;
  if (!active)
    return (
      <div className="panel muted">Здесь появится переписка после отклика.</div>
    );
  return (
    <div
      className={conversationId ? "" : "grid gap-4 lg:grid-cols-[17rem_1fr]"}
    >
      {!conversationId && (
        <aside className="panel space-y-2">
          {data.conversations.map((c) => (
            <button
              key={c.conversationId}
              className={
                "block w-full rounded-xl p-3 text-left " +
                (active.conversationId === c.conversationId
                  ? "bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-200"
                  : "")
              }
              onClick={() => {
                select(c.conversationId);
                setBody("");
              }}
            >
              <strong className="text-sm">{c.participantName}</strong>
              <div className="muted">{c.vacancyTitle}</div>
            </button>
          ))}
        </aside>
      )}
      <section className="panel min-w-0">
        <h2 className="font-bold">{active.participantName}</h2>
        <p className="muted">{active.vacancyTitle}</p>
        <div
          ref={bottom}
          className="my-4 flex h-72 flex-col gap-3 overflow-y-auto rounded-xl bg-slate-50 p-4 dark:bg-slate-950"
        >
          {!data.messages.length && (
            <span className="muted m-auto">Начните диалог</span>
          )}
          {data.messages.map((m) => (
            <div
              key={m.id}
              className={
                "max-w-[85%] whitespace-pre-wrap break-words rounded-xl px-4 py-2 text-sm " +
                (m.own
                  ? "self-end bg-brand-600 text-white"
                  : "self-start border bg-white dark:border-slate-800 dark:bg-slate-800")
              }
            >
              {m.body}
              <time className="ml-3 text-[10px] opacity-70">
                {new Date(m.createdAt).toLocaleTimeString("ru-RU", {
                  hour: "2-digit",
                  minute: "2-digit",
                })}
              </time>
            </div>
          ))}
        </div>
        {active.readOnly ? (
          <p>Чат закрыт</p>
        ) : (
          <form
            className="flex gap-2"
            onSubmit={(e) => {
              e.preventDefault();
              if (body.trim() && !send.isPending)
                send.mutate({
                  body,
                  conversationId: active.conversationId,
                  operationId: crypto.randomUUID(),
                });
            }}
          >
            <input
              aria-label="Сообщение"
              maxLength={4000}
              className="field flex-1"
              placeholder="Напишите сообщение…"
              value={body}
              onChange={(e) => setBody(e.target.value)}
            />
            <button
              className="primary"
              aria-label="Отправить сообщение"
              disabled={!body.trim() || send.isPending}
            >
              <Send size={17} />
            </button>
          </form>
        )}
        {send.error && <p className="text-rose-600">{send.error.message}</p>}
      </section>
    </div>
  );
}
