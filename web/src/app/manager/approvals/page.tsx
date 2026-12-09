"use client";

import React from "react";
import Link from "next/link";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  CheckCircle2,
  Eye,
  ShieldCheck,
  Video,
  XCircle,
} from "lucide-react";
import type { JobApplication } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { PIPELINE_STAGE_LABELS } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function ManagerApprovalsPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();

  const { data, isLoading } = useQuery<{ applications: JobApplication[] }>({
    queryKey: ["bff", "applications", "manager"],
    queryFn: () => bffFetch("/api/bff/applications"),
  });

  const approveMutation = useMutation({
    mutationFn: (applicationId: string) =>
      bffFetch(`/api/bff/applications/${applicationId}`, {
        method: "PATCH",
        json: { action: "manager_approve" },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify(
        "Кандидат согласован руководителем для допуска к техническому собеседованию!",
        "success"
      );
    },
  });

  const rejectMutation = useMutation({
    mutationFn: (applicationId: string) =>
      bffFetch(`/api/bff/applications/${applicationId}`, {
        method: "PATCH",
        json: {
          toStage: "REJECTED",
          reason: "Отклонён нанимающим руководителем после проверки резюме",
          rejectCode: "NOT_QUALIFIED",
        },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify("Анкета отклонена с сохранением причины в журнале FSM", "info");
    },
  });

  const apps = (data?.applications ?? []).filter(
    (a) =>
      a.currentStage === "SCREENING" ||
      a.currentStage === "APPLIED" ||
      a.currentStage === "INTERVIEW"
  );

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
          Согласование кандидатов и допуск к техническому интервью
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Быстрый просмотр анкет, отобранных рекрутером Е. Романовой, без пересылки файлов в сторонних мессенджерах.
        </p>
      </div>

      {isLoading ? (
        <div className="h-64 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
      ) : (
        <div className="space-y-4">
          {apps.map((app) => (
            <div
              key={app.applicationId}
              className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between"
            >
              <div className="space-y-1.5">
                <div className="flex flex-wrap items-center gap-2 text-xs">
                  <span className="rounded-full bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 font-bold text-brand-700 dark:text-brand-300">
                    {PIPELINE_STAGE_LABELS[app.currentStage]}
                  </span>
                  <span className="inline-flex items-center gap-1 font-bold text-emerald-600">
                    <ShieldCheck className="h-3.5 w-3.5" />
                    {app.matchScore}% совпадение со стеком
                  </span>
                  {app.managerApproved && (
                    <span className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 font-bold text-emerald-700 dark:text-emerald-300">
                      ✓ Согласован руководителем
                    </span>
                  )}
                </div>

                <h2 className="text-lg font-extrabold text-slate-900 dark:text-white">
                  {app.candidateName} —{" "}
                  <span className="font-semibold text-slate-600 dark:text-slate-300">
                    {app.candidateHeadline}
                  </span>
                </h2>
                <div className="text-xs text-slate-500">
                  Вакансия: {app.vacancyTitle} • Подразделение: {app.department}
                </div>
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {app.candidateSkills.map((s) => (
                    <span
                      key={s}
                      className="rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-0.5 text-xs font-semibold"
                    >
                      {s}
                    </span>
                  ))}
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-2 shrink-0">
                <Link
                  href={`/recruiter/talents/${app.candidateId}`}
                  className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 px-3.5 py-2 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800"
                >
                  <Eye className="h-3.5 w-3.5" />
                  Резюме
                </Link>

                {!app.managerApproved ? (
                  <>
                    <button
                      type="button"
                      onClick={() => approveMutation.mutate(app.applicationId)}
                      className="inline-flex items-center gap-1.5 rounded-xl bg-emeraldAction hover:bg-emeraldAction-hover px-4 py-2 text-xs font-bold text-white shadow-sm"
                    >
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      Согласовать интервью
                    </button>
                    <button
                      type="button"
                      onClick={() => rejectMutation.mutate(app.applicationId)}
                      className="inline-flex items-center gap-1 rounded-xl border border-rose-200 text-rose-600 hover:bg-rose-50 px-3 py-2 text-xs font-semibold"
                    >
                      <XCircle className="h-3.5 w-3.5" />
                      Отклонить
                    </button>
                  </>
                ) : (
                  <Link
                    href={`/interview/${app.interviewId || "iv-sokolov-go"}`}
                    className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2 text-xs font-bold text-white shadow-sm"
                  >
                    <Video className="h-3.5 w-3.5" />
                    Провести собеседование
                  </Link>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
