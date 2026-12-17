"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Archive,
  CheckCircle2,
  Kanban,
  Pencil,
  Plus,
  RotateCcw,
  XCircle,
} from "lucide-react";
import type { Vacancy, VacancyStatus } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, formatCompensation, VACANCY_STATUS_LABELS } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function RecruiterVacanciesPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [statusFilter, setStatusFilter] = useState<string>("");

  const { data, isLoading, error } = useQuery<{ vacancies: Vacancy[] }>({
    queryKey: ["bff", "vacancies", "company", statusFilter],
    queryFn: () =>
      bffFetch(
        `/api/bff/vacancies?view=company${statusFilter ? `&status=${statusFilter}` : ""}`,
      ),
  });

  const lifecycleMutation = useMutation({
    mutationFn: ({
      id,
      lifecycleAction,
    }: {
      id: string;
      lifecycleAction: "publish" | "close" | "archive" | "restore";
    }) =>
      bffFetch(`/api/bff/vacancies/${id}`, {
        method: "PATCH",
        json: {
          lifecycleAction,
          version: data?.vacancies.find((v) => v.vacancyId === id)?.version,
        },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "vacancies"] });
      notify("Статус вакансии обновлён", "success");
    },
  });

  const vacancies = data?.vacancies ?? [];

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
            Управление вакансиями компании
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Реестр активных, черновых и архивных позиций с контролем готовности
            перед публикацией.
          </p>
        </div>

        <Link
          href="/recruiter/vacancies/new"
          className="inline-flex items-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2.5 text-xs font-semibold text-white shadow-sm"
        >
          <Plus className="h-4 w-4" />
          Новая вакансия
        </Link>
      </div>

      {/* Filter Tabs */}
      <div className="flex flex-wrap gap-2">
        {[
          { value: "", label: "Все позиции" },
          { value: "VACANCY_STATUS_PUBLISHED", label: "Опубликованные" },
          { value: "VACANCY_STATUS_DRAFT", label: "Черновики" },
          { value: "VACANCY_STATUS_CLOSED", label: "Закрытые" },
          { value: "VACANCY_STATUS_ARCHIVED", label: "В архиве" },
        ].map((tab) => (
          <button
            key={tab.value}
            type="button"
            onClick={() => setStatusFilter(tab.value)}
            className={cn(
              "rounded-xl px-3.5 py-1.5 text-xs font-semibold transition",
              statusFilter === tab.value
                ? "bg-brand-600 text-white"
                : "bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 text-slate-600 dark:text-slate-300",
            )}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {error ? (
        <p role="alert">{error.message}</p>
      ) : isLoading ? (
        <div className="h-64 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
      ) : (
        <div className="space-y-3.5">
          {!vacancies.length && (
            <div className="panel">Здесь пока нет вакансий.</div>
          )}
          {vacancies.map((v) => {
            const comp = formatCompensation(v.compensation);
            const statusColor: Record<VacancyStatus, string> = {
              VACANCY_STATUS_UNSPECIFIED: "bg-slate-100 text-slate-600",
              VACANCY_STATUS_DRAFT:
                "bg-amber-50 text-amber-700 dark:bg-amber-950 dark:text-amber-300",
              VACANCY_STATUS_PUBLISHED:
                "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300",
              VACANCY_STATUS_CLOSED:
                "bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300",
              VACANCY_STATUS_ARCHIVED:
                "bg-rose-50 text-rose-700 dark:bg-rose-950 dark:text-rose-300",
            };

            return (
              <div
                key={v.vacancyId}
                className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card flex flex-col gap-4 md:flex-row md:items-center md:justify-between"
              >
                <div className="space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <span
                      className={cn(
                        "rounded-full px-2.5 py-0.5 text-[11px] font-bold",
                        statusColor[v.status],
                      )}
                    >
                      {VACANCY_STATUS_LABELS[v.status]}
                    </span>
                    <span className="text-xs text-slate-400">
                      {v.department} • v{v.version}
                    </span>
                  </div>
                  <h2 className="text-base font-bold text-slate-900 dark:text-white">
                    {v.title}
                  </h2>
                  <div className="text-xs text-slate-500">
                    {comp.primary} • {v.location} • Откликов:{" "}
                    <strong className="text-slate-800 dark:text-slate-200">
                      {v.applicationsCount}
                    </strong>{" "}
                    • Создана{" "}
                    {new Date(v.createdAt).toLocaleDateString("ru-RU")}
                  </div>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  <Link
                    href={`/recruiter/pipeline?vacancyId=${v.vacancyId}`}
                    className="inline-flex items-center gap-1.5 rounded-xl bg-brand-50 dark:bg-brand-950 px-3.5 py-2 text-xs font-semibold text-brand-600 dark:text-brand-300 hover:bg-brand-100"
                  >
                    <Kanban className="h-3.5 w-3.5" />
                    Воронка
                  </Link>
                  {v.status !== "VACANCY_STATUS_CLOSED" && (
                    <Link
                      href={`/recruiter/vacancies/${v.vacancyId}/edit`}
                      className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-2 text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
                    >
                      <Pencil className="h-3.5 w-3.5" />
                      Конструктор
                    </Link>
                  )}

                  {v.status === "VACANCY_STATUS_DRAFT" && (
                    <button
                      type="button"
                      onClick={() =>
                        lifecycleMutation.mutate({
                          id: v.vacancyId,
                          lifecycleAction: "publish",
                        })
                      }
                      className="inline-flex items-center gap-1 rounded-xl bg-emeraldAction px-3 py-2 text-xs font-semibold text-white"
                    >
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      Опубликовать
                    </button>
                  )}

                  {v.status === "VACANCY_STATUS_PUBLISHED" && (
                    <>
                      <button
                        type="button"
                        onClick={() =>
                          lifecycleMutation.mutate({
                            id: v.vacancyId,
                            lifecycleAction: "close",
                          })
                        }
                        title="Закрыть вакансию"
                        className="rounded-xl border border-slate-200 dark:border-slate-700 p-2 text-slate-500 hover:text-slate-800"
                      >
                        <XCircle className="h-4 w-4" />
                      </button>
                      <button
                        type="button"
                        onClick={() =>
                          lifecycleMutation.mutate({
                            id: v.vacancyId,
                            lifecycleAction: "archive",
                          })
                        }
                        title="В архив"
                        className="rounded-xl border border-slate-200 dark:border-slate-700 p-2 text-slate-500 hover:text-rose-600"
                      >
                        <Archive className="h-4 w-4" />
                      </button>
                    </>
                  )}

                  {v.status === "VACANCY_STATUS_ARCHIVED" && (
                    <button
                      type="button"
                      onClick={() =>
                        lifecycleMutation.mutate({
                          id: v.vacancyId,
                          lifecycleAction: "restore",
                        })
                      }
                      className="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-2 text-xs font-semibold"
                    >
                      <RotateCcw className="h-3.5 w-3.5" />
                      Восстановить
                    </button>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
