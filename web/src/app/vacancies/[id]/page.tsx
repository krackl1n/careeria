"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  Building2,
  CheckCircle2,
  Clock,
  FileText,
  MapPin,
  ShieldCheck,
  Sparkles,
} from "lucide-react";
import type {
  CandidateProfile,
  CompanyProfile,
  JobApplication,
  Vacancy,
} from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import {
  formatCompensation,
  SENIORITY_LABELS,
  WORK_FORMAT_LABELS,
} from "@/lib/utils";
import { PublicHeader } from "@/components/public-header";
import { useAppUi, useSessionQuery } from "@/components/providers";

export default function VacancyDetailsPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const qc = useQueryClient();
  const { openAuthModal, notify } = useAppUi();
  const { data: session } = useSessionQuery();

  const [selectedResumeId, setSelectedResumeId] = useState<string>("");
  const [coverLetter, setCoverLetter] = useState("");

  const { data, isLoading } = useQuery<{
    vacancy: Vacancy;
    company?: CompanyProfile;
  }>({
    queryKey: ["bff", "vacancy", params.id],
    queryFn: () => bffFetch(`/api/bff/vacancies/${params.id}`),
  });

  const { data: meData } = useQuery<{ profile: CandidateProfile }>({
    queryKey: ["bff", "candidates", "me"],
    queryFn: () => bffFetch("/api/bff/candidates/me"),
    enabled: session?.user?.role === "CANDIDATE",
  });

  const applyMutation = useMutation({
    mutationFn: () =>
      bffFetch<{ application: JobApplication; alreadyApplied?: boolean }>(
        "/api/bff/applications",
        {
          method: "POST",
          json: {
            vacancyId: params.id,
            resumeId: selectedResumeId || undefined,
            coverLetter,
          },
        },
      ),
    onError: (e) => notify(e.message, "error"),
    onSuccess: async (res) => {
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify(
        res.alreadyApplied
          ? "Открываем ваш существующий отклик по этой вакансии"
          : "Отклик отправлен",
        "success",
      );
      router.push(`/candidate/applications/${res.application.applicationId}`);
    },
  });

  const vacancy = data?.vacancy;
  const comp = vacancy ? formatCompensation(vacancy.compensation) : null;

  return (
    <div className="min-h-screen bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />

      <main className="mx-auto max-w-6xl px-4 py-7 sm:px-6">
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500 hover:text-brand-600"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Назад в каталог вакансий
        </Link>

        {isLoading || !vacancy ? (
          <div className="mt-4 h-72 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
        ) : (
          <div className="mt-4 grid grid-cols-1 gap-6 lg:grid-cols-12">
            <div className="lg:col-span-8 space-y-6">
              <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card">
                <div className="flex flex-wrap items-center gap-2">
                  {vacancy.badges.map((b) => (
                    <span
                      key={b}
                      className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-xs font-semibold text-emerald-700 dark:text-emerald-300"
                    >
                      {b}
                    </span>
                  ))}
                  <span className="rounded-full bg-slate-100 dark:bg-slate-800 px-2.5 py-0.5 text-xs font-medium text-slate-600 dark:text-slate-300">
                    {SENIORITY_LABELS[vacancy.seniority]}
                  </span>
                </div>

                <h1 className="mt-3 text-2xl font-extrabold text-slate-900 dark:text-white">
                  {vacancy.title}
                </h1>

                <div className="mt-2 flex flex-wrap items-center gap-4 text-xs text-slate-500 dark:text-slate-400">
                  <span className="inline-flex items-center gap-1.5 font-semibold text-slate-700 dark:text-slate-200">
                    <Building2 className="h-4 w-4 text-brand-600" />
                    {vacancy.companyName}
                  </span>
                  <span className="inline-flex items-center gap-1">
                    <MapPin className="h-4 w-4" />
                    {vacancy.location} ({WORK_FORMAT_LABELS[vacancy.workFormat]}
                    )
                  </span>
                  <span className="inline-flex items-center gap-1">
                    <Clock className="h-4 w-4" />
                    {vacancy.department}
                  </span>
                </div>

                <div className="mt-5 rounded-xl bg-brand-50/70 dark:bg-brand-950/40 border border-brand-100 dark:border-brand-900 p-4 flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <div className="text-xs font-medium text-slate-500 dark:text-slate-400">
                      Предлагаемая компенсация
                    </div>
                    <div className="text-xl font-extrabold text-slate-900 dark:text-white">
                      {comp?.primary}
                    </div>
                  </div>
                  <div className="text-xs font-medium text-brand-700 dark:text-brand-300">
                    {comp?.subtitle}
                  </div>
                </div>

                <div className="mt-6 space-y-5 text-sm text-slate-700 dark:text-slate-300 leading-relaxed">
                  <div>
                    <h2 className="text-base font-bold text-slate-900 dark:text-white mb-2">
                      Описание роли
                    </h2>
                    <p>{vacancy.description}</p>
                  </div>

                  {vacancy.responsibilities.length > 0 && (
                    <div>
                      <h2 className="text-base font-bold text-slate-900 dark:text-white mb-2">
                        Обязанности и инженерные задачи
                      </h2>
                      <ul className="space-y-2">
                        {vacancy.responsibilities.map((item, idx) => (
                          <li key={idx} className="flex items-start gap-2.5">
                            <CheckCircle2 className="h-4 w-4 shrink-0 text-brand-600 mt-0.5" />
                            <span>{item}</span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}

                  {vacancy.conditions.length > 0 && (
                    <div>
                      <h2 className="text-base font-bold text-slate-900 dark:text-white mb-2">
                        Условия и корпоративный пакет
                      </h2>
                      <ul className="space-y-2">
                        {vacancy.conditions.map((item, idx) => (
                          <li key={idx} className="flex items-start gap-2.5">
                            <Sparkles className="h-4 w-4 shrink-0 text-emerald-600 mt-0.5" />
                            <span>{item}</span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}

                  <div>
                    <h2 className="text-base font-bold text-slate-900 dark:text-white mb-2.5">
                      Ключевые навыки
                    </h2>
                    <div className="flex flex-wrap gap-2">
                      {vacancy.skills.map((s) => (
                        <span
                          key={s.skillKey}
                          className="rounded-lg bg-slate-100 dark:bg-slate-800 px-3 py-1 text-xs font-semibold text-slate-700 dark:text-slate-200"
                        >
                          {s.displayName}
                        </span>
                      ))}
                    </div>
                  </div>
                </div>
              </div>

              {/* Pipeline transparency block */}
              <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card">
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  Этапы найма
                </h2>
                <div className="mt-3 flex flex-wrap items-center gap-2">
                  {vacancy.pipelineStages.map((st, idx) => (
                    <span
                      key={st}
                      className="rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-1.5 text-xs font-semibold text-slate-700 dark:text-slate-200"
                    >
                      {st}
                      {idx < vacancy.pipelineStages.length - 1 ? " →" : ""}
                    </span>
                  ))}
                </div>
              </div>
            </div>

            {/* Right Apply Card */}
            <aside className="lg:col-span-4 space-y-4">
              <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4">
                <h3 className="text-base font-bold text-slate-900 dark:text-white">
                  Подать отклик на вакансию
                </h3>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Можно прикрепить готовое резюме, если профиль открыт для
                  рекрутеров. Доступ к файлу сохранится, пока профиль открыт и
                  резюме активно.
                </p>

                {meData?.profile?.resumes &&
                  meData.profile.resumes.length > 0 && (
                    <div>
                      <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                        Версия резюме для отправки
                      </label>
                      <div className="relative">
                        <FileText className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-brand-600" />
                        <select
                          value={selectedResumeId}
                          onChange={(e) => setSelectedResumeId(e.target.value)}
                          className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 py-2 pl-9 pr-3 text-xs font-medium"
                        >
                          <option value="">Без файла</option>
                          {meData.profile.resumes
                            .filter((r) => r.activeVersionId)
                            .map((r) => (
                              <option key={r.resumeId} value={r.resumeId}>
                                {r.title} {r.isPrimary ? "(Основное)" : ""}
                              </option>
                            ))}
                        </select>
                      </div>
                    </div>
                  )}

                <div>
                  <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                    Сопроводительное письмо (необязательно)
                  </label>
                  <textarea
                    rows={3}
                    value={coverLetter}
                    onChange={(e) => setCoverLetter(e.target.value)}
                    placeholder="Кратко расскажите о релевантном опыте..."
                    className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-3 text-xs focus:border-brand-600 focus:outline-none"
                  />
                </div>

                <button
                  type="button"
                  onClick={() => {
                    if (!session?.authenticated) {
                      openAuthModal(
                        "CANDIDATE",
                        `/vacancies/${vacancy.vacancyId}`,
                      );
                      return;
                    }
                    applyMutation.mutate();
                  }}
                  disabled={applyMutation.isPending}
                  className="w-full rounded-xl bg-brand-600 hover:bg-brand-700 py-3 text-sm font-semibold text-white shadow-sm transition"
                >
                  {applyMutation.isPending
                    ? "Отправка отклика..."
                    : "Откликнуться на вакансию"}
                </button>

                <div className="flex items-start gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3 text-[11px] text-slate-500 dark:text-slate-400">
                  <ShieldCheck className="h-4 w-4 shrink-0 text-emerald-600 mt-0.5" />
                  <span>После отклика появится чат с работодателем.</span>
                </div>
              </div>
            </aside>
          </div>
        )}
      </main>
    </div>
  );
}
