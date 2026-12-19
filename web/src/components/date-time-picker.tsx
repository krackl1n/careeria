"use client";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { Label } from "./ui/label";
export type LocalTime = { date: string; time: string };
export const emptyTime: LocalTime = { date: "", time: "" };
function day(d: Date) {
  return [
    d.getFullYear(),
    String(d.getMonth() + 1).padStart(2, "0"),
    String(d.getDate()).padStart(2, "0"),
  ].join("-");
}
export function localTimeValue({ date, time }: LocalTime) {
  const value = date + "T" + time;
  return date && time && Number.isFinite(Date.parse(value)) ? value : "";
}
export function DateTimePicker({
  label,
  value,
  onChange,
  expiry = false,
}: {
  label: string;
  value: LocalTime;
  onChange: (next: LocalTime) => void;
  expiry?: boolean;
}) {
  const today = new Date();
  const minimum = new Date(today.getTime() + (expiry ? 86400000 : 0));
  const full = localTimeValue(value);
  return (
    <fieldset lang="ru" className="min-w-0 space-y-2">
      <legend className="text-sm font-medium">{label}</legend>
      <div className="grid grid-cols-[minmax(0,1fr)_minmax(6.5rem,0.7fr)] gap-2">
        <Label className="grid min-w-0 gap-1 text-xs">
          Дата
          <span className="relative">
            <Input
              className="peer min-w-0"
              type="date"
              min={day(minimum)}
              value={value.date}
              onChange={(e) => onChange({ ...value, date: e.target.value })}
            />
            {value.date && (
              <span
                aria-hidden="true"
                className="pointer-events-none absolute inset-y-1 left-1 right-8 flex items-center bg-background pl-2 text-sm tabular-nums peer-focus:hidden"
              >
                {value.date.split("-").reverse().join(".")}
              </span>
            )}
          </span>
        </Label>
        <Label className="grid min-w-0 gap-1 text-xs">
          Время
          <span className="relative">
            <Input
              className="peer min-w-0"
              type="time"
              value={value.time}
              onChange={(e) => onChange({ ...value, time: e.target.value })}
            />
            {value.time && (
              <span
                aria-hidden="true"
                className="pointer-events-none absolute inset-y-1 left-1 right-8 flex items-center bg-background pl-2 text-sm tabular-nums peer-focus:hidden"
              >
                {value.time}
              </span>
            )}
          </span>
        </Label>
      </div>
      <div className="flex flex-wrap gap-1">
        {(expiry ? [1, 3, 7] : [0, 1, 2]).map((offset) => {
          const d = new Date(today);
          d.setDate(d.getDate() + offset);
          return (
            <Button
              key={offset}
              type="button"
              size="sm"
              variant={value.date === day(d) ? "secondary" : "outline"}
              onClick={() => onChange({ ...value, date: day(d) })}
            >
              {["Сегодня", "Завтра", "Послезавтра"][offset] ??
                (offset === 3 ? "Через 3 дня" : "Через неделю")}
            </Button>
          );
        })}
      </div>
      {full && Date.parse(full) < minimum.getTime() && (
        <p role="alert" className="text-xs text-destructive">
          {expiry
            ? "До окончания срока должно оставаться не менее 24 часов"
            : "Выберите будущее время встречи"}
        </p>
      )}
    </fieldset>
  );
}
