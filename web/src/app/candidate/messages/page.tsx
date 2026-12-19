"use client";
import Link from "next/link";

import { Card } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import React, { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { getRoleDefaultPath } from "@/lib/utils";
import { Send, ArrowLeft } from "lucide-react";
import type { Conversation } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { useRealtimeChannel } from "@/lib/realtime";
import { useAppUi, useSessionQuery } from "@/components/providers";
import { cn } from "@/lib/utils";

export default function CandidateMessagesPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const { data: session } = useSessionQuery();
  const [selectedId, setSelectedId] = useState(() =>
    typeof window === "undefined"
      ? ""
      : new URLSearchParams(location.search).get("conversation") || "",
  );
  const [text, setText] = useState("");

  const { data, isPending, isError, refetch } = useQuery<{
    conversations: Conversation[];
  }>({
    queryKey: ["bff", "conversations", session?.user?.id],
    enabled: !!session?.user,
    refetchInterval: 4000,
    queryFn: () => bffFetch("/api/bff/conversations"),
  });

  const { publishLocal } = useRealtimeChannel("conversations", () => {
    qc.invalidateQueries({ queryKey: ["bff", "conversations"] });
  });

  const sendMutation = useMutation({
    mutationFn: (body: string) =>
      bffFetch("/api/bff/conversations", {
        method: "POST",
        json: { conversationId: active?.conversationId, body },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      setText("");
      publishLocal("msg", {});
      await qc.invalidateQueries({ queryKey: ["bff", "conversations"] });
    },
  });

  const conversations = data?.conversations ?? [];
  const active =
    conversations.find((c) => c.conversationId === selectedId) ??
    (selectedId ? undefined : conversations[0]);

  const panel = React.useRef<HTMLDivElement>(null);
  const last = active?.messages.at(-1)?.messageId;
  React.useEffect(() => {
    if (panel.current) panel.current.scrollTop = panel.current.scrollHeight;
  }, [last, selectedId]);
  const candidate = session?.user?.role === "CANDIDATE";
  return (
    <div className="workspace-page">
      <div className="workspace-heading">
        <h1>Сообщения</h1>
        {(session?.user?.role === "RECRUITER" ||
          session?.user?.companyRole === "OWNER") &&
        active ? (
          <Button asChild>
            <Link href="/recruiter/talents">Найти кандидата</Link>
          </Button>
        ) : null}
      </div>
      {isPending ? (
        <p role="status">Загружаем переписку…</p>
      ) : isError && !data ? (
        <WorkspaceError retry={() => refetch()} />
      ) : !active && selectedId ? (
        <Button variant="outline" onClick={() => setSelectedId("")}>
          Вернуться к списку диалогов
        </Button>
      ) : !active ? (
        <WorkspaceState
          kind="messages"
          title="Пока нет переписки"
          description={
            candidate
              ? "Начните диалог на странице вакансии или в карточке отклика."
              : "Здесь появятся вопросы соискателей и ответы на ваши сообщения."
          }
          action={
            candidate
              ? { label: "Выбрать вакансию", href: "/" }
              : session?.user?.role === "RECRUITER" ||
                  session?.user?.companyRole === "OWNER"
                ? { label: "Найти кандидата", href: "/recruiter/talents" }
                : {
                    label: "Вернуться в кабинет",
                    href: session?.user
                      ? getRoleDefaultPath(session.user.role)
                      : "/",
                  }
          }
        />
      ) : (
        <Card
          className={cn(
            "grid grid-cols-1 gap-0 overflow-hidden p-0 md:grid-cols-[minmax(15rem,32%)_1fr] grid-rows-1 md:h-[calc(100dvh-11rem)] md:min-h-96",
            selectedId
              ? "h-[calc(100dvh-10rem)]"
              : "max-h-[calc(100dvh-10rem)]",
          )}
        >
          <div
            className={cn(
              "space-y-1 overflow-y-auto border-r p-2",
              selectedId && "hidden md:block",
            )}
          >
            {conversations.map((c) => {
              const latest = c.messages.at(-1);
              return (
                <Button
                  variant="plain"
                  size="auto"
                  key={c.conversationId}
                  onClick={() => {
                    setSelectedId(c.conversationId);
                    setText("");
                  }}
                  className={cn(
                    "flex w-full items-center justify-start gap-3 rounded-lg p-3 text-left",
                    active === c
                      ? "bg-brand-50 dark:bg-brand-950"
                      : "hover:bg-muted",
                  )}
                >
                  <Avatar>
                    <AvatarFallback>{c.participantInitials}</AvatarFallback>
                  </Avatar>
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-semibold">
                      {candidate && c.companyName
                        ? c.companyName
                        : c.participantName}
                    </span>
                    <span className="block truncate text-xs">
                      {[
                        candidate && c.companyName
                          ? c.participantName
                          : c.companyName,
                        c.vacancyTitle,
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </span>
                    <span className="block truncate text-xs text-muted-foreground">
                      {latest
                        ? (latest.senderId === session?.user?.id
                            ? "Вы: "
                            : "") + latest.body
                        : "Начните переписку"}
                    </span>
                  </span>
                </Button>
              );
            })}
          </div>
          <div
            className={cn(
              "min-w-0 flex-col",
              selectedId ? "flex" : "hidden md:flex",
            )}
          >
            <div className="flex items-center gap-3 border-b p-4 text-sm font-semibold">
              <Button
                size="icon"
                variant="ghost"
                aria-label="К диалогам"
                className="md:hidden"
                onClick={() => setSelectedId("")}
              >
                <ArrowLeft />
              </Button>
              <div className="min-w-0">
                <p className="truncate">
                  {[active.participantName, active.companyName]
                    .filter(Boolean)
                    .join(" · ")}
                </p>
                <p className="truncate text-xs font-normal text-muted-foreground">
                  {active.vacancyTitle}
                </p>
              </div>
            </div>
            <div
              ref={panel}
              role="log"
              className="flex-1 space-y-3 overflow-y-auto p-5"
            >
              {!last && (
                <p className="text-sm text-muted-foreground">
                  Напишите первое сообщение
                </p>
              )}
              {active.messages.map((m) => (
                <div
                  key={m.messageId}
                  className={cn(
                    "w-fit max-w-[85%] rounded-2xl p-3 text-sm [overflow-wrap:anywhere] leading-relaxed",
                    m.senderId === session?.user?.id
                      ? "ml-auto bg-brand-600 text-white"
                      : "bg-slate-100 dark:bg-slate-800 text-slate-800 dark:text-slate-100",
                  )}
                >
                  <div className="text-[10px] font-semibold opacity-75 mb-0.5">
                    {m.senderName} ·{" "}
                    {new Date(m.createdAt).toLocaleString("ru-RU", {
                      day: "numeric",
                      month: "short",
                      hour: "2-digit",
                      minute: "2-digit",
                    })}
                  </div>
                  <span className="whitespace-pre-wrap">{m.body}</span>
                  {m.attachmentName && (
                    <a
                      className="block underline break-all"
                      download
                      href={`/api/bff/conversations/${active.conversationId}/attachments?message=${m.messageId}`}
                    >
                      {m.attachmentName}
                    </a>
                  )}
                  {m.interviewWidget &&
                    active.applicationId &&
                    session?.user?.role === "CANDIDATE" && (
                      <a
                        className="block underline mt-2"
                        href={"/candidate/applications/" + active.applicationId}
                      >
                        Ответить на приглашение ·{" "}
                        {m.interviewWidget.scheduledLabel}
                      </a>
                    )}
                </div>
              ))}
            </div>

            {active.readOnly ? (
              <p className="border-t p-4 text-sm text-muted-foreground">
                Диалог доступен только для чтения
              </p>
            ) : (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  if (
                    text.trim() &&
                    !sendMutation.isPending &&
                    !active.readOnly
                  )
                    sendMutation.mutate(text.trim());
                }}
                className="flex gap-2 border-t border-slate-100 dark:border-slate-800 p-3.5"
              >
                <Input
                  aria-label="Введите сообщение..."
                  value={text}
                  onChange={(e) => setText(e.target.value)}
                  maxLength={4000}
                  disabled={sendMutation.isPending}
                  placeholder="Введите сообщение..."
                  className="flex-1 bg-slate-50 dark:bg-slate-800 px-3.5 text-xs"
                />
                <Button
                  size="auto"
                  type="submit"
                  disabled={!text.trim() || sendMutation.isPending}
                  className="gap-1.5 px-4 py-2 text-xs"
                >
                  <Send className="h-3.5 w-3.5" />
                  Отправить
                </Button>
              </form>
            )}
          </div>
        </Card>
      )}
    </div>
  );
}
