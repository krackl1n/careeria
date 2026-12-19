"use client";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableHeader,
  TableRow,
  TableHead,
  TableBody,
  TableCell,
} from "@/components/ui/table";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Choice } from "@/components/choice";

import React, { useMemo, useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  ArrowLeftRight,
  ArrowRight,
  Calendar,
  Check,
  CheckCircle2,
  Clock,
  GripVertical,
  Search,
  Star,
  UserPlus,
  Video,
} from "lucide-react";
import { checkOfferEligibility, getAllowedNextStages } from "@/domain/policies";
import type {
  InterviewSession,
  JobApplication,
  JobOffer,
  MeetingFormat,
  PipelineStage,
  RejectCode,
  Vacancy,
} from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { useRealtimeChannel } from "@/lib/realtime";
import {
  cn,
  formatCompensation,
  PIPELINE_STAGE_LABELS,
  REJECT_CODE_LABELS,
} from "@/lib/utils";
import { useAppUi } from "@/components/providers";

const KANBAN_COLUMNS: {
  id: string;
  title: string;
  targetStage: PipelineStage;
  matchStages: PipelineStage[];
}[] = [
  {
    id: "col-applied",
    title: "Новый отклик",
    targetStage: "APPLIED",
    matchStages: ["APPLIED"],
  },
  {
    id: "col-screening",
    title: "Первичный отбор",
    targetStage: "SCREENING",
    matchStages: ["SCREENING", "TECH_ASSESSMENT"],
  },
  {
    id: "col-interview",
    title: "Собеседование",
    targetStage: "INTERVIEW",
    matchStages: ["INTERVIEW"],
  },
  {
    id: "col-offer",
    title: "Оффер и прием",
    targetStage: "OFFER_PENDING",
    matchStages: ["OFFER_PENDING", "OFFER_ACCEPTED", "HIRED"],
  },
];

export default function RecruiterPipelinePage() {
  return (
    <React.Suspense fallback={<Skeleton className="h-96" />}>
      <Pipeline />
    </React.Suspense>
  );
}
function Pipeline() {
  const params = useSearchParams();

  const qc = useQueryClient();
  const { notify } = useAppUi();

  const [selectedVacancyId, setSelectedVacancyId] = useState(
    params.get("vacancyId") ?? "",
  );
  const [activeTab, setActiveTab] = useState<"board" | "list" | "history">(
    "board",
  );
  const [filterMode, setFilterMode] = useState<
    "all" | "attention" | "approved"
  >("all");
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedAppId, setSelectedAppId] = useState<string>("");

  // Stage Transition Panel State (Fig 4.18)
  const [requestedStage, setTargetStage] = useState<PipelineStage>("INTERVIEW");
  const [reason, setReason] = useState("");
  const [rejectCode, setRejectCode] = useState<RejectCode>("NOT_QUALIFIED");
  const [interviewDate, setInterviewDate] = useState("");
  const [meetingFormat, setMeetingFormat] =
    useState<MeetingFormat>("ONLINE_LIVEKIT");
  const [comment, setComment] = useState("");
  const [notifyCandidate, setNotifyCandidate] = useState(true);
  const [sendCalendar, setSendCalendar] = useState(true);

  // Offer Modal State
  const [offerModalApp, setOfferModalApp] = useState<JobApplication | null>(
    null,
  );
  const [offerSalary, setOfferSalary] = useState(0);
  const [offerGrade, setOfferGrade] = useState("");
  const [offerExpiry, setOfferExpiry] = useState("");
  const openOffer = (app: JobApplication) => {
    setOfferGrade("");
    setOfferExpiry("");
    setOfferSalary(0);
    setOfferModalApp(app);
  };

  const { data, isLoading, isError, refetch } = useQuery<{
    applications: JobApplication[];
    offers: JobOffer[];
    interviews: InterviewSession[];
    vacancies: Vacancy[];
  }>({
    queryKey: ["bff", "applications", "pipeline", selectedVacancyId],
    refetchInterval: 10000,
    queryFn: () =>
      bffFetch(
        `/api/bff/applications?vacancyId=${encodeURIComponent(selectedVacancyId)}`,
      ),
  });

  const { publishLocal } = useRealtimeChannel("pipeline", () => {
    qc.invalidateQueries({ queryKey: ["bff", "applications"] });
  });

  const vacancies = (data?.vacancies ?? []).filter(
    (v) => v.status === "VACANCY_STATUS_PUBLISHED",
  );
  const currentVacancy =
    vacancies.find((v) => v.vacancyId === selectedVacancyId) ?? vacancies[0];

  if (currentVacancy && selectedVacancyId !== currentVacancy.vacancyId)
    setSelectedVacancyId(currentVacancy.vacancyId);
  const filteredApps = useMemo(() => {
    let list = data?.applications ?? [];
    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      list = list.filter(
        (a) =>
          a.candidateName.toLowerCase().includes(q) ||
          a.candidateSkills.some((s) => s.toLowerCase().includes(q)),
      );
    }
    if (filterMode === "attention") {
      list = list.filter(
        (a) => a.waitingHours >= 3 && a.currentStage !== "HIRED",
      );
    } else if (filterMode === "approved") {
      list = list.filter((a) => a.managerApproved);
    }
    return list;
  }, [data?.applications, filterMode, searchQuery]);

  const selectedApp =
    filteredApps.find((a) => a.applicationId === selectedAppId) ??
    filteredApps[0];

  const recruiterStages = (app: JobApplication) =>
    app.currentStage === "OFFER_ACCEPTED"
      ? []
      : getAllowedNextStages(
          app.currentStage,
          currentVacancy?.pipelineStages,
        ).filter(
          (stage) =>
            !["WITHDRAWN", "OFFER_PENDING", "OFFER_ACCEPTED", "HIRED"].includes(
              stage,
            ) &&
            (stage !== "INTERVIEW" ||
              (app.managerApproved && app.currentStage !== "OFFER_PENDING")),
        );
  const allowedNext = selectedApp ? recruiterStages(selectedApp) : [];

  const targetStage = allowedNext.includes(requestedStage)
    ? requestedStage
    : allowedNext.find((s) => !["REJECTED", "CANCELLED"].includes(s));

  const selectApplicationForTransition = (
    app: JobApplication,
    preferredNext?: PipelineStage,
  ) => {
    setSelectedAppId(app.applicationId);
    setReason("");
    setComment("");
    setInterviewDate("");
    const nextList = recruiterStages(app);
    const chosen =
      preferredNext && nextList.includes(preferredNext)
        ? preferredNext
        : nextList.includes("INTERVIEW")
          ? "INTERVIEW"
          : (nextList.find((s) => !["CANCELLED", "REJECTED"].includes(s)) ??
            app.currentStage);
    setTargetStage(chosen);
  };

  const transitionMutation = useMutation({
    mutationFn: () => {
      if (!selectedApp || !targetStage) throw new Error("Кандидат не выбран");
      return bffFetch(`/api/bff/applications/${selectedApp.applicationId}`, {
        method: "PATCH",
        json: {
          toStage: targetStage,
          reason,
          rejectCode: targetStage === "REJECTED" ? rejectCode : undefined,
          scheduledAt:
            targetStage === "INTERVIEW" && interviewDate
              ? new Date(interviewDate).toISOString()
              : undefined,
          meetingFormat,
          interviewers: ["Елена Романова (Рекрутер)", "А. Волков (Tech Lead)"],
          comment,
          notifyCandidate,
          notifyManager: sendCalendar,
        },
      });
    },
    onSuccess: async () => {
      publishLocal("stage_transition", {});
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      await qc.invalidateQueries({ queryKey: ["bff", "interviews"] });
      setReason("");
      setComment("");
      setInterviewDate("");
      notify(
        `Этап кандидата ${selectedApp?.candidateName} переведён в «${targetStage && PIPELINE_STAGE_LABELS[targetStage]}»`,
        "success",
      );
    },
    onError: (err) => {
      notify(
        err instanceof Error
          ? err.message
          : "На этот этап пока нельзя перейти",
        "error",
      );
    },
  });

  const createOfferMutation = useMutation({
    mutationFn: (app: JobApplication) =>
      bffFetch(`/api/bff/applications/${app.applicationId}`, {
        method: "PATCH",
        json: {
          action: "create_offer",
          grade: offerGrade.trim(),
          salaryNet: offerSalary,
          expiresAt: new Date(offerExpiry).toISOString(),
        },
      }),
    onSuccess: async () => {
      setOfferModalApp(null);
      publishLocal("offer_created", {});
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify(
        "Цифровой оффер сформирован и отправлен в кабинет кандидата!",
        "success",
      );
    },
    onError: (err) => {
      notify(
        err instanceof Error ? err.message : "Ошибка создания оффера",
        "error",
      );
    },
  });

  const allTransitions = useMemo(
    () =>
      filteredApps
        .flatMap((a) =>
          a.transitions.map((t) => ({ ...t, candidateName: a.candidateName })),
        )
        .sort((a, b) => b.occurredAt.localeCompare(a.occurredAt)),
    [filteredApps],
  );

  if (isLoading) return <Skeleton className="h-96 rounded-xl" />;
  if (isError) return <WorkspaceError retry={() => refetch()} />;
  if (!currentVacancy)
    return (
      <div className="workspace-page">
        <h1 className="text-2xl font-semibold">Воронка найма</h1>
        <WorkspaceState
          kind="job"
          title="Нет опубликованных вакансий"
          description="Опубликуйте вакансию, чтобы получать отклики и отслеживать этапы отбора."
          action={
            data?.vacancies.length
              ? { label: "К вакансиям", href: "/recruiter/vacancies" }
              : { label: "Создать вакансию", href: "/recruiter/vacancies/new" }
          }
        />
      </div>
    );
  return (
    <Tabs
      value={activeTab}
      onValueChange={(v) => setActiveTab(v as typeof activeTab)}
      className="workspace-page"
    >
      {/* Top Vacancy Pipeline Header (Fig 4.18) */}
      <Card className="p-5 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
          <Link
            href="/recruiter/vacancies"
            className="inline-flex items-center gap-1.5 font-semibold text-slate-500 hover:text-brand-600"
          >
            <ArrowLeft className="h-3.5 w-3.5" />К списку вакансий / Воронка
            найма
          </Link>

          <div className="flex flex-wrap items-center gap-2">
            <Badge
              variant="outline"
              className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 font-semibold text-emerald-700 dark:text-emerald-300"
            >
              <span className="h-2 w-2 rounded-full bg-emerald-500" />
              Опубликована
            </Badge>
            {currentVacancy.targetDaysToFill > 0 && (
              <Badge variant="outline">
                Плановый срок закрытия, дн. {currentVacancy.targetDaysToFill}
              </Badge>
            )}
          </div>
        </div>

        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="text-xl font-semibold text-slate-900 dark:text-white">
              Вакансия: {currentVacancy.title}
            </h1>
            {currentVacancy.department && (
              <Badge variant="outline">{currentVacancy.department}</Badge>
            )}{" "}
          </div>

          <div className="flex min-w-0 flex-wrap items-center gap-3 text-xs text-slate-500">
            {currentVacancy && (
              <span>
                Бюджет:{" "}
                {formatCompensation(currentVacancy.compensation).primary} •{" "}
                {currentVacancy.location}
              </span>
            )}
            <Choice
              label="Вакансия"
              className="min-w-0 max-w-full text-xs sm:w-80"
              value={selectedVacancyId}
              onChange={setSelectedVacancyId}
              options={vacancies.map((v) => ({
                value: v.vacancyId,
                label: v.title,
              }))}
            />
          </div>
        </div>

        {/* View Tabs */}
        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 dark:border-slate-800 pt-3">
          <TabsList
            aria-label="Воронка найма"
            className="h-auto flex-wrap justify-start"
          >
            <TabsTrigger value="board" className="text-xs">
              Доска этапов · {filteredApps.length}
            </TabsTrigger>
            <TabsTrigger value="list" className="text-xs">
              Список кандидатов
            </TabsTrigger>
            <TabsTrigger value="history" className="text-xs">
              История решений
            </TabsTrigger>
          </TabsList>
          <div className="flex flex-wrap items-center gap-2">
            <div className="relative w-56">
              <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
              <Input
                aria-label="Поиск по имени или навыку"
                type="search"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Имя или навык"
                className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 py-1.5 pl-8 pr-3 text-xs"
              />
            </div>

            {(
              [
                { id: "all", label: `Все (${filteredApps.length})` },
                { id: "attention", label: "Требуют внимания" },
                { id: "approved", label: "Согласованы" },
              ] as const
            ).map((f) => (
              <Button
                variant="plain"
                size="auto"
                key={f.id}
                type="button"
                onClick={() => setFilterMode(f.id)}
                className={cn(
                  "rounded-xl px-3 py-1.5 text-xs font-semibold transition",
                  filterMode === f.id
                    ? "bg-brand-100/80 dark:bg-brand-950 text-brand-700 dark:text-brand-300"
                    : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300",
                )}
              >
                {f.label}
              </Button>
            ))}

            <Button asChild size="auto">
              <Link
                href="/recruiter/talents"
                className="gap-1.5 px-3.5 py-1.5 text-xs"
              >
                <UserPlus className="h-3.5 w-3.5" />
                Добавить кандидата
              </Link>
            </Button>
          </div>
        </div>
      </Card>

      {!filteredApps.length ? (
        searchQuery.trim() || filterMode !== "all" ? (
          <WorkspaceState
            kind="filter"
            title="Совпадений нет"
            description="Попробуйте показать всех кандидатов по этой вакансии."
            action={{
              label: "Сбросить фильтры",
              onClick: () => {
                setSearchQuery("");
                setFilterMode("all");
              },
            }}
          />
        ) : (
          <WorkspaceState
            kind="application"
            title="Откликов пока нет"
            description="После первого отклика здесь появится карточка кандидата."
            action={{
              label: "Посмотреть вакансию",
              href: "/vacancies/" + currentVacancy.vacancyId,
            }}
          />
        )
      ) : (
        <>
          <TabsContent value="history">
            <Card className="p-6 space-y-3">
              <h2 className="text-base font-semibold">
                История изменений этапа отбора
              </h2>
              {!allTransitions.length && (
                <WorkspaceState
                  kind="task"
                  title="Переходов пока нет"
                  description="Здесь появится история изменений этапов отбора."
                />
              )}
              {allTransitions.map((tr) => (
                <div
                  key={tr.id}
                  className="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-3.5 text-xs"
                >
                  <div>
                    <span className="font-semibold text-slate-900 dark:text-white">
                      {tr.candidateName}
                    </span>
                    <span className="mx-2 text-brand-600 font-semibold">
                      {tr.fromStage
                        ? PIPELINE_STAGE_LABELS[tr.fromStage]
                        : "Старт"}{" "}
                      → {PIPELINE_STAGE_LABELS[tr.toStage]}
                    </span>
                    <p className="mt-0.5 text-slate-500">{tr.reason}</p>
                  </div>
                  <div className="text-[11px] text-slate-400 shrink-0">
                    {tr.actorName}
                  </div>
                </div>
              ))}
            </Card>
          </TabsContent>
          <TabsContent value="list">
            <Card className="overflow-x-auto">
              <Table className="w-full text-left text-xs">
                <TableHeader className="border-b border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/50 text-slate-500">
                  <TableRow>
                    <TableHead className="px-4 py-3 font-semibold">
                      Кандидат
                    </TableHead>
                    <TableHead className="px-4 py-3 font-semibold">
                      Этап отбора
                    </TableHead>
                    <TableHead className="px-4 py-3 font-semibold">
                      Совпадение
                    </TableHead>
                    <TableHead className="px-4 py-3 font-semibold">
                      Руководитель
                    </TableHead>
                    <TableHead className="px-4 py-3 font-semibold">
                      Действия
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody className="divide-y divide-slate-100 dark:divide-slate-800">
                  {filteredApps.map((app) => (
                    <TableRow key={app.applicationId}>
                      <TableCell className="px-4 py-3 font-semibold">
                        {app.candidateName}
                      </TableCell>
                      <TableCell className="px-4 py-3">
                        <Badge
                          variant="outline"
                          className="rounded-full bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 font-semibold text-brand-700 dark:text-brand-300"
                        >
                          {PIPELINE_STAGE_LABELS[app.currentStage]}
                        </Badge>
                      </TableCell>
                      <TableCell className="px-4 py-3 font-semibold text-emerald-600">
                        {app.matchScore}%
                      </TableCell>
                      <TableCell className="px-4 py-3">
                        {app.managerApproved ? "Согласован ✓" : "Ожидает"}
                      </TableCell>
                      <TableCell className="px-4 py-3">
                        <Button
                          variant="link"
                          size="auto"
                          type="button"
                          onClick={() => {
                            selectApplicationForTransition(app);
                            setActiveTab("board");
                          }}
                          className="text-brand-600 hover:underline"
                        >
                          Управлять этапом →
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </Card>
          </TabsContent>
          <TabsContent value="board">
            <div className="grid grid-cols-1 gap-5 xl:grid-cols-12">
              {/* 4 Kanban Columns (8 cols) */}
              <div className="xl:col-span-8 grid min-w-0 grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-[repeat(4,minmax(12rem,1fr))] xl:grid-cols-[repeat(4,minmax(10rem,1fr))] lg:overflow-x-auto lg:pb-3">
                {KANBAN_COLUMNS.map((col) => {
                  const colApps = filteredApps.filter((a) =>
                    col.matchStages.includes(a.currentStage),
                  );

                  return (
                    <div
                      key={col.id}
                      onDragOver={(e) => e.preventDefault()}
                      onDrop={(e) => {
                        e.preventDefault();
                        const droppedAppId =
                          e.dataTransfer.getData("text/plain");
                        const found = filteredApps.find(
                          (a) => a.applicationId === droppedAppId,
                        );
                        if (!found) return;
                        if (
                          col.targetStage === "OFFER_PENDING" &&
                          found.currentStage === "INTERVIEW"
                        ) {
                          if (
                            !checkOfferEligibility(
                              found.currentStage,
                              (data?.interviews ?? []).filter(
                                (i) => i.applicationId === found.applicationId,
                              ),
                            ).eligible
                          )
                            return notify(
                              "Сначала нужна оценка интервьюера",
                              "error",
                            );
                          openOffer(found);
                          return;
                        }
                        if (recruiterStages(found).includes(col.targetStage)) {
                          selectApplicationForTransition(
                            found,
                            col.targetStage,
                          );
                          notify(
                            `Выбран маршрут «${PIPELINE_STAGE_LABELS[found.currentStage]} → ${PIPELINE_STAGE_LABELS[col.targetStage]}». Подтвердите причину справа.`,
                            "info",
                          );
                        } else {
                          notify(
                            `Прямой переход из «${PIPELINE_STAGE_LABELS[found.currentStage]}» в «${PIPELINE_STAGE_LABELS[col.targetStage]}» недоступен.`,
                            "error",
                          );
                        }
                      }}
                      className="flex flex-col rounded-2xl bg-slate-100/80 dark:bg-slate-900/70 border border-slate-200/70 dark:border-slate-800 p-3 xl:p-2 sm:min-h-[540px]"
                    >
                      <div className="flex items-center justify-between px-1 pb-3">
                        <span className="text-xs font-semibold text-slate-800 dark:text-slate-100">
                          {col.title}
                        </span>
                        <Badge
                          variant="outline"
                          className="flex h-5 min-w-[20px] items-center justify-center rounded-full bg-brand-100 dark:bg-brand-950 px-1.5 text-[11px] font-semibold text-brand-700 dark:text-brand-300"
                        >
                          {colApps.length}
                        </Badge>
                      </div>

                      <div className="space-y-3 flex-1">
                        {colApps.map((app) => {
                          const isSelected =
                            selectedApp?.applicationId === app.applicationId;
                          const isHired = app.currentStage === "HIRED";
                          const offer = data?.offers.find(
                            (o) => o.offerId === app.offerId,
                          );
                          const appInterviews = (data?.interviews ?? []).filter(
                            (iv) => iv.applicationId === app.applicationId,
                          );
                          const offerEligible =
                            app.currentStage === "INTERVIEW" &&
                            checkOfferEligibility(
                              app.currentStage,
                              appInterviews,
                            ).eligible;

                          return (
                            <div
                              key={app.applicationId}
                              draggable={!isHired}
                              onDragStart={(e) =>
                                e.dataTransfer.setData(
                                  "text/plain",
                                  app.applicationId,
                                )
                              }
                              onClick={() =>
                                selectApplicationForTransition(app)
                              }
                              className={cn(
                                "cursor-pointer rounded-xl border p-3 xl:p-2 transition-colors space-y-2",
                                isHired
                                  ? "border-emerald-300 bg-emerald-50/90 dark:border-emerald-800 dark:bg-emerald-950/40"
                                  : isSelected
                                    ? "border-2 border-brand-600 bg-white dark:bg-slate-900 shadow-md"
                                    : "border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-brand-300",
                              )}
                            >
                              <div className="flex items-start justify-between gap-1">
                                <div className="flex items-center gap-2 min-w-0">
                                  <div
                                    className={cn(
                                      "flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-[11px] font-semibold text-white",
                                      isHired
                                        ? "bg-emeraldAction"
                                        : "bg-brand-600",
                                    )}
                                  >
                                    {app.candidateInitials}
                                  </div>
                                  <div className="min-w-0">
                                    <div className="break-words text-sm font-semibold text-slate-900 dark:text-white">
                                      {app.candidateName}
                                    </div>
                                    {isSelected && !isHired && (
                                      <div className="text-[10px] font-semibold text-brand-600">
                                        Выбран
                                      </div>
                                    )}
                                  </div>
                                </div>
                                <GripVertical className="h-3.5 w-3.5 shrink-0 text-slate-300" />
                              </div>

                              <div className="text-[11px] text-slate-500">
                                {app.candidateHeadline}
                              </div>

                              <div className="flex flex-wrap gap-1">
                                {app.candidateSkills.map((sk) => (
                                  <Badge
                                    variant="outline"
                                    key={sk}
                                    className="rounded-md bg-brand-50 dark:bg-brand-950 px-2 py-0.5 text-[10px] font-semibold text-brand-700 dark:text-brand-300"
                                  >
                                    {sk}
                                  </Badge>
                                ))}
                              </div>

                              {app.waitingHours > 0 &&
                                app.currentStage === "APPLIED" && (
                                  <div className="inline-flex items-center gap-1 rounded-lg bg-amber-50 dark:bg-amber-950/70 px-2 py-1 text-[10px] font-semibold text-amber-700 dark:text-amber-300">
                                    <Clock className="h-3 w-3" />
                                    Ожидает ответа: {app.waitingHours} ч
                                  </div>
                                )}

                              {app.managerApproved && !isHired && (
                                <div className="flex items-center gap-1 rounded-lg bg-emerald-50 dark:bg-emerald-950/70 px-2.5 py-1 text-[10px] font-semibold text-emerald-700 dark:text-emerald-300">
                                  <CheckCircle2 className="h-3 w-3 shrink-0" />
                                  Согласован руководителем ✓
                                </div>
                              )}

                              {app.interviewScore && (
                                <div className="inline-flex items-center gap-1 rounded-lg bg-brand-50 dark:bg-brand-950 px-2 py-1 text-[10px] font-semibold text-brand-700 dark:text-brand-300">
                                  <Star className="h-3 w-3" />
                                  Оценка: {app.interviewScore} из 5.0
                                </div>
                              )}

                              {app.interviewId && app.nextInterviewLabel && (
                                <Link
                                  href={`/interview/${app.interviewId}`}
                                  onClick={(e) => e.stopPropagation()}
                                  className="flex items-center gap-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1.5 text-[10px] font-semibold text-slate-700 dark:text-slate-200 hover:text-brand-600"
                                >
                                  <Calendar className="h-3 w-3 text-brand-600" />
                                  {app.nextInterviewLabel}
                                </Link>
                              )}

                              {offerEligible && (
                                <Button
                                  variant="success"
                                  size="auto"
                                  type="button"
                                  onClick={(e) => {
                                    e.stopPropagation();
                                    openOffer(app);
                                  }}
                                  className="w-full py-1.5 text-[11px]"
                                >
                                  Сформировать оффер
                                </Button>
                              )}

                              {isHired && (
                                <div className="space-y-1.5 pt-1">
                                  <Badge
                                    variant="outline"
                                    className="inline-flex items-center gap-1 rounded-lg bg-emeraldAction px-2.5 py-1 text-[10px] font-semibold text-white"
                                  >
                                    <Check className="h-3 w-3" />
                                    Принят в штат
                                  </Badge>
                                  {offer && (
                                    <div className="text-xs font-medium text-emerald-900 dark:text-emerald-200">
                                      {offer.salaryNet.toLocaleString("ru-RU")}{" "}
                                      {offer.currency} на руки
                                    </div>
                                  )}
                                  {app.hrisDocumentNumber && (
                                    <div className="text-[10px] text-emerald-700 dark:text-emerald-300">
                                      1С:ЗУП {app.hrisDocumentNumber}
                                    </div>
                                  )}
                                </div>
                              )}

                              {!isHired && (
                                <div className="flex flex-wrap items-center justify-between border-t border-slate-100 dark:border-slate-800 pt-2 text-[10px] text-slate-400">
                                  <span>{app.matchScore}% совпадение</span>
                                  <Button
                                    variant="link"
                                    size="sm"
                                    aria-label={`Выбрать: ${app.candidateName}`}
                                    aria-pressed={isSelected}
                                    className="h-auto p-0 dark:text-brand-300"
                                  >
                                    Выбрать
                                  </Button>
                                </div>
                              )}
                            </div>
                          );
                        })}
                      </div>
                    </div>
                  );
                })}
              </div>

              {/* Right Panel: Перевод кандидата (Fig 4.18) */}
              <aside className="xl:col-span-4">
                {selectedApp && (
                  <Card className="sticky top-20 p-5 space-y-4">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-2 text-sm font-semibold text-slate-900 dark:text-white">
                        <ArrowLeftRight className="h-4 w-4 text-brand-600" />
                        Перевод кандидата
                      </div>
                      {selectedApp.resumeDownloadable && (
                        <Button asChild size="sm" variant="outline">
                          <a
                            download
                            href={"/api/bff/resumes/" + selectedApp.resumeId}
                          >
                            Резюме
                          </a>
                        </Button>
                      )}
                      {selectedApp.interviewId && (
                        <Link
                          href={`/interview/${selectedApp.interviewId}`}
                          className="inline-flex items-center gap-1 text-xs font-semibold text-brand-600 hover:underline"
                        >
                          <Video className="h-3.5 w-3.5" />В комнату
                        </Link>
                      )}
                    </div>

                    {/* Candidate Header Card */}
                    <div className="flex items-center gap-3 rounded-xl bg-brand-50/60 dark:bg-brand-950/40 p-3.5">
                      <Avatar className="flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-brand-600 text-sm font-semibold text-white">
                        <AvatarFallback className="bg-transparent">
                          {selectedApp.candidateInitials}
                        </AvatarFallback>
                      </Avatar>
                      <div className="min-w-0">
                        <div className="truncate text-sm font-semibold text-slate-900 dark:text-white">
                          {selectedApp.candidateName}
                        </div>
                        <div className="truncate text-xs text-slate-500">
                          {selectedApp.candidateHeadline}
                        </div>
                        <Badge
                          variant="outline"
                          className="mt-1 inline-block rounded-md bg-brand-100 dark:bg-brand-900 px-2 py-0.5 text-[10px] font-semibold text-brand-700 dark:text-brand-200"
                        >
                          Совпадение на {selectedApp.matchScore}%
                        </Badge>
                      </div>
                    </div>

                    {/* Route Transition Box */}
                    <div className="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5">
                      <div className="text-xs font-medium text-muted-foreground mb-2">
                        Этап отбора
                      </div>
                      <div className="flex items-center justify-between gap-2">
                        <Badge
                          variant="outline"
                          className="rounded-xl bg-slate-200/70 dark:bg-slate-700 px-3 py-2 text-xs font-semibold text-slate-700 dark:text-slate-200 text-center flex-1"
                        >
                          {PIPELINE_STAGE_LABELS[selectedApp.currentStage]}
                        </Badge>
                        <ArrowRight className="h-4 w-4 text-brand-600 shrink-0" />
                        {allowedNext.length > 0 ? (
                          <Choice<PipelineStage>
                            label="Следующий этап"
                            value={targetStage ?? ""}
                            onChange={setTargetStage}
                            className="min-w-0 flex-1 text-xs"
                            options={allowedNext.map((value) => ({
                              value,
                              label: PIPELINE_STAGE_LABELS[value],
                            }))}
                          />
                        ) : (
                          <Badge
                            variant="outline"
                            className="rounded-xl bg-emeraldAction px-3 py-2 text-xs font-semibold text-white flex-1 text-center"
                          >
                            Терминальный этап
                          </Badge>
                        )}
                      </div>
                    </div>

                    {allowedNext.length > 0 && (
                      <>
                        <div>
                          <Label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                            Причина перевода *
                          </Label>
                          <Choice
                            label="Причина перевода"
                            value={reason}
                            onChange={setReason}
                            className="h-auto min-h-9 whitespace-normal text-left text-xs [&>span]:line-clamp-none"
                            options={[
                              "Принято на рассмотрение",
                              "Успешный отбор и согласование руководителем",
                              "Назначено предварительное тестирование",
                              "Высокий балл предварительного тестирования",
                              "Положительный протокол технического интервью",
                              "Мотивированный отказ по итогам рассмотрения",
                            ].map((value) => ({ value, label: value }))}
                          />
                        </div>

                        {targetStage === "REJECTED" && (
                          <div>
                            <Label className="block text-xs font-semibold text-rose-600 mb-1.5">
                              Причина отказа
                            </Label>
                            <Choice<RejectCode>
                              label="Причина отказа"
                              value={rejectCode}
                              onChange={setRejectCode}
                              options={Object.entries(REJECT_CODE_LABELS).map(
                                ([key, label]) => ({
                                  value: key as RejectCode,
                                  label,
                                }),
                              )}
                            />
                          </div>
                        )}

                        {targetStage === "INTERVIEW" && (
                          <>
                            <div>
                              <Label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                                Дата и время встречи
                              </Label>
                              <Input
                                aria-label="Дата и время встречи"
                                type="datetime-local"
                                value={interviewDate}
                                onChange={(e) =>
                                  setInterviewDate(e.target.value)
                                }
                                className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-xs font-medium"
                              />
                            </div>

                            <div>
                              <Label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                                Формат собеседования
                              </Label>
                              <div className="grid grid-cols-2 gap-2">
                                <Button
                                  variant={
                                    meetingFormat === "ONLINE_LIVEKIT"
                                      ? "default"
                                      : "outline"
                                  }
                                  aria-pressed={
                                    meetingFormat === "ONLINE_LIVEKIT"
                                  }
                                  onClick={() =>
                                    setMeetingFormat("ONLINE_LIVEKIT")
                                  }
                                >
                                  Онлайн
                                </Button>
                                <Button
                                  variant={
                                    meetingFormat === "ONSITE"
                                      ? "default"
                                      : "outline"
                                  }
                                  aria-pressed={meetingFormat === "ONSITE"}
                                  onClick={() => setMeetingFormat("ONSITE")}
                                >
                                  В офисе
                                </Button>
                              </div>
                            </div>

                            <div>
                              <Label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                                Интервьюеры
                              </Label>
                              <div className="flex flex-wrap gap-1.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-2.5">
                                <Badge
                                  variant="outline"
                                  className="rounded-lg bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 px-2.5 py-1 text-[11px] font-semibold"
                                >
                                  Елена Романова (Рекрутер)
                                </Badge>
                                <Badge
                                  variant="outline"
                                  className="rounded-lg bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 px-2.5 py-1 text-[11px] font-semibold"
                                >
                                  А. Волков (Tech Lead)
                                </Badge>
                              </div>
                            </div>
                          </>
                        )}

                        <div>
                          <Label
                            htmlFor="field-comment"
                            className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5"
                          >
                            Комментарий для команды
                          </Label>
                          <Textarea
                            id="field-comment"
                            rows={2}
                            value={comment}
                            onChange={(e) => setComment(e.target.value)}
                            className="bg-slate-50 dark:bg-slate-800 p-2.5 text-xs"
                          />
                        </div>

                        <div className="space-y-2 text-xs text-slate-600 dark:text-slate-300">
                          <Label className="flex items-center gap-2 cursor-pointer">
                            <Checkbox
                              checked={notifyCandidate}
                              onCheckedChange={(value) =>
                                setNotifyCandidate(value === true)
                              }
                            />
                            Уведомить соискателя в кабинете
                          </Label>
                          <Label className="flex items-center gap-2 cursor-pointer">
                            <Checkbox
                              disabled={targetStage !== "INTERVIEW"}
                              checked={
                                targetStage === "INTERVIEW" && sendCalendar
                              }
                              onCheckedChange={(value) =>
                                setSendCalendar(value === true)
                              }
                            />
                            Уведомить руководителя о встрече
                          </Label>
                        </div>

                        <Button
                          type="button"
                          onClick={() => transitionMutation.mutate()}
                          disabled={
                            !targetStage ||
                            reason.trim().length < 3 ||
                            transitionMutation.isPending ||
                            (targetStage === "INTERVIEW" && !interviewDate)
                          }
                          className="h-auto w-full whitespace-normal text-xs"
                        >
                          <Check className="h-4 w-4" />
                          {transitionMutation.isPending
                            ? "Сохранение…"
                            : "Подтвердить перевод этапа"}
                        </Button>
                      </>
                    )}
                  </Card>
                )}
              </aside>
            </div>
          </TabsContent>
        </>
      )}

      {offerModalApp && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setOfferModalApp(null);
          }}
        >
          <DialogContent className="max-h-[92dvh] w-[calc(100%-2rem)] max-w-md overflow-y-auto rounded-xl border-border">
            <DialogTitle className="pr-6">
              Оффер для кандидата · {offerModalApp.candidateName}
            </DialogTitle>
            <DialogDescription>
              Собеседование завершено
              {offerModalApp.interviewScore != null &&
                ` с оценкой ${offerModalApp.interviewScore} из 5`}
            </DialogDescription>
            <Label className="grid gap-2 text-sm">
              Оклад на руки в месяц, ₽
              <Input
                type="number"
                min={1}
                value={offerSalary || ""}
                onChange={(e) => setOfferSalary(Number(e.target.value))}
              />
            </Label>
            <Label className="grid gap-2 text-sm">
              Грейд
              <Input
                value={offerGrade}
                onChange={(e) => setOfferGrade(e.target.value)}
              />
            </Label>
            <Label className="grid gap-2 text-sm">
              Срок действия по местному времени, минимум 24 часа
              <Input
                type="datetime-local"
                value={offerExpiry}
                onChange={(e) => setOfferExpiry(e.target.value)}
              />
            </Label>
            <div className="flex flex-wrap justify-end gap-2">
              <Button variant="outline" onClick={() => setOfferModalApp(null)}>
                Отмена
              </Button>
              <Button
                onClick={() => {
                  if (!(Date.parse(offerExpiry) >= Date.now() + 86400000))
                    return notify(
                      "До истечения оффера должно оставаться не менее 24 часов",
                      "error",
                    );
                  createOfferMutation.mutate(offerModalApp);
                }}
                disabled={
                  createOfferMutation.isPending ||
                  !offerExpiry ||
                  !offerGrade.trim() ||
                  offerSalary <= 0 ||
                  !Number.isSafeInteger(offerSalary)
                }
              >
                Отправить оффер
              </Button>
            </div>
          </DialogContent>
        </Dialog>
      )}
    </Tabs>
  );
}
