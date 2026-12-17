"use client";
import { useQuery } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import { PIPELINE_STAGE_LABELS } from "@/lib/utils";
import type { ApplicationRow } from "@/domain/hiring";
export default function Analytics() {
  const { data, error } = useQuery({
    queryKey: ["bff", "applications", "analytics"],
    queryFn: () =>
      bffFetch<{ applications: ApplicationRow[] }>("/api/bff/applications"),
  });
  const all = data?.applications || [];
  return (
    <div className="mx-auto max-w-4xl space-y-4">
      <h1 className="text-2xl font-bold">Аналитика найма</h1>
      {error?.message}
      <section className="panel space-y-4">
        <h2 className="font-bold">
          Распределение откликов по этапам · {all.length}
        </h2>
        {Object.entries(PIPELINE_STAGE_LABELS)
          .filter(([stage]) => stage !== "CANCELLED")
          .map(([stage, label]) => {
            const n = all.filter((a) => a.currentStage === stage).length;
            return (
              <div key={stage}>
                <div className="mb-2 flex justify-between text-sm">
                  {label}
                  <strong>{n}</strong>
                </div>
                <div className="h-2 overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                  <div
                    className="h-full bg-brand-600"
                    style={{ width: (n / (all.length || 1)) * 100 + "%" }}
                  />
                </div>
              </div>
            );
          })}
      </section>
    </div>
  );
}
