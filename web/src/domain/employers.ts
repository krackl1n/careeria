import type { Vacancy } from "./types";

export function employers(jobs: Vacancy[]) {
  const groups = new Map<string, Vacancy[]>();
  for (const job of jobs) {
    const group = groups.get(job.companyId);
    if (group) group.push(job);
    else groups.set(job.companyId, [job]);
  }
  return [...groups.values()].sort((a, b) =>
    a[0].companyName.localeCompare(b[0].companyName, "ru"),
  );
}

const normalize = (text: string) => text.toLowerCase().replaceAll("ё", "е");
export function matchesJob(
  job: Vacancy,
  query: string,
  city: string,
  format: string,
) {
  const search = normalize(query.trim());
  return (
    (city === "*" || city === job.location) &&
    (format === "*" || job.workFormat === format) &&
    (!search ||
      [
        job.companyName,
        job.title,
        job.location,
        ...job.skills.map((s) => s.displayName),
      ].some((text) => text && normalize(text).includes(search)))
  );
}

export function jobCount(count: number) {
  const form = new Intl.PluralRules("ru").select(count);
  return (
    count +
    " " +
    (form === "one" ? "вакансия" : form === "few" ? "вакансии" : "вакансий")
  );
}

// Only use an introduction the employer repeats across multiple postings.
export function sharedIntroduction(jobs: Vacancy[]) {
  const paragraphs = jobs
    .map((job) => job.description?.trim().split(/\n\s*\n/, 1)[0])
    .filter((text) => text && text.length <= 300 && !text.includes("<"));
  const counts = new Map<string, number>();
  for (const text of paragraphs) counts.set(text, (counts.get(text) ?? 0) + 1);
  return paragraphs.find(
    (text) => counts.get(text)! > jobs.length / 2 && jobs.length > 1,
  );
}
