import Link from "next/link";
import { documents } from "@/domain/legal";

export function Operator() {
  const {
    OPERATOR_NAME: name,
    OPERATOR_INN: inn,
    OPERATOR_REG_NUMBER: number,
    OPERATOR_ADDRESS: address,
    SUPPORT_EMAIL: support,
    PRIVACY_EMAIL: privacy,
  } = process.env;
  return (
    <div className="space-y-1 break-words text-sm">
      {name && <p>{name}</p>}
      {inn && <p>ИНН {inn}</p>}
      {number && (
        <p>
          {number.length === 15 ? "ОГРНИП" : "ОГРН"} {number}
        </p>
      )}
      {address && <p>{address}</p>}
      {support && (
        <p>
          Поддержка ·{" "}
          <a className="underline" href={"mailto:" + support}>
            {support}
          </a>
        </p>
      )}
      {privacy && (
        <p>
          Персональные данные ·{" "}
          <a className="underline" href={"mailto:" + privacy}>
            {privacy}
          </a>
        </p>
      )}
    </div>
  );
}

export function LegalFooter() {
  return (
    <footer className="border-t border-slate-200 bg-white text-sm text-slate-600 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-300">
      <div className="mx-auto grid max-w-7xl gap-6 px-4 py-8 sm:grid-cols-2 sm:px-6 lg:grid-cols-3">
        <div className="space-y-2">
          <Link
            href="/"
            className="font-semibold text-slate-900 dark:text-white"
          >
            © {new Date().getFullYear()} Careeria
          </Link>
          <Operator />
        </div>
        <nav
          aria-label="Разделы сайта"
          className="grid justify-items-start gap-2"
        >
          <Link className="hover:underline" href="/">
            Вакансии
          </Link>
          <Link className="hover:underline" href="/companies">
            Работодатели
          </Link>
          <Link className="hover:underline" href="/help">
            Справочный центр
          </Link>
          <Link className="hover:underline" href="/developers">
            Разработчикам
          </Link>
        </nav>
        <nav aria-label="Документы" className="grid justify-items-start gap-2">
          {Object.entries(documents).map(([key, doc]) => (
            <Link key={key} className="hover:underline" href={"/legal/" + key}>
              {doc.title}
            </Link>
          ))}
        </nav>
      </div>
    </footer>
  );
}
