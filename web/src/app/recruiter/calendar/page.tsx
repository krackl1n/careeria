"use client";
import { useQuery } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import { MeetingLink } from "@/features/application";
import type { Interview } from "@/domain/hiring";
export default function Calendar() {
  const { data, error } = useQuery({
    queryKey: ["bff", "interviews"],
    queryFn: () =>
      bffFetch<{
        interviews: (Interview & {
          candidateName: string;
          vacancyTitle: string;
        })[];
      }>("/api/bff/interviews"),
  });
  return (
    <div className="mx-auto max-w-4xl space-y-4">
      <h1 className="text-2xl font-bold">Календарь встреч</h1>
      {error?.message}
      {data && !data.interviews.length && (
        <p className="panel muted">Встреч пока нет</p>
      )}
      {data?.interviews
        .slice()
        .sort((a, b) => a.scheduledStartAt.localeCompare(b.scheduledStartAt))
        .map((i) => (
          <section
            className="panel flex flex-wrap items-center justify-between gap-4"
            key={i.id}
          >
            <div>
              <strong>{i.candidateName}</strong>
              <p className="muted">{i.vacancyTitle}</p>
            </div>
            <MeetingLink item={i} />
          </section>
        ))}
    </div>
  );
}
