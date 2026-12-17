"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import {
  ArrowRight,
  Building2,
  Eye,
  EyeOff,
  Lock,
  Mail,
  User,
  X,
} from "lucide-react";
import { loginFormSchema, type LoginFormValues } from "@/domain/schemas";
import type { SessionUser } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, getRoleDefaultPath } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

import { VerifyEmail } from "./verify-email";
export function AuthModalCard({
  standalone = false,
}: {
  standalone?: boolean;
}) {
  const { authDefaultSide, closeAuthModal, pendingRedirectUrl, notify, t } =
    useAppUi();
  const router = useRouter();
  const qc = useQueryClient();
  const [showPassword, setShowPassword] = useState(false);
  const [serverError, setServerError] = useState<string | null>(null);
  const [verify, setVerify] = useState(false);

  const form = useForm<LoginFormValues>({
    resolver: zodResolver(loginFormSchema),
    defaultValues: {
      portalSide: authDefaultSide,
      identifier: "",
      password: "",
      rememberMe: true,
    },
  });

  const portalSide = form.watch("portalSide");

  useEffect(() => {
    form.setValue("portalSide", authDefaultSide);
  }, [authDefaultSide, form]);

  const handleSuccess = async (user: SessionUser) => {
    qc.clear();
    notify(`Добро пожаловать, ${user.givenName}!`, "success");
    const target = pendingRedirectUrl || getRoleDefaultPath(user.role);
    closeAuthModal();
    router.push(target);
  };

  const onSubmit = form.handleSubmit(async (values) => {
    setServerError(null);
    try {
      const res = await bffFetch<{ user: SessionUser; verification?: boolean }>(
        "/api/bff/auth/login",
        {
          method: "POST",
          json: values,
        },
      );
      if (res.verification) setVerify(true);
      else await handleSuccess(res.user);
    } catch (err) {
      setServerError(
        err instanceof Error ? err.message : "Ошибка аутентификации",
      );
    }
  });

  if (verify)
    return (
      <VerifyEmail
        email={form.getValues("identifier")}
        onSuccess={handleSuccess}
      />
    );
  return (
    <div className="relative w-full max-w-[440px] rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-7 shadow-elevated">
      {!standalone && (
        <button
          type="button"
          onClick={closeAuthModal}
          aria-label="Закрыть окно входа"
          className="absolute right-4 top-4 rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800"
        >
          <X className="h-5 w-5" />
        </button>
      )}

      <h2 className="text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
        {t("Вход в личный кабинет", "Sign in to Careeria")}
      </h2>
      <p className="mt-1.5 text-sm text-slate-500 dark:text-slate-400">
        {t(
          "Войдите в систему для поиска вакансий, управления резюме и наймом",
          "Sign in to search jobs, manage resumes, and orchestrate hiring",
        )}
      </p>

      {/* Role Switcher: Соискатель / Работодатель (Fig 4.14) */}
      <div className="mt-5 grid grid-cols-2 rounded-xl bg-slate-100 dark:bg-slate-800 p-1">
        <button
          type="button"
          onClick={() => {
            form.setValue("portalSide", "CANDIDATE");
          }}
          className={cn(
            "flex items-center justify-center gap-2 rounded-lg py-2 text-sm font-medium transition",
            portalSide === "CANDIDATE"
              ? "bg-white dark:bg-slate-900 text-brand-600 shadow-sm"
              : "text-slate-600 dark:text-slate-300 hover:text-slate-900",
          )}
        >
          <User className="h-4 w-4" />
          {t("Соискатель", "Candidate")}
        </button>
        <button
          type="button"
          onClick={() => {
            form.setValue("portalSide", "EMPLOYER");
          }}
          className={cn(
            "flex items-center justify-center gap-2 rounded-lg py-2 text-sm font-medium transition",
            portalSide === "EMPLOYER"
              ? "bg-white dark:bg-slate-900 text-brand-600 shadow-sm"
              : "text-slate-600 dark:text-slate-300 hover:text-slate-900",
          )}
        >
          <Building2 className="h-4 w-4" />
          {t("Работодатель", "Employer")}
        </button>
      </div>

      <form onSubmit={onSubmit} className="mt-5 space-y-4">
        <div>
          <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300">
            {t("Электронная почта", "Email")}
          </label>
          <div className="relative mt-1.5">
            <Mail className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              autoComplete="username"
              {...form.register("identifier")}
              placeholder="name@example.com"
              className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 py-2.5 pl-10 pr-3.5 text-sm text-slate-900 dark:text-slate-100 focus:border-brand-600 focus:outline-none focus:ring-2 focus:ring-brand-500/20"
            />
          </div>
          {form.formState.errors.identifier && (
            <p className="mt-1 text-xs text-rose-600">
              {form.formState.errors.identifier.message}
            </p>
          )}
        </div>

        <div>
          <div className="flex items-center justify-between">
            <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300">
              {t("Пароль", "Password")}
            </label>
          </div>
          <div className="relative mt-1.5">
            <Lock className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input
              type={showPassword ? "text" : "password"}
              autoComplete="current-password"
              {...form.register("password")}
              className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 py-2.5 pl-10 pr-10 text-sm text-slate-900 dark:text-slate-100 focus:border-brand-600 focus:outline-none focus:ring-2 focus:ring-brand-500/20"
            />
            <button
              type="button"
              onClick={() => setShowPassword((p) => !p)}
              className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600"
            >
              {showPassword ? (
                <EyeOff className="h-4 w-4" />
              ) : (
                <Eye className="h-4 w-4" />
              )}
            </button>
          </div>
          {form.formState.errors.password && (
            <p className="mt-1 text-xs text-rose-600">
              {form.formState.errors.password.message}
            </p>
          )}
        </div>

        <label className="flex items-center gap-2.5 text-sm text-slate-600 dark:text-slate-300 cursor-pointer select-none">
          <input
            type="checkbox"
            {...form.register("rememberMe")}
            className="h-4 w-4 rounded border-slate-300 text-brand-600 focus:ring-brand-500"
          />
          {t("Запомнить меня", "Remember me")}
        </label>

        {serverError && (
          <div className="rounded-xl bg-rose-50 dark:bg-rose-950/50 border border-rose-200 dark:border-rose-800 px-3.5 py-2.5 text-xs text-rose-700 dark:text-rose-300">
            {serverError}
          </div>
        )}

        <button
          type="submit"
          disabled={form.formState.isSubmitting}
          className="flex w-full items-center justify-center gap-2 rounded-xl bg-brand-600 hover:bg-brand-700 disabled:opacity-60 py-2.5 text-sm font-semibold text-white shadow-sm transition"
        >
          {form.formState.isSubmitting
            ? "Проверка учётных данных..."
            : t("Войти в систему", "Sign in")}
          <ArrowRight className="h-4 w-4" />
        </button>
      </form>

      <p className="mt-4 text-center text-xs text-slate-500 dark:text-slate-400">
        {t("Нет учетной записи?", "Don't have an account?")}{" "}
        <Link
          href="/register"
          onClick={closeAuthModal}
          className="font-semibold text-brand-600 hover:underline"
        >
          {t("Зарегистрироваться", "Create account")}
        </Link>
      </p>
    </div>
  );
}

export function AuthModal() {
  const { authModalOpen, closeAuthModal } = useAppUi();
  if (!authModalOpen) return null;

  return (
    <div
      role="dialog"
      aria-modal="true"
      className="fixed inset-0 z-[80] flex items-center justify-center bg-slate-900/45 backdrop-blur-sm p-4"
      onClick={(e) => {
        if (e.target === e.currentTarget) closeAuthModal();
      }}
    >
      <AuthModalCard />
    </div>
  );
}
