"use client";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import { labels, type Invitation } from "@/domain/company";
import { PublicHeader } from "@/components/public-header";
export default function Invitations() {
  const qc = useQueryClient();
  const { data, error } = useQuery({
    queryKey: ["bff", "invitations"],
    queryFn: () =>
      bffFetch<{ invitations: (Invitation & { name: string })[] }>(
        "/api/bff/invitations",
      ),
  });
  const accept = useMutation({
    mutationFn: (id: string) =>
      bffFetch("/api/bff/invitations", { json: { id } }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["bff"] }),
  });
  return (
    <>
      <PublicHeader />
      <main className="mx-auto max-w-3xl space-y-4 p-6">
        <h1 className="text-2xl font-bold">Приглашения в компании</h1>
        {error?.message}
        {accept.error?.message}
        {accept.isSuccess && (
          <p className="panel">
            Вы в команде. Выберите новое рабочее место в личном кабинете.
          </p>
        )}
        {data && !data.invitations.length && <p>Новых приглашений нет</p>}
        {data?.invitations.map((i) => (
          <section
            className="panel flex flex-wrap items-center justify-between gap-3"
            key={i.id}
          >
            <strong>{i.name}</strong>
            <span className="tag">{labels[i.proposedRole]}</span>
            <span className="muted">{labels[i.status]}</span>
            {i.status === "INVITATION_STATUS_PENDING" && (
              <button
                className="primary"
                disabled={accept.isPending}
                onClick={() => accept.mutate(i.id)}
              >
                Принять приглашение
              </button>
            )}
          </section>
        ))}
      </main>
    </>
  );
}
