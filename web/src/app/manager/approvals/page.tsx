"use client";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";

import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import React from "react";
import Link from "next/link";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, Eye, ShieldCheck, Video, XCircle } from "lucide-react";
import type { JobApplication } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { PIPELINE_STAGE_LABELS } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function ManagerApprovalsPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();

  const { data, isLoading, isError, refetch } = useQuery<{
    applications: JobApplication[];
  }>({
    queryKey: ["bff", "applications", "manager"],
    refetchInterval: 10000,
    queryFn: () => bffFetch("/api/bff/applications"),
  });

  const approveMutation = useMutation({
    mutationFn: (applicationId: string) =>
      bffFetch(`/api/bff/applications/${applicationId}`, {
        method: "PATCH",
        json: { action: "manager_approve" },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify(
        "Кандидат согласован руководителем для допуска к техническому собеседованию!",
        "success",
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
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify("Анкета отклонена. Причина сохранена в истории отбора", "info");
    },
  });

  const apps = (data?.applications ?? []).filter(
    (a) =>
      a.currentStage === "SCREENING" ||
      a.currentStage === "TECH_ASSESSMENT" ||
      a.currentStage === "INTERVIEW",
  );

  return (
    <div className="workspace-page">
      <div>
        <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
          Согласование кандидатов и допуск к техническому интервью
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Быстрый просмотр анкет, отобранных рекрутером Е. Романовой, без
          пересылки файлов в сторонних мессенджерах.
        </p>
      </div>

      {isLoading ? (
        <Skeleton className="h-64 rounded-xl" />
      ) : isError ? (
        <WorkspaceError retry={() => refetch()} />
      ) : !apps.length ? (
        <WorkspaceState
          kind="people"
          title="Нет заявок на согласование"
          description="Здесь появятся кандидаты, которых рекрутер передаст вам на согласование."
        />
      ) : (
        <div className="space-y-4">
          {apps.map((app) => (
            <Card
              key={app.applicationId}
              className="p-6 flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between"
            >
              <div className="space-y-1.5">
                <div className="flex flex-wrap items-center gap-2 text-xs">
                  <Badge
                    variant="outline"
                    className="rounded-full bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 font-semibold text-brand-700 dark:text-brand-300"
                  >
                    {PIPELINE_STAGE_LABELS[app.currentStage]}
                  </Badge>
                  <span className="inline-flex items-center gap-1 font-semibold text-emerald-600">
                    <ShieldCheck className="h-3.5 w-3.5" />
                    {app.matchScore}% совпадение со стеком
                  </span>
                  {app.managerApproved && (
                    <Badge
                      variant="outline"
                      className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 font-semibold text-emerald-700 dark:text-emerald-300"
                    >
                      ✓ Согласован руководителем
                    </Badge>
                  )}
                </div>

                <h2 className="text-lg font-semibold text-slate-900 dark:text-white">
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
                    <Badge
                      variant="outline"
                      key={s}
                      className="rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-0.5 text-xs font-semibold"
                    >
                      {s}
                    </Badge>
                  ))}
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-2 shrink-0">
                <Button asChild variant="plain" size="auto">
                  <Link
                    href={`/recruiter/talents/${app.candidateId}`}
                    className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 px-3.5 py-2 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800"
                  >
                    <Eye className="h-3.5 w-3.5" />
                    Резюме
                  </Link>
                </Button>

                {app.resumeDownloadable && (
                  <Button asChild size="sm" variant="outline">
                    <a download href={"/api/bff/resumes/" + app.resumeId}>
                      Скачать файл
                    </a>
                  </Button>
                )}
                {!app.managerApproved ? (
                  <>
                    <Button
                      variant="success"
                      size="auto"
                      type="button"
                      onClick={() => approveMutation.mutate(app.applicationId)}
                      className="gap-1.5 px-4 py-2 text-xs"
                    >
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      Согласовать интервью
                    </Button>
                    <Button
                      variant="plain"
                      size="auto"
                      type="button"
                      onClick={() => rejectMutation.mutate(app.applicationId)}
                      className="inline-flex items-center gap-1 rounded-xl border border-rose-200 text-rose-600 hover:bg-rose-50 px-3 py-2 text-xs font-semibold"
                    >
                      <XCircle className="h-3.5 w-3.5" />
                      Отклонить
                    </Button>
                  </>
                ) : app.interviewId ? (
                  <Button asChild size="auto">
                    <Link
                      href={`/interview/${app.interviewId}`}
                      className="gap-1.5 px-4 py-2 text-xs"
                    >
                      <Video className="h-3.5 w-3.5" />
                      Провести собеседование
                    </Link>
                  </Button>
                ) : (
                  <span className="text-sm">Ожидает назначения встречи</span>
                )}
              </div>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
