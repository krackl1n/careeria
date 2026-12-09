"use client";

import React, { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Briefcase,
  Check,
  CheckCircle2,
  ClipboardList,
  Code2,
  FileText,
  Kanban,
  Maximize2,
  MessageSquare,
  Mic,
  MicOff,
  MonitorUp,
  PhoneOff,
  Play,
  Send,
  Settings,
  Video,
  VideoOff,
  XCircle,
} from "lucide-react";
import { calculateAssessmentScore } from "@/domain/policies";
import type {
  CandidateProfile,
  InterviewCriterionScore,
  InterviewSession,
} from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { useLocalMediaPreview, useRealtimeChannel } from "@/lib/realtime";
import { cn } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function UnifiedInterviewRoomPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const videoElRef = useRef<HTMLVideoElement | null>(null);

  const [leftTab, setLeftTab] = useState<"task" | "code" | "resume">("code");
  const [rightTab, setRightTab] = useState<"checklist" | "chat">("checklist");
  const [codeDraft, setCodeDraft] = useState("");
  const [language, setLanguage] = useState<InterviewSession["language"]>("go");
  const [criteria, setCriteria] = useState<InterviewCriterionScore[]>([]);
  const [summaryNote, setSummaryNote] = useState(
    "Уверенно решил задачу и ответил на вопросы."
  );
  const [consoleOutput, setConsoleOutput] = useState<string | null>(null);
  const [secondsElapsed, setSecondsElapsed] = useState(28 * 60 + 14);
  const [expandedVideo, setExpandedVideo] = useState(false);
  const [roomChat, setRoomChat] = useState([
    {
      id: "rc-1",
      author: "Алексей Волков",
      text: "Дмитрий, открыл условие задачи в редакторе слева. Можете начинать решение.",
      time: "15:02",
    },
    {
      id: "rc-2",
      author: "Дмитрий Соколов",
      text: "Отлично, использую буферизованный канал как семафор и sync.WaitGroup.",
      time: "15:04",
    },
  ]);
  const [chatInput, setChatInput] = useState("");

  const media = useLocalMediaPreview();

  const queryKey = ["bff", "interview", params.id];
  const { data, isLoading } = useQuery<{
    interview: InterviewSession;
    candidate: CandidateProfile;
  }>({
    queryKey,
    queryFn: () => bffFetch(`/api/bff/interviews/${params.id}`),
  });

  useEffect(() => {
    if (data?.interview) {
      setCodeDraft(data.interview.code);
      setLanguage(data.interview.language);
      setCriteria(data.interview.checklistCriteria);
      if (data.interview.feedback?.summaryNote) {
        setSummaryNote(data.interview.feedback.summaryNote);
      }
    }
  }, [data?.interview]);

  // Live meeting timer
  useEffect(() => {
    const timer = window.setInterval(() => {
      setSecondsElapsed((s) => s + 1);
    }, 1000);
    return () => window.clearInterval(timer);
  }, []);

  // Attach hardware camera stream if granted
  useEffect(() => {
    if (videoElRef.current && media.stream) {
      videoElRef.current.srcObject = media.stream;
    }
  }, [media.stream]);

  // Real-time collaborative code & chat sync across open tabs / Centrifugo
  const { publishLocal } = useRealtimeChannel<{
    code?: string;
    chatMsg?: { id: string; author: string; text: string; time: string };
  }>(`interview:${params.id}`, (ev) => {
    if (typeof ev.payload.code === "string") {
      setCodeDraft(ev.payload.code);
    }
    if (ev.payload.chatMsg) {
      setRoomChat((prev) => [...prev, ev.payload.chatMsg!]);
    }
  });

  const runTestsMutation = useMutation({
    mutationFn: () =>
      bffFetch<{
        interview: InterviewSession;
        passedCount: number;
        totalCount: number;
        stdout: string;
      }>(`/api/bff/interviews/${params.id}`, {
        method: "POST",
        json: { action: "run_tests", code: codeDraft },
      }),
    onSuccess: async (res) => {
      setConsoleOutput(res.stdout);
      await qc.invalidateQueries({ queryKey });
      notify(
        `Автопроверка в песочнице завершена: пройдено ${res.passedCount} из ${res.totalCount} тестов`,
        res.passedCount === res.totalCount ? "success" : "info"
      );
    },
  });

  const submitProtocolMutation = useMutation({
    mutationFn: () =>
      bffFetch<{ interview: InterviewSession }>(
        `/api/bff/interviews/${params.id}`,
        {
          method: "POST",
          json: {
            action: "submit_protocol",
            criteria,
            summaryNote,
            codeSnapshot: codeDraft,
          },
        }
      ),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey });
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify(
        "Неизменяемый протокол оценки сохранён в карточке кандидата!",
        "success"
      );
    },
    onError: (err) => {
      notify(
        err instanceof Error ? err.message : "Ошибка сохранения протокола",
        "error"
      );
    },
  });

  if (isLoading || !data?.interview) {
    return (
      <div className="h-screen bg-[#101827] flex items-center justify-center text-slate-300 text-sm">
        Инициализация защищённой комнаты LiveKit WebRTC и песочницы Live Coding...
      </div>
    );
  }

  const { interview, candidate } = data;
  const mins = String(Math.floor(secondsElapsed / 60)).padStart(2, "0");
  const secs = String(secondsElapsed % 60).padStart(2, "0");
  const passedTestsCount = interview.testResults.filter((t) => t.passed).length;
  const totalTestsCount = Math.max(1, interview.testResults.length);

  const scoreSummary = calculateAssessmentScore({
    strategy: "WEIGHTED",
    passedTests: passedTestsCount,
    totalTests: totalTestsCount,
    criteria,
    autoWeightPercent: 40,
  });

  const codeLines = codeDraft.split("\n");

  return (
    <div className="flex min-h-screen lg:h-screen lg:overflow-hidden bg-[#101827] text-slate-100">
      {/* Left Narrow Navigation Rail (Fig 4.20) */}
      <aside className="hidden sm:flex w-14 shrink-0 flex-col items-center justify-between border-r border-slate-800 bg-[#151f32] py-3">
        <div className="flex flex-col items-center gap-3">
          <Link
            href="/"
            title="На главную Careeria"
            className="flex h-9 w-9 items-center justify-center rounded-xl bg-brand-600 text-white shadow-sm"
          >
            <Briefcase className="h-4 w-4" />
          </Link>

          <Link
            href="/recruiter/pipeline"
            title="Воронка найма"
            className="rounded-xl p-2.5 text-slate-400 hover:bg-slate-800 hover:text-white"
          >
            <Kanban className="h-4 w-4" />
          </Link>
          <Link
            href="/manager/checklists"
            title="Чек-листы оценки"
            className="rounded-xl p-2.5 text-slate-400 hover:bg-slate-800 hover:text-white"
          >
            <ClipboardList className="h-4 w-4" />
          </Link>
          <button
            type="button"
            onClick={() => setLeftTab("resume")}
            title="Резюме кандидата"
            className="rounded-xl p-2.5 text-slate-400 hover:bg-slate-800 hover:text-white"
          >
            <FileText className="h-4 w-4" />
          </button>
          <div className="rounded-xl bg-brand-600 p-2.5 text-white shadow-sm">
            <Video className="h-4 w-4" />
          </div>
          <button
            type="button"
            onClick={() => setRightTab("chat")}
            title="Чат встречи"
            className="relative rounded-xl p-2.5 text-slate-400 hover:bg-slate-800 hover:text-white"
          >
            <MessageSquare className="h-4 w-4" />
            <span className="absolute right-1.5 top-1.5 h-2 w-2 rounded-full bg-rose-500" />
          </button>
        </div>

        <div className="flex flex-col items-center gap-3">
          <Link
            href="/candidate/settings"
            className="rounded-xl p-2 text-slate-400 hover:text-white"
          >
            <Settings className="h-4 w-4" />
          </Link>
          <div className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-600 text-[11px] font-bold text-white">
            АВ
          </div>
        </div>
      </aside>

      {/* Main Content Wrapper */}
      <div className="flex flex-1 flex-col min-w-0">
        {/* Top White Status Bar (Fig 4.20) */}
        <header className="flex flex-wrap h-auto min-h-[54px] items-center justify-between gap-2 border-b border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-4 py-2 text-slate-800 dark:text-slate-100">
          <div className="flex flex-wrap items-center gap-2 text-xs sm:text-sm">
            <span className="text-slate-400">Вакансия:</span>
            <strong className="font-bold">{interview.vacancyTitle}</strong>
            <span className="text-slate-300">›</span>
            <span className="text-slate-400">Собеседование:</span>
            <strong className="font-bold text-brand-600">
              {interview.candidateName}
            </strong>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 px-3 py-1 text-xs font-bold text-emerald-700 dark:text-emerald-300">
              <span className="h-2 w-2 rounded-full bg-emerald-500 animate-pulse" />
              Встреча на платформе • {mins}:{secs}
            </span>

            <button
              type="button"
              onClick={async () => {
                const ok = await media.requestHardwareDevices();
                notify(
                  ok
                    ? "Локальная камера и микрофон подключены по WebRTC"
                    : "Аппаратная камера недоступна — активен студийный поток симуляции",
                  "info"
                );
              }}
              className="rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-1.5 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800"
            >
              Проверка камеры
            </button>

            <button
              type="button"
              onClick={() => setLeftTab("code")}
              className="hidden md:inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-1.5 text-xs font-semibold text-brand-600"
            >
              <Code2 className="h-3.5 w-3.5" />
              Окно кода открыто
            </button>

            <button
              type="button"
              onClick={() => setLeftTab("resume")}
              className="hidden md:inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-1.5 text-xs font-semibold"
            >
              <FileText className="h-3.5 w-3.5" />
              Резюме кандидата
            </button>
          </div>
        </header>

        {/* Split Workspace: Left Dark IDE + Right Video & Checklist (Fig 4.20) */}
        <div className="flex flex-1 flex-col lg:flex-row min-h-0">
          {/* LEFT AREA: Practical Task / Collaborative Code Editor / Resume */}
          <section
            className={cn(
              "flex flex-col bg-[#101827] text-slate-200 border-r border-slate-800 min-w-0",
              expandedVideo ? "lg:w-5/12" : "lg:w-7/12 xl:w-[63%]"
            )}
          >
            {/* IDE Top Toolbar */}
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 bg-[#152033] px-4 py-2.5">
              <div className="flex items-center gap-1.5">
                {(
                  [
                    { id: "task", label: "Условие задачи" },
                    { id: "code", label: "<> Редактор кода" },
                    { id: "resume", label: "Резюме" },
                  ] as const
                ).map((tab) => (
                  <button
                    key={tab.id}
                    type="button"
                    onClick={() => setLeftTab(tab.id)}
                    className={cn(
                      "rounded-lg px-3 py-1.5 text-xs font-semibold transition",
                      leftTab === tab.id
                        ? "bg-slate-800 text-brand-400 border border-slate-700"
                        : "text-slate-400 hover:text-white"
                    )}
                  >
                    {tab.label}
                  </button>
                ))}
              </div>

              <div className="flex items-center gap-2">
                <select
                  value={language}
                  onChange={(e) => {
                    const nextLang = e.target
                      .value as InterviewSession["language"];
                    setLanguage(nextLang);
                    bffFetch(`/api/bff/interviews/${params.id}`, {
                      method: "PATCH",
                      json: { language: nextLang },
                    });
                  }}
                  className="rounded-lg border border-slate-700 bg-slate-800 px-2.5 py-1.5 text-xs font-semibold text-slate-200 focus:outline-none"
                >
                  <option value="go">Go 1.23</option>
                  <option value="typescript">TypeScript 5</option>
                  <option value="python">Python 3.12</option>
                  <option value="sql">PostgreSQL 16</option>
                </select>

                <button
                  type="button"
                  onClick={() => runTestsMutation.mutate()}
                  disabled={runTestsMutation.isPending}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-emeraldAction hover:bg-emeraldAction-hover px-3.5 py-1.5 text-xs font-bold text-white shadow-sm transition"
                >
                  <Play className="h-3.5 w-3.5 fill-current" />
                  {runTestsMutation.isPending
                    ? "Выполнение..."
                    : "Запустить тесты"}
                </button>
              </div>
            </div>

            {/* Tab Content */}
            {leftTab === "task" ? (
              <div className="flex-1 overflow-y-auto p-6 space-y-4">
                <span className="rounded-md bg-brand-950 border border-brand-800 px-2.5 py-1 text-xs font-bold text-brand-300">
                  LIVE_CODING • Лимит времени: 45 мин
                </span>
                <h2 className="text-lg font-extrabold text-white">
                  {interview.taskTitle}
                </h2>
                <p className="text-sm leading-relaxed text-slate-300">
                  {interview.taskDescription}
                </p>
                <div className="rounded-xl border border-slate-800 bg-slate-900/80 p-4 space-y-2">
                  <div className="text-xs font-bold uppercase tracking-wider text-slate-400">
                    Инженерные ограничения и требования к решению:
                  </div>
                  <ul className="list-disc pl-5 space-y-1.5 text-xs text-slate-300">
                    {interview.taskConstraints.map((c, idx) => (
                      <li key={idx}>{c}</li>
                    ))}
                  </ul>
                </div>
              </div>
            ) : leftTab === "resume" ? (
              <div className="flex-1 overflow-y-auto p-6 space-y-4">
                <div className="flex items-center justify-between">
                  <div>
                    <h2 className="text-lg font-extrabold text-white">
                      {candidate.displayName}
                    </h2>
                    <p className="text-xs text-slate-400">
                      {candidate.headline} • Опыт {candidate.totalExperienceYears} лет
                    </p>
                  </div>
                  <span className="rounded-lg bg-emerald-950 border border-emerald-800 px-3 py-1 text-xs font-bold text-emerald-300">
                    Совпадение 96%
                  </span>
                </div>
                <div className="flex flex-wrap gap-1.5">
                  {candidate.skills.map((s) => (
                    <span
                      key={s.skillKey}
                      className="rounded-md bg-slate-800 px-2.5 py-1 text-xs font-semibold text-brand-300"
                    >
                      {s.displayName}
                    </span>
                  ))}
                </div>
                <div className="space-y-3 pt-2">
                  {candidate.experiences.map((exp) => (
                    <div
                      key={exp.experienceId}
                      className="rounded-xl border border-slate-800 bg-slate-900/70 p-4"
                    >
                      <div className="text-sm font-bold text-white">
                        {exp.title} — {exp.companyName}
                      </div>
                      <p className="mt-1 text-xs text-slate-300 leading-relaxed">
                        {exp.description}
                      </p>
                    </div>
                  ))}
                </div>
              </div>
            ) : (
              /* Collaborative Code Editor */
              <div className="flex flex-1 flex-col min-h-0">
                <div className="flex items-center justify-between border-b border-slate-800/80 px-4 py-1.5 text-xs">
                  <span className="inline-flex items-center gap-2 font-medium text-emerald-400">
                    <span className="h-2 w-2 rounded-full bg-emerald-400 animate-pulse" />
                    {interview.candidateName} редактирует код... (синхронизация &lt; 50 мс)
                  </span>
                  <span className="font-mono text-slate-400">
                    {language === "go"
                      ? "main.go"
                      : language === "typescript"
                        ? "solution.ts"
                        : language === "python"
                          ? "solution.py"
                          : "query.sql"}
                  </span>
                </div>

                <div className="relative flex flex-1 overflow-auto font-mono text-[13px] leading-6 min-h-[300px]">
                  <div
                    aria-hidden="true"
                    className="select-none border-r border-slate-800/70 bg-[#0d1422] px-3.5 py-4 text-right text-slate-600"
                  >
                    {codeLines.map((_, i) => (
                      <div key={i}>{i + 1}</div>
                    ))}
                  </div>
                  <textarea
                    spellCheck={false}
                    value={codeDraft}
                    onChange={(e) => {
                      const next = e.target.value;
                      setCodeDraft(next);
                      publishLocal("code_sync", { code: next });
                    }}
                    onBlur={() => {
                      bffFetch(`/api/bff/interviews/${params.id}`, {
                        method: "PATCH",
                        json: { code: codeDraft },
                      });
                    }}
                    onKeyDown={(e) => {
                      if (e.key === "Tab") {
                        e.preventDefault();
                        const start = e.currentTarget.selectionStart;
                        const end = e.currentTarget.selectionEnd;
                        const updated =
                          codeDraft.substring(0, start) +
                          "\t" +
                          codeDraft.substring(end);
                        setCodeDraft(updated);
                      }
                    }}
                    className="flex-1 resize-none bg-transparent p-4 text-slate-100 focus:outline-none"
                  />
                </div>

                <div className="flex items-center justify-between border-t border-slate-800 px-4 py-1.5 text-[11px] text-slate-400">
                  <span>Пробелы: 4 • UTF-8 • LF</span>
                  <span className="text-emerald-400 font-medium">
                    Консоль вывода: Готова к выполнению
                  </span>
                </div>
              </div>
            )}

            {/* Bottom Automated Test Results Dock (Fig 4.20) */}
            <div className="border-t border-slate-800 bg-[#141f33] px-4 py-3 space-y-2">
              <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                <span className="inline-flex items-center gap-1.5 font-bold text-emerald-400">
                  <CheckCircle2 className="h-4 w-4" />
                  Автопроверка решения: Пройдено {passedTestsCount} из{" "}
                  {totalTestsCount} тестов
                </span>
                <span className="text-[11px] text-slate-400">
                  {passedTestsCount === totalTestsCount
                    ? "Все assertions пройдены"
                    : "Требуется доработка граничных условий"}
                </span>
              </div>

              <div className="flex flex-wrap gap-2">
                {interview.testResults.map((tc) => (
                  <div
                    key={tc.id}
                    title={tc.details}
                    className={cn(
                      "inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-semibold",
                      tc.passed
                        ? "border-emerald-800 bg-emerald-950/70 text-emerald-300"
                        : "border-rose-800 bg-rose-950/70 text-rose-300"
                    )}
                  >
                    {tc.passed ? (
                      <Check className="h-3.5 w-3.5" />
                    ) : (
                      <XCircle className="h-3.5 w-3.5" />
                    )}
                    {tc.name}
                    <span className="text-[10px] opacity-75">
                      ({tc.durationMs} мс)
                    </span>
                  </div>
                ))}
              </div>

              {consoleOutput && (
                <pre className="mt-1 max-h-20 overflow-y-auto rounded-lg bg-slate-950/90 p-2 font-mono text-[11px] text-emerald-300">
                  {consoleOutput}
                </pre>
              )}
            </div>
          </section>

          {/* RIGHT AREA: Dual Video Tiles + Media Controls + Checklist / Chat (Fig 4.20) */}
          <aside
            className={cn(
              "flex flex-col bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 min-w-0",
              expandedVideo ? "lg:w-7/12" : "lg:w-5/12 xl:w-[37%]"
            )}
          >
            {/* Dark Video Dock */}
            <div className="bg-[#111827] p-3.5 space-y-2.5">
              <div className="flex items-center justify-between text-xs text-slate-300">
                <span className="font-bold">
                  Видеосвязь (2) •{" "}
                  <span className="text-emerald-400 font-medium">
                    HD WebRTC (RTT 24 мс)
                  </span>
                </span>
                <button
                  type="button"
                  onClick={() => setExpandedVideo((v) => !v)}
                  className="inline-flex items-center gap-1 text-[11px] text-slate-400 hover:text-white"
                >
                  <Maximize2 className="h-3 w-3" />
                  {expandedVideo ? "Обычный размер" : "Развернуть камеры"}
                </button>
              </div>

              <div className="grid grid-cols-2 gap-2.5">
                {/* Tile 1: Candidate */}
                <div className="relative aspect-[16/11] overflow-hidden rounded-xl border-2 border-emerald-500/80 bg-gradient-to-br from-slate-800 via-slate-700 to-slate-900 flex items-center justify-center">
                  {media.deviceStatus === "granted" && media.camEnabled ? (
                    <video
                      ref={videoElRef}
                      autoPlay
                      playsInline
                      muted
                      className="h-full w-full object-cover"
                    />
                  ) : (
                    <div className="flex flex-col items-center">
                      <div className="flex h-14 w-14 items-center justify-center rounded-full bg-brand-600/90 text-base font-extrabold text-white shadow-md">
                        {interview.candidateInitials}
                      </div>
                    </div>
                  )}

                  <span className="absolute right-2 top-2 rounded-md bg-emerald-600 px-2 py-0.5 text-[10px] font-bold text-white">
                    🎙 Говорит
                  </span>

                  <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/80 to-transparent p-2">
                    <div className="text-xs font-bold text-white leading-tight">
                      {interview.candidateName}
                    </div>
                    <div className="text-[10px] text-slate-300">Соискатель</div>
                  </div>
                </div>

                {/* Tile 2: Hiring Manager */}
                <div className="relative aspect-[16/11] overflow-hidden rounded-xl border border-slate-700 bg-gradient-to-br from-slate-800 via-indigo-950 to-slate-900 flex items-center justify-center">
                  <div className="flex h-14 w-14 items-center justify-center rounded-full bg-slate-700 text-base font-extrabold text-white">
                    АВ
                  </div>

                  {media.screenSharing && (
                    <span className="absolute left-2 top-2 rounded-md bg-brand-600 px-2 py-0.5 text-[10px] font-bold text-white">
                      Экран активен
                    </span>
                  )}

                  <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/80 to-transparent p-2">
                    <div className="text-xs font-bold text-white leading-tight">
                      Алексей Волков
                    </div>
                    <div className="text-[10px] text-slate-300">
                      Руководитель
                    </div>
                  </div>
                </div>
              </div>
            </div>

            {/* Unified Media Control Bar (Fig 4.20) */}
            <div className="flex items-center justify-center gap-2.5 border-b border-slate-200 dark:border-slate-800 py-3 px-4">
              <button
                type="button"
                onClick={media.toggleMic}
                aria-label="Микрофон"
                className={cn(
                  "flex h-9 w-9 items-center justify-center rounded-full border transition",
                  media.micEnabled
                    ? "border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100"
                    : "border-rose-300 bg-rose-50 text-rose-600"
                )}
              >
                {media.micEnabled ? (
                  <Mic className="h-4 w-4" />
                ) : (
                  <MicOff className="h-4 w-4" />
                )}
              </button>

              <button
                type="button"
                onClick={media.toggleCam}
                aria-label="Камера"
                className={cn(
                  "flex h-9 w-9 items-center justify-center rounded-full border transition",
                  media.camEnabled
                    ? "border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100"
                    : "border-rose-300 bg-rose-50 text-rose-600"
                )}
              >
                {media.camEnabled ? (
                  <Video className="h-4 w-4" />
                ) : (
                  <VideoOff className="h-4 w-4" />
                )}
              </button>

              <button
                type="button"
                onClick={() => {
                  media.toggleScreenShare();
                  notify(
                    media.screenSharing
                      ? "Демонстрация экрана остановлена"
                      : "Демонстрация экрана в комнате LiveKit активирована",
                    "info"
                  );
                }}
                aria-label="Демонстрация экрана"
                className={cn(
                  "flex h-9 w-9 items-center justify-center rounded-full border transition",
                  media.screenSharing
                    ? "border-brand-600 bg-brand-600 text-white"
                    : "border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100"
                )}
              >
                <MonitorUp className="h-4 w-4" />
              </button>

              <button
                type="button"
                onClick={() => setRightTab("checklist")}
                aria-label="Чек-лист оценки"
                className={cn(
                  "flex h-9 w-9 items-center justify-center rounded-full transition",
                  rightTab === "checklist"
                    ? "bg-brand-600 text-white shadow-sm"
                    : "border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200"
                )}
              >
                <ClipboardList className="h-4 w-4" />
              </button>

              <button
                type="button"
                onClick={() => setRightTab("chat")}
                aria-label="Чат встречи"
                className={cn(
                  "relative flex h-9 w-9 items-center justify-center rounded-full transition",
                  rightTab === "chat"
                    ? "bg-brand-600 text-white shadow-sm"
                    : "border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200"
                )}
              >
                <MessageSquare className="h-4 w-4" />
                <span className="absolute -right-1 -top-1 flex h-4 w-4 items-center justify-center rounded-full bg-brand-700 text-[10px] font-bold text-white">
                  {roomChat.length}
                </span>
              </button>

              <button
                type="button"
                onClick={() => {
                  media.stopDevices();
                  notify("Видеозвонок завершён. Возврат в рабочее пространство.", "info");
                  router.push("/recruiter/pipeline");
                }}
                className="inline-flex items-center gap-1.5 rounded-full bg-rose-600 hover:bg-rose-700 px-4 py-2 text-xs font-bold text-white shadow-sm transition"
              >
                <PhoneOff className="h-3.5 w-3.5" />
                Завершить
              </button>
            </div>

            {/* Sub-tabs: Чек-лист оценки | Чат встречи */}
            <div className="flex border-b border-slate-200 dark:border-slate-800 px-5 pt-2.5 text-xs font-bold gap-5">
              <button
                type="button"
                onClick={() => setRightTab("checklist")}
                className={cn(
                  "pb-2.5 border-b-2 transition",
                  rightTab === "checklist"
                    ? "border-brand-600 text-brand-600"
                    : "border-transparent text-slate-500"
                )}
              >
                Чек-лист оценки
              </button>
              <button
                type="button"
                onClick={() => setRightTab("chat")}
                className={cn(
                  "pb-2.5 border-b-2 transition",
                  rightTab === "chat"
                    ? "border-brand-600 text-brand-600"
                    : "border-transparent text-slate-500"
                )}
              >
                Чат встречи ({roomChat.length})
              </button>
            </div>

            {rightTab === "checklist" ? (
              <div className="flex flex-1 flex-col justify-between overflow-y-auto p-5 space-y-4">
                <div className="space-y-3">
                  {criteria.map((crit) => (
                    <div
                      key={crit.criterionId}
                      className="flex items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3.5 py-2.5"
                    >
                      <span className="text-xs font-bold text-slate-800 dark:text-slate-100">
                        {crit.title}
                      </span>
                      <div className="flex items-center gap-1">
                        {[1, 2, 3, 4, 5].map((num) => (
                          <button
                            key={num}
                            type="button"
                            disabled={Boolean(interview.feedback?.immutable)}
                            onClick={() =>
                              setCriteria((prev) =>
                                prev.map((c) =>
                                  c.criterionId === crit.criterionId
                                    ? { ...c, score: num }
                                    : c
                                )
                              )
                            }
                            className={cn(
                              "flex h-7 w-7 items-center justify-center rounded-lg text-xs font-bold transition",
                              crit.score === num
                                ? "bg-brand-600 text-white shadow-sm"
                                : "text-slate-500 hover:bg-slate-200 dark:hover:bg-slate-700"
                            )}
                          >
                            {num}
                          </button>
                        ))}
                      </div>
                    </div>
                  ))}

                  {/* Average Score Banner */}
                  <div
                    className={cn(
                      "rounded-xl py-2.5 px-4 text-center text-xs font-extrabold",
                      scoreSummary.recommended
                        ? "bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300"
                        : "bg-amber-50 dark:bg-amber-950 border border-amber-200 text-amber-700"
                    )}
                  >
                    Средний балл: {scoreSummary.averageFivePoint} из 5.0 •{" "}
                    {scoreSummary.recommended
                      ? "Рекомендован"
                      : "Требует обсуждения"}
                  </div>

                  <div>
                    <label className="block text-xs font-semibold text-slate-500 mb-1.5">
                      Заметка интервьюера:
                    </label>
                    <input
                      type="text"
                      disabled={Boolean(interview.feedback?.immutable)}
                      value={summaryNote}
                      onChange={(e) => setSummaryNote(e.target.value)}
                      className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3.5 py-2.5 text-xs font-medium focus:border-brand-600 focus:outline-none"
                    />
                  </div>
                </div>

                {interview.feedback?.immutable ? (
                  <div className="rounded-xl bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 p-3 text-center text-xs font-bold text-emerald-700 dark:text-emerald-300">
                    ✓ Протокол оценки сохранён и зафиксирован в карточке кандидата
                  </div>
                ) : (
                  <button
                    type="button"
                    onClick={() => submitProtocolMutation.mutate()}
                    disabled={submitProtocolMutation.isPending}
                    className="flex w-full items-center justify-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 py-3 text-xs font-bold text-white shadow-sm transition"
                  >
                    <CheckCircle2 className="h-4 w-4" />
                    {submitProtocolMutation.isPending
                      ? "Сохранение..."
                      : "Сохранить протокол оценки"}
                  </button>
                )}
              </div>
            ) : (
              /* Meeting Chat Tab */
              <div className="flex flex-1 flex-col justify-between p-4 min-h-[260px]">
                <div className="space-y-2.5 overflow-y-auto max-h-64">
                  {roomChat.map((m) => (
                    <div
                      key={m.id}
                      className="rounded-xl bg-slate-50 dark:bg-slate-800 p-3 text-xs"
                    >
                      <div className="flex justify-between font-bold text-slate-700 dark:text-slate-200">
                        <span>{m.author}</span>
                        <span className="text-[10px] text-slate-400">
                          {m.time}
                        </span>
                      </div>
                      <p className="mt-1 text-slate-600 dark:text-slate-300">
                        {m.text}
                      </p>
                    </div>
                  ))}
                </div>

                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    if (!chatInput.trim()) return;
                    const msg = {
                      id: `rc-${Date.now()}`,
                      author: "Алексей Волков",
                      text: chatInput.trim(),
                      time: "Сейчас",
                    };
                    setRoomChat((prev) => [...prev, msg]);
                    publishLocal("room_chat", { chatMsg: msg });
                    setChatInput("");
                  }}
                  className="mt-3 flex gap-2"
                >
                  <input
                    value={chatInput}
                    onChange={(e) => setChatInput(e.target.value)}
                    placeholder="Сообщение участникам комнаты..."
                    className="flex-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-xs"
                  />
                  <button
                    type="submit"
                    className="rounded-xl bg-brand-600 px-3.5 py-2 text-xs font-bold text-white"
                  >
                    <Send className="h-3.5 w-3.5" />
                  </button>
                </form>
              </div>
            )}
          </aside>
        </div>
      </div>
    </div>
  );
}
