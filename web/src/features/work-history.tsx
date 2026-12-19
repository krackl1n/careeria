"use client";
import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Briefcase, Pencil, Plus, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { WorkspaceState } from "@/components/workspace-state";
import type { WorkExperience } from "@/domain/types";
import {
  currentMonth,
  monthInput,
  durationLabel,
  experienceMonths,
  periodLabel,
} from "@/domain/experience";
import { addExperienceSchema } from "@/domain/schemas";
import { bffFetch } from "@/lib/bff-client";

export function ExperienceList({
  items,
  onEdit,
}: {
  items: WorkExperience[];
  onEdit?: (item: WorkExperience, remove: boolean) => void;
}) {
  return (
    <div className="divide-y">
      {items.map((item) => (
        <article
          key={item.experienceId}
          className="space-y-3 py-5 first:pt-0 last:pb-0 [overflow-wrap:anywhere]"
        >
          <div className="flex items-start gap-2">
            <div className="min-w-0 flex-1">
              <h3 className="text-base font-semibold">{item.title}</h3>
              <p className="mt-1 text-sm font-medium">{item.companyName}</p>
            </div>
            {onEdit && (
              <div className="flex">
                <Button
                  size="icon"
                  variant="ghost"
                  aria-label={"Изменить опыт в " + item.companyName}
                  onClick={() => onEdit(item, false)}
                >
                  <Pencil />
                </Button>
                <Button
                  size="icon"
                  variant="ghost"
                  aria-label={"Удалить опыт в " + item.companyName}
                  onClick={() => onEdit(item, true)}
                >
                  <Trash2 />
                </Button>
              </div>
            )}
          </div>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
            <span className="first-letter:uppercase">{periodLabel(item)}</span>
            <span className="rounded-md bg-muted px-2 py-1 text-xs font-medium text-foreground">
              {durationLabel(experienceMonths([item]))}
            </span>
          </div>
          {item.description && (
            <p className="whitespace-pre-wrap text-sm leading-6">
              {item.description}
            </p>
          )}
        </article>
      ))}
    </div>
  );
}
type Editor = { item?: WorkExperience; remove?: boolean };
export function WorkHistory({ items }: { items: WorkExperience[] }) {
  const [editor, setEditor] = useState<Editor>();
  return (
    <Card className="space-y-5 p-5 sm:p-6">
      <div className="workspace-heading">
        <div>
          <h2 className="flex items-center gap-2 text-lg">
            <Briefcase className="size-4 text-brand-600" />
            Опыт работы
          </h2>
          {!!items.length && (
            <p className="mt-1 text-sm text-muted-foreground">
              Общий стаж · {durationLabel(experienceMonths(items))}
            </p>
          )}
        </div>
        <Button variant="outline" size="sm" onClick={() => setEditor({})}>
          <Plus />
          Добавить место работы
        </Button>
      </div>
      {items.length ? (
        <ExperienceList
          items={items}
          onEdit={(item, remove) => setEditor({ item, remove })}
        />
      ) : (
        <WorkspaceState
          compact
          kind="job"
          title="Расскажите о первом опыте"
          description="Добавьте работу, стажировку или практику. Стаж рассчитается по датам."
        />
      )}
      {editor && (
        <ExperienceEditor {...editor} close={() => setEditor(undefined)} />
      )}
    </Card>
  );
}
function ExperienceEditor({
  item,
  remove,
  close,
}: Editor & { close: () => void }) {
  const client = useQueryClient();
  const [current, setCurrent] = useState(!item?.endedOn);
  const [start, setStart] = useState(item ? monthInput(item.startedOn) : "");
  const [end, setEnd] = useState(item?.endedOn ? monthInput(item.endedOn) : "");
  const [issue, setIssue] = useState("");
  const max = monthInput(currentMonth());
  const [startYear, startMonth] = start.split("-").map(Number);
  const [endYear, endMonth] = end.split("-").map(Number);
  const valid =
    start && start <= max && (current || (end >= start && end <= max));
  const change = useMutation({
    mutationFn: (json: Record<string, unknown>) =>
      bffFetch("/api/bff/candidates/me", { json }),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["bff", "candidates"] });
      await client.invalidateQueries({ queryKey: ["bff", "candidate-view"] });
      close();
    },
  });
  return (
    <Dialog
      open
      onOpenChange={(v) => {
        if (!v && !change.isPending) close();
      }}
    >
      <DialogContent className="max-w-xl">
        <DialogTitle className="pr-6">
          {remove
            ? "Удалить место работы?"
            : item
              ? "Изменить место работы"
              : "Добавить место работы"}
        </DialogTitle>
        <DialogDescription>
          {remove
            ? "Запись о работе в «" +
              item?.companyName +
              "» исчезнет из профиля. Ранее сохранённые PDF останутся без изменений."
            : "Укажите месяц начала и окончания работы. Совпадающие периоды учитываются в общем стаже один раз."}
        </DialogDescription>
        <form
          className="space-y-4"
          onSubmit={(event) => {
            event.preventDefault();
            if (change.isPending) return;
            const target = item
              ? { experienceId: item.experienceId, version: item.version }
              : {};
            if (remove) {
              change.mutate({ ...target, action: "remove_experience" });
              return;
            }
            const parsed = addExperienceSchema.safeParse({
              ...Object.fromEntries(new FormData(event.currentTarget)),
              startYear,
              startMonth,
              ...(current ? {} : { endYear, endMonth }),
            });
            if (!parsed.success) {
              setIssue(parsed.error.issues[0].message);
              return;
            }
            setIssue("");
            change.mutate({
              ...target,
              ...parsed.data,
              action: item ? "update_experience" : "add_experience",
            });
          }}
        >
          {!remove && (
            <fieldset
              disabled={change.isPending}
              className="grid min-w-0 gap-4"
            >
              <Label className="grid gap-2">
                Компания
                <Input
                  name="companyName"
                  defaultValue={item?.companyName}
                  maxLength={300}
                  required
                />
              </Label>
              <Label className="grid gap-2">
                Должность
                <Input
                  name="title"
                  defaultValue={item?.title}
                  maxLength={300}
                  required
                />
              </Label>
              <div className="grid gap-3 sm:grid-cols-2">
                <Label className="grid min-w-0 gap-2">
                  Начало работы
                  <Input
                    type="month"
                    min="1900-01"
                    max={max}
                    required
                    value={start}
                    onChange={(e) => setStart(e.target.value)}
                  />
                </Label>
                <Label className="grid min-w-0 gap-2">
                  Окончание работы
                  <Input
                    type="month"
                    disabled={current}
                    required={!current}
                    min={start || "1900-01"}
                    max={max}
                    value={current ? "" : end}
                    onChange={(e) => setEnd(e.target.value)}
                  />
                </Label>
              </div>
              <div className="flex flex-wrap items-center justify-between gap-2">
                <Label className="flex items-center gap-2">
                  <Checkbox
                    checked={current}
                    onCheckedChange={(v) => setCurrent(v === true)}
                  />
                  Работаю здесь сейчас
                </Label>
                {valid && (
                  <span
                    className="text-sm text-muted-foreground"
                    aria-live="polite"
                  >
                    {durationLabel(
                      experienceMonths([
                        {
                          startedOn: {
                            year: startYear,
                            month: startMonth,
                            day: 1,
                          },
                          endedOn: current
                            ? undefined
                            : { year: endYear, month: endMonth, day: 1 },
                        },
                      ]),
                    )}
                  </span>
                )}
              </div>
              <Label className="grid gap-2">
                Обязанности и достижения
                <Textarea
                  rows={5}
                  name="description"
                  maxLength={10000}
                  defaultValue={item?.description}
                  placeholder="Какие задачи решали и чего добились?"
                />
              </Label>
            </fieldset>
          )}
          {(issue || change.error) && (
            <p role="alert" className="text-sm text-destructive">
              {issue || change.error?.message}
            </p>
          )}
          <div className="flex flex-wrap justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={close}
              disabled={change.isPending}
            >
              Отмена
            </Button>
            <Button
              type="submit"
              variant={remove ? "destructive" : "default"}
              disabled={change.isPending}
            >
              {remove ? "Удалить" : "Сохранить опыт"}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
