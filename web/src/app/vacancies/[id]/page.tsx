"use client";
import { ContactRecruiter } from "@/features/contact-recruiter";
import { VacancyExtras } from "@/features/vacancy-extras";
import { isPage } from "@/domain/vacancy-page";
import { VacancyDescription } from "@/components/vacancy-description";
import { useBookmarks } from "@/features/vacancy-bookmarks";
import { experienceLabel, descriptionContent } from "@/domain/vacancy-content";
import { Alert, AlertTitle, AlertDescription } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Button } from "@/components/ui/button";
import { Choice } from "@/components/choice";

import React, { useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  Bookmark,
  Copy,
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
import { CatalogShell } from "@/components/catalog-shell";
import { useAppUi, useSessionQuery } from "@/components/providers";

export default function VacancyDetailsPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const qc = useQueryClient();
  const { openAuthModal, notify } = useAppUi();
  const { data: session } = useSessionQuery();
  const bookmarks = useBookmarks(session?.user?.id);
  function toggleBookmark(id: string) {
    if (!bookmarks.toggle(id))
      notify("Не удалось сохранить вакансию в браузере", "error");
  }

  const [selectedResumeId, setSelectedResumeId] = useState<string>("");
  const [coverLetter, setCoverLetter] = useState("");

  const { data, isLoading } = useQuery<{
    vacancy: Vacancy;
    company?: CompanyProfile;
  }>({
    queryKey: ["bff", "vacancy", params.id, "public"],
    queryFn: () => bffFetch(`/api/bff/vacancies/${params.id}?view=public`),
  });

  const { data: meData } = useQuery<{ profile: CandidateProfile }>({
    queryKey: ["bff", "candidates", "me"],
    enabled: session?.user?.role === "CANDIDATE",
    queryFn: () => bffFetch("/api/bff/candidates/me"),
  });

  const readyResumes = (meData?.profile.resumes ?? []).filter(
    (r) =>
      r.activeVersionId &&
      r.versions.some(
        (v) =>
          v.resumeVersionId === r.activeVersionId &&
          v.status === "RESUME_VERSION_STATUS_READY",
      ),
  );
  const chosenResume = selectedResumeId
    ? readyResumes.find((r) => r.resumeId === selectedResumeId)
    : (readyResumes.find((r) => r.isPrimary) ?? readyResumes[0]);

  const applyMutation = useMutation({
    mutationFn: () =>
      bffFetch<{ application: JobApplication; alreadyApplied?: boolean }>(
        "/api/bff/applications",
        {
          method: "POST",
          json: {
            vacancyId: params.id,
            resumeId: chosenResume?.resumeId,
            resumeVersionId: chosenResume?.activeVersionId,
            coverLetter,
          },
        },
      ),
    onError: (err) => notify(err.message, "error"),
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
    <CatalogShell>
      <main
        className={
          session?.authenticated
            ? "w-full min-w-0 px-4 py-7 sm:px-6 lg:px-8"
            : "mx-auto w-full max-w-6xl px-4 py-7 sm:px-6"
        }
      >
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500 hover:text-brand-600"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Назад в каталог вакансий
        </Link>

        {!isLoading && !vacancy ? (
          <Alert className="mx-auto my-6 max-w-lg">
            <AlertTitle>Вакансия недоступна</AlertTitle>
            <AlertDescription>
              Проверьте ссылку или обновите страницу.
            </AlertDescription>
          </Alert>
        ) : isLoading || !vacancy ? (
          <Skeleton className="mt-4 h-72 rounded-xl" />
        ) : (
          <div className="mt-4 grid grid-cols-1 gap-6 lg:grid-cols-12">
            <div
              className={
                session?.authenticated && session.user?.role !== "CANDIDATE"
                  ? "min-w-0 lg:col-span-12 space-y-6"
                  : "min-w-0 lg:col-span-8 space-y-6"
              }
            >
              <Card className="p-6">
                <div className="flex flex-wrap items-center gap-2">
                  {vacancy.badges.map((b) => (
                    <Badge
                      variant="outline"
                      key={b}
                      className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-xs font-semibold text-emerald-700 dark:text-emerald-300"
                    >
                      {b}
                    </Badge>
                  ))}
                  <Badge
                    variant="outline"
                    className="rounded-full bg-slate-100 dark:bg-slate-800 px-2.5 py-0.5 text-xs font-medium text-slate-600 dark:text-slate-300"
                  >
                    {SENIORITY_LABELS[vacancy.seniority]}
                  </Badge>
                </div>

                <h1 className="mt-3 text-2xl font-semibold text-slate-900 dark:text-white">
                  {vacancy.title}
                </h1>

                <div className="mt-2 flex flex-wrap items-center gap-4 text-xs text-slate-500 dark:text-slate-400">
                  <Link
                    href={"/companies/" + vacancy.companyId}
                    className="inline-flex items-center gap-1.5 font-semibold text-slate-700 hover:underline dark:text-slate-200"
                  >
                    <Building2 className="h-4 w-4 text-brand-600" />
                    {vacancy.companyName}
                  </Link>
                  <span className="inline-flex items-center gap-1">
                    <MapPin className="h-4 w-4" />
                    {vacancy.location} ({WORK_FORMAT_LABELS[vacancy.workFormat]}
                    )
                  </span>
                  <span className="inline-flex items-center gap-1">
                    <Clock className="h-4 w-4" />
                    {experienceLabel(vacancy.requiredExperienceYears)}
                  </span>
                  <span>
                    {
                      {
                        EMPLOYMENT_TYPE_FULL_TIME: "Полная занятость",
                        EMPLOYMENT_TYPE_PART_TIME: "Частичная занятость",
                        EMPLOYMENT_TYPE_INTERNSHIP: "Стажировка",
                        EMPLOYMENT_TYPE_CONTRACT: "Контракт",
                        EMPLOYMENT_TYPE_UNSPECIFIED: "",
                      }[vacancy.employmentType]
                    }
                  </span>
                </div>

                <div className="mt-3 flex flex-wrap gap-1">
                  <Button
                    variant="outline"
                    size="sm"
                    aria-pressed={bookmarks.saved.has(params.id)}
                    onClick={() => toggleBookmark(params.id)}
                  >
                    <Bookmark
                      className={
                        bookmarks.saved.has(params.id) ? "fill-current" : ""
                      }
                    />
                    {bookmarks.saved.has(params.id) ? "Сохранено" : "Сохранить"}
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={async () => {
                      const url =
                        window.location.origin + window.location.pathname;
                      try {
                        await navigator.clipboard.writeText(url);
                        notify("Ссылка скопирована", "success");
                      } catch {
                        window.prompt("Скопируйте ссылку на вакансию", url);
                      }
                    }}
                  >
                    <Copy />
                    Скопировать ссылку
                  </Button>
                </div>
                <div className="mt-5 rounded-xl bg-brand-50/70 dark:bg-brand-950/40 border border-brand-100 dark:border-brand-900 p-4 flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <div className="text-xs font-medium text-slate-500 dark:text-slate-400">
                      Предлагаемая компенсация
                    </div>
                    <div className="text-xl font-semibold text-slate-900 dark:text-white">
                      {comp?.primary}
                    </div>
                  </div>
                  <div className="text-xs font-medium text-brand-700 dark:text-brand-300">
                    {comp?.subtitle}
                  </div>
                </div>

                <div className="mt-6 space-y-5 text-sm text-slate-700 dark:text-slate-300 leading-relaxed">
                  <div>
                    {!descriptionContent(vacancy.description).rich && (
                      <h2 className="mb-2 text-base font-semibold">
                        Описание роли
                      </h2>
                    )}
                    {!isPage(vacancy.description) && (
                      <VacancyDescription value={vacancy.description} />
                    )}
                  </div>

                  {vacancy.responsibilities.length > 0 && (
                    <div>
                      <h2 className="text-base font-semibold text-slate-900 dark:text-white mb-2">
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
                      <h2 className="text-base font-semibold text-slate-900 dark:text-white mb-2">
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
                    <h2 className="text-base font-semibold text-slate-900 dark:text-white mb-2.5">
                      Ключевые навыки
                    </h2>
                    <div className="flex flex-wrap gap-2">
                      {vacancy.skills.map((s) => (
                        <Badge
                          variant="outline"
                          key={s.skillKey}
                          className="rounded-lg bg-slate-100 dark:bg-slate-800 px-3 py-1 text-xs font-semibold text-slate-700 dark:text-slate-200"
                        >
                          {s.displayName}
                        </Badge>
                      ))}
                    </div>
                  </div>
                </div>
              </Card>

              {isPage(vacancy.description) && (
                <VacancyDescription value={vacancy.description} />
              )}
              <VacancyExtras key={vacancy.vacancyId} vacancy={vacancy} />
              {vacancy.pipelineStages.length > 0 && (
                <Card className="p-6">
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
                    Этапы отбора{" "}
                    {vacancy.targetDaysToFill > 0 &&
                      " · " + vacancy.targetDaysToFill + " дн."}
                  </h2>
                  <div className="mt-3 flex flex-wrap items-center gap-2">
                    {vacancy.pipelineStages.map((st, idx) => (
                      <Badge
                        variant="outline"
                        key={st}
                        className="rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-1.5 text-xs font-semibold text-slate-700 dark:text-slate-200"
                      >
                        {st}
                        {idx < vacancy.pipelineStages.length - 1 ? " →" : ""}
                      </Badge>
                    ))}
                  </div>
                </Card>
              )}
            </div>

            {/* Right Apply Card */}
            {(!session?.authenticated ||
              session.user?.role === "CANDIDATE") && (
              <aside className="lg:col-span-4 space-y-4 lg:sticky lg:top-20 lg:self-start">
                <Card className="p-6 space-y-4">
                  <h3 className="text-base font-semibold text-slate-900 dark:text-white">
                    Подать отклик на вакансию
                  </h3>
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    Выберите резюме и при желании добавьте сопроводительное
                    письмо.
                  </p>

                  {session?.user?.role === "CANDIDATE" &&
                    readyResumes.length > 0 && (
                      <div>
                        <Label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                          Версия резюме для отправки
                        </Label>
                        <div className="relative">
                          <FileText className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-brand-600" />
                          <Choice
                            label="Резюме"
                            value={chosenResume?.resumeId ?? ""}
                            onChange={setSelectedResumeId}
                            className="pl-9 text-xs"
                            options={readyResumes.map((r) => ({
                              value: r.resumeId,
                              label:
                                r.title + (r.isPrimary ? " (Основное)" : ""),
                            }))}
                          />
                        </div>
                      </div>
                    )}

                  <div>
                    <Label
                      htmlFor="field-coverLetter"
                      className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5"
                    >
                      Сопроводительное письмо (необязательно)
                    </Label>
                    <Textarea
                      id="field-coverLetter"
                      rows={3}
                      maxLength={4000}
                      value={coverLetter}
                      onChange={(e) => setCoverLetter(e.target.value)}
                      placeholder="Кратко расскажите о релевантном опыте..."
                      className="bg-slate-50 dark:bg-slate-800 p-3 text-xs"
                    />
                  </div>

                  {session?.user?.role === "CANDIDATE" &&
                    !!meData?.profile.resumes.length &&
                    !chosenResume && (
                      <p
                        role="status"
                        className="text-sm text-muted-foreground"
                      >
                        Выберите доступное резюме после завершения проверки
                        файла.
                      </p>
                    )}
                  <Button
                    size="auto"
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
                    disabled={
                      applyMutation.isPending ||
                      (session?.user?.role === "CANDIDATE" &&
                        (!meData ||
                          (!!meData.profile.resumes.length && !chosenResume)))
                    }
                    className="w-full py-3 text-sm"
                  >
                    {applyMutation.isPending
                      ? "Отправка отклика..."
                      : "Откликнуться на вакансию"}
                  </Button>
                  <ContactRecruiter
                    vacancyId={vacancy.vacancyId}
                    title={vacancy.title}
                  />

                  <div className="flex items-start gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3 text-[11px] text-slate-500 dark:text-slate-400">
                    <ShieldCheck className="h-4 w-4 shrink-0 text-emerald-600 mt-0.5" />
                    <span>
                      Ваш отклик получит компания {vacancy.companyName}. Перед
                      отправкой проверьте настройки видимости профиля.
                    </span>
                  </div>
                </Card>
              </aside>
            )}
          </div>
        )}
      </main>
    </CatalogShell>
  );
}
