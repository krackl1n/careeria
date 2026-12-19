"use client";
import { LegalAcceptance } from "./legal-acceptance";
import { useSessionQuery } from "./providers";
import { GoogleButton } from "./google-button";
import { useWatch } from "react-hook-form";

import { Label } from "@/components/ui/label";
import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { Checkbox } from "./ui/checkbox";
import { Dialog, DialogContent, DialogTitle } from "./ui/dialog";
import { Controller, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import {
  ArrowRight,
  Building2,
  Eye,
  EyeOff,
  Lock,
  Mail,
  User,
} from "lucide-react";
import { loginFormSchema, type LoginFormValues } from "@/domain/schemas";
import type { SessionUser } from "@/domain/types";
import { CookieRecovery } from "@/components/cookie-recovery";
import { BffClientError, bffFetch } from "@/lib/bff-client";
import { cn, getRoleDefaultPath } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export function AuthModalCard({
  standalone = false,
}: {
  standalone?: boolean;
}) {
  const { authDefaultSide, closeAuthModal, pendingRedirectUrl, notify, t } =
    useAppUi();
  const router = useRouter();
  const qc = useQueryClient();
  const [showPassword, setShowPassword] = useState(false);
  const [cookieIssue, setCookieIssue] = useState(false);
  const [serverError, setServerError] = useState<string | null>(null);

  const form = useForm<
    import("zod").input<typeof loginFormSchema>,
    unknown,
    LoginFormValues
  >({
    resolver: zodResolver(loginFormSchema),
    defaultValues: {
      portalSide: authDefaultSide,
      identifier: "",
      password: "",
      rememberMe: true,
    },
  });

  const portalSide = useWatch({ control: form.control, name: "portalSide" });

  useEffect(() => {
    form.setValue(
      "portalSide",
      standalone &&
        new URLSearchParams(location.search).get("role") === "company"
        ? "EMPLOYER"
        : authDefaultSide,
    );
  }, [authDefaultSide, form, standalone]);

  const handleSuccess = async (user: SessionUser) => {
    await qc.invalidateQueries({ queryKey: ["bff"] });
    notify(t("Вход выполнен", "Signed in"), "success");
    const target = pendingRedirectUrl || getRoleDefaultPath(user.role);
    closeAuthModal();
    router.push(target);
  };

  const [step, setStep] = useState("");
  const [code, setCode] = useState("");
  const verify = step === "emailVerification" || step === "phoneVerification";
  const session = useSessionQuery();
  const [accepted, setAccepted] = useState(false);
  const [google, setGoogle] = useState(false);
  const [busy, setBusy] = useState(false);
  async function submit(action: string, json: unknown) {
    setBusy(true);
    setCookieIssue(false);
    setServerError(null);
    try {
      const res = await bffFetch<{ user: SessionUser; step?: string }>(
        "/api/bff/auth/" + action,
        { json },
      );
      if (res.step) {
        setStep(res.step);
        setCode("");
        return;
      }
      setStep("");
      await handleSuccess(res.user);
    } catch (err) {
      setCookieIssue(
        err instanceof BffClientError && err.code === "CSRF_UNAVAILABLE",
      );
      setGoogle(false);
      setAccepted(false);
      setServerError(
        err instanceof Error ? err.message : "Ошибка аутентификации",
      );
    } finally {
      setBusy(false);
    }
  }
  const onSubmit = step
    ? (event: React.FormEvent) => {
        event.preventDefault();
        return submit("continue", { code, confirm: true });
      }
    : form.handleSubmit((values) => submit("login", values));

  const Heading = standalone ? "h1" : DialogTitle;
  return (
    <div
      className={cn(
        "min-w-0 w-full p-5 sm:p-6",
        standalone &&
          "max-w-md rounded-xl border border-border bg-card shadow-sm",
      )}
    >
      <Heading className="pr-6 text-xl font-semibold">
        {t("Вход в личный кабинет", "Sign in to Careeria")}
      </Heading>
      <p className="mt-1.5 text-sm text-slate-500 dark:text-slate-400">
        {t(
          "Выберите роль и введите данные для входа",
          "Choose your role and enter your credentials",
        )}
      </p>

      {/* Role Switcher: Соискатель / Работодатель (Fig 4.14) */}
      <div className="mt-5 grid grid-cols-2 rounded-xl bg-slate-100 dark:bg-slate-800 p-1">
        <Button
          variant="plain"
          size="auto"
          type="button"
          disabled={busy || !!step}
          aria-pressed={portalSide === "CANDIDATE"}
          onClick={() => {
            form.setValue("portalSide", "CANDIDATE");
          }}
          className={cn(
            "flex items-center justify-center gap-1 rounded-lg py-2 text-xs sm:text-sm font-medium transition",
            portalSide === "CANDIDATE"
              ? "bg-white dark:bg-slate-900 text-brand-600 shadow-sm"
              : "text-slate-600 dark:text-slate-300 hover:text-slate-900",
          )}
        >
          <User className="h-4 w-4" />
          {t("Соискатель", "Candidate")}
        </Button>
        <Button
          variant="plain"
          size="auto"
          type="button"
          disabled={busy || !!step}
          aria-pressed={portalSide === "EMPLOYER"}
          onClick={() => {
            form.setValue("portalSide", "EMPLOYER");
          }}
          className={cn(
            "flex items-center justify-center gap-1 rounded-lg py-2 text-xs sm:text-sm font-medium transition",
            portalSide === "EMPLOYER"
              ? "bg-white dark:bg-slate-900 text-brand-600 shadow-sm"
              : "text-slate-600 dark:text-slate-300 hover:text-slate-900",
          )}
        >
          <Building2 className="h-4 w-4" />
          {t("Работодатель", "Employer")}
        </Button>
      </div>

      <form onSubmit={onSubmit} className="mt-5 space-y-4">
        {step ? (
          <div className="space-y-3">
            {verify ? (
              <>
                <p className="text-sm break-words">
                  Отправили новый код на {form.getValues("identifier")}.
                  Используйте последнее сообщение.
                </p>
                <Label htmlFor="login-verification-code">
                  {step === "emailVerification"
                    ? "Код из письма"
                    : "Код из СМС"}
                </Label>
                <Input
                  id="login-verification-code"
                  autoComplete="one-time-code"
                  inputMode="numeric"
                  pattern="[0-9]{6}"
                  required
                  value={code}
                  onChange={(event) => setCode(event.target.value)}
                />
              </>
            ) : (
              <p>
                {step === "consent"
                  ? "Разрешить Careeria доступ к профилю, почте и телефону?"
                  : "Отложить настройку дополнительной защиты входа?"}
              </p>
            )}
            <Button
              type="button"
              variant="outline"
              disabled={busy}
              onClick={() => {
                setServerError(null);
                setStep("");
                setCode("");
              }}
            >
              {verify ? "Сменить аккаунт" : "Назад"}
            </Button>
            {verify && form.getValues("password") && (
              <Button
                type="button"
                disabled={busy}
                variant="link"
                onClick={() => void submit("login", form.getValues())}
              >
                Отправить код ещё раз
              </Button>
            )}
          </div>
        ) : (
          <>
            <div>
              <Label
                htmlFor={standalone ? "login-identifier" : "modal-identifier"}
                className="block text-xs font-semibold text-slate-700 dark:text-slate-300"
              >
                {t("Электронная почта или телефон", "Email or E.164 phone")}
              </Label>
              <div className="relative mt-1.5">
                <Mail className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
                <Input
                  id={standalone ? "login-identifier" : "modal-identifier"}
                  type="text"
                  autoComplete="username"
                  {...form.register("identifier")}
                  placeholder="dmitry.sokolov@mail.ru"
                  className="h-10 pl-10 pr-10"
                />
              </div>
              {form.formState.errors.identifier && (
                <p className="mt-1 text-xs text-rose-600">
                  {form.formState.errors.identifier.message}
                </p>
              )}
            </div>

            <div>
              <div className="flex items-center justify-between">
                <Label
                  htmlFor={standalone ? "login-password" : "modal-password"}
                  className="block text-xs font-semibold text-slate-700 dark:text-slate-300"
                >
                  {t("Пароль", "Password")}
                </Label>
                <Button
                  variant="link"
                  size="auto"
                  type="button"
                  onClick={() =>
                    notify(
                      "Код восстановления OTP будет отправлен на подтверждённый контакт (Identity Service)",
                      "info",
                    )
                  }
                  className="text-xs font-medium text-brand-600 hover:underline"
                >
                  {t("Забыли пароль?", "Forgot password?")}
                </Button>
              </div>
              <div className="relative mt-1.5">
                <Lock className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
                <Input
                  id={standalone ? "login-password" : "modal-password"}
                  type={showPassword ? "text" : "password"}
                  autoComplete="current-password"
                  {...form.register("password")}
                  className="h-10 pl-10 pr-10"
                />
                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  aria-label={
                    showPassword
                      ? t("Скрыть пароль", "Hide password")
                      : t("Показать пароль", "Show password")
                  }
                  onClick={() => setShowPassword((p) => !p)}
                  className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600"
                >
                  {showPassword ? (
                    <EyeOff className="h-4 w-4" />
                  ) : (
                    <Eye className="h-4 w-4" />
                  )}
                </Button>
              </div>
              {form.formState.errors.password && (
                <p className="mt-1 text-xs text-rose-600">
                  {form.formState.errors.password.message}
                </p>
              )}
            </div>

            <Label className="flex items-center gap-2.5 text-sm text-slate-600 dark:text-slate-300 cursor-pointer select-none">
              <Controller
                name="rememberMe"
                control={form.control}
                render={({ field }) => (
                  <Checkbox
                    checked={field.value}
                    onCheckedChange={field.onChange}
                    ref={field.ref}
                    onBlur={field.onBlur}
                  />
                )}
              />
              {t("Запомнить меня", "Remember me")}
            </Label>
          </>
        )}
        {serverError && (
          <div
            role="alert"
            className="rounded-xl bg-rose-50 dark:bg-rose-950/50 border border-rose-200 dark:border-rose-800 px-3.5 py-2.5 text-xs text-rose-700 dark:text-rose-300"
          >
            {serverError}
            {cookieIssue && <CookieRecovery />}
          </div>
        )}

        <Button type="submit" disabled={busy} className="h-10 w-full">
          {busy
            ? "Проверка учётных данных..."
            : step
              ? "Подтвердить"
              : t("Войти в систему", "Sign in")}
          <ArrowRight className="h-4 w-4" />
        </Button>
      </form>
      {session.data?.googleEnabled && !step && portalSide === "CANDIDATE" && (
        <div className="mt-3">
          <LegalAcceptance accepted={accepted} onChange={setAccepted} />
          {google && accepted ? (
            <GoogleButton
              onCredential={(credential) =>
                void submit("continue", { credential })
              }
              onError={() => {
                setGoogle(false);
                setServerError("Не удалось загрузить вход через Google");
              }}
            />
          ) : (
            <Button
              variant="outline"
              className="w-full"
              disabled={busy || !accepted}
              onClick={() => setGoogle(true)}
            >
              Войти через Google
            </Button>
          )}
        </div>
      )}

      <p className="mt-4 text-center text-xs text-slate-500 dark:text-slate-400">
        {t("Нет учетной записи?", "Don't have an account?")}{" "}
        <Link
          href={
            portalSide === "EMPLOYER" ? "/register?role=company" : "/register"
          }
          onClick={closeAuthModal}
          className="font-semibold text-brand-600 hover:underline"
        >
          {t("Зарегистрироваться", "Create account")}
        </Link>
      </p>
    </div>
  );
}

export function AuthModal() {
  const { authModalOpen, closeAuthModal } = useAppUi();
  return (
    <Dialog
      open={authModalOpen}
      onOpenChange={(open) => {
        if (!open) closeAuthModal();
      }}
    >
      <DialogContent
        aria-describedby={undefined}
        className="max-h-[92dvh] w-[calc(100%-2rem)] max-w-md overflow-y-auto rounded-xl border-border p-0 sm:rounded-xl"
      >
        <AuthModalCard />
      </DialogContent>
    </Dialog>
  );
}
