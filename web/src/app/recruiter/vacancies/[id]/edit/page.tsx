"use client";
import { Alert, AlertTitle, AlertDescription } from "@/components/ui/alert";

import { Skeleton } from "@/components/ui/skeleton";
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

  if (!isLoading && !data?.vacancy)
    return (
      <Alert className="mx-auto my-6 max-w-lg">
        <AlertTitle>Не удалось загрузить данные</AlertTitle>
        <AlertDescription>
          Проверьте ссылку или обновите страницу.
        </AlertDescription>
      </Alert>
    );
  if (isLoading || !data?.vacancy) {
    return <Skeleton className="h-96 rounded-xl" />;
  }

  return <VacancyBuilderForm existingVacancy={data.vacancy} />;
}
