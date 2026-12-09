"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  CheckCircle2,
  Circle,
  ClipboardCheck,
  Globe,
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
import type { EvaluationChecklistTemplate, Vacancy } from "@/domain/types";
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

  const { data: metaData } = useQuery<{
    checklists: EvaluationChecklistTemplate[];
  }>({
    queryKey: ["bff", "vacancies-meta"],
    queryFn: () => bffFetch("/api/bff/vacancies?view=company"),
  });

  const checklists = metaData?.checklists ?? [];

  const normalizeSeniority = (
    val?: Vacancy["seniority"]
  ): VacancyBuilderValues["seniority"] =>
    !val || val === "SENIORITY_LEVEL_UNSPECIFIED"
      ? "SENIORITY_LEVEL_SENIOR"
      : val;

  const normalizeWorkFormat = (
    val?: Vacancy["workFormat"]
  ): VacancyBuilderValues["workFormat"] =>
    !val || val === "WORK_FORMAT_UNSPECIFIED" ? "WORK_FORMAT_REMOTE" : val;

  const normalizeEmploymentType = (
    val?: Vacancy["employmentType"]
  ): VacancyBuilderValues["employmentType"] =>
    !val || val === "EMPLOYMENT_TYPE_UNSPECIFIED"
      ? "EMPLOYMENT_TYPE_FULL_TIME"
      : val;

  const normalizeTaxBasis = (
    val?: Vacancy["compensation"]["taxBasis"]
  ): VacancyBuilderValues["taxBasis"] =>
    !val || val === "TAX_BASIS_UNSPECIFIED" ? "TAX_BASIS_NET" : val;

  const form = useForm<VacancyBuilderValues>({
    resolver: zodResolver(vacancyBuilderSchema),
    defaultValues: {
      title:
        existingVacancy?.title ||
        "Старший разработчик программного обеспечения",
      seniority: normalizeSeniority(existingVacancy?.seniority),
      specialization: existingVacancy?.specialization || "SOFTWARE_DEV",
      workFormat: normalizeWorkFormat(existingVacancy?.workFormat),
      employmentType: normalizeEmploymentType(existingVacancy?.employmentType),
      location: existingVacancy?.location || "Москва",
      department: existingVacancy?.department || "Отдел платформы",
      salaryMin: existingVacancy?.compensation.minimum || 380000,
      salaryMax: existingVacancy?.compensation.maximum || 450000,
      taxBasis: normalizeTaxBasis(existingVacancy?.compensation.taxBasis),
      skills: existingVacancy?.skills || [
        { skillKey: "go", displayName: "Go" },
        { skillKey: "postgresql", displayName: "PostgreSQL" },
        { skillKey: "architecture", displayName: "Архитектура ПО" },
        { skillKey: "docker", displayName: "Docker" },
      ],
      description:
        existingVacancy?.description ||
        `Обязанности и задачи:\n• Разработка высоконагруженных серверных компонентов и сервисов обработки данных.\n• Проектирование надежной архитектуры решений и оптимизация работы с базами данных.\n• Участие в код-ревью и менторинг младших специалистов команды.\n\nУсловия и преимущества:\n• Полностью удаленный формат работы с гибким началом рабочего дня.\n• ДМС со стоматологией с первого месяца, компенсация техники и рабочего места.\n• Прозрачная система профессионального роста и регулярный пересмотр дохода.`,
      checklistId: existingVacancy?.checklistId || "chk-go-senior",
    },
  });

  useEffect(() => {
    if (existingVacancy) {
      form.reset({
        title: existingVacancy.title,
        seniority: normalizeSeniority(existingVacancy.seniority),
        specialization: existingVacancy.specialization,
        workFormat: normalizeWorkFormat(existingVacancy.workFormat),
        employmentType: normalizeEmploymentType(existingVacancy.employmentType),
        location: existingVacancy.location,
        department: existingVacancy.department,
        salaryMin: existingVacancy.compensation.minimum || 350000,
        salaryMax: existingVacancy.compensation.maximum || 450000,
        taxBasis: normalizeTaxBasis(existingVacancy.compensation.taxBasis),
        skills: existingVacancy.skills,
        description: existingVacancy.description,
        checklistId: existingVacancy.checklistId || "chk-go-senior",
      });
    }
  }, [existingVacancy, form]);

  const watched = form.watch();
  const readiness = evaluateVacancyReadiness({
    title: watched.title,
    location: watched.location,
    salaryMin: Number(watched.salaryMin),
    salaryMax: Number(watched.salaryMax),
    description: watched.description,
    skillsCount: watched.skills.length,
    stagesCount: 5,
    hasChecklist: Boolean(watched.checklistId),
  });

  const selectedChecklist = checklists.find(
    (c) => c.checklistId === watched.checklistId
  );

  const addSkillTag = () => {
    const trimmed = skillInput.trim();
    if (!trimmed) return;
    const key = trimmed.toLowerCase().replace(/[^a-zа-я0-9]+/gi, "-");
    if (!watched.skills.some((s) => s.skillKey === key)) {
      form.setValue(
        "skills",
        [...watched.skills, { skillKey: key, displayName: trimmed }],
        { shouldValidate: true }
      );
    }
    setSkillInput("");
  };

  const removeSkillTag = (skillKey: string) => {
    form.setValue(
      "skills",
      watched.skills.filter((s) => s.skillKey !== skillKey),
      { shouldValidate: true }
    );
  };

  const submitWithMode = (publish: boolean) =>
    form.handleSubmit(async (values) => {
      setSubmittingMode(publish ? "publish" : "draft");
      try {
        if (existingVacancy) {
          await bffFetch(`/api/bff/vacancies/${existingVacancy.vacancyId}`, {
            method: "PATCH",
            json: { ...values, publish },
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
            : "Черновик вакансии сохранён",
          "success"
        );
        router.push("/recruiter/vacancies");
      } catch (err) {
        notify(
          err instanceof Error ? err.message : "Ошибка сохранения вакансии",
          "error"
        );
      } finally {
        setSubmittingMode(null);
      }
    })();

  return (
    <div className="mx-auto max-w-6xl space-y-5">
      {/* Top Action Header (Fig 4.17) */}
      <div className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 shadow-card flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-3">
          <Link
            href="/recruiter/vacancies"
            className="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <ArrowLeft className="h-4 w-4" />
          </Link>
          <h1 className="text-lg font-extrabold text-slate-900 dark:text-white">
            Создание и публикация вакансии
          </h1>
          <span className="rounded-full bg-amber-50 dark:bg-amber-950 px-2.5 py-0.5 text-xs font-bold text-amber-700 dark:text-amber-300">
            • {existingVacancy?.status === "VACANCY_STATUS_PUBLISHED" ? "Опубликована" : "Черновик"}
          </span>
          <span className="text-xs text-slate-400">
            • Автопроверка полноты включена
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <button
            type="button"
            onClick={() => submitWithMode(false)}
            disabled={submittingMode !== null}
            className="inline-flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 hover:bg-slate-100 px-4 py-2 text-xs font-semibold text-slate-700 dark:text-slate-200 transition"
          >
            <Save className="h-3.5 w-3.5" />
            Сохранить черновик
          </button>

          <button
            type="button"
            onClick={() => submitWithMode(true)}
            disabled={!readiness.ready || submittingMode !== null}
            className="inline-flex items-center gap-2 rounded-xl bg-emeraldAction hover:bg-emeraldAction-hover disabled:opacity-50 px-4 py-2 text-xs font-bold text-white shadow-sm transition"
          >
            <CheckCircle2 className="h-4 w-4" />
            Опубликовать вакансию
          </button>
        </div>
      </div>

      {/* Main 2-column layout: Form + Readiness Panel (Fig 4.17) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Left Form (8 cols) */}
        <div className="lg:col-span-8 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-5">
          <div className="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3.5">
            <h2 className="text-sm font-bold text-slate-900 dark:text-white">
              Форма описания вакансии
            </h2>
            <span className="text-xs text-slate-400">
              Основной рабочий профиль
            </span>
          </div>

          {/* Job Title */}
          <div>
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
              Название должности <span className="text-rose-500">*</span>
            </label>
            <div className="relative">
              <input
                {...form.register("title")}
                placeholder="Старший разработчик программного обеспечения"
                className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 py-2.5 pl-3.5 pr-10 text-sm font-medium focus:border-brand-600 focus:outline-none"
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

          {/* 3-col: Seniority, Format, City */}
          <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-3">
            <div>
              <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
                Уровень позиции <span className="text-rose-500">*</span>
              </label>
              <select
                {...form.register("seniority")}
                className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2.5 text-xs font-medium"
              >
                <option value="SENIORITY_LEVEL_JUNIOR">Младший специалист</option>
                <option value="SENIORITY_LEVEL_MIDDLE">Средний специалист</option>
                <option value="SENIORITY_LEVEL_SENIOR">Старший специалист</option>
                <option value="SENIORITY_LEVEL_LEAD">Ведущий / Руководитель</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
                График работы <span className="text-rose-500">*</span>
              </label>
              <select
                {...form.register("workFormat")}
                className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2.5 text-xs font-medium"
              >
                <option value="WORK_FORMAT_REMOTE">Удаленная работа</option>
                <option value="WORK_FORMAT_HYBRID">Гибридный формат</option>
                <option value="WORK_FORMAT_OFFICE">В офисе компании</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
                Город размещения <span className="text-rose-500">*</span>
              </label>
              <div className="relative">
                <input
                  {...form.register("location")}
                  placeholder="Москва"
                  className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 py-2.5 pl-3 pr-8 text-xs font-medium"
                />
                <MapPin className="pointer-events-none absolute right-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
              </div>
            </div>
          </div>

          {/* Salary Box */}
          <div className="rounded-xl bg-brand-50/50 dark:bg-brand-950/30 border border-brand-100 dark:border-brand-900 p-4">
            <div className="flex flex-wrap items-center justify-between gap-2 mb-2.5">
              <span className="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-100">
                <Wallet className="h-4 w-4 text-brand-600" />
                Заработная плата на руки
              </span>
              <select
                {...form.register("taxBasis")}
                className="rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2 py-1 text-[11px] font-medium text-slate-600 dark:text-slate-300"
              >
                <option value="TAX_BASIS_NET">Сумма после вычета налогов (на руки)</option>
                <option value="TAX_BASIS_GROSS">До вычета НДФЛ (gross)</option>
              </select>
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div className="flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2">
                <span className="text-xs text-slate-400">От</span>
                <input
                  type="number"
                  step={10000}
                  {...form.register("salaryMin")}
                  className="w-full bg-transparent text-sm font-bold text-slate-900 dark:text-white focus:outline-none"
                />
                <span className="text-xs font-bold text-slate-500">₽</span>
              </div>

              <div className="flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2">
                <span className="text-xs text-slate-400">До</span>
                <input
                  type="number"
                  step={10000}
                  {...form.register("salaryMax")}
                  className="w-full bg-transparent text-sm font-bold text-slate-900 dark:text-white focus:outline-none"
                />
                <span className="text-xs font-bold text-slate-500">₽</span>
              </div>
            </div>
            {form.formState.errors.salaryMax && (
              <p className="mt-1.5 text-xs text-rose-600">
                {form.formState.errors.salaryMax.message}
              </p>
            )}
          </div>

          {/* Skills Tag Builder */}
          <div>
            <div className="flex items-center justify-between mb-2">
              <label className="text-xs font-bold text-slate-700 dark:text-slate-300">
                Ключевые навыки для фильтрации
              </label>
              <span className="text-[11px] text-slate-400">
                Выбрано {watched.skills.length} навыка
              </span>
            </div>

            <div className="flex flex-wrap items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 p-3">
              {watched.skills.map((sk) => (
                <span
                  key={sk.skillKey}
                  className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2.5 py-1 text-xs font-semibold text-slate-800 dark:text-slate-100"
                >
                  {sk.displayName}
                  <button
                    type="button"
                    onClick={() => removeSkillTag(sk.skillKey)}
                    className="text-slate-400 hover:text-rose-600"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </span>
              ))}

              <div className="inline-flex items-center gap-1">
                <input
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
                  className="w-32 rounded-lg bg-slate-50 dark:bg-slate-800 px-2.5 py-1 text-xs focus:outline-none"
                />
                <button
                  type="button"
                  onClick={addSkillTag}
                  className="inline-flex items-center gap-1 rounded-lg bg-brand-50 dark:bg-brand-950 px-2.5 py-1 text-xs font-semibold text-brand-600 dark:text-brand-300"
                >
                  <Plus className="h-3 w-3" />
                  Добавить навык
                </button>
              </div>
            </div>
            {form.formState.errors.skills && (
              <p className="mt-1 text-xs text-rose-600">
                {form.formState.errors.skills.message}
              </p>
            )}
          </div>

          {/* Description */}
          <div>
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">
              Описание задач и условий работы
            </label>
            <textarea
              rows={8}
              {...form.register("description")}
              className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 p-4 text-xs leading-relaxed text-slate-800 dark:text-slate-100 focus:border-brand-600 focus:outline-none"
            />
            {form.formState.errors.description && (
              <p className="mt-1 text-xs text-rose-600">
                {form.formState.errors.description.message}
              </p>
            )}
          </div>

          {/* Pipeline stages & Attached Manager Checklist (Fig 4.17) */}
          <div className="space-y-3">
            <label className="block text-xs font-bold text-slate-700 dark:text-slate-300">
              Этапы отбора и оценочный лист
            </label>

            <div className="flex flex-wrap items-center gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/50 p-3.5 text-xs font-semibold">
              {[
                "1. Новый отклик",
                "2. Первичный отбор",
                "3. Тестовое задание",
                "4. Собеседование",
              ].map((st) => (
                <React.Fragment key={st}>
                  <span className="rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1">
                    {st}
                  </span>
                  <span className="text-slate-400">›</span>
                </React.Fragment>
              ))}
              <span className="rounded-lg bg-emerald-100 dark:bg-emerald-950 px-2.5 py-1 text-emerald-800 dark:text-emerald-300">
                5. Оффер
              </span>
            </div>

            <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between rounded-xl border border-emerald-200 dark:border-emerald-900 bg-emerald-50/60 dark:bg-emerald-950/30 p-4">
              <div className="flex items-start gap-3">
                <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-emeraldAction text-white">
                  <ClipboardCheck className="h-4 w-4" />
                </div>
                <div>
                  <div className="text-xs font-bold text-slate-900 dark:text-white">
                    Прикреплен чек-лист оценки от руководителя отдела ✓
                  </div>
                  <div className="text-[11px] text-slate-500">
                    {selectedChecklist?.title ||
                      "12 критериев оценки технических компетенций и соответствия уровню"}
                  </div>
                </div>
              </div>

              <select
                {...form.register("checklistId")}
                className="rounded-lg border border-emerald-300 dark:border-emerald-800 bg-white dark:bg-slate-900 px-2.5 py-1.5 text-xs font-semibold text-brand-600"
              >
                {checklists.map((chk) => (
                  <option key={chk.checklistId} value={chk.checklistId}>
                    {chk.title}
                  </option>
                ))}
              </select>
            </div>
          </div>
        </div>

        {/* Right Sticky Panel: Готовность к публикации (Fig 4.17) */}
        <aside className="lg:col-span-4">
          <div className="sticky top-20 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-bold text-slate-900 dark:text-white">
                Готовность к публикации
              </h2>
              <span
                className={cn(
                  "h-2.5 w-2.5 rounded-full",
                  readiness.ready ? "bg-emerald-500" : "bg-amber-500"
                )}
              />
            </div>

            <div
              className={cn(
                "rounded-xl p-4",
                readiness.ready
                  ? "bg-emerald-100/80 dark:bg-emerald-950/60 text-emerald-950 dark:text-emerald-200"
                  : "bg-amber-50 dark:bg-amber-950/40 text-amber-900 dark:text-amber-200"
              )}
            >
              <div className="flex items-start gap-3">
                <div
                  className={cn(
                    "flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-white",
                    readiness.ready ? "bg-emeraldAction" : "bg-amber-600"
                  )}
                >
                  <ShieldCheck className="h-4 w-4" />
                </div>
                <div>
                  <div className="text-xs font-extrabold">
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
                После нажатия кнопки «Опубликовать вакансию» объявление сразу появится в открытом каталоге для соискателей.
              </span>
            </div>

            <div className="space-y-2 border-t border-slate-100 dark:border-slate-800 pt-3 text-xs">
              <div className="flex justify-between">
                <span className="text-slate-400">Автор:</span>
                <span className="font-bold">Елена Романова</span>
              </div>
              <div className="flex justify-between">
                <span className="text-slate-400">Дата создания:</span>
                <span className="font-bold">Сегодня</span>
              </div>
              <div className="flex justify-between">
                <span className="text-slate-400">Видимость:</span>
                <span className="inline-flex items-center gap-1 font-bold text-emerald-700 dark:text-emerald-400">
                  <Globe className="h-3.5 w-3.5" />
                  Открытый каталог и поиск
                </span>
              </div>
            </div>

            <button
              type="button"
              onClick={() => submitWithMode(true)}
              disabled={!readiness.ready || submittingMode !== null}
              className="flex w-full items-center justify-center gap-2 rounded-xl bg-emeraldAction hover:bg-emeraldAction-hover disabled:opacity-50 py-3 text-xs font-bold text-white shadow-sm transition"
            >
              <Send className="h-3.5 w-3.5" />
              Опубликовать вакансию
            </button>
          </div>
        </aside>
      </div>
    </div>
  );
}
