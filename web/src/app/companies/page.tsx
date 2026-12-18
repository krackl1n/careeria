"use client";

import { clientId } from "@/lib/client-id";
import { useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import Link from "next/link";
import { Choice } from "@/components/choice";
import {
  employers,
  matchesJob,
  jobCount,
  sharedIntroduction,
} from "@/domain/employers";
import {
  DirectoryState,
  FormatChoice,
  JobSearch,
  NoMatches,
  useDirectory,
} from "./directory";
import { CompanyArt } from "./company-art";
import { ArrowRight, MapPin } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { LegalAcceptance } from "@/components/legal-acceptance";
import { revision } from "@/domain/legal";
import type { Vacancy } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { useSessionQuery } from "@/components/providers";
import { PublicHeader } from "@/components/public-header";

function RegisterCompany() {
  const router = useRouter();
  const client = useQueryClient();
  const { data: session } = useSessionQuery();
  const [accepted, setAccepted] = useState(false);
  const [busy, setBusy] = useState(false);
  const [requestId, setRequestId] = useState("");
  const [error, setError] = useState("");
  if (!session) return null;
  if (!session.authenticated)
    return (
      <Button variant="outline" asChild>
        <Link href="/register?role=company">Зарегистрировать организацию</Link>
      </Button>
    );
  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button variant="outline">Зарегистрировать организацию</Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Новая организация</DialogTitle>
          <DialogDescription>
            Вы станете владельцем организации. Реквизиты для проверки можно
            заполнить в профиле компании.
          </DialogDescription>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={async (event) => {
            event.preventDefault();
            const name = new FormData(event.currentTarget).get("name");
            setBusy(true);
            setError("");
            try {
              await bffFetch("/api/bff/session", {
                json: {
                  action: "create_company",
                  name,
                  requestId,
                  termsRevision: revision,
                },
              });
              await client.invalidateQueries({ queryKey: ["bff"] });
              router.push("/admin/company");
            } catch (e) {
              setError(
                e instanceof Error
                  ? e.message
                  : "Не удалось создать организацию",
              );
              setBusy(false);
            }
          }}
        >
          <Label htmlFor="company">Название организации</Label>
          <Input
            id="company"
            name="name"
            required
            maxLength={200}
            disabled={busy}
            onChange={() => setRequestId(clientId())}
          />
          <LegalAcceptance accepted={accepted} onChange={setAccepted} />
          {error && (
            <p role="alert" className="text-sm text-red-600">
              {error}
            </p>
          )}
          <Button type="submit" disabled={!accepted || busy || !requestId}>
            Создать организацию
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function EmployerCard({
  jobs,
  matching,
}: {
  jobs: Vacancy[];
  matching: Vacancy[];
}) {
  const company = jobs[0];
  const locations = [
    ...new Set(matching.map((j) => j.location).filter(Boolean)),
  ];
  const intro = sharedIntroduction(jobs);
  return (
    <Card
      asChild
      className="group flex min-w-0 flex-col overflow-hidden rounded-2xl shadow-none transition-colors hover:border-brand-500 focus-visible:ring-2 focus-visible:ring-brand-500"
    >
      <Link href={"/companies/" + company.companyId}>
        <CompanyArt job={company} />
        <div className="flex flex-1 flex-col p-5 pt-4">
          <h2 className="text-xl font-semibold [overflow-wrap:anywhere]">
            {company.companyName}
          </h2>
          {!!locations.length && (
            <p className="mt-1 flex items-center gap-1.5 text-sm text-muted-foreground">
              <MapPin className="size-4 shrink-0" />
              {locations.join(", ")}
            </p>
          )}
          {intro && (
            <p className="mt-4 line-clamp-2 text-sm leading-5 text-muted-foreground">
              {intro}
            </p>
          )}
          <div className="my-4 space-y-1 text-sm font-medium">
            {matching.slice(0, 2).map((j) => (
              <p key={j.vacancyId} className="truncate">
                {j.title}
              </p>
            ))}
          </div>
          <div className="mt-auto flex items-center justify-between border-t pt-4 text-sm font-medium text-brand-700 dark:text-brand-300">
            {matching.length < jobs.length
              ? `Подходит ${matching.length} из ${jobs.length}`
              : jobCount(jobs.length)}
            <ArrowRight className="size-4 motion-safe:transition-transform motion-safe:group-hover:translate-x-1" />
          </div>
        </div>
      </Link>
    </Card>
  );
}
export default function CompaniesDirectoryPage() {
  const { data, isError, refetch } = useDirectory();
  const [query, setQuery] = useState("");
  const [city, setCity] = useState("*");
  const [format, setFormat] = useState("*");
  const jobs = data ?? [];
  const cities = [...new Set(jobs.map((j) => j.location).filter(Boolean))].sort(
    (a, b) => a.localeCompare(b, "ru"),
  );
  const companies = employers(jobs)
    .map((group) => ({
      jobs: group,
      matching: group.filter((j) => matchesJob(j, query, city, format)),
    }))
    .filter((c) => c.matching.length);
  const reset = () => {
    setQuery("");
    setCity("*");
    setFormat("*");
  };
  return (
    <div className="min-h-screen bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 sm:py-10">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <h1 className="text-3xl font-semibold sm:text-4xl">Компании</h1>
            {data && (
              <p role="status" className="mt-2 text-muted-foreground">
                Компаний с вакансиями — {companies.length} ·{" "}
                {jobCount(companies.reduce((n, c) => n + c.matching.length, 0))}
              </p>
            )}
          </div>
          <RegisterCompany />
        </div>
        <div className="my-6 flex flex-col gap-3 lg:flex-row">
          <JobSearch
            label="Компания, должность или навык"
            value={query}
            change={setQuery}
          />
          <div className="grid grid-cols-2 gap-3 sm:flex">
            <Choice
              label="Город"
              value={city}
              onChange={setCity}
              className="h-11 min-w-0 gap-2 bg-card shadow-none sm:w-56"
              options={[
                { value: "*", label: "Все города" },
                ...cities.map((value) => ({ value, label: value })),
              ]}
            />
            <FormatChoice value={format} change={setFormat} />
          </div>
        </div>
        {!data ? (
          <DirectoryState error={isError} retry={refetch} />
        ) : !jobs.length ? (
          <p>Пока нет открытых вакансий.</p>
        ) : !companies.length ? (
          <NoMatches reset={reset} />
        ) : (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {companies.map((c) => (
              <EmployerCard key={c.jobs[0].companyId} {...c} />
            ))}
          </div>
        )}
      </main>
    </div>
  );
}
