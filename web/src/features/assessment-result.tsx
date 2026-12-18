"use client";
import { useQuery } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
export const statuses: Record<string, string> = {
  SESSION_STATUS_SCHEDULED: "Назначено",
  SESSION_STATUS_IN_PROGRESS: "В работе",
  SESSION_STATUS_EVALUATED: "Проверено",
  SESSION_STATUS_SUBMITTED: "На проверке",
  SESSION_STATUS_EXPIRED: "Срок истёк",
  SUBMISSION_STATUS_PENDING: "В очереди",
  SUBMISSION_STATUS_RUNNING: "Проверяем решение",
  SUBMISSION_STATUS_PASSED: "Все тесты пройдены",
  SUBMISSION_STATUS_FAILED: "Тесты не пройдены",
  SUBMISSION_STATUS_COMPILATION_ERROR: "Ошибка компиляции",
  SUBMISSION_STATUS_TIMEOUT: "Превышено время выполнения",
};
export type Assignment = {
  session: {
    id: string;
    candidateId: string;
    status: string;
    version: string;
    result?: { scoreBasisPoints: number; isPassed: boolean };
  };
  overview: {
    title: string;
    assessmentType: string;
    timeLimitMinutes: number;
    passingThresholdBasisPoints: number;
  };
};
export type Task = {
  id: string;
  title: string;
  instructions: string;
  allowedLanguages: string[];
};
export type Details = Assignment & { tasks: Task[] };
export type Submission = { submission: { id: string; status: string } };

export function Result({ url }: { url: string }) {
  const result = useQuery({
    queryKey: ["submission", url],
    queryFn: () => bffFetch<Submission>(url),
    refetchInterval: (query) =>
      ["SUBMISSION_STATUS_PENDING", "SUBMISSION_STATUS_RUNNING"].includes(
        query.state.data?.submission.status ?? "",
      )
        ? 2000
        : false,
  });
  return (
    <p role="status">
      {result.error?.message ??
        (result.data
          ? statuses[result.data.submission.status]
          : "Получаем результат…")}
    </p>
  );
}
