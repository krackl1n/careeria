"use client";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Input } from "@/components/ui/input";
import { Choice } from "@/components/choice";
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog";

import React, { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ClipboardCheck, Code2, Plus } from "lucide-react";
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
  const [criteria, setCriteria] = useState(
    "Архитектура решения\nКачество реализации\nОбоснование решений",
  );
  const [passing, setPassing] = useState(75);
  const [questions, setQuestions] = useState<
    { prompt: string; options: string[]; correctIndex: number }[]
  >([]);
  function updateQuestion(
    index: number,
    patch: Partial<(typeof questions)[number]>,
  ) {
    setQuestions((old) =>
      old.map((q, i) => (i === index ? { ...q, ...patch } : q)),
    );
  }
  const [strategy, setStrategy] = useState<
    "WEIGHTED" | "STRICT_AUTO" | "RUBRIC"
  >("WEIGHTED");

  const { data, isLoading, isError, refetch } = useQuery<{
    checklists: EvaluationChecklistTemplate[];
  }>({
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
          criteria: criteria
            .split("\n")
            .map((line) => line.trim())
            .filter(Boolean),
          passingScore: passing,
          quiz: questions,
        },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      setQuestions([]);
      await qc.invalidateQueries({ queryKey: ["bff", "assessments"] });
      await qc.invalidateQueries({ queryKey: ["bff", "vacancies-meta"] });
      setModalOpen(false);
      setTitle("");
      setTaskTitle("");
      notify(
        "Эталонный чек-лист оценки сохранён и доступен рекрутерам",
        "success",
      );
    },
  });

  const checklists = data?.checklists ?? [];

  return (
    <div className="workspace-page">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
            Эталонные чек-листы оценки и банк задач Live Coding
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Настройте задания и критерии оценки для интервью.
          </p>
        </div>

        <Button
          size="auto"
          type="button"
          onClick={() => setModalOpen(true)}
          className="gap-2 px-4 py-2.5 text-xs"
        >
          <Plus className="h-4 w-4" />
          Создать эталонный чек-лист
        </Button>
      </div>

      <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
        <div className="col-span-full empty:hidden">
          {isLoading ? (
            <p role="status">Загружаем чек-листы…</p>
          ) : isError ? (
            <WorkspaceError retry={() => refetch()} />
          ) : (
            !checklists.length && (
              <WorkspaceState
                kind="task"
                title="Нет чек-листов"
                description="Подготовьте вопросы и критерии, чтобы оценивать кандидатов по одной шкале."
                action={{
                  label: "Добавить чек-лист",
                  onClick: () => setModalOpen(true),
                }}
              />
            )
          )}
        </div>
        {checklists.map((chk) => (
          <Card key={chk.checklistId} className="p-6 space-y-4">
            <div className="flex items-start justify-between gap-2">
              <div className="flex items-center gap-2.5">
                <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-brand-50 dark:bg-brand-950 text-brand-600">
                  <ClipboardCheck className="h-5 w-5" />
                </div>
                <div>
                  <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                    {chk.title}
                  </h2>
                  <div className="text-xs text-slate-500">
                    {chk.department} • {SENIORITY_LABELS[chk.seniority]}
                  </div>
                </div>
              </div>
              <Badge
                variant="outline"
                className="rounded-md bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300"
              >
                {chk.scoringStrategy}
              </Badge>
            </div>

            <div className="space-y-2">
              {chk.criteria.map((c) => (
                <div
                  key={c.id}
                  className="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3 text-xs"
                >
                  <div className="font-semibold text-slate-800 dark:text-slate-100">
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
          </Card>
        ))}
      </div>

      {modalOpen && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setModalOpen(false);
          }}
        >
          <DialogContent
            aria-describedby={undefined}
            className="w-[calc(100%-2rem)] max-h-[92dvh] overflow-auto max-w-md rounded-xl border-border"
          >
            <DialogTitle className="pr-6">
              Новый чек-лист руководителя
            </DialogTitle>
            <div>
              <Label
                htmlFor="field-title"
                className="block text-xs font-semibold mb-1"
              >
                Название чек-листа
              </Label>
              <Input
                id="field-title"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Чек-лист Senior Distributed Systems Engineer"
                className="dark:bg-slate-950 text-xs"
              />
            </div>
            <div>
              <Label
                htmlFor="field-taskTitle"
                className="block text-xs font-semibold mb-1"
              >
                Практическая задача Live Coding
              </Label>
              <Input
                id="field-taskTitle"
                value={taskTitle}
                onChange={(e) => setTaskTitle(e.target.value)}
                placeholder="Rate Limiter Token Bucket (Go)"
                className="dark:bg-slate-950 text-xs"
              />
            </div>
            <div>
              <Label className="block text-xs font-semibold mb-1">
                Стратегия расчёта балла
              </Label>
              <Choice
                label="Стратегия расчёта балла"
                value={strategy}
                onChange={setStrategy}
                className="text-xs"
                options={
                  [
                    {
                      value: "WEIGHTED",
                      label: "WEIGHTED (40% автотесты + 60% код-ревью)",
                    },
                    {
                      value: "STRICT_AUTO",
                      label: "STRICT_AUTO (100% обязательных тестов)",
                    },
                    {
                      value: "RUBRIC",
                      label: "RUBRIC (матричный рубрикатор Live Coding)",
                    },
                  ] as const
                }
              />
            </div>
            <Label className="grid gap-2">
              Критерии оценки, каждый с новой строки
              <Textarea
                value={criteria}
                onChange={(e) => setCriteria(e.target.value)}
              />
            </Label>
            <Label className="grid gap-2">
              Проходной балл из 100
              <Input
                type="number"
                min={1}
                max={100}
                value={passing}
                onChange={(e) => setPassing(Number(e.target.value))}
              />
            </Label>
            <fieldset className="space-y-3">
              <legend className="text-sm font-semibold">
                Предварительный тест
              </legend>
              {questions.map((q, i) => (
                <div key={i} className="border-t pt-3 space-y-2">
                  <Label className="grid gap-1">
                    Вопрос {i + 1}
                    <Input
                      value={q.prompt}
                      onChange={(e) =>
                        updateQuestion(i, { prompt: e.target.value })
                      }
                    />
                  </Label>
                  {q.options.map((value, j) => (
                    <Input
                      key={j}
                      aria-label={`Вопрос ${i + 1}, ответ ${j + 1}`}
                      placeholder={`Ответ ${j + 1}`}
                      value={value}
                      onChange={(e) =>
                        updateQuestion(i, {
                          options: q.options.map((v, k) =>
                            k === j ? e.target.value : v,
                          ),
                        })
                      }
                    />
                  ))}
                  <Label>Правильный ответ</Label>
                  <Choice
                    label="Правильный ответ"
                    value={String(q.correctIndex)}
                    onChange={(value) =>
                      updateQuestion(i, { correctIndex: Number(value) })
                    }
                    options={q.options.map((_, j) => ({
                      value: String(j),
                      label: "Ответ " + (j + 1),
                    }))}
                  />
                  <div className="flex flex-wrap gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={q.options.length >= 8}
                      onClick={() =>
                        updateQuestion(i, { options: [...q.options, ""] })
                      }
                    >
                      Добавить ответ
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() =>
                        setQuestions(questions.filter((_, k) => k !== i))
                      }
                    >
                      Удалить вопрос
                    </Button>
                  </div>
                </div>
              ))}
              <Button
                variant="outline"
                disabled={questions.length >= 30}
                onClick={() =>
                  setQuestions([
                    ...questions,
                    { prompt: "", options: ["", ""], correctIndex: 0 },
                  ])
                }
              >
                Добавить вопрос
              </Button>
            </fieldset>
            <div className="flex flex-wrap justify-end gap-2">
              <Button
                variant="outline"
                size="auto"
                type="button"
                onClick={() => setModalOpen(false)}
                className="px-4 py-2 text-xs"
              >
                Отмена
              </Button>
              <Button
                size="auto"
                type="button"
                onClick={() => createMutation.mutate()}
                disabled={
                  createMutation.isPending ||
                  !title.trim() ||
                  !taskTitle.trim() ||
                  !criteria.trim() ||
                  questions.some(
                    (q) =>
                      q.prompt.trim().length < 3 ||
                      q.options.some((v) => !v.trim()),
                  )
                }
                className="px-4 py-2 text-xs"
              >
                Утвердить чек-лист
              </Button>
            </div>
          </DialogContent>
        </Dialog>
      )}
    </div>
  );
}
