"use client";

import React from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { Calendar, CheckCircle2, Clock, Video } from "lucide-react";
import type { InterviewSession } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";

export default function RecruiterCalendarPage() {
  const { data } = useQuery<{ interviews: InterviewSession[] }>({
    queryKey: ["bff", "interviews"],
    queryFn: () => bffFetch("/api/bff/interviews"),
  });

  const interviews = data?.interviews ?? [];

  return (
    <div className="mx-auto max-w-5xl space-y-5">
      <div>
        <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
          Календарь технических и скрининг-собеседований
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Все онлайн-встречи автоматически обеспечены защищёнными WebRTC-комнатами LiveKit и средой Live Coding.
        </p>
      </div>

      <div className="space-y-3.5">
        {interviews.map((iv) => (
          <div
            key={iv.interviewId}
            className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between"
          >
            <div className="space-y-1">
              <div className="flex flex-wrap items-center gap-2 text-xs">
                <span className="inline-flex items-center gap-1 rounded-full bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 font-bold text-brand-700 dark:text-brand-300">
                  <Calendar className="h-3 w-3" />
                  {iv.type} • {iv.format === "ONLINE_LIVEKIT" ? "LiveKit WebRTC" : "Очно"}
                </span>
                {iv.feedback ? (
                  <span className="inline-flex items-center gap-1 text-emerald-600 font-bold">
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
              <h2 className="text-base font-bold text-slate-900 dark:text-white">
                {iv.candidateName} — {iv.vacancyTitle}
              </h2>
              <div className="text-xs text-slate-500">
                Участники: {iv.interviewerNames.join(", ")} • Задача: {iv.taskTitle}
              </div>
            </div>

            <Link
              href={`/interview/${iv.interviewId}`}
              className="inline-flex items-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2.5 text-xs font-bold text-white shadow-sm self-start sm:self-center"
            >
              <Video className="h-4 w-4" />
              Войти в комнату собеседования
            </Link>
          </div>
        ))}
      </div>
    </div>
  );
}
