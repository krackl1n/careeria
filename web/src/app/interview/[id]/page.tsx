"use client";
import { Alert, AlertTitle, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Textarea } from "@/components/ui/textarea";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs";
import { Choice } from "@/components/choice";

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
import { useLocalMediaPreview } from "@/lib/realtime";
import { cn } from "@/lib/utils";
import { getRoleDefaultPath } from "@/lib/utils";
import { useAppUi, useSessionQuery } from "@/components/providers";

import dynamic from "next/dynamic";
const InterviewCall = dynamic(() => import("@/features/interview-call"), {
  ssr: false,
});

export default function UnifiedInterviewRoomPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const { data: session } = useSessionQuery();
  const loadedInterview = useRef<string>(undefined);
  const videoElRef = useRef<HTMLVideoElement | null>(null);

  const [leftTab, setLeftTab] = useState<"task" | "code" | "resume">("code");
  const [rightTab, setRightTab] = useState<"checklist" | "chat">("checklist");
  const [codeDraft, setCodeDraft] = useState("");
  const [language, setLanguage] = useState<InterviewSession["language"]>("go");
  const [criteria, setCriteria] = useState<InterviewCriterionScore[]>([]);
  const [draftNote, setSummaryNote] = useState<string>();
  const [consoleOutput, setConsoleOutput] = useState<string | null>(null);
  const [secondsElapsed, setSecondsElapsed] = useState(0);
  const [expandedVideo, setExpandedVideo] = useState(false);
  useEffect(() => {
    if (!expandedVideo) return;
    const close = (e: KeyboardEvent) => {
      if (e.key === "Escape") setExpandedVideo(false);
    };
    window.addEventListener("keydown", close);
    return () => window.removeEventListener("keydown", close);
  }, [expandedVideo]);
  const [call, setCall] = useState<{ url: string; token: string } | null>(null);
  const revision = useRef(0);
  const [dirty, setDirty] = useState(false);
  const [conflict, setConflict] = useState(false);
  const [chatInput, setChatInput] = useState("");

  const media = useLocalMediaPreview();

  const queryKey = ["bff", "interview", params.id];
  const { data, isLoading } = useQuery<{
    interview: InterviewSession;
    candidate: CandidateProfile;
    videoAvailable: boolean;
  }>({
    queryKey,
    refetchInterval: 2000,
    queryFn: () => bffFetch(`/api/bff/interviews/${params.id}`),
  });

  useEffect(() => {
    if (
      data?.interview &&
      loadedInterview.current !== data.interview.interviewId
    ) {
      loadedInterview.current = data.interview.interviewId;
      revision.current = data.interview.revision ?? 0;
      setCodeDraft(data.interview.code);
      setLanguage(data.interview.language);
      setCriteria(data.interview.checklistCriteria);
    }
  }, [data?.interview]);

  const summaryNote = draftNote ?? data?.interview.feedback?.summaryNote ?? "";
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
  }, [media.stream, media.camEnabled, media.screenSharing]);

  const join = useMutation({
    mutationFn: () =>
      bffFetch<{ url: string; token: string }>(
        `/api/bff/interviews/${params.id}/join`,
        { method: "POST" },
      ),
    onSuccess: (room) => {
      media.stopDevices();
      setCall(room);
    },
    onError: (err) => notify(err.message, "error"),
  });
  const chat = useMutation({
    mutationFn: (text: string) =>
      bffFetch(`/api/bff/interviews/${params.id}`, {
        method: "POST",
        json: { action: "chat", text },
      }),
    onSuccess: () => {
      setChatInput("");
      qc.invalidateQueries({ queryKey });
    },
    onError: (err) => notify(err.message, "error"),
  });
  const roomChat = data?.interview.messages ?? [];
  const save = useMutation({
    mutationFn: (draft: { language: string; code: string }) =>
      bffFetch<{ interview: InterviewSession }>(
        `/api/bff/interviews/${params.id}`,
        { method: "PATCH", json: { ...draft, revision: revision.current } },
      ),
    onSuccess: ({ interview: iv }) => {
      revision.current = iv.revision ?? 0;
      if (codeDraft === iv.code && language === iv.language) setDirty(false);
      qc.invalidateQueries({ queryKey });
    },
    onError: (err) => {
      setConflict(true);
      notify(err.message, "error");
    },
  });
  useEffect(() => {
    const iv = data?.interview;
    if (!iv || dirty || (iv.revision ?? 0) <= revision.current) return;
    revision.current = iv.revision ?? 0;
    setCodeDraft(iv.code);
    setLanguage(iv.language);
    setConsoleOutput(null);
  }, [data?.interview, dirty]);
  const persist = save.mutate;
  useEffect(() => {
    if (!dirty || conflict || save.isPending) return;
    const timer = setTimeout(() => persist({ language, code: codeDraft }), 350);
    return () => clearTimeout(timer);
  }, [dirty, conflict, save.isPending, language, codeDraft, persist]);

  const runTestsMutation = useMutation({
    mutationFn: () =>
      bffFetch<{
        interview: InterviewSession;
        passedCount: number;
        totalCount: number;
        stdout: string;
      }>(`/api/bff/interviews/${params.id}`, {
        method: "POST",
        json: {
          action: "run_tests",
          code: codeDraft,
          revision: revision.current,
        },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async (res) => {
      setConsoleOutput(res.stdout);
      await qc.invalidateQueries({ queryKey });
      notify(
        `Демонстрационная проверка кода · пройдено ${res.passedCount} из ${res.totalCount} тестов`,
        res.passedCount === res.totalCount ? "success" : "info",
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
            revision: revision.current,
            criteria,
            summaryNote,
            codeSnapshot: codeDraft,
          },
        },
      ),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey });
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify(
        "Неизменяемый протокол оценки сохранён в карточке кандидата!",
        "success",
      );
    },
    onError: (err) => {
      notify(
        err instanceof Error ? err.message : "Ошибка сохранения протокола",
        "error",
      );
    },
  });

  if (!isLoading && !data?.interview)
    return (
      <Alert className="mx-auto my-6 max-w-lg">
        <AlertTitle>Не удалось загрузить данные</AlertTitle>
        <AlertDescription>
          Проверьте ссылку или обновите страницу.
        </AlertDescription>
      </Alert>
    );
  if (isLoading || !data?.interview) {
    return (
      <div className="h-screen bg-[#101827] flex items-center justify-center text-slate-300 text-sm">
        Загрузка комнаты собеседования…
      </div>
    );
  }

  const { interview, candidate } = data;
  const reviewer =
    session?.user?.role === "HIRING_MANAGER" ||
    session?.user?.role === "RECRUITER";
  const manual = interview.scoringStrategy === "RUBRIC";
  const frozen = interview.status === "COMPLETED";
  const mins = String(Math.floor(secondsElapsed / 60)).padStart(2, "0");
  const secs = String(secondsElapsed % 60).padStart(2, "0");
  const passedTestsCount = interview.testResults.filter((t) => t.passed).length;
  const totalTestsCount = Math.max(1, interview.testResults.length);

  const scoreSummary = calculateAssessmentScore({
    strategy: interview.scoringStrategy ?? "WEIGHTED",
    passedTests: passedTestsCount,
    totalTests: totalTestsCount,
    criteria,
    autoWeightPercent: interview.autoWeightPercent,
    passingScore: interview.passingScore,
  });

  const codeLines = codeDraft.split("\n");

  return (
    <div className="flex min-h-screen lg:h-screen lg:overflow-hidden bg-[#101827] text-slate-100">
      {/* Left Narrow Navigation Rail (Fig 4.20) */}
      <aside className="hidden sm:flex w-14 shrink-0 flex-col items-center justify-between border-r border-slate-800 bg-[#151f32] py-3">
        <div className="flex flex-col items-center gap-3">
          <Button asChild size="auto">
            <Link
              href="/"
              title="На главную Careeria"
              className="size-9 min-h-9 shrink-0"
            >
              <Briefcase className="h-4 w-4" />
            </Link>
          </Button>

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
          <Button
            variant="plain"
            size="auto"
            type="button"
            onClick={() => setLeftTab("resume")}
            title="Резюме кандидата"
            className="rounded-xl p-2.5 text-slate-400 hover:bg-slate-800 hover:text-white"
          >
            <FileText className="h-4 w-4" />
          </Button>
          <div className="rounded-xl bg-brand-600 p-2.5 text-white shadow-sm">
            <Video className="h-4 w-4" />
          </div>
          <Button
            variant="plain"
            size="auto"
            type="button"
            onClick={() => {
              setExpandedVideo(false);
              setRightTab("chat");
            }}
            title="Чат встречи"
            className="relative rounded-xl p-2.5 text-slate-400 hover:bg-slate-800 hover:text-white"
          >
            <MessageSquare className="h-4 w-4" />
            <span className="absolute right-1.5 top-1.5 h-2 w-2 rounded-full bg-rose-500" />
          </Button>
        </div>

        <div className="flex flex-col items-center gap-3">
          <Link
            aria-label="Настройки"
            href={
              session?.user
                ? {
                    CANDIDATE: "/candidate/settings",
                    HIRING_MANAGER: "/manager/settings",
                    RECRUITER: "/recruiter/settings",
                    COMPANY_ADMIN: "/admin/settings",
                  }[session.user.role]
                : "/login"
            }
            className="rounded-xl p-2 text-slate-400 hover:text-white"
          >
            <Settings className="h-4 w-4" />
          </Link>
          <div className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-600 text-[11px] font-semibold text-white">
            {session?.user?.initials ?? "—"}
          </div>
        </div>
      </aside>

      {/* Main Content Wrapper */}
      <div className="flex flex-1 flex-col min-w-0">
        {/* Top White Status Bar (Fig 4.20) */}
        <header className="flex flex-wrap h-auto min-h-[54px] items-center justify-between gap-2 border-b border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-4 py-2 text-slate-800 dark:text-slate-100">
          <div className="flex flex-wrap items-center gap-2 text-xs sm:text-sm">
            <span className="text-slate-400">Вакансия:</span>
            <strong className="font-semibold">{interview.vacancyTitle}</strong>
            <span className="text-slate-300">›</span>
            <span className="text-slate-400">Собеседование:</span>
            <strong className="font-semibold text-brand-600">
              {interview.candidateName}
            </strong>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <Badge
              variant="outline"
              className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 px-3 py-1 text-xs font-semibold text-emerald-700 dark:text-emerald-300"
            >
              <span className="h-2 w-2 rounded-full bg-emerald-500 animate-pulse" />
              Встреча на платформе • {mins}:{secs}
            </Badge>

            <Button
              variant="plain"
              size="auto"
              type="button"
              onClick={async () => {
                if (call) return;
                const ok = await media.requestHardwareDevices();
                notify(
                  ok
                    ? "Локальная камера и микрофон подключены по WebRTC"
                    : "Камера или микрофон недоступны",
                  "info",
                );
              }}
              className="rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-1.5 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800"
            >
              Проверка камеры
            </Button>

            <Button
              variant="outline"
              size="auto"
              type="button"
              onClick={() => setLeftTab("code")}
              className="hidden md:inline-flex gap-1.5 px-3 py-1.5 text-xs text-brand-600"
            >
              <Code2 className="h-3.5 w-3.5" />
              Окно кода открыто
            </Button>

            <Button
              variant="outline"
              size="auto"
              type="button"
              onClick={() => setLeftTab("resume")}
              className="hidden md:inline-flex gap-1.5 px-3 py-1.5 text-xs"
            >
              <FileText className="h-3.5 w-3.5" />
              Резюме кандидата
            </Button>
          </div>
        </header>

        {/* Split Workspace: Left Dark IDE + Right Video & Checklist (Fig 4.20) */}
        <div className="flex flex-1 flex-col lg:flex-row min-h-0">
          {/* LEFT AREA: Practical Task / Collaborative Code Editor / Resume */}
          <Tabs
            value={leftTab}
            onValueChange={(v) => setLeftTab(v as typeof leftTab)}
            className={cn(
              "flex flex-col bg-[#101827] text-slate-200 border-r border-slate-800 min-w-0",
              "lg:w-7/12 xl:w-[63%]",
            )}
          >
            {/* IDE Top Toolbar */}
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 bg-[#152033] px-4 py-2.5">
              <TabsList
                aria-label="Задание"
                className="h-auto flex-wrap bg-slate-800 text-slate-300"
              >
                {(
                  [
                    ["task", "Условие задачи"],
                    ["code", "Редактор кода"],
                    ["resume", "Резюме"],
                  ] as const
                ).map(([id, title]) => (
                  <TabsTrigger
                    key={id}
                    value={id}
                    className="px-2 text-xs data-[state=active]:bg-slate-700 data-[state=active]:text-white"
                  >
                    {title}
                  </TabsTrigger>
                ))}
              </TabsList>
              <div className="flex items-center gap-2">
                {!frozen && (
                  <Choice
                    label="Язык программирования"
                    value={language}
                    onChange={(nextLang) => {
                      setLanguage(nextLang);
                      setDirty(true);
                      setConsoleOutput(null);
                    }}
                    className="w-36 border-slate-700 bg-slate-800 text-xs text-slate-200"
                    options={
                      [
                        { value: "text", label: "Текст" },
                        { value: "go", label: "Go 1.23" },
                        { value: "typescript", label: "TypeScript 5" },
                        { value: "python", label: "Python 3.12" },
                        { value: "sql", label: "PostgreSQL 16" },
                      ] as const
                    }
                  />
                )}

                {!manual && !frozen && (
                  <Button
                    variant="success"
                    size="auto"
                    type="button"
                    onClick={() => runTestsMutation.mutate()}
                    disabled={dirty || runTestsMutation.isPending}
                    className="gap-1.5 px-3.5 py-1.5 text-xs"
                  >
                    <Play className="h-3.5 w-3.5 fill-current" />
                    {runTestsMutation.isPending
                      ? "Выполнение..."
                      : "Запустить тесты"}
                  </Button>
                )}
              </div>
            </div>

            {/* Tab Content */}
            <TabsContent
              value="task"
              className="mt-0 data-[state=inactive]:hidden flex-1 overflow-y-auto p-6 space-y-4"
            >
              <Badge
                variant="outline"
                className="rounded-md bg-brand-950 border border-brand-800 px-2.5 py-1 text-xs font-semibold text-brand-300"
              >
                LIVE_CODING • Лимит времени: 45 мин
              </Badge>
              <h2 className="text-lg font-semibold text-white">
                {interview.taskTitle}
              </h2>
              <p className="text-sm leading-relaxed text-slate-300">
                {interview.taskDescription}
              </p>
              <div className="rounded-xl border border-slate-800 bg-slate-900/80 p-4 space-y-2">
                <div className="text-xs font-semibold  text-slate-400">
                  Инженерные ограничения и требования к решению:
                </div>
                <ul className="list-disc pl-5 space-y-1.5 text-xs text-slate-300">
                  {interview.taskConstraints.map((c, idx) => (
                    <li key={idx}>{c}</li>
                  ))}
                </ul>
              </div>
            </TabsContent>
            <TabsContent
              value="resume"
              className="mt-0 data-[state=inactive]:hidden flex-1 overflow-y-auto p-6 space-y-4"
            >
              <div className="flex items-center justify-between">
                <div>
                  <h2 className="text-lg font-semibold text-white">
                    {candidate.displayName}
                  </h2>
                  <p className="text-xs text-slate-400">
                    {candidate.headline} • Опыт {candidate.totalExperienceYears}{" "}
                    лет
                  </p>
                </div>
                <Badge
                  variant="outline"
                  className="rounded-lg bg-emerald-950 border border-emerald-800 px-3 py-1 text-xs font-semibold text-emerald-300"
                >
                  Совпадение 96%
                </Badge>
              </div>
              <div className="flex flex-wrap gap-1.5">
                {candidate.skills.map((s) => (
                  <Badge
                    variant="outline"
                    key={s.skillKey}
                    className="rounded-md bg-slate-800 px-2.5 py-1 text-xs font-semibold text-brand-300"
                  >
                    {s.displayName}
                  </Badge>
                ))}
              </div>
              <div className="space-y-3 pt-2">
                {candidate.experiences.map((exp) => (
                  <div
                    key={exp.experienceId}
                    className="rounded-xl border border-slate-800 bg-slate-900/70 p-4"
                  >
                    <div className="text-sm font-semibold text-white">
                      {exp.title} — {exp.companyName}
                    </div>
                    <p className="mt-1 text-xs text-slate-300 leading-relaxed">
                      {exp.description}
                    </p>
                  </div>
                ))}
              </div>
            </TabsContent>
            <TabsContent
              value="code"
              className="mt-0 data-[state=inactive]:hidden flex flex-1 flex-col min-h-0"
            >
              <div className="flex items-center justify-between border-b border-slate-800/80 px-4 py-1.5 text-xs">
                <span className="inline-flex items-center gap-2 font-medium text-emerald-400">
                  <span className="h-2 w-2 rounded-full bg-emerald-400 animate-pulse" />
                  Совместный редактор
                </span>
                <span className="font-mono text-slate-400">
                  {language === "go"
                    ? "main.go"
                    : language === "typescript"
                      ? "solution.ts"
                      : language === "python"
                        ? "solution.py"
                        : language === "text"
                          ? "solution.txt"
                          : "query.sql"}
                </span>
              </div>

              <div className="relative flex flex-1 overflow-auto font-mono text-[13px] leading-6 min-h-[300px] lg:min-h-0">
                <div
                  aria-hidden="true"
                  className="select-none border-r border-slate-800/70 bg-[#0d1422] px-3.5 py-4 text-right text-slate-600"
                >
                  {codeLines.map((_, i) => (
                    <div key={i}>{i + 1}</div>
                  ))}
                </div>
                <Textarea
                  aria-label="Код решения"
                  spellCheck={false}
                  readOnly={frozen}
                  value={codeDraft}
                  onChange={(e) => {
                    const next = e.target.value;
                    setCodeDraft(next);
                    setDirty(true);
                    setConsoleOutput(null);
                  }}
                  onKeyDown={(e) => {
                    if (!frozen && e.key === "Tab" && !e.shiftKey) {
                      e.preventDefault();
                      const start = e.currentTarget.selectionStart;
                      const end = e.currentTarget.selectionEnd;
                      const updated =
                        codeDraft.substring(0, start) +
                        "\t" +
                        codeDraft.substring(end);
                      setCodeDraft(updated);
                      setDirty(true);
                      const input = e.currentTarget;
                      requestAnimationFrame(() =>
                        input.setSelectionRange(start + 1, start + 1),
                      );
                    }
                  }}
                  wrap="off"
                  className="flex-1 resize-none rounded-none border-none bg-transparent p-4 font-mono leading-6 text-slate-100 shadow-none md:text-[13px]"
                />
              </div>

              <div className="flex items-center justify-between border-t border-slate-800 px-4 py-1.5 text-[11px] text-slate-400">
                <span>Пробелы: 4 • UTF-8 • LF</span>
                <span className="text-emerald-400 font-medium">
                  Консоль вывода: Готова к выполнению
                </span>
              </div>
            </TabsContent>

            {conflict && (
              <div
                role="alert"
                className="p-3 text-xs bg-amber-100 text-slate-900"
              >
                Изменения не сохранены. Скопируйте свой вариант перед загрузкой
                общей версии.
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    revision.current = interview.revision ?? 0;
                    setCodeDraft(interview.code);
                    setLanguage(interview.language);
                    setDirty(false);
                    setConflict(false);
                  }}
                >
                  Загрузить общую версию
                </Button>
              </div>
            )}
            {/* Bottom Automated Test Results Dock (Fig 4.20) */}
            {!manual && interview.testResults.length > 0 && (
              <div className="border-t border-slate-800 bg-[#141f33] px-4 py-3 space-y-2">
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <span className="inline-flex items-center gap-1.5 font-semibold text-emerald-400">
                    <CheckCircle2 className="h-4 w-4" />
                    Демопроверка · пройдено {passedTestsCount} из{" "}
                    {totalTestsCount} тестов
                  </span>
                  <span className="text-[11px] text-slate-400">
                    {passedTestsCount === totalTestsCount
                      ? "Все проверки пройдены"
                      : "Есть ошибки"}
                  </span>
                </div>

                <div className="flex flex-wrap gap-2">
                  {interview.testResults.map((tc) => (
                    <div
                      key={tc.id}
                      title={
                        tc.passed ? "Проверка пройдена" : "Проверка не пройдена"
                      }
                      className={cn(
                        "inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-semibold",
                        tc.passed
                          ? "border-emerald-800 bg-emerald-950/70 text-emerald-300"
                          : "border-rose-800 bg-rose-950/70 text-rose-300",
                      )}
                    >
                      {tc.passed ? (
                        <Check className="h-3.5 w-3.5" />
                      ) : (
                        <XCircle className="h-3.5 w-3.5" />
                      )}
                      {tc.name}
                      <span className="text-[10px] opacity-75"></span>
                    </div>
                  ))}
                </div>

                {consoleOutput && (
                  <pre className="mt-1 max-h-20 overflow-y-auto rounded-lg bg-slate-950/90 p-2 font-mono text-[11px] text-emerald-300">
                    {consoleOutput}
                  </pre>
                )}
              </div>
            )}
          </Tabs>

          {/* RIGHT AREA: Dual Video Tiles + Media Controls + Checklist / Chat (Fig 4.20) */}
          <Tabs
            value={reviewer ? rightTab : "chat"}
            onValueChange={(v) => setRightTab(v as typeof rightTab)}
            className={cn(
              "flex flex-col bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 min-w-0",
              "lg:w-5/12 xl:w-[37%]",
            )}
          >
            <div
              className={
                expandedVideo
                  ? "fixed inset-0 z-50 flex flex-col overflow-y-auto bg-background"
                  : "shrink-0"
              }
            >
              {call ? (
                <InterviewCall
                  {...call}
                  expanded={expandedVideo}
                  toggle={() => setExpandedVideo((v) => !v)}
                  leave={() => {
                    setCall(null);
                    setExpandedVideo(false);
                  }}
                />
              ) : (
                <>
                  <div
                    className={cn(
                      "bg-[#111827] p-3 space-y-2",
                      expandedVideo && "flex flex-1 flex-col",
                    )}
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-300">
                      {data.videoAvailable &&
                      !frozen &&
                      interview.format === "ONLINE_LIVEKIT" &&
                      (!interview.confirmation ||
                        interview.confirmation === "CONFIRMED") ? (
                        <Button
                          size="sm"
                          disabled={join.isPending}
                          onClick={() => join.mutate()}
                        >
                          Войти с камерой и микрофоном
                        </Button>
                      ) : (
                        <span>
                          Видеосвязь ·{" "}
                          {media.deviceStatus === "granted"
                            ? "Устройства подключены"
                            : "Локальный просмотр"}
                        </span>
                      )}
                      <Button
                        variant="plain"
                        size="auto"
                        type="button"
                        onClick={() => setExpandedVideo((v) => !v)}
                        className="inline-flex items-center gap-1 text-[11px] text-slate-400 hover:text-white"
                      >
                        <Maximize2 className="h-3 w-3" />
                        {expandedVideo ? "Обычный размер" : "Развернуть камеры"}
                      </Button>
                    </div>

                    {media.displayStream ? (
                      <video
                        aria-label="Предпросмотр демонстрации экрана"
                        className={cn(
                          "w-full object-contain",
                          expandedVideo ? "min-h-0 flex-1" : "max-h-48",
                        )}
                        ref={(el) => {
                          if (el) el.srcObject = media.displayStream;
                        }}
                        autoPlay
                        muted
                        playsInline
                      />
                    ) : (
                      <div
                        className={cn(
                          "grid gap-2",
                          expandedVideo
                            ? "flex-1 grid-cols-1 sm:grid-cols-2 items-center"
                            : "grid-cols-2",
                        )}
                      >
                        {/* Tile 1: Candidate */}
                        <div className="relative w-full aspect-[16/11] overflow-hidden rounded-xl border border-slate-700 bg-slate-800 flex items-center justify-center">
                          {media.deviceStatus === "granted" &&
                          media.camEnabled ? (
                            <video
                              ref={videoElRef}
                              autoPlay
                              playsInline
                              muted
                              className="h-full w-full object-cover"
                            />
                          ) : (
                            <div className="flex flex-col items-center">
                              <Avatar className="flex h-14 w-14 items-center justify-center rounded-full bg-brand-600/90 text-base font-semibold text-white shadow-md">
                                <AvatarFallback className="bg-transparent">
                                  {session?.user?.initials}
                                </AvatarFallback>
                              </Avatar>
                            </div>
                          )}

                          <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/80 to-transparent p-2">
                            <div className="text-xs font-semibold text-white leading-tight">
                              {session?.user?.displayName}
                            </div>
                            <div className="text-[10px] text-slate-300">Вы</div>
                          </div>
                        </div>

                        <div className="aspect-[16/11] rounded-xl bg-slate-800 grid place-items-center text-center text-xs text-slate-300 p-3">
                          {data.videoAvailable
                            ? "Подключитесь к звонку для встречи с участниками"
                            : "Видеосервер не подключён"}
                        </div>
                      </div>
                    )}
                  </div>

                  {/* Unified Media Control Bar (Fig 4.20) */}
                  <div className="flex flex-wrap items-center justify-center gap-2 border-b border-slate-200 dark:border-slate-800 py-3 px-4">
                    <Button
                      variant="plain"
                      size="auto"
                      type="button"
                      onClick={media.toggleMic}
                      aria-label="Микрофон"
                      className={cn(
                        "flex h-9 w-9 items-center justify-center rounded-full border transition",
                        media.micEnabled
                          ? "border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100"
                          : "border-rose-300 bg-rose-50 text-rose-600",
                      )}
                    >
                      {media.micEnabled ? (
                        <Mic className="h-4 w-4" />
                      ) : (
                        <MicOff className="h-4 w-4" />
                      )}
                    </Button>

                    <Button
                      variant="plain"
                      size="auto"
                      type="button"
                      onClick={media.toggleCam}
                      aria-label="Камера"
                      className={cn(
                        "flex h-9 w-9 items-center justify-center rounded-full border transition",
                        media.camEnabled
                          ? "border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100"
                          : "border-rose-300 bg-rose-50 text-rose-600",
                      )}
                    >
                      {media.camEnabled ? (
                        <Video className="h-4 w-4" />
                      ) : (
                        <VideoOff className="h-4 w-4" />
                      )}
                    </Button>

                    <Button
                      variant="plain"
                      size="auto"
                      type="button"
                      onClick={async () => {
                        if (!(await media.toggleScreenShare()))
                          notify(
                            "Не удалось открыть демонстрацию экрана",
                            "error",
                          );
                      }}
                      aria-pressed={media.screenSharing}
                      aria-label="Демонстрация экрана"
                      className={cn(
                        "flex h-9 w-9 items-center justify-center rounded-full border transition",
                        media.screenSharing
                          ? "border-brand-600 bg-brand-600 text-white"
                          : "border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100",
                      )}
                    >
                      <MonitorUp className="h-4 w-4" />
                    </Button>

                    {reviewer && (
                      <Button
                        variant="plain"
                        size="auto"
                        type="button"
                        onClick={() => {
                          setExpandedVideo(false);
                          setRightTab("checklist");
                        }}
                        aria-label="Чек-лист оценки"
                        className={cn(
                          "flex h-9 w-9 items-center justify-center rounded-full transition",
                          rightTab === "checklist"
                            ? "bg-brand-600 text-white shadow-sm"
                            : "border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200",
                        )}
                      >
                        <ClipboardList className="h-4 w-4" />
                      </Button>
                    )}

                    <Button
                      variant="plain"
                      size="auto"
                      type="button"
                      onClick={() => {
                        setExpandedVideo(false);
                        setRightTab("chat");
                      }}
                      aria-label="Чат встречи"
                      className={cn(
                        "relative flex h-9 w-9 items-center justify-center rounded-full transition",
                        rightTab === "chat"
                          ? "bg-brand-600 text-white shadow-sm"
                          : "border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200",
                      )}
                    >
                      <MessageSquare className="h-4 w-4" />
                      <span className="absolute -right-1 -top-1 flex h-4 w-4 items-center justify-center rounded-full bg-brand-700 text-[10px] font-semibold text-white">
                        {roomChat.length}
                      </span>
                    </Button>

                    <Button
                      variant="plain"
                      size="auto"
                      type="button"
                      onClick={() => {
                        media.stopDevices();
                        notify(
                          "Видеозвонок завершён. Возврат в рабочее пространство.",
                          "info",
                        );
                        router.push(
                          session?.user
                            ? getRoleDefaultPath(session.user.role)
                            : "/",
                        );
                      }}
                      className="inline-flex items-center gap-1.5 rounded-full bg-rose-600 hover:bg-rose-700 px-4 py-2 text-xs font-semibold text-white shadow-sm transition"
                    >
                      <PhoneOff className="h-3.5 w-3.5" />
                      Завершить
                    </Button>
                  </div>
                </>
              )}
            </div>
            <TabsList aria-label="Встреча" className="m-2 shrink-0">
              {reviewer && (
                <TabsTrigger value="checklist" className="text-xs">
                  Чек-лист оценки
                </TabsTrigger>
              )}
              <TabsTrigger value="chat" className="text-xs">
                Чат встречи ({roomChat.length})
              </TabsTrigger>
            </TabsList>
            <TabsContent
              value="checklist"
              className="mt-0 data-[state=inactive]:hidden flex flex-1 flex-col justify-between overflow-y-auto p-5 space-y-4"
            >
              <div className="space-y-3">
                {criteria.map((crit) => (
                  <div
                    key={crit.criterionId}
                    className="flex items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3.5 py-2.5"
                  >
                    <span className="text-xs font-semibold text-slate-800 dark:text-slate-100">
                      {crit.title}
                    </span>
                    <div className="flex items-center gap-1">
                      {[1, 2, 3, 4, 5].map((num) => (
                        <Button
                          variant="plain"
                          size="auto"
                          key={num}
                          type="button"
                          disabled={Boolean(interview.feedback?.immutable)}
                          onClick={() =>
                            setCriteria((prev) =>
                              prev.map((c) =>
                                c.criterionId === crit.criterionId
                                  ? { ...c, score: num }
                                  : c,
                              ),
                            )
                          }
                          className={cn(
                            "flex h-7 w-7 items-center justify-center rounded-lg text-xs font-semibold transition",
                            crit.score === num
                              ? "bg-brand-600 text-white shadow-sm"
                              : "text-slate-500 hover:bg-slate-200 dark:hover:bg-slate-700",
                          )}
                        >
                          {num}
                        </Button>
                      ))}
                    </div>
                  </div>
                ))}

                {/* Average Score Banner */}
                <div
                  className={cn(
                    "rounded-xl py-2.5 px-4 text-center text-xs font-semibold",
                    scoreSummary.recommended
                      ? "bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300"
                      : "bg-amber-50 dark:bg-amber-950 border border-amber-200 text-amber-700",
                  )}
                >
                  Средний балл: {scoreSummary.averageFivePoint} из 5.0 •{" "}
                  {scoreSummary.recommended
                    ? "Рекомендован"
                    : "Требует обсуждения"}
                </div>

                <div>
                  <Label
                    htmlFor="field-summaryNote"
                    className="block text-xs font-semibold text-slate-500 mb-1.5"
                  >
                    Заметка интервьюера:
                  </Label>
                  <Input
                    id="field-summaryNote"
                    type="text"
                    disabled={Boolean(interview.feedback?.immutable)}
                    value={summaryNote}
                    onChange={(e) => setSummaryNote(e.target.value)}
                    className="bg-slate-50 dark:bg-slate-800 px-3.5 text-xs font-medium md:text-xs"
                  />
                </div>
              </div>

              {interview.feedback?.immutable ? (
                <div className="rounded-xl bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 p-3 text-center text-xs font-semibold text-emerald-700 dark:text-emerald-300">
                  ✓ Протокол оценки сохранён и зафиксирован в карточке кандидата
                </div>
              ) : (
                <Button
                  size="auto"
                  type="button"
                  onClick={() => submitProtocolMutation.mutate()}
                  disabled={
                    dirty ||
                    submitProtocolMutation.isPending ||
                    !criteria.length ||
                    criteria.some((c) => c.score < 1) ||
                    (interview.confirmation !== undefined &&
                      interview.confirmation !== "CONFIRMED")
                  }
                  className="w-full gap-2 py-3 text-xs"
                >
                  <CheckCircle2 className="h-4 w-4" />
                  {submitProtocolMutation.isPending
                    ? "Сохранение..."
                    : "Сохранить протокол оценки"}
                </Button>
              )}
            </TabsContent>
            <TabsContent
              value="chat"
              className="mt-0 data-[state=inactive]:hidden flex flex-1 flex-col justify-between p-4 min-h-0 overflow-y-auto"
            >
              <div className="space-y-2.5 overflow-y-auto max-h-64">
                {roomChat.map((m) => (
                  <div
                    key={m.id}
                    className="rounded-xl bg-slate-50 dark:bg-slate-800 p-3 text-xs"
                  >
                    <div className="flex justify-between font-semibold text-slate-700 dark:text-slate-200">
                      <span>{m.author}</span>
                      <span className="text-[10px] text-slate-400">
                        {new Date(m.time).toLocaleTimeString("ru-RU")}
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
                  chat.mutate(chatInput);
                }}
                className="mt-3 flex gap-2"
              >
                <Input
                  aria-label="Сообщение участникам комнаты..."
                  disabled={frozen || chat.isPending}
                  value={chatInput}
                  onChange={(e) => setChatInput(e.target.value)}
                  placeholder="Сообщение участникам комнаты..."
                  className="flex-1 bg-slate-50 dark:bg-slate-800 text-xs"
                />
                <Button
                  size="auto"
                  aria-label="Отправить сообщение"
                  type="submit"
                  className="px-3.5 py-2 text-xs"
                >
                  <Send className="h-3.5 w-3.5" />
                </Button>
              </form>
            </TabsContent>
          </Tabs>
        </div>
      </div>
    </div>
  );
}
