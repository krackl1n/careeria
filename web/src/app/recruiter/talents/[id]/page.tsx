"use client";

import React, { useState } from "react";
import { useParams } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Briefcase,
  Clock,
  Code2,
  Download,
  Lock,
  Mail,
  MapPin,
  Phone,
  Send,
  Shield,
  ShieldCheck,
  Sparkles,
  Unlock,
  Wallet,
} from "lucide-react";
import type { CandidateProfile, Vacancy } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import {
  formatRubles,
  JOB_SEARCH_STATUS_LABELS,
  SKILL_LEVEL_LABELS,
} from "@/lib/utils";
import { useAppUi } from "@/components/providers";

type CandidateRecruiterView = CandidateProfile & {
  contactsUnlocked: boolean;
  matchScore: number;
  matchedVacancy?: Vacancy;
};

export default function RecruiterCandidateCardPage() {
  const params = useParams<{ id: string }>();
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [selectedVacancyId, setSelectedVacancyId] = useState("vac-go-senior");

  const { data, isLoading } = useQuery<{
    candidate: CandidateRecruiterView;
    vacancies: Vacancy[];
  }>({
    queryKey: ["bff", "candidate-view", params.id, selectedVacancyId],
    queryFn: () =>
      bffFetch(
        `/api/bff/candidates/${params.id}?vacancyId=${selectedVacancyId}`
      ),
  });

  const actionMutation = useMutation({
    mutationFn: (action: "invite_to_vacancy" | "request_contacts") =>
      bffFetch<{ ok: boolean; message: string }>(
        `/api/bff/candidates/${params.id}`,
        {
          method: "POST",
          json: { action, vacancyId: selectedVacancyId },
        }
      ),
    onSuccess: async (res) => {
      await qc.invalidateQueries({
        queryKey: ["bff", "candidate-view", params.id],
      });
      await qc.invalidateQueries({ queryKey: ["bff", "candidates"] });
      notify(res.message, "success");
    },
  });

  if (isLoading || !data?.candidate) {
    return (
      <div className="h-96 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
    );
  }

  const { candidate, vacancies } = data;

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      {/* Top Recruiter Action Bar (Fig 4.16) */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2 text-xs">
          <span className="rounded-md bg-brand-50 dark:bg-brand-950 px-2.5 py-1 font-bold text-brand-700 dark:text-brand-300">
            ВНЕШНИЙ КАНДИДАТ
          </span>
          <span className="text-slate-400">
            ID: {candidate.publicCode} • Роль просмотра: Рекрутер
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <button
            type="button"
            onClick={() =>
              notify("Карточка кандидата экспортирована в PDF без скрытых ПДн", "info")
            }
            className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2 text-xs font-semibold"
          >
            <Download className="h-3.5 w-3.5" />
            Экспорт карточки
          </button>

          <button
            type="button"
            onClick={() => actionMutation.mutate("invite_to_vacancy")}
            disabled={actionMutation.isPending}
            className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2 text-xs font-bold text-white shadow-sm"
          >
            <Send className="h-3.5 w-3.5" />
            Предложить вакансию (Открыть контакт)
          </button>
        </div>
      </div>

      {/* Candidate Header + Vacancy Match Score Ring (Fig 4.16) */}
      <section className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card flex flex-col gap-6 lg:flex-row lg:items-center lg:justify-between">
        <div className="flex items-start gap-4">
          <div className="relative flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl bg-brand-600 text-xl font-extrabold text-white">
            {candidate.initials}
            <span className="absolute -bottom-1 -right-1 h-4 w-4 rounded-full border-2 border-white bg-emerald-500" />
          </div>

          <div className="space-y-1.5">
            <div className="flex flex-wrap items-center gap-2.5">
              <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
                {candidate.contactsUnlocked
                  ? candidate.displayName
                  : `${candidate.givenName} ${candidate.familyName[0]}.`}
              </h1>
              <span className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-xs font-bold text-emerald-700 dark:text-emerald-300">
                • {JOB_SEARCH_STATUS_LABELS[candidate.searchStatus]}
              </span>
            </div>

            <div className="text-sm font-semibold text-slate-700 dark:text-slate-200">
              {candidate.headline} • {candidate.location} • Опыт:{" "}
              {candidate.totalExperienceYears} лет
            </div>

            <div className="flex flex-wrap items-center gap-2 pt-1 text-xs">
              <span className="inline-flex items-center gap-1 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 font-semibold">
                <Wallet className="h-3.5 w-3.5 text-brand-600" />
                {formatRubles(candidate.expectedSalaryNet)} / мес на руки
              </span>
              <span className="inline-flex items-center gap-1 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 font-medium">
                <MapPin className="h-3.5 w-3.5 text-slate-400" />
                Удаленно / Гибрид
              </span>
              <span className="inline-flex items-center gap-1 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 font-medium">
                <Clock className="h-3.5 w-3.5 text-slate-400" />
                Готовность: {candidate.noticePeriodLabel}
              </span>
            </div>
          </div>
        </div>

        {/* Vacancy Match Score Card */}
        <div className="flex flex-wrap items-center gap-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-800/50 p-4">
          <div className="flex h-14 w-14 items-center justify-center rounded-full border-4 border-emerald-500 text-sm font-extrabold text-emerald-700 dark:text-emerald-300">
            {candidate.matchScore}%
          </div>
          <div className="space-y-1">
            <div className="text-xs font-bold text-slate-900 dark:text-white">
              Совпадение с вакансией
            </div>
            <select
              value={selectedVacancyId}
              onChange={(e) => setSelectedVacancyId(e.target.value)}
              className="rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2 py-1 text-xs font-medium max-w-[230px]"
            >
              {vacancies.map((v) => (
                <option key={v.vacancyId} value={v.vacancyId}>
                  {v.title}
                </option>
              ))}
            </select>
          </div>
          <button
            type="button"
            onClick={() =>
              notify("Кандидат добавлен в шорт-лист выбранной вакансии", "success")
            }
            className="rounded-xl bg-brand-600 hover:bg-brand-700 px-3.5 py-2 text-xs font-bold text-white"
          >
            + В шорт-лист вакансии
          </button>
        </div>
      </section>

      {/* Protected Personal Contacts Block (Fig 4.16 — 152-FZ Privacy Shield) */}
      <section className="rounded-2xl border-2 border-brand-200/90 dark:border-brand-900 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2.5">
            {candidate.contactsUnlocked ? (
              <Unlock className="h-5 w-5 text-emerald-600" />
            ) : (
              <Shield className="h-5 w-5 text-brand-600" />
            )}
            <div>
              <h2 className="text-sm font-extrabold text-slate-900 dark:text-white">
                {candidate.contactsUnlocked
                  ? "Прямые контактные данные открыты после взаимного интереса"
                  : "Контактные данные скрыты настройками приватности"}
              </h2>
              <p className="text-xs text-slate-500">
                {candidate.contactsUnlocked
                  ? "Доступ авторизован политикой ReBAC OpenFGA для вашей компании."
                  : "Прямые контакты кандидата будут предоставлены сразу после подтверждения взаимного интереса к вакансии."}
              </p>
            </div>
          </div>

          <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 text-[11px] font-bold text-emerald-700 dark:text-emerald-300">
            <Lock className="h-3 w-3" />
            Безопасный просмотр (152-ФЗ)
          </span>
        </div>

        <div className="grid grid-cols-1 gap-3.5 md:grid-cols-3">
          <div className="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4">
            <div className="flex items-center justify-between text-[11px] font-bold uppercase text-slate-400">
              <span className="inline-flex items-center gap-1">
                <Phone className="h-3.5 w-3.5" /> Телефон
              </span>
              <span className="rounded bg-slate-200/70 dark:bg-slate-700 px-1.5 py-0.5 text-[10px] text-slate-600 dark:text-slate-300">
                {candidate.contactsUnlocked ? "Открыто" : "[Скрыто]"}
              </span>
            </div>
            <div className="mt-2 font-mono text-sm font-extrabold text-slate-900 dark:text-white">
              {candidate.phone}
            </div>
            <div className="mt-1 text-[11px] text-emerald-600">
              ✓ Верифицирован по SMS (OTP)
            </div>
          </div>

          <div className="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4">
            <div className="flex items-center justify-between text-[11px] font-bold uppercase text-slate-400">
              <span className="inline-flex items-center gap-1">
                <Mail className="h-3.5 w-3.5" /> Личный Email
              </span>
              <span className="rounded bg-slate-200/70 dark:bg-slate-700 px-1.5 py-0.5 text-[10px] text-slate-600 dark:text-slate-300">
                {candidate.contactsUnlocked ? "Открыто" : "[Скрыто]"}
              </span>
            </div>
            <div className="mt-2 font-mono text-sm font-extrabold text-slate-900 dark:text-white">
              {candidate.email}
            </div>
            <div className="mt-1 text-[11px] text-emerald-600">
              ✓ Доменная зона подтверждена
            </div>
          </div>

          <div className="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4">
            <div className="flex items-center justify-between text-[11px] font-bold uppercase text-slate-400">
              <span className="inline-flex items-center gap-1">
                <Code2 className="h-3.5 w-3.5" /> Telegram / GitHub
              </span>
              <span className="rounded bg-brand-50 dark:bg-brand-950 px-1.5 py-0.5 text-[10px] text-brand-600 dark:text-brand-300">
                {candidate.contactsUnlocked ? "Открыто" : "После отклика"}
              </span>
            </div>
            <div className="mt-2 font-mono text-xs font-extrabold text-slate-900 dark:text-white truncate">
              {candidate.telegram} / {candidate.github}
            </div>
            <div className="mt-1 text-[11px] text-slate-500">
              Разблокировка при принятии инвайта
            </div>
          </div>
        </div>

        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between border-t border-slate-100 dark:border-slate-800 pt-3.5">
          <p className="text-[11px] text-slate-500 max-w-xl leading-relaxed">
            В соответствии с настройками приватности кандидата и Федеральным законом № 152-ФЗ «О персональных данных», прямые контактные данные станут доступны после подтверждения приглашения или встречного отклика.
          </p>

          <div className="flex flex-wrap items-center gap-2 shrink-0">
            <button
              type="button"
              onClick={() => actionMutation.mutate("request_contacts")}
              className="rounded-xl border border-slate-200 dark:border-slate-700 px-3.5 py-2 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800"
            >
              Запросить прямые контакты
            </button>
            <button
              type="button"
              onClick={() => actionMutation.mutate("invite_to_vacancy")}
              className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2 text-xs font-bold text-white shadow-sm"
            >
              <Send className="h-3.5 w-3.5" />
              Отправить инвайт на вакансию
            </button>
          </div>
        </div>
      </section>

      {/* Bottom 2-column Screening Grid: Verified Skills + Experience (Fig 4.16) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <section className="lg:col-span-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="flex items-center gap-2 text-sm font-extrabold">
              <Sparkles className="h-4 w-4 text-brand-600" />
              Ключевые навыки и подтвержденный стек
            </h2>
            <span className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-semibold">
              {candidate.skills.length} ключевых
            </span>
          </div>

          <div className="space-y-2.5">
            {candidate.skills.map((sk) => (
              <div
                key={sk.skillKey}
                className="flex items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5"
              >
                <div>
                  <div className="text-xs font-bold text-slate-900 dark:text-white">
                    {sk.displayName}
                  </div>
                  <div className="text-[11px] text-slate-500">
                    {sk.years ? `${sk.years} лет коммерческого опыта` : "Подтверждённый навык"}
                  </div>
                </div>
                <span className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300 shrink-0">
                  <ShieldCheck className="inline h-3 w-3 mr-0.5" />
                  {SKILL_LEVEL_LABELS[sk.selfAssessedLevel]}
                  {sk.verifiedScore ? ` (Тест ${sk.verifiedScore}/100)` : ""}
                </span>
              </div>
            ))}
          </div>
        </section>

        <section className="lg:col-span-7 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-5">
          <div className="flex items-center justify-between">
            <h2 className="flex items-center gap-2 text-sm font-extrabold">
              <Briefcase className="h-4 w-4 text-brand-600" />
              Опыт работы и Образование (Для скрининга)
            </h2>
            <span className="text-xs text-slate-400">
              Общий стаж: {candidate.totalExperienceYears} лет
            </span>
          </div>

          <div className="space-y-5">
            {candidate.experiences.map((exp) => (
              <div
                key={exp.experienceId}
                className="border-l-2 border-brand-500 pl-4 space-y-1.5"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="text-sm font-bold text-slate-900 dark:text-white">
                    {exp.title}
                  </div>
                  <span className="text-xs font-semibold text-slate-500">
                    {exp.startedOn.year} – {exp.endedOn ? exp.endedOn.year : "н. в."}
                  </span>
                </div>
                <div className="text-xs font-semibold text-brand-600">
                  {exp.companyName}
                  {exp.companySubtitle ? ` • ${exp.companySubtitle}` : ""}
                </div>
                <p className="text-xs leading-relaxed text-slate-600 dark:text-slate-300">
                  {exp.description}
                </p>
              </div>
            ))}
          </div>

          {/* Employment Preferences Grid */}
          <div className="border-t border-slate-100 dark:border-slate-800 pt-4">
            <h3 className="text-xs font-extrabold uppercase tracking-wider text-slate-400 mb-3">
              Параметры занятости и условия
            </h3>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 text-xs">
              <div className="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3">
                <div className="text-slate-400">Желаемый формат</div>
                <div className="mt-0.5 font-bold">Удаленная работа (РФ) / Гибрид</div>
              </div>
              <div className="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3">
                <div className="text-slate-400">Ожидания по доходу</div>
                <div className="mt-0.5 font-bold">
                  {formatRubles(candidate.expectedSalaryNet)} net (ТК РФ)
                </div>
              </div>
              <div className="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3">
                <div className="text-slate-400">Срок выхода на работу</div>
                <div className="mt-0.5 font-bold">{candidate.noticePeriodLabel}</div>
              </div>
              <div className="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3">
                <div className="text-slate-400">Иностранные языки</div>
                <div className="mt-0.5 font-bold">{candidate.englishLevel}</div>
              </div>
            </div>
          </div>
        </section>
      </div>
    </div>
  );
}
