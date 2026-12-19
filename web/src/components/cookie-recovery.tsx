"use client";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { BffClientError, resolveCsrf } from "@/lib/bff-client";

export function CookieRecovery() {
  const [result, setResult] = useState("");
  const [busy, setBusy] = useState(false);
  const host =
    location.hostname === "127.0.0.1"
      ? "localhost"
      : location.hostname === "localhost"
        ? "127.0.0.1"
        : null;
  return (
    <div className="mt-2 space-y-2 text-sm">
      <p>
        Разрешите сайту сохранять данные в настройках браузера. Затем проверьте
        соединение без повторного ввода пароля.
      </p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        disabled={busy}
        onClick={async () => {
          setBusy(true);
          try {
            await resolveCsrf();
            setResult("Cookie получены. Отправьте форму ещё раз.");
          } catch (error) {
            setResult(
              error instanceof BffClientError &&
                error.code === "CSRF_UNAVAILABLE"
                ? "Cookie по-прежнему недоступны. Проверьте ограничения сайта и расширений."
                : "Не удалось подключиться к сервису.",
            );
          } finally {
            setBusy(false);
          }
        }}
      >
        {busy ? "Проверяем…" : "Проверить cookie"}
      </Button>
      <p role="status">{result}</p>
      {host && (
        <a
          className="block underline"
          target="_blank"
          rel="noreferrer"
          href={
            location.protocol +
            "//" +
            host +
            ":" +
            location.port +
            (location.pathname === "/register"
              ? "/register" +
                (new URLSearchParams(location.search).get("role") === "company"
                  ? "?role=company"
                  : "")
              : "/login")
          }
        >
          Открыть через {host} в новой вкладке
        </a>
      )}
    </div>
  );
}
