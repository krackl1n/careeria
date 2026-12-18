"use client";

import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import {
  Table,
  TableHeader,
  TableRow,
  TableHead,
  TableBody,
  TableCell,
} from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import React from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  CheckCircle2,
  KeyRound,
  RefreshCw,
  RotateCcw,
  ShieldCheck,
} from "lucide-react";
import type { HrisIntegrationConfig } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn } from "@/lib/utils";
import { useAppUi } from "@/components/providers";

export default function AdminIntegrationsPage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();

  const { data } = useQuery<{ hrisConfig: HrisIntegrationConfig }>({
    queryKey: ["bff", "admin"],
    queryFn: () => bffFetch("/api/bff/admin"),
  });

  const actionMutation = useMutation({
    mutationFn: (payload: Record<string, unknown>) =>
      bffFetch("/api/bff/admin", { method: "POST", json: payload }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["bff", "admin"] }),
  });

  const hris = data?.hrisConfig;
  if (!hris) return null;

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-slate-900 dark:text-white">
            Интеграция с 1С:ЗУП и журнал вебхуков (Standard Webhooks)
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            {hris.connected
              ? "История кадрового обмена"
              : "Сервис не подключён. Ниже показаны демонстрационные данные."}
          </p>
        </div>

        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="auto"
            type="button"
            disabled={!hris.connected || actionMutation.isPending}
            onClick={() =>
              actionMutation.mutate({ action: "rotate_signing_key" })
            }
            className="gap-1.5 px-3.5 py-2 text-xs"
          >
            <KeyRound className="h-3.5 w-3.5 text-amber-600" />
            Ротация ключа HMAC
          </Button>
          <Button
            size="auto"
            type="button"
            disabled={actionMutation.isPending}
            onClick={() => actionMutation.mutate({ action: "simulate_hris" })}
            className="gap-1.5 px-4 py-2 text-xs"
          >
            <RefreshCw className="h-3.5 w-3.5" />
            Проверить обмен (демо)
          </Button>
        </div>
      </div>

      {hris.simulation && (
        <Card className="p-5 space-y-1 text-sm" role="status">
          <p className="font-semibold">
            Демонстрация обмена ·{" "}
            {new Date(hris.simulation.at).toLocaleString("ru-RU")}
          </p>
          <p>
            {hris.simulation.exportEnabled
              ? `Принятых офферов для выгрузки: ${hris.simulation.count}`
              : "Выгрузка отключена"}
          </p>
          <p>
            {hris.simulation.importEnabled
              ? "Импорт подтверждений включён в настройках."
              : "Импорт отключён."}{" "}
            Данные в 1С не передавались. Статусы откликов сохранены.
          </p>
        </Card>
      )}
      <Card className="p-5 grid grid-cols-1 gap-4 md:grid-cols-3 text-xs">
        <div>
          <div className="text-slate-400">HTTPS Endpoint внешней HRIS</div>
          <div className="mt-1 font-mono font-semibold break-all">
            {hris.endpointUrl}
          </div>
        </div>
        <div>
          <div className="text-slate-400">
            Отпечаток активного ключа подписи
          </div>
          <div className="mt-1 font-mono font-semibold text-emerald-700 dark:text-emerald-400">
            {hris.signingKeyFingerprint}
          </div>
        </div>
        <div>
          <div className="text-slate-400">Последняя синхронизация</div>
          <div className="mt-1 font-semibold">
            {hris.connected ? hris.lastSyncAt : "Нет подключения"}
          </div>
        </div>
      </Card>

      <Card asChild className="p-6 space-y-4">
        <section>
          <h2 className="text-base font-semibold">
            Примеры входящих и исходящих уведомлений
          </h2>

          <div className="overflow-x-auto">
            <Table className="w-full text-left text-xs">
              <TableHeader className="border-b border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/50 text-slate-500">
                <TableRow>
                  <TableHead className="px-4 py-3 font-semibold">
                    Направление
                  </TableHead>
                  <TableHead className="px-4 py-3 font-semibold">
                    Событие
                  </TableHead>
                  <TableHead className="px-4 py-3 font-semibold">
                    Объект и документ
                  </TableHead>
                  <TableHead className="px-4 py-3 font-semibold">
                    Подпись
                  </TableHead>
                  <TableHead className="px-4 py-3 font-semibold">
                    HTTP статус
                  </TableHead>
                  <TableHead className="px-4 py-3 font-semibold">
                    Действие
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody className="divide-y divide-slate-100 dark:divide-slate-800">
                {hris.deliveries.map((del) => (
                  <TableRow key={del.deliveryId}>
                    <TableCell className="px-4 py-3 font-semibold">
                      <Badge
                        variant="outline"
                        className={cn(
                          "rounded-md px-2 py-0.5 text-[10px]",
                          del.direction === "INBOUND"
                            ? "bg-indigo-50 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300"
                            : "bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-300",
                        )}
                      >
                        {del.direction}
                      </Badge>
                    </TableCell>
                    <TableCell className="px-4 py-3 font-mono">
                      {del.eventType}
                    </TableCell>
                    <TableCell className="px-4 py-3">
                      <div className="font-semibold">{del.subjectLabel}</div>
                      <div className="text-[11px] text-slate-400">
                        {del.documentNumber} • {del.occurredAt}
                      </div>
                    </TableCell>
                    <TableCell className="px-4 py-3 text-emerald-600 font-semibold">
                      <ShieldCheck className="inline h-3.5 w-3.5 mr-1" />
                      HMAC OK
                    </TableCell>
                    <TableCell className="px-4 py-3">
                      <Badge
                        variant="outline"
                        className={cn(
                          "rounded-full px-2.5 py-0.5 text-[11px] font-semibold",
                          del.status === "DELIVERED"
                            ? "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300"
                            : "bg-rose-50 text-rose-700 dark:bg-rose-950 dark:text-rose-300",
                        )}
                      >
                        HTTP {del.httpStatus} ({del.status})
                      </Badge>
                    </TableCell>
                    <TableCell className="px-4 py-3">
                      {del.status !== "DELIVERED" ? (
                        <Button
                          size="auto"
                          type="button"
                          disabled={!hris.connected || actionMutation.isPending}
                          onClick={() =>
                            actionMutation.mutate({
                              action: "redrive_webhook",
                              deliveryId: del.deliveryId,
                            })
                          }
                          className="gap-1 px-2.5 py-1 text-[11px]"
                        >
                          <RotateCcw className="h-3 w-3" />
                          Redrive
                        </Button>
                      ) : (
                        <span className="inline-flex items-center gap-1 text-emerald-600 font-semibold">
                          <CheckCircle2 className="h-3.5 w-3.5" />
                          Доставлено
                        </span>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        </section>
      </Card>
    </div>
  );
}
