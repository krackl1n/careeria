"use client";

import { Card } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { bffFetch } from "@/lib/bff-client";
import { getRoleDefaultPath } from "@/lib/utils";
import type { SessionUser } from "@/domain/types";
import React from "react";
import { ShieldCheck, KeyRound, BellRing } from "lucide-react";
import { useAppUi, useSessionQuery } from "@/components/providers";

export default function AccountSettings() {
  const { data: session } = useSessionQuery();
  const { theme, toggleTheme, lang, toggleLang, notify } = useAppUi();

  const [busy, setBusy] = React.useState(false);
  return (
    <div className="workspace-page">
      <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
        Настройки аккаунта
      </h1>

      <Card className="p-6 space-y-4">
        <div className="flex items-center gap-2.5 text-sm font-semibold">
          <ShieldCheck className="h-4 w-4 text-emerald-600" />
          Личные данные
        </div>
        <dl className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
          {[
            ["Фамилия", session?.user?.familyName],
            ["Имя", session?.user?.givenName],
            ["Отчество", session?.user?.middleName],
            ["Электронная почта", session?.user?.email],
            ["Телефон", session?.user?.phoneNumber],
            ["Город", session?.user?.city],
          ].map(([label, value]) => (
            <div key={label}>
              <dt className="text-sm text-muted-foreground">{label}</dt>
              <dd className="mt-1 font-medium [overflow-wrap:anywhere]">
                {value || "—"}
              </dd>
            </div>
          ))}
        </dl>{" "}
      </Card>

      <Card className="space-y-4 p-6">
        <h2 className="text-sm font-semibold">Приглашение в компанию</h2>
        <p className="text-sm">
          Передайте администратору код аккаунта, чтобы получить персональное
          приглашение.
        </p>
        <Button
          variant="outline"
          disabled={!session?.user}
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(session!.user!.id);
              notify("Код скопирован", "info");
            } catch {
              notify("Не удалось скопировать код", "error");
            }
          }}
        >
          Скопировать код аккаунта
        </Button>{" "}
        <form
          className="flex flex-wrap gap-3"
          onSubmit={async (event) => {
            event.preventDefault();
            const code = new FormData(event.currentTarget).get("code");
            setBusy(true);
            try {
              const { user } = await bffFetch<{ user: SessionUser }>(
                "/api/bff/session",
                { json: { action: "accept_invitation", code } },
              );
              window.location.assign(getRoleDefaultPath(user.role));
            } catch (e) {
              notify(
                e instanceof Error ? e.message : "Проверьте код приглашения",
                "error",
              );
              setBusy(false);
            }
          }}
        >
          <Input
            name="code"
            placeholder="Код приглашения"
            aria-label="Код приглашения"
            required
            className="min-w-0 flex-auto sm:w-auto"
          />
          <Button type="submit" disabled={busy}>
            Принять приглашение
          </Button>
        </form>
      </Card>
      <Card className="p-6 space-y-4">
        <div className="flex items-center gap-2.5 text-sm font-semibold">
          <BellRing className="h-4 w-4 text-brand-600" />
          Интерфейс и уведомления браузера
        </div>
        <div className="flex flex-wrap gap-3">
          <Button
            variant="outline"
            size="auto"
            type="button"
            onClick={toggleTheme}
            className="px-4 py-2 text-xs"
          >
            Тема оформления: {theme === "dark" ? "Тёмная" : "Светлая"}
          </Button>
          <Button
            variant="outline"
            size="auto"
            type="button"
            onClick={toggleLang}
            className="px-4 py-2 text-xs"
          >
            Язык интерфейса: {lang.toUpperCase()}
          </Button>
          <Button
            size="auto"
            type="button"
            onClick={() =>
              notify(
                "Notification" in window
                  ? {
                      granted: "Уведомления в браузере разрешены",
                      denied: "Уведомления в браузере заблокированы",
                      default: "Разрешение на уведомления ещё не запрошено",
                    }[Notification.permission]
                  : "Браузер не поддерживает уведомления",
                "info",
              )
            }
            className="gap-1.5 px-4 py-2 text-xs"
          >
            <KeyRound className="h-3.5 w-3.5" />
            Проверить разрешение на уведомления
          </Button>
        </div>
      </Card>
    </div>
  );
}
