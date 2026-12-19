"use client";
import { WorkHistory } from "@/features/work-history";
import { WorkspaceError, WorkspaceState } from "@/components/workspace-state";
import { WORK_FORMAT_LABELS } from "@/lib/utils";
import { useWatch } from "react-hook-form";
import { Skeleton } from "@/components/ui/skeleton";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Controller } from "react-hook-form";
import { Switch } from "@/components/ui/switch";
import { Choice } from "@/components/choice";
import { Progress } from "@/components/ui/progress";
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog";

import React, { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  CloudUpload,
  Download,
  Eye,
  FileText,
  GraduationCap,
  Pencil,
  Plus,
  Save,
  Trash2,
} from "lucide-react";
import { calculateProfileCompleteness } from "@/domain/policies";
import {
  addSkillSchema,
  candidateProfileUpdateSchema,
  type AddSkillValues,
  type CandidateProfileUpdateValues,
} from "@/domain/schemas";
import type { CandidateProfile } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import {
  JOB_SEARCH_STATUS_LABELS,
  cn,
  formatBytes,
  formatRubles,
  SKILL_LEVEL_LABELS,
} from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function CandidateProfilePage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const [editingHeader, setEditingHeader] = useState(false);
  const [aboutOpen, setAboutOpen] = useState(false);
  const [skillModalOpen, setSkillModalOpen] = useState(false);
  const [dragActive, setDragActive] = useState(false);

  const [education, setEducation] =
    useState<CandidateProfile["educations"][number]>();
  const [removing, setRemoving] = useState(false);
  const [skill, setSkill] = useState<CandidateProfile["skills"][number]>();
  const [educationOpen, setEducationOpen] = useState(false);
  const { data, isLoading, refetch } = useQuery<{ profile: CandidateProfile }>({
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
      preferredFormats: [],
      searchStatus: "JOB_SEARCH_STATUS_NOT_LOOKING",
      visibility: "PROFILE_VISIBILITY_PRIVATE",
      contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
    },
  });

  const lastProfile = useRef<CandidateProfile | undefined>(undefined);
  useEffect(() => {
    if (profile && profile !== lastProfile.current) {
      lastProfile.current = profile;
      form.reset(
        {
          displayName: profile.displayName,
          headline: profile.headline,
          location: profile.location,
          expectedSalaryNet: profile.expectedSalaryNet,
          about: profile.about ?? "",
          preferredFormats: profile.preferredFormats.filter(
            (f) => f !== "WORK_FORMAT_UNSPECIFIED",
          ),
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
        },
        { keepDirtyValues: true },
      );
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
    },
  });

  const saveProfileMutation = useMutation({
    mutationFn: (values: CandidateProfileUpdateValues) =>
      bffFetch<{ profile: CandidateProfile }>("/api/bff/candidates/me", {
        method: "PATCH",
        json: values,
      }),
    onSuccess: async (_, values) => {
      form.reset(values);
      await qc.invalidateQueries({ queryKey: ["bff", "candidates"] });
      setEditingHeader(false);
      notify("Профиль обновлён", "success");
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
      if (vars.action === "update_about") {
        setAboutOpen(false);
        notify("Описание сохранено");
      } else if (vars.action === "generate_resume") {
        notify("Резюме проверено и сохранено", "success");
      } else if (String(vars.action).endsWith("_education")) {
        setEducationOpen(false);
        notify("Образование обновлено", "success");
      } else if (
        vars.action === "hide_contacts" ||
        vars.action === "set_visibility"
      ) {
        notify("Настройки видимости сохранены", "success");
      } else if (vars.action === "upload_resume") {
        notify("Резюме загружено", "success");
      } else if (vars.action === "set_primary_resume") {
        notify("Основное резюме по умолчанию обновлено", "success");
      } else if (String(vars.action).endsWith("_skill")) {
        setSkillModalOpen(false);
        skillForm.reset();
        notify("Навыки обновлены", "success");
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

  if (isLoading) return <Skeleton className="h-96 rounded-xl" />;
  if (!profile) return <WorkspaceError retry={() => refetch()} />;
  const completeness = calculateProfileCompleteness(profile);
  const facts = [
    profile.location,
    ...profile.preferredFormats.map((f) => WORK_FORMAT_LABELS[f]),
    profile.expectedSalaryNet > 0
      ? "от " + formatRubles(profile.expectedSalaryNet) + " в месяц"
      : "",
  ].filter(Boolean);
  return (
    <div className="workspace-page">
      <Card asChild className="overflow-hidden">
        <section>
          <div className="grid gap-6 p-5 sm:p-8 xl:grid-cols-[minmax(0,1fr)_21rem] xl:items-center">
            <div className="min-w-0">
              <div className="flex items-center gap-4 sm:gap-6">
                <div className="grid size-16 shrink-0 place-items-center rounded-2xl bg-brand-600 text-xl font-semibold text-white sm:size-24 sm:text-3xl">
                  {profile.initials}
                </div>
                <div className="min-w-0 [overflow-wrap:anywhere]">
                  <h1 className="text-2xl font-semibold leading-tight sm:text-3xl">
                    {profile.displayName}
                  </h1>
                  <p className="mt-1 text-base text-muted-foreground sm:text-lg">
                    {profile.headline || "Профиль соискателя"}
                  </p>
                  {facts.length > 0 && (
                    <p className="mt-2 text-sm text-muted-foreground">
                      {facts.join(" · ")}
                    </p>
                  )}
                </div>
              </div>
              <div className="mt-6 grid gap-2 sm:flex sm:flex-wrap">
                <Button
                  onClick={() => setEditingHeader(true)}
                  disabled={editingHeader}
                >
                  <Pencil />
                  Редактировать профиль
                </Button>
                <Button asChild variant="outline">
                  <Link href={`/recruiter/talents/${profile.candidateId}`}>
                    <Eye />
                    Как видит работодатель
                  </Link>
                </Button>
              </div>
            </div>
            <div className="space-y-3 rounded-xl bg-muted/60 p-5">
              <div className="grid gap-2 border-b pb-4">
                <span className="text-sm font-medium">Статус поиска</span>
                <Choice
                  disabled={
                    profileActionMutation.isPending ||
                    saveProfileMutation.isPending
                  }
                  className="w-full bg-background"
                  label="Статус поиска"
                  value={currentSearchStatus}
                  options={Object.entries(JOB_SEARCH_STATUS_LABELS)
                    .filter(([key]) => key !== "JOB_SEARCH_STATUS_UNSPECIFIED")
                    .map(([value, label]) => ({ value, label }))}
                  onChange={(searchStatus) =>
                    profileActionMutation.mutate({
                      action: "set_search_status",
                      searchStatus,
                    })
                  }
                />
              </div>
              <div className="flex items-center justify-between gap-2 text-sm font-medium">
                Профиль заполнен
                <span className="text-xl font-semibold tabular-nums text-brand-600 dark:text-brand-300">
                  {completeness.percent}%
                </span>
              </div>
              <Progress
                aria-label="Заполненность профиля"
                value={completeness.percent}
              />
              <p className="text-sm leading-5 text-muted-foreground">
                {completeness.hint}
              </p>
            </div>
          </div>

          {editingHeader && (
            <form
              className="border-t p-5 sm:p-8 grid gap-5 sm:grid-cols-2"
              onSubmit={form.handleSubmit((values) =>
                saveProfileMutation.mutate(values),
              )}
            >
              <dl className="grid gap-4 sm:col-span-2 sm:grid-cols-3">
                {[
                  ["Фамилия", profile.familyName],
                  ["Имя", profile.givenName],
                  ["Отчество", profile.middleName],
                ].map(([label, value]) => (
                  <div key={label}>
                    <dt className="text-sm text-muted-foreground">{label}</dt>
                    <dd className="font-medium [overflow-wrap:anywhere]">
                      {value || "—"}
                    </dd>
                  </div>
                ))}
              </dl>
              <div>
                <Label
                  htmlFor="field-displayName"
                  className="block text-sm font-medium mb-2"
                >
                  Имя для резюме
                </Label>
                <Input
                  id="field-displayName"
                  {...form.register("displayName")}
                />
              </div>
              <div>
                <Label
                  htmlFor="field-headline"
                  className="block text-sm font-medium mb-2"
                >
                  Желаемая должность
                </Label>
                <Input id="field-headline" {...form.register("headline")} />
              </div>
              <div>
                <Label
                  htmlFor="field-location"
                  className="block text-sm font-medium mb-2"
                >
                  Город
                </Label>
                <Input id="field-location" {...form.register("location")} />
              </div>
              <div>
                <Label
                  htmlFor="field-expectedSalaryNet"
                  className="block text-sm font-medium mb-2"
                >
                  Ожидаемый доход на руки (₽)
                </Label>
                <Input
                  id="field-expectedSalaryNet"
                  type="number"
                  step={1}
                  {...form.register("expectedSalaryNet")}
                />
              </div>
              <div className="grid gap-2 sm:col-span-2">
                <Label htmlFor="about-me">О себе</Label>
                <Textarea
                  rows={5}
                  id="about-me"
                  maxLength={2000}
                  placeholder="Расскажите, над чем работали и какие задачи хотите решать"
                  {...form.register("about")}
                />
              </div>
              <fieldset className="sm:col-span-2">
                <legend className="mb-2 text-sm font-medium">
                  Формат работы
                </legend>
                <div className="flex flex-wrap gap-2">
                  <Controller
                    control={form.control}
                    name="preferredFormats"
                    render={({ field }) => (
                      <>
                        {(
                          [
                            "WORK_FORMAT_OFFICE",
                            "WORK_FORMAT_HYBRID",
                            "WORK_FORMAT_REMOTE",
                          ] as const
                        ).map((f) => {
                          const values = field.value ?? [];
                          const selected = values.includes(f);
                          return (
                            <Button
                              key={f}
                              type="button"
                              aria-pressed={selected}
                              variant={selected ? "default" : "outline"}
                              onClick={() =>
                                field.onChange(
                                  selected
                                    ? values.filter((v) => v !== f)
                                    : [...values, f],
                                )
                              }
                            >
                              {WORK_FORMAT_LABELS[f]}
                            </Button>
                          );
                        })}
                      </>
                    )}
                  />
                </div>
              </fieldset>
              {Object.values(form.formState.errors).map((e) => (
                <p
                  role="alert"
                  key={e.message}
                  className="text-sm text-destructive sm:col-span-2"
                >
                  {e.message}
                </p>
              ))}
              <div className="flex flex-wrap gap-2 sm:col-span-2">
                <Button
                  type="submit"
                  disabled={
                    saveProfileMutation.isPending ||
                    profileActionMutation.isPending
                  }
                >
                  <Save />
                  Сохранить изменения
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  disabled={saveProfileMutation.isPending}
                  onClick={() => {
                    form.reset();
                    setEditingHeader(false);
                  }}
                >
                  Отмена
                </Button>
              </div>
            </form>
          )}
        </section>
      </Card>
      <div className="grid gap-6 xl:grid-cols-12">
        <div className="min-w-0 space-y-6 xl:col-span-8">
          <Card className="space-y-4 p-5 sm:p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <h2 className="text-lg font-semibold">О себе</h2>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setAboutOpen(true)}
                disabled={editingHeader}
              >
                {profile.about ? (
                  <>
                    <Pencil />
                    Изменить
                  </>
                ) : (
                  <>
                    <Plus />
                    Добавить описание
                  </>
                )}
              </Button>
            </div>
            {profile.about ? (
              <p className="whitespace-pre-wrap text-sm leading-7 [overflow-wrap:anywhere]">
                {profile.about}
              </p>
            ) : (
              <WorkspaceState
                compact
                kind="file"
                title="Добавьте короткий рассказ о себе"
                description="Расскажите о своих проектах и результатах."
              />
            )}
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
                    Технологии, инструменты и ваша оценка уровня
                  </p>
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    setSkill(undefined);
                    skillForm.reset({
                      displayName: "",
                      selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
                    });
                    setSkillModalOpen(true);
                  }}
                >
                  <Plus />
                  Добавить навык
                </Button>
              </div>

              <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                {!profile.skills.length && (
                  <div className="sm:col-span-2">
                    <WorkspaceState
                      compact
                      kind="skills"
                      title="Какими инструментами вы пользуетесь?"
                      description="Начните с навыков, которые нужны на желаемой должности."
                    />
                  </div>
                )}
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
                      <Button
                        variant="ghost"
                        size="icon"
                        aria-label={"Изменить навык " + sk.displayName}
                        onClick={() => {
                          setSkill(sk);
                          skillForm.reset({
                            displayName: sk.displayName,
                            selfAssessedLevel:
                              sk.selfAssessedLevel === "SKILL_LEVEL_UNSPECIFIED"
                                ? "SKILL_LEVEL_BEGINNER"
                                : sk.selfAssessedLevel,
                          });
                          setSkillModalOpen(true);
                        }}
                      >
                        <Pencil />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        aria-label={"Удалить навык " + sk.displayName}
                        onClick={() =>
                          profileActionMutation.mutate({
                            action: "remove_skill",
                            skillKey: sk.skillKey,
                          })
                        }
                      >
                        <Trash2 />
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </section>
          </Card>
          <WorkHistory items={profile.experiences} />{" "}
          <Card className="space-y-5 p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <h2 className="text-lg font-semibold">Образование</h2>
              <Button
                variant="outline"
                size="sm"
                onClick={() => {
                  setEducation(undefined);
                  setRemoving(false);
                  setEducationOpen(true);
                }}
              >
                <Plus />
                Добавить образование
              </Button>
            </div>
            <div className="space-y-4">
              {!profile.educations.length && (
                <WorkspaceState
                  compact
                  kind="education"
                  title="Где вы учились?"
                  description="Укажите учебное заведение, специальность или пройденный курс."
                />
              )}
              {profile.educations.map((edu) => (
                <div
                  key={edu.educationId}
                  className="relative border-l-2 border-slate-300 dark:border-slate-700 pl-4 space-y-1"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3 className="flex items-center gap-1.5 text-sm font-semibold text-slate-900 dark:text-white">
                      <GraduationCap className="h-4 w-4 text-slate-500" />
                      {[edu.institution, edu.degree]
                        .filter(Boolean)
                        .join(" · ")}
                    </h3>
                    <div className="flex">
                      <Button
                        size="icon"
                        variant="ghost"
                        aria-label={"Изменить образование " + edu.institution}
                        onClick={() => {
                          setEducation(edu);
                          setRemoving(false);
                          setEducationOpen(true);
                        }}
                      >
                        <Pencil />
                      </Button>
                      <Button
                        size="icon"
                        variant="ghost"
                        aria-label={"Удалить образование " + edu.institution}
                        onClick={() => {
                          setEducation(edu);
                          setRemoving(true);
                          setEducationOpen(true);
                        }}
                      >
                        <Trash2 />
                      </Button>
                    </div>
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
                    {[edu.fieldOfStudy, edu.program]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                </div>
              ))}
            </div>
          </Card>
        </div>

        {/* Right 4 columns: Privacy (152-FZ), Resume Files, Completeness */}
        <aside className="xl:col-span-4 space-y-6">
          <Card className="space-y-4 p-5 sm:p-6">
            <h2 className="text-lg">Видимость профиля</h2>
            <div className="flex items-center justify-between gap-3">
              <Label htmlFor="discoverable">
                Показывать в поиске работодателей
              </Label>
              <Switch
                id="discoverable"
                disabled={
                  profileActionMutation.isPending ||
                  saveProfileMutation.isPending
                }
                checked={currentVisibility === "PROFILE_VISIBILITY_RECRUITERS"}
                onCheckedChange={(checked) =>
                  profileActionMutation.mutate({
                    action: "set_visibility",
                    visibility: checked
                      ? "PROFILE_VISIBILITY_RECRUITERS"
                      : "PROFILE_VISIBILITY_PRIVATE",
                  })
                }
              />
            </div>
            <p className="text-sm leading-6 text-muted-foreground">
              {currentVisibility === "PROFILE_VISIBILITY_RECRUITERS"
                ? "Работодатели могут найти ваше резюме и написать вам в чате."
                : "Работодатели не увидят ваш профиль в результатах поиска."}
            </p>
            {currentContactVisibility !== "CONTACT_VISIBILITY_HIDDEN" && (
              <Button
                variant="outline"
                disabled={profileActionMutation.isPending}
                onClick={() =>
                  profileActionMutation.mutate({ action: "hide_contacts" })
                }
              >
                Скрыть телефон и почту
              </Button>
            )}
            <p className="border-t pt-4 text-sm leading-6 text-muted-foreground">
              Контакты, которые вы сами добавили в текст резюме или сообщений,
              видны получателям.
            </p>
          </Card>
          {/* Uploaded Resume Files Card */}
          <Card asChild className="p-5 space-y-4">
            <section>
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <FileText className="h-4 w-4 text-brand-600" />
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
                    Резюме
                  </h2>
                </div>
                <Badge
                  variant="outline"
                  className="rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-semibold text-slate-600 dark:text-slate-300"
                >
                  {profile.resumes.length}
                </Badge>
              </div>

              <div className="space-y-3">
                <h3 className="font-medium">Составить резюме из профиля</h3>
                <p className="text-sm text-muted-foreground">
                  В PDF войдут сохранённые сведения о работе, образовании и
                  навыках. Телефон и почту автоматически не добавляем.
                </p>
                <div className="flex flex-wrap gap-2">
                  <Button asChild variant="outline">
                    <a download href="/api/bff/candidates/me?format=pdf">
                      Скачать PDF
                    </a>
                  </Button>
                  <Button
                    disabled={profileActionMutation.isPending || editingHeader}
                    onClick={() =>
                      profileActionMutation.mutate({
                        action: "generate_resume",
                      })
                    }
                  >
                    {profileActionMutation.isPending &&
                    profileActionMutation.variables.action === "generate_resume"
                      ? "Проверяем файл…"
                      : "Сохранить в профиле"}
                  </Button>
                </div>
              </div>
              <Input
                ref={fileInputRef}
                type="file"
                accept=".pdf,.docx,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
                onChange={(e) => handleFilesSelected(e.target.files)}
                className="hidden"
              />

              <button
                type="button"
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
                  "w-full cursor-pointer rounded-xl border-2 border-dashed p-5 text-center transition",
                  dragActive
                    ? "border-brand-500 bg-brand-50/60 dark:bg-brand-950/40"
                    : "border-slate-200 dark:border-slate-700 hover:border-brand-400",
                )}
              >
                <CloudUpload className="mx-auto h-6 w-6 text-brand-600" />
                <div className="mt-2 text-xs font-semibold text-slate-800 dark:text-slate-100">
                  Загрузить резюме
                </div>
                <div className="mt-0.5 text-[11px] text-slate-400">
                  PDF или DOCX до 32 МБ
                </div>
              </button>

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
                          <div className="text-xs text-muted-foreground">
                            {ver?.sizeBytes
                              ? formatBytes(ver.sizeBytes) + " · "
                              : ""}
                            {res.downloadable
                              ? "Готово к скачиванию"
                              : "Недоступно для скачивания"}{" "}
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
                            ? "Основное резюме"
                            : "Сделать основным"}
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
        </aside>
      </div>
      <Dialog open={aboutOpen} onOpenChange={setAboutOpen}>
        <DialogContent aria-describedby={undefined}>
          <DialogTitle>О себе</DialogTitle>
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault();
              profileActionMutation.mutate({
                action: "update_about",
                about: new FormData(e.currentTarget).get("about"),
              });
            }}
          >
            <Label className="grid gap-2">
              Профессиональное описание
              <Textarea
                name="about"
                defaultValue={profile.about}
                maxLength={2000}
                className="min-h-36 max-h-80"
                placeholder="Расскажите о проектах, своей роли и результатах"
              />
            </Label>
            <div className="flex justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => setAboutOpen(false)}
              >
                Отмена
              </Button>
              <Button disabled={profileActionMutation.isPending} type="submit">
                Сохранить
              </Button>
            </div>
          </form>
        </DialogContent>
      </Dialog>
      <Dialog open={educationOpen} onOpenChange={setEducationOpen}>
        <DialogContent aria-describedby={undefined}>
          <DialogTitle>
            {removing
              ? "Удалить образование?"
              : education
                ? "Изменить образование"
                : "Добавить образование"}
          </DialogTitle>
          {removing ? (
            <>
              <p>{education?.institution}</p>
              <Button
                variant="destructive"
                disabled={profileActionMutation.isPending}
                onClick={() =>
                  profileActionMutation.mutate({
                    action: "remove_education",
                    educationId: education?.educationId,
                    version: education?.version,
                  })
                }
              >
                Удалить
              </Button>
            </>
          ) : (
            <form
              className="space-y-4"
              onSubmit={(e) => {
                e.preventDefault();
                profileActionMutation.mutate({
                  action: education ? "update_education" : "add_education",
                  educationId: education?.educationId,
                  version: education?.version,
                  ...Object.fromEntries(new FormData(e.currentTarget)),
                });
              }}
            >
              <Label className="grid gap-2">
                Учебное заведение
                <Input
                  name="institution"
                  defaultValue={education?.institution}
                  required
                  maxLength={300}
                  pattern=".*\S.*"
                />
              </Label>
              <Label className="grid gap-2">
                Специальность
                <Input
                  name="fieldOfStudy"
                  defaultValue={education?.fieldOfStudy}
                  maxLength={300}
                />
              </Label>
              <Label className="grid gap-2">
                Программа
                <Input
                  name="program"
                  defaultValue={education?.program}
                  maxLength={300}
                />
              </Label>
              <Label className="grid gap-2">
                Степень или квалификация
                <Input
                  name="degree"
                  defaultValue={education?.degree}
                  maxLength={200}
                />
              </Label>
              <Button type="submit" disabled={profileActionMutation.isPending}>
                Сохранить образование
              </Button>
            </form>
          )}
        </DialogContent>
      </Dialog>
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
            <DialogTitle className="pr-6">
              {skill ? "Изменить навык" : "Добавить навык"}
            </DialogTitle>
            <form
              onSubmit={skillForm.handleSubmit((vals) =>
                profileActionMutation.mutate({
                  action: skill ? "update_skill" : "add_skill",
                  originalKey: skill?.skillKey,
                  ...vals,
                }),
              )}
              className="mt-4 space-y-3"
            >
              <div>
                <Label
                  htmlFor="skill-displayName"
                  className="block text-sm font-medium mb-2"
                >
                  Технология или инструмент
                </Label>
                <Input
                  id="skill-displayName"
                  {...skillForm.register("displayName")}
                  required
                  pattern=".*\S.*"
                  placeholder="Например, PostgreSQL"
                  className="dark:bg-slate-950"
                />
              </div>
              <div className="grid gap-3">
                <div>
                  <Label className="block text-sm font-medium mb-2">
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
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <Button
                  variant="outline"
                  type="button"
                  onClick={() => setSkillModalOpen(false)}
                >
                  Отмена
                </Button>
                <Button
                  disabled={profileActionMutation.isPending}
                  type="submit"
                >
                  Сохранить навык
                </Button>
              </div>
            </form>
          </DialogContent>
        </Dialog>
      )}
    </div>
  );
}
