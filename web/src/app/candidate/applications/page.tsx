"use client";

import React from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, Building2, FileText, Sparkles } from "lucide-react";
import type { JobApplication } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, PIPELINE_STAGE_LABELS } from "@/lib/utils";

export default function CandidateApplicationsListPage() {
  const { data, isLoading, error } = useQuery<{
    applications: JobApplication[];
  }>({
    queryKey: ["bff", "applications", "candidate"],
    refetchInterval: 10000,
    queryFn: () => bffFetch("/api/bff/applications?scope=candidate"),
  });

  const applications = data?.applications ?? [];

  return (
    <div className="mx-auto max-w-5xl space-y-5">
      <div>
        <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
          Мои отклики и этапы отбора
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Отслеживайте статус каждой заявки в реальном времени, переписывайтесь
          с рекрутером и переходите в комнату собеседования.
        </p>
      </div>

      {error ? (
        <p role="alert">{error.message}</p>
      ) : isLoading ? (
        <div className="h-48 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
      ) : (
        <div className="space-y-4">
          {!applications.length && (
            <div className="panel">
              Вы ещё не откликались на вакансии.{" "}
              <Link className="text-brand-600" href="/">
                Открыть каталог
              </Link>
            </div>
          )}
          {applications.map((app) => {
            const hasOffer =
              app.currentStage === "OFFER_PENDING" ||
              app.currentStage === "OFFER_ACCEPTED";

            return (
              <Link
                key={app.applicationId}
                href={`/candidate/applications/${app.applicationId}`}
                className="block rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card hover:border-brand-400 transition"
              >
                <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-xs font-semibold text-slate-400">
                        {app.applicationCode}
                      </span>
                      <span
                        className={cn(
                          "rounded-full px-2.5 py-0.5 text-xs font-semibold",
                          hasOffer
                            ? "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300"
                            : "bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-300",
                        )}
                      >
                        {hasOffer && (
                          <Sparkles className="inline h-3 w-3 mr-1" />
                        )}
                        {PIPELINE_STAGE_LABELS[app.currentStage]}
                      </span>
                    </div>
                    <h2 className="mt-1.5 text-lg font-bold text-slate-900 dark:text-white">
                      {app.vacancyTitle}
                    </h2>
                    <div className="mt-1 flex flex-wrap items-center gap-3 text-xs text-slate-500">
                      <span className="inline-flex items-center gap-1 font-medium text-slate-700 dark:text-slate-300">
                        <Building2 className="h-3.5 w-3.5" />
                        {app.companyName} • {app.department}
                      </span>
                      {app.resumeFilename && (
                        <span className="inline-flex items-center gap-1">
                          <FileText className="h-3.5 w-3.5" />
                          {app.resumeFilename}
                        </span>
                      )}
                    </div>
                  </div>

                  <span className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 px-4 py-2 text-xs font-semibold text-white self-start sm:self-center">
                    Открыть карточку отклика
                    <ArrowRight className="h-3.5 w-3.5" />
                  </span>
                </div>
              </Link>
            );
          })}
        </div>
      )}
    </div>
  );
}
