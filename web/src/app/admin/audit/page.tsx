"use client";

import { Input } from "@/components/ui/input";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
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
      e.badgeLabel.toLowerCase().includes(query.toLowerCase()),
  );

  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
            История проверок организации
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Здесь владелец видит статус заявок и причины решений по реквизитам.
          </p>
        </div>

        <div className="relative w-full sm:w-72">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
          <Input
            aria-label="Поиск по номеру или статусу"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Поиск по номеру или статусу"
            className="pl-8 pr-3 text-xs"
          />
        </div>
      </div>

      <Card className="p-6 space-y-3">
        {!events.length && <p className="text-sm">Заявок не найдено</p>}
        {events.map((ev) => (
          <div
            key={ev.id}
            className="flex flex-col gap-1.5 sm:flex-row sm:items-center sm:justify-between rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4 text-xs"
          >
            <div className="space-y-1">
              <div className="flex items-center gap-2">
                <span className="font-semibold text-slate-900 dark:text-white">
                  {ev.actorName}
                </span>
                <Badge
                  variant="outline"
                  className="rounded-md bg-brand-50 dark:bg-brand-950 px-2 py-0.5 text-[10px] font-semibold text-brand-700 dark:text-brand-300"
                >
                  {ev.badgeLabel}
                </Badge>
              </div>
              <p className="text-slate-600 dark:text-slate-300">{ev.summary}</p>
            </div>
            <div className="flex items-center gap-1.5 text-[11px] text-slate-400 shrink-0">
              <ShieldCheck className="h-3.5 w-3.5 text-emerald-600" />
              {ev.occurredAt}
            </div>
          </div>
        ))}
      </Card>
    </div>
  );
}
