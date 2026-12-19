"use client";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";
import { clientId } from "@/lib/client-id";
import { LanguageSelect } from "@/features/language-select";
import { runtimes, supported, type Language } from "@/domain/languages";

import { useState } from "react";
import Link from "next/link";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Textarea } from "@/components/ui/textarea";
import { bffFetch } from "@/lib/bff-client";

import {
  Result,
  statuses,
  type Details,
  type Task,
  type Submission,
  type Assignment,
} from "@/features/assessment-result";
const base = "/api/bff/assessments";
const listKey = ["bff", "assessments", "candidate"];
function Workspace({ item }: { item: Assignment }) {
  const qc = useQueryClient();
  const url = base + "/" + item.session.id;
  const key = ["assessment", item.session.id];
  const [selected, select] = useState<Record<string, Language>>({});
  const lang = (t: Task) => selected[t.id] ?? supported(t.allowedLanguages)[0];
  const draftKey = (t: Task) => t.id + "/" + lang(t);
  const [drafts, setDrafts] = useState<
    Record<string, { source: string; request: string }>
  >({});
  const [attempts, setAttempts] = useState<
    Record<string, { id: string; request: string }>
  >({});
  const details = useQuery({
    queryKey: key,
    queryFn: () => bffFetch<Details>(url),
  });
  const change = useMutation({
    mutationFn: async (task: Task | null) => {
      const expectedVersion = details.data!.session.version;
      if (!task) {
        await bffFetch(url + "/finalize", { json: { expectedVersion } });
        return;
      }
      const draft = drafts[draftKey(task)];
      const result = await bffFetch<Submission & { sessionVersion: string }>(
        url + "/submissions",
        {
          json: {
            taskId: task.id,
            expectedSessionVersion: expectedVersion,
            language: lang(task),
            sourceCode: draft.source,
            createRequestId: draft.request,
          },
        },
      );
      setAttempts((prev) => ({
        ...prev,
        [draftKey(task)]: { id: result.submission.id, request: draft.request },
      }));
      qc.setQueryData<Details>(
        key,
        (current) =>
          current && {
            ...current,
            session: { ...current.session, version: result.sessionVersion },
          },
      );
    },
    onSettled: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: key }),
        qc.invalidateQueries({ queryKey: listKey }),
      ]);
    },
  });
  if (details.error) return <p role="alert">{details.error.message}</p>;
  if (!details.data) return <p>Загружаем задания…</p>;
  const editing = details.data.session.status === "SESSION_STATUS_IN_PROGRESS";
  return (
    <div className="space-y-5">
      {details.data.tasks.map((task) => (
        <section key={task.id} className="space-y-3">
          <h3 className="font-semibold">{task.title}</h3>
          <p className="whitespace-pre-wrap text-sm">{task.instructions}</p>
          {editing &&
            (lang(task) ? (
              <>
                <LanguageSelect
                  options={supported(task.allowedLanguages)}
                  value={lang(task)}
                  onChange={(l) =>
                    select((prev) => ({ ...prev, [task.id]: l }))
                  }
                />
                <Textarea
                  aria-label={
                    "Решение на " +
                    runtimes[lang(task)].label +
                    " для задания " +
                    task.title
                  }
                  className="min-h-52 font-mono"
                  placeholder={runtimes[lang(task)].sample}
                  spellCheck={false}
                  value={drafts[draftKey(task)]?.source ?? ""}
                  disabled={change.isPending}
                  onChange={(event) => {
                    const source = event.target.value;
                    const request = clientId();
                    setDrafts((prev) => ({
                      ...prev,
                      [draftKey(task)]: { source, request },
                    }));
                  }}
                />
                <Button
                  disabled={
                    change.isPending ||
                    !drafts[draftKey(task)]?.source.trim() ||
                    attempts[draftKey(task)]?.request ===
                      drafts[draftKey(task)]?.request
                  }
                  onClick={() => change.mutate(task)}
                >
                  Отправить решение на {runtimes[lang(task)].label}
                </Button>
              </>
            ) : (
              <p>Для этого задания недоступна автоматическая проверка.</p>
            ))}
          {attempts[draftKey(task)] && (
            <Result url={url + "/submissions/" + attempts[draftKey(task)].id} />
          )}
        </section>
      ))}
      {change.error && <p role="alert">{change.error.message}</p>}
      {editing && (
        <Button
          variant="outline"
          disabled={change.isPending}
          onClick={() => {
            if (
              window.confirm(
                "Завершить работу? После этого отправить решения будет нельзя.",
              )
            )
              change.mutate(null);
          }}
        >
          Завершить работу
        </Button>
      )}
    </div>
  );
}

function AssignmentCard({ item }: { item: Assignment }) {
  const { session, overview } = item;
  const qc = useQueryClient();
  const start = useMutation({
    mutationFn: () =>
      bffFetch<Details>(base + "/" + session.id + "/start", {
        json: { expectedVersion: session.version },
      }),
    onSuccess: (details) =>
      qc.setQueryData(["assessment", session.id], details),
    onSettled: () => qc.invalidateQueries({ queryKey: listKey }),
  });
  return (
    <Card className="p-6">
      <div className="flex flex-wrap justify-between gap-2">
        <h2 className="font-semibold">{overview.title}</h2>
        <Badge variant="outline">{statuses[session.status]}</Badge>
      </div>
      <p className="text-sm text-muted-foreground">
        {overview.assessmentType === "ASSESSMENT_TYPE_LIVE_CODING"
          ? "Совместное программирование"
          : "Практическое задание"}{" "}
        · {overview.timeLimitMinutes} мин · Проходной балл{" "}
        {overview.passingThresholdBasisPoints / 100} из 100
      </p>
      {session.result && (
        <p>
          {session.result.isPassed ? "Зачтено" : "Не зачтено"} ·{" "}
          {session.result.scoreBasisPoints / 100} из 100
        </p>
      )}
      {session.status === "SESSION_STATUS_SCHEDULED" && (
        <Button
          className="self-start"
          disabled={start.isPending}
          onClick={() => start.mutate()}
        >
          Начать выполнение
        </Button>
      )}
      {overview.assessmentType === "ASSESSMENT_TYPE_LIVE_CODING" &&
        session.status === "SESSION_STATUS_IN_PROGRESS" && (
          <Button asChild>
            <Link href={"/live/" + session.id}>
              Открыть совместный редактор
            </Link>
          </Button>
        )}
      {start.error && <p role="alert">{start.error.message}</p>}
      {["SESSION_STATUS_IN_PROGRESS", "SESSION_STATUS_SUBMITTED"].includes(
        session.status,
      ) && <Workspace item={item} />}
    </Card>
  );
}

export default function CandidateAssessmentsPage() {
  const list = useQuery({
    queryKey: listKey,
    queryFn: () => bffFetch<{ assessments: Assignment[] }>(base),
    refetchInterval: 30000,
  });
  return (
    <div className="workspace-page">
      <div className="workspace-heading">
        <h1 className="text-2xl font-semibold">Назначенные задания</h1>
        <Button variant="outline" asChild>
          <Link href="/candidate/calendar">Календарь интервью</Link>
        </Button>
      </div>
      {list.isPending && <p>Загружаем задания…</p>}
      {list.error && <WorkspaceError retry={() => list.refetch()} />}
      {!list.error && list.data?.assessments.length === 0 && (
        <WorkspaceState
          kind="task"
          title="Заданий пока нет"
          description="Когда рекрутер назначит тест или практическую задачу, здесь появятся условия и срок выполнения."
          action={{ label: "К моим откликам", href: "/candidate/applications" }}
        />
      )}
      {list.data?.assessments.map((item) => (
        <AssignmentCard key={item.session.id} item={item} />
      ))}
    </div>
  );
}
