"use client";
import { ApplicationMaterials } from "@/components/application-materials";
import { SubmissionActions } from "@/components/submission-actions";
import { ApplicationChat } from "@/components/application-chat";
import { Alert, AlertTitle, AlertDescription } from "@/components/ui/alert";

import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import React from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  Check,
  CheckCircle2,
  FileCheck2,
  Lock,
  Star,
} from "lucide-react";
import type {
  InterviewSession,
  JobApplication,
  JobOffer,
  PipelineStage,
} from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { useRealtimeChannel } from "@/lib/realtime";
import { cn, formatRubles, PIPELINE_STAGE_LABELS } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

const SIX_STEPS: {
  stage: PipelineStage;
  label: string;
}[] = [
  { stage: "APPLIED", label: "Отклик подан" },
  { stage: "SCREENING", label: "Первичный отбор" },
  { stage: "TECH_ASSESSMENT", label: "Тестовое задание" },
  { stage: "INTERVIEW", label: "Собеседование" },
  { stage: "OFFER_PENDING", label: "Предложение о работе" },
  { stage: "HIRED", label: "Оформление в штат" },
];

const STAGE_ORDER: Record<PipelineStage, number> = {
  APPLIED: 0,
  SCREENING: 1,
  TECH_ASSESSMENT: 2,
  INTERVIEW: 3,
  OFFER_PENDING: 4,
  OFFER_ACCEPTED: 4,
  HIRED: 5,
  REJECTED: -1,
  WITHDRAWN: -1,
  CANCELLED: -1,
};

export default function CandidateApplicationDetailPage() {
  const params = useParams<{ id: string }>();
  const qc = useQueryClient();
  const { notify } = useAppUi();

  const queryKey = ["bff", "application", params.id];

  const { data, isLoading } = useQuery<{
    application: JobApplication;
    offer?: JobOffer;

    interview?: InterviewSession;
  }>({
    queryKey,
    refetchInterval: 10000,
    queryFn: () => bffFetch(`/api/bff/applications/${params.id}`),
  });

  const { publishLocal } = useRealtimeChannel(
    `application:${params.id}`,
    () => {
      qc.invalidateQueries({ queryKey });
    },
  );

  const offerDecisionMutation = useMutation({
    mutationFn: (action: "accept_offer" | "decline_offer" | "withdraw") =>
      bffFetch(`/api/bff/applications/${params.id}`, {
        method: "PATCH",
        json: { action },
      }),
    onSuccess: async (_res, action) => {
      publishLocal("stage_changed", { action });
      await qc.invalidateQueries({ queryKey });
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      if (action === "accept_offer") {
        notify(
          "Предложение принято. Ожидайте подтверждения оформления.",
          "success",
        );
      } else if (action === "decline_offer") {
        notify("Оффер отклонён — рекрутер уведомлён в чате", "info");
      } else {
        notify("Отклик отозван, диалог переведён в режим чтения", "info");
      }
    },
    onError: (err) => {
      notify(
        err instanceof Error ? err.message : "Ошибка обновления заявки",
        "error",
      );
    },
  });

  if (!isLoading && !data?.application)
    return (
      <Alert className="mx-auto my-6 max-w-lg">
        <AlertTitle>Не удалось загрузить данные</AlertTitle>
        <AlertDescription>
          Проверьте ссылку или обновите страницу.
        </AlertDescription>
      </Alert>
    );
  if (isLoading || !data?.application) {
    return <Skeleton className="h-96 rounded-xl" />;
  }

  const { application, offer, interview } = data;
  const activeIdx = STAGE_ORDER[application.currentStage] ?? 0;

  return (
    <div className="workspace-page">
      {/* Top Application Card & 6-Step Horizontal Stepper (Fig 4.19) */}
      <Card asChild className="p-6">
        <section>
          <Link
            href="/candidate/applications"
            className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500 hover:text-brand-600"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            Ко всем откликам
          </Link>

          <div className="mt-3 flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
            <div>
              <h1 className="text-xl sm:text-2xl font-semibold text-slate-900 dark:text-white max-w-2xl">
                Отклик на вакансию «{application.vacancyTitle}»
              </h1>
              <p className="mt-1 text-sm text-muted-foreground">
                {[application.companyName, application.department]
                  .filter(Boolean)
                  .join(" · ")}
              </p>
            </div>

            <Badge
              variant="outline"
              className="inline-flex items-center gap-2 self-start rounded-full bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 px-3.5 py-1.5 text-xs font-semibold text-emerald-700 dark:text-emerald-300"
            >
              <span className="h-2 w-2 rounded-full bg-emerald-500" />
              {application.currentStage === "OFFER_PENDING"
                ? "Оффер сформирован"
                : PIPELINE_STAGE_LABELS[application.currentStage]}
            </Badge>
          </div>

          <div className="mt-4">
            <SubmissionActions app={application} detail />
          </div>
          {/* 6-Step Horizontal Pipeline Stepper */}
          <div className="mt-7 grid grid-cols-2 gap-4 sm:grid-cols-6">
            {SIX_STEPS.map((step, idx) => {
              const occurredAt =
                [...application.transitions]
                  .reverse()
                  .find((tr) => tr.toStage === step.stage)?.occurredAt ??
                (idx === 0 ? application.appliedAt : undefined);
              const isCurrent =
                activeIdx === idx && application.currentStage !== "HIRED";
              const completed = Boolean(occurredAt) && !isCurrent;
              return (
                <div
                  key={step.stage}
                  className="relative flex flex-col items-center text-center"
                >
                  <div
                    className={cn(
                      "flex h-9 w-9 items-center justify-center rounded-full border-2 text-xs font-semibold transition",
                      completed
                        ? "border-emerald-600 bg-emerald-600 text-white"
                        : isCurrent
                          ? "border-emerald-600 bg-emerald-600 text-white ring-4 ring-emerald-100 dark:ring-emerald-950"
                          : "border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-400",
                    )}
                  >
                    {completed ? (
                      <Check className="h-4 w-4" />
                    ) : isCurrent ? (
                      <Star className="h-4 w-4 fill-current" />
                    ) : (
                      <Lock className="h-3.5 w-3.5" />
                    )}
                  </div>

                  <div
                    className={cn(
                      "mt-2 text-xs font-semibold leading-snug",
                      isCurrent
                        ? "text-emerald-700 dark:text-emerald-400"
                        : completed
                          ? "text-slate-800 dark:text-slate-200"
                          : "text-slate-400",
                    )}
                  >
                    {step.label}
                  </div>

                  {occurredAt && (
                    <time
                      className="text-xs text-muted-foreground"
                      dateTime={occurredAt}
                    >
                      {new Date(occurredAt).toLocaleDateString("ru-RU", {
                        day: "numeric",
                        month: "short",
                        timeZone: "Europe/Moscow",
                      })}
                    </time>
                  )}
                  {isCurrent ? (
                    <Badge
                      variant="outline"
                      className="mt-1 rounded bg-emerald-100 dark:bg-emerald-950 px-2 py-0.5 text-[10px] font-semibold text-emerald-700 dark:text-emerald-300"
                    >
                      {application.currentStage === "OFFER_ACCEPTED"
                        ? "Оффер принят"
                        : "Текущий этап"}
                    </Badge>
                  ) : (
                    <span className="mt-0.5 text-[11px] text-slate-400">
                      {!occurredAt && idx < activeIdx ? "Пропущен" : ""}
                    </span>
                  )}
                </div>
              );
            })}
          </div>
        </section>
      </Card>

      <ApplicationMaterials app={application} />
      {interview && interview.status === "SCHEDULED" && (
        <Card className="flex flex-wrap items-center justify-between gap-4 p-5">
          <div>
            <h2 className="font-semibold">Техническое собеседование</h2>
            <p className="text-sm text-muted-foreground">
              {new Date(interview.scheduledAt).toLocaleString("ru-RU")} ·{" "}
              {interview.durationMinutes} мин ·{" "}
              {interview.format === "ONSITE" ? "В офисе" : "Онлайн"}
            </p>
          </div>
          {interview.format !== "ONSITE" && (
            <Button asChild>
              <Link href={`/interview/${interview.interviewId}`}>
                Открыть встречу
              </Link>
            </Button>
          )}
        </Card>
      )}

      {/* Bottom 2-column grid: Embedded Chat + Official Job Offer (Fig 4.19) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <ApplicationChat app={application} />
        {/* Right: Official Job Offer Card (Fig 4.19) */}
        <Card
          asChild
          className="lg:col-span-6 border-emerald-200/80 dark:border-emerald-900 p-6 flex flex-col justify-between"
        >
          <section>
            {offer ? (
              <div className="space-y-4">
                <div className="flex items-center justify-between gap-2">
                  <Badge
                    variant="outline"
                    className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 text-[11px] font-semibold  text-emerald-700 dark:text-emerald-300"
                  >
                    <CheckCircle2 className="h-3.5 w-3.5" />
                    Предложение о работе (Оффер)
                  </Badge>
                  <span className="text-xs font-semibold text-slate-400">
                    № {offer.offerNumber}
                  </span>
                </div>

                <div>
                  <h2 className="text-xl font-semibold text-slate-900 dark:text-white">
                    Официальное предложение о трудоустройстве
                  </h2>
                  <p className="mt-1 text-xs text-slate-500">
                    Действительно до{" "}
                    {new Date(offer.expiresAt).toLocaleString("ru-RU")} •
                    Статус:{" "}
                    <strong className="text-emerald-700 dark:text-emerald-400">
                      {offer.status === "ACCEPTED"
                        ? "Принято кандидатом"
                        : offer.status === "DECLINED"
                          ? "Отклонено"
                          : offer.status === "REVOKED"
                            ? "Отозвано"
                            : offer.status === "EXPIRED"
                              ? "Срок истёк"
                              : "Ожидает вашего решения"}
                    </strong>
                  </p>
                </div>

                <div className="space-y-4 rounded-xl bg-muted p-5">
                  <p className="text-sm text-muted-foreground">
                    {offer.companyName}
                  </p>
                  <p className="text-lg font-semibold">{offer.positionTitle}</p>
                  <div>
                    <p className="text-sm text-muted-foreground">
                      Оклад на руки в месяц
                    </p>
                    <p className="text-2xl font-semibold">
                      {formatRubles(offer.salaryNet)}
                    </p>
                  </div>
                </div>
                <div className="flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-800 p-3 text-xs">
                  <Button
                    variant="plain"
                    size="auto"
                    type="button"
                    asChild
                    className="gap-2 text-sm text-brand-600"
                  >
                    <a
                      href={`/api/bff/applications/${application.applicationId}/offer`}
                      download
                    >
                      <FileCheck2 className="h-4 w-4" />
                      Скачать PDF
                    </a>
                  </Button>
                  <span className="text-xs">
                    {offer.status === "DRAFT"
                      ? "Черновик"
                      : "При скачивании PDF подписывается сервисом Careeria"}
                  </span>
                </div>
              </div>
            ) : (
              <div className="space-y-4">
                <h2 className="text-lg font-semibold text-slate-900 dark:text-white">
                  История отклика
                </h2>
                <p className="text-xs text-slate-500">
                  Предложение появится здесь, когда рекрутер отправит его.
                </p>
                <div className="space-y-3">
                  {application.transitions.map((tr) => (
                    <div
                      key={tr.id}
                      className="rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/50 p-3 text-xs"
                    >
                      <div className="font-semibold text-slate-800 dark:text-slate-100">
                        {PIPELINE_STAGE_LABELS[tr.toStage]}
                      </div>
                      <p className="mt-0.5 text-slate-600 dark:text-slate-400">
                        {tr.reason}
                      </p>
                    </div>
                  ))}
                </div>
              </div>
            )}

            <div className="mt-5 space-y-2.5 pt-2">
              {offer && offer.status === "SENT" && (
                <>
                  <Button
                    variant="success"
                    size="auto"
                    type="button"
                    onClick={() => offerDecisionMutation.mutate("accept_offer")}
                    disabled={offerDecisionMutation.isPending}
                    className="w-full gap-2 py-3.5 text-sm"
                  >
                    <CheckCircle2 className="h-4 w-4" />
                    Принять предложение о работе
                  </Button>
                  <Button
                    variant="plain"
                    size="auto"
                    type="button"
                    onClick={() =>
                      offerDecisionMutation.mutate("decline_offer")
                    }
                    disabled={offerDecisionMutation.isPending}
                    className="w-full rounded-xl border border-slate-200 dark:border-slate-700 py-2 text-xs font-semibold text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800"
                  >
                    Обсудить / отклонить текущие условия
                  </Button>
                </>
              )}

              {offer && offer.status === "ACCEPTED" && (
                <div className="rounded-xl bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 p-4 text-center text-xs font-semibold text-emerald-800 dark:text-emerald-200">
                  {application.currentStage === "HIRED"
                    ? "Приём в штат подтверждён"
                    : "Предложение принято. Ожидается подтверждение оформления."}
                </div>
              )}

              {!["CANCELLED", "REJECTED", "WITHDRAWN"].includes(
                application.currentStage,
              ) &&
                application.currentStage !== "HIRED" &&
                application.currentStage !== "OFFER_ACCEPTED" && (
                  <Button
                    variant="plain"
                    size="auto"
                    type="button"
                    onClick={() => offerDecisionMutation.mutate("withdraw")}
                    className="w-full text-center text-[11px] font-medium text-slate-400 hover:text-rose-600"
                  >
                    Отозвать свой отклик с вакансии
                  </Button>
                )}
            </div>
          </section>
        </Card>
      </div>
    </div>
  );
}
