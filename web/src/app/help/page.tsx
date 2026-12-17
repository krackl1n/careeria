"use client";

import React from "react";
import { HelpCircle, ShieldCheck, Video, FileCheck2 } from "lucide-react";
import { PublicHeader } from "@/components/public-header";

const FAQ_ITEMS = [
  {
    icon: ShieldCheck,
    question: "Кто видит мой номер телефона и email в базе резюме?",
    answer:
      "По умолчанию включён режим «Скрывать телефон и почту от сторонних компаний до моего личного отклика» (152-ФЗ). Рекрутеры видят только профессиональный опыт и навыки, а прямые контакты раскрываются автоматически только после вашего отклика или согласия на инвайт.",
  },
  {
    icon: Video,
    question: "Нужно ли устанавливать программы для прохождения видеособеседования и Live Coding?",
    answer:
      "Нет. Встроенная комната собеседования Careeria работает в любом современном браузере по протоколу WebRTC (LiveKit) и объединяет видеосвязь, совместный редактор кода с автопроверкой тестов и чат встречи в одном окне.",
  },
  {
    icon: FileCheck2,
    question: "Можно ли загрузить несколько разных версий резюме?",
    answer:
      "Да, в разделе «Мой профиль и резюме» поддерживается загрузка нескольких файлов в форматах PDF и DOCX до 50 МБ, выбор основного резюме по умолчанию и выбор конкретной версии при отклике на вакансию.",
  },
  {
    icon: HelpCircle,
    question: "Как работает синхронизация принятых кандидатов с 1С:ЗУП?",
    answer:
      "После нажатия соискателем кнопки «Принять предложение о работе» сервис найма и Integration Service формируют подписанный HMAC-SHA256 вебхук Standard Webhooks для создания проекта приказа в 1С:Зарплата и управление персоналом и принимают обратное подтверждение приёма в штат.",
  },
];

export default function HelpPage() {
  return (
    <div className="min-h-screen bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="mx-auto max-w-4xl px-4 py-10 sm:px-6">
        <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
          Справочный центр Careeria
        </h1>
        <p className="mt-1.5 text-sm text-slate-600 dark:text-slate-400">
          Ответы на ключевые вопросы соискателей, рекрутеров, нанимающих руководителей и администраторов организаций.
        </p>

        <div className="mt-6 space-y-4">
          {FAQ_ITEMS.map((item) => {
            const Icon = item.icon;
            return (
              <div
                key={item.question}
                className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card"
              >
                <div className="flex items-start gap-3.5">
                  <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-brand-50 dark:bg-brand-950 text-brand-600">
                    <Icon className="h-4 w-4" />
                  </div>
                  <div>
                    <h2 className="text-base font-bold text-slate-900 dark:text-white">
                      {item.question}
                    </h2>
                    <p className="mt-2 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
                      {item.answer}
                    </p>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </main>
    </div>
  );
}
