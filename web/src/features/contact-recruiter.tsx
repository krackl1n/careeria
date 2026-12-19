"use client";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { Input } from "@/components/ui/input";
import type { Vacancy } from "@/domain/types";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { MessageSquarePlus } from "lucide-react";
import { useAppUi, useSessionQuery } from "@/components/providers";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea";
import { bffFetch } from "@/lib/bff-client";

type Target = Pick<Vacancy, "vacancyId" | "title">;
export function ContactRecruiter(
  props: Target | { onSent: (id: string) => void },
) {
  const [selection, select] = useState<Target>();
  const [query, setQuery] = useState("");
  const target = "onSent" in props ? selection : props;
  const { data } = useSessionQuery();
  const { openAuthModal } = useAppUi();
  const [open, setOpen] = useState(false);
  const [text, setText] = useState("");
  const router = useRouter();
  const client = useQueryClient();
  const catalog = useQuery<{ vacancies: Vacancy[] }>({
    queryKey: ["bff", "vacancies", "contact"],
    enabled: open && !target,
    queryFn: () => bffFetch("/api/bff/vacancies?view=public"),
  });
  const results = catalog.data?.vacancies.filter((v) =>
    (v.title + " " + v.companyName)
      .toLowerCase()
      .includes(query.trim().toLowerCase()),
  );
  const prefix = "По вакансии «" + target?.title + "»\n";
  const send = useMutation({
    mutationFn: () =>
      bffFetch<{ conversationId: string }>("/api/bff/conversations", {
        json: { vacancyId: target?.vacancyId, body: prefix + text.trim() },
      }),
    onSuccess: async ({ conversationId }) => {
      await client.invalidateQueries({ queryKey: ["bff", "conversations"] });
      setText("");
      setOpen(false);
      select(undefined);
      setQuery("");
      if ("onSent" in props) return props.onSent(conversationId);
      router.push("/candidate/messages?conversation=" + conversationId);
    },
  });
  if (data?.user && data.user.role !== "CANDIDATE") return null;
  return (
    <>
      <Button
        type="button"
        className={"onSent" in props ? "" : "w-full"}
        variant={"onSent" in props ? "default" : "outline"}
        onClick={() =>
          data?.authenticated
            ? setOpen(true)
            : openAuthModal("CANDIDATE", "/vacancies/" + target?.vacancyId)
        }
      >
        <MessageSquarePlus />
        Написать HR
      </Button>
      <Dialog
        open={open}
        onOpenChange={(v) => {
          if (!send.isPending) {
            setOpen(v);
            if (!v) {
              select(undefined);
              setText("");
              send.reset();
            }
          }
        }}
      >
        <DialogContent>
          <DialogTitle>Написать HR</DialogTitle>
          <DialogDescription>
            {target?.title ??
              "Выберите вакансию, чтобы задать вопрос рекрутеру"}
          </DialogDescription>
          {!target ? (
            <>
              <Input
                aria-label="Найти вакансию"
                placeholder="Должность или компания"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
              />
              <div className="max-h-[45dvh] overflow-y-auto divide-y">
                {catalog.isPending ? (
                  "Загружаем вакансии…"
                ) : catalog.isError ? (
                  <Button variant="outline" onClick={() => catalog.refetch()}>
                    Повторить загрузку
                  </Button>
                ) : !results?.length ? (
                  "Вакансии не найдены"
                ) : (
                  results.map((v) => (
                    <Button
                      variant="ghost"
                      key={v.vacancyId}
                      onClick={() => select(v)}
                      className="w-full h-auto flex-col items-start gap-1 whitespace-normal py-3 text-left"
                    >
                      <span>{v.title}</span>
                      <span className="text-xs text-muted-foreground">
                        {v.companyName}
                      </span>
                    </Button>
                  ))
                )}
              </div>
            </>
          ) : (
            <form
              className="space-y-3"
              onSubmit={(e) => {
                e.preventDefault();
                if (text.trim() && !send.isPending) send.mutate();
              }}
            >
              <Textarea
                aria-label="Вопрос рекрутеру"
                placeholder="Что хотите уточнить?"
                rows={5}
                value={text}
                onChange={(e) => setText(e.target.value)}
                maxLength={4000 - prefix.length}
                disabled={send.isPending}
              />
              {send.error && (
                <p role="alert" className="text-sm text-destructive">
                  {send.error.message}
                </p>
              )}
              <Button disabled={!text.trim() || send.isPending}>
                Отправить сообщение
              </Button>
            </form>
          )}
        </DialogContent>
      </Dialog>
    </>
  );
}
