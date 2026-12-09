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
  ShieldCheck,
  User,
  X,
} from "lucide-react";
import { loginFormSchema, type LoginFormValues } from "@/domain/schemas";
import type { SessionUser, UserRole } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, getRoleDefaultPath } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

const DEMO_PERSONAS: {
  role: UserRole;
  name: string;
  badge: string;
  email: string;
}[] = [
  {
    role: "CANDIDATE",
    name: "Дмитрий Соколов",
    badge: "Соискатель",
    email: "dmitry.sokolov@mail.ru",
  },
  {
    role: "RECRUITER",
    name: "Елена Романова",
    badge: "Рекрутер",
    email: "e.romanova@careeria.ru",
  },
  {
    role: "HIRING_MANAGER",
    name: "Алексей Волков",
    badge: "Руководитель",
    email: "a.volkov@careeria.ru",
  },
  {
    role: "COMPANY_ADMIN",
    name: "Виктор Орлов",
    badge: "Админ компании",
    email: "v.orlov@careeria.ru",
  },
];

export function AuthModalCard({
  standalone = false,
}: {
  standalone?: boolean;
}) {
  const {
    authDefaultSide,
    closeAuthModal,
    pendingRedirectUrl,
    notify,
    t,
  } = useAppUi();
  const router = useRouter();
  const qc = useQueryClient();
  const [showPassword, setShowPassword] = useState(false);
  const [serverError, setServerError] = useState<string | null>(null);
  const [ssoLoading, setSsoLoading] = useState(false);

  const form = useForm<LoginFormValues>({
    resolver: zodResolver(loginFormSchema),
    defaultValues: {
      portalSide: authDefaultSide,
      identifier:
        authDefaultSide === "EMPLOYER"
          ? "e.romanova@careeria.ru"
          : "dmitry.sokolov@mail.ru",
      password: "Password2026!",
      rememberMe: true,
    },
  });

  const portalSide = form.watch("portalSide");

  useEffect(() => {
    form.setValue("portalSide", authDefaultSide);
    form.setValue(
      "identifier",
      authDefaultSide === "EMPLOYER"
        ? "e.romanova@careeria.ru"
        : "dmitry.sokolov@mail.ru"
    );
  }, [authDefaultSide, form]);

  const handleSuccess = async (user: SessionUser) => {
    await qc.invalidateQueries({ queryKey: ["bff"] });
    notify(`Добро пожаловать, ${user.givenName}! Сессия BFF защищена.`, "success");
    const target = pendingRedirectUrl || getRoleDefaultPath(user.role);
    closeAuthModal();
    router.push(target);
  };

  const onSubmit = form.handleSubmit(async (values) => {
    setServerError(null);
    try {
      const res = await bffFetch<{ user: SessionUser }>("/api/bff/auth/login", {
        method: "POST",
        json: values,
      });
      await handleSuccess(res.user);
    } catch (err) {
      setServerError(
        err instanceof Error ? err.message : "Ошибка аутентификации"
      );
    }
  });

  const handleQuickPersona = async (role: UserRole) => {
    setServerError(null);
    try {
      const res = await bffFetch<{ user: SessionUser }>(
        "/api/bff/auth/persona",
        {
          method: "POST",
          json: { role },
        }
      );
      await handleSuccess(res.user);
    } catch (err) {
      setServerError(err instanceof Error ? err.message : "Ошибка входа");
    }
  };

  const handleCorporateSso = async () => {
    setSsoLoading(true);
    setServerError(null);
    try {
      const res = await bffFetch<{ user: SessionUser }>("/api/bff/auth/sso", {
        method: "POST",
        json: { portalSide },
      });
      await handleSuccess(res.user);
    } catch (err) {
      setServerError(err instanceof Error ? err.message : "Ошибка SSO входа");
    } finally {
      setSsoLoading(false);
    }
  };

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
          "Sign in to search jobs, manage resumes, and orchestrate hiring"
        )}
      </p>

      {/* Role Switcher: Соискатель / Работодатель (Fig 4.14) */}
      <div className="mt-5 grid grid-cols-2 rounded-xl bg-slate-100 dark:bg-slate-800 p-1">
        <button
          type="button"
          onClick={() => {
            form.setValue("portalSide", "CANDIDATE");
            form.setValue("identifier", "dmitry.sokolov@mail.ru");
          }}
          className={cn(
            "flex items-center justify-center gap-2 rounded-lg py-2 text-sm font-medium transition",
            portalSide === "CANDIDATE"
              ? "bg-white dark:bg-slate-900 text-brand-600 shadow-sm"
              : "text-slate-600 dark:text-slate-300 hover:text-slate-900"
          )}
        >
          <User className="h-4 w-4" />
          {t("Соискатель", "Candidate")}
        </button>
        <button
          type="button"
          onClick={() => {
            form.setValue("portalSide", "EMPLOYER");
            form.setValue("identifier", "e.romanova@careeria.ru");
          }}
          className={cn(
            "flex items-center justify-center gap-2 rounded-lg py-2 text-sm font-medium transition",
            portalSide === "EMPLOYER"
              ? "bg-white dark:bg-slate-900 text-brand-600 shadow-sm"
              : "text-slate-600 dark:text-slate-300 hover:text-slate-900"
          )}
        >
          <Building2 className="h-4 w-4" />
          {t("Работодатель", "Employer")}
        </button>
      </div>

      <form onSubmit={onSubmit} className="mt-5 space-y-4">
        <div>
          <label className="block text-xs font-semibold text-slate-700 dark:text-slate-300">
            {t("Электронная почта или телефон", "Email or E.164 phone")}
          </label>
          <div className="relative mt-1.5">
            <Mail className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              autoComplete="username"
              {...form.register("identifier")}
              placeholder="dmitry.sokolov@mail.ru"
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
            <button
              type="button"
              onClick={() =>
                notify(
                  "Код восстановления OTP будет отправлен на подтверждённый контакт (Identity Service)",
                  "info"
                )
              }
              className="text-xs font-medium text-brand-600 hover:underline"
            >
              {t("Забыли пароль?", "Forgot password?")}
            </button>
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

      <div className="my-4 flex items-center gap-3">
        <div className="h-px flex-1 bg-slate-200 dark:bg-slate-800" />
        <span className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">
          {t("или войти через сервис", "or continue with")}
        </span>
        <div className="h-px flex-1 bg-slate-200 dark:bg-slate-800" />
      </div>

      <button
        type="button"
        onClick={handleCorporateSso}
        disabled={ssoLoading}
        className="flex w-full items-center justify-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/70 hover:bg-slate-100 dark:hover:bg-slate-800 py-2.5 text-xs font-semibold text-slate-700 dark:text-slate-200 transition"
      >
        <Building2 className="h-4 w-4 text-brand-600" />
        {ssoLoading
          ? "Подключение к Keycloak OIDC..."
          : t(
              "Войти через корпоративный аккаунт (SSO)",
              "Corporate Single Sign-On (Keycloak OIDC)"
            )}
      </button>

      {/* Instant 4-role switch for project walkthrough */}
      <div className="mt-4 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-950/60 p-3">
        <div className="flex items-center gap-1.5 text-[11px] font-semibold text-slate-500 dark:text-slate-400 mb-2">
          <ShieldCheck className="h-3.5 w-3.5 text-brand-600" />
          Быстрый вход под ролями проекта (4 АРМ):
        </div>
        <div className="grid grid-cols-2 gap-1.5">
          {DEMO_PERSONAS.map((p) => (
            <button
              key={p.role}
              type="button"
              onClick={() => handleQuickPersona(p.role)}
              className="rounded-lg border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-2.5 py-1.5 text-left hover:border-brand-400 hover:bg-brand-50/50 dark:hover:bg-slate-800 transition"
            >
              <div className="text-xs font-semibold text-slate-800 dark:text-slate-100 truncate">
                {p.name}
              </div>
              <div className="text-[10px] font-medium text-brand-600 dark:text-brand-400">
                {p.badge}
              </div>
            </button>
          ))}
        </div>
      </div>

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
