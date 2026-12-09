"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, Clock, Code2, Play } from "lucide-react";
import type { CandidateAssessmentAssignment } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function CandidateAssessmentsPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [activeSessionId, setActiveSessionId] = useState<string | null>(null);
  const [answers, setAnswers] = useState<Record<string, number>>({});

  const { data } = useQuery<{ assessments: CandidateAssessmentAssignment[] }>({
    queryKey: ["bff", "assessments"],
    queryFn: () => bffFetch("/api/bff/assessments"),
  });

  const submitMutation = useMutation({
    mutationFn: (sessionId: string) =>
      bffFetch<{ assessment: CandidateAssessmentAssignment }>(
        "/api/bff/assessments",
        {
          method: "POST",
          json: { sessionId, answers },
        }
      ),
    onSuccess: async (res) => {
      await qc.invalidateQueries({ queryKey: ["bff", "assessments"] });
      setActiveSessionId(null);
      notify(
        `Тестирование завершено! Итоговый балл: ${res.assessment.finalScore}/100`,
        "success"
      );
    },
  });

  const assessments = data?.assessments ?? [];
  const activeQuiz = assessments.find((a) => a.sessionId === activeSessionId);

  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
            Назначенные тесты и практические задания
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Автоматическое оценивание компетенций (Assessment Service) и синхронные сессии Live Coding.
          </p>
        </div>
        <Link
          href="/interview/iv-sokolov-go"
          className="inline-flex items-center gap-2 rounded-xl bg-brand-600 px-4 py-2.5 text-xs font-semibold text-white shadow-sm"
        >
          <Code2 className="h-4 w-4" />
          Открыть среду Live Coding (Go 1.23)
        </Link>
      </div>

      {activeQuiz ? (
        <div className="rounded-2xl border border-brand-300 dark:border-brand-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-5">
          <div className="flex items-center justify-between">
            <div>
              <span className="text-xs font-bold text-brand-600">
                {activeQuiz.companyName} • Лимит {activeQuiz.timeLimitMinutes} мин
              </span>
              <h2 className="text-lg font-bold">{activeQuiz.title}</h2>
            </div>
            <button
              type="button"
              onClick={() => setActiveSessionId(null)}
              className="text-xs font-semibold text-slate-500 hover:underline"
            >
              Свернуть
            </button>
          </div>

          <div className="space-y-5">
            {activeQuiz.questions.map((q, qIdx) => (
              <div
                key={q.id}
                className="rounded-xl border border-slate-200 dark:border-slate-800 p-4 space-y-2.5"
              >
                <div className="text-sm font-bold">
                  {qIdx + 1}. {q.prompt}
                </div>
                <div className="space-y-1.5">
                  {q.options.map((opt, optIdx) => (
                    <label
                      key={optIdx}
                      className={cn(
                        "flex items-center gap-2.5 rounded-lg border p-2.5 text-xs cursor-pointer transition",
                        answers[q.id] === optIdx
                          ? "border-brand-500 bg-brand-50/70 dark:bg-brand-950/50 font-semibold"
                          : "border-slate-200 dark:border-slate-800"
                      )}
                    >
                      <input
                        type="radio"
                        name={q.id}
                        checked={answers[q.id] === optIdx}
                        onChange={() =>
                          setAnswers((prev) => ({ ...prev, [q.id]: optIdx }))
                        }
                        className="text-brand-600"
                      />
                      <span>{opt}</span>
                    </label>
                  ))}
                </div>
              </div>
            ))}
          </div>

          <button
            type="button"
            onClick={() => submitMutation.mutate(activeQuiz.sessionId)}
            disabled={submitMutation.isPending}
            className="rounded-xl bg-emeraldAction hover:bg-emeraldAction-hover px-6 py-3 text-xs font-bold text-white"
          >
            Отправить ответы на автопроверку
          </button>
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
          {assessments.map((item) => (
            <div
              key={item.sessionId}
              className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card flex flex-col justify-between"
            >
              <div>
                <div className="flex items-center justify-between gap-2">
                  <span className="rounded-md bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 text-[11px] font-semibold text-brand-700 dark:text-brand-300">
                    {item.type}
                  </span>
                  {item.status === "EVALUATED" ? (
                    <span className="inline-flex items-center gap-1 text-xs font-bold text-emerald-600">
                      <CheckCircle2 className="h-4 w-4" />
                      Проверено: {item.finalScore}/100
                    </span>
                  ) : (
                    <span className="inline-flex items-center gap-1 text-xs font-semibold text-amber-600">
                      <Clock className="h-3.5 w-3.5" />
                      {item.timeLimitMinutes} мин (проходной {item.passingScore})
                    </span>
                  )}
                </div>
                <h2 className="mt-3 text-base font-bold text-slate-900 dark:text-white">
                  {item.title}
                </h2>
                <p className="mt-1 text-xs text-slate-500">
                  {item.companyName} • {item.vacancyTitle}
                </p>
              </div>

              <div className="mt-5">
                <button
                  type="button"
                  onClick={() => setActiveSessionId(item.sessionId)}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2 text-xs font-semibold text-white"
                >
                  <Play className="h-3.5 w-3.5" />
                  {item.status === "EVALUATED"
                    ? "Пройти повторно / посмотреть вопросы"
                    : "Начать выполнение теста"}
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
