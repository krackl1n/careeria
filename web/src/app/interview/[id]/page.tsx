"use client";
import { use, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { LiveEditor } from "@/features/live-editor";
import InterviewCall from "@/features/interview-call";
import type { InterviewSession } from "@/domain/types";
import { languages } from "@/domain/languages";
import { useAppUi, useSessionQuery } from "@/components/providers";

export default function Interview({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const session = useSessionQuery();
  const { openAuthModal } = useAppUi();
  const [score, setScore] = useState(0),
    [notes, setNotes] = useState(""),
    [evaluating, setEvaluating] = useState(false);
  const url = "/api/bff/interviews/" + id;
  const { data, error } = useQuery({
    queryKey: ["meeting", id, session.data?.user?.id],
    queryFn: () =>
      bffFetch<{ interview: InterviewSession; employer: boolean }>(url),
    enabled: !!session.data?.user,
    retry: false,
    refetchInterval: 15000,
  });
  const finish = useMutation({
    mutationFn: () => bffFetch(url + "/finish", { json: { score, notes } }),
  });
  const meeting = data?.interview;
  const shell =
    "grid min-h-dvh place-content-center gap-5 bg-slate-950 p-6 text-white";
  if (!session.isPending && !session.data?.user)
    return (
      <main className={shell}>
        <Button onClick={() => openAuthModal("CANDIDATE", "/interview/" + id)}>
          Войти в Careeria
        </Button>
      </main>
    );
  if (!meeting)
    return (
      <main className={shell}>
        {error?.message || "Проверяем приглашение…"}
      </main>
    );
  const title = meeting.vacancyTitle;
  const back = data.employer
    ? "/recruiter/pipeline?vacancyId=" + meeting.vacancyId
    : "/candidate/applications/" + meeting.applicationId;
  if (finish.isSuccess || meeting.status !== "SCHEDULED")
    return (
      <main className={shell}>
        <h1 className="text-3xl font-semibold">
          {meeting.status === "CANCELLED"
            ? "Встреча отменена"
            : "Собеседование завершено"}
        </h1>
        <p>{title}</p>
        <a className="text-blue-300" href={back}>
          {data.employer ? "К воронке найма" : "К отклику"}
        </a>
      </main>
    );
  const subtitle =
    new Date(meeting.scheduledAt).toLocaleString("ru-RU") +
    " · " +
    meeting.durationMinutes +
    " мин";
  const feedback =
    data.employer &&
    (evaluating ? (
      <div className="space-y-3">
        <h2>Оценка собеседования</h2>
        <div className="flex gap-2">
          {[1, 2, 3, 4, 5].map((n) => (
            <button
              key={n}
              className="size-10 cursor-pointer rounded-full bg-white/10 aria-pressed:bg-blue-600"
              aria-pressed={score === n}
              onClick={() => setScore(n)}
            >
              {n}
            </button>
          ))}
        </div>
        <Textarea
          aria-label="Заключение интервьюера"
          placeholder="Заключение интервьюера"
          maxLength={2000}
          value={notes}
          onChange={(e) => setNotes(e.target.value)}
        />
        <Button
          disabled={!score || notes.trim().length < 3 || finish.isPending}
          onClick={() => finish.mutate()}
        >
          Сохранить и завершить встречу
        </Button>
        {finish.error && <p role="alert">{finish.error.message}</p>}
      </div>
    ) : (
      <button
        className="cursor-pointer text-sm text-blue-300 underline"
        onClick={() => setEvaluating(true)}
      >
        Оценить собеседование
      </button>
    ));
  if (meeting.format === "ONSITE")
    return (
      <main className={shell}>
        <h1>{title}</h1>
        {subtitle}
        {feedback}
        <a href={back}>Вернуться</a>
      </main>
    );
  return (
    <InterviewCall
      title={title}
      subtitle={subtitle}
      endpoint={url + "/join"}
      after={feedback}
    >
      <LiveEditor
        allowed={[...languages]}
        label="Техническое собеседование"
        task={id}
      />
    </InterviewCall>
  );
}
