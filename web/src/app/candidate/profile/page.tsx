"use client";
import { useWatch } from "react-hook-form";
import { Alert, AlertTitle, AlertDescription } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Controller } from "react-hook-form";
import { Choice } from "@/components/choice";
import { Progress } from "@/components/ui/progress";
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog";

import React, { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Briefcase,
  CloudUpload,
  Download,
  Eye,
  FileText,
  GraduationCap,
  Lock,
  Pencil,
  Plus,
  Save,
  ShieldCheck,
  Trash2,
  X,
} from "lucide-react";
import { calculateProfileCompleteness } from "@/domain/policies";
import {
  addExperienceSchema,
  addSkillSchema,
  candidateProfileUpdateSchema,
  type AddExperienceValues,
  type AddSkillValues,
  type CandidateProfileUpdateValues,
} from "@/domain/schemas";
import type { CandidateProfile, JobSearchStatus } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, formatBytes, formatRubles, SKILL_LEVEL_LABELS } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function CandidateProfilePage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const [editingHeader, setEditingHeader] = useState(false);
  const [skillModalOpen, setSkillModalOpen] = useState(false);
  const [expModalOpen, setExpModalOpen] = useState(false);
  const [dragActive, setDragActive] = useState(false);

  const { data, isLoading } = useQuery<{ profile: CandidateProfile }>({
    queryKey: ["bff", "candidates", "me"],
    queryFn: () => bffFetch("/api/bff/candidates/me"),
  });

  const profile = data?.profile;

  const form = useForm<
    import("zod").input<typeof candidateProfileUpdateSchema>,
    unknown,
    CandidateProfileUpdateValues
  >({
    resolver: zodResolver(candidateProfileUpdateSchema),
    defaultValues: {
      displayName: "",
      headline: "",
      location: "",
      expectedSalaryNet: 0,
      about: "",
      searchStatus: "JOB_SEARCH_STATUS_NOT_LOOKING",
      visibility: "PROFILE_VISIBILITY_PRIVATE",
      contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
    },
  });

  useEffect(() => {
    if (profile) {
      form.reset({
        displayName: profile.displayName,
        headline: profile.headline,
        location: profile.location,
        expectedSalaryNet: profile.expectedSalaryNet,
        about: profile.about,
        searchStatus:
          profile.searchStatus === "JOB_SEARCH_STATUS_UNSPECIFIED"
            ? "JOB_SEARCH_STATUS_OPEN_TO_WORK"
            : profile.searchStatus,
        visibility:
          profile.visibility === "PROFILE_VISIBILITY_UNSPECIFIED"
            ? "PROFILE_VISIBILITY_PRIVATE"
            : profile.visibility,
        contactVisibility:
          profile.contactVisibility === "CONTACT_VISIBILITY_UNSPECIFIED"
            ? "CONTACT_VISIBILITY_HIDDEN"
            : profile.contactVisibility,
      });
    }
  }, [profile, form]);

  const currentSearchStatus = useWatch({
    control: form.control,
    name: "searchStatus",
  });
  const currentContactVisibility = useWatch({
    control: form.control,
    name: "contactVisibility",
  });
  const currentVisibility = useWatch({
    control: form.control,
    name: "visibility",
  });
  const skillForm = useForm<
    import("zod").input<typeof addSkillSchema>,
    unknown,
    AddSkillValues
  >({
    resolver: zodResolver(addSkillSchema),
    defaultValues: {
      displayName: "",
      selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
      years: 3,
      subTags: "",
    },
  });

  const expForm = useForm<
    import("zod").input<typeof addExperienceSchema>,
    unknown,
    AddExperienceValues
  >({
    resolver: zodResolver(addExperienceSchema),
    defaultValues: {
      title: "",
      companyName: "",
      startYear: 2024,
      description: "",
      tags: "",
    },
  });

  const saveProfileMutation = useMutation({
    mutationFn: (values: CandidateProfileUpdateValues) =>
      bffFetch<{ profile: CandidateProfile }>("/api/bff/candidates/me", {
        method: "PATCH",
        json: values,
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "candidates"] });
      setEditingHeader(false);
      notify("Изменения профиля и настроек приватности сохранены", "success");
    },
    onError: (err) => notify(err.message, "error"),
  });

  const profileActionMutation = useMutation({
    mutationFn: (payload: Record<string, unknown>) => {
      if (payload.file instanceof File) {
        const body = new FormData();
        body.append("file", payload.file);
        return bffFetch<{ profile: CandidateProfile }>(
          "/api/bff/candidates/me",
          { method: "POST", body },
        );
      }
      return bffFetch<{ profile: CandidateProfile }>("/api/bff/candidates/me", {
        method: "POST",
        json: payload,
      });
    },
    onSuccess: async (_res, vars) => {
      await qc.invalidateQueries({ queryKey: ["bff", "candidates"] });
      if (vars.action === "hide_contacts" || vars.action === "set_visibility") {
        notify("Настройки видимости сохранены", "success");
      } else if (vars.action === "upload_resume") {
        notify("Резюме загружено", "success");
      } else if (vars.action === "set_primary_resume") {
        notify("Основное резюме по умолчанию обновлено", "success");
      } else if (vars.action === "add_skill") {
        setSkillModalOpen(false);
        skillForm.reset();
        notify("Навык добавлен в профиль", "success");
      } else if (vars.action === "add_experience") {
        setExpModalOpen(false);
        expForm.reset();
        notify("Запись об опыте работы добавлена", "success");
      }
    },
    onError: (err) => {
      notify(err instanceof Error ? err.message : "Ошибка операции", "error");
    },
  });

  const handleFilesSelected = (files: FileList | null) => {
    if (!files || files.length === 0) return;
    const f = files[0];
    profileActionMutation.mutate({
      action: "upload_resume",
      file: f,
    });
  };

  if (!isLoading && !profile)
    return (
      <Alert className="mx-auto my-6 max-w-lg">
        <AlertTitle>Не удалось загрузить данные</AlertTitle>
        <AlertDescription>
          Проверьте ссылку или обновите страницу.
        </AlertDescription>
      </Alert>
    );
  if (isLoading || !profile) {
    return <Skeleton className="h-96 rounded-xl" />;
  }

  const completeness = calculateProfileCompleteness(profile);

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      {/* Page Header (Fig 4.15) */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <div className="text-xs font-medium text-brand-600 dark:text-brand-400">
            Кабинет соискателя › Мой профиль и резюме
          </div>
          <h1 className="mt-1 text-2xl font-semibold text-slate-900 dark:text-white">
            Профиль кандидата и резюме
          </h1>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <Button asChild variant="outline">
            <Link
              href={`/recruiter/talents/${profile.candidateId}`}
              className="inline-flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-4 py-2.5 text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition"
            >
              <Eye className="h-4 w-4 text-slate-500" />
              Как видит работодатель
            </Link>
          </Button>

          <Button
            size="auto"
            type="button"
            onClick={form.handleSubmit((vals) =>
              saveProfileMutation.mutate(vals),
            )}
            disabled={saveProfileMutation.isPending}
            className="gap-2 px-4 py-2.5 text-xs"
          >
            <Save className="h-4 w-4" />
            {saveProfileMutation.isPending
              ? "Сохранение..."
              : "Сохранить изменения"}
          </Button>
        </div>
      </div>

      {/* Main 2-column grid (Fig 4.15) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Left 8 columns */}
        <div className="lg:col-span-8 space-y-6">
          {/* Candidate Summary & Job Search Status Card */}
          <Card asChild className="p-6">
            <section>
              <div className="flex items-start justify-between gap-4">
                <div className="flex items-start gap-4">
                  <div className="relative flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl bg-brand-600 text-xl font-semibold text-white">
                    {profile.initials}
                    <span className="absolute -bottom-1 -right-1 h-4 w-4 rounded-full border-2 border-white dark:border-slate-900 bg-emerald-500" />
                  </div>

                  <div className="space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <h2 className="text-lg font-semibold text-slate-900 dark:text-white">
                        {profile.displayName}
                      </h2>
                      <Badge
                        variant="outline"
                        className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-semibold text-slate-500"
                      >
                        ID: {profile.publicCode}
                      </Badge>
                    </div>
                    <p className="text-sm font-medium text-slate-600 dark:text-slate-300">
                      {profile.headline} • {profile.location}
                    </p>
                    <p className="text-xs text-slate-400">
                      Опыт работы: {profile.totalExperienceYears} лет • Версия
                      профиля v{profile.version}
                    </p>
                  </div>
                </div>

                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  onClick={() => setEditingHeader((v) => !v)}
                  aria-label="Редактировать основные сведения"
                  className="rounded-xl p-2 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-slate-700"
                >
                  <Pencil className="h-4 w-4" />
                </Button>
              </div>

              {editingHeader && (
                <div className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-2 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-950 p-4">
                  <div>
                    <Label
                      htmlFor="field-displayName"
                      className="block text-xs font-semibold mb-1"
                    >
                      ФИО
                    </Label>
                    <Input
                      id="field-displayName"
                      {...form.register("displayName")}
                      className="py-1.5 text-xs"
                    />
                  </div>
                  <div>
                    <Label
                      htmlFor="field-headline"
                      className="block text-xs font-semibold mb-1"
                    >
                      Желаемая должность
                    </Label>
                    <Input
                      id="field-headline"
                      {...form.register("headline")}
                      className="py-1.5 text-xs"
                    />
                  </div>
                  <div>
                    <Label
                      htmlFor="field-location"
                      className="block text-xs font-semibold mb-1"
                    >
                      Город
                    </Label>
                    <Input
                      id="field-location"
                      {...form.register("location")}
                      className="py-1.5 text-xs"
                    />
                  </div>
                  <div>
                    <Label
                      htmlFor="field-expectedSalaryNet"
                      className="block text-xs font-semibold mb-1"
                    >
                      Ожидаемый доход на руки (₽)
                    </Label>
                    <Input
                      id="field-expectedSalaryNet"
                      type="number"
                      step={10000}
                      {...form.register("expectedSalaryNet")}
                      className="py-1.5 text-xs"
                    />
                  </div>
                </div>
              )}

              <div className="mt-4 inline-flex items-center gap-2 rounded-xl bg-brand-50/80 dark:bg-brand-950/50 px-4 py-2.5 text-xs font-semibold text-brand-700 dark:text-brand-300">
                <span>
                  Ожидаемый доход: от {formatRubles(profile.expectedSalaryNet)}{" "}
                  в месяц • Удаленно / Гибрид
                </span>
              </div>

              {/* Job Search Status 3-option selector */}
              <div className="mt-5 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/50 p-4">
                <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
                  <span
                    id="search-status"
                    className="scroll-mt-20 text-xs font-semibold text-slate-800 dark:text-slate-200"
                  >
                    Статус поиска работы
                  </span>
                  <span className="text-[11px] text-slate-400">
                    Виден всем верифицированным работодателям
                  </span>
                </div>

                <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
                  {(
                    [
                      {
                        value: "JOB_SEARCH_STATUS_OPEN_TO_WORK",
                        label: "Активно ищу работу",
                        dot: "bg-emerald-500",
                      },
                      {
                        value: "JOB_SEARCH_STATUS_OPEN_TO_OFFERS",
                        label: "Рассматриваю предложения",
                        dot: "bg-amber-500",
                      },
                      {
                        value: "JOB_SEARCH_STATUS_NOT_LOOKING",
                        label: "Не ищу работу",
                        dot: "bg-slate-400",
                      },
                    ] as {
                      value: JobSearchStatus;
                      label: string;
                      dot: string;
                    }[]
                  ).map((item) => {
                    const selected = currentSearchStatus === item.value;
                    return (
                      <Button
                        variant="plain"
                        size="auto"
                        key={item.value}
                        aria-pressed={selected}
                        type="button"
                        onClick={() => {
                          form.setValue(
                            "searchStatus",
                            item.value as CandidateProfileUpdateValues["searchStatus"],
                          );
                          void form.handleSubmit((values) =>
                            saveProfileMutation.mutate(values),
                          )();
                        }}
                        className={cn(
                          "flex items-center gap-2 rounded-xl border px-3.5 py-2.5 text-left text-xs font-semibold transition",
                          selected
                            ? "border-brand-500 bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-sm"
                            : "border-transparent bg-transparent text-slate-500 hover:bg-white/60 dark:hover:bg-slate-900/50",
                        )}
                      >
                        <span
                          className={cn(
                            "h-2 w-2 rounded-full shrink-0",
                            item.dot,
                          )}
                        />
                        {item.label}
                      </Button>
                    );
                  })}
                </div>
              </div>
            </section>
          </Card>

          {/* Professional Skills Block */}
          <Card asChild className="p-6">
            <section>
              <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                  <h2 className="flex items-center gap-2 text-base font-semibold text-slate-900 dark:text-white">
                    Профессиональные навыки
                  </h2>
                  <p className="text-xs text-slate-500">
                    Подтвержденные технологии, инструменты и уровень владения
                  </p>
                </div>
                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  onClick={() => setSkillModalOpen(true)}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-brand-50 dark:bg-brand-950 px-3 py-1.5 text-xs font-semibold text-brand-600 dark:text-brand-300 hover:bg-brand-100"
                >
                  <Plus className="h-3.5 w-3.5" />
                  Добавить навык
                </Button>
              </div>

              <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                {profile.skills.map((sk) => (
                  <div
                    key={sk.skillKey}
                    className="group relative flex items-center justify-between gap-3 rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/90 dark:bg-slate-800/50 p-3.5"
                  >
                    <div className="flex items-center gap-3 min-w-0">
                      <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-[11px] font-semibold uppercase text-brand-700 dark:text-brand-300">
                        {sk.skillKey.slice(0, 3)}
                      </div>
                      <div className="min-w-0">
                        <div className="truncate text-xs font-semibold text-slate-900 dark:text-white">
                          {sk.displayName}
                        </div>
                        <div className="text-[11px] text-brand-600 dark:text-brand-400 font-medium">
                          • {SKILL_LEVEL_LABELS[sk.selfAssessedLevel]}
                          {sk.years ? ` (${sk.years} лет)` : ""}
                        </div>
                      </div>
                    </div>

                    <div className="flex items-center gap-1.5 shrink-0">
                      {(sk.subTags ?? []).slice(0, 1).map((tag) => (
                        <Badge
                          variant="outline"
                          key={tag}
                          className="rounded-md bg-brand-100/70 dark:bg-brand-950 px-2 py-0.5 text-[10px] font-semibold text-brand-700 dark:text-brand-300"
                        >
                          {tag}
                        </Badge>
                      ))}
                      <Button
                        variant="plain"
                        size="auto"
                        type="button"
                        onClick={() =>
                          profileActionMutation.mutate({
                            action: "remove_skill",
                            skillKey: sk.skillKey,
                          })
                        }
                        title="Удалить навык"
                        className="opacity-100 md:opacity-0 md:group-hover:opacity-100 md:focus-visible:opacity-100 rounded p-1 text-slate-400 hover:text-rose-600 transition"
                      >
                        <X className="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </section>
          </Card>

          {/* Experience & Education Timeline */}
          <Card asChild className="p-6">
            <section>
              <div className="flex flex-wrap items-center justify-between gap-4">
                <h2 className="flex items-center gap-2 text-base font-semibold text-slate-900 dark:text-white">
                  <Briefcase className="h-4 w-4 text-brand-600" />
                  Опыт работы и образование
                </h2>
                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  onClick={() => setExpModalOpen(true)}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-brand-50 dark:bg-brand-950 px-3 py-1.5 text-xs font-semibold text-brand-600 dark:text-brand-300 hover:bg-brand-100"
                >
                  <Plus className="h-3.5 w-3.5" />
                  Добавить место
                </Button>
              </div>

              <div className="mt-5 space-y-6">
                {profile.experiences.map((exp) => (
                  <div
                    key={exp.experienceId}
                    className="relative border-l-2 border-brand-500 pl-4 space-y-1.5"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <h3 className="text-sm font-semibold text-slate-900 dark:text-white">
                        {exp.title}
                      </h3>
                      <Badge
                        variant="outline"
                        className="rounded-lg bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 text-[11px] font-semibold text-brand-700 dark:text-brand-300"
                      >
                        {exp.startedOn.year} –{" "}
                        {exp.endedOn ? exp.endedOn.year : "настоящее время"}
                      </Badge>
                    </div>
                    <div className="text-xs font-semibold text-slate-600 dark:text-slate-300">
                      — {exp.companyName}
                    </div>
                    <p className="text-xs leading-relaxed text-slate-600 dark:text-slate-400">
                      {exp.description}
                    </p>
                    {exp.tags.length > 0 && (
                      <div className="flex flex-wrap gap-1.5 pt-1">
                        {exp.tags.map((tItem) => (
                          <Badge
                            variant="outline"
                            key={tItem}
                            className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-medium text-slate-600 dark:text-slate-300"
                          >
                            {tItem}
                          </Badge>
                        ))}
                      </div>
                    )}
                  </div>
                ))}

                {profile.educations.map((edu) => (
                  <div
                    key={edu.educationId}
                    className="relative border-l-2 border-slate-300 dark:border-slate-700 pl-4 space-y-1"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <h3 className="flex items-center gap-1.5 text-sm font-semibold text-slate-900 dark:text-white">
                        <GraduationCap className="h-4 w-4 text-slate-500" />
                        {edu.institution} — {edu.degree}
                      </h3>
                      {edu.endedOn && (
                        <Badge
                          variant="outline"
                          className="rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-0.5 text-[11px] font-semibold text-slate-600 dark:text-slate-300"
                        >
                          Выпуск {edu.endedOn.year} г.
                        </Badge>
                      )}
                    </div>
                    <p className="text-xs text-slate-600 dark:text-slate-400">
                      {edu.fieldOfStudy}. {edu.program}
                    </p>
                  </div>
                ))}
              </div>
            </section>
          </Card>
        </div>

        {/* Right 4 columns: Privacy (152-FZ), Resume Files, Completeness */}
        <aside className="lg:col-span-4 space-y-6">
          {/* Privacy Settings Card */}
          <Card asChild className="p-5 space-y-4">
            <section>
              <div className="flex items-center gap-2.5">
                <Lock className="h-4 w-4 text-brand-600" />
                <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
                  Настройки видимости и приватности
                </h2>
              </div>
              <p className="text-xs text-slate-500 leading-relaxed">
                Управляйте тем, как компании находят и просматривают ваши
                персональные данные.
              </p>

              <div className="space-y-2.5">
                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  disabled={
                    profileActionMutation.isPending ||
                    currentContactVisibility === "CONTACT_VISIBILITY_HIDDEN"
                  }
                  onClick={() =>
                    profileActionMutation.mutate({ action: "hide_contacts" })
                  }
                  className={cn(
                    "w-full rounded-xl border p-3.5 text-left transition",
                    currentContactVisibility === "CONTACT_VISIBILITY_HIDDEN"
                      ? "border-brand-500 bg-brand-50/50 dark:bg-brand-950/30"
                      : "border-slate-200 dark:border-slate-800",
                  )}
                >
                  <div className="text-xs font-semibold text-slate-900 dark:text-white">
                    {currentContactVisibility === "CONTACT_VISIBILITY_HIDDEN"
                      ? "Телефон и почта скрыты"
                      : "Скрыть телефон и почту"}
                  </div>
                  <p className="mt-1 text-[11px] text-slate-500">
                    Эта настройка не меняет видимость профиля в поиске.
                  </p>
                  <Badge
                    variant="outline"
                    className="mt-2 inline-block rounded-md bg-brand-100 dark:bg-brand-900 px-2 py-0.5 text-[10px] font-semibold text-brand-700 dark:text-brand-200"
                  >
                    Рекомендуется
                  </Badge>
                </Button>

                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  disabled={profileActionMutation.isPending}
                  onClick={() =>
                    profileActionMutation.mutate({
                      action: "set_visibility",
                      visibility:
                        currentVisibility === "PROFILE_VISIBILITY_PRIVATE"
                          ? "PROFILE_VISIBILITY_RECRUITERS"
                          : "PROFILE_VISIBILITY_PRIVATE",
                    })
                  }
                  className={cn(
                    "w-full rounded-xl border p-3.5 text-left transition",
                    currentVisibility === "PROFILE_VISIBILITY_PRIVATE"
                      ? "border-brand-500 bg-brand-50/50 dark:bg-brand-950/30"
                      : "border-slate-200 dark:border-slate-800",
                  )}
                >
                  <div className="text-xs font-semibold text-slate-900 dark:text-white">
                    {currentVisibility === "PROFILE_VISIBILITY_PRIVATE"
                      ? "Открыть профиль для поиска"
                      : "Скрыть профиль из поиска"}
                  </div>
                  <p className="mt-1 text-[11px] text-slate-500">
                    {currentVisibility === "PROFILE_VISIBILITY_PRIVATE"
                      ? "Сейчас профиль скрыт. Если открыть его, рекрутеры смогут найти вас в базе кандидатов."
                      : "Рекрутеры могут найти ваш профиль в базе кандидатов."}
                  </p>
                </Button>
              </div>

              <div className="flex items-start gap-2 rounded-xl bg-emerald-50/80 dark:bg-emerald-950/40 p-3 text-[11px] text-emerald-800 dark:text-emerald-300">
                <ShieldCheck className="h-4 w-4 shrink-0 text-emerald-600 mt-0.5" />
                <span>
                  Проверьте текст резюме и сообщений. Контакты, указанные в них,
                  видны получателям.
                </span>
              </div>
            </section>
          </Card>

          {/* Uploaded Resume Files Card */}
          <Card asChild className="p-5 space-y-4">
            <section>
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <FileText className="h-4 w-4 text-brand-600" />
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
                    Загруженные файлы
                  </h2>
                </div>
                <Badge
                  variant="outline"
                  className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-semibold text-slate-600 dark:text-slate-300"
                >
                  {profile.resumes.length} файла
                </Badge>
              </div>

              <Input
                ref={fileInputRef}
                type="file"
                accept=".pdf,.docx,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
                onChange={(e) => handleFilesSelected(e.target.files)}
                className="hidden"
              />

              <div
                onDragOver={(e) => {
                  e.preventDefault();
                  setDragActive(true);
                }}
                onDragLeave={() => setDragActive(false)}
                onDrop={(e) => {
                  e.preventDefault();
                  setDragActive(false);
                  handleFilesSelected(e.dataTransfer.files);
                }}
                onClick={() => fileInputRef.current?.click()}
                className={cn(
                  "cursor-pointer rounded-xl border-2 border-dashed p-5 text-center transition",
                  dragActive
                    ? "border-brand-500 bg-brand-50/60 dark:bg-brand-950/40"
                    : "border-slate-200 dark:border-slate-700 hover:border-brand-400",
                )}
              >
                <CloudUpload className="mx-auto h-6 w-6 text-brand-600" />
                <div className="mt-2 text-xs font-semibold text-slate-800 dark:text-slate-100">
                  Перетащите файл резюме
                </div>
                <div className="mt-0.5 text-[11px] text-slate-400">
                  PDF, DOCX до 32 МБ или нажмите для выбора на компьютере
                </div>
              </div>

              <div className="space-y-3">
                {profile.resumes.map((res) => {
                  const ver = res.versions[0];
                  const isPdf = res.title.toLowerCase().endsWith(".pdf");
                  return (
                    <div
                      key={res.resumeId}
                      className="rounded-xl border border-slate-200/80 dark:border-slate-800 p-3.5 space-y-2"
                    >
                      <div className="flex items-start gap-2.5">
                        <div
                          className={cn(
                            "flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-[10px] font-semibold",
                            isPdf
                              ? "bg-rose-50 text-rose-600 dark:bg-rose-950 dark:text-rose-300"
                              : "bg-brand-50 text-brand-600 dark:bg-brand-950 dark:text-brand-300",
                          )}
                        >
                          {isPdf ? "PDF" : "DOCX"}
                        </div>
                        <div className="min-w-0 flex-1">
                          <div className="truncate text-xs font-semibold text-slate-900 dark:text-white">
                            {res.title}
                          </div>
                          <div className="text-[11px] text-slate-400">
                            {ver ? formatBytes(ver.sizeBytes) : "1.2 МБ"} • v
                            {res.version}
                          </div>
                        </div>
                      </div>

                      <div className="flex items-center justify-between gap-2">
                        <Button
                          variant="plain"
                          size="auto"
                          type="button"
                          onClick={() =>
                            profileActionMutation.mutate({
                              action: "set_primary_resume",
                              resumeId: res.resumeId,
                            })
                          }
                          className={cn(
                            "rounded-md px-2 py-0.5 text-[10px] font-semibold transition",
                            res.isPrimary
                              ? "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300"
                              : "bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-300 hover:bg-brand-100",
                          )}
                        >
                          {res.isPrimary
                            ? "• Готово • Основное резюме"
                            : "Готово • Сделать основным"}
                        </Button>

                        <div className="flex items-center gap-1">
                          {res.downloadable && (
                            <Button
                              variant="plain"
                              size="auto"
                              asChild
                              title="Скачать резюме"
                              className="rounded p-1 text-slate-400 hover:text-brand-600"
                            >
                              <a
                                href={"/api/bff/resumes/" + res.resumeId}
                                download
                                aria-label="Скачать резюме"
                              >
                                <Download className="h-3.5 w-3.5" />
                              </a>
                            </Button>
                          )}
                          <Button
                            variant="plain"
                            size="auto"
                            type="button"
                            onClick={() =>
                              profileActionMutation.mutate({
                                action: "delete_resume",
                                resumeId: res.resumeId,
                              })
                            }
                            title="Удалить резюме"
                            className="rounded p-1 text-slate-400 hover:text-rose-600"
                          >
                            <Trash2 className="h-3.5 w-3.5" />
                          </Button>
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            </section>
          </Card>

          {/* Profile Completeness Indicator */}
          <Card asChild className="p-5">
            <section>
              <div className="flex items-center justify-between text-xs font-semibold">
                <span>Заполненность профиля</span>
                <span className="text-brand-600">{completeness.percent}%</span>
              </div>
              <Progress
                aria-label="Заполненность профиля"
                value={completeness.percent}
                className="mt-2"
              />
              <p className="mt-2.5 text-[11px] leading-relaxed text-slate-500">
                {completeness.hint}
              </p>
            </section>
          </Card>
        </aside>
      </div>

      {/* Add Skill Modal */}
      {skillModalOpen && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setSkillModalOpen(false);
          }}
        >
          <DialogContent
            aria-describedby={undefined}
            className="w-[calc(100%-2rem)] max-h-[92dvh] overflow-auto max-w-md rounded-xl border-border"
          >
            <DialogTitle className="pr-6">Добавить навык</DialogTitle>
            <form
              onSubmit={skillForm.handleSubmit((vals) =>
                profileActionMutation.mutate({ action: "add_skill", ...vals }),
              )}
              className="mt-4 space-y-3"
            >
              <div>
                <Label
                  htmlFor="skill-displayName"
                  className="block text-xs font-semibold mb-1"
                >
                  Технология или инструмент
                </Label>
                <Input
                  id="skill-displayName"
                  {...skillForm.register("displayName")}
                  placeholder="Например: Kubernetes / OpenFGA"
                  className="dark:bg-slate-950"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <Label className="block text-xs font-semibold mb-1">
                    Уровень
                  </Label>
                  <Controller
                    name="selfAssessedLevel"
                    control={skillForm.control}
                    render={({ field }) => (
                      <Choice
                        label="Уровень навыка"
                        value={field.value ?? ""}
                        onChange={field.onChange}
                        onBlur={field.onBlur}
                        triggerRef={field.ref}
                        options={
                          [
                            {
                              value: "SKILL_LEVEL_BEGINNER",
                              label: "Начальный",
                            },
                            {
                              value: "SKILL_LEVEL_INTERMEDIATE",
                              label: "Средний",
                            },
                            {
                              value: "SKILL_LEVEL_ADVANCED",
                              label: "Продвинутый",
                            },
                            { value: "SKILL_LEVEL_EXPERT", label: "Эксперт" },
                          ] as const
                        }
                        className="min-w-0 text-xs"
                      />
                    )}
                  />
                </div>
                <div>
                  <Label
                    htmlFor="field-years"
                    className="block text-xs font-semibold mb-1"
                  >
                    Лет опыта
                  </Label>
                  <Input
                    id="field-years"
                    type="number"
                    step={0.5}
                    {...skillForm.register("years")}
                    className="dark:bg-slate-950 text-xs"
                  />
                </div>
              </div>
              <div>
                <Label
                  htmlFor="field-subTags"
                  className="block text-xs font-semibold mb-1"
                >
                  Специализация (теги через запятую)
                </Label>
                <Input
                  id="field-subTags"
                  {...skillForm.register("subTags")}
                  placeholder="Helm, Operators"
                  className="dark:bg-slate-950 text-xs"
                />
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <Button
                  variant="outline"
                  size="auto"
                  type="button"
                  onClick={() => setSkillModalOpen(false)}
                  className="px-4 py-2 text-xs"
                >
                  Отмена
                </Button>
                <Button size="auto" type="submit" className="px-4 py-2 text-xs">
                  Сохранить навык
                </Button>
              </div>
            </form>
          </DialogContent>
        </Dialog>
      )}

      {/* Add Experience Modal */}
      {expModalOpen && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setExpModalOpen(false);
          }}
        >
          <DialogContent
            aria-describedby={undefined}
            className="w-[calc(100%-2rem)] max-h-[92dvh] overflow-auto max-w-md rounded-xl border-border"
          >
            <DialogTitle className="pr-6">Добавить опыт работы</DialogTitle>
            <form
              onSubmit={expForm.handleSubmit((vals) =>
                profileActionMutation.mutate({
                  action: "add_experience",
                  ...vals,
                }),
              )}
              className="mt-4 space-y-3"
            >
              <div>
                <Label
                  htmlFor="field-title"
                  className="block text-xs font-semibold mb-1"
                >
                  Должность
                </Label>
                <Input
                  id="field-title"
                  {...expForm.register("title")}
                  placeholder="Senior Backend Developer"
                  className="dark:bg-slate-950 text-xs"
                />
              </div>
              <div>
                <Label
                  htmlFor="field-companyName"
                  className="block text-xs font-semibold mb-1"
                >
                  Компания
                </Label>
                <Input
                  id="field-companyName"
                  {...expForm.register("companyName")}
                  placeholder="ООО «Технологии»"
                  className="dark:bg-slate-950 text-xs"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <Label
                    htmlFor="field-startYear"
                    className="block text-xs font-semibold mb-1"
                  >
                    Год начала
                  </Label>
                  <Input
                    id="field-startYear"
                    type="number"
                    {...expForm.register("startYear")}
                    className="dark:bg-slate-950 text-xs"
                  />
                </div>
                <div>
                  <Label
                    htmlFor="field-endYear"
                    className="block text-xs font-semibold mb-1"
                  >
                    Год окончания (пусто = н.в.)
                  </Label>
                  <Input
                    id="field-endYear"
                    type="number"
                    {...expForm.register("endYear")}
                    className="dark:bg-slate-950 text-xs"
                  />
                </div>
              </div>
              <div>
                <Label
                  htmlFor="field-description"
                  className="block text-xs font-semibold mb-1"
                >
                  Описание задач и результатов
                </Label>
                <Textarea
                  id="field-description"
                  rows={3}
                  {...expForm.register("description")}
                  placeholder="Ключевые достижения..."
                  className="dark:bg-slate-950 p-3 text-xs"
                />
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <Button
                  variant="outline"
                  size="auto"
                  type="button"
                  onClick={() => setExpModalOpen(false)}
                  className="px-4 py-2 text-xs"
                >
                  Отмена
                </Button>
                <Button size="auto" type="submit" className="px-4 py-2 text-xs">
                  Добавить запись
                </Button>
              </div>
            </form>
          </DialogContent>
        </Dialog>
      )}
    </div>
  );
}
