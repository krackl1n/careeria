"use client";
import { useWatch } from "react-hook-form";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import dynamic from "next/dynamic";
import { experienceLabel } from "@/domain/vacancy-content";
const DescriptionEditor = dynamic(
  () => import("./description-editor").then((m) => m.DescriptionEditor),
  { ssr: false },
);
import { Controller } from "react-hook-form";
import { Choice } from "@/components/choice";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  CheckCircle2,
  Circle,
  Info,
  MapPin,
  Plus,
  Save,
  Send,
  ShieldCheck,
  Wallet,
  X,
} from "lucide-react";
import { evaluateVacancyReadiness } from "@/domain/policies";
import {
  vacancyBuilderSchema,
  type VacancyBuilderValues,
} from "@/domain/schemas";
import type { Vacancy } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export function VacancyBuilderForm({
  existingVacancy,
}: {
  existingVacancy?: Vacancy;
}) {
  const router = useRouter();
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [skillInput, setSkillInput] = useState("");
  const [submittingMode, setSubmittingMode] = useState<
    "draft" | "publish" | null
  >(null);

  const normalizeSeniority = (
    val?: Vacancy["seniority"],
  ): VacancyBuilderValues["seniority"] =>
    !val || val === "SENIORITY_LEVEL_UNSPECIFIED"
      ? "SENIORITY_LEVEL_SENIOR"
      : val;

  const normalizeWorkFormat = (
    val?: Vacancy["workFormat"],
  ): VacancyBuilderValues["workFormat"] =>
    !val || val === "WORK_FORMAT_UNSPECIFIED" ? "WORK_FORMAT_REMOTE" : val;

  const normalizeEmploymentType = (
    val?: Vacancy["employmentType"],
  ): VacancyBuilderValues["employmentType"] =>
    !val || val === "EMPLOYMENT_TYPE_UNSPECIFIED"
      ? "EMPLOYMENT_TYPE_FULL_TIME"
      : val;

  const normalizeTaxBasis = (
    val?: Vacancy["compensation"]["taxBasis"],
  ): VacancyBuilderValues["taxBasis"] =>
    !val || val === "TAX_BASIS_UNSPECIFIED" ? "TAX_BASIS_NET" : val;

  const form = useForm<
    import("zod").input<typeof vacancyBuilderSchema>,
    unknown,
    VacancyBuilderValues
  >({
    resolver: zodResolver(vacancyBuilderSchema),
    defaultValues: {
      title: existingVacancy?.title ?? "",
      seniority: normalizeSeniority(existingVacancy?.seniority),
      specialization:
        existingVacancy?.specialization === "UNSPECIFIED"
          ? undefined
          : existingVacancy?.specialization || "SOFTWARE_DEV",
      workFormat: normalizeWorkFormat(existingVacancy?.workFormat),
      employmentType: normalizeEmploymentType(existingVacancy?.employmentType),
      location: existingVacancy?.location ?? "",
      requiredExperienceYears: existingVacancy?.requiredExperienceYears ?? 0,
      salaryMin: existingVacancy?.compensation.minimum,
      salaryMax: existingVacancy?.compensation.maximum,
      taxBasis: normalizeTaxBasis(existingVacancy?.compensation.taxBasis),
      skills: existingVacancy?.skills ?? [],
      description: existingVacancy?.description ?? "",
    },
  });

  useEffect(() => {
    if (existingVacancy) {
      form.reset({
        title: existingVacancy.title,
        seniority: normalizeSeniority(existingVacancy.seniority),
        specialization:
          existingVacancy.specialization === "UNSPECIFIED"
            ? undefined
            : existingVacancy.specialization,
        workFormat: normalizeWorkFormat(existingVacancy.workFormat),
        employmentType: normalizeEmploymentType(existingVacancy.employmentType),
        location: existingVacancy.location,

        requiredExperienceYears: existingVacancy.requiredExperienceYears,
        salaryMin: existingVacancy.compensation.minimum,
        salaryMax: existingVacancy.compensation.maximum,
        taxBasis: normalizeTaxBasis(existingVacancy.compensation.taxBasis),
        skills: existingVacancy.skills,
        description: existingVacancy.description,
      });
    }
  }, [existingVacancy, form]);

  const watched = useWatch({
    control: form.control,
    compute: (values) => values,
  });
  const readiness = evaluateVacancyReadiness({
    title: watched.title,
    location: watched.location,
    salaryMin: Number(watched.salaryMin),
    salaryMax: Number(watched.salaryMax),
    description: watched.description,
    skillsCount: watched.skills.length,
  });

  const addSkillTag = () => {
    const trimmed = skillInput.trim();
    if (!trimmed) return;
    const key = trimmed.toLowerCase().replace(/[^a-zа-я0-9]+/gi, "-");
    if (!watched.skills.some((s) => s.skillKey === key)) {
      form.setValue(
        "skills",
        [...watched.skills, { skillKey: key, displayName: trimmed }],
        { shouldValidate: true },
      );
    }
    setSkillInput("");
  };

  const removeSkillTag = (skillKey: string) => {
    form.setValue(
      "skills",
      watched.skills.filter((s) => s.skillKey !== skillKey),
      { shouldValidate: true },
    );
  };

  const submitWithMode = (publish: boolean) =>
    form.handleSubmit(async (values) => {
      setSubmittingMode(publish ? "publish" : "draft");
      try {
        if (existingVacancy) {
          await bffFetch(`/api/bff/vacancies/${existingVacancy.vacancyId}`, {
            method: "PATCH",
            json: {
              ...values,
              publish,
              expectedVersion: existingVacancy.version,
            },
          });
        } else {
          await bffFetch("/api/bff/vacancies", {
            method: "POST",
            json: { ...values, publish },
          });
        }
        await qc.invalidateQueries({ queryKey: ["bff", "vacancies"] });
        notify(
          publish
            ? "Вакансия успешно опубликована в открытом каталоге!"
            : existingVacancy
              ? "Изменения сохранены"
              : "Черновик вакансии сохранён",
          "success",
        );
        router.push("/recruiter/vacancies");
      } catch (err) {
        notify(
          err instanceof Error ? err.message : "Ошибка сохранения вакансии",
          "error",
        );
      } finally {
        setSubmittingMode(null);
      }
    })();

  return (
    <div className="mx-auto max-w-6xl space-y-5">
      {/* Top Action Header (Fig 4.17) */}
      <Card className="p-4 sm:p-5 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-3">
          <Link
            href="/recruiter/vacancies"
            className="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <ArrowLeft className="h-4 w-4" />
          </Link>
          <h1 className="text-lg font-semibold text-slate-900 dark:text-white">
            Создание и публикация вакансии
          </h1>
          <Badge
            variant="outline"
            className="rounded-full bg-amber-50 dark:bg-amber-950 px-2.5 py-0.5 text-xs font-semibold text-amber-700 dark:text-amber-300"
          >
            •{" "}
            {existingVacancy?.status === "VACANCY_STATUS_PUBLISHED"
              ? "Опубликована"
              : "Черновик"}
          </Badge>
          <span className="text-xs text-slate-400">
            • Автопроверка полноты включена
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <Button
            variant="plain"
            size="auto"
            type="button"
            onClick={() => submitWithMode(false)}
            disabled={submittingMode !== null}
            className="inline-flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 hover:bg-slate-100 px-4 py-2 text-xs font-semibold text-slate-700 dark:text-slate-200 transition"
          >
            <Save className="h-3.5 w-3.5" />
            {existingVacancy ? "Сохранить изменения" : "Сохранить черновик"}
          </Button>

          <Button
            variant="success"
            size="auto"
            type="button"
            onClick={() => submitWithMode(true)}
            disabled={
              !readiness.ready ||
              !watched.specialization ||
              submittingMode !== null
            }
            className="gap-2 px-4 py-2 text-xs"
          >
            <CheckCircle2 className="h-4 w-4" />
            Опубликовать вакансию
          </Button>
        </div>
      </Card>

      {/* Main 2-column layout: Form + Readiness Panel (Fig 4.17) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Left Form (8 cols) */}
        <Card className="lg:col-span-8 p-6 space-y-5">
          <div className="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3.5">
            <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
              Форма описания вакансии
            </h2>
            <span className="text-xs text-slate-400">
              Основной рабочий профиль
            </span>
          </div>

          {/* Job Title */}
          <div>
            <Label
              htmlFor="field-title"
              className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5"
            >
              Название должности <span className="text-rose-500">*</span>
            </Label>
            <div className="relative">
              <Input
                id="field-title"
                {...form.register("title")}
                placeholder="Старший разработчик программного обеспечения"
                className="dark:bg-slate-950 pl-3.5 pr-10 font-medium"
              />
              {watched.title.trim().length >= 4 && (
                <CheckCircle2 className="absolute right-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-emerald-600" />
              )}
            </div>
            {form.formState.errors.title && (
              <p className="mt-1 text-xs text-rose-600">
                {form.formState.errors.title.message}
              </p>
            )}
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label>Специализация</Label>
              <Controller
                name="specialization"
                control={form.control}
                render={({ field }) => (
                  <Choice
                    label="Специализация"
                    value={field.value ?? ""}
                    onChange={field.onChange}
                    options={[
                      { value: "SOFTWARE_DEV", label: "Разработка" },
                      { value: "ANALYTICS", label: "Аналитика" },
                      { value: "QA", label: "Тестирование" },
                      { value: "DESIGN_UX", label: "Дизайн" },
                      { value: "MANAGEMENT", label: "Управление" },
                    ]}
                  />
                )}
              />
            </div>
            <div className="space-y-2">
              <Label>Занятость</Label>
              <Controller
                name="employmentType"
                control={form.control}
                render={({ field }) => (
                  <Choice
                    label="Занятость"
                    value={field.value ?? ""}
                    onChange={field.onChange}
                    options={[
                      { value: "EMPLOYMENT_TYPE_FULL_TIME", label: "Полная" },
                      {
                        value: "EMPLOYMENT_TYPE_PART_TIME",
                        label: "Частичная",
                      },
                      { value: "EMPLOYMENT_TYPE_CONTRACT", label: "Контракт" },
                      {
                        value: "EMPLOYMENT_TYPE_INTERNSHIP",
                        label: "Стажировка",
                      },
                    ]}
                  />
                )}
              />
            </div>
          </div>
          {/* 3-col: Seniority, Format, City */}
          <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-3">
            <div>
              <Label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                Уровень позиции <span className="text-rose-500">*</span>
              </Label>
              <Controller
                name="seniority"
                control={form.control}
                render={({ field }) => (
                  <Choice
                    label="Уровень позиции"
                    value={field.value ?? ""}
                    onChange={field.onChange}
                    onBlur={field.onBlur}
                    triggerRef={field.ref}
                    options={
                      [
                        { value: "SENIORITY_LEVEL_INTERN", label: "Стажёр" },
                        {
                          value: "SENIORITY_LEVEL_JUNIOR",
                          label: "Младший специалист",
                        },
                        {
                          value: "SENIORITY_LEVEL_MIDDLE",
                          label: "Средний специалист",
                        },
                        {
                          value: "SENIORITY_LEVEL_SENIOR",
                          label: "Старший специалист",
                        },
                        {
                          value: "SENIORITY_LEVEL_LEAD",
                          label: "Ведущий / Руководитель",
                        },
                      ] as const
                    }
                    className="min-w-0 text-xs"
                  />
                )}
              />
            </div>

            <div>
              <Label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
                График работы <span className="text-rose-500">*</span>
              </Label>
              <Controller
                name="workFormat"
                control={form.control}
                render={({ field }) => (
                  <Choice
                    label="Формат работы"
                    value={field.value ?? ""}
                    onChange={field.onChange}
                    onBlur={field.onBlur}
                    triggerRef={field.ref}
                    options={
                      [
                        {
                          value: "WORK_FORMAT_REMOTE",
                          label: "Удаленная работа",
                        },
                        {
                          value: "WORK_FORMAT_HYBRID",
                          label: "Гибридный формат",
                        },
                        {
                          value: "WORK_FORMAT_OFFICE",
                          label: "В офисе компании",
                        },
                      ] as const
                    }
                    className="min-w-0 text-xs"
                  />
                )}
              />
            </div>

            <div>
              <Label
                htmlFor="field-location"
                className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5"
              >
                Город размещения <span className="text-rose-500">*</span>
              </Label>
              <div className="relative">
                <Input
                  id="field-location"
                  {...form.register("location")}
                  placeholder="Москва"
                  className="dark:bg-slate-950 pl-3 pr-8 text-xs font-medium md:text-xs"
                />
                <MapPin className="pointer-events-none absolute right-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
              </div>
            </div>
          </div>

          {/* Salary Box */}
          <div className="rounded-xl bg-brand-50/50 dark:bg-brand-950/30 border border-brand-100 dark:border-brand-900 p-4">
            <div className="flex flex-wrap items-center justify-between gap-2 mb-2.5">
              <span className="flex items-center gap-2 text-xs font-semibold text-slate-800 dark:text-slate-100">
                <Wallet className="h-4 w-4 text-brand-600" />
                Зарплата в месяц
              </span>
              <Controller
                name="taxBasis"
                control={form.control}
                render={({ field }) => (
                  <Choice
                    label="Расчёт зарплаты"
                    value={field.value ?? ""}
                    onChange={field.onChange}
                    onBlur={field.onBlur}
                    triggerRef={field.ref}
                    options={
                      [
                        {
                          value: "TAX_BASIS_NET",
                          label: "Сумма после вычета налогов (на руки)",
                        },
                        {
                          value: "TAX_BASIS_GROSS",
                          label: "До вычета НДФЛ (gross)",
                        },
                      ] as const
                    }
                    className="min-w-0 text-xs"
                  />
                )}
              />
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div className="flex items-center gap-2">
                <span className="text-xs text-slate-400">От</span>
                <Input
                  type="number"
                  step={10000}
                  aria-label="Зарплата от"
                  {...form.register("salaryMin")}
                  className="min-w-0 font-medium tabular-nums"
                />
                <span className="text-xs font-semibold text-slate-500">₽</span>
              </div>

              <div className="flex items-center gap-2">
                <span className="text-xs text-slate-400">До</span>
                <Input
                  type="number"
                  step={10000}
                  aria-label="Зарплата до"
                  {...form.register("salaryMax")}
                  className="min-w-0 font-medium tabular-nums"
                />
                <span className="text-xs font-semibold text-slate-500">₽</span>
              </div>
            </div>
            {form.formState.errors.salaryMin && (
              <p className="text-xs text-rose-600">
                {form.formState.errors.salaryMin.message}
              </p>
            )}
            {form.formState.errors.salaryMax && (
              <p className="mt-1.5 text-xs text-rose-600">
                {form.formState.errors.salaryMax.message}
              </p>
            )}
          </div>

          {/* Skills Tag Builder */}
          <div>
            <div className="flex items-center justify-between mb-2">
              <Label className="text-xs font-semibold text-slate-700 dark:text-slate-300">
                Ключевые навыки для фильтрации
              </Label>
              <span className="text-[11px] text-slate-400">
                Выбрано · {watched.skills.length}
              </span>
            </div>

            <div className="flex flex-wrap items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 p-3">
              {watched.skills.map((sk) => (
                <Badge
                  variant="outline"
                  key={sk.skillKey}
                  className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2.5 py-1 text-xs font-semibold text-slate-800 dark:text-slate-100"
                >
                  {sk.displayName}
                  <Button
                    variant="plain"
                    size="auto"
                    aria-label="Удалить"
                    type="button"
                    onClick={() => removeSkillTag(sk.skillKey)}
                    className="text-slate-400 hover:text-rose-600"
                  >
                    <X className="h-3 w-3" />
                  </Button>
                </Badge>
              ))}

              <div className="inline-flex items-center gap-1">
                <Input
                  aria-label="Новый навык..."
                  type="text"
                  value={skillInput}
                  onChange={(e) => setSkillInput(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault();
                      addSkillTag();
                    }
                  }}
                  placeholder="Новый навык..."
                  className="w-32 bg-slate-50 dark:bg-slate-800 px-2.5 py-1 text-xs"
                />
                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  onClick={addSkillTag}
                  className="inline-flex items-center gap-1 rounded-lg bg-brand-50 dark:bg-brand-950 px-2.5 py-1 text-xs font-semibold text-brand-600 dark:text-brand-300"
                >
                  <Plus className="h-3 w-3" />
                  Добавить навык
                </Button>
              </div>
            </div>
            {form.formState.errors.skills && (
              <p className="mt-1 text-xs text-rose-600">
                {form.formState.errors.skills.message}
              </p>
            )}
          </div>

          <div>
            <Label htmlFor="field-experience">
              Минимальный опыт работы, лет
            </Label>
            <div className="mt-2 flex items-center gap-3">
              <Input
                className="w-24"
                id="field-experience"
                type="number"
                min={0}
                max={50}
                step={1}
                {...form.register("requiredExperienceYears")}
              />
              <span className="text-sm text-muted-foreground">
                {experienceLabel(Number(watched.requiredExperienceYears))}
              </span>
            </div>
            {form.formState.errors.requiredExperienceYears && (
              <p className="text-xs text-destructive">
                {form.formState.errors.requiredExperienceYears.message}
              </p>
            )}
          </div>
          <div>
            <Label
              htmlFor="field-description"
              className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5"
            >
              Описание задач и условий работы
            </Label>
            <Controller
              control={form.control}
              name="description"
              render={({ field }) => (
                <DescriptionEditor
                  value={field.value}
                  onChange={field.onChange}
                />
              )}
            />
            {form.formState.errors.description && (
              <p className="mt-1 text-xs text-rose-600">
                {form.formState.errors.description.message}
              </p>
            )}
          </div>
        </Card>

        {/* Right Sticky Panel: Готовность к публикации (Fig 4.17) */}
        <aside className="lg:col-span-4">
          <Card className="sticky top-20 p-5 space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
                Готовность к публикации
              </h2>
              <span
                className={cn(
                  "h-2.5 w-2.5 rounded-full",
                  readiness.ready ? "bg-emerald-500" : "bg-amber-500",
                )}
              />
            </div>

            <div
              className={cn(
                "rounded-xl p-4",
                readiness.ready
                  ? "bg-emerald-100/80 dark:bg-emerald-950/60 text-emerald-950 dark:text-emerald-200"
                  : "bg-amber-50 dark:bg-amber-950/40 text-amber-900 dark:text-amber-200",
              )}
            >
              <div className="flex items-start gap-3">
                <div
                  className={cn(
                    "flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-white",
                    readiness.ready ? "bg-emeraldAction" : "bg-amber-600",
                  )}
                >
                  <ShieldCheck className="h-4 w-4" />
                </div>
                <div>
                  <div className="text-xs font-semibold">
                    {readiness.ready
                      ? `Все обязательные поля заполнены (${readiness.passedCount} из ${readiness.totalCount})`
                      : `Заполнено ${readiness.passedCount} из ${readiness.totalCount} обязательных блоков`}
                  </div>
                  <p className="mt-1 text-[11px] opacity-85 leading-relaxed">
                    {readiness.ready
                      ? "Вакансия соответствует стандартам платформы и готова к размещению"
                      : "Заполните оставшиеся пункты ниже, чтобы активировать публикацию"}
                  </p>
                </div>
              </div>
            </div>

            <ul className="space-y-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/50 p-4">
              {readiness.checks.map((chk) => (
                <li
                  key={chk.id}
                  className="flex items-start gap-2.5 text-xs font-medium"
                >
                  {chk.passed ? (
                    <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600 mt-0.5" />
                  ) : (
                    <Circle className="h-4 w-4 shrink-0 text-slate-300 mt-0.5" />
                  )}
                  <span
                    className={
                      chk.passed
                        ? "text-slate-800 dark:text-slate-100"
                        : "text-slate-400"
                    }
                  >
                    {chk.label}
                  </span>
                </li>
              ))}
            </ul>

            <div className="flex items-start gap-2.5 rounded-xl bg-brand-50/60 dark:bg-brand-950/40 p-3.5 text-[11px] text-slate-600 dark:text-slate-300 leading-relaxed">
              <Info className="h-4 w-4 shrink-0 text-brand-600 mt-0.5" />
              <span>
                После нажатия кнопки «Опубликовать вакансию» объявление сразу
                появится в открытом каталоге для соискателей.
              </span>
            </div>

            <Button
              variant="success"
              size="auto"
              type="button"
              onClick={() => submitWithMode(true)}
              disabled={
                !readiness.ready ||
                !watched.specialization ||
                submittingMode !== null
              }
              className="w-full gap-2 py-3 text-xs"
            >
              <Send className="h-3.5 w-3.5" />
              Опубликовать вакансию
            </Button>
          </Card>
        </aside>
      </div>
    </div>
  );
}
