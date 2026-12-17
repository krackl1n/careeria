"use client";

import React, { useMemo, useState } from "react";
import Link from "next/link";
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
  X,
} from "lucide-react";
import {
  canTransitionStage,
  checkOfferEligibility,
  getAllowedNextStages,
} from "@/domain/policies";
import type {
  InterviewSession,
  JobApplication,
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
  const qc = useQueryClient();
  const { notify } = useAppUi();

  const [selectedVacancyId, setSelectedVacancyId] = useState("vac-go-senior");
  const [activeTab, setActiveTab] = useState<"board" | "list" | "history">(
    "board"
  );
  const [filterMode, setFilterMode] = useState<"all" | "attention" | "approved">(
    "all"
  );
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedAppId, setSelectedAppId] = useState<string>(
    "app-kan-sokolov-screen"
  );

  // Stage Transition Panel State (Fig 4.18)
  const [targetStage, setTargetStage] = useState<PipelineStage>("INTERVIEW");
  const [reason, setReason] = useState(
    "Успешный отбор и согласование руководителем"
  );
  const [rejectCode, setRejectCode] = useState<RejectCode>("NOT_QUALIFIED");
  const [interviewDate, setInterviewDate] = useState("15 декабря, 15:00");
  const [meetingFormat, setMeetingFormat] =
    useState<MeetingFormat>("ONLINE_LIVEKIT");
  const [comment, setComment] = useState(
    "Опыт и навыки полностью подходят. Назначено онлайн-собеседование."
  );
  const [notifyCandidate, setNotifyCandidate] = useState(true);
  const [sendCalendar, setSendCalendar] = useState(true);

  // Offer Modal State
  const [offerModalApp, setOfferModalApp] = useState<JobApplication | null>(
    null
  );
  const [offerSalary, setOfferSalary] = useState(430000);
  const [offerStartDate, setOfferStartDate] = useState("21 декабря 2026 г.");

  const { data, isLoading } = useQuery<{
    applications: JobApplication[];
    interviews: InterviewSession[];
    vacancies: Vacancy[];
  }>({
    queryKey: ["bff", "applications", "pipeline", selectedVacancyId],
    queryFn: () =>
      bffFetch(`/api/bff/applications?vacancyId=${selectedVacancyId}`),
  });

  const { publishLocal } = useRealtimeChannel("pipeline", () => {
    qc.invalidateQueries({ queryKey: ["bff", "applications"] });
  });

  const vacancies = (data?.vacancies ?? []).filter(
    (v) => v.status === "VACANCY_STATUS_PUBLISHED"
  );
  const currentVacancy =
    vacancies.find((v) => v.vacancyId === selectedVacancyId) ?? vacancies[0];

  const filteredApps = useMemo(() => {
    let list = (data?.applications ?? []).filter(
      (a) => a.applicationId !== "app-2026-481"
    );
    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      list = list.filter(
        (a) =>
          a.candidateName.toLowerCase().includes(q) ||
          a.candidateSkills.some((s) => s.toLowerCase().includes(q))
      );
    }
    if (filterMode === "attention") {
      list = list.filter((a) => a.waitingHours >= 3 && a.currentStage !== "HIRED");
    } else if (filterMode === "approved") {
      list = list.filter((a) => a.managerApproved);
    }
    return list;
  }, [data?.applications, filterMode, searchQuery]);

  const selectedApp =
    filteredApps.find((a) => a.applicationId === selectedAppId) ??
    filteredApps[0];

  const allowedNext = selectedApp
    ? getAllowedNextStages(selectedApp.currentStage)
    : [];

  const selectApplicationForTransition = (
    app: JobApplication,
    preferredNext?: PipelineStage
  ) => {
    setSelectedAppId(app.applicationId);
    const nextList = getAllowedNextStages(app.currentStage);
    const chosen =
      preferredNext && nextList.includes(preferredNext)
        ? preferredNext
        : nextList.includes("INTERVIEW")
          ? "INTERVIEW"
          : nextList[0] ?? app.currentStage;
    setTargetStage(chosen);
  };

  const transitionMutation = useMutation({
    mutationFn: () => {
      if (!selectedApp) throw new Error("Кандидат не выбран");
      return bffFetch(`/api/bff/applications/${selectedApp.applicationId}`, {
        method: "PATCH",
        json: {
          toStage: targetStage,
          reason,
          rejectCode: targetStage === "REJECTED" ? rejectCode : undefined,
          interviewDateLabel: interviewDate,
          meetingFormat,
          interviewers: [
            "Елена Романова (Рекрутер)",
            "А. Волков (Tech Lead)",
          ],
          comment,
          notifyCandidate,
          sendCalendarInvite: sendCalendar,
        },
      });
    },
    onSuccess: async () => {
      publishLocal("stage_transition", {});
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify(
        `Этап кандидата ${selectedApp?.candidateName} переведён в «${PIPELINE_STAGE_LABELS[targetStage]}» (записано в журнал FSM)`,
        "success"
      );
    },
    onError: (err) => {
      notify(
        err instanceof Error ? err.message : "Переход заблокирован политикой FSM",
        "error"
      );
    },
  });

  const createOfferMutation = useMutation({
    mutationFn: (app: JobApplication) =>
      bffFetch(`/api/bff/applications/${app.applicationId}`, {
        method: "PATCH",
        json: {
          action: "create_offer",
          positionTitle: currentVacancy?.title || app.vacancyTitle,
          department: app.department,
          salaryNet: offerSalary,
          workFormatLabel: "Удаленная работа (полный день 5/2)",
          startDate: offerStartDate,
        },
      }),
    onSuccess: async () => {
      setOfferModalApp(null);
      publishLocal("offer_created", {});
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify("Цифровой оффер сформирован и отправлен в кабинет кандидата!", "success");
    },
    onError: (err) => {
      notify(err instanceof Error ? err.message : "Ошибка создания оффера", "error");
    },
  });

  const allTransitions = useMemo(
    () =>
      filteredApps
        .flatMap((a) =>
          a.transitions.map((t) => ({ ...t, candidateName: a.candidateName }))
        )
        .sort((a, b) => b.occurredAt.localeCompare(a.occurredAt)),
    [filteredApps]
  );

  return (
    <div className="space-y-5">
      {/* Top Vacancy Pipeline Header (Fig 4.18) */}
      <div className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
          <Link
            href="/recruiter/vacancies"
            className="inline-flex items-center gap-1.5 font-semibold text-slate-500 hover:text-brand-600"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            К списку вакансий / Воронка найма
          </Link>

          <div className="flex flex-wrap items-center gap-2">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 font-bold text-emerald-700 dark:text-emerald-300">
              <span className="h-2 w-2 rounded-full bg-emerald-500" />
              ОПУБЛИКОВАНА
            </span>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 dark:bg-slate-800 px-3 py-1 font-medium text-slate-600 dark:text-slate-300">
              <Clock className="h-3.5 w-3.5 text-slate-400" />
              Плановый срок закрытия:{" "}
              <strong className="text-slate-900 dark:text-white">
                {currentVacancy?.targetDaysToFill ?? 26} дней
              </strong>{" "}
              (в работе {currentVacancy?.daysInWork ?? 11} дней)
            </span>
          </div>
        </div>

        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="text-xl font-extrabold text-slate-900 dark:text-white">
              Вакансия:{" "}
              {currentVacancy?.title ||
                "Старший разработчик программного обеспечения"}
            </h1>
            <span className="rounded-lg bg-brand-50 dark:bg-brand-950 px-2.5 py-1 text-xs font-semibold text-brand-700 dark:text-brand-300">
              {currentVacancy?.department || "Отдел платформы"}
            </span>
          </div>

          <div className="flex flex-wrap items-center gap-3 text-xs text-slate-500">
            {currentVacancy && (
              <span>
                Бюджет: {formatCompensation(currentVacancy.compensation).primary} •{" "}
                {currentVacancy.location}
              </span>
            )}
            <select
              value={selectedVacancyId}
              onChange={(e) => setSelectedVacancyId(e.target.value)}
              className="rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-1.5 text-xs font-semibold text-slate-700 dark:text-slate-200"
            >
              {vacancies.map((v) => (
                <option key={v.vacancyId} value={v.vacancyId}>
                  {v.title}
                </option>
              ))}
            </select>
          </div>
        </div>

        {/* View Tabs */}
        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 dark:border-slate-800 pt-3">
          <div className="flex items-center gap-5 text-xs font-bold">
            <button
              type="button"
              onClick={() => setActiveTab("board")}
              className={cn(
                "pb-2 border-b-2 transition flex items-center gap-2",
                activeTab === "board"
                  ? "border-brand-600 text-brand-600"
                  : "border-transparent text-slate-500 hover:text-slate-800"
              )}
            >
              Доска этапов
              <span className="rounded-full bg-brand-50 dark:bg-brand-950 px-2 py-0.5 text-[11px] text-brand-700 dark:text-brand-300">
                {filteredApps.length} кандидатов
              </span>
            </button>
            <button
              type="button"
              onClick={() => setActiveTab("list")}
              className={cn(
                "pb-2 border-b-2 transition",
                activeTab === "list"
                  ? "border-brand-600 text-brand-600"
                  : "border-transparent text-slate-500 hover:text-slate-800"
              )}
            >
              Список кандидатов
            </button>
            <button
              type="button"
              onClick={() => setActiveTab("history")}
              className={cn(
                "pb-2 border-b-2 transition",
                activeTab === "history"
                  ? "border-brand-600 text-brand-600"
                  : "border-transparent text-slate-500 hover:text-slate-800"
              )}
            >
              История решений (Аудит FSM)
            </button>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="relative w-56">
              <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
              <input
                type="text"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Поиск по имени или навыку..."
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
              <button
                key={f.id}
                type="button"
                onClick={() => setFilterMode(f.id)}
                className={cn(
                  "rounded-xl px-3 py-1.5 text-xs font-semibold transition",
                  filterMode === f.id
                    ? "bg-brand-100/80 dark:bg-brand-950 text-brand-700 dark:text-brand-300"
                    : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300"
                )}
              >
                {f.label}
              </button>
            ))}

            <Link
              href="/recruiter/talents"
              className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-3.5 py-1.5 text-xs font-semibold text-white"
            >
              <UserPlus className="h-3.5 w-3.5" />
              Добавить кандидата
            </Link>
          </div>
        </div>
      </div>

      {isLoading ? (
        <div className="h-96 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
      ) : activeTab === "history" ? (
        <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-3">
          <h2 className="text-base font-bold">
            Неизменяемый журнал переходов конечного автомата (FSM Audit Trail)
          </h2>
          {allTransitions.map((tr) => (
            <div
              key={tr.id}
              className="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-3.5 text-xs"
            >
              <div>
                <span className="font-bold text-slate-900 dark:text-white">
                  {tr.candidateName}
                </span>
                <span className="mx-2 text-brand-600 font-semibold">
                  {tr.fromStage ? PIPELINE_STAGE_LABELS[tr.fromStage] : "Старт"} →{" "}
                  {PIPELINE_STAGE_LABELS[tr.toStage]}
                </span>
                <p className="mt-0.5 text-slate-500">{tr.reason}</p>
              </div>
              <div className="text-[11px] text-slate-400 shrink-0">
                {tr.actorName}
              </div>
            </div>
          ))}
        </div>
      ) : activeTab === "list" ? (
        <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-card overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/50 text-slate-500">
              <tr>
                <th className="px-4 py-3 font-bold">Кандидат</th>
                <th className="px-4 py-3 font-bold">Этап FSM</th>
                <th className="px-4 py-3 font-bold">Совпадение</th>
                <th className="px-4 py-3 font-bold">Руководитель</th>
                <th className="px-4 py-3 font-bold">Действия</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
              {filteredApps.map((app) => (
                <tr key={app.applicationId}>
                  <td className="px-4 py-3 font-bold">{app.candidateName}</td>
                  <td className="px-4 py-3">
                    <span className="rounded-full bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 font-semibold text-brand-700 dark:text-brand-300">
                      {PIPELINE_STAGE_LABELS[app.currentStage]}
                    </span>
                  </td>
                  <td className="px-4 py-3 font-semibold text-emerald-600">
                    {app.matchScore}%
                  </td>
                  <td className="px-4 py-3">
                    {app.managerApproved ? "Согласован ✓" : "Ожидает"}
                  </td>
                  <td className="px-4 py-3">
                    <button
                      type="button"
                      onClick={() => {
                        selectApplicationForTransition(app);
                        setActiveTab("board");
                      }}
                      className="font-semibold text-brand-600 hover:underline"
                    >
                      Управлять этапом →
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        /* Kanban Columns + Right Stage Transition Panel (Fig 4.18) */
        <div className="grid grid-cols-1 gap-5 xl:grid-cols-12">
          {/* 4 Kanban Columns (8 cols) */}
          <div className="xl:col-span-8 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {KANBAN_COLUMNS.map((col) => {
              const colApps = filteredApps.filter((a) =>
                col.matchStages.includes(a.currentStage)
              );

              return (
                <div
                  key={col.id}
                  onDragOver={(e) => e.preventDefault()}
                  onDrop={(e) => {
                    e.preventDefault();
                    const droppedAppId = e.dataTransfer.getData("text/plain");
                    const found = filteredApps.find(
                      (a) => a.applicationId === droppedAppId
                    );
                    if (!found) return;
                    if (canTransitionStage(found.currentStage, col.targetStage)) {
                      selectApplicationForTransition(found, col.targetStage);
                      notify(
                        `Выбран маршрут «${PIPELINE_STAGE_LABELS[found.currentStage]} → ${PIPELINE_STAGE_LABELS[col.targetStage]}». Подтвердите причину справа.`,
                        "info"
                      );
                    } else {
                      notify(
                        `Прямой переход из «${PIPELINE_STAGE_LABELS[found.currentStage]}» в «${PIPELINE_STAGE_LABELS[col.targetStage]}» запрещён правилами FSM.`,
                        "error"
                      );
                    }
                  }}
                  className="flex flex-col rounded-2xl bg-slate-100/80 dark:bg-slate-900/70 border border-slate-200/70 dark:border-slate-800 p-3 min-h-[540px]"
                >
                  <div className="flex items-center justify-between px-1 pb-3">
                    <span className="text-xs font-extrabold text-slate-800 dark:text-slate-100">
                      {col.title}
                    </span>
                    <span className="flex h-5 min-w-[20px] items-center justify-center rounded-full bg-brand-100 dark:bg-brand-950 px-1.5 text-[11px] font-bold text-brand-700 dark:text-brand-300">
                      {colApps.length}
                    </span>
                  </div>

                  <div className="space-y-3 flex-1">
                    {colApps.map((app) => {
                      const isSelected =
                        selectedApp?.applicationId === app.applicationId;
                      const isHired = app.currentStage === "HIRED";
                      const appInterviews = (data?.interviews ?? []).filter(
                        (iv) => iv.applicationId === app.applicationId
                      );
                      const offerEligible = checkOfferEligibility(
                        app.currentStage,
                        appInterviews
                      ).eligible;

                      return (
                        <div
                          key={app.applicationId}
                          draggable={!isHired}
                          onDragStart={(e) =>
                            e.dataTransfer.setData(
                              "text/plain",
                              app.applicationId
                            )
                          }
                          onClick={() => selectApplicationForTransition(app)}
                          className={cn(
                            "cursor-pointer rounded-2xl border p-3.5 transition space-y-2.5",
                            isHired
                              ? "border-emerald-300 bg-emerald-50/90 dark:border-emerald-800 dark:bg-emerald-950/40"
                              : isSelected
                                ? "border-2 border-brand-600 bg-white dark:bg-slate-900 shadow-md"
                                : "border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-brand-300"
                          )}
                        >
                          <div className="flex items-start justify-between gap-2">
                            <div className="flex items-center gap-2 min-w-0">
                              <div
                                className={cn(
                                  "flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-[11px] font-bold text-white",
                                  isHired ? "bg-emeraldAction" : "bg-brand-600"
                                )}
                              >
                                {app.candidateInitials}
                              </div>
                              <div className="min-w-0">
                                <div className="truncate text-xs font-extrabold text-slate-900 dark:text-white">
                                  {app.candidateName}
                                </div>
                                {isSelected && !isHired && (
                                  <div className="text-[10px] font-bold text-brand-600">
                                    В фокусе действия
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
                              <span
                                key={sk}
                                className="rounded-md bg-brand-50 dark:bg-brand-950 px-2 py-0.5 text-[10px] font-semibold text-brand-700 dark:text-brand-300"
                              >
                                {sk}
                              </span>
                            ))}
                          </div>

                          {app.waitingHours > 0 &&
                            app.currentStage === "APPLIED" && (
                              <div className="inline-flex items-center gap-1 rounded-lg bg-amber-50 dark:bg-amber-950/70 px-2 py-1 text-[10px] font-bold text-amber-700 dark:text-amber-300">
                                <Clock className="h-3 w-3" />
                                Ожидает ответа: {app.waitingHours} ч
                              </div>
                            )}

                          {app.managerApproved && !isHired && (
                            <div className="flex items-center gap-1 rounded-lg bg-emerald-50 dark:bg-emerald-950/70 px-2.5 py-1 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
                              <CheckCircle2 className="h-3 w-3 shrink-0" />
                              Согласован руководителем ✓
                            </div>
                          )}

                          {app.interviewScore && (
                            <div className="inline-flex items-center gap-1 rounded-lg bg-brand-50 dark:bg-brand-950 px-2 py-1 text-[10px] font-bold text-brand-700 dark:text-brand-300">
                              <Star className="h-3 w-3" />
                              Оценка: {app.interviewScore} из 5.0
                            </div>
                          )}

                          {app.nextInterviewLabel && (
                            <Link
                              href={`/interview/${app.interviewId || "iv-sokolov-go"}`}
                              onClick={(e) => e.stopPropagation()}
                              className="flex items-center gap-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1.5 text-[10px] font-semibold text-slate-700 dark:text-slate-200 hover:text-brand-600"
                            >
                              <Calendar className="h-3 w-3 text-brand-600" />
                              {app.nextInterviewLabel}
                            </Link>
                          )}

                          {offerEligible && (
                            <button
                              type="button"
                              onClick={(e) => {
                                e.stopPropagation();
                                setOfferModalApp(app);
                              }}
                              className="w-full rounded-lg bg-emeraldAction hover:bg-emeraldAction-hover py-1.5 text-[11px] font-bold text-white transition"
                            >
                              Сформировать оффер
                            </button>
                          )}

                          {isHired && (
                            <div className="space-y-1.5 pt-1">
                              <span className="inline-flex items-center gap-1 rounded-lg bg-emeraldAction px-2.5 py-1 text-[10px] font-bold text-white">
                                <Check className="h-3 w-3" />
                                Принят в штат
                              </span>
                              <div className="text-[11px] font-semibold text-emerald-900 dark:text-emerald-200">
                                Компенсация: 420 000 ₽ на руки
                              </div>
                              {app.hrisDocumentNumber && (
                                <div className="text-[10px] text-emerald-700 dark:text-emerald-300">
                                  1С:ЗУП {app.hrisDocumentNumber}
                                </div>
                              )}
                            </div>
                          )}

                          {!isHired && (
                            <div className="flex items-center justify-between border-t border-slate-100 dark:border-slate-800 pt-2 text-[10px] text-slate-400">
                              <span>{app.matchScore}% совпадение</span>
                              <span className="font-semibold text-brand-600">
                                Выбрать →
                              </span>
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
              <div className="sticky top-20 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card space-y-4">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2 text-sm font-extrabold text-slate-900 dark:text-white">
                    <ArrowLeftRight className="h-4 w-4 text-brand-600" />
                    Перевод кандидата
                  </div>
                  <Link
                    href={`/interview/${selectedApp.interviewId || "iv-sokolov-go"}`}
                    className="inline-flex items-center gap-1 text-xs font-semibold text-brand-600 hover:underline"
                  >
                    <Video className="h-3.5 w-3.5" />
                    В комнату
                  </Link>
                </div>

                {/* Candidate Header Card */}
                <div className="flex items-center gap-3 rounded-xl bg-brand-50/60 dark:bg-brand-950/40 p-3.5">
                  <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-brand-600 text-sm font-bold text-white">
                    {selectedApp.candidateInitials}
                  </div>
                  <div className="min-w-0">
                    <div className="truncate text-sm font-bold text-slate-900 dark:text-white">
                      {selectedApp.candidateName}
                    </div>
                    <div className="truncate text-xs text-slate-500">
                      {selectedApp.candidateHeadline}
                    </div>
                    <span className="mt-1 inline-block rounded-md bg-brand-100 dark:bg-brand-900 px-2 py-0.5 text-[10px] font-bold text-brand-700 dark:text-brand-200">
                      ✦ {selectedApp.matchScore}% совпадение требований
                    </span>
                  </div>
                </div>

                {/* Route Transition Box */}
                <div className="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5">
                  <div className="text-[10px] font-bold uppercase tracking-wider text-slate-400 mb-2">
                    Маршрут перехода (FSM):
                  </div>
                  <div className="flex items-center justify-between gap-2">
                    <span className="rounded-xl bg-slate-200/70 dark:bg-slate-700 px-3 py-2 text-xs font-bold text-slate-700 dark:text-slate-200 text-center flex-1">
                      {PIPELINE_STAGE_LABELS[selectedApp.currentStage]}
                    </span>
                    <ArrowRight className="h-4 w-4 text-brand-600 shrink-0" />
                    {allowedNext.length > 0 ? (
                      <select
                        value={
                          allowedNext.includes(targetStage)
                            ? targetStage
                            : allowedNext[0]
                        }
                        onChange={(e) =>
                          setTargetStage(e.target.value as PipelineStage)
                        }
                        className="rounded-xl bg-brand-600 px-3 py-2 text-xs font-bold text-white flex-1 focus:outline-none"
                      >
                        {allowedNext.map((st) => (
                          <option
                            key={st}
                            value={st}
                            className="bg-white text-slate-900"
                          >
                            {PIPELINE_STAGE_LABELS[st]}
                          </option>
                        ))}
                      </select>
                    ) : (
                      <span className="rounded-xl bg-emeraldAction px-3 py-2 text-xs font-bold text-white flex-1 text-center">
                        Терминальный этап
                      </span>
                    )}
                  </div>
                </div>

                {allowedNext.length > 0 && (
                  <>
                    <div>
                      <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
                        Причина перевода *
                      </label>
                      <select
                        value={reason}
                        onChange={(e) => setReason(e.target.value)}
                        className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-xs font-medium"
                      >
                        <option value="Успешный отбор и согласование руководителем">
                          Успешный отбор и согласование руководителем
                        </option>
                        <option value="Высокий балл предварительного тестирования">
                          Высокий балл предварительного тестирования
                        </option>
                        <option value="Положительный протокол технического интервью">
                          Положительный протокол технического интервью
                        </option>
                        <option value="Мотивированный отказ по итогам рассмотрения">
                          Мотивированный отказ по итогам рассмотрения
                        </option>
                      </select>
                    </div>

                    {targetStage === "REJECTED" && (
                      <div>
                        <label className="block text-xs font-bold text-rose-600 mb-1.5">
                          Код причины отказа (RejectCode)
                        </label>
                        <select
                          value={rejectCode}
                          onChange={(e) =>
                            setRejectCode(e.target.value as RejectCode)
                          }
                          className="w-full rounded-xl border border-rose-300 bg-rose-50/50 dark:bg-rose-950/30 px-3 py-2 text-xs font-medium"
                        >
                          {Object.entries(REJECT_CODE_LABELS).map(([k, lbl]) => (
                            <option key={k} value={k}>
                              {lbl}
                            </option>
                          ))}
                        </select>
                      </div>
                    )}

                    {targetStage === "INTERVIEW" && (
                      <>
                        <div>
                          <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
                            Дата и время встречи
                          </label>
                          <input
                            type="text"
                            value={interviewDate}
                            onChange={(e) => setInterviewDate(e.target.value)}
                            className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-xs font-medium"
                          />
                        </div>

                        <div>
                          <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
                            Формат собеседования
                          </label>
                          <div className="grid grid-cols-2 gap-2">
                            <button
                              type="button"
                              onClick={() => setMeetingFormat("ONLINE_LIVEKIT")}
                              className={cn(
                                "rounded-xl border py-2 px-3 text-xs font-semibold text-left",
                                meetingFormat === "ONLINE_LIVEKIT"
                                  ? "border-brand-500 bg-brand-50/60 dark:bg-brand-950 text-brand-700 dark:text-brand-300"
                                  : "border-slate-200 dark:border-slate-700"
                              )}
                            >
                              ● Онлайн (LiveKit)
                            </button>
                            <button
                              type="button"
                              onClick={() => setMeetingFormat("ONSITE")}
                              className={cn(
                                "rounded-xl border py-2 px-3 text-xs font-semibold text-left",
                                meetingFormat === "ONSITE"
                                  ? "border-brand-500 bg-brand-50/60 dark:bg-brand-950 text-brand-700 dark:text-brand-300"
                                  : "border-slate-200 dark:border-slate-700"
                              )}
                            >
                              ○ Очно в офисе
                            </button>
                          </div>
                        </div>

                        <div>
                          <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
                            Интервьюеры
                          </label>
                          <div className="flex flex-wrap gap-1.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-2.5">
                            <span className="rounded-lg bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 px-2.5 py-1 text-[11px] font-semibold">
                              Елена Романова (Рекрутер)
                            </span>
                            <span className="rounded-lg bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 px-2.5 py-1 text-[11px] font-semibold">
                              А. Волков (Tech Lead)
                            </span>
                          </div>
                        </div>
                      </>
                    )}

                    <div>
                      <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
                        Комментарий для команды
                      </label>
                      <textarea
                        rows={2}
                        value={comment}
                        onChange={(e) => setComment(e.target.value)}
                        className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-2.5 text-xs"
                      />
                    </div>

                    <div className="space-y-2 text-xs text-slate-600 dark:text-slate-300">
                      <label className="flex items-center gap-2 cursor-pointer">
                        <input
                          type="checkbox"
                          checked={notifyCandidate}
                          onChange={(e) => setNotifyCandidate(e.target.checked)}
                          className="h-4 w-4 rounded text-brand-600"
                        />
                        Уведомить соискателя по Email и SMS
                      </label>
                      <label className="flex items-center gap-2 cursor-pointer">
                        <input
                          type="checkbox"
                          checked={sendCalendar}
                          onChange={(e) => setSendCalendar(e.target.checked)}
                          className="h-4 w-4 rounded text-brand-600"
                        />
                        Отправить приглашение в календарь руководителю
                      </label>
                    </div>

                    <button
                      type="button"
                      onClick={() => transitionMutation.mutate()}
                      disabled={transitionMutation.isPending}
                      className="flex w-full items-center justify-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 py-3 text-xs font-bold text-white shadow-sm transition"
                    >
                      <Check className="h-4 w-4" />
                      {transitionMutation.isPending
                        ? "Фиксация перехода FSM..."
                        : "Подтвердить перевод этапа"}
                    </button>
                  </>
                )}
              </div>
            )}
          </aside>
        </div>
      )}

      {/* Offer Creation Modal (OfferEligibilityPolicy checked) */}
      {offerModalApp && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 backdrop-blur-sm p-4">
          <div className="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-6 shadow-elevated space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold">
                Формирование цифрового оффера • {offerModalApp.candidateName}
              </h3>
              <button
                type="button"
                onClick={() => setOfferModalApp(null)}
                className="text-slate-400 hover:text-slate-600"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <p className="text-xs text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-950 p-3 rounded-xl">
              ✓ Политика допуска OfferEligibilityPolicy соблюдена: интервью завершено с оценкой {offerModalApp.interviewScore}/5.0.
            </p>
            <div>
              <label className="block text-xs font-semibold mb-1">
                Оклад на руки (₽ в месяц)
              </label>
              <input
                type="number"
                step={10000}
                value={offerSalary}
                onChange={(e) => setOfferSalary(Number(e.target.value))}
                className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-sm font-bold"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold mb-1">
                Плановая дата выхода
              </label>
              <input
                type="text"
                value={offerStartDate}
                onChange={(e) => setOfferStartDate(e.target.value)}
                className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
              />
            </div>
            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setOfferModalApp(null)}
                className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-semibold"
              >
                Отмена
              </button>
              <button
                type="button"
                onClick={() => createOfferMutation.mutate(offerModalApp)}
                disabled={createOfferMutation.isPending}
                className="rounded-xl bg-emeraldAction hover:bg-emeraldAction-hover px-4 py-2 text-xs font-bold text-white"
              >
                Отправить оффер кандидату
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
