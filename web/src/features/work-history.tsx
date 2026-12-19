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
import { Choice } from "@/components/choice";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { WorkspaceState } from "@/components/workspace-state";
import type { WorkExperience } from "@/domain/types";
import {
  currentMonth,
  monthNumber,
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
type MonthSelection = { year?: number; month?: number };
const months = Array.from({ length: 12 }, (_, i) => ({
  value: String(i + 1),
  label: new Date(2020, i, 1)
    .toLocaleString("ru-RU", { month: "long" })
    .replace(/^./, (c) => c.toUpperCase()),
}));
function MonthPicker({
  label,
  value,
  onChange,
  minYear = 1900,
}: {
  label: string;
  value: MonthSelection;
  onChange: (v: MonthSelection) => void;
  minYear?: number;
}) {
  const now = currentMonth();
  const limit = value.year === now.year ? now.month : 12;
  return (
    <fieldset className="min-w-0 space-y-2">
      <legend className="text-sm font-medium">{label}</legend>
      <div className="grid grid-cols-[minmax(0,1fr)_6rem] gap-2">
        <Choice
          label="Месяц"
          value={String(value.month ?? "")}
          options={months.slice(0, limit)}
          onChange={(m) => onChange({ ...value, month: Number(m) })}
        />
        <Choice
          label="Год"
          value={String(value.year ?? "")}
          options={Array.from({ length: now.year - minYear + 1 }, (_, i) => ({
            value: String(now.year - i),
            label: String(now.year - i),
          }))}
          onChange={(y) => {
            const year = Number(y);
            onChange({
              year,
              month:
                year === now.year && value.month && value.month > now.month
                  ? undefined
                  : value.month,
            });
          }}
        />
      </div>
    </fieldset>
  );
}
function ExperienceEditor({
  item,
  remove,
  close,
}: Editor & { close: () => void }) {
  const client = useQueryClient();
  const [current, setCurrent] = useState(!item?.endedOn);
  const [start, setStart] = useState<MonthSelection>(item?.startedOn ?? {});
  const [end, setEnd] = useState<MonthSelection>(item?.endedOn ?? {});
  const [attempted, setAttempted] = useState(false);
  const [issue, setIssue] = useState("");
  const { year: startYear, month: startMonth } = start;
  const { year: endYear, month: endMonth } = end;
  const first =
    startYear && startMonth
      ? { year: startYear, month: startMonth, day: 1 }
      : undefined;
  const last =
    endYear && endMonth
      ? { year: endYear, month: endMonth, day: 1 }
      : undefined;
  const dateError = !first
    ? "Выберите месяц и год начала работы"
    : current
      ? ""
      : !last
        ? "Выберите месяц и год окончания работы или отметьте «Работаю здесь сейчас»"
        : monthNumber(last) < monthNumber(first)
          ? "Окончание работы раньше начала"
          : "";
  const valid = first && !dateError;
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
            setAttempted(true);
            if (dateError) return;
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
                <MonthPicker
                  label="Начало работы"
                  value={start}
                  onChange={(v) => {
                    setStart(v);
                    if (v.year && end.year && v.year > end.year) setEnd({});
                  }}
                />
                {!current && (
                  <MonthPicker
                    label="Окончание работы"
                    minYear={start.year}
                    value={end}
                    onChange={setEnd}
                  />
                )}
              </div>
              <div className="flex flex-wrap items-center justify-between gap-2">
                <Label className="flex items-center gap-2">
                  <Checkbox
                    checked={current}
                    onCheckedChange={(v) => setCurrent(v === true)}
                  />
                  Работаю здесь сейчас
                </Label>
                {valid && first && (
                  <span
                    className="text-sm text-muted-foreground"
                    aria-live="polite"
                  >
                    {durationLabel(
                      experienceMonths([
                        {
                          startedOn: first,
                          endedOn: current ? undefined : last,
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
          {!remove &&
          dateError &&
          (attempted || (!current && first && last)) ? (
            <p role="alert" className="text-sm text-destructive">
              {dateError}
            </p>
          ) : (
            (issue || change.error) && (
              <p role="alert" className="text-sm text-destructive">
                {issue || change.error?.message}
              </p>
            )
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
