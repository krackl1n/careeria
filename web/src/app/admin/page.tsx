"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeftRight,
  CheckCircle2,
  History,
  Info,
  RefreshCw,
  Search,
  ShieldCheck,
  SlidersHorizontal,
  UserPlus,
  X,
} from "lucide-react";
import {
  inviteCompanyMemberSchema,
  type InviteCompanyMemberValues,
} from "@/domain/schemas";
import type {
  AuditEventRecord,
  CompanyMember,
  CompanyMemberRole,
  CompanyProfile,
  HrisIntegrationConfig,
} from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, COMPANY_ROLE_LABELS } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function CompanyAdminDashboardPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [memberSearch, setMemberSearch] = useState("");
  const [inviteOpen, setInviteOpen] = useState(false);
  const [matrixOpen, setMatrixOpen] = useState(false);

  const { data, isLoading } = useQuery<{
    company: CompanyProfile;
    members: CompanyMember[];
    hrisConfig: HrisIntegrationConfig;
    auditEvents: AuditEventRecord[];
  }>({
    queryKey: ["bff", "admin"],
    queryFn: () => bffFetch("/api/bff/admin"),
  });

  const inviteForm = useForm<InviteCompanyMemberValues>({
    resolver: zodResolver(inviteCompanyMemberSchema),
    defaultValues: {
      fullName: "",
      email: "",
      department: "IT и разработка",
      role: "RECRUITER",
      accessibleDepartments: "Все открытые вакансии компании",
    },
  });

  const inviteMutation = useMutation({
    mutationFn: (values: InviteCompanyMemberValues) =>
      bffFetch("/api/bff/admin", {
        method: "POST",
        json: { action: "invite_member", ...values },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      setInviteOpen(false);
      inviteForm.reset();
      notify(
        "Сотрудник приглашён, отношения доступа синхронизированы в OpenFGA",
        "success"
      );
    },
    onError: (err) => {
      notify(err instanceof Error ? err.message : "Ошибка приглашения", "error");
    },
  });

  const roleChangeMutation = useMutation({
    mutationFn: ({
      memberId,
      role,
    }: {
      memberId: string;
      role: CompanyMemberRole;
    }) =>
      bffFetch("/api/bff/admin", {
        method: "PATCH",
        json: { action: "update_member_role", memberId, role },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      notify("Корпоративная роль сотрудника обновлена в OpenFGA", "success");
    },
    onError: (err) => {
      notify(
        err instanceof Error
          ? err.message
          : "Нельзя снять последнего активного OWNER организации",
        "error"
      );
    },
  });

  const syncHrisMutation = useMutation({
    mutationFn: () =>
      bffFetch("/api/bff/admin", {
        method: "POST",
        json: { action: "sync_hris_now" },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify(
        "Двусторонняя синхронизация с 1С:ЗУП КОРП успешно выполнена!",
        "success"
      );
    },
  });

  const hrisToggleMutation = useMutation({
    mutationFn: (patch: {
      exportOnOfferAccepted?: boolean;
      importHireConfirmation?: boolean;
    }) =>
      bffFetch("/api/bff/admin", {
        method: "PATCH",
        json: { action: "update_hris_settings", ...patch },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      notify("Параметры кадрового обмена 1С:ЗУП обновлены", "success");
    },
  });

  if (isLoading || !data) {
    return (
      <div className="h-96 animate-pulse rounded-2xl bg-white dark:bg-slate-900" />
    );
  }

  const members = data.members.filter(
    (m) =>
      !memberSearch.trim() ||
      m.fullName.toLowerCase().includes(memberSearch.toLowerCase()) ||
      m.email.toLowerCase().includes(memberSearch.toLowerCase())
  );

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      {/* Top Page Title & Security Contour Status (Fig 4.21) */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <div className="text-xs text-slate-400">
            Главная › Администрирование организации
          </div>
          <h1 className="mt-0.5 text-2xl font-extrabold text-slate-900 dark:text-white">
            Панель администратора компании
          </h1>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 px-3 py-1.5 text-xs font-bold text-emerald-700 dark:text-emerald-300">
            <span className="h-2 w-2 rounded-full bg-emerald-500" />
            Контур безопасности: Авторизован
          </span>

          <button
            type="button"
            onClick={() => setMatrixOpen(true)}
            className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800"
          >
            <SlidersHorizontal className="h-3.5 w-3.5" />
            Параметры безопасности
          </button>

          <button
            type="button"
            onClick={() => setInviteOpen(true)}
            className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2 text-xs font-bold text-white shadow-sm"
          >
            <UserPlus className="h-3.5 w-3.5" />
            Пригласить сотрудника
          </button>
        </div>
      </div>

      {/* Top Table Card: Сотрудники компании и роли доступа (Fig 4.21) */}
      <section className="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div className="flex items-center gap-2.5">
              <h2 className="text-base font-extrabold text-slate-900 dark:text-white">
                Сотрудники компании и роли доступа
              </h2>
              <span className="rounded-full bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 text-xs font-bold text-brand-700 dark:text-brand-300">
                Всего {data.members.length} сотрудника
              </span>
            </div>
            <p className="mt-0.5 text-xs text-slate-500">
              Управление учетными записями, уровнями доступа и правами к подразделениям
            </p>
          </div>

          <div className="relative w-full sm:w-64">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              value={memberSearch}
              onChange={(e) => setMemberSearch(e.target.value)}
              placeholder="Поиск по имени или email..."
              className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 py-2 pl-8 pr-3 text-xs"
            />
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 text-slate-500">
              <tr>
                <th className="px-4 py-3 font-bold">Сотрудник</th>
                <th className="px-4 py-3 font-bold">Электронная почта</th>
                <th className="px-4 py-3 font-bold">Роль в системе</th>
                <th className="px-4 py-3 font-bold">Доступные подразделения</th>
                <th className="px-4 py-3 font-bold">Статус</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
              {members.map((m) => (
                <tr key={m.memberId} className="hover:bg-slate-50/60 dark:hover:bg-slate-800/30">
                  <td className="px-4 py-3.5">
                    <div className="flex items-center gap-3">
                      <div
                        className={cn(
                          "flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-xs font-bold",
                          m.role === "OWNER" || m.role === "ADMIN"
                            ? "bg-slate-800 text-white"
                            : "bg-brand-50 dark:bg-brand-950 text-brand-700 dark:text-brand-300"
                        )}
                      >
                        {m.initials}
                      </div>
                      <div>
                        <div className="font-bold text-slate-900 dark:text-white">
                          {m.fullName}
                        </div>
                        <div className="text-[11px] text-slate-400">
                          {m.department}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td className="px-4 py-3.5 text-slate-600 dark:text-slate-300">
                    {m.email}
                  </td>
                  <td className="px-4 py-3.5">
                    <select
                      value={m.role}
                      onChange={(e) =>
                        roleChangeMutation.mutate({
                          memberId: m.memberId,
                          role: e.target.value as CompanyMemberRole,
                        })
                      }
                      className={cn(
                        "rounded-lg px-2.5 py-1 text-xs font-bold focus:outline-none",
                        m.role === "OWNER" || m.role === "ADMIN"
                          ? "bg-slate-800 text-white"
                          : "bg-brand-50 dark:bg-brand-950 text-brand-700 dark:text-brand-300"
                      )}
                    >
                      {Object.entries(COMPANY_ROLE_LABELS).map(([k, lbl]) => (
                        <option
                          key={k}
                          value={k}
                          className="bg-white text-slate-900"
                        >
                          {lbl}
                        </option>
                      ))}
                    </select>
                  </td>
                  <td className="px-4 py-3.5 text-slate-700 dark:text-slate-300 font-medium">
                    {m.accessibleDepartments}
                  </td>
                  <td className="px-4 py-3.5">
                    <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 dark:bg-emerald-950 px-2.5 py-0.5 text-[11px] font-bold text-emerald-700 dark:text-emerald-300">
                      • Активен
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2 border-t border-slate-100 dark:border-slate-800 pt-3 text-xs text-slate-500">
          <span className="inline-flex items-center gap-1.5">
            <Info className="h-3.5 w-3.5 text-slate-400" />
            Роли разграничивают доступ к персональным данным соискателей в соответствии с регламентом компании (OpenFGA ReBAC)
          </span>
          <button
            type="button"
            onClick={() => setMatrixOpen(true)}
            className="font-bold text-brand-600 hover:underline"
          >
            Матрица доступов →
          </button>
        </div>
      </section>

      {/* Bottom 2-Column Grid: 1C:ZUP HRIS Sync + User Actions Audit Log (Fig 4.21) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Bottom Left: Связь с кадровой системой предприятия */}
        <section className="lg:col-span-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card flex flex-col justify-between space-y-5">
          <div className="space-y-4">
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div className="flex items-start gap-2.5">
                <ArrowLeftRight className="h-5 w-5 text-brand-600 shrink-0 mt-0.5" />
                <div>
                  <h2 className="text-base font-extrabold text-slate-900 dark:text-white">
                    Связь с кадровой системой предприятия
                  </h2>
                  <p className="mt-0.5 text-xs text-slate-500">
                    Двусторонняя интеграция учетных данных и кадровых процессов
                  </p>
                </div>
              </div>

              <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 text-[11px] font-bold text-emerald-700 dark:text-emerald-300">
                ● Подключено • Обмен данными активен
              </span>
            </div>

            {/* 1C:ZUP Card */}
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4">
              <div className="flex items-center gap-3.5">
                <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-amber-600 text-sm font-extrabold text-white shadow-sm">
                  1С
                </div>
                <div>
                  <div className="text-xs font-extrabold text-slate-900 dark:text-white">
                    {data.hrisConfig.systemName} ({data.hrisConfig.versionLabel})
                  </div>
                  <div className="mt-0.5 text-[11px] text-emerald-700 dark:text-emerald-400">
                    ✓ Автоматическая двусторонняя синхронизация каждые{" "}
                    {data.hrisConfig.syncIntervalMinutes} минут
                  </div>
                </div>
              </div>

              <button
                type="button"
                onClick={() => syncHrisMutation.mutate()}
                disabled={syncHrisMutation.isPending}
                className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2 text-xs font-bold hover:bg-slate-50 dark:hover:bg-slate-800 transition"
              >
                <RefreshCw
                  className={cn(
                    "h-3.5 w-3.5 text-brand-600",
                    syncHrisMutation.isPending && "animate-spin"
                  )}
                />
                Синхронизировать сейчас
              </button>
            </div>

            {/* Exchange Settings Checkboxes */}
            <div className="space-y-3">
              <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400">
                Настроенные параметры обмена
              </div>

              <label className="flex items-start gap-3 cursor-pointer">
                <input
                  type="checkbox"
                  checked={data.hrisConfig.exportOnOfferAccepted}
                  onChange={(e) =>
                    hrisToggleMutation.mutate({
                      exportOnOfferAccepted: e.target.checked,
                    })
                  }
                  className="mt-0.5 h-4 w-4 rounded text-brand-600"
                />
                <div className="text-xs">
                  <div className="font-bold text-slate-800 dark:text-slate-100">
                    Передавать данные кандидата после принятия оффера
                  </div>
                  <div className="text-[11px] text-slate-500">
                    Автоматическое создание проекта приказа о приеме на работу в учетной системе
                  </div>
                </div>
              </label>

              <label className="flex items-start gap-3 cursor-pointer">
                <input
                  type="checkbox"
                  checked={data.hrisConfig.importHireConfirmation}
                  onChange={(e) =>
                    hrisToggleMutation.mutate({
                      importHireConfirmation: e.target.checked,
                    })
                  }
                  className="mt-0.5 h-4 w-4 rounded text-brand-600"
                />
                <div className="text-xs">
                  <div className="font-bold text-slate-800 dark:text-slate-100">
                    Получать подтверждение о приеме сотрудника в штат
                  </div>
                  <div className="text-[11px] text-slate-500">
                    Обновление статуса соискателя в Careeria при проведении документа в 1С
                  </div>
                </div>
              </label>
            </div>
          </div>

          <div className="flex items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3 text-[11px] text-slate-600 dark:text-slate-300">
            <span className="truncate font-medium">
              {data.hrisConfig.lastTransferredSummary}
            </span>
            <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600" />
          </div>
        </section>

        {/* Bottom Right: Журнал истории действий пользователей (Fig 4.21) */}
        <section className="lg:col-span-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card flex flex-col justify-between space-y-4">
          <div className="space-y-4">
            <div className="flex items-start justify-between gap-2">
              <div className="flex items-start gap-2.5">
                <History className="h-5 w-5 text-brand-600 shrink-0 mt-0.5" />
                <div>
                  <h2 className="text-base font-extrabold text-slate-900 dark:text-white">
                    Журнал истории действий пользователей
                  </h2>
                  <p className="mt-0.5 text-xs text-slate-500">
                    События найма и изменения статусов за последние 24 часа
                  </p>
                </div>
              </div>

              <Link
                href="/admin/audit"
                className="text-xs font-bold text-brand-600 hover:underline shrink-0"
              >
                Смотреть весь аудит ›
              </Link>
            </div>

            <div className="space-y-3">
              {data.auditEvents.slice(0, 4).map((ev) => (
                <div
                  key={ev.id}
                  className="rounded-2xl bg-slate-50/90 dark:bg-slate-800/50 border border-slate-100 dark:border-slate-800 p-3.5 space-y-1.5"
                >
                  <div className="flex items-center justify-between gap-2 text-xs">
                    <span className="inline-flex items-center gap-2 font-bold text-slate-800 dark:text-slate-100">
                      <span className="flex h-6 w-6 items-center justify-center rounded-full bg-brand-100 dark:bg-brand-950 text-[10px] font-extrabold text-brand-700 dark:text-brand-300">
                        {ev.actorInitials}
                      </span>
                      {ev.actorName}
                    </span>

                    <div className="flex items-center gap-2">
                      <span
                        className={cn(
                          "rounded-md px-2 py-0.5 text-[10px] font-bold",
                          ev.category === "APPROVAL"
                            ? "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300"
                            : "bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-300"
                        )}
                      >
                        {ev.badgeLabel}
                      </span>
                      <span className="text-[11px] text-slate-400">
                        {ev.occurredAt}
                      </span>
                    </div>
                  </div>
                  <p className="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
                    {ev.summary}
                  </p>
                </div>
              ))}
            </div>
          </div>

          <div className="flex items-center gap-2 text-[11px] text-slate-400 pt-2">
            <ShieldCheck className="h-4 w-4 text-emerald-600 shrink-0" />
            <span>
              Все действия логируются в неизменяемом журнале в соответствии с политикой безопасности организации
            </span>
          </div>
        </section>
      </div>

      {/* Invite Employee Modal */}
      {inviteOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 backdrop-blur-sm p-4">
          <div className="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-6 shadow-elevated">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold">Пригласить сотрудника в компанию</h3>
              <button
                type="button"
                onClick={() => setInviteOpen(false)}
                className="text-slate-400"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            <form
              onSubmit={inviteForm.handleSubmit((vals) =>
                inviteMutation.mutate(vals)
              )}
              className="mt-4 space-y-3"
            >
              <div>
                <label className="block text-xs font-semibold mb-1">ФИО сотрудника</label>
                <input
                  {...inviteForm.register("fullName")}
                  placeholder="Кузнецова Анна Сергеевна"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                />
                {inviteForm.formState.errors.fullName && (
                  <p className="mt-1 text-xs text-rose-600">
                    {inviteForm.formState.errors.fullName.message}
                  </p>
                )}
              </div>
              <div>
                <label className="block text-xs font-semibold mb-1">
                  Корпоративный Email
                </label>
                <input
                  type="email"
                  {...inviteForm.register("email")}
                  placeholder="a.kuznetsova@careeria.ru"
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-semibold mb-1">Подразделение</label>
                  <input
                    {...inviteForm.register("department")}
                    className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                  />
                </div>
                <div>
                  <label className="block text-xs font-semibold mb-1">Роль в системе</label>
                  <select
                    {...inviteForm.register("role")}
                    className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                  >
                    <option value="RECRUITER">Специалист по подбору</option>
                    <option value="HIRING_MANAGER">Нанимающий руководитель</option>
                    <option value="ADMIN">Администратор компании</option>
                    <option value="OWNER">Владелец (OWNER)</option>
                  </select>
                </div>
              </div>
              <div>
                <label className="block text-xs font-semibold mb-1">
                  Доступные подразделения (OpenFGA Scope)
                </label>
                <input
                  {...inviteForm.register("accessibleDepartments")}
                  className="w-full rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
                />
              </div>

              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setInviteOpen(false)}
                  className="rounded-xl border border-slate-200 px-4 py-2 text-xs font-semibold"
                >
                  Отмена
                </button>
                <button
                  type="submit"
                  className="rounded-xl bg-brand-600 px-4 py-2 text-xs font-bold text-white"
                >
                  Отправить приглашение
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* OpenFGA ReBAC Matrix Modal */}
      {matrixOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 backdrop-blur-sm p-4">
          <div className="w-full max-w-2xl rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-6 shadow-elevated space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-extrabold">
                Матрица разграничения прав доступа OpenFGA (ReBAC)
              </h3>
              <button
                type="button"
                onClick={() => setMatrixOpen(false)}
                className="text-slate-400"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <table className="w-full text-xs text-left border border-slate-200 dark:border-slate-800">
              <thead className="bg-slate-50 dark:bg-slate-800 font-bold">
                <tr>
                  <th className="p-2.5">Операция / Ресурс</th>
                  <th className="p-2.5">RECRUITER</th>
                  <th className="p-2.5">HIRING_MANAGER</th>
                  <th className="p-2.5">OWNER / ADMIN</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                <tr>
                  <td className="p-2.5 font-medium">Публикация вакансий и переходы FSM</td>
                  <td className="p-2.5 text-emerald-600 font-bold">Разрешено</td>
                  <td className="p-2.5 text-slate-400">Только свой отдел</td>
                  <td className="p-2.5 text-emerald-600 font-bold">Разрешено</td>
                </tr>
                <tr>
                  <td className="p-2.5 font-medium">Live Coding и протокол оценки</td>
                  <td className="p-2.5 text-slate-400">Просмотр</td>
                  <td className="p-2.5 text-emerald-600 font-bold">Выставление оценок</td>
                  <td className="p-2.5 text-slate-400">Аудит</td>
                </tr>
                <tr>
                  <td className="p-2.5 font-medium">Скрытые контакты соискателя (152-ФЗ)</td>
                  <td className="p-2.5 text-amber-600 font-semibold">После отклика</td>
                  <td className="p-2.5 text-slate-400">Скрыто</td>
                  <td className="p-2.5 text-slate-400">Скрыто</td>
                </tr>
                <tr>
                  <td className="p-2.5 font-medium">Управление ролями и вебхуками 1С:ЗУП</td>
                  <td className="p-2.5 text-rose-500">Запрещено</td>
                  <td className="p-2.5 text-rose-500">Запрещено</td>
                  <td className="p-2.5 text-emerald-600 font-bold">Полный доступ</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
