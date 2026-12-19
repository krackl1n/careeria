"use client";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";

import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import React from "react";
import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, Lock, Star } from "lucide-react";
import type { InterviewSession, JobOffer } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { formatRubles } from "@/lib/utils";

export default function ManagerOffersAndProtocolsPage() {
  const { data, isLoading, isError, refetch } = useQuery<{
    interviews: InterviewSession[];
    offers: JobOffer[];
  }>({
    queryKey: ["bff", "applications", "manager-offers"],
    queryFn: () => bffFetch("/api/bff/applications"),
  });

  const protocols = (data?.interviews ?? []).filter((iv) => iv.feedback);
  const offers = data?.offers ?? [];

  if (isLoading) return <p role="status">Загружаем результаты…</p>;
  if (isError) return <WorkspaceError retry={() => refetch()} />;
  return (
    <div className="workspace-page">
      <div>
        <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
          Итоговые протоколы оценки и согласование офферов
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Здесь собраны результаты интервью и предложения о работе.
        </p>
      </div>

      <section className="space-y-3.5">
        <h2 className="text-base font-semibold">
          Сохранённые протоколы технических интервью
        </h2>
        {!protocols.length && (
          <WorkspaceState
            kind="file"
            title="Пока нет протоколов"
            description="После оценки интервью здесь появятся результаты."
          />
        )}
        {protocols.map((iv) => (
          <Card key={iv.interviewId} className="p-5 space-y-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="font-semibold text-sm">
                {iv.candidateName} — {iv.vacancyTitle}
              </div>
              <div className="flex items-center gap-2">
                <Badge
                  variant="outline"
                  className="inline-flex items-center gap-1 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 text-xs font-semibold text-emerald-700 dark:text-emerald-300"
                >
                  <Star className="h-3.5 w-3.5" />
                  Средний балл: {iv.feedback?.averageScore} / 5.0
                </Badge>
                <Badge
                  variant="outline"
                  className="inline-flex items-center gap-1 rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-1 text-[10px] font-semibold text-slate-500"
                >
                  <Lock className="h-3 w-3" />
                  Immutable
                </Badge>
              </div>
            </div>
            <p className="text-xs text-slate-600 dark:text-slate-300">
              Заключение эксперта ({iv.feedback?.reviewerName}):{" "}
              {iv.feedback?.summaryNote}
            </p>
          </Card>
        ))}
      </section>

      <section className="space-y-3.5">
        <h2 className="text-base font-semibold">
          Утверждённые цифровые офферы
        </h2>
        {!offers.length && (
          <WorkspaceState
            kind="file"
            title="Предложений пока нет"
            description="Офферы появятся после оформления предложения кандидату."
          />
        )}
        {offers.map((off) => (
          <Card
            key={off.offerId}
            className="border-emerald-200 dark:border-emerald-900 p-5 flex flex-wrap items-center justify-between gap-3"
          >
            <div>
              <div className="text-xs font-semibold text-emerald-600">
                № {off.offerNumber} • {off.department}
              </div>
              <div className="text-base font-semibold">{off.positionTitle}</div>
              <div className="text-xs text-slate-500">
                Оклад на руки: {formatRubles(off.salaryNet)} • Выход:{" "}
                {off.startDate}
              </div>
            </div>
            <Badge
              variant="outline"
              className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950 px-3.5 py-2 text-xs font-semibold text-emerald-700 dark:text-emerald-300"
            >
              <CheckCircle2 className="h-4 w-4" />
              {
                {
                  DRAFT: "Черновик",
                  SENT: "Отправлен",
                  ACCEPTED: "Принят",
                  DECLINED: "Отклонён",
                  REVOKED: "Отозван",
                  EXPIRED: "Срок истёк",
                }[off.status]
              }
            </Badge>
          </Card>
        ))}
      </section>
    </div>
  );
}
