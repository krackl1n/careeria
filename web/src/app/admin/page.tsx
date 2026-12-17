"use client";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import { labels, type Directory } from "@/domain/company";

export default function Administration() {
  const qc = useQueryClient();
  const { data, error } = useQuery({
    queryKey: ["bff", "admin"],
    queryFn: () => bffFetch<Directory>("/api/bff/admin"),
    refetchInterval: 10000,
  });
  const update = useMutation({
    mutationFn: (body: object) =>
      bffFetch("/api/bff/admin", {
        json: { ...body, companyVersion: data?.company.version },
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["bff", "admin"] }),
  });
  if (!data) return <p>{error?.message || "Загрузка…"}</p>;
  return (
    <div className="mx-auto max-w-5xl space-y-4">
      <h1 className="text-2xl font-bold">
        {data.company.details.name} · Команда
      </h1>
      {data.owner && (
        <form
          className="panel space-y-3"
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            update.mutate({
              action: "invite",
              identityId: f.get("identityId"),
              role: f.get("role"),
            });
          }}
        >
          <h2 className="font-bold">Пригласить сотрудника</h2>
          <p className="muted">
            ID учётной записи указан в настройках пользователя. Приглашение
            действует 7 дней.
          </p>
          <div className="flex flex-wrap gap-2">
            <input
              name="identityId"
              className="field grow"
              required
              placeholder="ID пользователя"
            />
            <select className="field" name="role">
              {[
                "MEMBER_ROLE_RECRUITER",
                "MEMBER_ROLE_HIRING_MANAGER",
                "MEMBER_ROLE_ADMIN",
              ].map((role) => (
                <option key={role} value={role}>
                  {labels[role]}
                </option>
              ))}
            </select>
            <button className="primary" disabled={update.isPending}>
              Пригласить
            </button>
          </div>
        </form>
      )}
      {update.error && (
        <p role="alert" className="text-rose-600">
          {update.error.message}
        </p>
      )}
      <section className="panel space-y-3">
        <h2 className="font-bold">Сотрудники</h2>
        {data.members.map((item) => (
          <div
            key={item.id}
            className="flex flex-wrap items-center justify-between gap-3"
          >
            <code className="break-all text-xs">{item.identityId}</code>
            <span className="tag">{labels[item.role]}</span>
            <span className="muted">{labels[item.status]}</span>
          </div>
        ))}
      </section>
      {data.owner && (
        <section className="panel space-y-4">
          <h2 className="font-bold">Приглашения</h2>
          {data.invitations.map((i) => (
            <div className="flex flex-wrap items-center gap-3" key={i.id}>
              <code className="break-all text-xs">{i.inviteeIdentityId}</code>
              <span className="tag">{labels[i.proposedRole]}</span>
              <span className="muted">{labels[i.status]}</span>
              {i.status === "INVITATION_STATUS_PENDING" && (
                <button
                  className="secondary"
                  disabled={update.isPending}
                  onClick={() =>
                    update.mutate({
                      action: "revoke",
                      invitationId: i.id,
                      version: i.version,
                    })
                  }
                >
                  Отозвать
                </button>
              )}
            </div>
          ))}
        </section>
      )}
    </div>
  );
}
