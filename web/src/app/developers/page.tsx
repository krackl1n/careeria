"use client";
import { useState, useSyncExternalStore } from "react";
import Link from "next/link";
import { ArrowUpRight, Copy, Download, Play, Check } from "lucide-react";
import { PublicHeader } from "@/components/public-header";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useAppUi } from "@/components/providers";

const subscribe = () => () => {};
const path = "/api/v1/vacancies?pageSize=1";
function Example() {
  const origin = useSyncExternalStore(
    subscribe,
    () => location.origin,
    () => "",
  );
  const [language, setLanguage] = useState("curl");
  const [output, setOutput] = useState("");
  const [loading, setLoading] = useState(false);
  const [copied, setCopied] = useState(false);
  const { notify } = useAppUi();
  const code =
    language === "curl"
      ? `curl -sS '${origin}${path}'`
      : `const response = await fetch("${origin}${path}");
const data = await response.json();
console.log(data.vacancies);`;
  async function run() {
    setLoading(true);
    try {
      const res = await fetch(path, { credentials: "omit", cache: "no-store" });
      const json = await res.json();
      setOutput(`HTTP ${res.status}\n` + JSON.stringify(json, null, 2));
    } catch {
      setOutput(
        "Не удалось получить ответ. Проверьте соединение и повторите запрос.",
      );
    } finally {
      setLoading(false);
    }
  }
  return (
    <div className="mt-5 min-w-0 overflow-hidden rounded-xl bg-slate-950 text-slate-100 dark:border">
      <div className="flex items-center justify-between gap-2 border-b border-slate-700 px-4 py-3">
        <Tabs
          value={language}
          onValueChange={(v) => {
            setLanguage(v);
            setCopied(false);
          }}
        >
          <TabsList className="bg-slate-800 text-slate-300">
            <TabsTrigger value="curl">cURL</TabsTrigger>
            <TabsTrigger value="js">JavaScript</TabsTrigger>
          </TabsList>
        </Tabs>
        <Button
          variant="ghost"
          size="icon"
          aria-label="Скопировать пример"
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(code);
              setCopied(true);
              notify("Пример скопирован", "success");
            } catch {
              notify("Выделите и скопируйте код вручную", "error");
            }
          }}
        >
          {copied ? <Check /> : <Copy />}
        </Button>
      </div>
      <pre className="overflow-auto p-5 text-sm leading-6 text-emerald-200">
        <code>{code}</code>
      </pre>
      <div className="px-5 pb-5">
        <Button onClick={run} disabled={loading}>
          <Play />
          {loading ? "Выполняем запрос…" : "Выполнить запрос"}
        </Button>
      </div>
      {output && (
        <pre
          role="status"
          className="max-h-80 overflow-auto border-t border-slate-700 p-5 text-sm leading-6"
        >
          {output}
        </pre>
      )}
    </div>
  );
}

export default function Developers() {
  return (
    <div className="min-h-screen bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="mx-auto max-w-6xl px-4 py-8 sm:px-6 sm:py-12">
        <h1 className="text-3xl font-semibold sm:text-4xl">Careeria API</h1>
        <p className="mt-3 max-w-2xl text-lg text-muted-foreground">
          Документация для интеграции с каталогом вакансий, профилями кандидатов
          и процессом найма.
        </p>
        <div className="my-6 flex flex-wrap gap-3">
          <Button asChild>
            <a href="/developers/swagger">
              Открыть Swagger UI
              <ArrowUpRight />
            </a>
          </Button>
          <Button asChild variant="outline">
            <a download href="/openapi/careeria.swagger.json">
              <Download />
              Скачать OpenAPI 2.0
            </a>
          </Button>
        </div>
        <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_18rem]">
          <div className="min-w-0 space-y-6">
            <Card className="p-5 shadow-none sm:p-7">
              <h2 className="text-2xl font-semibold">Первый запрос</h2>
              <p className="mt-2 leading-7 text-muted-foreground">
                Получите одну опубликованную вакансию. Для этого запроса не
                нужен токен. Пример обращается к API с текущего сайта.
              </p>
              <Example />
              <h3 className="mt-6 text-lg font-semibold">Следующая страница</h3>
              <p className="mt-2 leading-7 text-muted-foreground">
                Задайте размер страницы параметром <code>pageSize</code> от 1 до
                100. В ответе найдите массив <code>vacancies</code>. Если поле{" "}
                <code>nextPageToken</code> заполнено, передайте его значение в{" "}
                <code>pageToken</code> следующего запроса. Для URL используйте
                кодирование параметров.
              </p>
            </Card>
            <Card className="space-y-4 p-5 shadow-none sm:p-7">
              <h2 className="text-2xl font-semibold">Авторизация</h2>
              <p className="leading-7 text-muted-foreground">
                Swagger UI показывает контракт API Gateway в режиме чтения. На
                этом сайте доступен публичный пример списка вакансий. Для
                остальных методов используйте адрес API Gateway и параметры
                OAuth-клиента вашей интеграции.
              </p>
              <p className="leading-7 text-muted-foreground">
                Для пользовательского входа начните с{" "}
                <code>/oauth2/authorize</code>. Обменяйте код авторизации и
                проверочное значение PKCE через <code>/oauth2/token</code>.
                Передавайте полученный токен доступа в заголовке запроса.
              </p>
              <pre className="overflow-auto rounded-lg bg-muted p-4 text-sm">
                Authorization: Bearer &lt;access_token&gt;
              </pre>
              <p className="text-sm text-muted-foreground">
                Права зависят от роли и выбранной организации. Не публикуйте
                токены в исходном коде и сообщениях об ошибках.
              </p>
            </Card>
            <Card className="p-5 shadow-none sm:p-7">
              <h2 className="mb-3 text-2xl font-semibold">Ошибки запросов</h2>
              <dl className="divide-y">
                {[
                  [
                    "400",
                    "Проверьте обязательные поля, формат и диапазон значений.",
                  ],
                  ["401", "Проверьте токен доступа и срок его действия."],
                  ["403", "Уточните права пользователя в нужной организации."],
                  [
                    "409",
                    "Перечитайте объект и проверьте его текущую версию и статус.",
                  ],
                  [
                    "503",
                    "Сервис временно недоступен. Повторите запрос чтения позднее.",
                  ],
                ].map(([status, text]) => (
                  <div key={status} className="flex gap-5 py-3">
                    <dt className="font-mono font-semibold">{status}</dt>
                    <dd className="text-muted-foreground">{text}</dd>
                  </div>
                ))}
              </dl>
            </Card>
          </div>
          <aside className="space-y-5 lg:sticky lg:top-24">
            <Card className="p-5 shadow-none">
              <h2 className="mb-2 text-lg font-semibold">Разделы Swagger</h2>
              {Object.entries({
                Вакансии: "VacancyQuery",
                "Профили кандидатов": "Candidate Profiles",
                Компании: "Company Management",
                Отклики: "Hiring Application",
                Собеседования: "Hiring Interview",
                Офферы: "Hiring Offer",
                Файлы: "File Uploads",
                Авторизация: "OAuth2 / OIDC",
              }).map(([label, tag]) => (
                <a
                  className="flex items-center justify-between gap-2 py-2 text-sm text-brand-700 hover:underline dark:text-brand-300"
                  key={tag}
                  href={
                    tag.includes("/")
                      ? "/developers/swagger?section=oauth"
                      : "/developers/swagger#/" + encodeURIComponent(tag)
                  }
                >
                  {label}
                  <ArrowUpRight className="size-4" />
                </a>
              ))}
            </Card>
            <Link
              href="/help"
              className="block text-sm font-medium hover:underline"
            >
              Справочный центр Careeria
            </Link>
          </aside>
        </div>
      </main>
    </div>
  );
}
