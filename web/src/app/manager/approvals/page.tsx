"use client";
import { ApplicationMaterials } from "@/components/application-materials";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";

import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import React from "react";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, XCircle } from "lucide-react";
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

  const decision = useMutation({
    mutationFn: ({ id, approve }: { id: string; approve: boolean }) =>
      bffFetch(`/api/bff/applications/${id}`, {
        method: "PATCH",
        json: { action: approve ? "manager_approve" : "manager_decline" },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify("Решение сохранено", "success");
    },
  });
  const apps = data?.applications ?? [];
  return (
    <div className="workspace-page">
      <div>
        <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
          Согласование кандидатов и допуск к техническому интервью
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Проверьте материалы отклика. Рекрутер увидит ваше решение в карточке
          кандидата.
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
                </div>
                <h2 className="text-lg font-semibold">{app.vacancyTitle}</h2>
                <ApplicationMaterials app={app} />
              </div>
              {app.reviewStatus === "REQUESTED" ? (
                <div className="flex flex-wrap gap-2">
                  <Button
                    disabled={decision.isPending}
                    onClick={() =>
                      decision.mutate({ id: app.applicationId, approve: true })
                    }
                  >
                    <CheckCircle2 />
                    Согласовать интервью
                  </Button>
                  <Button
                    variant="outline"
                    disabled={decision.isPending}
                    onClick={() =>
                      decision.mutate({ id: app.applicationId, approve: false })
                    }
                  >
                    <XCircle />
                    Не согласовать
                  </Button>
                </div>
              ) : (
                <Badge variant="outline">
                  {app.managerApproved
                    ? "Интервью согласовано"
                    : "Интервью не согласовано"}
                </Badge>
              )}
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
