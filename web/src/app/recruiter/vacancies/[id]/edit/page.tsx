"use client";

import React from "react";
import { useParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import type { Vacancy } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { VacancyBuilderForm } from "@/features/vacancy-builder-form";

export default function EditVacancyPage() {
  const params = useParams<{ id: string }>();
  const { data, isLoading } = useQuery<{ vacancy: Vacancy }>({
    queryKey: ["bff", "vacancy", params.id],
    queryFn: () => bffFetch(`/api/bff/vacancies/${params.id}`),
  });

  if (isLoading || !data?.vacancy) {
    return (
      <div className="h-96 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
    );
  }

  return <VacancyBuilderForm existingVacancy={data.vacancy} />;
}
