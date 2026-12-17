"use client";
import { useState } from "react";
import { bffFetch } from "@/lib/bff-client";
import type { SessionUser } from "@/domain/types";

export function VerifyEmail({
  email,
  onSuccess,
}: {
  email: string;
  onSuccess: (user: SessionUser) => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  return (
    <form
      className="space-y-5 rounded-2xl bg-white p-7 shadow-card dark:bg-slate-900"
      onSubmit={async (e) => {
        e.preventDefault();
        const code = new FormData(e.currentTarget).get("code");
        setBusy(true);
        setError("");
        try {
          const result = await bffFetch<{ user: SessionUser }>(
            "/api/bff/auth/verify",
            { json: { code } },
          );
          await onSuccess(result.user);
        } catch (e) {
          setError(
            e instanceof Error ? e.message : "Не удалось подтвердить почту",
          );
        } finally {
          setBusy(false);
        }
      }}
    >
      <h1 className="text-xl font-bold">Подтвердите почту</h1>
      <p className="text-sm text-slate-500">
        Введите шестизначный код из письма для {email}. Код действует 10 минут.
      </p>
      <input
        required
        autoFocus
        name="code"
        aria-label="Код из письма"
        autoComplete="one-time-code"
        inputMode="numeric"
        pattern="[0-9]{6}"
        maxLength={6}
        placeholder="000000"
        className="w-full rounded-xl border p-3 text-center text-xl tracking-widest dark:bg-slate-950"
      />
      {error && (
        <p role="alert" className="text-sm text-rose-600">
          {error}
        </p>
      )}
      <button
        disabled={busy}
        className="w-full rounded-xl bg-brand-600 p-3 font-semibold text-white"
      >
        Подтвердить
      </button>
    </form>
  );
}
