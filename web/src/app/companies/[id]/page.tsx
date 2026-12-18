"use client";
import { useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { ArrowLeft, Bookmark, Link2, MapPin } from "lucide-react";
import { PublicHeader } from "@/components/public-header";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useAppUi, useSessionQuery } from "@/components/providers";
import { useBookmarks } from "@/features/vacancy-bookmarks";
import { jobCount, matchesJob, sharedIntroduction } from "@/domain/employers";
import { experienceLabel } from "@/domain/vacancy-content";
import type { Vacancy } from "@/domain/types";
import { formatCompensation, WORK_FORMAT_LABELS } from "@/lib/utils";
import {
  DirectoryState,
  FormatChoice,
  JobSearch,
  NoMatches,
  useDirectory,
} from "../directory";
import { CompanyArt } from "../company-art";

function Profile({ jobs }: { jobs: Vacancy[] }) {
  const company = jobs[0];
  const intro = sharedIntroduction(jobs);
  const { notify } = useAppUi();
  const { data: session } = useSessionQuery();
  const { saved, toggle } = useBookmarks(session?.user?.id);
  const [selectedSkill, setSelectedSkill] = useState("");
  const [query, setQuery] = useState("");
  const [format, setFormat] = useState("*");
  const locations = [...new Set(jobs.map((j) => j.location).filter(Boolean))];
  const skills = new Map<string, number>();
  for (const job of jobs)
    for (const skill of job.skills)
      skills.set(skill.displayName, (skills.get(skill.displayName) ?? 0) + 1);
  const popular = [...skills].sort((a, b) => b[1] - a[1]).slice(0, 10);
  const matching = jobs.filter(
    (j) =>
      matchesJob(j, query, "*", format) &&
      (!selectedSkill || j.skills.some((s) => s.displayName === selectedSkill)),
  );
  return (
    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
      <Card className="overflow-hidden rounded-2xl shadow-none">
        <CompanyArt job={company} />
        <div className="space-y-5 p-6 pt-4">
          <div>
            <h1 className="text-3xl font-semibold [overflow-wrap:anywhere]">
              {company.companyName}
            </h1>
            {locations.length > 0 && (
              <p className="mt-2 flex items-center gap-2 text-sm text-muted-foreground">
                <MapPin className="size-4 shrink-0" />
                {locations.join(", ")}
              </p>
            )}
          </div>
          {intro && <p className="leading-6">{intro}</p>}
          {popular.length > 0 && (
            <div className="border-t pt-5">
              <h2 className="mb-3 font-medium">Навыки в вакансиях</h2>
              <div className="flex flex-wrap gap-2">
                {popular.map(([skill, count]) => (
                  <Button
                    key={skill}
                    size="sm"
                    aria-pressed={selectedSkill === skill}
                    className="max-w-full gap-2"
                    variant={selectedSkill === skill ? "default" : "secondary"}
                    onClick={() =>
                      setSelectedSkill(selectedSkill === skill ? "" : skill)
                    }
                  >
                    <span className="truncate">{skill}</span>
                    <span className="opacity-75">{count}</span>
                  </Button>
                ))}
              </div>
            </div>
          )}
          <Button
            variant="outline"
            className="w-full"
            onClick={async () => {
              try {
                await navigator.clipboard.writeText(location.href);
                notify("Ссылка скопирована", "success");
              } catch {
                notify("Скопируйте ссылку из адресной строки", "error");
              }
            }}
          >
            <Link2 />
            Поделиться компанией
          </Button>
        </div>
      </Card>
      <section className="min-w-0">
        <h2 className="flex items-center gap-3 text-2xl font-semibold">
          Вакансии{" "}
          <span
            aria-live="polite"
            className="text-muted-foreground tabular-nums"
          >
            {matching.length}
          </span>
        </h2>
        <div className="my-5 flex flex-col gap-3 sm:flex-row">
          <JobSearch
            value={query}
            change={setQuery}
            label="Должность, город или навык"
          />
          <FormatChoice value={format} change={setFormat} />
        </div>
        {!matching.length ? (
          <NoMatches
            reset={() => {
              setSelectedSkill("");
              setFormat("*");
              setQuery("");
            }}
          />
        ) : (
          <Card
            className="divide-y rounded-2xl shadow-none"
            aria-label={jobCount(matching.length)}
          >
            {matching.map((job) => {
              const pay = job.compensation;
              const period = {
                COMPENSATION_PERIOD_MONTH: " в месяц",
                COMPENSATION_PERIOD_YEAR: " в год",
                COMPENSATION_PERIOD_HOUR: " в час",
                COMPENSATION_PERIOD_UNSPECIFIED: "",
              }[pay.period];
              const marked = saved.has(job.vacancyId);
              return (
                <article
                  key={job.vacancyId}
                  className="relative flex items-start gap-2 p-5 sm:p-6"
                >
                  <div className="min-w-0 flex-1">
                    <h3 className="text-lg font-semibold [overflow-wrap:anywhere]">
                      <Link
                        href={"/vacancies/" + job.vacancyId}
                        className="transition-colors after:absolute after:inset-0 hover:text-brand-600 dark:hover:text-brand-300"
                      >
                        {job.title}
                      </Link>
                    </h3>
                    <p className="mt-1 font-medium">
                      {formatCompensation(pay).primary}
                      {pay.minimum || pay.maximum ? period : ""}
                    </p>
                    <p className="mt-2 text-sm text-muted-foreground">
                      {[
                        job.location,
                        WORK_FORMAT_LABELS[job.workFormat],
                        experienceLabel(job.requiredExperienceYears),
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </p>
                    {job.skills.length > 0 && (
                      <p className="mt-3 text-sm text-muted-foreground">
                        {job.skills.map((s) => s.displayName).join(", ")}
                      </p>
                    )}
                  </div>
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-pressed={marked}
                    aria-label={
                      (marked ? "Убрать из избранного " : "В избранное ") +
                      job.title
                    }
                    className="relative shrink-0"
                    onClick={() => {
                      if (!toggle(job.vacancyId))
                        notify("Не удалось сохранить вакансию", "error");
                    }}
                  >
                    <Bookmark
                      className={
                        marked
                          ? "fill-current text-brand-600"
                          : "text-muted-foreground"
                      }
                    />
                  </Button>
                </article>
              );
            })}
          </Card>
        )}
      </section>
    </div>
  );
}
export default function CompanyPage() {
  const { id } = useParams<{ id: string }>();
  const { data, isError, refetch } = useDirectory();
  const jobs = data?.filter((job) => job.companyId === id);
  return (
    <div className="min-h-screen bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
        <Link
          href="/companies"
          className="mb-6 inline-flex items-center gap-2 text-sm text-muted-foreground hover:underline"
        >
          <ArrowLeft className="size-4" />
          Все компании
        </Link>
        {!jobs ? (
          <DirectoryState error={isError} retry={refetch} />
        ) : jobs.length ? (
          <Profile key={id} jobs={jobs} />
        ) : (
          <div className="py-16 text-center">
            <h1 className="text-2xl font-semibold">
              Компания не найдена в каталоге
            </h1>
            <p className="mt-2 text-muted-foreground">
              Возможно, работодатель закрыл все вакансии.
            </p>
            <Button asChild className="mt-6">
              <Link href="/">Перейти к вакансиям</Link>
            </Button>
          </div>
        )}
      </main>
    </div>
  );
}
