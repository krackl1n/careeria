"use client";

import React, { useMemo, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Bookmark,
  Building2,
  Clock,
  Flame,
  MapPin,
  Search,
  SlidersHorizontal,
} from "lucide-react";
import type {
  JobApplication,
  SeniorityLevel,
  Vacancy,
  WorkFormat,
} from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, formatCompensation } from "@/lib/utils";
import { PublicHeader } from "@/components/public-header";
import { useAppUi, useSessionQuery } from "@/components/providers";

const SPECIALIZATION_FILTERS: {
  key: Vacancy["specialization"];
  label: string;
}[] = [
  { key: "SOFTWARE_DEV", label: "Разработка ПО" },
  { key: "ANALYTICS", label: "Аналитика" },
  { key: "QA", label: "Тестирование" },
  { key: "DESIGN_UX", label: "Дизайн & UX" },
  { key: "MANAGEMENT", label: "Менеджмент" },
];

const SENIORITY_OPTIONS: {
  value: SeniorityLevel;
  label: string;
}[] = [
  { value: "SENIORITY_LEVEL_JUNIOR", label: "Младший (Junior)" },
  { value: "SENIORITY_LEVEL_MIDDLE", label: "Средний (Middle)" },
  { value: "SENIORITY_LEVEL_SENIOR", label: "Старший (Senior)" },
  {
    value: "SENIORITY_LEVEL_LEAD",
    label: "Ведущий (Lead / Principal)",
  },
];

const FORMAT_OPTIONS: {
  value: WorkFormat;
  label: string;
}[] = [
  { value: "WORK_FORMAT_REMOTE", label: "Удаленно по РФ / СНГ" },
  { value: "WORK_FORMAT_HYBRID", label: "Гибридный формат" },
  { value: "WORK_FORMAT_OFFICE", label: "В офисе компании" },
];

export default function PublicVacancyCatalogPage() {
  const router = useRouter();
  const qc = useQueryClient();
  const { openAuthModal, notify, t } = useAppUi();
  const { data: session } = useSessionQuery();

  const [searchInput, setSearchInput] = useState("");
  const [appliedQuery, setAppliedQuery] = useState("");
  const [locationFilter, setLocationFilter] = useState("Москва, СПб, Удаленно");
  const [specialization, setSpecialization] = useState<string>("");
  const [selectedSeniorities, setSelectedSeniorities] = useState<
    SeniorityLevel[]
  >([]);
  const [selectedFormats, setSelectedFormats] = useState<WorkFormat[]>([]);
  const [minSalaryInput, setMinSalaryInput] = useState<string>("");
  const [withSalaryOnly, setWithSalaryOnly] = useState(false);
  const [sortBy, setSortBy] = useState<"relevance" | "date" | "salary">(
    "relevance",
  );
  const [bookmarked, setBookmarked] = useState<Record<string, boolean>>({});
  const bookmarksKey = "careeria:bookmarks:" + (session?.user?.id || "guest");
  React.useEffect(() => {
    try {
      setBookmarked(
        JSON.parse(localStorage.getItem(bookmarksKey) || "{}") || {},
      );
    } catch {
      setBookmarked({});
    }
  }, [bookmarksKey]);
  const [visibleCount, setVisibleCount] = useState(12);

  React.useEffect(() => {
    const q = new URLSearchParams(location.search).get("q") || "";
    setAppliedQuery(q);
    setSearchInput(q);
  }, []);
  const queryString = useMemo(() => {
    const sp = new URLSearchParams();
    sp.set("view", "public");
    sp.set("sort", sortBy);
    if (locationFilter !== "Москва, СПб, Удаленно")
      sp.set("location", locationFilter);
    if (appliedQuery.trim()) sp.set("q", appliedQuery.trim());
    if (specialization) sp.set("specialization", specialization);
    if (minSalaryInput && Number(minSalaryInput) > 0) {
      sp.set("minSalary", String(Number(minSalaryInput)));
    }
    if (withSalaryOnly) sp.set("withSalaryOnly", "true");
    selectedSeniorities.forEach((s) => sp.append("seniority", s));
    selectedFormats.forEach((f) => sp.append("workFormat", f));
    return sp.toString();
  }, [
    locationFilter,
    appliedQuery,
    minSalaryInput,
    selectedFormats,
    selectedSeniorities,
    sortBy,
    specialization,
    withSalaryOnly,
  ]);

  const { data, isLoading, error, refetch } = useQuery<{
    vacancies: Vacancy[];
    totalCount: number;
  }>({
    queryKey: ["bff", "vacancies", "public", queryString],
    queryFn: () => bffFetch(`/api/bff/vacancies?${queryString}`),
  });

  const applyMutation = useMutation({
    mutationFn: (vacancyId: string) =>
      bffFetch<{ application: JobApplication; alreadyApplied?: boolean }>(
        "/api/bff/applications",
        {
          method: "POST",
          json: { vacancyId },
        },
      ),
    onError: (e) => notify(e.message, "error"),
    onSuccess: async (res) => {
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      if (res.alreadyApplied) {
        notify(
          "Вы уже откликались на эту вакансию — открываем карточку отклика",
          "info",
        );
      } else {
        notify("Отклик зарегистрирован", "success");
      }
      router.push(`/candidate/applications/${res.application.applicationId}`);
    },
  });

  const handleApplyClick = (vacancyId: string) => {
    if (!session?.authenticated) {
      openAuthModal("CANDIDATE", `/vacancies/${vacancyId}`);
      return;
    }
    applyMutation.mutate(vacancyId);
  };

  const resetFilters = () => {
    setSearchInput("");
    setAppliedQuery("");
    setSpecialization("");
    setSelectedSeniorities([]);
    setSelectedFormats([]);
    setMinSalaryInput("");
    setWithSalaryOnly(false);
    setSortBy("relevance");
  };

  const toggleSeniority = (val: SeniorityLevel) => {
    setSelectedSeniorities((prev) =>
      prev.includes(val) ? prev.filter((x) => x !== val) : [...prev, val],
    );
  };

  const toggleFormat = (val: WorkFormat) => {
    setSelectedFormats((prev) =>
      prev.includes(val) ? prev.filter((x) => x !== val) : [...prev, val],
    );
  };

  const vacancies = data?.vacancies ?? [];

  return (
    <div className="min-h-screen flex flex-col bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />

      <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-6 sm:px-6">
        {/* Breadcrumb */}
        <div className="flex flex-wrap items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
          <span>{t("Главная", "Home")}</span>
          <span>›</span>
          <span className="font-semibold text-slate-800 dark:text-slate-200">
            {t("Каталог вакансий", "Vacancy Catalog")}
          </span>
          <span className="rounded-md bg-brand-50 dark:bg-brand-950/70 px-2 py-0.5 text-[11px] font-semibold text-brand-600 dark:text-brand-300">
            Tech & Enterprise
          </span>
        </div>

        {/* Search Panel (Fig 4.13) */}
        <div className="mt-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-card">
          <form
            onSubmit={(e) => {
              e.preventDefault();
              setAppliedQuery(searchInput);
            }}
            className="flex flex-col gap-3 md:flex-row"
          >
            <div className="relative flex-1">
              <Search className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
              <input
                type="text"
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
                placeholder={t(
                  "Должность, стек или компания (например: Senior / Go / PostgreSQL)",
                  "Role, tech stack, or company (e.g. Senior / Go / PostgreSQL)",
                )}
                className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 py-2.5 pl-10 pr-4 text-sm text-slate-900 dark:text-slate-100 focus:border-brand-600 focus:bg-white dark:focus:bg-slate-900 focus:outline-none"
              />
            </div>

            <div className="relative md:w-60">
              <MapPin className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
              <select
                value={locationFilter}
                onChange={(e) => setLocationFilter(e.target.value)}
                className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 py-2.5 pl-9 pr-4 text-sm font-medium text-slate-700 dark:text-slate-200 focus:border-brand-600 focus:outline-none"
              >
                <option value="Москва, СПб, Удаленно">
                  Москва, СПб, Удаленно
                </option>
                <option value="Москва">Москва</option>
                <option value="Санкт-Петербург">Санкт-Петербург</option>
                <option value="Удаленно">Полностью удаленно</option>
              </select>
            </div>

            <button
              type="submit"
              className="inline-flex items-center justify-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 px-6 py-2.5 text-sm font-semibold text-white shadow-sm transition"
            >
              <Search className="h-4 w-4" />
              {t("Найти", "Search")}
            </button>
          </form>

          <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 dark:border-slate-800 pt-3.5">
            <div className="flex flex-wrap items-center gap-2.5">
              <span className="text-sm font-bold text-slate-900 dark:text-white">
                {t("Найдено", "Found")} {vacancies.length}{" "}
                {vacancies.length === 1 ? "вакансия" : "вакансии"}
              </span>
            </div>

            <div className="flex items-center gap-1.5 text-xs">
              <span className="text-slate-500 dark:text-slate-400 mr-1">
                {t("Сортировка:", "Sort:")}
              </span>
              {(
                [
                  { id: "relevance", label: t("По соответствию", "Relevance") },
                  { id: "date", label: t("По дате", "Newest") },
                  {
                    id: "salary",
                    label: t("По уровню дохода", "Compensation"),
                  },
                ] as const
              ).map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  onClick={() => setSortBy(opt.id)}
                  className={cn(
                    "rounded-lg px-2.5 py-1 font-medium transition",
                    sortBy === opt.id
                      ? "bg-brand-50 dark:bg-brand-950 text-brand-600 dark:text-brand-300 font-semibold"
                      : "text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800",
                  )}
                >
                  {opt.label}
                </button>
              ))}
            </div>
          </div>
        </div>

        {/* Main 2-column grid: Filters Sidebar + Vacancy Cards */}
        <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-12">
          {/* Left Filters Sidebar */}
          <aside className="lg:col-span-3">
            <div className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card space-y-6">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white">
                  <SlidersHorizontal className="h-4 w-4 text-slate-500" />
                  {t("Фильтры", "Filters")}
                </div>
                <button
                  type="button"
                  onClick={resetFilters}
                  className="text-xs font-semibold text-brand-600 hover:underline"
                >
                  {t("Сбросить все", "Reset all")}
                </button>
              </div>

              {/* Specialization */}
              <div>
                <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400 mb-2.5">
                  Специализация
                </div>
                <div className="flex flex-wrap gap-1.5">
                  {SPECIALIZATION_FILTERS.map((sp) => {
                    const active = specialization === sp.key;
                    return (
                      <button
                        key={sp.key}
                        type="button"
                        onClick={() => setSpecialization(active ? "" : sp.key)}
                        className={cn(
                          "rounded-lg px-2.5 py-1.5 text-xs font-medium transition",
                          active
                            ? "bg-brand-600 text-white shadow-sm"
                            : "bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700",
                        )}
                      >
                        {sp.label}
                      </button>
                    );
                  })}
                </div>
              </div>

              {/* Seniority */}
              <div>
                <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400 mb-2.5">
                  Уровень опыта
                </div>
                <div className="space-y-2">
                  {SENIORITY_OPTIONS.map((item) => (
                    <label
                      key={item.value}
                      className="flex items-center justify-between text-xs text-slate-700 dark:text-slate-300 cursor-pointer"
                    >
                      <span className="flex items-center gap-2">
                        <input
                          type="checkbox"
                          checked={selectedSeniorities.includes(item.value)}
                          onChange={() => toggleSeniority(item.value)}
                          className="h-4 w-4 rounded border-slate-300 text-brand-600 focus:ring-brand-500"
                        />
                        {item.label}
                      </span>
                      <span className="text-slate-400">
                        {
                          vacancies.filter((v) => v.seniority === item.value)
                            .length
                        }
                      </span>
                    </label>
                  ))}
                </div>
              </div>

              {/* Salary */}
              <div>
                <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400 mb-2.5">
                  Уровень дохода в месяц
                </div>
                <input
                  type="number"
                  step={10000}
                  value={minSalaryInput}
                  onChange={(e) => setMinSalaryInput(e.target.value)}
                  placeholder="От 350 000 ₽"
                  className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3 py-2 text-xs font-medium text-slate-800 dark:text-slate-100 focus:border-brand-600 focus:outline-none"
                />
                <label className="mt-2.5 flex items-center justify-between text-xs text-slate-600 dark:text-slate-300 cursor-pointer">
                  <span>Только с указанной зарплатой</span>
                  <input
                    type="checkbox"
                    checked={withSalaryOnly}
                    onChange={(e) => setWithSalaryOnly(e.target.checked)}
                    className="h-4 w-4 rounded border-slate-300 text-brand-600"
                  />
                </label>
              </div>

              {/* Work format */}
              <div>
                <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400 mb-2.5">
                  Формат занятости
                </div>
                <div className="space-y-2">
                  {FORMAT_OPTIONS.map((item) => (
                    <label
                      key={item.value}
                      className="flex items-center justify-between text-xs text-slate-700 dark:text-slate-300 cursor-pointer"
                    >
                      <span className="flex items-center gap-2">
                        <input
                          type="checkbox"
                          checked={selectedFormats.includes(item.value)}
                          onChange={() => toggleFormat(item.value)}
                          className="h-4 w-4 rounded border-slate-300 text-brand-600 focus:ring-brand-500"
                        />
                        {item.label}
                      </span>
                      <span className="text-slate-400">
                        {
                          vacancies.filter((v) => v.workFormat === item.value)
                            .length
                        }
                      </span>
                    </label>
                  ))}
                </div>
              </div>
            </div>
          </aside>

          {/* Vacancy Feed */}
          <section className="lg:col-span-9 space-y-4">
            {isLoading ? (
              <div className="space-y-4">
                {[1, 2, 3].map((i) => (
                  <div
                    key={i}
                    className="h-52 animate-pulse rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/70 dark:border-slate-800"
                  />
                ))}
              </div>
            ) : error ? (
              <div className="panel" role="alert">
                {error.message}{" "}
                <button className="secondary" onClick={() => refetch()}>
                  Повторить
                </button>
              </div>
            ) : vacancies.length === 0 ? (
              <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-10 text-center">
                <p className="text-base font-semibold text-slate-800 dark:text-slate-100">
                  По выбранным фильтрам вакансий не найдено
                </p>
                <p className="mt-1 text-xs text-slate-500">
                  Попробуйте сбросить ограничения по грейду или минимальному
                  доходу.
                </p>
                <button
                  type="button"
                  onClick={resetFilters}
                  className="mt-4 rounded-xl bg-brand-600 px-4 py-2 text-xs font-semibold text-white"
                >
                  Сбросить фильтры
                </button>
              </div>
            ) : (
              vacancies.slice(0, visibleCount).map((vac) => {
                const comp = formatCompensation(vac.compensation);
                const isSaved = Boolean(bookmarked[vac.vacancyId]);

                return (
                  <article
                    key={vac.vacancyId}
                    className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card hover:border-brand-300 dark:hover:border-brand-700 transition"
                  >
                    <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
                      <div className="flex items-start gap-4">
                        <div
                          className={cn(
                            "flex h-12 w-12 shrink-0 items-center justify-center rounded-xl text-base font-extrabold",
                            "bg-brand-50 text-brand-700",
                          )}
                        >
                          {vac.companyCode}
                        </div>

                        <div>
                          <div className="flex flex-wrap items-center gap-2 mb-1.5">
                            {vac.badges.map((badge) => {
                              const isHot = badge
                                .toLowerCase()
                                .includes("горяч");
                              return (
                                <span
                                  key={badge}
                                  className={cn(
                                    "inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-semibold",
                                    isHot
                                      ? "bg-amber-50 dark:bg-amber-950/60 text-amber-700 dark:text-amber-300"
                                      : "bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-300",
                                  )}
                                >
                                  {isHot ? (
                                    <Flame className="h-3 w-3" />
                                  ) : (
                                    <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                                  )}
                                  {badge}
                                </span>
                              );
                            })}
                          </div>

                          <Link
                            href={`/vacancies/${vac.vacancyId}`}
                            className="text-lg font-bold text-slate-900 dark:text-white hover:text-brand-600 dark:hover:text-brand-400 transition"
                          >
                            {vac.title}
                          </Link>

                          <div className="mt-1.5 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400">
                            <span className="inline-flex items-center gap-1 font-medium text-slate-700 dark:text-slate-300">
                              <Building2 className="h-3.5 w-3.5 text-slate-400" />
                              {vac.companyName}
                            </span>
                            <span className="inline-flex items-center gap-1">
                              <MapPin className="h-3.5 w-3.5 text-slate-400" />
                              {vac.location}
                            </span>
                            <span className="inline-flex items-center gap-1">
                              <Clock className="h-3.5 w-3.5 text-slate-400" />
                              {new Date(
                                vac.publishedAt || vac.createdAt,
                              ).toLocaleDateString("ru-RU")}
                            </span>
                          </div>
                        </div>
                      </div>

                      <div className="sm:text-right shrink-0">
                        <div className="text-lg font-extrabold text-slate-900 dark:text-white">
                          {comp.primary}
                        </div>
                        <div className="text-[11px] text-slate-400">
                          {comp.subtitle}
                        </div>
                      </div>
                    </div>

                    <p className="mt-3.5 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                      {vac.description}
                    </p>

                    <div className="mt-3.5 flex flex-wrap gap-1.5">
                      {vac.skills.map((sk) => (
                        <span
                          key={sk.skillKey}
                          className="rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-1 text-xs font-medium text-slate-700 dark:text-slate-300"
                        >
                          {sk.displayName}
                        </span>
                      ))}
                    </div>

                    <div className="mt-5 flex items-center justify-between gap-3 pt-1">
                      <div className="flex flex-wrap items-center gap-2.5">
                        <button
                          type="button"
                          onClick={() => handleApplyClick(vac.vacancyId)}
                          disabled={applyMutation.isPending}
                          className="rounded-xl bg-brand-600 hover:bg-brand-700 px-5 py-2.5 text-xs font-semibold text-white shadow-sm transition"
                        >
                          {t("Откликнуться", "Apply now")}
                        </button>
                        <Link
                          href={`/vacancies/${vac.vacancyId}`}
                          className="rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 px-4 py-2.5 text-xs font-semibold text-slate-700 dark:text-slate-200 transition"
                        >
                          {t("Подробнее о вакансии", "View details")}
                        </Link>
                      </div>

                      <button
                        type="button"
                        onClick={() => {
                          const next = {
                            ...bookmarked,
                            [vac.vacancyId]: !isSaved,
                          };
                          try {
                            localStorage.setItem(
                              bookmarksKey,
                              JSON.stringify(next),
                            );
                            setBookmarked(next);
                          } catch {
                            notify(
                              "Браузер запретил сохранение закладок",
                              "error",
                            );
                            return;
                          }
                          notify(
                            isSaved
                              ? "Удалено из сохранённых вакансий"
                              : "Вакансия сохранена в избранное",
                            "info",
                          );
                        }}
                        aria-label="Сохранить вакансию"
                        className={cn(
                          "rounded-xl border p-2.5 transition",
                          isSaved
                            ? "border-brand-300 bg-brand-50 text-brand-600 dark:border-brand-700 dark:bg-brand-950"
                            : "border-slate-200 dark:border-slate-700 text-slate-400 hover:text-slate-600",
                        )}
                      >
                        <Bookmark className="h-4 w-4" />
                      </button>
                    </div>
                  </article>
                );
              })
            )}

            {vacancies.length > visibleCount && (
              <button
                className="secondary"
                onClick={() => setVisibleCount((n) => n + 12)}
              >
                Показать ещё
              </button>
            )}
          </section>
        </div>
      </main>
    </div>
  );
}
