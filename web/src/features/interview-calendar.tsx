"use client";
import {
  DateTimePicker,
  emptyTime,
  localTimeValue,
} from "@/components/date-time-picker";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";

import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import React from "react";

import { useAppUi, useSessionQuery } from "@/components/providers";
import { useMutation, useQueryClient } from "@tanstack/react-query";

function Reschedule({ iv }: { iv: InterviewSession }) {
  const [when, setDate] = React.useState(emptyTime);
  const date = localTimeValue(when);
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const change = useMutation({
    mutationFn: () =>
      bffFetch("/api/bff/applications/" + iv.applicationId, {
        method: "PATCH",
        json: {
          action: "reschedule",
          interviewId: iv.interviewId,
          scheduledAt: new Date(date).toISOString(),
        },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: () => {
      setDate(emptyTime);
      qc.invalidateQueries({ queryKey: ["bff"] });
      notify("Новое время отправлено кандидату", "success");
    },
  });
  return (
    <div className="flex flex-wrap gap-2">
      <DateTimePicker
        label="Новое время встречи"
        value={when}
        onChange={setDate}
      />
      <Button
        variant="outline"
        disabled={
          !date || Date.parse(date) <= new Date().getTime() || change.isPending
        }
        onClick={() => change.mutate()}
      >
        Предложить другое время
      </Button>
    </div>
  );
}
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { Calendar, CheckCircle2, Clock, Video } from "lucide-react";
import type { InterviewSession } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";

export default function RecruiterCalendarPage() {
  const { data, isLoading, isError, refetch } = useQuery<{
    interviews: InterviewSession[];
  }>({
    refetchInterval: 10000,
    queryKey: ["bff", "interviews"],
    queryFn: () => bffFetch("/api/bff/interviews"),
  });

  const { data: session } = useSessionQuery();
  const interviews = [...(data?.interviews ?? [])]
    .filter((iv) => iv.status !== "CANCELLED")
    .sort((a, b) => a.scheduledAt.localeCompare(b.scheduledAt));

  return (
    <div className="workspace-page">
      <div>
        <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
          Календарь собеседований
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Время встреч указано в вашем часовом поясе.
        </p>
      </div>

      <div className="space-y-3.5">
        {isLoading ? (
          <p role="status">Загружаем встречи…</p>
        ) : isError ? (
          <WorkspaceError retry={() => refetch()} />
        ) : (
          !interviews.length && (
            <WorkspaceState
              kind="calendar"
              title="Встреч пока нет"
              description={
                session?.user?.role === "CANDIDATE"
                  ? "Когда работодатель предложит время интервью, приглашение появится здесь."
                  : "Здесь появятся назначенные собеседования и ссылки для подключения."
              }
              action={
                session?.user?.role === "CANDIDATE"
                  ? {
                      label: "К моим откликам",
                      href: "/candidate/applications",
                    }
                  : session?.user?.role === "HIRING_MANAGER"
                    ? undefined
                    : { label: "К воронке найма", href: "/recruiter/pipeline" }
              }
            />
          )
        )}
        {interviews.map((iv) => (
          <Card
            key={iv.interviewId}
            className="p-5 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between"
          >
            <div className="space-y-1">
              <div className="flex flex-wrap items-center gap-2 text-xs">
                <Badge
                  variant="outline"
                  className="inline-flex items-center gap-1 rounded-full bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 font-semibold text-brand-700 dark:text-brand-300"
                >
                  <Calendar className="h-3 w-3" />
                  {iv.type} •{" "}
                  {iv.format === "ONLINE_LIVEKIT" ? "Онлайн" : "Очно"}
                </Badge>
                {iv.feedback ? (
                  <span className="inline-flex items-center gap-1 text-emerald-600 font-semibold">
                    <CheckCircle2 className="h-3.5 w-3.5" />
                    Протокол: {iv.feedback.averageScore} / 5.0
                  </span>
                ) : (
                  <span className="inline-flex items-center gap-1 text-amber-600 font-semibold">
                    <Clock className="h-3.5 w-3.5" />
                    {iv.durationMinutes} мин
                  </span>
                )}
              </div>
              <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                {iv.candidateName} — {iv.vacancyTitle}
              </h2>
              <div className="text-xs text-slate-500">
                {new Date(iv.scheduledAt).toLocaleString("ru-RU")} ·{" "}
                {iv.confirmation === "PENDING"
                  ? "Ждём подтверждения"
                  : iv.confirmation === "DECLINED"
                    ? "Запрошен перенос"
                    : iv.status === "COMPLETED"
                      ? "Завершено"
                      : "Встреча назначена"}
              </div>
              {session?.user?.role === "RECRUITER" &&
                iv.status === "SCHEDULED" &&
                iv.confirmation && <Reschedule iv={iv} />}
              <div className="text-xs text-slate-500">
                {iv.format === "ONSITE" ? "В офисе" : "Онлайн"} · Техническое
                собеседование
              </div>
            </div>

            {(!iv.confirmation || iv.confirmation === "CONFIRMED") && (
              <Button asChild size="auto">
                <Link
                  href={`/interview/${iv.interviewId}`}
                  className="gap-2 px-4 py-2.5 text-xs self-start sm:self-center"
                >
                  <Video className="h-4 w-4" />
                  {iv.format === "ONSITE"
                    ? "Открыть оценку"
                    : "Открыть встречу"}
                </Link>
              </Button>
            )}
          </Card>
        ))}
      </div>
    </div>
  );
}
