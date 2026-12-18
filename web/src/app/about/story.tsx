"use client";
import { useState } from "react";
import Link from "next/link";
import {
  ArrowUpRight,
  ArrowRight,
  ArrowLeft,
  Bookmark,
  Check,
  Clock3,
  Plus,
  FileText,
  MapPin,
  ShieldCheck,
  MessagesSquare,
  UsersRound,
  Video,
  SlidersHorizontal,
} from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { bffFetch } from "@/lib/bff-client";
import { formatCompensation, WORK_FORMAT_LABELS } from "@/lib/utils";
import { experienceLabel } from "@/domain/vacancy-content";
import type { Vacancy } from "@/domain/types";
import styles from "./story.module.css";

const snippets = [
  [
    "Go",
    "main.go",
    `package main
import "fmt"

func main() {
    var a, b int
    fmt.Scan(&a, &b)
    fmt.Println(a + b)
}`,
  ],
  [
    "Python",
    "main.py",
    `a, b = map(int, input().split())
total = a + b
print(total)`,
  ],
  [
    "JavaScript",
    "main.js",
    `const [a, b] = readline()
    .split(" ")
    .map(Number);

console.log(a + b);`,
  ],
];
const faq = [
  [
    "Что видно работодателю до отклика?",
    "Видимость профиля и контактов можно настроить в кабинете. Проверьте и сам файл резюме. Если в нём указан номер телефона, его увидит каждый, кому вы отправите файл.",
  ],
  [
    "Как подготовиться к первой видеовстрече?",
    "Откройте ссылку из приглашения в браузере. Проверьте наушники и разрешения на использование микрофона и камеры. В комнате совместного программирования звук и видео можно включить независимо.",
  ],
  [
    "Можно ли сменить язык во время задания?",
    "Если в задании доступны несколько языков, выберите нужный над редактором. В общей комнате язык изменится у обоих участников. У каждого языка свой черновик. Отправьте решение до выхода из комнаты, чтобы оно сохранилось для оценки.",
  ],
  [
    "Как оформить вакансию в стиле компании?",
    "В конструкторе откройте HTML и загрузите шаблон страницы. Замените текст, цвета и иллюстрации, добавьте преимущества и адрес. Посмотрите результат перед публикацией. Зарплата, грейд и требования к опыту заполняются отдельно и участвуют в поиске.",
  ],
  [
    "Как подключить коллег к найму?",
    "После регистрации организации владелец может пригласить коллег и назначить роли. Рекрутер ведёт отклики, а руководитель участвует в оценке. Доступ к данным зависит от роли и назначения на конкретную задачу.",
  ],
  [
    "Что происходит после принятия оффера?",
    "Решение сохраняется в истории отклика. Дату выхода, список документов и оформление трудового договора согласуйте с работодателем.",
  ],
];
function Positions() {
  const [index, move] = useState(0);
  const jobs = useQuery({
    queryKey: ["bff", "vacancies", "public", "about"],
    queryFn: () =>
      bffFetch<{ vacancies: Vacancy[] }>(
        "/api/bff/vacancies?view=public&sort=date",
      ),
    staleTime: 60000,
  });
  const list = jobs.data?.vacancies ?? [];
  const item = list[index % list.length];
  return (
    <section className={styles.band} id="search">
      <div className={styles.split}>
        <div>
          <p className={styles.kicker}>Соискателям</p>
          <h2>Выберите, с кем хочется работать</h2>
          <p className={styles.copy}>
            Начните с того, что для вас важно. Например, найдите первую работу
            без опыта или сравните предложения с гибким графиком в своём городе.
          </p>
          <ul className={styles.points}>
            <li>
              <SlidersHorizontal />
              <div>
                <b>Отберите подходящие роли</b>
                <p>
                  Фильтр по опыту учитывает вакансии, для которых достаточно
                  вашего стажа. Грейд можно выбрать отдельно.
                </p>
              </div>
            </li>
            <li>
              <Bookmark />
              <div>
                <b>Сохраните короткий список</b>
                <p>
                  Вернитесь к закладкам в этом браузере, сравните зарплаты,
                  задачи и условия.
                </p>
              </div>
            </li>
          </ul>
          <Link className={styles.link} href="/">
            Перейти в каталог <ArrowRight />
          </Link>
        </div>
        <div className={styles.jobs}>
          {item ? (
            <>
              <div className="mb-7 flex items-center justify-between gap-2">
                <span className="font-medium">Сейчас в каталоге</span>
                <span className="font-mono text-sm">
                  {(index % list.length) + 1} / {list.length}
                </span>
              </div>
              <article
                key={item.vacancyId}
                className={styles.vacancy}
                aria-live="polite"
              >
                <div className="flex items-center gap-3">
                  <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-[#183782] font-semibold text-white">
                    {item.companyCode}
                  </span>
                  <div>
                    <b>{item.companyName}</b>
                    <div className="flex items-center gap-1 text-sm text-slate-600">
                      <MapPin size={14} />
                      {item.location}
                    </div>
                  </div>
                </div>
                <h3 className="my-4 text-2xl font-semibold leading-tight tracking-tight">
                  {item.title}
                </h3>
                <p className="text-xl font-medium text-blue-700">
                  {formatCompensation(item.compensation).primary}
                </p>
                <p className="mt-1 text-sm text-slate-600">
                  {experienceLabel(item.requiredExperienceYears)} ·{" "}
                  {WORK_FORMAT_LABELS[item.workFormat]}
                </p>
                <div className="my-6 flex flex-wrap gap-2">
                  {item.skills.slice(0, 4).map((s) => (
                    <span
                      key={s.skillKey}
                      className="rounded-md bg-slate-100 px-2 py-1 text-sm"
                    >
                      {s.displayName}
                    </span>
                  ))}
                </div>
                <Button asChild>
                  <Link href={"/vacancies/" + item.vacancyId}>
                    Открыть вакансию <ArrowUpRight />
                  </Link>
                </Button>
              </article>
              <div className="mt-7 flex justify-end gap-3">
                <Button
                  aria-label="Предыдущая вакансия"
                  size="icon"
                  variant="outline"
                  className="rounded-full bg-transparent text-inherit border-current hover:bg-white hover:text-black"
                  onClick={() => move((index + list.length - 1) % list.length)}
                >
                  <ArrowLeft />
                </Button>
                <Button
                  aria-label="Следующая вакансия"
                  size="icon"
                  variant="outline"
                  className="rounded-full bg-transparent text-inherit border-current hover:bg-white hover:text-black"
                  onClick={() => move((index + 1) % list.length)}
                >
                  <ArrowRight />
                </Button>
              </div>
            </>
          ) : (
            <p role="status">
              {jobs.isLoading
                ? "Загружаем вакансии…"
                : jobs.isError
                  ? "Не удалось загрузить каталог."
                  : "Пока нет открытых вакансий."}
              {jobs.isError && (
                <Button variant="link" onClick={() => void jobs.refetch()}>
                  Повторить
                </Button>
              )}
            </p>
          )}
        </div>
      </div>
    </section>
  );
}
function Cooperation() {
  return (
    <section className={styles.band} id="company">
      <div className={styles.split}>
        <div className={styles.flow}>
          <div className="mb-8 flex items-center justify-between">
            <span className="flex items-center gap-2 font-semibold">
              <UsersRound size={20} />
              Команда найма
            </span>
            <span className="text-sm">Пример отбора</span>
          </div>
          {[
            [
              "Рекрутер",
              "Первое знакомство",
              "Обсудили ожидания и формат работы",
              "09:30",
            ],
            [
              "Инженер",
              "Парная задача",
              "Проверили обработку повторных событий",
              "12:00",
            ],
            [
              "Руководитель",
              "Итоги встречи",
              "Собирает обратную связь команды",
              "16:00",
            ],
          ].map(([who, title, note, time], i) => (
            <div className={styles.event} key={who}>
              <span>{i === 2 ? <Clock3 /> : <Check />}</span>
              <div>
                <small>
                  {who} · {time}
                </small>
                <h3>{title}</h3>
                <p>{note}</p>
              </div>
            </div>
          ))}
        </div>
        <div>
          <p className={styles.kicker}>Работодателям</p>
          <h2>Одна история отклика для всей команды</h2>
          <p className={styles.copy}>
            Рекрутер знает, о чём договорились на встрече. Руководитель видит
            результаты задания. Когда пора принять решение, комментарии коллег
            уже под рукой.
          </p>
          <ul className={styles.points}>
            <li>
              <FileText />
              <div>
                <b>Покажите, как устроена работа</b>
                <p>
                  Соберите страницу вакансии в стиле компании. Расскажите о
                  первых задачах и льготах, добавьте видео команды и карту
                  офиса.
                </p>
              </div>
            </li>
            <li>
              <MessagesSquare />
              <div>
                <b>Не теряйте договорённости</b>
                <p>
                  Обсудите детали в чате, пригласите на встречу и подготовьте
                  предложение по итогам отбора.
                </p>
              </div>
            </li>
          </ul>
          <Link className={styles.link} href="/register?role=company">
            Зарегистрировать организацию <ArrowRight />
          </Link>
        </div>
      </div>
    </section>
  );
}
function Coding() {
  const [pair, pick] = useState(0);
  const pairs = [
    [1, 2],
    [0, 0],
    [125, 63],
  ];
  const [a, b] = pairs[pair];
  return (
    <section className={styles.night} id="coding">
      <div className={styles.split}>
        <div>
          <p className={styles.kicker}>
            <Video size={18} /> Совместное программирование
          </p>
          <h2>
            Два участника.
            <br />
            Один редактор.
          </h2>
          <p className={styles.copy}>
            Пока кандидат пишет решение, интервьюер видит каждую правку и может
            предложить другой подход прямо в коде. После переподключения
            изменения возвращаются от участников, оставшихся в комнате.
          </p>
          <p className={styles.copy}>
            В задании «Пары посылок» нужно сложить вес двух отправлений.
            Сравните решения на трёх языках и выберите входные данные для
            примера.
          </p>
          <div
            className="mt-8 flex flex-wrap gap-2"
            role="group"
            aria-label="Входные данные"
          >
            {pairs.map(([x, y], i) => (
              <button
                className="rounded-lg border border-white/30 px-4 py-2 font-mono hover:border-white aria-pressed:border-[#acffd4] aria-pressed:text-[#acffd4]"
                aria-pressed={i === pair}
                key={x}
                onClick={() => pick(i)}
              >
                {x} + {y}
              </button>
            ))}
          </div>
        </div>
        <Tabs defaultValue="Go" className={styles.editor}>
          <TabsList className="h-auto w-full justify-start gap-1 rounded-none border-b border-white/10 bg-transparent p-3">
            {snippets.map(([name]) => (
              <TabsTrigger
                className="px-2 text-blue-200 data-[state=active]:bg-white/10 data-[state=active]:text-white sm:px-4"
                key={name}
                value={name}
              >
                {name}
              </TabsTrigger>
            ))}
          </TabsList>
          {snippets.map(([name, file, code]) => (
            <TabsContent className="m-0" key={name} value={name}>
              <div className="px-5 pt-4 font-mono text-xs text-blue-200/75">
                {file}
              </div>
              <pre>
                {code.split("\n").map((line, i) => (
                  <span key={i}>
                    <i aria-hidden>{i + 1}</i>
                    {line
                      .split(
                        /(package|import|func|var|int|const|map|print|console|fmt|Number|input)/g,
                      )
                      .map((w, j) => (
                        <span key={j} className={j % 2 ? "text-[#93ebc4]" : ""}>
                          {w}
                        </span>
                      ))}
                  </span>
                ))}
              </pre>
            </TabsContent>
          ))}
          <div className="grid grid-cols-2 gap-3 border-t border-white/10 p-6 text-sm text-blue-200">
            <div>
              Ввод
              <code className="mt-2 block text-xl text-white">
                {a} {b}
              </code>
            </div>
            <div>
              Ожидаемый вывод
              <output className="mt-2 block font-mono text-xl text-[#acffd4]">
                {a + b}
              </output>
            </div>
          </div>
        </Tabs>
      </div>
    </section>
  );
}
function Questions() {
  return (
    <section className={styles.band}>
      <div className={styles.questions}>
        <div>
          <p className={styles.kicker}>Справка</p>
          <h2>Частые вопросы</h2>
          <Link className={styles.link} href="/help">
            Центр помощи <ArrowRight />
          </Link>
        </div>
        <div>
          {faq.map(([q, a]) => (
            <details name="about-faq" key={q}>
              <summary>
                {q}
                <Plus size={22} />
              </summary>
              <p>{a}</p>
            </details>
          ))}
        </div>
      </div>
    </section>
  );
}
export function Story() {
  return (
    <div className={styles.story}>
      <Positions />
      <Cooperation />
      <Coding />
      <section className={styles.band}>
        <div className={styles.policy}>
          <div>
            <ShieldCheck size={42} strokeWidth={1.5} />
            <h2>Что остаётся личным</h2>
          </div>
          <div>
            <h3>Контакты</h3>
            <p>
              Вы выбираете, какие сведения показывать в профиле. Контакты в
              самом файле резюме стоит проверить отдельно.
            </p>
          </div>
          <div>
            <h3>Файлы</h3>
            <p>
              После загрузки резюме проходит антивирусную проверку. Статус файла
              подскажет, когда он доступен.
            </p>
          </div>
          <div>
            <h3>Собеседование</h3>
            <p>
              Микрофон, камера и показ экрана включаются отдельно. В комнате
              можно обсудить решение голосом или работать только с кодом.
            </p>
          </div>
          <Link className={styles.link} href="/legal/privacy">
            Политика конфиденциальности <ArrowRight />
          </Link>
        </div>
      </section>
      <Questions />
      <section className={styles.finish}>
        <svg
          aria-hidden
          viewBox="0 0 1200 400"
          preserveAspectRatio="xMidYMid slice"
        >
          {Array.from({ length: 44 }, (_, i) => (
            <path
              key={i}
              d={`M-20 ${70 + i * 5} C300 ${600 - i * 3} 470 ${110 + i * 8} 700 ${295 + i * 4} S1010 ${100 - i * 3} 1280 ${80 + i * 6}`}
            />
          ))}
        </svg>
        <div className="relative mx-auto max-w-3xl">
          <h2>
            С кем вы хотите
            <br />
            работать дальше?
          </h2>
          <div className="mt-8 flex flex-wrap justify-center gap-3">
            <Button
              size="lg"
              className="bg-white text-blue-900 hover:bg-blue-50"
              asChild
            >
              <Link href="/">
                Смотреть вакансии
                <ArrowUpRight />
              </Link>
            </Button>
            <Button
              asChild
              variant="outline"
              size="lg"
              className="border-white/60 bg-transparent text-white hover:bg-white/10 hover:text-white"
            >
              <Link href="/companies">Найти сотрудников</Link>
            </Button>
          </div>
        </div>
      </section>
    </div>
  );
}
