"use client";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";

import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { SubmissionActions } from "@/components/submission-actions";
import { Choice } from "@/components/choice";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import React from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, Building2, FileText, Sparkles } from "lucide-react";
import type { JobApplication } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, PIPELINE_STAGE_LABELS } from "@/lib/utils";

export default function CandidateApplicationsListPage() {
  const { data, isLoading, isError, refetch } = useQuery<{
    applications: JobApplication[];
  }>({
    queryKey: ["bff", "applications", "candidate"],
    queryFn: () => bffFetch("/api/bff/applications?scope=candidate"),
  });

  const all = data?.applications ?? [];
  const [term, search] = React.useState("");
  const [stage, filter] = React.useState("all");
  const [order, sort] = React.useState("recent");
  const applications = all
    .filter(
      (a) =>
        (stage === "all" || a.currentStage === stage) &&
        [a.vacancyTitle, a.companyName, a.coverLetter, a.resumeFilename]
          .join(" ")
          .toLowerCase()
          .includes(term.trim().toLowerCase()),
    )
    .sort(
      (a, b) =>
        (Date.parse(b.appliedAt) - Date.parse(a.appliedAt)) *
        (order === "recent" ? 1 : -1),
    );

  return (
    <div className="workspace-page">
      <div>
        <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
          Мои отклики и этапы отбора
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Следите за ответами работодателей и приглашениями на интервью.
        </p>
      </div>

      {!!all.length && (
        <div className="grid gap-2 lg:grid-cols-[minmax(0,1fr)_14rem_12rem]">
          <Input
            type="search"
            aria-label="Поиск откликов"
            placeholder="Вакансия, компания, резюме или письмо"
            className="min-w-0 w-full"
            value={term}
            onChange={(e) => search(e.target.value)}
          />
          <Choice
            label="Этап отбора"
            value={stage}
            onChange={filter}
            options={[
              { value: "all", label: "Все этапы" },
              ...Object.entries(PIPELINE_STAGE_LABELS).map(
                ([value, label]) => ({ value, label }),
              ),
            ]}
          />
          <Choice
            label="Дата отклика"
            value={order}
            onChange={sort}
            options={[
              { value: "recent", label: "Сначала новые" },
              { value: "old", label: "Сначала ранние" },
            ]}
          />
        </div>
      )}
      {isLoading ? (
        <Skeleton className="h-48 rounded-xl" />
      ) : isError ? (
        <WorkspaceError retry={() => refetch()} />
      ) : all.length && !applications.length ? (
        <Card className="items-center p-8">
          По вашему запросу откликов нет
          <Button
            variant="outline"
            onClick={() => {
              search("");
              filter("all");
            }}
          >
            Сбросить фильтры
          </Button>
        </Card>
      ) : !applications.length ? (
        <WorkspaceState
          kind="application"
          title="Вы ещё не откликались"
          description="Выберите вакансию и отправьте резюме. Здесь можно будет следить за этапами отбора."
          action={{ label: "Найти вакансию", href: "/" }}
        />
      ) : (
        <div className="space-y-4">
          {applications.map((app) => {
            const hasOffer =
              app.currentStage === "OFFER_PENDING" ||
              app.currentStage === "OFFER_ACCEPTED";

            return (
              <Card
                className="block p-6 hover:border-brand-400 transition"
                key={app.applicationId}
              >
                <Link href={`/candidate/applications/${app.applicationId}`}>
                  <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge
                          variant="outline"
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
                        </Badge>
                      </div>
                      <h2 className="mt-1.5 text-lg font-semibold text-slate-900 dark:text-white">
                        {app.vacancyTitle}
                      </h2>
                      <div className="mt-1 flex flex-wrap items-center gap-3 text-xs text-slate-500">
                        <span className="inline-flex items-center gap-1 font-medium text-slate-700 dark:text-slate-300">
                          <Building2 className="h-3.5 w-3.5" />
                          {[app.companyName, app.department]
                            .filter(Boolean)
                            .join(" · ") || "Работодатель"}
                        </span>
                        {app.resumeFilename && (
                          <span className="inline-flex items-center gap-1">
                            <FileText className="h-3.5 w-3.5" />
                            {app.resumeFilename}
                          </span>
                        )}
                      </div>
                    </div>

                    <span className="flex items-center gap-2 text-sm text-primary">
                      Открыть отклик
                      <ArrowRight className="size-4" />
                    </span>
                  </div>
                </Link>
                <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t pt-4">
                  <time
                    className="text-sm text-muted-foreground"
                    dateTime={app.appliedAt}
                  >
                    {new Date(app.appliedAt).toLocaleDateString("ru-RU", {
                      dateStyle: "long",
                    })}
                  </time>
                  <SubmissionActions app={app} />
                </div>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
