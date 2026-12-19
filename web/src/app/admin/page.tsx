"use client";
import { WorkspaceState } from "@/components/workspace-state";
import { clientId } from "@/lib/client-id";
import { Alert, AlertTitle, AlertDescription } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import {
  Table,
  TableHeader,
  TableRow,
  TableHead,
  TableBody,
  TableCell,
} from "@/components/ui/table";
import { Label } from "@/components/ui/label";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Controller } from "react-hook-form";
import { Choice } from "@/components/choice";
import { Switch } from "@/components/ui/switch";
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from "@/components/ui/dialog";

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
} from "lucide-react";
import { z } from "zod";
const inviteCompanyMemberSchema = z.object({
  identityId: z.string().trim().uuid("Проверьте идентификатор аккаунта"),
  role: z.enum(["ADMIN", "RECRUITER", "HIRING_MANAGER"]),
});
type InviteCompanyMemberValues = z.infer<typeof inviteCompanyMemberSchema>;
import type {
  AuditEventRecord,
  CompanyMember,
  CompanyMemberRole,
  CompanyProfile,
  HrisIntegrationConfig,
} from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, COMPANY_ROLE_LABELS } from "@/lib/utils";
import { useAppUi, useSessionQuery } from "@/components/providers";

export default function CompanyAdminDashboardPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const [memberSearch, setMemberSearch] = useState("");
  const { data: session } = useSessionQuery();
  const isOwner = session?.user?.companyRole === "OWNER";
  const [confirmation, setConfirmation] = useState<{
    member: CompanyMember;
    grant: boolean;
  } | null>(null);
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
      identityId: "",
      role: "RECRUITER",
    },
  });

  const inviteMutation = useMutation({
    mutationFn: (values: InviteCompanyMemberValues) =>
      bffFetch("/api/bff/admin", {
        method: "POST",
        json: {
          action: "invite_member",
          requestId: clientId(),
          ...values,
        },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      setInviteOpen(false);
      inviteForm.reset();
      notify("Приглашение отправлено", "success");
    },
    onError: (err) => {
      notify(
        err instanceof Error ? err.message : "Ошибка приглашения",
        "error",
      );
    },
  });

  const roleChangeMutation = useMutation({
    mutationFn: ({
      member,
      role = member.role,
      status,
    }: {
      member: CompanyMember;
      role?: CompanyMemberRole;
      status?: CompanyMember["status"];
    }) =>
      bffFetch(
        "/api/bff/admin",
        member.status === "INVITED"
          ? {
              json: {
                action: "revoke_invitation",
                memberId: member.memberId,
                version: member.version,
              },
            }
          : {
              method: "PATCH",
              json: {
                action:
                  role === "OWNER" && role !== member.role
                    ? "grant_ownership"
                    : "update_member_role",
                memberId: member.memberId,
                role,
                status,
                version: member.version ?? 0,
              },
            },
      ),
    onSuccess: (_, { member }) => {
      if (member.identityId === session?.user?.id) window.location.reload();
    },
    onSettled: () => {
      setConfirmation(null);
      return qc.invalidateQueries({ queryKey: ["bff", "admin"] });
    },
    onError: (err) => notify(err.message, "error"),
  });

  const syncHrisMutation = useMutation({
    onError: (err) => notify(err.message, "error"),
    mutationFn: () =>
      bffFetch("/api/bff/admin", {
        method: "POST",
        json: { action: "simulate_hris" },
      }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      await qc.invalidateQueries({ queryKey: ["bff", "applications"] });
      notify("Демонстрация завершена. Данные не отправлялись.", "success");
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

  if (!isLoading && !data)
    return (
      <Alert className="mx-auto my-6 max-w-lg">
        <AlertTitle>Не удалось загрузить данные</AlertTitle>
        <AlertDescription>
          Проверьте ссылку или обновите страницу.
        </AlertDescription>
      </Alert>
    );
  if (isLoading || !data) {
    return <Skeleton className="h-96 rounded-xl" />;
  }

  const members = data.members.filter(
    (m) =>
      !memberSearch.trim() ||
      m.fullName.toLowerCase().includes(memberSearch.toLowerCase()),
  );

  return (
    <div className="workspace-page">
      {/* Top Page Title & Security Contour Status (Fig 4.21) */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="mt-0.5 text-2xl font-semibold text-slate-900 dark:text-white">
            Панель администратора компании
          </h1>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <Badge
            variant="outline"
            className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 border border-emerald-200 dark:border-emerald-800 px-3 py-1.5 text-xs font-semibold text-emerald-700 dark:text-emerald-300"
          >
            <span className="h-2 w-2 rounded-full bg-emerald-500" />
            {isOwner ? "Владелец" : "Администратор"}
          </Badge>

          <Button
            variant="plain"
            size="auto"
            type="button"
            onClick={() => setMatrixOpen(true)}
            className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800"
          >
            <SlidersHorizontal className="h-3.5 w-3.5" />
            Права сотрудников
          </Button>

          <Button
            size="auto"
            type="button"
            disabled={!isOwner}
            onClick={() => setInviteOpen(true)}
            className="gap-1.5 px-4 py-2 text-xs"
          >
            <UserPlus className="h-3.5 w-3.5" />
            Пригласить сотрудника
          </Button>
        </div>
      </div>

      {/* Top Table Card: Сотрудники компании и роли доступа (Fig 4.21) */}
      <Card asChild className="p-4 sm:p-6 space-y-4">
        <section>
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <div className="flex flex-wrap items-center gap-2.5">
                <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                  Сотрудники компании и роли доступа
                </h2>
                <Badge
                  variant="outline"
                  className="rounded-full bg-brand-50 dark:bg-brand-950 px-2.5 py-0.5 text-xs font-semibold text-brand-700 dark:text-brand-300"
                >
                  Всего · {data.members.length}
                </Badge>
              </div>
              <p className="mt-0.5 text-xs text-slate-500">
                Управление ролями и доступом сотрудников
              </p>
            </div>

            <div className="relative w-full sm:w-64">
              <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
              <Input
                aria-label="Поиск по сотрудникам"
                type="text"
                value={memberSearch}
                onChange={(e) => setMemberSearch(e.target.value)}
                placeholder="Поиск по сотрудникам"
                className="bg-slate-50 dark:bg-slate-800 pl-8 pr-3 text-xs"
              />
            </div>
          </div>

          <div className="overflow-x-auto">
            <Table className="w-full text-left text-xs max-md:block">
              <TableHeader className="max-md:sr-only border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 text-slate-500">
                <TableRow>
                  <TableHead className="px-4 py-3 font-semibold">
                    Сотрудник
                  </TableHead>
                  <TableHead className="px-4 py-3 font-semibold">
                    Приглашение
                  </TableHead>
                  <TableHead className="px-4 py-3 font-semibold">
                    Роль в системе
                  </TableHead>

                  <TableHead className="px-4 py-3 font-semibold">
                    Статус
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody className="max-md:block divide-y divide-slate-100 dark:divide-slate-800">
                {!members.length && (
                  <TableRow>
                    <TableCell colSpan={4} className="text-center">
                      <WorkspaceState
                        kind="filter"
                        title="Сотрудники не найдены"
                        description="Проверьте имя или очистите строку поиска."
                        action={{
                          label: "Очистить поиск",
                          onClick: () => setMemberSearch(""),
                        }}
                      />
                    </TableCell>
                  </TableRow>
                )}
                {members.map((m) => (
                  <TableRow
                    key={m.memberId}
                    className="max-md:grid max-md:grid-cols-1 max-md:gap-2 max-md:py-4 max-md:[&>td]:p-0 max-md:[&>td]:[overflow-wrap:anywhere] hover:bg-slate-50/60 dark:hover:bg-slate-800/30"
                  >
                    <TableCell className="px-4 py-3.5">
                      <div className="flex items-center gap-3">
                        <div
                          className={cn(
                            "flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-xs font-semibold",
                            m.role === "OWNER" || m.role === "ADMIN"
                              ? "bg-slate-800 text-white"
                              : "bg-brand-50 dark:bg-brand-950 text-brand-700 dark:text-brand-300",
                          )}
                        >
                          {m.initials}
                        </div>
                        <div>
                          <div className="font-semibold text-slate-900 dark:text-white">
                            {m.fullName}
                          </div>
                          <div className="text-[11px] text-slate-400"></div>
                        </div>
                      </div>
                    </TableCell>
                    <TableCell className="px-4 py-3.5 text-slate-600 dark:text-slate-300">
                      {m.status === "INVITED" ? (
                        <Button
                          variant="link"
                          onClick={async () => {
                            try {
                              await navigator.clipboard.writeText(
                                data.company.companyId + "/" + m.memberId,
                              );
                              notify(
                                "Код скопирован. Передайте его получателю для ввода в настройках.",
                                "success",
                              );
                            } catch {
                              notify("Браузер запретил копирование", "error");
                            }
                          }}
                        >
                          Скопировать код
                        </Button>
                      ) : (
                        "—"
                      )}
                    </TableCell>
                    <TableCell className="px-4 py-3.5">
                      {m.status !== "ACTIVE" || !isOwner ? (
                        COMPANY_ROLE_LABELS[m.role]
                      ) : (
                        <Choice<CompanyMemberRole>
                          label={`Роль сотрудника ${m.fullName}`}
                          value={m.role}
                          onChange={(role) =>
                            role === "OWNER"
                              ? setConfirmation({ member: m, grant: true })
                              : roleChangeMutation.mutate({
                                  member: m,
                                  role,
                                })
                          }
                          options={Object.entries(COMPANY_ROLE_LABELS)
                            .filter(([role]) => role !== "OWNER" || isOwner)
                            .map(([v, label]) => ({
                              value: v as CompanyMemberRole,
                              label,
                            }))}
                          className="w-full md:w-56 text-xs"
                        />
                      )}
                    </TableCell>

                    <TableCell className="px-4 py-3.5">
                      <Badge
                        variant="outline"
                        className={cn(
                          "border-transparent",
                          m.status === "ACTIVE"
                            ? "bg-emerald-50 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-300"
                            : "bg-muted text-muted-foreground",
                        )}
                      >
                        {m.status === "ACTIVE"
                          ? "Активен"
                          : m.status === "INVITED"
                            ? "Приглашён"
                            : "Приостановлен"}
                      </Badge>
                      <div className="flex flex-wrap gap-2 mt-1 max-md:[&>button]:min-h-9">
                        <Button
                          variant="link"
                          size="auto"
                          className="text-xs"
                          disabled={roleChangeMutation.isPending || !isOwner}
                          onClick={() =>
                            roleChangeMutation.mutate({
                              member: m,
                              status:
                                m.status === "ACTIVE" ? "SUSPENDED" : "ACTIVE",
                            })
                          }
                        >
                          {m.status === "INVITED"
                            ? "Отозвать"
                            : m.status === "ACTIVE"
                              ? "Приостановить"
                              : "Восстановить"}
                        </Button>
                        {m.status === "SUSPENDED" && (
                          <Button
                            variant="link"
                            size="auto"
                            className="text-xs text-destructive"
                            disabled={m.role === "OWNER" && !isOwner}
                            onClick={() =>
                              setConfirmation({ member: m, grant: false })
                            }
                          >
                            Удалить
                          </Button>
                        )}
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-2 border-t border-slate-100 dark:border-slate-800 pt-3 text-xs text-slate-500">
            <span className="inline-flex items-center gap-1.5">
              <Info className="h-3.5 w-3.5 text-slate-400" />
              Приостановка закрывает доступ к компании и сохраняет роль
              сотрудника.
            </span>
            <Button
              variant="link"
              size="auto"
              type="button"
              onClick={() => setMatrixOpen(true)}
              className="text-brand-600 hover:underline"
            >
              Матрица доступов →
            </Button>
          </div>
        </section>
      </Card>

      {/* Bottom 2-Column Grid: 1C:ZUP HRIS Sync + User Actions Audit Log (Fig 4.21) */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        {/* Bottom Left: Связь с кадровой системой предприятия */}
        <Card
          asChild
          className="lg:col-span-6 p-4 sm:p-6 flex flex-col justify-between space-y-5"
        >
          <section>
            <div className="space-y-4">
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="flex items-start gap-2.5">
                  <ArrowLeftRight className="h-5 w-5 text-brand-600 shrink-0 mt-0.5" />
                  <div>
                    <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                      Связь с кадровой системой предприятия
                    </h2>
                    <p className="mt-0.5 text-xs text-slate-500">
                      Двусторонняя интеграция учетных данных и кадровых
                      процессов
                    </p>
                  </div>
                </div>

                <Badge
                  variant="outline"
                  className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950 px-3 py-1 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300"
                >
                  Демонстрация обмена
                </Badge>
              </div>

              {/* 1C:ZUP Card */}
              <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4">
                <div className="flex items-center gap-3.5">
                  <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-amber-600 text-sm font-semibold text-white shadow-sm">
                    1С
                  </div>
                  <div>
                    <div className="text-xs font-semibold text-slate-900 dark:text-white">
                      {[
                        data.hrisConfig.systemName,
                        data.hrisConfig.versionLabel,
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </div>
                    <div className="mt-0.5 text-[11px] text-emerald-700 dark:text-emerald-400">
                      {data.hrisConfig.connected
                        ? "Обмен включён"
                        : "Кадровый сервис не подключён"}
                    </div>
                  </div>
                </div>

                <Button
                  variant="plain"
                  size="auto"
                  type="button"
                  onClick={() => syncHrisMutation.mutate()}
                  disabled={syncHrisMutation.isPending}
                  className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2 text-xs font-semibold hover:bg-slate-50 dark:hover:bg-slate-800 transition"
                >
                  <RefreshCw
                    className={cn(
                      "h-3.5 w-3.5 text-brand-600",
                      syncHrisMutation.isPending && "animate-spin",
                    )}
                  />
                  Проверить обмен (демо)
                </Button>
              </div>

              {/* Exchange Settings Checkboxes */}
              <div className="space-y-3">
                <div className="text-[11px] font-semibold  text-slate-400">
                  Настроенные параметры обмена
                </div>

                <Label className="flex items-start gap-3 cursor-pointer">
                  <Switch
                    checked={data.hrisConfig.exportOnOfferAccepted}
                    disabled={hrisToggleMutation.isPending}
                    onCheckedChange={(checked) =>
                      hrisToggleMutation.mutate({
                        exportOnOfferAccepted: checked,
                      })
                    }
                  />
                  <div className="text-xs">
                    <div className="font-semibold text-slate-800 dark:text-slate-100">
                      Передавать данные кандидата после принятия оффера
                    </div>
                    <div className="text-[11px] text-slate-500">
                      Автоматическое создание проекта приказа о приеме на работу
                      в учетной системе
                    </div>
                  </div>
                </Label>

                <Label className="flex items-start gap-3 cursor-pointer">
                  <Switch
                    checked={data.hrisConfig.importHireConfirmation}
                    disabled={hrisToggleMutation.isPending}
                    onCheckedChange={(checked) =>
                      hrisToggleMutation.mutate({
                        importHireConfirmation: checked,
                      })
                    }
                  />
                  <div className="text-xs">
                    <div className="font-semibold text-slate-800 dark:text-slate-100">
                      Получать подтверждение о приеме сотрудника в штат
                    </div>
                    <div className="text-[11px] text-slate-500">
                      Обновление статуса соискателя в Careeria при проведении
                      документа в 1С
                    </div>
                  </div>
                </Label>
              </div>
            </div>

            <div className="flex items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 p-3 text-[11px] text-slate-600 dark:text-slate-300">
              <span className="font-medium">
                {data.hrisConfig.simulation
                  ? `Демо · подготовлено карточек: ${data.hrisConfig.simulation.count}. Без отправки.`
                  : "Демонстрация без отправки данных в 1С"}
              </span>
              <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600" />
            </div>
          </section>
        </Card>

        {/* Bottom Right: История проверок (Fig 4.21) */}
        <Card
          asChild
          className="lg:col-span-6 p-4 sm:p-6 flex flex-col justify-between space-y-4"
        >
          <section>
            <div className="space-y-4">
              <div className="flex flex-col sm:flex-row items-start justify-between gap-2">
                <div className="flex items-start gap-2.5">
                  <History className="h-5 w-5 text-brand-600 shrink-0 mt-0.5" />
                  <div>
                    <h2 className="text-base font-semibold text-slate-900 dark:text-white">
                      История проверок
                    </h2>
                    <p className="mt-0.5 text-xs text-slate-500">
                      Заявки на проверку компании и решения по ним
                    </p>
                  </div>
                </div>

                <Link
                  href="/admin/audit"
                  className="text-xs font-semibold text-brand-600 hover:underline shrink-0"
                >
                  Все заявки
                </Link>
              </div>

              <div className="space-y-3">
                {!data.auditEvents.length && (
                  <WorkspaceState
                    compact
                    kind="file"
                    title="Заявок пока нет"
                    description="После отправки реквизитов статус проверки появится здесь."
                  />
                )}
                {data.auditEvents.slice(0, 4).map((ev) => (
                  <div
                    key={ev.id}
                    className="rounded-2xl bg-slate-50/90 dark:bg-slate-800/50 border border-slate-100 dark:border-slate-800 p-3.5 space-y-1.5"
                  >
                    <div className="flex items-center justify-between gap-2 text-xs">
                      <span className="inline-flex items-center gap-2 font-semibold text-slate-800 dark:text-slate-100">
                        <Avatar className="flex h-6 w-6 items-center justify-center rounded-full bg-brand-100 dark:bg-brand-950 text-[10px] font-semibold text-brand-700 dark:text-brand-300">
                          <AvatarFallback className="bg-transparent">
                            {ev.actorInitials}
                          </AvatarFallback>
                        </Avatar>
                        {ev.actorName}
                      </span>

                      <div className="flex items-center gap-2">
                        <Badge
                          variant="outline"
                          className={cn(
                            "rounded-md px-2 py-0.5 text-[10px] font-semibold",
                            ev.category === "APPROVAL"
                              ? "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300"
                              : "bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-300",
                          )}
                        >
                          {ev.badgeLabel}
                        </Badge>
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
                История заявок на проверку доступна владельцу организации.
              </span>
            </div>
          </section>
        </Card>
      </div>

      {/* Invite Employee Modal */}
      {confirmation && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setConfirmation(null);
          }}
        >
          <DialogContent>
            <DialogTitle>
              {confirmation.grant
                ? "Назначить владельца?"
                : "Удалить сотрудника?"}
            </DialogTitle>
            <DialogDescription>
              {confirmation.member.fullName}.{" "}
              {confirmation.grant
                ? "Сотрудник получит полный доступ к настройкам и сможет назначать других владельцев."
                : "История работы сохранится. Для возврата потребуется новое приглашение."}
            </DialogDescription>
            <DialogFooter>
              <Button variant="outline" onClick={() => setConfirmation(null)}>
                Отмена
              </Button>
              <Button
                variant={confirmation.grant ? "default" : "destructive"}
                disabled={roleChangeMutation.isPending}
                onClick={() =>
                  roleChangeMutation.mutate(
                    confirmation.grant
                      ? { member: confirmation.member, role: "OWNER" }
                      : { member: confirmation.member, status: "REMOVED" },
                  )
                }
              >
                {confirmation.grant
                  ? "Назначить владельца"
                  : "Удалить сотрудника"}
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      )}
      {inviteOpen && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setInviteOpen(false);
          }}
        >
          <DialogContent
            aria-describedby={undefined}
            className="w-[calc(100%-2rem)] max-h-[92dvh] overflow-auto max-w-md rounded-xl border-border"
          >
            <DialogTitle className="pr-6">
              Пригласить сотрудника в компанию
            </DialogTitle>

            <form
              onSubmit={inviteForm.handleSubmit((vals) =>
                inviteMutation.mutate(vals),
              )}
              className="mt-4 space-y-3"
            >
              <p className="text-sm text-muted-foreground">
                Попросите сотрудника скопировать код аккаунта из настроек. После
                создания передайте ему код из таблицы. Срок действия приглашения
                семь дней.
              </p>
              <Label htmlFor="identity-id">Код аккаунта</Label>
              <Input
                type="password"
                autoComplete="off"
                id="identity-id"
                {...inviteForm.register("identityId")}
              />
              <p role="alert">
                {inviteForm.formState.errors.identityId?.message}
              </p>
              <div>
                <div>
                  <Label className="block text-xs font-semibold mb-1">
                    Роль в системе
                  </Label>
                  <Controller
                    name="role"
                    control={inviteForm.control}
                    render={({ field }) => (
                      <Choice
                        label="Роль сотрудника"
                        value={field.value ?? ""}
                        onChange={field.onChange}
                        onBlur={field.onBlur}
                        triggerRef={field.ref}
                        options={
                          [
                            {
                              value: "RECRUITER",
                              label: "Специалист по подбору",
                            },
                            {
                              value: "HIRING_MANAGER",
                              label: "Нанимающий руководитель",
                            },
                            { value: "ADMIN", label: "Администратор компании" },
                          ] as const
                        }
                        className="min-w-0 text-xs"
                      />
                    )}
                  />
                </div>
              </div>
              <div className="flex flex-wrap justify-end gap-2 pt-2">
                <Button
                  variant="outline"
                  size="auto"
                  type="button"
                  onClick={() => setInviteOpen(false)}
                  className="px-4 py-2 text-xs"
                >
                  Отмена
                </Button>
                <Button size="auto" type="submit" className="px-4 py-2 text-xs">
                  Отправить приглашение
                </Button>
              </div>
            </form>
          </DialogContent>
        </Dialog>
      )}

      {/* OpenFGA ReBAC Matrix Modal */}
      {matrixOpen && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setMatrixOpen(false);
          }}
        >
          <DialogContent
            aria-describedby={undefined}
            className="w-[calc(100%-2rem)] max-h-[92dvh] overflow-auto max-w-2xl rounded-xl border-border"
          >
            <DialogTitle className="pr-6">
              Проектная матрица прав доступа
            </DialogTitle>
            <p className="text-sm text-muted-foreground">
              Доступ зависит от компании и роли сотрудника. Права по
              подразделениям не разграничиваются.
            </p>
            <Table className="w-full text-xs text-left border border-slate-200 dark:border-slate-800">
              <TableHeader className="bg-slate-50 dark:bg-slate-800 font-semibold">
                <TableRow>
                  <TableHead className="p-2.5">Операция / Ресурс</TableHead>
                  <TableHead className="p-2.5">RECRUITER</TableHead>
                  <TableHead className="p-2.5">HIRING_MANAGER</TableHead>
                  <TableHead className="p-2.5">OWNER / ADMIN</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody className="divide-y divide-slate-100 dark:divide-slate-800">
                <TableRow>
                  <TableCell className="p-2.5 font-medium">
                    Публикация вакансий и смена этапов отбора
                  </TableCell>
                  <TableCell className="p-2.5 text-emerald-600 font-semibold">
                    Разрешено
                  </TableCell>
                  <TableCell className="p-2.5 text-slate-400">
                    Только свой отдел
                  </TableCell>
                  <TableCell className="p-2.5 text-emerald-600 font-semibold">
                    Разрешено
                  </TableCell>
                </TableRow>
                <TableRow>
                  <TableCell className="p-2.5 font-medium">
                    Live Coding и протокол оценки
                  </TableCell>
                  <TableCell className="p-2.5 text-slate-400">
                    Просмотр
                  </TableCell>
                  <TableCell className="p-2.5 text-emerald-600 font-semibold">
                    Выставление оценок
                  </TableCell>
                  <TableCell className="p-2.5 text-slate-400">Аудит</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell className="p-2.5 font-medium">
                    Скрытые контакты соискателя
                  </TableCell>
                  <TableCell className="p-2.5 text-amber-600 font-semibold">
                    После отклика
                  </TableCell>
                  <TableCell className="p-2.5 text-slate-400">Скрыто</TableCell>
                  <TableCell className="p-2.5 text-slate-400">Скрыто</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell className="p-2.5 font-medium">
                    Управление ролями и вебхуками 1С:ЗУП
                  </TableCell>
                  <TableCell className="p-2.5 text-rose-500">
                    Запрещено
                  </TableCell>
                  <TableCell className="p-2.5 text-rose-500">
                    Запрещено
                  </TableCell>
                  <TableCell className="p-2.5 text-emerald-600 font-semibold">
                    Полный доступ
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </DialogContent>
        </Dialog>
      )}
    </div>
  );
}
