"use client";
import Link from "next/link";
import { useSessionQuery, useAppUi } from "@/components/providers";
export default function Settings() {
  const { data } = useSessionQuery();
  const { toggleTheme } = useAppUi();
  return (
    <section className="panel mx-auto max-w-3xl space-y-4">
      <h1 className="text-2xl font-bold">Моя учётная запись</h1>
      <p>
        {data?.user?.displayName} · {data?.user?.email}
      </p>
      <p className="muted">ID для приглашения в компанию</p>
      <code className="block break-all">{data?.user?.id}</code>
      <div className="flex flex-wrap gap-2">
        <Link className="primary" href="/invitations">
          Приглашения
        </Link>
        <button className="secondary" onClick={toggleTheme}>
          Сменить тему
        </button>
      </div>
    </section>
  );
}
