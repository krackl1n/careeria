"use client";
import { Switch } from "@/components/ui/switch";
import { LegalAcceptance } from "@/components/legal-acceptance";
import { revision } from "@/domain/legal";
import { useWatch } from "react-hook-form";

import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import React, { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { ArrowRight } from "lucide-react";
import { registerFormSchema, type RegisterFormValues } from "@/domain/schemas";
import type { SessionUser } from "@/domain/types";
import { CookieRecovery } from "@/components/cookie-recovery";
import { BffClientError, bffFetch } from "@/lib/bff-client";
import { cn, getRoleDefaultPath } from "@/lib/utils";
import { PublicHeader } from "@/components/public-header";
import { useAppUi } from "@/components/providers";

export default function RegisterPage() {
  const router = useRouter();
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [cookieIssue, setCookieIssue] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const form = useForm<RegisterFormValues>({
    resolver: zodResolver(registerFormSchema),
    defaultValues: {
      role: "CANDIDATE",
      familyName: "",
      givenName: "",
      middleName: "",
      city: "",
      email: "",
      phoneNumber: "",
      companyName: "",
      password: "",
    },
  });

  React.useEffect(() => {
    if (new URLSearchParams(location.search).get("role") === "company")
      form.setValue("role", "COMPANY_ADMIN");
  }, [form]);
  const selectedRole = useWatch({ control: form.control, name: "role" });

  const [noMiddleName, setNoMiddleName] = useState(false);
  const [accepted, setAccepted] = useState(false);
  const [step, setStep] = useState("");
  const [code, setCode] = useState("");
  const verify = step === "emailVerification" || step === "phoneVerification";
  const [sending, setSending] = useState(false);
  const send = async (values: RegisterFormValues, resend = false) => {
    setSending(true);
    setCookieIssue(false);
    setErrorMsg(null);
    try {
      const res = await bffFetch<{ user: SessionUser; step?: string }>(
        step && !resend ? "/api/bff/auth/continue" : "/api/bff/auth/register",
        {
          method: "POST",
          json:
            step && !resend
              ? { code, confirm: true }
              : { ...values, termsRevision: accepted ? revision : null },
        },
      );
      if (res.step) {
        if (resend)
          notify(
            "Отправили новый код. Используйте последнее письмо.",
            "success",
          );
        setStep(res.step);
        setCode("");
        return;
      }
      setStep("");
      await qc.invalidateQueries({ queryKey: ["bff"] });
      notify(`Учётная запись ${res.user.displayName} создана!`, "success");
      router.push(getRoleDefaultPath(res.user.role));
    } catch (err) {
      setCookieIssue(
        err instanceof BffClientError && err.code === "CSRF_UNAVAILABLE",
      );
      setErrorMsg(err instanceof Error ? err.message : "Ошибка регистрации");
    } finally {
      setSending(false);
    }
  };
  const onSubmit = form.handleSubmit((values) => send(values));

  return (
    <div className="min-h-screen flex flex-col bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="flex flex-1 items-center justify-center p-4 sm:p-8">
        <div className="w-full max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-7 shadow-elevated">
          <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
            Регистрация в Careeria
          </h1>
          <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
            Создайте личный кабинет соискателя или корпоративное пространство
            работодателя
          </p>

          <div className="mt-5 grid grid-cols-2 gap-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 p-1">
            {(
              [
                { value: "CANDIDATE", label: "Соискатель" },
                { value: "COMPANY_ADMIN", label: "Компания" },
              ] as const
            ).map((opt) => (
              <Button
                variant="plain"
                size="auto"
                key={opt.value}
                disabled={!!step}
                type="button"
                onClick={() => form.setValue("role", opt.value)}
                className={cn(
                  "rounded-lg py-2 text-xs font-semibold transition",
                  selectedRole === opt.value
                    ? "bg-white dark:bg-slate-900 text-brand-600 shadow-sm"
                    : "text-slate-600 dark:text-slate-300",
                )}
              >
                {opt.label}
              </Button>
            ))}
          </div>

          <form onSubmit={onSubmit} className="mt-5 space-y-3.5">
            {step ? (
              <div className="space-y-3">
                {verify ? (
                  <>
                    <p className="text-sm break-words">
                      Введите шестизначный код, отправленный на{" "}
                      {step === "emailVerification"
                        ? form.getValues("email")
                        : form.getValues("phoneNumber")}
                      . Если запрашивали его повторно, используйте последний
                      код. До подтверждения можно начать регистрацию заново с
                      тем же адресом и новым паролем.
                    </p>
                    <Label htmlFor="verification-code">
                      {step === "emailVerification"
                        ? "Код из письма"
                        : "Код из СМС"}
                    </Label>
                    <Input
                      id="verification-code"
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
                  disabled={sending}
                  onClick={() => {
                    setErrorMsg(null);
                    setStep("");
                    setCode("");
                  }}
                >
                  {verify ? "Изменить данные" : "Назад"}
                </Button>
                {step === "emailVerification" && (
                  <Button
                    disabled={sending}
                    variant="link"
                    type="button"
                    onClick={() => void send(form.getValues(), true)}
                  >
                    Отправить код ещё раз
                  </Button>
                )}
              </div>
            ) : (
              <>
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <div>
                    <Label
                      htmlFor="field-familyName"
                      className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1"
                    >
                      Фамилия *
                    </Label>
                    <Input
                      id="field-familyName"
                      {...form.register("familyName")}
                      placeholder="Соколов"
                      className="dark:bg-slate-950 px-3.5"
                    />
                    {form.formState.errors.familyName && (
                      <p className="mt-1 text-xs text-rose-600">
                        {form.formState.errors.familyName.message}
                      </p>
                    )}
                  </div>
                  <div>
                    <Label
                      htmlFor="field-givenName"
                      className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1"
                    >
                      Имя *
                    </Label>
                    <Input
                      id="field-givenName"
                      {...form.register("givenName")}
                      placeholder="Дмитрий"
                      className="dark:bg-slate-950 px-3.5"
                    />
                    {form.formState.errors.givenName && (
                      <p className="mt-1 text-xs text-rose-600">
                        {form.formState.errors.givenName.message}
                      </p>
                    )}
                  </div>
                </div>

                <div className="space-y-2">
                  <Label htmlFor="middle-name">Отчество</Label>
                  <Input
                    id="middle-name"
                    autoComplete="additional-name"
                    maxLength={255}
                    {...form.register("middleName")}
                    disabled={noMiddleName}
                    placeholder="Если есть"
                  />
                  <label className="flex items-center gap-2 text-xs text-muted-foreground">
                    <Switch
                      checked={noMiddleName}
                      onCheckedChange={(v) => {
                        setNoMiddleName(v);
                        if (v) form.setValue("middleName", "");
                      }}
                    />
                    Нет отчества
                  </label>
                </div>
                <div className="grid gap-3 sm:grid-cols-2">
                  <div className="space-y-1">
                    <Label htmlFor="register-city">Город</Label>
                    <Input
                      autoComplete="address-level2"
                      maxLength={120}
                      id="register-city"
                      placeholder="Необязательно"
                      {...form.register("city")}
                    />
                  </div>
                  <div className="space-y-1">
                    <Label htmlFor="register-phone">Телефон для связи</Label>
                    <Input
                      autoComplete="tel"
                      type="tel"
                      id="register-phone"
                      placeholder="+7 999 123-45-67"
                      {...form.register("phoneNumber")}
                    />
                    {form.formState.errors.phoneNumber && (
                      <p className="text-xs text-red-600">
                        {form.formState.errors.phoneNumber.message}
                      </p>
                    )}
                  </div>
                </div>
                <p className="text-xs text-muted-foreground">
                  Город и телефон можно пропустить. Для входа используйте почту.
                </p>
                {selectedRole !== "CANDIDATE" && (
                  <div>
                    <Label
                      htmlFor="field-companyName"
                      className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1"
                    >
                      Наименование организации
                    </Label>
                    <Input
                      id="field-companyName"
                      {...form.register("companyName")}
                      required
                      maxLength={200}
                      placeholder="Название компании"
                      className="dark:bg-slate-950 px-3.5"
                    />
                  </div>
                )}

                <div className="grid gap-3">
                  <div>
                    <Label
                      htmlFor="field-email"
                      className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1"
                    >
                      Электронная почта *
                    </Label>
                    <Input
                      id="field-email"
                      type="email"
                      {...form.register("email")}
                      placeholder="user@careeria.ru"
                      className="dark:bg-slate-950 px-3.5"
                    />
                    {form.formState.errors.email && (
                      <p className="mt-1 text-xs text-rose-600">
                        {form.formState.errors.email.message}
                      </p>
                    )}
                  </div>
                </div>

                <div>
                  <Label
                    htmlFor="field-password"
                    className="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1"
                  >
                    Пароль (минимум 8 символов) *
                  </Label>
                  <Input
                    id="field-password"
                    type="password"
                    {...form.register("password")}
                    placeholder="••••••••••••"
                    className="dark:bg-slate-950 px-3.5"
                  />
                  {form.formState.errors.password && (
                    <p className="mt-1 text-xs text-rose-600">
                      {form.formState.errors.password.message}
                    </p>
                  )}
                </div>
              </>
            )}
            {errorMsg && (
              <div
                role="alert"
                className="rounded-xl bg-rose-50 border border-rose-200 px-3.5 py-2 text-xs text-rose-700"
              >
                {errorMsg}
                {cookieIssue && <CookieRecovery />}
              </div>
            )}

            {!step && (
              <LegalAcceptance accepted={accepted} onChange={setAccepted} />
            )}

            <Button
              size="auto"
              type="submit"
              disabled={
                sending || form.formState.isSubmitting || (!step && !accepted)
              }
              className="w-full gap-2 py-2.5 text-sm"
            >
              {step ? "Подтвердить" : "Создать учётную запись"}
              <ArrowRight className="h-4 w-4" />
            </Button>
          </form>

          <p className="mt-4 text-center text-xs text-slate-500">
            Уже зарегистрированы?{" "}
            <Link
              href={
                selectedRole === "COMPANY_ADMIN"
                  ? "/login?role=company"
                  : "/login"
              }
              className="font-semibold text-brand-600 hover:underline"
            >
              Войти в личный кабинет
            </Link>
          </p>
        </div>
      </main>
    </div>
  );
}
