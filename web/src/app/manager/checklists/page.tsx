"use client";

import React, { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ClipboardCheck, Code2, Plus, X } from "lucide-react";
import type { EvaluationChecklistTemplate } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { SENIORITY_LABELS } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function ManagerChecklistsPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [modalOpen, setModalOpen] = useState(false);
  const [title, setTitle] = useState("");
  const [taskTitle, setTaskTitle] = useState("");
  const [strategy, setStrategy] = useState<"WEIGHTED" | "STRICT_AUTO" | "RUBRIC">(
    "WEIGHTED"
  );

  const { data } = useQuery<{ checklists: EvaluationChecklistTemplate[] }>({
    queryKey: ["bff", "assessments"],
    queryFn: () => bffFetch("/api/bff/assessments"),
  });

  const createMutation = useMutation({
    mutationFn: () =>
      bffFetch("/api/bff/assessments", {
        method: "POST",
        json: {
          action: "create_checklist",
          title,
          taskTitle,
          scoringStrategy: strategy,
        },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "assessments"] });
      await qc.invalidateQueries({ queryKey: ["bff", "vacancies-meta"] });
      setModalOpen(false);
      setTitle("");
      setTaskTitle("");
      notify("Эталонный чек-лист оценки сохранён и доступен рекрутерам", "success");
    },
  });

  const checklists = data?.checklists ?? [];

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
            Эталонные чек-листы оценки и банк задач Live Coding
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Формирование критериев оценки и стратегий скоринга (ScoringStrategy) до публикации вакансии.
          </p>
        </div>

        <button
          type="button"
          onClick={() => setModalOpen(true)}
          className="inline-flex items-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2.5 text-xs font-bold text-white"
        >
          <Plus className="h-4 w-4" />
          Создать эталонный чек-лист
        </button>
      </div>

      <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
        {checklists.map((chk) => (
          <div
            key={chk.checklistId}
            className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4"
          >
            <div className="flex items-start justify-between gap-2">
              <div className="flex items-center gap-2.5">
                <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-brand-50 dark:bg-brand-950 text-brand-600">
                  <ClipboardCheck className="h-5 w-5" />
                </div>
                <div>
                  <h2 className="text-base font-bold text-slate-900 dark:text-white">
                    {chk.title}
                  </h2>
                  <div className="text-xs text-slate-500">
                    {chk.department} • {SENIORITY_LABELS[chk.seniority]}
                  </div>
                </div>
              </div>
              <span className="rounded-md bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-[11px] font-bold text-emerald-700 dark:text-emerald-300">
                {chk.scoringStrategy}
              </span>
            </div>

            <div className="space-y-2">
              {chk.criteria.map((c) => (
                <div
                  key={c.id}
                  className="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3 text-xs"
                >
                  <div className="font-bold text-slate-800 dark:text-slate-100">
                    {c.title}
                  </div>
                  <div className="text-slate-500 mt-0.5">{c.description}</div>
                </div>
              ))}
            </div>

            <div className="flex items-center justify-between border-t border-slate-100 dark:border-slate-800 pt-3 text-xs text-slate-500">
              <span className="inline-flex items-center gap-1.5 font-semibold text-slate-700 dark:text-slate-300">
                <Code2 className="h-3.5 w-3.5 text-brand-600" />
                {chk.taskTitle}
              </span>
              <span>Проходной балл: {chk.passingScore}/100</span>
            </div>
          </div>
        ))}
      </div>

      {modalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 backdrop-blur-sm p-4">
          <div className="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-6 shadow-elevated space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold">Новый чек-лист руководителя</h3>
              <button
                type="button"
                onClick={() => setModalOpen(false)}
                className="text-slate-400"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div>
              <label className="block text-xs font-semibold mb-1">Название чек-листа</label>
              <input
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Чек-лист Senior Distributed Systems Engineer"
                className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold mb-1">
                Практическая задача Live Coding
              </label>
              <input
                value={taskTitle}
                onChange={(e) => setTaskTitle(e.target.value)}
                placeholder="Rate Limiter Token Bucket (Go)"
                className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold mb-1">
                Стратегия расчёта балла (ScoringStrategy)
              </label>
              <select
                value={strategy}
                onChange={(e) =>
                  setStrategy(
                    e.target.value as "WEIGHTED" | "STRICT_AUTO" | "RUBRIC"
                  )
                }
                className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
              >
                <option value="WEIGHTED">WEIGHTED (40% автотесты + 60% код-ревью)</option>
                <option value="STRICT_AUTO">STRICT_AUTO (100% обязательных тестов)</option>
                <option value="RUBRIC">RUBRIC (матричный рубрикатор Live Coding)</option>
              </select>
            </div>
            <div className="flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setModalOpen(false)}
                className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-semibold"
              >
                Отмена
              </button>
              <button
                type="button"
                onClick={() => createMutation.mutate()}
                disabled={!title.trim()}
                className="rounded-xl bg-brand-600 px-4 py-2 text-xs font-bold text-white"
              >
                Утвердить чек-лист
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
