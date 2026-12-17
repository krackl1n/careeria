"use client";

import React, { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Search, ShieldCheck } from "lucide-react";
import type { AuditEventRecord } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";

export default function AdminFullAuditPage() {
  const [query, setQuery] = useState("");
  const { data } = useQuery<{ auditEvents: AuditEventRecord[] }>({
    queryKey: ["bff", "admin"],
    queryFn: () => bffFetch("/api/bff/admin"),
  });

  const events = (data?.auditEvents ?? []).filter(
    (e) =>
      !query.trim() ||
      e.summary.toLowerCase().includes(query.toLowerCase()) ||
      e.actorName.toLowerCase().includes(query.toLowerCase()) ||
      e.badgeLabel.toLowerCase().includes(query.toLowerCase())
  );

  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
            Неизменяемый журнал аудита безопасности и кадровых решений
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Стопроцентная фиксация автора, метки времени и содержания операций по требованиям ГОСТ 34.602-2020 и 152-ФЗ.
          </p>
        </div>

        <div className="relative w-full sm:w-72">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Поиск по автору или событию..."
            className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 py-2 pl-8 pr-3 text-xs"
          />
        </div>
      </div>

      <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-3">
        {events.map((ev) => (
          <div
            key={ev.id}
            className="flex flex-col gap-1.5 sm:flex-row sm:items-center sm:justify-between rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4 text-xs"
          >
            <div className="space-y-1">
              <div className="flex items-center gap-2">
                <span className="font-bold text-slate-900 dark:text-white">
                  {ev.actorName}
                </span>
                <span className="rounded-md bg-brand-50 dark:bg-brand-950 px-2 py-0.5 text-[10px] font-bold text-brand-700 dark:text-brand-300">
                  {ev.badgeLabel}
                </span>
              </div>
              <p className="text-slate-600 dark:text-slate-300">{ev.summary}</p>
            </div>
            <div className="flex items-center gap-1.5 text-[11px] text-slate-400 shrink-0">
              <ShieldCheck className="h-3.5 w-3.5 text-emerald-600" />
              {ev.occurredAt}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
