"use client";

import React from "react";
import { ShieldCheck, KeyRound, BellRing } from "lucide-react";
import { useAppUi, useSessionQuery } from "@/components/providers";

export default function CandidateSettingsPage() {
  const { data: session } = useSessionQuery();
  const { theme, toggleTheme, lang, toggleLang, notify } = useAppUi();

  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
        Настройки безопасности и уведомлений
      </h1>

      <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4">
        <div className="flex items-center gap-2.5 text-sm font-bold">
          <ShieldCheck className="h-4 w-4 text-emerald-600" />
          Активная BFF-сессия и контур безопасности
        </div>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 text-xs">
          <div className="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5">
            <div className="text-slate-400">Пользователь</div>
            <div className="mt-0.5 font-bold">
              {session?.user?.displayName || "Соколов Дмитрий Андреевич"}
            </div>
          </div>
          <div className="rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3.5">
            <div className="text-slate-400">Хранение токенов</div>
            <div className="mt-0.5 font-bold text-emerald-700 dark:text-emerald-400">
              HttpOnly + SameSite=Lax Cookie (CSRF активен)
            </div>
          </div>
        </div>
      </div>

      <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4">
        <div className="flex items-center gap-2.5 text-sm font-bold">
          <BellRing className="h-4 w-4 text-brand-600" />
          Интерфейс и каналы оповещений (Notification Service)
        </div>
        <div className="flex flex-wrap gap-3">
          <button
            type="button"
            onClick={toggleTheme}
            className="rounded-xl border border-slate-200 dark:border-slate-700 px-4 py-2 text-xs font-semibold"
          >
            Тема оформления: {theme === "dark" ? "Тёмная" : "Светлая"}
          </button>
          <button
            type="button"
            onClick={toggleLang}
            className="rounded-xl border border-slate-200 dark:border-slate-700 px-4 py-2 text-xs font-semibold"
          >
            Язык интерфейса: {lang.toUpperCase()}
          </button>
          <button
            type="button"
            onClick={() =>
              notify("Настройки доставки Email / Push / SMS сохранены", "success")
            }
            className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 px-4 py-2 text-xs font-semibold text-white"
          >
            <KeyRound className="h-3.5 w-3.5" />
            Проверить каналы уведомлений
          </button>
        </div>
      </div>
    </div>
  );
}
