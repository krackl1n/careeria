"use client";
import { clientId } from "@/lib/client-id";
import { runtimes, supported } from "@/domain/languages";
import { use, useState } from "react";
import { useQuery, useMutation } from "@tanstack/react-query";
import { useAppUi, useSessionQuery } from "@/components/providers";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { bffFetch } from "@/lib/bff-client";
import InterviewCall from "@/features/interview-call";
import { LiveEditor } from "@/features/live-editor";
import { Result, type Details } from "@/features/assessment-result";

function TaskEditor({
  task,
  sessionId,
  candidate,
  version,
  onSent,
}: {
  task: Details["tasks"][number];
  sessionId: string;
  candidate: boolean;
  version: string;
  onSent: () => void;
}) {
  const [draft, setDraft] = useState({
    code: "",
    request: "",
    language: supported(task.allowedLanguages)[0],
  });
  const url = "/api/bff/assessments/" + sessionId + "/submissions";
  const send = useMutation({
    mutationFn: () =>
      bffFetch<{ submission: { id: string } }>(url, {
        json: {
          sourceCode: draft.code,
          createRequestId: draft.request,
          taskId: task.id,
          language: draft.language,
          expectedSessionVersion: version,
        },
      }),
    onSettled: onSent,
  });
  if (!draft.language) return <p>Нет доступного интерпретатора для задания.</p>;
  return (
    <Card className="p-5">
      <h2 className="font-semibold">{task.title}</h2>
      <p>{task.instructions}</p>
      <LiveEditor
        task={task.id}
        allowed={task.allowedLanguages}
        label={task.title}
        onChange={(code, language) => {
          setDraft({ code, language, request: clientId() });
          if (!send.isPending) send.reset();
        }}
      />
      {candidate && (
        <Button
          disabled={!draft.code.trim() || send.isPending}
          onClick={() => send.mutate()}
        >
          Проверить решение на {runtimes[draft.language].label}
        </Button>
      )}
      {send.error && <p role="alert">{send.error.message}</p>}
      {send.data && <Result url={url + "/" + send.data.submission.id} />}
    </Card>
  );
}
export default function Live({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const session = useSessionQuery();
  const { openAuthModal } = useAppUi();
  const user = session.data?.user;
  const url = "/api/bff/assessments/" + id;
  const details = useQuery({
    queryKey: ["assessment", id, user?.id],
    queryFn: () => bffFetch<Details>(url),
    enabled: !!user,
    refetchInterval: 10000,
    retry: false,
  });
  const current = details.data;
  const candidate =
    !!user?.candidateId && user.candidateId === current?.session.candidateId;
  const active = current?.session.status === "SESSION_STATUS_IN_PROGRESS";
  if (user && active && current)
    return (
      <InterviewCall
        endpoint={url + "/live-coding"}
        title={current.overview.title}
        subtitle={`Техническая оценка · ${current.overview.timeLimitMinutes} минут`}
      >
        <div className="space-y-4 text-foreground">
          {current.tasks.map((task) => (
            <TaskEditor
              key={task.id}
              task={task}
              sessionId={id}
              candidate={candidate}
              version={current.session.version}
              onSent={() => void details.refetch()}
            />
          ))}
          <p className="text-sm text-white">
            Код хранится у участников до выхода из комнаты. Отправленные решения
            сохраняются в задании.
          </p>
        </div>
      </InterviewCall>
    );
  return (
    <main className="grid min-h-dvh place-content-center gap-5 bg-slate-950 p-6 text-white">
      <h1 className="text-xl">
        {current?.overview.title || "Техническая оценка"}
      </h1>
      {!session.isPending && !user ? (
        <Button onClick={() => openAuthModal("CANDIDATE", "/live/" + id)}>
          Войти в Careeria
        </Button>
      ) : (
        <p>
          {details.error?.message ??
            (!current
              ? "Проверяем доступ…"
              : current.session.status === "SESSION_STATUS_SCHEDULED"
                ? "Кандидат должен начать задание в личном кабинете."
                : "Сессия завершена.")}
        </p>
      )}
    </main>
  );
}
