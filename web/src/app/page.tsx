"use client";

import { useBookmarks } from "@/features/vacancy-bookmarks";
import { experienceLabel, descriptionContent } from "@/domain/vacancy-content";
import { Label } from "@/components/ui/label";
import React, { useMemo, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  BriefcaseBusiness,
  Bookmark,
  Clock,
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

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Choice } from "@/components/choice";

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
  { value: "SENIORITY_LEVEL_INTERN", label: "Intern" },
  { value: "SENIORITY_LEVEL_JUNIOR", label: "Junior" },
  { value: "SENIORITY_LEVEL_MIDDLE", label: "Middle" },
  { value: "SENIORITY_LEVEL_SENIOR", label: "Senior" },
  { value: "SENIORITY_LEVEL_LEAD", label: "Lead / Principal" },
];

const FORMAT_OPTIONS: {
  value: WorkFormat;
  label: string;
}[] = [
  { value: "WORK_FORMAT_REMOTE", label: "Удаленно по РФ / СНГ" },
  { value: "WORK_FORMAT_HYBRID", label: "Гибридный формат" },
  { value: "WORK_FORMAT_OFFICE", label: "В офисе компании" },
];

const LOGO_COLORS: Record<string, string> = {
  CT: "bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-300",
  FP: "bg-indigo-50 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300",
  CS: "bg-amber-50 text-amber-700 dark:bg-amber-950 dark:text-amber-300",
  DS: "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300",
};

export default function PublicVacancyCatalogPage() {
  return (
    <React.Suspense fallback={<PublicHeader />}>
      <Catalog />
    </React.Suspense>
  );
}
function Catalog() {
  const router = useRouter();
  const query = useSearchParams().get("q")?.trim() ?? "";
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [page, setPage] = useState(1);
  const qc = useQueryClient();
  const { openAuthModal, notify, t, lang } = useAppUi();
  const { data: session } = useSessionQuery();
  const bookmarks = useBookmarks(session?.user?.id);
  function toggleBookmark(id: string) {
    if (!bookmarks.toggle(id))
      notify("Не удалось сохранить вакансию в браузере", "error");
  }

  const [searchInput, setSearchInput] = useState(query);
  const [previousQuery, setPreviousQuery] = useState(query);
  if (previousQuery !== query) {
    setPreviousQuery(query);
    setSearchInput(query);
    setPage(1);
  }
  const [locationFilter, setLocationFilter] = useState("all");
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
  const [onlySaved, setOnlySaved] = useState(false);
  const [experience, setExperience] = useState("any");

  const queryString = useMemo(() => {
    const sp = new URLSearchParams();
    sp.set("view", "public");
    if (experience !== "any") sp.set("maxExperience", experience);
    sp.set("sort", sortBy);
    if (query) sp.set("q", query);
    if (locationFilter !== "all") sp.set("location", locationFilter);
    if (specialization) sp.set("specialization", specialization);
    if (minSalaryInput && Number(minSalaryInput) > 0) {
      sp.set("minSalary", String(Number(minSalaryInput)));
    }
    if (withSalaryOnly) sp.set("withSalaryOnly", "true");
    selectedSeniorities.forEach((s) => sp.append("seniority", s));
    selectedFormats.forEach((f) => sp.append("workFormat", f));
    return sp.toString();
  }, [
    query,
    experience,
    locationFilter,
    minSalaryInput,
    selectedFormats,
    selectedSeniorities,
    sortBy,
    specialization,
    withSalaryOnly,
  ]);

  const { data, isLoading, isError, refetch } = useQuery<{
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
    onError: (error) => notify(error.message, "error"),
    onSuccess: async (res) => {
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      if (res.alreadyApplied) {
        notify(
          "Вы уже откликались на эту вакансию — открываем карточку отклика",
          "info",
        );
      } else {
        notify("Отклик отправлен", "success");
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
    setOnlySaved(false);
    setExperience("any");
    setSearchInput("");
    if (query) router.replace("/", { scroll: false });
    setLocationFilter("all");
    setPage(1);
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

  const vacancies = (data?.vacancies ?? []).filter(
    (v) => !onlySaved || bookmarks.saved.has(v.vacancyId),
  );
  const pageSize = 10;
  const pages = Math.ceil(vacancies.length / pageSize);
  const current = Math.min(page, pages || 1);
  const count =
    selectedFormats.length +
    selectedSeniorities.length +
    Number(!!specialization) +
    Number(experience !== "any") +
    Number(onlySaved) +
    Number(withSalaryOnly) +
    Number(!!minSalaryInput);

  const dates = useMemo(
    () =>
      new Intl.DateTimeFormat(lang === "ru" ? "ru-RU" : "en-GB", {
        day: "numeric",
        month: "short",
        year: "numeric",
        timeZone: "Europe/Moscow",
      }),
    [lang],
  );
  const locations = [
    { value: "all", label: t("Все города", "All locations") },
    { value: "Москва", label: t("Москва", "Moscow") },
    {
      value: "Санкт-Петербург",
      label: t("Санкт-Петербург", "Saint Petersburg"),
    },
    { value: "Удаленно", label: t("Удалённо", "Remote") },
  ];
  return (
    <>
      <PublicHeader />
      <main className="mx-auto max-w-7xl px-4 py-4 sm:px-6 sm:py-6">
        <h1 className="mb-4 text-xl font-semibold">
          {t("Каталог вакансий", "Vacancies")}
        </h1>
        <Card className="mb-4 space-y-4 p-4">
          <form
            role="search"
            className="grid grid-cols-[1fr_auto] gap-2 md:grid-cols-[1fr_14rem_auto]"
            onSubmit={(e) => {
              e.preventDefault();
              setPage(1);
              const q = searchInput.trim();
              router.replace(q ? "/?" + new URLSearchParams({ q }) : "/", {
                scroll: false,
              });
            }}
          >
            <div className="relative col-span-2 md:col-span-1">
              <Search className="absolute left-3 top-3 size-4 text-muted-foreground" />
              <Input
                type="search"
                className="h-10 pl-10"
                aria-label={t("Поиск вакансий", "Search jobs")}
                placeholder={t(
                  "Должность, навык или компания",
                  "Job title, skill or company",
                )}
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
              />
            </div>
            <Choice
              className="h-10 min-w-0"
              label={t("Город", "Location")}
              value={locationFilter}
              onChange={(v) => {
                setLocationFilter(v);
                setPage(1);
              }}
              options={locations}
            />
            <Button className="h-10 px-5">{t("Найти", "Search")}</Button>
          </form>
          <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
            <span role="status" className="font-medium tabular-nums">
              {isLoading
                ? t("Загрузка…", "Loading…")
                : isError
                  ? null
                  : t("Вакансий", "Results") + " · " + vacancies.length}
            </span>
            <Button
              variant={onlySaved ? "secondary" : "ghost"}
              size="sm"
              aria-pressed={onlySaved}
              onClick={() => {
                setOnlySaved(!onlySaved);
                setPage(1);
              }}
            >
              <Bookmark className={onlySaved ? "fill-current" : ""} />
              {t("Сохранённые", "Saved")} · {bookmarks.saved.size}
            </Button>
            <Choice
              label={t("Сортировка", "Sort")}
              className="w-auto gap-2 border-0 shadow-none"
              value={sortBy}
              onChange={(v) => {
                setSortBy(v);
                setPage(1);
              }}
              options={
                [
                  {
                    value: "relevance",
                    label: t("По соответствию", "Relevance"),
                  },
                  { value: "date", label: t("По дате", "Newest") },
                  {
                    value: "salary",
                    label: t("По убыванию дохода", "Highest pay"),
                  },
                ] as const
              }
            />
          </div>
        </Card>
        <div className="grid items-start gap-4 lg:grid-cols-[17rem_minmax(0,1fr)] lg:gap-6">
          <aside>
            <Button
              variant="outline"
              aria-expanded={filtersOpen}
              aria-controls="filters"
              className="w-full lg:hidden"
              onClick={() => setFiltersOpen(!filtersOpen)}
            >
              <SlidersHorizontal />
              {t("Фильтры", "Filters")}
              {count > 0 && " (" + count + ")"}
            </Button>
            <Card
              id="filters"
              className={cn(
                "mt-2 space-y-5 p-5 text-sm lg:mt-0 lg:block",
                !filtersOpen && "hidden",
              )}
            >
              <div className="flex items-center justify-between">
                <h2 className="font-semibold">{t("Фильтры", "Filters")}</h2>
                <Button
                  variant="link"
                  size="sm"
                  className="h-auto p-0"
                  onClick={resetFilters}
                >
                  {t("Сбросить всё", "Reset all")}
                </Button>
              </div>
              <fieldset>
                <legend className="mb-2 font-medium">
                  {t("Специализация", "Specialization")}
                </legend>
                <div className="flex flex-wrap gap-2">
                  {SPECIALIZATION_FILTERS.map((item, i) => {
                    const active = specialization === item.key;
                    return (
                      <Button
                        key={item.key}
                        size="sm"
                        variant={active ? "default" : "secondary"}
                        aria-pressed={active}
                        onClick={() => {
                          setSpecialization(active ? "" : item.key);
                          setPage(1);
                        }}
                      >
                        {t(
                          item.label,
                          [
                            "Engineering",
                            "Analytics",
                            "Testing",
                            "Design & UX",
                            "Management",
                          ][i],
                        )}
                      </Button>
                    );
                  })}
                </div>
              </fieldset>
              <div>
                <p className="mb-2 font-medium">
                  {t("Мой опыт", "My experience")}
                </p>
                <Choice
                  className="w-full"
                  label={t("Мой опыт", "My experience")}
                  value={experience}
                  onChange={(v) => {
                    setExperience(v);
                    setPage(1);
                  }}
                  options={[
                    { value: "any", label: t("Любой опыт", "Any experience") },
                    { value: "0", label: t("Без опыта", "No experience") },
                    ...[1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 15, 20].map((n) => ({
                      value: String(n),
                      label: t(
                        n + (n === 1 ? " год" : n < 5 ? " года" : " лет"),
                        n + (n === 1 ? " year" : " years"),
                      ),
                    })),
                  ]}
                />
                {experience !== "any" && (
                  <p className="mt-1 text-xs text-muted-foreground">
                    {t(
                      "Покажем вакансии, для которых достаточно вашего опыта.",
                      "Includes jobs that require less experience.",
                    )}
                  </p>
                )}
              </div>
              <fieldset>
                <legend className="mb-2 font-medium">
                  {t("Грейд", "Seniority")}
                </legend>
                {SENIORITY_OPTIONS.map((item) => (
                  <Label
                    key={item.value}
                    className="flex min-h-8 cursor-pointer items-center gap-2"
                  >
                    <Checkbox
                      checked={selectedSeniorities.includes(item.value)}
                      onCheckedChange={() => {
                        toggleSeniority(item.value);
                        setPage(1);
                      }}
                    />
                    {item.label}
                  </Label>
                ))}
              </fieldset>
              <div>
                <Label htmlFor="salary" className="font-medium">
                  {t("Доход в месяц, ₽", "Monthly pay, ₽")}
                </Label>
                <Input
                  id="salary"
                  className="my-2"
                  inputMode="numeric"
                  placeholder={t("От", "Minimum")}
                  value={minSalaryInput}
                  onChange={(e) => {
                    setMinSalaryInput(e.target.value.replace(/\D/g, ""));
                    setPage(1);
                  }}
                />
                <Label className="flex min-h-8 cursor-pointer items-center gap-2">
                  <Checkbox
                    checked={withSalaryOnly}
                    onCheckedChange={(v) => {
                      setWithSalaryOnly(v === true);
                      setPage(1);
                    }}
                  />
                  {t("Только с зарплатой", "Salary disclosed")}
                </Label>
              </div>
              <fieldset>
                <legend className="mb-2 font-medium">
                  {t("Формат работы", "Work format")}
                </legend>
                {FORMAT_OPTIONS.map((item, i) => (
                  <Label
                    key={item.value}
                    className="flex min-h-8 cursor-pointer items-center gap-2"
                  >
                    <Checkbox
                      checked={selectedFormats.includes(item.value)}
                      onCheckedChange={() => {
                        toggleFormat(item.value);
                        setPage(1);
                      }}
                    />
                    {t(item.label, ["Remote", "Hybrid", "Office"][i])}
                  </Label>
                ))}
              </fieldset>
            </Card>
          </aside>
          <section
            className="min-w-0 space-y-4"
            aria-label={t("Вакансии", "Jobs")}
          >
            {isError ? (
              <Card role="alert" className="space-y-4 p-6">
                <p>
                  {t("Не удалось загрузить вакансии", "Unable to load jobs")}
                </p>
                <Button onClick={() => refetch()}>
                  {t("Повторить", "Retry")}
                </Button>
              </Card>
            ) : !isLoading && !vacancies.length ? (
              <Card className="space-y-4 p-6">
                <p>{t("Вакансий по этим условиям нет", "No matching jobs")}</p>
                <Button variant="outline" onClick={resetFilters}>
                  {t("Сбросить всё", "Reset all")}
                </Button>
              </Card>
            ) : (
              vacancies
                .slice((current - 1) * pageSize, current * pageSize)
                .map((vac, index) => {
                  const comp = formatCompensation(vac.compensation);
                  const saved = bookmarks.saved.has(vac.vacancyId);
                  const href = "/vacancies/" + vac.vacancyId;
                  const date = vac.publishedAt || vac.createdAt;
                  return (
                    <article
                      className="job-card"
                      style={{ animationDelay: Math.min(index, 6) * 35 + "ms" }}
                      key={vac.vacancyId}
                    >
                      <Card className="space-y-4 p-4 [overflow-wrap:anywhere] sm:p-6">
                        <div className="flex flex-col gap-3 md:flex-row md:justify-between">
                          <div className="flex items-start gap-3">
                            <span
                              aria-hidden
                              className={cn(
                                "grid size-12 shrink-0 place-items-center rounded-lg font-semibold",
                                LOGO_COLORS[vac.companyCode] || "bg-muted",
                              )}
                            >
                              {vac.companyCode}
                            </span>
                            <div className="space-y-1">
                              <div className="flex flex-wrap gap-x-3 text-xs font-medium text-muted-foreground">
                                {vac.badges.map((b) => (
                                  <span
                                    key={b}
                                    className={
                                      b.includes("Активная")
                                        ? "text-emerald-700 dark:text-emerald-300"
                                        : undefined
                                    }
                                  >
                                    {b}
                                  </span>
                                ))}
                              </div>
                              <h2 className="text-lg font-semibold leading-6">
                                <Link href={href} className="hover:underline">
                                  {vac.title}
                                </Link>
                              </h2>
                              <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
                                <span>{vac.companyName}</span>
                                <span className="inline-flex items-center gap-1">
                                  <MapPin className="size-4" />
                                  {vac.location}
                                </span>
                                <span className="inline-flex items-center gap-1">
                                  <BriefcaseBusiness className="size-4" />
                                  {experienceLabel(
                                    vac.requiredExperienceYears,
                                    lang === "en",
                                  )}
                                </span>
                                <time
                                  dateTime={date}
                                  className="inline-flex items-center gap-1"
                                >
                                  <Clock className="size-4" />
                                  {dates.format(new Date(date))}
                                </time>
                              </div>
                            </div>
                          </div>
                          <div className="shrink-0 md:text-right">
                            <div className="text-lg font-semibold tabular-nums text-brand-700 dark:text-brand-300">
                              {comp.primary}
                            </div>
                            <div className="text-xs text-muted-foreground">
                              {comp.subtitle}
                            </div>
                          </div>
                        </div>
                        <p className="line-clamp-3 text-sm leading-6 text-muted-foreground sm:line-clamp-2">
                          {descriptionContent(vac.description).text}
                        </p>
                        <ul className="flex flex-wrap gap-2">
                          {vac.skills.map((sk) => (
                            <li
                              key={sk.skillKey}
                              className="rounded-md bg-muted px-2 py-1 text-xs"
                            >
                              {sk.displayName}
                            </li>
                          ))}
                        </ul>
                        <div className="flex flex-wrap items-center gap-2">
                          {(!session?.authenticated ||
                            session.user?.role === "CANDIDATE") && (
                            <Button
                              className="px-3"
                              onClick={() => handleApplyClick(vac.vacancyId)}
                              disabled={applyMutation.isPending}
                            >
                              {t("Откликнуться", "Apply")}
                            </Button>
                          )}
                          <Button asChild variant="secondary" className="px-3">
                            <Link href={href}>
                              {t("Подробнее", "Details")}
                              <span className="hidden sm:inline">
                                {t("о вакансии", "")}
                              </span>
                            </Link>
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            aria-label={t("Сохранить вакансию", "Save job")}
                            aria-pressed={saved}
                            className="ml-auto"
                            onClick={() => toggleBookmark(vac.vacancyId)}
                          >
                            <Bookmark
                              className={
                                saved ? "fill-current text-primary" : ""
                              }
                            />
                          </Button>
                        </div>
                      </Card>
                    </article>
                  );
                })
            )}
            {pages > 1 && (
              <nav className="flex items-center justify-between text-sm">
                <Button
                  variant="outline"
                  disabled={current === 1}
                  onClick={() => setPage(current - 1)}
                >
                  {t("Назад", "Back")}
                </Button>
                {current} / {pages}
                <Button
                  variant="outline"
                  disabled={current === pages}
                  onClick={() => setPage(current + 1)}
                >
                  {t("Вперёд", "Next")}
                </Button>
              </nav>
            )}
          </section>
        </div>
      </main>
    </>
  );
}
