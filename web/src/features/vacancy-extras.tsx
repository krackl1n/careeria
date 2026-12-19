"use client";
import dynamic from "next/dynamic";
import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ExternalLink, MapPin, ArrowUpRight } from "lucide-react";
import { Card } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { bffFetch } from "@/lib/bff-client";
import { formatCompensation } from "@/lib/utils";
import type { Vacancy } from "@/domain/types";
import { isPage, vacancyPage } from "@/domain/vacancy-page";
import { experienceLabel } from "@/domain/vacancy-content";
const OfficeMap = dynamic(() => import("./office-map"), {
  ssr: false,
  loading: () => <p>Загружаем карту…</p>,
});
const centers: Record<string, [number, number]> = {
  Казань: [55.79, 49.12],
  Москва: [55.75, 37.62],
  Екатеринбург: [56.84, 60.6],
  Новосибирск: [55.03, 82.92],
  "Санкт-Петербург": [59.94, 30.32],
  Самара: [53.2, 50.13],
  "Нижний Новгород": [56.32, 44],
};
function Office({ vacancy: v }: { vacancy: Vacancy }) {
  const [show, setShow] = useState(false);
  const office = isPage(v.description)
    ? vacancyPage(v.description).office
    : undefined;
  const city = v.location?.split(",")[0].trim();
  const center = Object.hasOwn(centers, city) ? centers[city] : undefined;
  if (!office && !city) return null;
  const [lat, lon] = office ? [office.lat, office.lon] : (center ?? [0, 0]);
  return (
    <Card className="space-y-3 p-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="flex items-center gap-2 font-semibold">
            <MapPin className="size-5 text-brand-600" />
            {office?.name || v.location}
          </h2>
          <p className="mt-1 text-sm text-muted-foreground">
            {office
              ? "Адрес от работодателя"
              : v.workFormat === "WORK_FORMAT_REMOTE"
                ? "Город команды · удалённая работа"
                : "Указан город без точного адреса"}
          </p>
        </div>
        {(office || center) && (
          <Button
            variant="outline"
            aria-expanded={show}
            onClick={() => setShow(!show)}
          >
            {show ? "Скрыть карту" : "Показать карту"}
          </Button>
        )}
        <a
          className="inline-flex items-center gap-1 text-sm underline"
          target="_blank"
          rel="noopener noreferrer"
          href={
            "https://yandex.ru/maps/?" +
            (office
              ? "pt=" + lon + "," + lat + "&z=16"
              : "text=" + encodeURIComponent(v.location))
          }
        >
          Яндекс Карты <ExternalLink className="size-3" />
        </a>
      </div>
      {show && <OfficeMap lat={lat} lon={lon} exact={!!office} />}
    </Card>
  );
}
export function similarJobs(v: Vacancy, list: Vacancy[]) {
  const skills = new Set(v.skills.map((s) => s.skillKey));
  return list
    .filter(
      (j) =>
        j.vacancyId !== v.vacancyId && j.status === "VACANCY_STATUS_PUBLISHED",
    )
    .map((j) => {
      const match = j.skills.filter((s) => skills.has(s.skillKey)).length;
      const spec =
        v.specialization !== "UNSPECIFIED" &&
        v.specialization === j.specialization;
      return {
        j,
        score:
          match || spec
            ? match * 5 +
              Number(spec) * 3 +
              Number(v.seniority === j.seniority) * 2 +
              Number(v.location === j.location) +
              Number(v.workFormat === j.workFormat)
            : 0,
      };
    })
    .filter((r) => r.score > 0)
    .sort((a, b) => b.score - a.score)
    .slice(0, 3)
    .map((r) => r.j);
}
export function VacancyExtras({ vacancy: v }: { vacancy: Vacancy }) {
  const { data } = useQuery({
    queryKey: ["bff", "vacancies", "public", "related"],
    queryFn: () =>
      bffFetch<{ vacancies: Vacancy[] }>("/api/bff/vacancies?view=public"),
    staleTime: 60000,
  });
  const jobs = similarJobs(v, data?.vacancies ?? []);
  return (
    <>
      <Office vacancy={v} />
      {jobs.length > 0 && (
        <section>
          <h2 className="mb-3 text-xl font-semibold">Похожие вакансии</h2>
          <Card className="divide-y">
            {jobs.map((j) => (
              <Link
                className="group flex items-center justify-between gap-3 p-5 hover:bg-muted"
                key={j.vacancyId}
                href={"/vacancies/" + j.vacancyId}
              >
                <div>
                  <h3 className="font-semibold group-hover:underline">
                    {j.title}
                  </h3>
                  <div className="mt-1 text-sm text-muted-foreground">
                    {j.companyName} · {j.location} ·{" "}
                    {experienceLabel(j.requiredExperienceYears)}
                  </div>
                  <p className="mt-1 text-sm font-medium">
                    {formatCompensation(j.compensation).primary}
                  </p>
                </div>
                <ArrowUpRight className="size-5 shrink-0" />
              </Link>
            ))}
          </Card>
        </section>
      )}
    </>
  );
}
