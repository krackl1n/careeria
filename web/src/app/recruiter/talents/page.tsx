"use client";
import { WorkspaceState, WorkspaceError } from "@/components/workspace-state";

import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import React, { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, MapPin, Search } from "lucide-react";
import type { CandidateProfile } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { formatRubles, JOB_SEARCH_STATUS_LABELS } from "@/lib/utils";

import { ContactCandidate } from "@/features/contact-candidate";
export default function RecruiterTalentsListPage() {
  const [query, setQuery] = useState("");

  const { data, isLoading, isError, refetch } = useQuery<{
    candidates: CandidateProfile[];
  }>({
    queryKey: ["bff", "candidates", "discoverable"],
    queryFn: () => bffFetch("/api/bff/candidates"),
  });

  const words = query.trim().toLowerCase().split(/\s+/);
  const candidates = (data?.candidates ?? []).filter((c) => {
    const haystack = [
      c.displayName,
      c.location,
      c.headline,
      ...c.skills.map((s) => s.displayName),
    ]
      .join(" ")
      .toLowerCase();
    return words.every((word) => haystack.includes(word));
  });

  return (
    <div className="workspace-page">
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
      ) : isError ? (
        <WorkspaceError retry={() => refetch()} />
      ) : !candidates.length ? (
        query.trim() ? (
          <WorkspaceState
            kind="filter"
            title="Совпадений нет"
            description="Измените запрос или посмотрите все открытые профили."
            action={{ label: "Очистить поиск", onClick: () => setQuery("") }}
          />
        ) : (
          <WorkspaceState
            kind="people"
            title="Пока нет открытых резюме"
            description="Здесь появятся соискатели, которые разрешили поиск своего профиля."
          />
        )
      ) : (
        <div className="space-y-4">
          {candidates.map((cand) => (
            <Card
              key={cand.candidateId}
              className="p-6 flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between"
            >
              <div className="flex min-w-0 items-start gap-4 [overflow-wrap:anywhere]">
                <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-brand-600 text-lg font-semibold text-white">
                  {cand.initials}
                </div>
                <div className="min-w-0 space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <Link
                      href={`/recruiter/talents/${cand.candidateId}`}
                      className="text-base font-semibold text-slate-900 dark:text-white hover:text-brand-600"
                    >
                      {cand.displayName}
                    </Link>
                    {cand.searchStatus &&
                      cand.searchStatus !== "JOB_SEARCH_STATUS_UNSPECIFIED" && (
                        <span className="text-sm text-muted-foreground">
                          {JOB_SEARCH_STATUS_LABELS[cand.searchStatus]}
                        </span>
                      )}{" "}
                  </div>

                  <div className="text-xs font-semibold text-slate-700 dark:text-slate-300">
                    {cand.headline}
                  </div>

                  <div className="flex flex-wrap items-center gap-3 text-xs text-slate-500">
                    {cand.location && (
                      <span className="inline-flex items-center gap-1">
                        <MapPin className="h-3.5 w-3.5" />
                        {cand.location}
                      </span>
                    )}
                    {cand.expectedSalaryNet > 0 && (
                      <span>от {formatRubles(cand.expectedSalaryNet)}</span>
                    )}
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

              <div className="flex flex-wrap lg:flex-col items-center lg:items-end gap-3 shrink-0">
                <ContactCandidate candidate={cand} />
                <Button asChild variant="outline">
                  {" "}
                  <Link href={`/recruiter/talents/${cand.candidateId}`}>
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
