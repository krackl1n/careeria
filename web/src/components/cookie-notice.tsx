"use client";
import { useSyncExternalStore, useState } from "react";
import { Cookie } from "lucide-react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { useAppUi } from "@/components/providers";

const key = "careeria:cookie-notice:1";
function subscribe(notify: () => void) {
  window.addEventListener("storage", notify);
  return () => window.removeEventListener("storage", notify);
}
function acknowledged() {
  try {
    return localStorage.getItem(key) === "seen";
  } catch {
    return false;
  }
}
export function CookieNotice() {
  const { t } = useAppUi();
  const [dismissed, setDismissed] = useState(false);
  const hidden = useSyncExternalStore(subscribe, acknowledged, () => true);
  if (hidden || dismissed) return null;
  return (
    <aside
      aria-label={t("Использование cookie", "Cookie notice")}
      className="cookie-notice fixed inset-x-3 bottom-3 z-40 mx-auto flex max-w-xl items-center gap-3 rounded-xl border bg-background p-4 text-sm shadow-lg sm:bottom-5"
    >
      <Cookie
        aria-hidden
        className="hidden size-6 shrink-0 text-brand-600 sm:block"
      />
      <p className="flex-1 leading-5">
        {t(
          "Мы используем служебные cookie для входа и защиты аккаунта.",
          "We use essential cookies to sign you in and protect your account.",
        )}{" "}
        <Link className="underline underline-offset-2" href="/legal/cookies">
          {t("Подробнее", "Details")}
        </Link>
      </p>
      <Button
        size="sm"
        onClick={() => {
          setDismissed(true);
          try {
            localStorage.setItem(key, "seen");
          } catch {
            /* Storage is disabled. */
          }
        }}
      >
        {t("Понятно", "Got it")}
      </Button>
    </aside>
  );
}
