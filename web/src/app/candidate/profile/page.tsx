"use client";

import { uploadResume } from "@/lib/resume";
import React, { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Briefcase,
  CloudUpload,
  Download,
  FileText,
  GraduationCap,
  Lock,
  Pencil,
  Plus,
  Save,
  ShieldCheck,
  Sparkles,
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
import {
  cn,
  formatBytes,
  formatRubles,
  WORK_FORMAT_LABELS,
  SKILL_LEVEL_LABELS,
} from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function CandidateProfilePage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const [editingHeader, setEditingHeader] = useState(false);
  const [skillModalOpen, setSkillModalOpen] = useState(false);
  const [expModalOpen, setExpModalOpen] = useState(false);
  const [dragActive, setDragActive] = useState(false);

  const { data, isLoading, error } = useQuery<{ profile: CandidateProfile }>({
    queryKey: ["bff", "candidates", "me"],
    queryFn: () => bffFetch("/api/bff/candidates/me"),
  });

  const profile = data?.profile;

  const form = useForm<CandidateProfileUpdateValues>({
    resolver: zodResolver(candidateProfileUpdateSchema),
    defaultValues: {
      displayName: "",
      headline: "",
      location: "",
      preferredFormats: [],
      expectedSalaryNet: 0,
      about: "",
      searchStatus: "JOB_SEARCH_STATUS_OPEN_TO_WORK",
      visibility: "PROFILE_VISIBILITY_RECRUITERS",
      contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
    },
  });

  useEffect(() => {
    if (profile) {
      form.reset({
        displayName: profile.displayName,
        headline: profile.headline,
        location: profile.location,
        preferredFormats: profile.preferredFormats.filter(
          (f) => f !== "WORK_FORMAT_UNSPECIFIED",
        ),
        expectedSalaryNet: profile.expectedSalaryNet,
        about: profile.about,
        searchStatus:
          profile.searchStatus === "JOB_SEARCH_STATUS_UNSPECIFIED"
            ? "JOB_SEARCH_STATUS_OPEN_TO_WORK"
            : profile.searchStatus,
        visibility:
          profile.visibility === "PROFILE_VISIBILITY_UNSPECIFIED"
            ? "PROFILE_VISIBILITY_RECRUITERS"
            : profile.visibility,
        contactVisibility:
          profile.contactVisibility === "CONTACT_VISIBILITY_UNSPECIFIED"
            ? "CONTACT_VISIBILITY_HIDDEN"
            : profile.contactVisibility,
      });
    }
  }, [profile, form]);

  const skillForm = useForm<AddSkillValues>({
    resolver: zodResolver(addSkillSchema),
    defaultValues: {
      displayName: "",
      selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
      years: 3,
      subTags: "",
    },
  });

  const expForm = useForm<AddExperienceValues>({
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
        json: {
          ...values,
          detailsChanged: editingHeader,
          version: profile?.version,
        },
      }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "candidates"] });
      setEditingHeader(false);
      notify("Изменения профиля и настроек приватности сохранены", "success");
    },
  });

  const profileActionMutation = useMutation({
    mutationFn: async (payload: Record<string, unknown>) =>
      payload.file instanceof File
        ? uploadResume(payload.file)
        : bffFetch<void>("/api/bff/candidates/me", {
            method: "POST",
            json: payload,
          }),
    onSuccess: async (_res, vars) => {
      await qc.invalidateQueries({ queryKey: ["bff", "candidates"] });
      if (vars.action === "upload_resume") {
        notify("Резюме загружено и проверено", "success");
      } else if (vars.action === "set_primary_resume") {
        notify("Основное резюме по умолчанию обновлено", "success");
      } else if (vars.action === "add_skill") {
        setSkillModalOpen(false);
        skillForm.reset();
        notify("Навык добавлен в профиль", "success");
      } else if (vars.action === "add_education") {
        notify("Образование добавлено", "success");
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
      filename: f.name,
      mimeType: f.type,
      sizeBytes: f.size,
    });
  };

  if (error) return <p role="alert">{error.message}</p>;
  if (isLoading || !profile) {
    return (
      <div className="h-96 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
    );
  }

  const completeness = calculateProfileCompleteness(profile);
  const currentSearchStatus = form.watch("searchStatus");
  const currentContactVisibility = form.watch("contactVisibility");
  const currentVisibility = form.watch("visibility");

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      {/* Page Header (Fig 4.15) */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <div className="text-xs font-medium text-brand-600 dark:text-brand-400">
            Кабинет соискателя › Мой профиль и резюме
          </div>
          <h1 className="mt-1 text-2xl font-extrabold text-slate-900 dark:text-white">
            Профиль кандидата и резюме
          </h1>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <Link className="secondary" href="/candidate/settings">
            Настройки
          </Link>

          <button
            type="button"
            onClick={() => {
              if (!editingHeader) {
                setEditingHeader(true);
                return;
              }
              void form.handleSubmit(
                (vals) => saveProfileMutation.mutate(vals),
                (err) =>
                  notify(
                    Object.values(err)[0]?.message || "Проверьте поля профиля",
                    "error",
                  ),
              )();
            }}
            disabled={saveProfileMutation.isPending}
            className="inline-flex items-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2.5 text-xs font-semibold text-white shadow-sm transition"
          >
            <Save className="h-4 w-4" />
            {saveProfileMutation.isPending
              ? "Сохранение..."
              : editingHeader
                ? "Сохранить изменения"
                : "Редактировать профиль"}
          </button>
        </div>
      </div>

      {/* Main 2-column grid (Fig 4.15) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Left 8 columns */}
        <div className="lg:col-span-8 space-y-6">
          {/* Candidate Summary & Job Search Status Card */}
          <section className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card">
            <div className="flex items-start justify-between gap-4">
              <div className="flex items-start gap-4">
                <div className="relative flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl bg-brand-600 text-xl font-extrabold text-white">
                  {profile.initials}
                  <span className="absolute -bottom-1 -right-1 h-4 w-4 rounded-full border-2 border-white dark:border-slate-900 bg-emerald-500" />
                </div>

                <div className="space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <h2 className="text-lg font-extrabold text-slate-900 dark:text-white">
                      {profile.displayName}
                    </h2>
                    <span className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-semibold text-slate-500">
                      ID: {profile.publicCode}
                    </span>
                  </div>
                  <p className="text-sm font-medium text-slate-600 dark:text-slate-300">
                    {[profile.headline, profile.location]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                  <p className="text-xs text-slate-400">
                    Опыт работы: {profile.totalExperienceYears} лет • Версия
                    профиля v{profile.version}
                  </p>
                </div>
              </div>

              <button
                type="button"
                onClick={() => setEditingHeader((v) => !v)}
                aria-label="Редактировать основные сведения"
                className="rounded-xl p-2 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-slate-700"
              >
                <Pencil className="h-4 w-4" />
              </button>
            </div>

            {editingHeader && (
              <div className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-2 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-950 p-4">
                <div>
                  <label className="block text-xs font-semibold mb-1">
                    ФИО
                  </label>
                  <input
                    {...form.register("displayName")}
                    className="w-full rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-1.5 text-xs"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold mb-1">
                    Желаемая должность
                  </label>
                  <input
                    {...form.register("headline")}
                    className="w-full rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-1.5 text-xs"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold mb-1">
                    Город
                  </label>
                  <input
                    {...form.register("location")}
                    className="w-full rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-1.5 text-xs"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold mb-1">
                    Ожидаемый доход на руки (₽)
                  </label>
                  <input
                    type="number"
                    step={10000}
                    {...form.register("expectedSalaryNet")}
                    className="w-full rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 py-1.5 text-xs"
                  />
                </div>
                <fieldset className="sm:col-span-2 flex flex-wrap gap-4 text-sm">
                  <legend className="mb-2 text-xs font-semibold">
                    Предпочтительный формат работы
                  </legend>
                  {(
                    [
                      "WORK_FORMAT_OFFICE",
                      "WORK_FORMAT_HYBRID",
                      "WORK_FORMAT_REMOTE",
                    ] as const
                  ).map((f) => (
                    <label key={f} className="inline-flex items-center gap-2">
                      <input
                        type="checkbox"
                        value={f}
                        {...form.register("preferredFormats")}
                      />
                      {WORK_FORMAT_LABELS[f]}
                    </label>
                  ))}
                </fieldset>
                <label className="sm:col-span-2 text-xs font-semibold">
                  О себе
                  <textarea
                    rows={4}
                    maxLength={2000}
                    className="field mt-2 w-full font-normal"
                    {...form.register("about")}
                  />
                </label>
              </div>
            )}

            <div className="mt-4 inline-flex items-center gap-2 rounded-xl bg-brand-50/80 dark:bg-brand-950/50 px-4 py-2.5 text-xs font-semibold text-brand-700 dark:text-brand-300">
              <span>
                {profile.expectedSalaryNet
                  ? "Ожидаемый доход от " +
                    formatRubles(profile.expectedSalaryNet) +
                    " в месяц"
                  : "Желаемый доход не указан"}
              </span>
            </div>

            {!editingHeader && (
              <div className="mt-4 space-y-3 text-sm">
                <p>
                  {profile.preferredFormats
                    .map((f) => WORK_FORMAT_LABELS[f])
                    .join(" · ")}
                </p>
                <p className="whitespace-pre-wrap break-words">
                  {profile.about}
                </p>
              </div>
            )}

            <div className="mt-5 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/50 p-4">
              <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
                <span className="text-xs font-bold text-slate-800 dark:text-slate-200">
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
                  ] as { value: JobSearchStatus; label: string; dot: string }[]
                ).map((item) => {
                  const selected = currentSearchStatus === item.value;
                  return (
                    <button
                      key={item.value}
                      type="button"
                      onClick={() => {
                        form.setValue(
                          "searchStatus",
                          item.value as CandidateProfileUpdateValues["searchStatus"],
                        );
                        saveProfileMutation.mutate({
                          ...form.getValues(),
                          searchStatus:
                            item.value as CandidateProfileUpdateValues["searchStatus"],
                        });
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
                    </button>
                  );
                })}
              </div>
            </div>
          </section>

          {/* Professional Skills Block */}
          <section className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card">
            <div className="flex items-center justify-between gap-4">
              <div>
                <h2 className="flex items-center gap-2 text-base font-bold text-slate-900 dark:text-white">
                  <Sparkles className="h-4 w-4 text-brand-600" />
                  Профессиональные навыки
                </h2>
                <p className="text-xs text-slate-500">
                  Подтвержденные технологии, инструменты и уровень владения
                </p>
              </div>
              <button
                type="button"
                onClick={() => setSkillModalOpen(true)}
                className="inline-flex items-center gap-1.5 rounded-xl bg-brand-50 dark:bg-brand-950 px-3 py-1.5 text-xs font-semibold text-brand-600 dark:text-brand-300 hover:bg-brand-100"
              >
                <Plus className="h-3.5 w-3.5" />
                Добавить навык
              </button>
            </div>

            <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
              {profile.skills.map((sk) => (
                <div
                  key={sk.skillKey}
                  className="group relative flex items-center justify-between gap-3 rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/90 dark:bg-slate-800/50 p-3.5"
                >
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-[11px] font-extrabold uppercase text-brand-700 dark:text-brand-300">
                      {sk.skillKey.slice(0, 3)}
                    </div>
                    <div className="min-w-0">
                      <div className="truncate text-xs font-bold text-slate-900 dark:text-white">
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
                      <span
                        key={tag}
                        className="rounded-md bg-brand-100/70 dark:bg-brand-950 px-2 py-0.5 text-[10px] font-semibold text-brand-700 dark:text-brand-300"
                      >
                        {tag}
                      </span>
                    ))}
                    <button
                      type="button"
                      onClick={() =>
                        profileActionMutation.mutate({
                          action: "remove_skill",
                          skillKey: sk.skillKey,
                        })
                      }
                      title="Удалить навык"
                      className="opacity-0 group-hover:opacity-100 rounded p-1 text-slate-400 hover:text-rose-600 transition"
                    >
                      <X className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </section>

          {/* Experience & Education Timeline */}
          <section className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card">
            <div className="flex items-center justify-between gap-4">
              <h2 className="flex items-center gap-2 text-base font-bold text-slate-900 dark:text-white">
                <Briefcase className="h-4 w-4 text-brand-600" />
                Опыт работы и образование
              </h2>
              <button
                type="button"
                onClick={() => setExpModalOpen(true)}
                className="inline-flex items-center gap-1.5 rounded-xl bg-brand-50 dark:bg-brand-950 px-3 py-1.5 text-xs font-semibold text-brand-600 dark:text-brand-300 hover:bg-brand-100"
              >
                <Plus className="h-3.5 w-3.5" />
                Добавить опыт
              </button>
            </div>

            <details className="mt-4 rounded-xl border p-3 dark:border-slate-700">
              <summary className="cursor-pointer text-sm font-semibold text-brand-600">
                Добавить образование
              </summary>
              <form
                className="grid gap-3 mt-4 sm:grid-cols-2"
                onSubmit={(e) => {
                  e.preventDefault();
                  const target = e.currentTarget;
                  profileActionMutation.mutate(
                    {
                      action: "add_education",
                      ...Object.fromEntries(new FormData(target)),
                    },
                    { onSuccess: () => target.reset() },
                  );
                }}
              >
                <input
                  className="field"
                  placeholder="Учебное заведение"
                  name="institution"
                  maxLength={300}
                  required
                />
                <input
                  className="field"
                  placeholder="Специальность"
                  name="fieldOfStudy"
                  maxLength={300}
                />
                <input
                  className="field"
                  placeholder="Степень"
                  name="degree"
                  maxLength={200}
                />
                <input
                  className="field"
                  placeholder="Программа"
                  name="program"
                  maxLength={300}
                />
                <button
                  className="primary"
                  disabled={profileActionMutation.isPending}
                >
                  Сохранить образование
                </button>
              </form>
            </details>
            <div className="mt-5 space-y-6">
              {profile.experiences.map((exp) => (
                <div
                  key={exp.experienceId}
                  className="relative border-l-2 border-brand-500 pl-4 space-y-1.5"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3 className="text-sm font-bold text-slate-900 dark:text-white">
                      {exp.title}
                    </h3>
                    <span className="rounded-lg bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 text-[11px] font-semibold text-brand-700 dark:text-brand-300">
                      {exp.startedOn.year} –{" "}
                      {exp.endedOn ? exp.endedOn.year : "настоящее время"}
                    </span>
                  </div>
                  <div className="text-xs font-semibold text-slate-600 dark:text-slate-300">
                    — {exp.companyName}
                  </div>
                  <p className="text-xs leading-relaxed text-slate-600 dark:text-slate-400">
                    {exp.description}
                  </p>
                  <button
                    type="button"
                    className="text-xs text-rose-600"
                    disabled={profileActionMutation.isPending}
                    onClick={() => {
                      if (window.confirm("Удалить запись о работе?"))
                        profileActionMutation.mutate({
                          action: "remove_experience",
                          id: exp.experienceId,
                        });
                    }}
                  >
                    Удалить место работы
                  </button>
                  {exp.tags.length > 0 && (
                    <div className="flex flex-wrap gap-1.5 pt-1">
                      {exp.tags.map((tItem) => (
                        <span
                          key={tItem}
                          className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-medium text-slate-600 dark:text-slate-300"
                        >
                          {tItem}
                        </span>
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
                    <h3 className="flex items-center gap-1.5 text-sm font-bold text-slate-900 dark:text-white">
                      <GraduationCap className="h-4 w-4 text-slate-500" />
                      {[edu.institution, edu.degree]
                        .filter(Boolean)
                        .join(" — ")}
                    </h3>
                    {edu.endedOn && (
                      <span className="rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-0.5 text-[11px] font-semibold text-slate-600 dark:text-slate-300">
                        Выпуск {edu.endedOn.year} г.
                      </span>
                    )}
                  </div>
                  <p className="text-xs text-slate-600 dark:text-slate-400">
                    {[edu.fieldOfStudy, edu.program]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                  <button
                    type="button"
                    className="text-xs text-rose-600"
                    disabled={profileActionMutation.isPending}
                    onClick={() => {
                      if (window.confirm("Удалить запись об образовании?"))
                        profileActionMutation.mutate({
                          action: "remove_education",
                          id: edu.educationId,
                        });
                    }}
                  >
                    Удалить образование
                  </button>
                </div>
              ))}
            </div>
          </section>
        </div>

        {/* Right 4 columns: Privacy (152-FZ), Resume Files, Completeness */}
        <aside className="lg:col-span-4 space-y-6">
          {/* Privacy Settings Card */}
          <section className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card space-y-4">
            <div className="flex items-center gap-2.5">
              <Lock className="h-4 w-4 text-brand-600" />
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                Настройки видимости и приватности
              </h2>
            </div>
            <p className="text-xs text-slate-500 leading-relaxed">
              Управляйте тем, как компании находят и просматривают ваши
              персональные данные.
            </p>

            <div className="space-y-2.5">
              <button
                type="button"
                onClick={() => {
                  form.setValue(
                    "contactVisibility",
                    "CONTACT_VISIBILITY_HIDDEN",
                  );
                  form.setValue("visibility", "PROFILE_VISIBILITY_RECRUITERS");
                  saveProfileMutation.mutate({
                    ...form.getValues(),
                    contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
                    visibility: "PROFILE_VISIBILITY_RECRUITERS",
                  });
                }}
                className={cn(
                  "w-full rounded-xl border p-3.5 text-left transition",
                  currentContactVisibility === "CONTACT_VISIBILITY_HIDDEN" &&
                    currentVisibility === "PROFILE_VISIBILITY_RECRUITERS"
                    ? "border-brand-500 bg-brand-50/50 dark:bg-brand-950/30"
                    : "border-slate-200 dark:border-slate-800",
                )}
              >
                <div className="text-xs font-bold text-slate-900 dark:text-white">
                  Показывать профиль рекрутерам
                </div>
                <p className="mt-1 text-[11px] text-slate-500">
                  Телефон и почта скрыты. Резюме передаётся при выборе файла в
                  отклике.
                </p>
                <span className="mt-2 inline-block rounded-md bg-brand-100 dark:bg-brand-900 px-2 py-0.5 text-[10px] font-semibold text-brand-700 dark:text-brand-200">
                  Контакты скрыты
                </span>
              </button>

              <button
                type="button"
                onClick={() => {
                  const nextVis =
                    currentVisibility === "PROFILE_VISIBILITY_PRIVATE"
                      ? "PROFILE_VISIBILITY_RECRUITERS"
                      : "PROFILE_VISIBILITY_PRIVATE";
                  form.setValue("visibility", nextVis);
                  saveProfileMutation.mutate({
                    ...form.getValues(),
                    visibility: nextVis,
                  });
                }}
                className={cn(
                  "w-full rounded-xl border p-3.5 text-left transition",
                  currentVisibility === "PROFILE_VISIBILITY_PRIVATE"
                    ? "border-brand-500 bg-brand-50/50 dark:bg-brand-950/30"
                    : "border-slate-200 dark:border-slate-800",
                )}
              >
                <div className="text-xs font-bold text-slate-900 dark:text-white">
                  Скрыть резюме из общего поиска
                </div>
                <p className="mt-1 text-[11px] text-slate-500">
                  Профиль будет доступен только компаниям, куда вы отправите
                  отклик лично.
                </p>
              </button>
            </div>

            <div className="flex items-start gap-2 rounded-xl bg-emerald-50/80 dark:bg-emerald-950/40 p-3 text-[11px] text-emerald-800 dark:text-emerald-300">
              <ShieldCheck className="h-4 w-4 shrink-0 text-emerald-600 mt-0.5" />
              <span>Обсудить вакансию можно в чате отклика.</span>
            </div>
          </section>

          {/* Uploaded Resume Files Card */}
          <section className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card space-y-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <FileText className="h-4 w-4 text-brand-600" />
                <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                  Загруженные файлы
                </h2>
              </div>
              <span className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-semibold text-slate-600 dark:text-slate-300">
                {profile.resumes.length} файла
              </span>
            </div>

            <input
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
              <div className="mt-2 text-xs font-bold text-slate-800 dark:text-slate-100">
                Перетащите файл резюме
              </div>
              <div className="mt-0.5 text-[11px] text-slate-400">
                PDF, DOCX до 50 МБ или нажмите для выбора на компьютере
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
                          "flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-[10px] font-extrabold",
                          isPdf
                            ? "bg-rose-50 text-rose-600 dark:bg-rose-950 dark:text-rose-300"
                            : "bg-brand-50 text-brand-600 dark:bg-brand-950 dark:text-brand-300",
                        )}
                      >
                        {isPdf ? "PDF" : "DOCX"}
                      </div>
                      <div className="min-w-0 flex-1">
                        <div className="truncate text-xs font-bold text-slate-900 dark:text-white">
                          {res.title}
                        </div>
                        <div className="text-[11px] text-slate-400">
                          {ver
                            ? formatBytes(ver.sizeBytes)
                            : "Ожидает загрузки"}{" "}
                          • v{res.version}
                        </div>
                      </div>
                    </div>

                    <div className="flex items-center justify-between gap-2">
                      <button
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
                        {!res.activeVersionId
                          ? "Обработка"
                          : res.isPrimary
                            ? "• Готово • Основное резюме"
                            : "Готово • Сделать основным"}
                      </button>

                      <div className="flex items-center gap-1">
                        <button
                          type="button"
                          disabled={!res.activeVersionId}
                          onClick={async () => {
                            try {
                              const { url } = await bffFetch<{ url: string }>(
                                "/api/bff/candidates/me",
                                {
                                  json: {
                                    action: "download",
                                    resumeId: res.resumeId,
                                  },
                                },
                              );
                              window.location.assign(url);
                            } catch (e) {
                              notify(
                                e instanceof Error
                                  ? e.message
                                  : "Не удалось скачать резюме",
                                "error",
                              );
                            }
                          }}
                          title="Скачать резюме"
                          className="rounded p-1 text-slate-400 hover:text-brand-600"
                        >
                          <Download className="h-3.5 w-3.5" />
                        </button>
                        <button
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
                        </button>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          </section>

          {/* Profile Completeness Indicator */}
          <section className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card">
            <div className="flex items-center justify-between text-xs font-bold">
              <span>Заполненность профиля</span>
              <span className="text-brand-600">{completeness.percent}%</span>
            </div>
            <div className="mt-2.5 h-2 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
              <div
                className="h-full rounded-full bg-brand-600 transition-all"
                style={{ width: `${completeness.percent}%` }}
              />
            </div>
            <p className="mt-2.5 text-[11px] leading-relaxed text-slate-500">
              {completeness.hint}
            </p>
          </section>
        </aside>
      </div>

      {/* Add Skill Modal */}
      {skillModalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 backdrop-blur-sm p-4">
          <div className="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-6 shadow-elevated">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold">Добавить навык</h3>
              <button
                type="button"
                onClick={() => setSkillModalOpen(false)}
                className="text-slate-400 hover:text-slate-600"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <form
              onSubmit={skillForm.handleSubmit((vals) =>
                profileActionMutation.mutate({ action: "add_skill", ...vals }),
              )}
              className="mt-4 space-y-3"
            >
              <div>
                <label className="block text-xs font-semibold mb-1">
                  Технология или инструмент
                </label>
                <input
                  {...skillForm.register("displayName")}
                  placeholder="Например: Kubernetes / OpenFGA"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-sm"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold mb-1">
                    Уровень
                  </label>
                  <select
                    {...skillForm.register("selfAssessedLevel")}
                    className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                  >
                    <option value="SKILL_LEVEL_BEGINNER">Начальный</option>
                    <option value="SKILL_LEVEL_INTERMEDIATE">Средний</option>
                    <option value="SKILL_LEVEL_ADVANCED">Продвинутый</option>
                    <option value="SKILL_LEVEL_EXPERT">Эксперт</option>
                  </select>
                </div>
                <div>
                  <label className="block text-xs font-semibold mb-1">
                    Лет опыта
                  </label>
                  <input
                    type="number"
                    step={0.5}
                    {...skillForm.register("years")}
                    className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                  />
                </div>
              </div>
              <div>
                <label className="block text-xs font-semibold mb-1">
                  Специализация (теги через запятую)
                </label>
                <input
                  {...skillForm.register("subTags")}
                  placeholder="Helm, Operators"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                />
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setSkillModalOpen(false)}
                  className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-semibold"
                >
                  Отмена
                </button>
                <button
                  type="submit"
                  className="rounded-xl bg-brand-600 px-4 py-2 text-xs font-semibold text-white"
                >
                  Сохранить навык
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Add Experience Modal */}
      {expModalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 backdrop-blur-sm p-4">
          <div className="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-6 shadow-elevated">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold">Добавить опыт работы</h3>
              <button
                type="button"
                onClick={() => setExpModalOpen(false)}
                className="text-slate-400 hover:text-slate-600"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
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
                <label className="block text-xs font-semibold mb-1">
                  Должность
                </label>
                <input
                  {...expForm.register("title")}
                  placeholder="Senior Backend Developer"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                />
              </div>
              <div>
                <label className="block text-xs font-semibold mb-1">
                  Компания
                </label>
                <input
                  {...expForm.register("companyName")}
                  placeholder="ООО «Технологии»"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold mb-1">
                    Год начала
                  </label>
                  <input
                    type="number"
                    {...expForm.register("startYear")}
                    className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold mb-1">
                    Год окончания (пусто = н.в.)
                  </label>
                  <input
                    type="number"
                    {...expForm.register("endYear")}
                    className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                  />
                </div>
              </div>
              <div>
                <label className="block text-xs font-semibold mb-1">
                  Описание задач и результатов
                </label>
                <textarea
                  rows={3}
                  {...expForm.register("description")}
                  placeholder="Ключевые достижения..."
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 p-3 text-xs"
                />
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setExpModalOpen(false)}
                  className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-semibold"
                >
                  Отмена
                </button>
                <button
                  type="submit"
                  className="rounded-xl bg-brand-600 px-4 py-2 text-xs font-semibold text-white"
                >
                  Добавить запись
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
