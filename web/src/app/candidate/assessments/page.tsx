"use client";
import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
interface Assessment {
  session: { id: string; version: string; status: string; validUntil: string };
  overview: { title: string; timeLimitMinutes: number };
  tasks?: {
    id: string;
    title: string;
    allowedLanguages: string[];
    instructions: string;
  }[];
}
const statuses: Record<string, string> = {
  SCHEDULED: "Назначено",
  IN_PROGRESS: "В работе",
  SUBMITTED: "Отправлено",
  EVALUATED: "Проверено",
  EXPIRED: "Срок истёк",
};
export default function Assignments() {
  const [active, select] = useState("");
  const qc = useQueryClient();
  const url = "/api/bff/assessments";
  const { data, error } = useQuery({
    queryKey: ["bff", "assessments"],
    queryFn: () => bffFetch<{ assessments: Assessment[] }>(url),
  });
  const details = useQuery({
    queryKey: ["bff", "assessments", active],
    queryFn: () => bffFetch<Assessment>(url + "?session=" + active),
    enabled: !!active,
  });
  const send = useMutation({
    mutationFn: (json: object) => bffFetch(url, { json }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["bff", "assessments"] }),
  });
  return (
    <div className="mx-auto max-w-4xl space-y-4">
      <h1 className="text-2xl font-bold">Тесты и задания</h1>
      {error?.message}
      {send.error?.message}
      {details.error?.message}
      {data && !data.assessments.length && (
        <p className="panel muted">Назначенных заданий пока нет.</p>
      )}
      {data?.assessments.map(({ session: s, overview: o }) => (
        <section className="panel space-y-3" key={s.id}>
          <h2 className="font-bold">{o.title}</h2>
          <p className="muted">
            {statuses[s.status.replace("SESSION_STATUS_", "")]} ·{" "}
            {o.timeLimitMinutes} мин
          </p>
          {s.status === "SESSION_STATUS_SCHEDULED" && (
            <button
              className="primary"
              disabled={send.isPending}
              onClick={() =>
                send.mutate({
                  action: "start",
                  sessionId: s.id,
                  version: s.version,
                })
              }
            >
              Начать
            </button>
          )}
          {s.status === "SESSION_STATUS_IN_PROGRESS" && (
            <button className="secondary" onClick={() => select(s.id)}>
              Открыть задания
            </button>
          )}
          {active === s.id && s.status === "SESSION_STATUS_IN_PROGRESS" && (
            <>
              {details.data?.tasks?.map((t) => (
                <form
                  key={t.id}
                  className="grid gap-3"
                  onSubmit={(e) => {
                    e.preventDefault();
                    const fields = new FormData(e.currentTarget);
                    send.mutate({
                      action: "submit",
                      sessionId: s.id,
                      version: s.version,
                      taskId: t.id,
                      language: fields.get("language"),
                      sourceCode: fields.get("code"),
                    });
                  }}
                >
                  <strong>{t.title}</strong>
                  <p>{t.instructions}</p>
                  <select className="field" name="language">
                    {t.allowedLanguages.map((l) => (
                      <option key={l}>{l}</option>
                    ))}
                  </select>
                  <textarea
                    className="field font-mono"
                    rows={10}
                    required
                    name="code"
                  />
                  <button className="primary" disabled={send.isPending}>
                    Отправить решение
                  </button>
                </form>
              ))}
              <button
                className="secondary"
                disabled={send.isPending}
                onClick={() =>
                  send.mutate({
                    action: "finalize",
                    sessionId: s.id,
                    version: s.version,
                  })
                }
              >
                Завершить
              </button>
            </>
          )}
        </section>
      ))}
    </div>
  );
}
