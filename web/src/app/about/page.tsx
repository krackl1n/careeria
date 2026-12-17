import Link from "next/link";
import { PublicHeader } from "@/components/public-header";
export default function About() {
  return (
    <>
      <PublicHeader />
      <main className="mx-auto max-w-4xl space-y-6 p-6">
        <h1 className="text-3xl font-bold">О платформе Careeria</h1>
        <p>
          Здесь соискатели и команды проходят весь путь от первого отклика до
          решения о найме.
        </p>
        <div className="grid gap-4 md:grid-cols-2">
          <section className="panel space-y-4">
            <h2 className="text-xl font-bold">Соискателям</h2>
            <p>
              Соберите профиль, найдите вакансию и договоритесь о собеседовании
              с рекрутером.
            </p>
            <Link className="primary" href="/">
              Найти вакансию
            </Link>
          </section>
          <section className="panel space-y-4">
            <h2 className="text-xl font-bold">Работодателям</h2>
            <p>
              Публикуйте вакансии, проводите интервью и отправляйте предложения
              о работе.
            </p>
            <Link className="primary" href="/register">
              Зарегистрироваться
            </Link>
          </section>
        </div>
      </main>
    </>
  );
}
