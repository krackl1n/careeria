"use client";
import { WorkspaceError, WorkspaceState } from "@/components/workspace-state";
import { Card } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";

import React from "react";
import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, Clock, TrendingDown, Users } from "lucide-react";
import type { hiringMetrics } from "@/domain/hiring-metrics";
import { Skeleton } from "@/components/ui/skeleton";
import { bffFetch } from "@/lib/bff-client";

export default function RecruiterAnalyticsPage() {
  const { data, isLoading, refetch } = useQuery<
    ReturnType<typeof hiringMetrics>
  >({
    queryKey: ["bff", "applications", "analytics"],
    queryFn: () => bffFetch("/api/bff/applications?scope=analytics"),
    refetchInterval: 10000,
  });
  if (isLoading) return <Skeleton className="h-64" />;
  if (!data) return <WorkspaceError retry={() => refetch()} />;
  if (!data.total)
    return (
      <div className="workspace-page">
        <h1 className="text-2xl font-semibold">Аналитика найма</h1>
        <WorkspaceState
          kind="application"
          title="Пока нет данных для отчёта"
          description="Когда поступят отклики, здесь появятся показатели по этапам найма."
          action={{ label: "К вакансиям", href: "/recruiter/vacancies" }}
        />
      </div>
    );
  const amount = (value: number | null, unit: string) =>
    value === null ? "—" : value.toLocaleString("ru-RU") + unit;
  return (
    <div className="workspace-page">
      <div>
        <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
          Аналитика найма
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Показатели компании за всё время. В расчёт первого ответа входят
          сообщения рекрутера, кроме автоматического подтверждения отклика.
        </p>
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {[
          {
            icon: TrendingDown,
            title: "Средний Time-to-Fill",
            value: amount(data.fillDays, " дн."),
            sub: `От публикации до первого найма · вакансий ${data.filled}`,
            accent: "text-emerald-600",
          },
          {
            icon: Clock,
            title: "Первый ответ соискателю",
            value: amount(data.firstResponseHours, " ч"),
            sub: `Ответ за 24 часа · ${data.withinDay} из ${data.answered} с ответом`,
            accent: "text-brand-600",
          },
          {
            icon: CheckCircle2,
            title: "Принятие офферов",
            value: amount(data.acceptance, "%"),
            sub: `Принято ${data.accepted} из ${data.sent} отправленных`,
            accent: "text-emerald-600",
          },
          {
            icon: Users,
            title: "Активных кандидатов",
            value: String(data.active),
            sub: `Всего откликов · ${data.total}`,
            accent: "text-brand-600",
          },
        ].map((card) => {
          const Icon = card.icon;
          return (
            <Card key={card.title} className="p-5">
              <div className="flex items-center justify-between text-xs font-semibold text-slate-500">
                <span>{card.title}</span>
                <Icon className={`h-4 w-4 ${card.accent}`} />
              </div>
              <div className="mt-2 text-2xl font-semibold text-slate-900 dark:text-white">
                {card.value}
              </div>
              <div className="mt-1 text-[11px] text-slate-500">{card.sub}</div>
            </Card>
          );
        })}
      </div>

      <Card asChild className="p-6 space-y-4">
        <section>
          <h2 className="text-base font-semibold text-slate-900 dark:text-white">
            Доля откликов, побывавших на каждом этапе
          </h2>
          <div className="space-y-3.5">
            {data.funnel.map((row) => (
              <div key={row.label} className="space-y-1">
                <div className="flex justify-between text-xs font-semibold">
                  <span>{row.label}</span>
                  <span className="text-slate-500">
                    {row.count} откл. ({row.pct}%)
                  </span>
                </div>
                <Progress
                  aria-label="Доля откликов"
                  value={row.pct}
                  className="mt-2"
                />
              </div>
            ))}
          </div>
        </section>
      </Card>
    </div>
  );
}
