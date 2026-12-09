"use client";

import React from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Briefcase,
  Moon,
  Sun,
  UserCircle2,
  ChevronRight,
} from "lucide-react";
import { cn, getRoleDefaultPath, ROLE_LABELS } from "@/lib/utils";
import {
  useAppUi,
  usePersonaSwitch,
  useSessionQuery,
} from "@/components/providers";
import type { UserRole } from "@/domain/types";

export function PublicHeader() {
  const pathname = usePathname();
  const { theme, toggleTheme, lang, toggleLang, t, openAuthModal } = useAppUi();
  const { data: session } = useSessionQuery();
  const personaSwitch = usePersonaSwitch();

  const navItems = [
    { href: "/", label: t("Каталог вакансий", "Vacancies") },
    { href: "/companies", label: t("Компании", "Companies") },
    { href: "/about", label: t("О платформе", "Platform") },
    { href: "/help", label: t("Помощь", "Help") },
  ];

  return (
    <header className="sticky top-0 z-40 border-b border-slate-200/80 dark:border-slate-800 bg-white/95 dark:bg-slate-900/95 backdrop-blur">
      <div className="mx-auto flex h-16 max-w-7xl items-center justify-between gap-4 px-4 sm:px-6">
        <div className="flex items-center gap-8">
          <Link href="/" className="flex items-center gap-3 group">
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-brand-600 text-white shadow-sm group-hover:bg-brand-700 transition">
              <Briefcase className="h-5 w-5" />
            </div>
            <div>
              <div className="text-base font-bold leading-tight text-slate-900 dark:text-white">
                Careeria
              </div>
              <div className="text-[11px] text-slate-500 dark:text-slate-400 leading-tight">
                {t("Платформа подбора персонала", "Full-Cycle Recruitment")}
              </div>
            </div>
          </Link>

          <nav className="hidden md:flex items-center gap-6">
            {navItems.map((item) => {
              const active =
                item.href === "/"
                  ? pathname === "/" || pathname.startsWith("/vacancies")
                  : pathname.startsWith(item.href);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={cn(
                    "text-sm font-medium transition",
                    active
                      ? "text-brand-600 dark:text-brand-400 font-semibold"
                      : "text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white"
                  )}
                >
                  {item.label}
                </Link>
              );
            })}
          </nav>
        </div>

        <div className="flex items-center gap-2.5">
          {/* Quick Role Switcher dropdown for effortless inspection of all 4 role workspaces */}
          <select
            aria-label="Переключатель ролевой витрины"
            value={session?.user?.role || "GUEST"}
            onChange={(e) =>
              personaSwitch.mutate(e.target.value as UserRole | "GUEST")
            }
            className="hidden lg:block rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2.5 py-1.5 text-xs font-medium text-slate-700 dark:text-slate-200 focus:border-brand-600 focus:outline-none"
          >
            <option value="GUEST">Витрина: Гость (До входа)</option>
            <option value="CANDIDATE">АРМ: Соискатель (Д. Соколов)</option>
            <option value="RECRUITER">АРМ: Рекрутер (Е. Романова)</option>
            <option value="HIRING_MANAGER">АРМ: Руководитель (А. Волков)</option>
            <option value="COMPANY_ADMIN">АРМ: Админ (В. Орлов)</option>
          </select>

          <button
            type="button"
            onClick={toggleTheme}
            aria-label="Переключить тему оформления"
            className="rounded-lg p-2 text-slate-500 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800 transition"
          >
            {theme === "dark" ? (
              <Sun className="h-4 w-4 text-amber-400" />
            ) : (
              <Moon className="h-4 w-4" />
            )}
          </button>

          <button
            type="button"
            onClick={toggleLang}
            className="rounded-lg border border-slate-200 dark:border-slate-700 px-2.5 py-1 text-xs font-semibold uppercase text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            {lang}
          </button>

          <div className="hidden sm:block h-5 w-px bg-slate-200 dark:bg-slate-800 mx-0.5" />

          {session?.authenticated && session.user ? (
            <Link
              href={getRoleDefaultPath(session.user.role)}
              className="flex items-center gap-2.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-3.5 py-2 text-xs font-semibold text-white shadow-sm transition"
            >
              <span className="flex h-6 w-6 items-center justify-center rounded-full bg-white/20 text-[11px] font-bold">
                {session.user.initials}
              </span>
              <span className="hidden sm:inline">
                {ROLE_LABELS[session.user.role]}
              </span>
              <ChevronRight className="h-3.5 w-3.5" />
            </Link>
          ) : (
            <div className="flex items-center gap-2">
              <Link
                href="/register"
                className="hidden sm:inline-flex items-center rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2 text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition"
              >
                {t("Регистрация", "Register")}
              </Link>
              <button
                type="button"
                onClick={() => openAuthModal("CANDIDATE")}
                className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2 text-xs font-semibold text-white shadow-sm transition"
              >
                {t("Войти", "Sign in")}
              </button>
              <button
                type="button"
                onClick={() => openAuthModal("CANDIDATE")}
                aria-label="Профиль пользователя"
                className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-600 text-white"
              >
                <UserCircle2 className="h-4 w-4" />
              </button>
            </div>
          )}
        </div>
      </div>
    </header>
  );
}
