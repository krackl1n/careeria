"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { ArrowRight, ShieldCheck } from "lucide-react";
import {
  registerFormSchema,
  type RegisterFormValues,
} from "@/domain/schemas";
import type { SessionUser } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, getRoleDefaultPath } from "@/lib/utils";
import { PublicHeader } from "@/components/public-header";
import { useAppUi } from "@/components/providers";

export default function RegisterPage() {
  const router = useRouter();
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const form = useForm<RegisterFormValues>({
    resolver: zodResolver(registerFormSchema),
    defaultValues: {
      role: "CANDIDATE",
      familyName: "",
      givenName: "",
      middleName: "",
      email: "",
      phoneNumber: "",
      companyName: "",
      password: "",
    },
  });

  const selectedRole = form.watch("role");

  const onSubmit = form.handleSubmit(async (values) => {
    setErrorMsg(null);
    try {
      const res = await bffFetch<{ user: SessionUser }>(
        "/api/bff/auth/register",
        {
          method: "POST",
          json: values,
        }
      );
      await qc.invalidateQueries({ queryKey: ["bff"] });
      notify(`Учётная запись ${res.user.displayName} создана!`, "success");
      router.push(getRoleDefaultPath(res.user.role));
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Ошибка регистрации");
    }
  });

  return (
    <div className="min-h-screen flex flex-col bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="flex flex-1 items-center justify-center p-4 sm:p-8">
        <div className="w-full max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-7 shadow-elevated">
          <h1 className="text-2xl font-bold text-slate-900 dark:text-white">
            Регистрация в Careeria
          </h1>
          <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
            Создайте личный кабинет соискателя или корпоративное пространство работодателя
          </p>

          <div className="mt-5 grid grid-cols-3 gap-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 p-1">
            {(
              [
                { value: "CANDIDATE", label: "Соискатель" },
                { value: "RECRUITER", label: "Рекрутер" },
                { value: "COMPANY_ADMIN", label: "Компания" },
              ] as const
            ).map((opt) => (
              <button
                key={opt.value}
                type="button"
                onClick={() => form.setValue("role", opt.value)}
                className={cn(
                  "rounded-lg py-2 text-xs font-semibold transition",
                  selectedRole === opt.value
                    ? "bg-white dark:bg-slate-900 text-brand-600 shadow-sm"
                    : "text-slate-600 dark:text-slate-300"
                )}
              >
                {opt.label}
              </button>
            ))}
          </div>

          <form onSubmit={onSubmit} className="mt-5 space-y-3.5">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                  Фамилия *
                </label>
                <input
                  {...form.register("familyName")}
                  placeholder="Соколов"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3.5 py-2 text-sm"
                />
                {form.formState.errors.familyName && (
                  <p className="mt-1 text-xs text-rose-600">
                    {form.formState.errors.familyName.message}
                  </p>
                )}
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                  Имя *
                </label>
                <input
                  {...form.register("givenName")}
                  placeholder="Дмитрий"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3.5 py-2 text-sm"
                />
                {form.formState.errors.givenName && (
                  <p className="mt-1 text-xs text-rose-600">
                    {form.formState.errors.givenName.message}
                  </p>
                )}
              </div>
            </div>

            {selectedRole !== "CANDIDATE" && (
              <div>
                <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                  Наименование организации
                </label>
                <input
                  {...form.register("companyName")}
                  placeholder="ООО «Карерия Технологии»"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3.5 py-2 text-sm"
                />
              </div>
            )}

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                  Электронная почта *
                </label>
                <input
                  type="email"
                  {...form.register("email")}
                  placeholder="user@careeria.ru"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3.5 py-2 text-sm"
                />
                {form.formState.errors.email && (
                  <p className="mt-1 text-xs text-rose-600">
                    {form.formState.errors.email.message}
                  </p>
                )}
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                  Телефон (E.164)
                </label>
                <input
                  {...form.register("phoneNumber")}
                  placeholder="+79991234567"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3.5 py-2 text-sm"
                />
                {form.formState.errors.phoneNumber && (
                  <p className="mt-1 text-xs text-rose-600">
                    {form.formState.errors.phoneNumber.message}
                  </p>
                )}
              </div>
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                Пароль (минимум 8 символов, Argon2id) *
              </label>
              <input
                type="password"
                {...form.register("password")}
                placeholder="••••••••••••"
                className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3.5 py-2 text-sm"
              />
              {form.formState.errors.password && (
                <p className="mt-1 text-xs text-rose-600">
                  {form.formState.errors.password.message}
                </p>
              )}
            </div>

            {errorMsg && (
              <div className="rounded-xl bg-rose-50 border border-rose-200 px-3.5 py-2 text-xs text-rose-700">
                {errorMsg}
              </div>
            )}

            <div className="flex items-start gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3 text-[11px] text-slate-500">
              <ShieldCheck className="h-4 w-4 shrink-0 text-emerald-600 mt-0.5" />
              <span>
                Обработка персональных данных осуществляется в соответствии с Федеральным законом № 152-ФЗ «О персональных данных».
              </span>
            </div>

            <button
              type="submit"
              disabled={form.formState.isSubmitting}
              className="flex w-full items-center justify-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 py-2.5 text-sm font-semibold text-white shadow-sm transition"
            >
              Создать учётную запись
              <ArrowRight className="h-4 w-4" />
            </button>
          </form>

          <p className="mt-4 text-center text-xs text-slate-500">
            Уже зарегистрированы?{" "}
            <Link
              href="/login"
              className="font-semibold text-brand-600 hover:underline"
            >
              Войти в личный кабинет
            </Link>
          </p>
        </div>
      </main>
    </div>
  );
}
