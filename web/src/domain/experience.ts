import type { CalendarDate, WorkExperience } from "./types";
type Month = Pick<CalendarDate, "year" | "month">;
type Period = Pick<WorkExperience, "startedOn" | "endedOn">;
export function currentMonth(now = new Date()): Month {
  return { year: now.getFullYear(), month: now.getMonth() + 1 };
}
export const monthNumber = (date: Month) => date.year * 12 + date.month;
export const monthInput = (date: Month) =>
  date.year + "-" + String(date.month).padStart(2, "0");
const calendar = new Intl.DateTimeFormat("ru-RU", {
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});
function monthLabel(date: Month) {
  return calendar
    .format(Date.UTC(date.year, date.month - 1, 1))
    .replace(/\s*г\.$/, "");
}
export function periodLabel(item: Period) {
  return (
    monthLabel(item.startedOn) +
    " — " +
    (item.endedOn ? monthLabel(item.endedOn) : "по настоящее время")
  );
}
// Both boundary months count. Concurrent jobs contribute only once to the total.
export function experienceMonths(periods: Period[], now = currentMonth()) {
  const today = monthNumber(now);
  const ranges = periods
    .map((p) => [
      monthNumber(p.startedOn),
      Math.min(today, monthNumber(p.endedOn ?? now)),
    ])
    .sort(([a], [b]) => a - b);
  let total = 0,
    last = -Infinity;
  for (const [start, end] of ranges) {
    total += Math.max(0, end - Math.max(start, last + 1) + 1);
    last = Math.max(end, last);
  }
  return total;
}
const plurals = new Intl.PluralRules("ru");
function unit(n: number, one: string, few: string, many: string) {
  const rule = plurals.select(n);
  return n + " " + (rule === "one" ? one : rule === "few" ? few : many);
}
export function durationLabel(months: number) {
  const years = Math.floor(months / 12),
    rest = months % 12;
  return [
    years && unit(years, "год", "года", "лет"),
    (rest || !years) && unit(rest, "месяц", "месяца", "месяцев"),
  ]
    .filter(Boolean)
    .join(" ");
}
