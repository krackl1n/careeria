"use client";

import React from "react";
import {
  Code2,
  Lock,
  MessageSquare,
  Sparkles,
  Video,
} from "lucide-react";
import { PublicHeader } from "@/components/public-header";
import { usePersonaSwitch } from "@/components/providers";

export default function AboutPlatformPage() {
  const personaSwitch = usePersonaSwitch();

  return (
    <div className="min-h-screen bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="mx-auto max-w-6xl px-4 py-10 sm:px-6 space-y-10">
        <section className="rounded-3xl bg-gradient-to-br from-sidebar to-brand-900 p-8 sm:p-10 text-white shadow-elevated">
          <span className="inline-flex items-center gap-1.5 rounded-full bg-white/10 px-3 py-1 text-xs font-semibold text-brand-200">
            <Sparkles className="h-3.5 w-3.5" />
            АИС «Careeria» • Платформа рекрутинга полного цикла
          </span>
          <h1 className="mt-4 text-3xl sm:text-4xl font-extrabold tracking-tight max-w-3xl">
            Единый цифровой контур найма: от публикации вакансии до Live Coding и приёма в 1С:ЗУП
          </h1>
          <p className="mt-3 max-w-2xl text-sm sm:text-base text-slate-300 leading-relaxed">
            Платформа устраняет фрагментацию разрозненных таблиц, сторонних мессенджеров и внешних сервисов видеозвонков, объединяя четыре специализированных автоматизированных рабочих места (АРМ) в одном защищённом веб-приложении Next.js с серверным BFF.
          </p>

          <div className="mt-7 grid grid-cols-2 gap-4 sm:grid-cols-4">
            {[
              { value: "26 дней", label: "Целевой срок закрытия вакансии (вместо 39 дней)" },
              { value: "≤ 24 ч", label: "Первый ответ соискателю по SLA" },
              { value: "100%", label: "Неизменяемый аудит всех переходов FSM" },
              { value: "152-ФЗ", label: "Приватность контактов и OpenFGA ReBAC" },
            ].map((kpi) => (
              <div
                key={kpi.label}
                className="rounded-2xl bg-white/10 backdrop-blur-sm p-4 border border-white/10"
              >
                <div className="text-2xl font-extrabold text-white">
                  {kpi.value}
                </div>
                <div className="mt-1 text-xs text-slate-300">{kpi.label}</div>
              </div>
            ))}
          </div>
        </section>

        <section>
          <h2 className="text-xl font-bold text-slate-900 dark:text-white mb-4">
            Откройте любое из 4 ролевых рабочих мест (АРМ) в один клик
          </h2>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {[
              {
                role: "CANDIDATE" as const,
                title: "Кабинет соискателя",
                person: "Дмитрий Соколов",
                desc: "Профиль, версии резюме PDF/DOCX, защита контактов 152-ФЗ, шкала отклика, чат и принятие оффера.",
              },
              {
                role: "RECRUITER" as const,
                title: "АРМ Рекрутера",
                person: "Елена Романова",
                desc: "Конструктор вакансий с проверкой готовности 4/4, интерактивная Kanban-воронка FSM и база талантов.",
              },
              {
                role: "HIRING_MANAGER" as const,
                title: "Кабинет руководителя",
                person: "Алексей Волков",
                desc: "Согласование анкет, чек-листы оценки и встроенная комната WebRTC видеосвязи + Live Coding IDE.",
              },
              {
                role: "COMPANY_ADMIN" as const,
                title: "Панель администратора",
                person: "Виктор Орлов",
                desc: "Матрица ролей сотрудников OpenFGA, двусторонняя синхронизация с 1С:ЗУП КОРП и журнал аудита.",
              },
            ].map((card) => (
              <button
                key={card.role}
                type="button"
                onClick={() => personaSwitch.mutate(card.role)}
                className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 text-left shadow-card hover:border-brand-500 transition flex flex-col justify-between"
              >
                <div>
                  <div className="text-xs font-bold uppercase tracking-wider text-brand-600">
                    {card.person}
                  </div>
                  <h3 className="mt-1 text-base font-bold text-slate-900 dark:text-white">
                    {card.title}
                  </h3>
                  <p className="mt-2 text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
                    {card.desc}
                  </p>
                </div>
                <span className="mt-4 inline-block text-xs font-semibold text-brand-600">
                  Перейти в АРМ →
                </span>
              </button>
            ))}
          </div>
        </section>

        <section className="grid grid-cols-1 gap-4 md:grid-cols-4">
          {[
            {
              icon: Video,
              title: "LiveKit WebRTC",
              text: "Видеовстречи и демонстрация экрана прямо в браузере без установки сторонних программ.",
            },
            {
              icon: Code2,
              title: "Live Coding & Runner",
              text: "Совместный редактор кода и автопроверка на тестовых сценариях в изолированной песочнице.",
            },
            {
              icon: MessageSquare,
              title: "Centrifugo WebSocket",
              text: "Контекстные чаты реального времени по каждому отклику с виджетами слотов интервью.",
            },
            {
              icon: Lock,
              title: "Next.js Server BFF",
              text: "HttpOnly сессии, защита от CSRF, OAuth 2.0 / PKCE S256 и ReBAC авторизация OpenFGA.",
            },
          ].map((f) => {
            const Icon = f.icon;
            return (
              <div
                key={f.title}
                className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card"
              >
                <Icon className="h-6 w-6 text-brand-600" />
                <h3 className="mt-3 text-sm font-bold text-slate-900 dark:text-white">
                  {f.title}
                </h3>
                <p className="mt-1.5 text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
                  {f.text}
                </p>
              </div>
            );
          })}
        </section>
      </main>
    </div>
  );
}
