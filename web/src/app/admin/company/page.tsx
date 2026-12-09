"use client";

import React, { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Building2, CheckCircle2, Save } from "lucide-react";
import type { CompanyProfile } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { useAppUi } from "@/components/providers";

export default function AdminCompanyProfilePage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const { data } = useQuery<{ company: CompanyProfile }>({
    queryKey: ["bff", "admin"],
    queryFn: () => bffFetch("/api/bff/admin"),
  });

  const [name, setName] = useState("");
  const [website, setWebsite] = useState("");
  const [headquarters, setHeadquarters] = useState("");
  const [description, setDescription] = useState("");

  useEffect(() => {
    if (data?.company) {
      setName(data.company.name);
      setWebsite(data.company.website);
      setHeadquarters(data.company.headquarters);
      setDescription(data.company.description);
    }
  }, [data?.company]);

  const saveMutation = useMutation({
    mutationFn: () =>
      bffFetch("/api/bff/admin", {
        method: "PATCH",
        json: {
          action: "update_company_profile",
          name,
          website,
          headquarters,
          description,
        },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      notify("Профиль организации-работодателя сохранён", "success");
    },
  });

  const company = data?.company;
  if (!company) return null;

  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
            Профиль и реквизиты организации
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Управление публичной витриной работодателя и корпоративной структурой подразделений (Company Service).
          </p>
        </div>

        <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3.5 py-1.5 text-xs font-bold text-emerald-700 dark:text-emerald-300">
          <CheckCircle2 className="h-4 w-4" />
          Верифицированный ИТ-работодатель
        </span>
      </div>

      <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4">
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label className="block text-xs font-bold mb-1">Название бренда</label>
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3.5 py-2 text-sm font-semibold"
            />
          </div>
          <div>
            <label className="block text-xs font-bold mb-1">Штаб-квартира</label>
            <input
              value={headquarters}
              onChange={(e) => setHeadquarters(e.target.value)}
              className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3.5 py-2 text-sm"
            />
          </div>
          <div>
            <label className="block text-xs font-bold mb-1">ИНН / ОГРН</label>
            <input
              disabled
              value={`${company.inn} / ${company.ogrn}`}
              className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800/50 px-3.5 py-2 text-xs text-slate-500"
            />
          </div>
          <div>
            <label className="block text-xs font-bold mb-1">Корпоративный сайт</label>
            <input
              value={website}
              onChange={(e) => setWebsite(e.target.value)}
              className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-3.5 py-2 text-sm"
            />
          </div>
        </div>

        <div>
          <label className="block text-xs font-bold mb-1">Описание компании</label>
          <textarea
            rows={4}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-3.5 text-xs leading-relaxed"
          />
        </div>

        <div>
          <div className="text-xs font-bold mb-2 flex items-center gap-1.5">
            <Building2 className="h-3.5 w-3.5 text-brand-600" />
            Активные подразделения организации:
          </div>
          <div className="flex flex-wrap gap-2">
            {company.departments.map((d) => (
              <span
                key={d}
                className="rounded-lg bg-brand-50 dark:bg-brand-950 px-3 py-1 text-xs font-semibold text-brand-700 dark:text-brand-300"
              >
                {d}
              </span>
            ))}
          </div>
        </div>

        <button
          type="button"
          onClick={() => saveMutation.mutate()}
          className="inline-flex items-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 px-5 py-2.5 text-xs font-bold text-white"
        >
          <Save className="h-4 w-4" />
          Сохранить карточку компании
        </button>
      </div>
    </div>
  );
}
