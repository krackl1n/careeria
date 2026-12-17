"use client";
import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import type { Card } from "@/server/candidates";

export default function Directory() {
  const [query, search] = useState("");
  const { data, error } = useQuery({
    queryKey: ["bff", "talents"],
    queryFn: () => bffFetch<{ candidates: Card[] }>("/api/bff/candidates"),
  });
  const candidates = data?.candidates.filter((c) =>
    [
      c.details.displayName,
      c.details.headline,
      c.details.location,
      ...c.skills.map((s) => s.displayName),
    ]
      .join(" ")
      .toLowerCase()
      .includes(query.trim().toLowerCase()),
  );
  return (
    <div className="mx-auto max-w-5xl space-y-4">
      <h1 className="text-2xl font-bold">База талантов</h1>
      <input
        className="field w-full"
        value={query}
        onChange={(e) => search(e.target.value)}
        placeholder="Имя, должность, город или навык"
      />
      {error?.message}
      {candidates?.length === 0 && (
        <p className="panel muted">Нет открытых профилей по вашему запросу</p>
      )}
      {candidates?.map((c) => (
        <Link
          className="panel block hover:border-brand-500"
          href={"/recruiter/talents/" + c.candidateId}
          key={c.candidateId}
        >
          <h2 className="text-lg font-bold">{c.details.displayName}</h2>
          <p className="muted">
            {[c.details.headline, c.details.location]
              .filter(Boolean)
              .join(" · ")}
          </p>
          <div className="mt-3 flex flex-wrap gap-2">
            {c.skills.map((s) => (
              <span className="tag" key={s.skillKey}>
                {s.displayName}
              </span>
            ))}
          </div>
        </Link>
      ))}
    </div>
  );
}
