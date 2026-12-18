"use client";
import { Alert, AlertTitle, AlertDescription } from "@/components/ui/alert";

import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import React, { useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  Briefcase,
  Building2,
  Calendar,
  Check,
  CheckCircle2,
  ExternalLink,
  FileCheck2,
  Lock,
  Paperclip,
  Phone,
  Send,
  Smile,
  Star,
  Video,
  Wallet,
} from "lucide-react";
import type {
  Conversation,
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
  const [messageInput, setMessageInput] = useState("");

  const queryKey = ["bff", "application", params.id];

  const { data, isLoading } = useQuery<{
    application: JobApplication;
    offer?: JobOffer;
    conversation?: Conversation;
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

  const sendMessageMutation = useMutation({
    mutationFn: (body: string) =>
      bffFetch("/api/bff/conversations", {
        method: "POST",
        json: {
          conversationId: data?.conversation?.conversationId,
          body,
        },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      setMessageInput("");
      publishLocal("chat_message", {});
      await qc.invalidateQueries({ queryKey });
    },
  });

  const fileInput = React.useRef<HTMLInputElement>(null);
  const attach = useMutation({
    mutationFn: (file: File) => {
      const form = new FormData();
      form.append("file", file);
      return bffFetch(
        `/api/bff/conversations/${data?.conversation?.conversationId}/attachments`,
        { method: "POST", body: form },
      );
    },
    onSuccess: () => qc.invalidateQueries({ queryKey }),
    onError: (err) => notify(err.message, "error"),
  });
  const slot = useMutation({
    mutationFn: (accept: boolean) =>
      bffFetch("/api/bff/applications/" + params.id, {
        method: "PATCH",
        json: {
          action: accept ? "confirm_slot" : "decline_slot",
          interviewId: data?.interview?.interviewId,
          scheduledAt: data?.interview?.scheduledAt,
        },
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey }),
    onError: (err) => {
      notify(err.message, "error");
      qc.invalidateQueries({ queryKey });
    },
  });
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

  const { application, offer, conversation, interview } = data;
  const activeIdx = STAGE_ORDER[application.currentStage] ?? 0;

  return (
    <div className="mx-auto max-w-6xl space-y-6">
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
                Отклик на вакансию: {application.vacancyTitle} (
                {application.companyName})
              </h1>
              <p className="mt-1 text-xs text-slate-500">
                {application.companyName} • {application.department} • ID
                заявки:{" "}
                <span className="font-semibold text-slate-700 dark:text-slate-300">
                  {application.applicationCode}
                </span>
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

      {/* Bottom 2-column grid: Embedded Chat + Official Job Offer (Fig 4.19) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Left: Embedded Recruiter Chat with Interview Room Widget */}
        {!conversation ? (
          <Card className="lg:col-span-6 p-5 text-sm text-muted-foreground">
            Для этого отклика пока нет чата
          </Card>
        ) : (
          <Card asChild className="lg:col-span-6 flex flex-col overflow-hidden">
            <section>
              <div className="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 px-5 py-4">
                <div className="flex items-center gap-3">
                  <div className="relative flex h-10 w-10 items-center justify-center rounded-full bg-brand-600 text-xs font-semibold text-white">
                    {conversation?.participantInitials || "ЕР"}
                    <span className="absolute bottom-0 right-0 h-2.5 w-2.5 rounded-full border-2 border-white bg-emerald-500" />
                  </div>
                  <div>
                    <div className="flex items-center gap-1.5 text-sm font-semibold text-slate-900 dark:text-white">
                      Встроенный чат с рекрутером •{" "}
                      {conversation?.participantName?.split(" ")[0] || "Елена"}
                      <CheckCircle2 className="h-3.5 w-3.5 text-brand-600" />
                    </div>
                    <div className="text-[11px] text-emerald-600 font-medium">
                      {conversation?.participantSubtitle ||
                        "Ведущий IT-рекрутер • В сети"}
                    </div>
                  </div>
                </div>

                {interview &&
                  interview.format !== "ONSITE" &&
                  interview.status !== "CANCELLED" &&
                  (!interview.confirmation ||
                    interview.confirmation === "CONFIRMED") && (
                    <Link
                      href={`/interview/${interview.interviewId}`}
                      title="Перейти в видеокомнату"
                      className="rounded-xl p-2 text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800"
                    >
                      <Phone className="h-4 w-4" />
                    </Link>
                  )}
              </div>

              {/* Messages Stream */}
              <div className="flex-1 space-y-4 overflow-y-auto p-5 max-h-[460px] bg-slate-50/50 dark:bg-slate-950/40">
                {(conversation?.messages ?? []).map((msg) => {
                  const isMe = msg.senderRole === "CANDIDATE";
                  return (
                    <div
                      key={msg.messageId}
                      className={cn(
                        "flex gap-2.5",
                        isMe ? "flex-row-reverse" : "flex-row",
                      )}
                    >
                      <div
                        className={cn(
                          "flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-[10px] font-semibold text-white",
                          isMe ? "bg-slate-700" : "bg-brand-600",
                        )}
                      >
                        {msg.senderInitials}
                      </div>

                      <div
                        className={cn(
                          "max-w-[85%] rounded-2xl p-3.5 text-xs leading-relaxed shadow-sm",
                          isMe
                            ? "bg-brand-600 text-white"
                            : "bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 text-slate-800 dark:text-slate-100",
                        )}
                      >
                        <p>{msg.body}</p>

                        {msg.interviewWidget &&
                          interview &&
                          interview.interviewId ===
                            msg.interviewWidget.interviewId &&
                          interview.status !== "CANCELLED" && (
                            <div className="mt-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 p-3.5 text-slate-800 dark:text-slate-100">
                              <div className="flex items-center gap-2 font-semibold text-xs">
                                <Video className="h-4 w-4 text-brand-600" />
                                {interview.format === "ONSITE"
                                  ? "Очное собеседование"
                                  : "Онлайн-собеседование"}
                              </div>
                              <div className="mt-2.5 flex flex-wrap items-center justify-between gap-2">
                                <Badge
                                  variant="outline"
                                  className="rounded-lg bg-emerald-100 dark:bg-emerald-950 px-2.5 py-1 text-[11px] font-semibold text-emerald-800 dark:text-emerald-300"
                                >
                                  {msg.interviewWidget.scheduledLabel}
                                </Badge>
                                {interview.confirmation === "PENDING" ? (
                                  <>
                                    <Button
                                      size="sm"
                                      disabled={slot.isPending}
                                      onClick={() => slot.mutate(true)}
                                    >
                                      Подтвердить время
                                    </Button>
                                    <Button
                                      size="sm"
                                      variant="outline"
                                      disabled={slot.isPending}
                                      onClick={() => slot.mutate(false)}
                                    >
                                      Попросить перенос
                                    </Button>
                                  </>
                                ) : interview.confirmation === "DECLINED" ? (
                                  <span>Запрошен перенос</span>
                                ) : interview.format === "ONSITE" ? (
                                  <span>Время подтверждено</span>
                                ) : (
                                  <Link
                                    href={`/interview/${msg.interviewWidget.interviewId}`}
                                    className="inline-flex items-center gap-1 text-[11px] font-semibold text-brand-600 hover:underline"
                                  >
                                    <ExternalLink className="h-3.5 w-3.5" />
                                    Перейти в комнату
                                  </Link>
                                )}
                              </div>
                            </div>
                          )}

                        {msg.attachmentName && (
                          <div className="mt-2 inline-flex items-center gap-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 text-[11px] font-medium text-slate-700 dark:text-slate-200">
                            <Paperclip className="h-3 w-3" />
                            <a
                              className="underline break-all"
                              download
                              href={`/api/bff/conversations/${conversation.conversationId}/attachments?message=${msg.messageId}`}
                            >
                              {msg.attachmentName}
                            </a>
                          </div>
                        )}
                      </div>
                    </div>
                  );
                })}
              </div>

              {/* Chat Composer */}
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  if (!messageInput.trim() || conversation?.readOnly) return;
                  sendMessageMutation.mutate(messageInput.trim());
                }}
                className="flex items-center gap-2 border-t border-slate-100 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5"
              >
                <Input
                  type="file"
                  className="hidden"
                  accept=".pdf,.docx,.png,.jpeg,.jpg,.txt"
                  ref={fileInput}
                  onChange={(e) => {
                    const file = e.target.files?.[0];
                    if (file) attach.mutate(file);
                    e.target.value = "";
                  }}
                />
                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  disabled={attach.isPending || conversation.readOnly}
                  aria-label="Прикрепить файл"
                  onClick={() => fileInput.current?.click()}
                  className="rounded-lg p-2 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
                >
                  <Paperclip className="h-4 w-4" />
                </Button>
                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  aria-label="Добавить реакцию"
                  onClick={() => setMessageInput((v) => `${v} 👍`)}
                  className="rounded-lg p-2 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
                >
                  <Smile className="h-4 w-4" />
                </Button>
                <Input
                  aria-label={
                    conversation?.readOnly
                      ? "Чат переведён в режим «Только чтение»"
                      : "Написать сообщение..."
                  }
                  type="text"
                  disabled={conversation?.readOnly}
                  value={messageInput}
                  onChange={(e) => setMessageInput(e.target.value)}
                  placeholder={
                    conversation?.readOnly
                      ? "Чат переведён в режим «Только чтение»"
                      : "Написать сообщение..."
                  }
                  className="min-w-0 flex-1 bg-slate-50 dark:bg-slate-800 px-3.5 text-xs"
                />
                <Button
                  size="auto"
                  type="submit"
                  disabled={
                    conversation?.readOnly ||
                    sendMessageMutation.isPending ||
                    !messageInput.trim()
                  }
                  className="gap-1.5 px-4 py-2 text-xs"
                >
                  <span className="sr-only sm:not-sr-only">Отправить</span>
                  <Send className="h-3.5 w-3.5" />
                </Button>
              </form>
            </section>
          </Card>
        )}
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
                    Действительно до {offer.expiresAt} • Статус:{" "}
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

                <div className="space-y-2.5">
                  <div className="flex items-center gap-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5">
                    <Briefcase className="h-4 w-4 text-brand-600 shrink-0" />
                    <div>
                      <div className="text-[11px] text-slate-400">
                        Должность
                      </div>
                      <div className="text-sm font-semibold text-slate-900 dark:text-white">
                        {offer.positionTitle}
                      </div>
                    </div>
                  </div>

                  <div className="flex items-center gap-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5">
                    <Building2 className="h-4 w-4 text-brand-600 shrink-0" />
                    <div>
                      <div className="text-[11px] text-slate-400">
                        Подразделение
                      </div>
                      <div className="text-sm font-semibold text-slate-900 dark:text-white">
                        {offer.department}
                      </div>
                    </div>
                  </div>

                  <div className="rounded-xl bg-emerald-50/60 dark:bg-emerald-950/30 border border-emerald-100 dark:border-emerald-900 p-4">
                    <div className="flex items-center gap-2 text-xs text-slate-500">
                      <Wallet className="h-4 w-4 text-emerald-600" />
                      Оклад на руки
                    </div>
                    <div className="mt-1 text-2xl font-semibold text-slate-900 dark:text-white">
                      {formatRubles(offer.salaryNet)}{" "}
                      <span className="text-sm font-medium text-slate-500">
                        в месяц
                      </span>
                    </div>
                    <Badge
                      variant="outline"
                      className="mt-1.5 inline-block rounded bg-emerald-100 dark:bg-emerald-900 px-2 py-0.5 text-[10px] font-semibold text-emerald-800 dark:text-emerald-200"
                    >
                      Фиксированный оклад после вычета НДФЛ
                    </Badge>
                  </div>

                  <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                    <div className="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5">
                      <div className="text-[11px] text-slate-400">
                        Формат работы
                      </div>
                      <div className="mt-0.5 text-xs font-semibold text-slate-900 dark:text-white">
                        {offer.workFormatLabel}
                      </div>
                      <div className="text-[11px] text-slate-400">
                        Гибкое начало дня
                      </div>
                    </div>
                    <div className="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5">
                      <div className="flex items-center gap-1 text-[11px] text-slate-400">
                        <Calendar className="h-3.5 w-3.5 text-brand-600" />
                        Дата выхода
                      </div>
                      <div className="mt-0.5 text-xs font-semibold text-slate-900 dark:text-white">
                        {offer.startDate}
                      </div>
                      <div className="text-[11px] text-slate-400">
                        Оформление по ТК РФ
                      </div>
                    </div>
                  </div>
                </div>

                <div>
                  <div className="text-[11px] font-semibold  text-slate-400 mb-2">
                    Корпоративный пакет:
                  </div>
                  <div className="flex flex-wrap gap-1.5">
                    {offer.benefits.map((b) => (
                      <Badge
                        variant="outline"
                        key={b}
                        className="rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 text-xs font-medium text-slate-700 dark:text-slate-300"
                      >
                        {b}
                      </Badge>
                    ))}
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
                    {offer.digitalSignatureVerified && offer.signedPdfSha256
                      ? "PDF подписан сервисом Careeria"
                      : "Без электронной подписи"}
                  </span>
                </div>
              </div>
            ) : (
              <div className="space-y-4">
                <h2 className="text-lg font-semibold text-slate-900 dark:text-white">
                  История прохождения этапов (Журнал FSM)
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
