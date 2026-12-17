"use client";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { bffFetch } from "@/lib/bff-client";
type Template = { title: string; id: string; version: string };
export default function Templates() {
  const qc = useQueryClient();
  const { data, error } = useQuery({
    queryKey: ["bff", "templates"],
    queryFn: () => bffFetch<{ templates: Template[] }>("/api/bff/assessments"),
  });
  const save = useMutation({
    mutationFn: (json: object) => bffFetch("/api/bff/assessments", { json }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["bff", "templates"] }),
  });
  const form = (item?: Template) => (
    <form
      key={item?.id || "new"}
      className="panel flex flex-wrap items-center gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        const title = new FormData(e.currentTarget).get("title");
        save.mutate({ title, id: item?.id, version: item?.version });
      }}
    >
      <input
        name="title"
        className="field grow"
        placeholder="Название шаблона"
        required
        defaultValue={item?.title}
      />
      <button className="primary" disabled={save.isPending}>
        {item ? "Переименовать" : "Создать шаблон"}
      </button>
    </form>
  );
  return (
    <div className="mx-auto max-w-4xl space-y-4">
      <h1 className="text-2xl font-bold">Шаблоны оценки</h1>
      <p className="muted">
        Можно создать и переименовать черновик. Для публикации заданий и
        автопроверки требуется подключённый Sandbox Runner.
      </p>
      {form()}
      {error?.message}
      {save.error?.message}
      {data?.templates.map((t) => form(t))}
    </div>
  );
}
