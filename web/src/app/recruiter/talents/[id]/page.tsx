"use client";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import type { DocumentView } from "@/server/candidates";
export default function Talent({ params }: { params: { id: string } }) {
  const { data, error } = useQuery({
    queryKey: ["bff", "talents", params.id],
    queryFn: () =>
      bffFetch<{ profile: DocumentView }>("/api/bff/candidates/" + params.id),
  });
  if (!data) return <p>{error?.message || "Загрузка…"}</p>;
  const p = data.profile,
    c = p.card;
  return (
    <div className="mx-auto max-w-4xl space-y-4">
      <Link href="/recruiter/talents" className="text-sm text-brand-600">
        ← База талантов
      </Link>
      <section className="panel space-y-3">
        <h1 className="text-2xl font-bold">{c.details.displayName}</h1>
        <p className="muted">
          {[c.details.headline, c.details.location].filter(Boolean).join(" · ")}
        </p>
        <p className="whitespace-pre-wrap">{c.details.about}</p>
        <div className="flex flex-wrap gap-2">
          {c.skills.map((s) => (
            <span className="tag" key={s.skillKey}>
              {s.displayName}
            </span>
          ))}
        </div>
      </section>
      {p.experiences.map((e) => (
        <section className="panel" key={e.experienceId}>
          <strong>
            {e.details.title} · {e.details.companyName}
          </strong>
          <p>{e.details.description}</p>
        </section>
      ))}
      {p.educations.map((e) => (
        <section className="panel" key={e.educationId}>
          {e.details.institution} · {e.details.program}
        </section>
      ))}
    </div>
  );
}
