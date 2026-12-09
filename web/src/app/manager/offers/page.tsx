"use client";

import React from "react";
import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, Lock, Star } from "lucide-react";
import type { InterviewSession, JobOffer } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { formatRubles } from "@/lib/utils";

export default function ManagerOffersAndProtocolsPage() {
  const { data } = useQuery<{
    interviews: InterviewSession[];
    offers: JobOffer[];
  }>({
    queryKey: ["bff", "applications", "manager-offers"],
    queryFn: () => bffFetch("/api/bff/applications"),
  });

  const protocols = (data?.interviews ?? []).filter((iv) => iv.feedback);
  const offers = data?.offers ?? [];

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
          Итоговые протоколы оценки и согласование офферов
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Отправленные протоколы технических интервью защищены от изменений задним числом (immutable audit).
        </p>
      </div>

      <section className="space-y-3.5">
        <h2 className="text-base font-bold">Сохранённые протоколы технических интервью</h2>
        {protocols.map((iv) => (
          <div
            key={iv.interviewId}
            className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card space-y-2"
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="font-bold text-sm">
                {iv.candidateName} — {iv.vacancyTitle}
              </div>
              <div className="flex items-center gap-2">
                <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 text-xs font-extrabold text-emerald-700 dark:text-emerald-300">
                  <Star className="h-3.5 w-3.5" />
                  Средний балл: {iv.feedback?.averageScore} / 5.0
                </span>
                <span className="inline-flex items-center gap-1 rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-1 text-[10px] font-semibold text-slate-500">
                  <Lock className="h-3 w-3" />
                  Immutable
                </span>
              </div>
            </div>
            <p className="text-xs text-slate-600 dark:text-slate-300">
              Заключение эксперта ({iv.feedback?.reviewerName}): {iv.feedback?.summaryNote}
            </p>
          </div>
        ))}
      </section>

      <section className="space-y-3.5">
        <h2 className="text-base font-bold">Утверждённые цифровые офферы</h2>
        {offers.map((off) => (
          <div
            key={off.offerId}
            className="rounded-2xl border border-emerald-200 dark:border-emerald-900 bg-white dark:bg-slate-900 p-5 shadow-card flex flex-wrap items-center justify-between gap-3"
          >
            <div>
              <div className="text-xs font-bold text-emerald-600">
                № {off.offerNumber} • {off.department}
              </div>
              <div className="text-base font-extrabold">{off.positionTitle}</div>
              <div className="text-xs text-slate-500">
                Оклад на руки: {formatRubles(off.salaryNet)} • Выход: {off.startDate}
              </div>
            </div>
            <span className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950 px-3.5 py-2 text-xs font-bold text-emerald-700 dark:text-emerald-300">
              <CheckCircle2 className="h-4 w-4" />
              Условия согласованы руководителем ({off.status})
            </span>
          </div>
        ))}
      </section>
    </div>
  );
}
