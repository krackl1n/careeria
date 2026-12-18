"use client";
import { Alert, AlertTitle, AlertDescription } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Choice } from "@/components/choice";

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
import { useAppUi, useSessionQuery } from "@/components/providers";

type CandidateRecruiterView = CandidateProfile & {
  contactsUnlocked: boolean;
  shortlisted: boolean;
  matchScore: number;
  matchedVacancy?: Vacancy;
};

export default function RecruiterCandidateCardPage() {
  const params = useParams<{ id: string }>();
  const qc = useQueryClient();
  const { data: session } = useSessionQuery();
  const canRecruit = session?.user?.role === "RECRUITER";
  const { notify } = useAppUi();
  const [selectedVacancyId, setSelectedVacancyId] = useState("vac-go-senior");

  const { data, isLoading } = useQuery<{
    candidate: CandidateRecruiterView;
    vacancies: Vacancy[];
  }>({
    queryKey: [
      "bff",
      "candidate-view",
      params.id,
      selectedVacancyId,
      session?.user?.id,
    ],
    queryFn: () =>
      bffFetch(
        `/api/bff/candidates/${params.id}?preview=employer&vacancyId=${selectedVacancyId}`,
      ),
  });

  if (
    data?.vacancies.length &&
    !data.vacancies.some((v) => v.vacancyId === selectedVacancyId)
  )
    setSelectedVacancyId(data.vacancies[0].vacancyId);

  const actionMutation = useMutation({
    mutationFn: (
      action:
        | "invite_to_vacancy"
        | "request_contacts"
        | "shortlist"
        | "remove_shortlist",
    ) =>
      bffFetch<{ ok: boolean; message: string }>(
        `/api/bff/candidates/${params.id}`,
        {
          method: "POST",
          json: { action, vacancyId: selectedVacancyId },
        },
      ),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async (res) => {
      await qc.invalidateQueries({
        queryKey: ["bff", "candidate-view", params.id],
      });
      await qc.invalidateQueries({ queryKey: ["bff", "candidates"] });
      notify(res.message, "success");
    },
  });

  if (!isLoading && !data?.candidate)
    return (
      <Alert className="mx-auto my-6 max-w-lg">
        <AlertTitle>Не удалось загрузить данные</AlertTitle>
        <AlertDescription>
          Проверьте ссылку или обновите страницу.
        </AlertDescription>
      </Alert>
    );
  if (isLoading || !data?.candidate) {
    return <Skeleton className="h-96 rounded-xl" />;
  }

  const { candidate, vacancies } = data;

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      {/* Top Recruiter Action Bar (Fig 4.16) */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2 text-xs">
          <Badge
            variant="outline"
            className="rounded-md bg-brand-50 dark:bg-brand-950 px-2.5 py-1 font-semibold text-brand-700 dark:text-brand-300"
          >
            ВНЕШНИЙ КАНДИДАТ
          </Badge>
          <span className="text-slate-400">
            ID: {candidate.publicCode} • Просмотр работодателем
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <Button
            variant="outline"
            size="auto"
            type="button"
            onClick={() => window.print()}
            className="gap-1.5 px-3.5 py-2 text-xs"
          >
            <Download className="h-3.5 w-3.5" />
            Распечатать карточку
          </Button>

          {canRecruit && (
            <Button
              size="auto"
              type="button"
              disabled={
                actionMutation.isPending ||
                !vacancies.some((v) => v.vacancyId === selectedVacancyId)
              }
              onClick={() => actionMutation.mutate("invite_to_vacancy")}
              className="gap-1.5 px-4 py-2 text-xs"
            >
              <Send className="h-3.5 w-3.5" />
              Предложить вакансию
            </Button>
          )}
        </div>
      </div>

      {/* Candidate Header + Vacancy Match Score Ring (Fig 4.16) */}
      <Card
        asChild
        className="p-6 flex flex-col gap-6 lg:flex-row lg:items-center lg:justify-between"
      >
        <section>
          <div className="flex items-start gap-4">
            <div className="relative flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl bg-brand-600 text-xl font-semibold text-white">
              {candidate.initials}
              <span className="absolute -bottom-1 -right-1 h-4 w-4 rounded-full border-2 border-white bg-emerald-500" />
            </div>

            <div className="space-y-1.5">
              <div className="flex flex-wrap items-center gap-2.5">
                <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
                  {candidate.contactsUnlocked
                    ? candidate.displayName
                    : `${candidate.givenName} ${candidate.familyName[0]}.`}
                </h1>
                <Badge
                  variant="outline"
                  className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-xs font-semibold text-emerald-700 dark:text-emerald-300"
                >
                  • {JOB_SEARCH_STATUS_LABELS[candidate.searchStatus]}
                </Badge>
              </div>

              <div className="text-sm font-semibold text-slate-700 dark:text-slate-200">
                {candidate.headline} • {candidate.location} • Опыт:{" "}
                {candidate.totalExperienceYears} лет
              </div>

              <div className="flex flex-wrap items-center gap-2 pt-1 text-xs">
                <Badge
                  variant="outline"
                  className="inline-flex items-center gap-1 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 font-semibold"
                >
                  <Wallet className="h-3.5 w-3.5 text-brand-600" />
                  {formatRubles(candidate.expectedSalaryNet)} / мес на руки
                </Badge>
                <Badge
                  variant="outline"
                  className="inline-flex items-center gap-1 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 font-medium"
                >
                  <MapPin className="h-3.5 w-3.5 text-slate-400" />
                  Удаленно / Гибрид
                </Badge>
                <Badge
                  variant="outline"
                  className="inline-flex items-center gap-1 rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 font-medium"
                >
                  <Clock className="h-3.5 w-3.5 text-slate-400" />
                  Готовность: {candidate.noticePeriodLabel}
                </Badge>
              </div>
            </div>
          </div>

          {/* Vacancy Match Score Card */}
          {canRecruit && (
            <div className="flex flex-wrap items-center gap-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-800/50 p-4">
              <div className="flex h-14 w-14 items-center justify-center rounded-full border-4 border-emerald-500 text-sm font-semibold text-emerald-700 dark:text-emerald-300">
                {candidate.matchScore}%
              </div>
              <div className="space-y-1">
                <div className="text-xs font-semibold text-slate-900 dark:text-white">
                  Совпадение с вакансией
                </div>
                <Choice
                  label="Вакансия для сравнения"
                  value={selectedVacancyId}
                  onChange={setSelectedVacancyId}
                  className="max-w-56 text-xs"
                  options={vacancies.map((v) => ({
                    value: v.vacancyId,
                    label: v.title,
                  }))}
                />
              </div>
              <Button
                size="auto"
                type="button"
                disabled={
                  actionMutation.isPending ||
                  !vacancies.some((v) => v.vacancyId === selectedVacancyId)
                }
                onClick={() =>
                  actionMutation.mutate(
                    candidate.shortlisted ? "remove_shortlist" : "shortlist",
                  )
                }
                className="px-3.5 py-2 text-xs"
              >
                {candidate.shortlisted
                  ? "Убрать из шорт-листа"
                  : "+ В шорт-лист вакансии"}
              </Button>
            </div>
          )}
        </section>
      </Card>

      {/* Protected Personal Contacts Block (Fig 4.16 — 152-FZ Privacy Shield) */}
      <Card
        asChild
        className="border-2 border-brand-200/90 dark:border-brand-900 p-6 space-y-4"
      >
        <section>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2.5">
              {candidate.contactsUnlocked ? (
                <Unlock className="h-5 w-5 text-emerald-600" />
              ) : (
                <Shield className="h-5 w-5 text-brand-600" />
              )}
              <div>
                <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
                  {candidate.contactsUnlocked
                    ? "Контактные данные открыты"
                    : "Контактные данные скрыты настройками приватности"}
                </h2>
                <p className="text-xs text-slate-500">
                  {candidate.contactsUnlocked
                    ? "Контакты доступны вашей компании."
                    : "Прямые контакты кандидата будут предоставлены сразу после подтверждения взаимного интереса к вакансии."}
                </p>
              </div>
            </div>

            <Badge
              variant="outline"
              className="inline-flex items-center gap-1 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300"
            >
              <Lock className="h-3 w-3" />
              Безопасный просмотр
            </Badge>
          </div>

          <div className="grid grid-cols-1 gap-3.5 md:grid-cols-3">
            <div className="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4">
              <div className="flex items-center justify-between text-[11px] font-semibold uppercase text-slate-400">
                <span className="inline-flex items-center gap-1">
                  <Phone className="h-3.5 w-3.5" /> Телефон
                </span>
                <Badge
                  variant="outline"
                  className="rounded bg-slate-200/70 dark:bg-slate-700 px-1.5 py-0.5 text-[10px] text-slate-600 dark:text-slate-300"
                >
                  {candidate.contactsUnlocked ? "Открыто" : "[Скрыто]"}
                </Badge>
              </div>
              <div className="mt-2 font-mono text-sm font-semibold text-slate-900 dark:text-white">
                {candidate.phone}
              </div>
              <div className="mt-1 text-[11px] text-emerald-600">
                ✓ Верифицирован по SMS (OTP)
              </div>
            </div>

            <div className="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4">
              <div className="flex items-center justify-between text-[11px] font-semibold uppercase text-slate-400">
                <span className="inline-flex items-center gap-1">
                  <Mail className="h-3.5 w-3.5" /> Личный Email
                </span>
                <Badge
                  variant="outline"
                  className="rounded bg-slate-200/70 dark:bg-slate-700 px-1.5 py-0.5 text-[10px] text-slate-600 dark:text-slate-300"
                >
                  {candidate.contactsUnlocked ? "Открыто" : "[Скрыто]"}
                </Badge>
              </div>
              <div className="mt-2 font-mono text-sm font-semibold text-slate-900 dark:text-white">
                {candidate.email}
              </div>
              <div className="mt-1 text-[11px] text-emerald-600">
                ✓ Доменная зона подтверждена
              </div>
            </div>

            <div className="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4">
              <div className="flex items-center justify-between text-[11px] font-semibold uppercase text-slate-400">
                <span className="inline-flex items-center gap-1">
                  <Code2 className="h-3.5 w-3.5" /> Telegram / GitHub
                </span>
                <Badge
                  variant="outline"
                  className="rounded bg-brand-50 dark:bg-brand-950 px-1.5 py-0.5 text-[10px] text-brand-600 dark:text-brand-300"
                >
                  {candidate.contactsUnlocked ? "Открыто" : "После отклика"}
                </Badge>
              </div>
              <div className="mt-2 font-mono text-xs font-semibold text-slate-900 dark:text-white truncate">
                {candidate.telegram} / {candidate.github}
              </div>
              <div className="mt-1 text-[11px] text-slate-500">
                {!candidate.contactsUnlocked && "После согласия или отклика"}
              </div>
            </div>
          </div>

          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between border-t border-slate-100 dark:border-slate-800 pt-3.5">
            {!candidate.contactsUnlocked && (
              <p className="text-xs text-muted-foreground">
                Телефон, почта и профили станут доступны после согласия
                кандидата или его отклика.
              </p>
            )}
            {canRecruit && (
              <div className="flex flex-wrap items-center gap-2 shrink-0">
                {!candidate.contactsUnlocked && (
                  <Button
                    variant="plain"
                    size="auto"
                    type="button"
                    onClick={() => actionMutation.mutate("request_contacts")}
                    className="rounded-xl border border-slate-200 dark:border-slate-700 px-3.5 py-2 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800"
                  >
                    Запросить прямые контакты
                  </Button>
                )}
                <Button
                  size="auto"
                  type="button"
                  disabled={
                    actionMutation.isPending ||
                    !vacancies.some((v) => v.vacancyId === selectedVacancyId)
                  }
                  onClick={() => actionMutation.mutate("invite_to_vacancy")}
                  className="gap-1.5 px-4 py-2 text-xs"
                >
                  <Send className="h-3.5 w-3.5" />
                  Предложить вакансию
                </Button>
              </div>
            )}
          </div>
        </section>
      </Card>

      {/* Bottom 2-column Screening Grid: Verified Skills + Experience (Fig 4.16) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <Card asChild className="lg:col-span-5 p-6 space-y-4">
          <section>
            <div className="flex items-center justify-between">
              <h2 className="flex items-center gap-2 text-sm font-semibold">
                <Sparkles className="h-4 w-4 text-brand-600" />
                Ключевые навыки и подтвержденный стек
              </h2>
              <Badge
                variant="outline"
                className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-semibold"
              >
                {candidate.skills.length} ключевых
              </Badge>
            </div>

            <div className="space-y-2.5">
              {candidate.skills.map((sk) => (
                <div
                  key={sk.skillKey}
                  className="flex items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5"
                >
                  <div>
                    <div className="text-xs font-semibold text-slate-900 dark:text-white">
                      {sk.displayName}
                    </div>
                    <div className="text-[11px] text-slate-500">
                      {sk.years
                        ? `${sk.years} лет коммерческого опыта`
                        : "Подтверждённый навык"}
                    </div>
                  </div>
                  <Badge
                    variant="outline"
                    className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-[10px] font-semibold text-emerald-700 dark:text-emerald-300 shrink-0"
                  >
                    <ShieldCheck className="inline h-3 w-3 mr-0.5" />
                    {SKILL_LEVEL_LABELS[sk.selfAssessedLevel]}
                    {sk.verifiedScore ? ` (Тест ${sk.verifiedScore}/100)` : ""}
                  </Badge>
                </div>
              ))}
            </div>
          </section>
        </Card>

        <Card asChild className="lg:col-span-7 p-6 space-y-5">
          <section>
            <div className="flex items-center justify-between">
              <h2 className="flex items-center gap-2 text-sm font-semibold">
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
                    <div className="text-sm font-semibold text-slate-900 dark:text-white">
                      {exp.title}
                    </div>
                    <span className="text-xs font-semibold text-slate-500">
                      {exp.startedOn.year} –{" "}
                      {exp.endedOn ? exp.endedOn.year : "н. в."}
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
              <h3 className="text-xs font-semibold  text-slate-400 mb-3">
                Параметры занятости и условия
              </h3>
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 text-xs">
                <div className="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3">
                  <div className="text-slate-400">Желаемый формат</div>
                  <div className="mt-0.5 font-semibold">
                    Удаленная работа (РФ) / Гибрид
                  </div>
                </div>
                <div className="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3">
                  <div className="text-slate-400">Ожидания по доходу</div>
                  <div className="mt-0.5 font-semibold">
                    {formatRubles(candidate.expectedSalaryNet)} net (ТК РФ)
                  </div>
                </div>
                <div className="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3">
                  <div className="text-slate-400">Срок выхода на работу</div>
                  <div className="mt-0.5 font-semibold">
                    {candidate.noticePeriodLabel}
                  </div>
                </div>
                <div className="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3">
                  <div className="text-slate-400">Иностранные языки</div>
                  <div className="mt-0.5 font-semibold">
                    {candidate.englishLevel}
                  </div>
                </div>
              </div>
            </div>
          </section>
        </Card>
      </div>
    </div>
  );
}
