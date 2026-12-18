"use client";
import { useState } from "react";
import Link from "next/link";
import { ArrowUpRight, Pause, Play } from "lucide-react";
import { PublicHeader } from "@/components/public-header";
import { Button } from "@/components/ui/button";
import { Story } from "./story";
import { Particles } from "./particles";
const stages = [
  [
    "Поиск",
    "Соберите свой список",
    "Укажите опыт и желаемую зарплату. Сохраните интересные вакансии, чтобы вернуться к ним после сравнения условий.",
    "Выберите грейд, укажите зарплату и покажите будущую команду на собственной HTML-странице вакансии.",
  ],
  [
    "Знакомство",
    "Сверьте ожидания",
    "Выберите резюме для отклика. Обсудите задачи и время встречи в переписке с рекрутером.",
    "Рассмотрите отклики вместе с руководителем. История общения и этапы отбора доступны по каждому кандидату.",
  ],
  [
    "Собеседование",
    "Решайте вместе",
    "Подключитесь к видеовстрече в браузере. В общей комнате можно писать код вдвоём и проверять решение на тестах.",
    "Наблюдайте за ходом решения в общем редакторе. Для заданий доступны Go, Python и JavaScript.",
  ],
  [
    "Оффер",
    "Вернитесь к договорённостям",
    "Проверьте условия предложения в личном кабинете и сообщите работодателю о своём решении.",
    "Подготовьте предложение по итогам отбора и отслеживайте ответ кандидата в карточке отклика.",
  ],
];
export default function About() {
  const [step, setStep] = useState(0),
    [paused, pause] = useState(false);
  return (
    <>
      <PublicHeader />
      <main>
        <section className="overflow-hidden bg-[#091932] text-white">
          <div className="relative mx-auto grid max-w-7xl items-center px-6 pb-6 pt-12 md:grid-cols-2 md:py-10 lg:px-12">
            <div className="relative z-10">
              <p className="mb-7 flex items-center gap-3 text-sm text-blue-200">
                <span className="h-px w-9 bg-blue-300" />О платформе Careeria
              </p>
              <h1 className="text-[clamp(2.6rem,6.1vw,5.6rem)] font-semibold leading-[1.02] tracking-[-.055em]">
                От знакомства
                <br />
                до оффера
              </h1>
              <p className="my-7 max-w-md text-lg leading-7 text-blue-100">
                Найдите работу или соберите команду в Careeria. Обсуждайте
                вакансии, встречайтесь по видео и решайте задачи в общем
                редакторе.
              </p>
              <div className="flex flex-wrap items-center gap-3">
                <Button
                  size="lg"
                  asChild
                  className="bg-white text-[#091932] hover:bg-blue-100"
                >
                  <Link href="/">
                    Найти работу <ArrowUpRight />
                  </Link>
                </Button>
                <Link
                  className="px-3 py-2 text-sm font-medium underline-offset-4 hover:underline"
                  href="#company"
                >
                  Работодателям
                </Link>
              </div>
            </div>
            <div className="relative mx-auto w-full max-w-[570px]">
              <Particles step={step} paused={paused} />
              <Button
                size="icon"
                variant="ghost"
                className="absolute bottom-1 right-1 rounded-full border border-white/30 motion-reduce:hidden"
                aria-label={
                  paused ? "Продолжить анимацию" : "Приостановить анимацию"
                }
                onClick={() => pause(!paused)}
              >
                {paused ? <Play /> : <Pause />}
              </Button>
            </div>
          </div>
        </section>
        <section className="mx-auto max-w-7xl px-6 py-10 lg:px-12 lg:py-16">
          <h2 className="mb-7 text-3xl font-semibold tracking-tight">
            Как проходит найм
          </h2>
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            {stages.map(([title], i) => (
              <button
                key={title}
                aria-pressed={i === step}
                className={
                  "flex flex-wrap items-center gap-2 border-t-2 py-4 text-left text-sm font-medium transition-colors lg:text-lg " +
                  (step === i
                    ? "border-brand-600 text-brand-600 dark:text-brand-300"
                    : "border-border text-muted-foreground hover:border-blue-400")
                }
                onClick={() => setStep(i)}
              >
                <span className="font-mono text-xs">0{i + 1}</span>
                {title}
              </button>
            ))}
          </div>
          <div aria-live="polite">
            <div
              key={step}
              className="mt-8 grid gap-8 pb-12 md:grid-cols-3 motion-safe:animate-in motion-safe:fade-in motion-safe:slide-in-from-bottom-2"
            >
              <h3 className="text-3xl font-semibold tracking-tight">
                {stages[step][1]}
              </h3>
              {["Соискателю", "Работодателю"].map((role, i) => (
                <div key={role}>
                  <h4 className="mb-2 font-semibold">{role}</h4>
                  <p className="leading-7 text-muted-foreground">
                    {stages[step][i + 2]}
                  </p>
                </div>
              ))}
            </div>
          </div>
        </section>
        <Story />
      </main>
    </>
  );
}
