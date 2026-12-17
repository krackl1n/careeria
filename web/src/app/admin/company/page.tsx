"use client";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
import type { Directory } from "@/domain/company";
export default function Company() {
  const qc = useQueryClient();
  const { data, error } = useQuery({
    queryKey: ["bff", "admin"],
    queryFn: () => bffFetch<Directory>("/api/bff/admin"),
  });
  const update = useMutation({
    mutationFn: (json: object) => bffFetch("/api/bff/admin", { json }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["bff"] }),
  });
  if (!data) return <p>{error?.message || "Загрузка…"}</p>;
  return (
    <form
      className="panel mx-auto grid max-w-2xl gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        const f = new FormData(e.currentTarget);
        update.mutate({
          action: "company",
          name: f.get("name"),
          description: f.get("description"),
          companyVersion: data.company.version,
        });
      }}
    >
      <h1 className="text-2xl font-bold">Профиль компании</h1>
      <label>
        Название
        <input
          className="field mt-2 w-full"
          name="name"
          disabled={!data.owner}
          required
          defaultValue={data.company.details.name}
        />
      </label>
      <label>
        Описание
        <textarea
          className="field mt-2 w-full"
          name="description"
          rows={6}
          disabled={!data.owner}
          defaultValue={data.company.details.description}
        />
      </label>
      {data.owner && (
        <button disabled={update.isPending} className="primary">
          Сохранить
        </button>
      )}
      {update.error?.message}
      {update.isSuccess && "Изменения сохранены"}
    </form>
  );
}
