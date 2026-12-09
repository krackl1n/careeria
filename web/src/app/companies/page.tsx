"use client";

import React from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import {
  Building2,
  CheckCircle2,
  Globe,
  MapPin,
  Users,
} from "lucide-react";
import type { CompanyProfile, Vacancy } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { PublicHeader } from "@/components/public-header";

export default function CompaniesDirectoryPage() {
  const { data } = useQuery<{
    vacancies: Vacancy[];
    companies: CompanyProfile[];
  }>({
    queryKey: ["bff", "companies-directory"],
    queryFn: () => bffFetch("/api/bff/vacancies?view=public"),
  });

  const companies = data?.companies ?? [];
  const vacancies = data?.vacancies ?? [];

  return (
    <div className="min-h-screen bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6">
        <div className="max-w-2xl">
          <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
            Верифицированные компании-работодатели
          </h1>
          <p className="mt-1.5 text-sm text-slate-600 dark:text-slate-400">
            Все организации проходят проверку реквизитов в Company Service и работают по регламенту ответа соискателю до 24 часов.
          </p>
        </div>

        <div className="mt-6 grid grid-cols-1 gap-5 md:grid-cols-2">
          {companies.map((c) => {
            const openCount = vacancies.filter(
              (v) => v.companyId === c.companyId
            ).length;
            return (
              <div
                key={c.companyId}
                className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card flex flex-col justify-between"
              >
                <div>
                  <div className="flex items-start justify-between gap-3">
                    <div className="flex items-center gap-3.5">
                      <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-brand-50 dark:bg-brand-950 text-base font-extrabold text-brand-700 dark:text-brand-300">
                        {c.code}
                      </div>
                      <div>
                        <div className="flex items-center gap-1.5">
                          <h2 className="text-base font-bold text-slate-900 dark:text-white">
                            {c.name}
                          </h2>
                          {c.verified && (
                            <CheckCircle2 className="h-4 w-4 text-brand-600" />
                          )}
                        </div>
                        <div className="text-xs text-slate-500">{c.industry}</div>
                      </div>
                    </div>
                    {c.accreditedIt && (
                      <span className="rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300">
                        Аккредитованная IT
                      </span>
                    )}
                  </div>

                  <p className="mt-3.5 text-xs leading-relaxed text-slate-600 dark:text-slate-300">
                    {c.description}
                  </p>
                </div>

                <div className="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 dark:border-slate-800 pt-4 text-xs text-slate-500">
                  <div className="flex items-center gap-4">
                    <span className="inline-flex items-center gap-1">
                      <MapPin className="h-3.5 w-3.5" />
                      {c.headquarters}
                    </span>
                    <span className="inline-flex items-center gap-1">
                      <Users className="h-3.5 w-3.5" />
                      {c.employeesRange}
                    </span>
                    <span className="inline-flex items-center gap-1">
                      <Globe className="h-3.5 w-3.5" />
                      ИНН {c.inn}
                    </span>
                  </div>

                  <Link
                    href={`/?q=${encodeURIComponent(c.name)}`}
                    className="inline-flex items-center gap-1.5 rounded-lg bg-brand-50 dark:bg-brand-950 px-3 py-1.5 font-semibold text-brand-600 dark:text-brand-300 hover:bg-brand-100"
                  >
                    <Building2 className="h-3.5 w-3.5" />
                    Открытые вакансии ({openCount})
                  </Link>
                </div>
              </div>
            );
          })}
        </div>
      </main>
    </div>
  );
}
