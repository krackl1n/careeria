"use client";
import { useState } from "react";
import Link from "next/link";
import {
  Search,
  KeyRound,
  BriefcaseBusiness,
  Building2,
  Video,
  ChevronDown,
  ArrowRight,
  CodeXml,
  BookOpen,
} from "lucide-react";
import { Card } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { PublicHeader } from "@/components/public-header";
import { cn } from "@/lib/utils";

const topics = [
  {
    title: "Вход и регистрация",
    icon: KeyRound,
    items: [
      [
        "Что делать, если код из письма не пришёл?",
        "Проверьте адрес и папку «Спам». Нажмите «Отправить код ещё раз» и введите шесть цифр из последнего письма. Если в адресе ошибка, выберите «Изменить данные».",
        "/register",
        "Открыть регистрацию",
      ],
      [
        "Я закрыл страницу до подтверждения почты. Как продолжить?",
        "Зарегистрируйтесь заново с тем же адресом. Можно выбрать другой пароль. Новая заявка заменит предыдущую, а старый код перестанет действовать. Если вы уже подтвердили почту, выберите «Войти».",
        "/login",
        "Перейти ко входу",
      ],
      [
        "Браузер не вернул cookie. Как войти?",
        "Откройте настройки сайта рядом с адресной строкой и разрешите сохранение данных для Careeria. Нажмите «Проверить cookie» под сообщением об ошибке. Если проверка прошла, отправьте форму снова. Оставайтесь на одном адресе до завершения входа.",
        "/legal/cookies",
        "Какие cookie использует Careeria",
      ],
      [
        "Как зарегистрировать компанию с существующим аккаунтом?",
        "Войдите в личный кабинет, откройте «Компании» и нажмите «Зарегистрировать организацию». Укажите название и примите условия. Вы станете владельцем организации.",
        "/companies",
        "Перейти к компаниям",
      ],
    ],
  },
  {
    title: "Соискателям",
    icon: BriefcaseBusiness,
    items: [
      [
        "Как найти работу без опыта или на удалёнке?",
        "В каталоге укажите должность или навык. В фильтрах выберите удалённую работу и подходящий опыт. В разделе «Компании» можно посмотреть все открытые позиции конкретного работодателя.",
        "/",
        "Найти вакансию",
      ],
      [
        "Можно ли загрузить несколько версий резюме?",
        "В профиле добавьте нужные файлы и дождитесь антивирусной проверки. Выберите основное резюме, затем проверьте, какой файл выбран при отклике.",
        "/candidate/profile",
        "Открыть профиль",
      ],
      [
        "Кто видит мой телефон и email?",
        "В профиле отдельно настройте видимость для поиска и доступ к контактам. Контакты, которые вы сами указали в файле резюме или отправили в сообщении, останутся видны получателю.",
        "/candidate/profile",
        "Настроить видимость",
      ],
      [
        "Где узнать статус отклика?",
        "Откройте «Отклики» и найдите вакансию по названию. Если нужно уточнить сроки следующего этапа, напишите рекрутеру в сообщениях.",
        "/candidate/applications",
        "Мои отклики",
      ],
      [
        "Где сохраняются избранные вакансии?",
        "Нажмите на закладку в вакансии или на странице компании. Избранное хранится в этом браузере отдельно для гостя и каждого аккаунта. После очистки данных сайта список пропадёт.",
        "/companies",
        "Выбрать компанию",
      ],
    ],
  },
  {
    title: "Собеседования",
    icon: Video,
    items: [
      [
        "Как подготовиться к видеособеседованию?",
        "Откройте приглашение в календаре и перейдите в комнату встречи. Разрешите браузеру использовать камеру и микрофон. Если нет звука, проверьте выбранное устройство и закройте другие приложения, которые его используют.",
        "/candidate/calendar",
        "Календарь соискателя",
      ],
      [
        "Как проходит Live Coding?",
        "Во время встречи откройте общий редактор. Уточните у интервьюера язык задания, внесите изменения и запустите код. Собеседник видит изменения в редакторе. Не вставляйте пароли или ключи доступа.",
        "/candidate/assessments",
        "Перейти к заданиям",
      ],
      [
        "Что делать после принятия оффера?",
        "Проверьте статус «Оффер принят» в откликах и уточните у рекрутера дату выхода и оформление документов. Автоматическая передача данных в 1С отключена.",
        "/candidate/messages",
        "Открыть сообщения",
      ],
    ],
  },
  {
    title: "Работодателям",
    icon: Building2,
    items: [
      [
        "Как пригласить коллегу в команду?",
        "В кабинете администратора создайте приглашение, укажите почту и роль. Передайте коллеге код из таблицы приглашений. Если срок действия кода истёк, создайте новый.",
        "/admin",
        "Управление командой",
      ],
      [
        "Как заполнить реквизиты организации?",
        "В профиле компании укажите юридическое название, страну и регистрационный номер. Сохраните изменения перед отправкой заявки на проверку.",
        "/admin/company",
        "Профиль компании",
      ],
      [
        "Как опубликовать вакансию?",
        "В кабинете рекрутера создайте вакансию. Заполните описание, формат работы, требования к опыту и навыкам. Проверьте условия и опубликуйте вакансию. Компания появится в публичном каталоге, когда у неё будет открытая позиция.",
        "/recruiter/vacancies",
        "Вакансии компании",
      ],
      [
        "Как передать кандидата руководителю?",
        "В воронке найма выберите вакансию и откройте карточку кандидата. Проверьте результаты оценки и отправьте кандидатуру на согласование. Руководитель увидит её в разделе «Согласование кандидатов».",
        "/recruiter/pipeline",
        "Воронка найма",
      ],
    ],
  },
  {
    title: "Разработчикам",
    icon: CodeXml,
    items: [
      [
        "Где скачать OpenAPI и посмотреть Swagger UI?",
        "Страница разработчиков содержит спецификацию API, справочник методов, примеры запросов и описание авторизации. Первый запрос к каталогу вакансий можно выполнить без токена.",
        "/developers",
        "Документация API",
      ],
    ],
  },
];
const normalize = (text: string) => text.toLowerCase().replaceAll("ё", "е");
export default function HelpPage() {
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("");
  const search = normalize(query.trim());
  const terms = search.split(/\s+/);
  const sections = topics
    .filter((t) => !category || category === t.title)
    .map((t) => ({
      ...t,
      items: t.items.filter(([q, a]) =>
        terms.every((term) =>
          normalize([t.title, q, a].join(" ")).includes(term),
        ),
      ),
    }))
    .filter((t) => t.items.length);
  const reset = () => {
    setCategory("");
    setQuery("");
  };
  return (
    <div className="min-h-screen bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="mx-auto max-w-6xl px-4 py-8 sm:px-6 sm:py-12">
        <h1 className="text-3xl font-semibold sm:text-4xl">Чем вам помочь?</h1>
        <div className="relative my-6">
          <Search
            className="absolute left-4 top-[18px] size-5 text-muted-foreground"
            aria-hidden
          />
          <Input
            aria-label="Поиск по справке"
            type="search"
            className="h-14 bg-card pl-12 text-base"
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setCategory("");
            }}
            placeholder="Например, не пришёл код"
          />
        </div>
        <div className="grid items-start gap-6 md:grid-cols-[16rem_minmax(0,1fr)] lg:gap-12">
          <aside className="md:sticky md:top-24">
            <nav
              aria-label="Темы справки"
              className="flex flex-wrap gap-1 md:flex-col"
            >
              {[{ title: "Все темы", icon: BookOpen }, ...topics].map(
                ({ title, icon: Icon }, i) => (
                  <Button
                    key={title}
                    aria-pressed={category === (i ? title : "")}
                    variant="ghost"
                    className={cn(
                      "justify-start gap-2 px-3 md:h-11",
                      category === (i ? title : "") &&
                        "bg-brand-100 text-brand-800 dark:bg-brand-950 dark:text-brand-200",
                    )}
                    onClick={() => {
                      setCategory(i ? title : "");
                      setQuery("");
                    }}
                  >
                    <Icon />
                    {title}
                  </Button>
                ),
              )}
            </nav>
            <Link
              href="/developers"
              className="mt-5 hidden items-center gap-2 border-t pt-5 text-sm font-medium text-brand-700 dark:text-brand-300 md:flex"
            >
              API и Swagger UI
              <ArrowRight className="size-4" />
            </Link>
          </aside>
          <div className="space-y-8">
            {search && (
              <p role="status" className="text-sm text-muted-foreground">
                Найдено ответов —{" "}
                {sections.reduce((n, t) => n + t.items.length, 0)}
              </p>
            )}
            {!sections.length && (
              <div>
                <p>Попробуйте другое слово или выберите тему.</p>
                <Button variant="link" onClick={reset}>
                  Показать все вопросы
                </Button>
              </div>
            )}
            {sections.map(({ title, items }) => (
              <section key={title}>
                <h2 className="mb-3 text-xl font-semibold">{title}</h2>
                <Card className="divide-y shadow-none">
                  {items.map(([q, a, href, action]) => (
                    <details key={q} className="group">
                      <summary className="flex cursor-pointer list-none items-center justify-between gap-4 px-5 py-4 font-medium hover:text-brand-600 [&::-webkit-details-marker]:hidden">
                        {q}
                        <ChevronDown className="size-4 shrink-0 text-muted-foreground motion-safe:transition-transform group-open:rotate-180" />
                      </summary>
                      <div className="px-5 pb-5">
                        <p className="leading-7 text-muted-foreground">{a}</p>
                        <Link
                          className="mt-3 inline-flex items-center gap-2 text-sm font-medium text-brand-700 hover:underline dark:text-brand-300"
                          href={href}
                        >
                          {action}
                          <ArrowRight className="size-4" />
                        </Link>
                      </div>
                    </details>
                  ))}
                </Card>
              </section>
            ))}
          </div>
        </div>
      </main>
    </div>
  );
}
