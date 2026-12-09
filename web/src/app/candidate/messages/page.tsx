"use client";

import React, { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Send } from "lucide-react";
import type { Conversation } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { useRealtimeChannel } from "@/lib/realtime";
import { cn } from "@/lib/utils";

export default function CandidateMessagesPage() {
  const qc = useQueryClient();
  const [selectedId, setSelectedId] = useState<string>("conv-481");
  const [text, setText] = useState("");

  const { data } = useQuery<{ conversations: Conversation[] }>({
    queryKey: ["bff", "conversations"],
    queryFn: () => bffFetch("/api/bff/conversations"),
  });

  const { publishLocal } = useRealtimeChannel("conversations", () => {
    qc.invalidateQueries({ queryKey: ["bff", "conversations"] });
  });

  const sendMutation = useMutation({
    mutationFn: (body: string) =>
      bffFetch("/api/bff/conversations", {
        method: "POST",
        json: { conversationId: selectedId, body },
      }),
    onSuccess: async () => {
      setText("");
      publishLocal("msg", {});
      await qc.invalidateQueries({ queryKey: ["bff", "conversations"] });
    },
  });

  const conversations = data?.conversations ?? [];
  const active =
    conversations.find((c) => c.conversationId === selectedId) ??
    conversations[0];

  return (
    <div className="mx-auto max-w-6xl">
      <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white mb-4">
        Сообщения и контекстные чаты (Centrifugo Realtime)
      </h1>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-12 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-card overflow-hidden min-h-[540px]">
        <div className="lg:col-span-4 border-r border-slate-100 dark:border-slate-800 p-3 space-y-1.5">
          {conversations.map((c) => (
            <button
              key={c.conversationId}
              type="button"
              onClick={() => setSelectedId(c.conversationId)}
              className={cn(
                "w-full rounded-xl p-3 text-left transition",
                active?.conversationId === c.conversationId
                  ? "bg-brand-50 dark:bg-brand-950/60"
                  : "hover:bg-slate-50 dark:hover:bg-slate-800/50"
              )}
            >
              <div className="flex items-center justify-between">
                <span className="text-xs font-bold text-slate-900 dark:text-white">
                  {c.participantName}
                </span>
                <span className="text-[10px] text-emerald-600 font-semibold">
                  {c.contextType}
                </span>
              </div>
              <div className="mt-0.5 truncate text-[11px] text-slate-500">
                {c.vacancyTitle}
              </div>
            </button>
          ))}
        </div>

        <div className="lg:col-span-8 flex flex-col justify-between">
          {active && (
            <>
              <div className="border-b border-slate-100 dark:border-slate-800 px-5 py-3.5">
                <div className="text-sm font-bold">{active.participantName}</div>
                <div className="text-xs text-slate-500">
                  {active.companyName} • {active.vacancyTitle}
                </div>
              </div>

              <div className="flex-1 space-y-3 overflow-y-auto p-5 max-h-[390px]">
                {active.messages.map((m) => (
                  <div
                    key={m.messageId}
                    className={cn(
                      "max-w-[80%] rounded-2xl p-3 text-xs leading-relaxed",
                      m.senderRole === "CANDIDATE"
                        ? "ml-auto bg-brand-600 text-white"
                        : "bg-slate-100 dark:bg-slate-800 text-slate-800 dark:text-slate-100"
                    )}
                  >
                    <div className="text-[10px] font-bold opacity-75 mb-0.5">
                      {m.senderName}
                    </div>
                    {m.body}
                  </div>
                ))}
              </div>

              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  if (text.trim()) sendMutation.mutate(text.trim());
                }}
                className="flex gap-2 border-t border-slate-100 dark:border-slate-800 p-3.5"
              >
                <input
                  value={text}
                  onChange={(e) => setText(e.target.value)}
                  disabled={active.readOnly}
                  placeholder="Введите сообщение..."
                  className="flex-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3.5 py-2 text-xs"
                />
                <button
                  type="submit"
                  disabled={!text.trim() || active.readOnly}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 px-4 py-2 text-xs font-semibold text-white"
                >
                  <Send className="h-3.5 w-3.5" />
                  Отправить
                </button>
              </form>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
