"use client";
import "@livekit/components-styles";
import { LiveKitRoom, VideoConference } from "@livekit/components-react";
import { useState } from "react";
import Link from "next/link";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useSessionQuery } from "@/components/providers";
import { bffFetch } from "@/lib/bff-client";
import type { Interview } from "@/domain/hiring";
import { PublicHeader } from "@/components/public-header";

type Access = { token: string; joinUrl: string; instructions: string };
export default function InterviewPage({ params }: { params: { id: string } }) {
  const url = "/api/bff/interviews/" + params.id;
  const { data: session } = useSessionQuery();
  const [meeting, setMeeting] = useState<Access>();
  const qc = useQueryClient();
  const { data, error } = useQuery({
    queryKey: ["bff", "interviews", params.id],
    queryFn: () =>
      bffFetch<{
        interview: Interview;
        vacancyTitle: string;
        candidateName: string;
      }>(url),
    refetchInterval: 8000,
  });
  const join = useMutation({
    mutationFn: () => bffFetch<Access>(url + "?access"),
    onSuccess: setMeeting,
  });
  const manage = useMutation({
    mutationFn: (body: object) =>
      bffFetch(url, { json: { ...body, version: data?.interview.version } }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "interviews"] });
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
    },
  });
  if (!data)
    return (
      <main className="panel m-8">{error?.message || "Загрузка встречи…"}</main>
    );
  const item = data.interview;
  const employer =
    session?.user?.companyId && session.user.role !== "CANDIDATE";
  const scheduled = item.status === "INTERVIEW_STATUS_SCHEDULED";
  const online = item.format === "MEETING_FORMAT_ONLINE_LIVEKIT";
  return (
    <>
      <PublicHeader />
      <main className="mx-auto max-w-5xl space-y-4 p-5">
        <Link
          className="text-sm text-brand-600"
          href={
            employer
              ? "/recruiter/pipeline"
              : "/candidate/applications/" + item.applicationId
          }
        >
          ← К отклику
        </Link>
        <section className="panel flex flex-wrap items-center justify-between gap-4">
          <div>
            <h1 className="mb-1 text-xl font-bold">{data.vacancyTitle}</h1>
            <p className="muted">
              {data.candidateName} ·{" "}
              {new Date(item.scheduledStartAt).toLocaleString("ru-RU")}
            </p>
          </div>
          {scheduled ? (
            <button
              className="primary"
              disabled={join.isPending}
              onClick={() => join.mutate()}
            >
              {online ? "Войти в видеокомнату" : "Посмотреть адрес"}
            </button>
          ) : (
            <span className="tag">
              {item.status.endsWith("COMPLETED")
                ? "Собеседование завершено"
                : "Встреча отменена"}
            </span>
          )}
        </section>
        {scheduled &&
          meeting &&
          (online ? (
            <div
              data-lk-theme="default"
              className="h-[62vh] overflow-hidden rounded-2xl"
            >
              <LiveKitRoom
                video={false}
                audio={false}
                token={meeting.token}
                serverUrl={meeting.joinUrl}
                connect
                onDisconnected={() => setMeeting(undefined)}
              >
                <VideoConference />
              </LiveKitRoom>
            </div>
          ) : (
            <p className="panel">{meeting.instructions}</p>
          ))}
        {employer && (
          <section className="panel space-y-3">
            <h2 className="font-bold">Оценка интервьюера</h2>
            {item.feedback?.map((f, i) => (
              <div key={i}>
                <strong>{f.score} / 5</strong> · {f.notes}
              </div>
            ))}
            {scheduled && (
              <>
                <div>
                  {item.feedback?.length ? (
                    <button
                      className="primary"
                      disabled={manage.isPending}
                      onClick={() => manage.mutate({ action: "complete" })}
                    >
                      Завершить интервью
                    </button>
                  ) : (
                    <form
                      className="flex flex-wrap gap-2"
                      onSubmit={(e) => {
                        e.preventDefault();
                        const f = new FormData(e.currentTarget);
                        manage.mutate({
                          action: "feedback",
                          score: Number(f.get("score")),
                          notes: f.get("notes"),
                        });
                      }}
                    >
                      <select
                        name="score"
                        aria-label="Оценка"
                        className="field"
                      >
                        {[5, 4, 3, 2, 1].map((n) => (
                          <option key={n}>{n}</option>
                        ))}
                      </select>
                      <input
                        required
                        className="field grow"
                        name="notes"
                        placeholder="Итоги собеседования"
                      />
                      <button className="primary" disabled={manage.isPending}>
                        Сохранить оценку
                      </button>
                    </form>
                  )}
                </div>
                <button
                  className="secondary"
                  disabled={manage.isPending}
                  onClick={() => manage.mutate({ action: "cancel" })}
                >
                  Отменить встречу
                </button>
              </>
            )}
          </section>
        )}
        {(manage.error || join.error) && (
          <p className="text-rose-600" role="alert">
            {manage.error?.message || join.error?.message}
          </p>
        )}
      </main>
    </>
  );
}
