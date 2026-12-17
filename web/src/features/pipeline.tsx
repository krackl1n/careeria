"use client";
import React, { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import { PIPELINE_STAGE_LABELS } from "@/lib/utils";
import type { ApplicationRow } from "@/domain/hiring";
import type { Vacancy, PipelineStage } from "@/domain/types";
import { Application } from "./application";

const steps: PipelineStage[][] = [
  ["APPLIED"],
  ["SCREENING", "TECH_ASSESSMENT"],
  ["INTERVIEW"],
  ["OFFER_PENDING", "OFFER_ACCEPTED"],
  ["HIRED", "WITHDRAWN", "REJECTED"],
];
export function Pipeline({ offers = false }: { offers?: boolean }) {
  const [key, setKey] = useState("");
  React.useEffect(
    () => setKey(new URLSearchParams(location.search).get("vacancyId") || ""),
    [],
  );
  const [selected, select] = useState("");
  const [search, query] = useState("");
  const jobs = useQuery({
    queryKey: ["bff", "vacancies", "pipeline"],
    queryFn: () =>
      bffFetch<{ vacancies: Vacancy[] }>("/api/bff/vacancies?view=company"),
  });
  const { data, error } = useQuery({
    queryKey: ["bff", "applications", "pipeline"],
    queryFn: () =>
      bffFetch<{ applications: ApplicationRow[] }>("/api/bff/applications"),
    refetchInterval: 6000,
  });
  const list = (data?.applications || []).filter(
    (a) =>
      (!key || key === a.vacancyId) &&
      (!offers ||
        a.currentStage.startsWith("OFFER") ||
        a.currentStage === "HIRED") &&
      a.candidateName.toLowerCase().includes(search.trim().toLowerCase()),
  );
  const current = list.find((a) => a.applicationId === selected) || list[0];
  return (
    <div className="mx-auto max-w-screen-2xl space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-extrabold">
          {offers ? "Офферы" : "Воронка найма"}
        </h1>
        <div className="flex flex-wrap gap-2">
          <input
            className="field"
            placeholder="Поиск по имени"
            value={search}
            onChange={(e) => query(e.target.value)}
          />
          <select
            className="field max-w-xs"
            value={key}
            onChange={(e) => setKey(e.target.value)}
          >
            <option value="">Все вакансии</option>
            {jobs.data?.vacancies.map((v) => (
              <option key={v.vacancyId} value={v.vacancyId}>
                {v.title}
              </option>
            ))}
          </select>
        </div>
      </div>
      {error ? (
        <p role="alert">{error.message}</p>
      ) : data && !list.length ? (
        <div className="panel muted">
          По выбранным условиям пока нет откликов.
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-5">
          {steps.map((stages, i) => {
            const group = list.filter((a) => stages.includes(a.currentStage));
            return (
              <div
                key={i}
                className="rounded-2xl bg-slate-200/50 p-3 dark:bg-slate-800/60"
              >
                <h2 className="mb-3 flex justify-between text-xs font-bold">
                  {["Новые", "Отбор", "Интервью", "Оффер", "Завершены"][i]}
                  <span className="text-slate-500">{group.length}</span>
                </h2>
                <div className="max-h-52 space-y-2 overflow-auto">
                  {group.map((a) => (
                    <button
                      key={a.applicationId}
                      onClick={() => select(a.applicationId)}
                      className={
                        "w-full rounded-xl border bg-white p-3 text-left shadow-sm dark:bg-slate-900 " +
                        (a === current
                          ? "border-brand-500"
                          : "border-transparent")
                      }
                    >
                      <strong className="block truncate text-sm">
                        {a.candidateName}
                      </strong>
                      <span className="my-1 block truncate text-xs text-slate-500">
                        {a.vacancyTitle}
                      </span>
                      <span className="text-xs font-medium text-brand-600">
                        {PIPELINE_STAGE_LABELS[a.currentStage]}
                      </span>
                    </button>
                  ))}
                </div>
              </div>
            );
          })}
        </div>
      )}
      {current && (
        <Application
          key={current.applicationId}
          id={current.applicationId}
          employer
        />
      )}
    </div>
  );
}
