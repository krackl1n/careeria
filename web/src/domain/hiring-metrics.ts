import type {
  JobApplication,
  JobOffer,
  PipelineStage,
  Vacancy,
  Conversation,
} from "./types";
import { isTerminalStage } from "./policies";

const steps: [PipelineStage, string][] = [
  ["APPLIED", "Подано откликов"],
  ["SCREENING", "Первичный отбор"],
  ["TECH_ASSESSMENT", "Тестовое задание"],
  ["INTERVIEW", "Собеседование"],
  ["OFFER_PENDING", "Отправлен оффер"],
  ["OFFER_ACCEPTED", "Оффер принят"],
  ["HIRED", "Приём подтверждён"],
];

function average(values: number[]) {
  return values.length
    ? Number((values.reduce((sum, n) => sum + n, 0) / values.length).toFixed(1))
    : null;
}

export function hiringMetrics(
  apps: JobApplication[],
  vacancies: Vacancy[],
  offers: JobOffer[],
  conversations: Conversation[],
) {
  const ids = new Set(apps.map((a) => a.applicationId));
  const published = new Map(
    vacancies
      .filter((v) => v.publishedAt)
      .map((v) => [v.vacancyId, Date.parse(v.publishedAt!)]),
  );
  const firstHire = new Map<string, number>();
  const replies = new Map<string, number>();
  for (const c of conversations) {
    if (!c.applicationId || !ids.has(c.applicationId)) continue;
    for (const msg of c.messages) {
      if (msg.senderRole !== "RECRUITER" || msg.automatic) continue;
      replies.set(
        c.applicationId,
        Math.min(
          replies.get(c.applicationId) ?? Infinity,
          Date.parse(msg.createdAt),
        ),
      );
    }
  }
  const responseHours: number[] = [];
  const reached = apps.map((a) => {
    const hours =
      ((replies.get(a.applicationId) ?? NaN) - Date.parse(a.appliedAt)) /
      3600000;
    if (hours >= 0) responseHours.push(hours);
    const stages = new Set<PipelineStage>(["APPLIED", a.currentStage]);
    for (const t of a.transitions) {
      if (t.fromStage) stages.add(t.fromStage);
      stages.add(t.toStage);
      if (t.toStage !== "HIRED") continue;
      const days =
        (Date.parse(t.occurredAt) - (published.get(a.vacancyId) ?? NaN)) /
        86400000;
      if (days >= 0)
        firstHire.set(
          a.vacancyId,
          Math.min(firstHire.get(a.vacancyId) ?? Infinity, days),
        );
    }
    return stages;
  });
  const sent = offers.filter(
    (o) => ids.has(o.applicationId) && o.status !== "DRAFT",
  );
  const accepted = sent.filter((o) => o.status === "ACCEPTED").length;
  return {
    total: apps.length,
    active: new Set(
      apps
        .filter((a) => !isTerminalStage(a.currentStage))
        .map((a) => a.candidateId),
    ).size,
    fillDays: average([...firstHire.values()]),
    filled: firstHire.size,
    firstResponseHours: average(responseHours),
    answered: responseHours.length,
    withinDay: responseHours.filter((h) => h <= 24).length,
    sent: sent.length,
    accepted,
    acceptance: sent.length ? Math.round((100 * accepted) / sent.length) : null,
    funnel: steps.map(([stage, label]) => {
      const count = reached.filter((s) => s.has(stage)).length;
      return {
        stage,
        label,
        count,
        pct: apps.length ? Math.round((100 * count) / apps.length) : 0,
      };
    }),
  };
}
