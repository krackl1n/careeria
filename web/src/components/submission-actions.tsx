"use client";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { Pencil, Trash2 } from "lucide-react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { JobApplication, CandidateProfile } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { Button } from "./ui/button";
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogDescription,
} from "./ui/dialog";
import { Label } from "./ui/label";
import { Textarea } from "./ui/textarea";
import { Choice } from "./choice";
import { useAppUi } from "./providers";

export function SubmissionActions({
  app,
  detail = false,
}: {
  app: JobApplication;
  detail?: boolean;
}) {
  const [mode, setMode] = useState<"edit" | "remove">();
  const [selected, select] = useState("keep");
  const qc = useQueryClient();
  const router = useRouter();
  const { notify } = useAppUi();
  const closed = ["REJECTED", "HIRED", "WITHDRAWN"].includes(app.currentStage);
  const profile = useQuery<{ profile: CandidateProfile }>({
    queryKey: ["bff", "candidates", "me", "submission"],
    enabled: mode === "edit",
    queryFn: () => bffFetch("/api/bff/candidates/me"),
  });
  const resumes =
    profile.data?.profile.resumes.filter(
      (r) => r.activeVersionId && r.activeVersionId !== app.resumeVersionId,
    ) ?? [];
  const save = useMutation({
    mutationFn: async ({
      remove,
      coverLetter,
    }: {
      remove: boolean;
      coverLetter: string;
    }) => {
      const patch = (json: object) =>
        bffFetch("/api/bff/applications/" + app.applicationId, {
          method: "PATCH",
          json,
        });
      const expectedRevision = app.submissionRevision;
      if (remove) {
        if (!closed)
          await patch({
            action: "withdraw",
            reason: "Отзыв по инициативе соискателя",
          });
        await patch({ action: "hide_submission", expectedRevision });
      } else {
        const resume = resumes.find((r) => r.resumeId === selected);
        if (selected !== "keep" && !resume)
          throw new Error("Выберите доступное резюме");
        await patch({
          action: "edit_submission",
          expectedRevision,
          coverLetter,
          resumeId: resume?.resumeId,
          resumeVersionId: resume?.activeVersionId,
        });
      }
      return remove;
    },
    onSuccess: (remove) => {
      setMode(undefined);
      notify(remove ? "Отклик удалён из списка" : "Отклик обновлён");
      if (remove && detail) router.replace("/candidate/applications");
    },
    onError: (e) => notify(e.message, "error"),
    onSettled: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: ["bff", "applications"] }),
        qc.invalidateQueries({
          queryKey: ["bff", "application", app.applicationId],
        }),
      ]);
    },
  });
  if (["OFFER_ACCEPTED", "CANCELLED"].includes(app.currentStage)) return null;
  return (
    <div className="flex flex-wrap gap-2">
      {app.currentStage === "APPLIED" && (
        <Button
          size="sm"
          variant="outline"
          onClick={() => {
            select("keep");
            setMode("edit");
          }}
        >
          <Pencil />
          Изменить отклик
        </Button>
      )}
      <Button size="sm" variant="ghost" onClick={() => setMode("remove")}>
        <Trash2 />
        Удалить
      </Button>
      <Dialog
        open={!!mode}
        onOpenChange={(v) => {
          if (!v && !save.isPending) setMode(undefined);
        }}
      >
        <DialogContent>
          <DialogTitle>
            {mode === "edit" ? "Изменить отклик" : "Удалить отклик?"}
          </DialogTitle>
          <DialogDescription>
            {[app.vacancyTitle, app.companyName].filter(Boolean).join(" · ")}
          </DialogDescription>
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault();
              save.mutate({
                remove: mode === "remove",
                coverLetter: String(
                  new FormData(e.currentTarget).get("letter") ?? "",
                ),
              });
            }}
          >
            {mode === "edit" ? (
              <>
                <Choice
                  label="Резюме"
                  className="w-full"
                  value={selected}
                  onChange={select}
                  options={[
                    {
                      value: "keep",
                      label: app.resumeFilename
                        ? "Оставить · " + app.resumeFilename
                        : "Оставить без изменений",
                    },
                    ...resumes.map((r) => ({
                      value: r.resumeId,
                      label: r.title,
                    })),
                  ]}
                />
                {profile.isError && (
                  <p role="alert">
                    Не удалось загрузить другие резюме.{" "}
                    <Button
                      type="button"
                      variant="link"
                      onClick={() => profile.refetch()}
                    >
                      Повторить
                    </Button>
                  </p>
                )}
                <Label className="grid gap-2">
                  Сопроводительное письмо
                  <Textarea
                    name="letter"
                    rows={6}
                    maxLength={4000}
                    defaultValue={app.coverLetter}
                  />
                </Label>
              </>
            ) : (
              <p className="text-sm">
                {closed
                  ? "Отклик исчезнет из вашего списка."
                  : "Отклик будет отозван и удалён из вашего списка. Участие в отборе прекратится."}{" "}
                История у работодателя сохранится.
              </p>
            )}
            <div className="flex justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                disabled={save.isPending}
                onClick={() => setMode(undefined)}
              >
                Отмена
              </Button>
              <Button
                type="submit"
                disabled={save.isPending}
                variant={mode === "remove" ? "destructive" : "default"}
              >
                {mode === "edit"
                  ? "Сохранить"
                  : closed
                    ? "Удалить"
                    : "Отозвать и удалить"}
              </Button>
            </div>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  );
}
