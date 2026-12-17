"use client";
import { useState } from "react";
import Link from "next/link";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import { PIPELINE_STAGE_LABELS } from "@/lib/utils";
import type { ApplicationData, Interview } from "@/domain/hiring";
import type { PipelineStage } from "@/domain/types";
import { Chat } from "./chat";

const next: Partial<Record<PipelineStage, [PipelineStage, string]>> = {
  APPLIED: ["SCREENING", "Начать отбор"],
  SCREENING: ["INTERVIEW", "Перевести на интервью"],
  TECH_ASSESSMENT: ["INTERVIEW", "Перевести на интервью"],
  OFFER_ACCEPTED: ["HIRED", "Подтвердить найм"],
};
const offerStatuses: Record<string, string> = {
  DRAFT: "Черновик",
  SENT: "Предложение отправлено",
  ACCEPTED: "Оффер принят",
  DECLINED: "Оффер отклонён",
  REVOKED: "Оффер отозван",
  EXPIRED: "Срок истёк",
};
export function MeetingLink({ item }: { item: Interview }) {
  const status = item.status.replace("INTERVIEW_STATUS_", "");
  return (
    <Link className="secondary" href={"/interview/" + item.id}>
      {new Date(item.scheduledStartAt).toLocaleString("ru-RU")} ·{" "}
      {status === "SCHEDULED"
        ? "Открыть встречу"
        : status === "CANCELLED"
          ? "Отменена"
          : "Завершена"}
    </Link>
  );
}
export function Application({
  id,
  employer = false,
}: {
  id: string;
  employer?: boolean;
}) {
  const url = "/api/bff/applications/" + id;
  const client = useQueryClient();
  const [online, setOnline] = useState(true);
  const { data, error } = useQuery({
    queryKey: ["bff", "applications", "detail", id],
    queryFn: () => bffFetch<ApplicationData>(url),
    refetchInterval: 6000,
  });
  const download = useMutation({
    mutationFn: () =>
      bffFetch<{ url: string }>(url, {
        method: "PATCH",
        json: { action: "download" },
      }),
    onSuccess: (r) => window.location.assign(r.url),
  });
  const mutation = useMutation({
    mutationFn: (action: Record<string, unknown>) =>
      bffFetch(url, {
        method: "PATCH",
        json: {
          ...action,
          version: data?.application.version,
          offerId: data?.offer?.id,
          offerVersion: data?.offer?.version,
        },
      }),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["bff", "applications"] });
      await client.invalidateQueries({ queryKey: ["bff", "interviews"] });
    },
  });
  if (error) return <p role="alert">{error.message}</p>;
  if (!data)
    return <div className="panel animate-pulse">Загрузка отклика…</div>;
  const { application: a, interviews, offer } = data;
  const pending = mutation.isPending,
    stage = a.currentStage;
  const terminal = ["REJECTED", "HIRED", "WITHDRAWN"].includes(stage);
  const move = next[stage];
  const scheduled = interviews.some(
    (i) => i.status === "INTERVIEW_STATUS_SCHEDULED",
  );
  const reviewed = interviews.some(
    (i) => i.status === "INTERVIEW_STATUS_COMPLETED" && i.feedback?.length,
  );
  const offerState = offer?.status.replace("OFFER_STATUS_", "");
  const action = (name: string, label: string, primary = false) => (
    <button
      className={primary ? "primary" : "secondary"}
      disabled={pending}
      onClick={() => mutation.mutate({ action: name })}
    >
      {label}
    </button>
  );
  return (
    <div className="mx-auto max-w-6xl space-y-4">
      <section className="panel space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="tag">{PIPELINE_STAGE_LABELS[stage]}</span>
          <span className="muted">{a.applicationCode}</span>
        </div>
        <h1 className="text-xl font-bold">
          {employer ? a.candidateName : a.vacancyTitle}
        </h1>
        <p className="muted">
          {employer ? a.vacancyTitle : a.companyName} ·{" "}
          {new Date(a.appliedAt).toLocaleDateString("ru-RU")}
        </p>
        {a.coverLetter && (
          <p className="whitespace-pre-wrap text-sm">{a.coverLetter}</p>
        )}
        {a.resumeFilename && (
          <button
            className="secondary"
            disabled={download.isPending}
            onClick={() => download.mutate()}
          >
            Скачать резюме · {a.resumeFilename}
          </button>
        )}
        {download.error && (
          <p className="text-rose-600">
            Файл удалён или кандидат закрыл доступ.
          </p>
        )}
        {!terminal && (
          <div className="flex flex-wrap gap-2">
            {employer && move && (
              <button
                className="primary"
                disabled={pending}
                onClick={() =>
                  mutation.mutate({ action: "stage", stage: move[0] })
                }
              >
                {move[1]}
              </button>
            )}
            {employer &&
              !stage.startsWith("OFFER") &&
              action("reject", "Отказать")}
            {!employer &&
              !stage.startsWith("OFFER") &&
              action("withdraw", "Отозвать отклик")}
          </div>
        )}
        {mutation.error && (
          <p role="alert" className="text-rose-600">
            {mutation.error.message}
          </p>
        )}
      </section>
      <div className="grid items-start gap-4 xl:grid-cols-2">
        <div className="space-y-4">
          {(stage === "INTERVIEW" || interviews.length > 0) && (
            <section className="panel space-y-3">
              <h2 className="font-bold">Собеседование</h2>
              {interviews.map((item) => (
                <div key={item.id}>
                  <MeetingLink item={item} />
                </div>
              ))}
              {!employer && !interviews.length && (
                <p className="muted">Рекрутер подбирает время встречи.</p>
              )}
              {employer && stage === "INTERVIEW" && !scheduled && !reviewed && (
                <form
                  className="grid gap-3"
                  onSubmit={(e) => {
                    e.preventDefault();
                    const f = new FormData(e.currentTarget);
                    mutation.mutate({
                      action: "schedule",
                      start: new Date(String(f.get("start"))).toISOString(),
                      online,
                      location: f.get("location"),
                    });
                  }}
                >
                  <label className="muted">
                    Начало по местному времени · 60 минут
                    <input
                      className="field mt-1 block w-full"
                      type="datetime-local"
                      required
                      name="start"
                    />
                  </label>
                  <select
                    className="field"
                    value={online ? "web" : "office"}
                    onChange={(e) => setOnline(e.target.value === "web")}
                  >
                    <option value="web">Онлайн · LiveKit</option>
                    <option value="office">Очно</option>
                  </select>
                  {!online && (
                    <input
                      className="field"
                      required
                      name="location"
                      placeholder="Адрес встречи"
                    />
                  )}
                  <button className="primary" disabled={pending}>
                    Назначить встречу
                  </button>
                </form>
              )}
            </section>
          )}
          {employer &&
            reviewed &&
            stage === "INTERVIEW" &&
            (!offer ||
              offerState === "REVOKED" ||
              offerState === "DECLINED") && (
              <form
                className="panel grid gap-3"
                onSubmit={(e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  mutation.mutate({
                    action: "createOffer",
                    salary: f.get("salary"),
                    grade: f.get("grade"),
                  });
                }}
              >
                <h2 className="font-bold">Условия оффера</h2>
                <input
                  className="field"
                  name="salary"
                  type="number"
                  min={1}
                  placeholder="Зарплата в рублях"
                  required
                />
                <input
                  className="field"
                  name="grade"
                  placeholder="Грейд"
                  required
                />
                <button className="primary" disabled={pending}>
                  Отправить оффер
                </button>
                <span className="muted">Срок действия — 7 дней</span>
              </form>
            )}
          {offer && offerState && (
            <section className="panel space-y-3">
              <h2 className="font-bold">{offerStatuses[offerState]}</h2>
              <p className="text-xl font-bold">
                {Number(offer.compensation).toLocaleString("ru-RU")}{" "}
                {offer.currency} · {offer.grade}
              </p>
              <p className="muted">
                Срок действия до{" "}
                {new Date(offer.expiresAt).toLocaleString("ru-RU")}
              </p>
              {offerState === "SENT" && (
                <div className="flex flex-wrap gap-2">
                  {employer ? (
                    action("revoke", "Отозвать оффер")
                  ) : (
                    <>
                      {action("accept", "Принять оффер", true)}
                      {action("decline", "Отклонить")}
                    </>
                  )}
                </div>
              )}
              {employer &&
                offerState === "DRAFT" &&
                action("send", "Отправить оффер", true)}
            </section>
          )}
          <section className="panel">
            <h2 className="mb-3 font-bold">История отклика</h2>
            {data.transitions.map((t) => (
              <div
                key={t.id}
                className="flex items-center justify-between gap-3 border-l-2 border-brand-300 px-3 py-2 text-sm"
              >
                {
                  PIPELINE_STAGE_LABELS[
                    t.toStage.replace("PIPELINE_STAGE_", "") as PipelineStage
                  ]
                }
                <time className="text-xs text-slate-500">
                  {new Date(t.changedAt).toLocaleString("ru-RU")}
                </time>
              </div>
            ))}
          </section>
        </div>
        {data.conversationId && <Chat conversationId={data.conversationId} />}
      </div>
    </div>
  );
}
