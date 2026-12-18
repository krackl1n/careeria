"use client";

import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import React, { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import {
  ArrowRight,
  Lock,
  MapPin,
  Search,
  ShieldCheck,
  Unlock,
} from "lucide-react";
import type { CandidateProfile } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { formatRubles, JOB_SEARCH_STATUS_LABELS } from "@/lib/utils";

type DiscoverableCandidateItem = CandidateProfile & {
  contactsUnlocked: boolean;
  matchScore: number;
  matchedVacancyTitle?: string;
};

export default function RecruiterTalentsListPage() {
  const [query, setQuery] = useState("");

  const { data, isLoading } = useQuery<{
    candidates: DiscoverableCandidateItem[];
  }>({
    queryKey: ["bff", "candidates", "discoverable", query],
    queryFn: () =>
      bffFetch(`/api/bff/candidates?q=${encodeURIComponent(query)}`),
  });

  const candidates = data?.candidates ?? [];

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
            База талантов и поиск резюме
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Здесь доступны профили соискателей, открытые для поиска.
          </p>
        </div>

        <div className="relative w-full sm:w-80">
          <Search className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <Input
            aria-label="Навык, стек или город (Go, PostgreSQL)..."
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Навык, стек или город (Go, PostgreSQL)..."
            className="pl-10 pr-4 text-xs"
          />
        </div>
      </div>

      {isLoading ? (
        <Skeleton className="h-64 rounded-xl" />
      ) : (
        <div className="space-y-4">
          {candidates.map((cand) => (
            <Card
              key={cand.candidateId}
              className="p-6 flex flex-col gap-4 md:flex-row md:items-center md:justify-between"
            >
              <div className="flex items-start gap-4">
                <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-brand-600 text-lg font-semibold text-white">
                  {cand.initials}
                </div>
                <div className="space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <Link
                      href={`/recruiter/talents/${cand.candidateId}`}
                      className="text-base font-semibold text-slate-900 dark:text-white hover:text-brand-600"
                    >
                      {cand.givenName} {cand.familyName[0]}.
                    </Link>
                    <Badge
                      variant="outline"
                      className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300"
                    >
                      • {JOB_SEARCH_STATUS_LABELS[cand.searchStatus]}
                    </Badge>
                    <Badge
                      variant="outline"
                      className="inline-flex items-center gap-1 rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-medium text-slate-600 dark:text-slate-300"
                    >
                      {cand.contactsUnlocked ? (
                        <>
                          <Unlock className="h-3 w-3 text-emerald-600" />
                          Контакты открыты
                        </>
                      ) : (
                        <>
                          <Lock className="h-3 w-3 text-amber-600" />
                          Контакты скрыты
                        </>
                      )}
                    </Badge>
                  </div>

                  <div className="text-xs font-semibold text-slate-700 dark:text-slate-300">
                    {cand.headline} • Опыт {cand.totalExperienceYears} лет
                  </div>

                  <div className="flex flex-wrap items-center gap-3 text-xs text-slate-500">
                    <span className="inline-flex items-center gap-1">
                      <MapPin className="h-3.5 w-3.5" />
                      {cand.location}
                    </span>
                    <span>
                      Ожидания: {formatRubles(cand.expectedSalaryNet)} net
                    </span>
                    <span>Тел.: {cand.phone}</span>
                  </div>

                  <div className="flex flex-wrap gap-1.5 pt-1">
                    {cand.skills.map((s) => (
                      <Badge
                        variant="outline"
                        key={s.skillKey}
                        className="rounded-lg bg-slate-100 dark:bg-slate-800 px-2.5 py-0.5 text-[11px] font-semibold text-slate-700 dark:text-slate-200"
                      >
                        {s.displayName}
                      </Badge>
                    ))}
                  </div>
                </div>
              </div>

              <div className="flex flex-row md:flex-col items-center md:items-end justify-between gap-3 shrink-0">
                <div className="flex items-center gap-2 rounded-xl bg-emerald-50 dark:bg-emerald-950 px-3 py-1.5 text-xs font-semibold text-emerald-700 dark:text-emerald-300">
                  <ShieldCheck className="h-4 w-4" />
                  {cand.matchScore}% совпадение
                </div>

                <Button asChild size="auto">
                  <Link
                    href={`/recruiter/talents/${cand.candidateId}`}
                    className="gap-1.5 px-4 py-2.5 text-xs"
                  >
                    Открыть анкету кандидата
                    <ArrowRight className="h-3.5 w-3.5" />
                  </Link>
                </Button>
              </div>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
