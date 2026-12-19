"use client";
import { useQuery } from "@tanstack/react-query";
import { Search } from "lucide-react";
import { Choice } from "@/components/choice";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import type { Vacancy } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { WORK_FORMAT_LABELS } from "@/lib/utils";

export function useDirectory() {
  return useQuery({
    queryKey: ["bff", "companies-directory"],
    queryFn: async () =>
      (
        await bffFetch<{ vacancies: Vacancy[] }>(
          "/api/bff/vacancies?view=public&sort=date",
        )
      ).vacancies,
    staleTime: 30000,
  });
}
export function DirectoryState({
  error,
  retry,
}: {
  error: boolean;
  retry: () => void;
}) {
  return error ? (
    <div role="alert" className="space-y-4 py-12 text-center">
      <p>Не удалось загрузить вакансии.</p>
      <Button variant="outline" onClick={retry}>
        Повторить
      </Button>
    </div>
  ) : (
    <div role="status" className="mt-6 grid gap-5 md:grid-cols-3">
      <span className="sr-only">Загружаем вакансии…</span>
      {[1, 2, 3].map((n) => (
        <Skeleton key={n} className="h-64 bg-card" />
      ))}
    </div>
  );
}
export function NoMatches({ reset }: { reset: () => void }) {
  return (
    <div className="py-16 text-center">
      <p>По этим условиям вакансий нет.</p>
      <Button variant="link" onClick={reset}>
        Сбросить фильтры
      </Button>
    </div>
  );
}
export function JobSearch({
  value,
  change,
  label,
}: {
  value: string;
  change: (s: string) => void;
  label: string;
}) {
  return (
    <div className="relative min-w-0 flex-1">
      <Search
        className="pointer-events-none absolute top-3 left-4 size-5 text-muted-foreground"
        aria-hidden
      />
      <Input
        type="search"
        aria-label={label}
        placeholder={label}
        value={value}
        onChange={(e) => change(e.target.value)}
        className="h-11 bg-card pl-12 text-base shadow-none"
      />
    </div>
  );
}
export function FormatChoice({
  value,
  change,
}: {
  value: string;
  change: (s: string) => void;
}) {
  return (
    <Choice
      label="Формат работы"
      value={value}
      onChange={change}
      className="h-11 min-w-0 gap-2 bg-card shadow-none sm:w-52"
      options={[
        { value: "*", label: "Все форматы" },
        ...Object.entries(WORK_FORMAT_LABELS)
          .filter(([key]) => key !== "WORK_FORMAT_UNSPECIFIED")
          .map(([value, label]) => ({ value, label })),
      ]}
    />
  );
}
