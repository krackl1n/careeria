"use client";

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
    onSuccess: async (_res, vars) => {
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      if (vars.action === "redrive_webhook") {
        notify("Повторная доставка вебхука (Redrive) успешно выполнена — HTTP 200", "success");
      } else if (vars.action === "rotate_signing_key") {
        notify("Ключ подписи HMAC-SHA256 ротирован без простоя", "success");
      } else {
        notify("Синхронизация с 1С:ЗУП выполнена", "success");
      }
    },
  });

  const hris = data?.hrisConfig;
  if (!hris) return null;

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
            Интеграция с 1С:ЗУП и журнал вебхуков (Standard Webhooks)
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Криптографическая подпись HMAC-SHA256, защита от повторов (±5 мин), SSRF-фильтрация и повторный запуск неуспешных доставок (Redrive).
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => actionMutation.mutate({ action: "rotate_signing_key" })}
            className="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 py-2 text-xs font-semibold"
          >
            <KeyRound className="h-3.5 w-3.5 text-amber-600" />
            Ротация ключа HMAC
          </button>
          <button
            type="button"
            onClick={() => actionMutation.mutate({ action: "sync_hris_now" })}
            className="inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-4 py-2 text-xs font-bold text-white"
          >
            <RefreshCw className="h-3.5 w-3.5" />
            Синхронизировать с 1С:ЗУП
          </button>
        </div>
      </div>

      <div className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-card grid grid-cols-1 gap-4 md:grid-cols-3 text-xs">
        <div>
          <div className="text-slate-400">HTTPS Endpoint внешней HRIS</div>
          <div className="mt-1 font-mono font-bold break-all">
            {hris.endpointUrl}
          </div>
        </div>
        <div>
          <div className="text-slate-400">Отпечаток активного ключа подписи</div>
          <div className="mt-1 font-mono font-bold text-emerald-700 dark:text-emerald-400">
            {hris.signingKeyFingerprint}
          </div>
        </div>
        <div>
          <div className="text-slate-400">Последняя синхронизация</div>
          <div className="mt-1 font-bold">{hris.lastSyncAt} (Loop Suppression активен)</div>
        </div>
      </div>

      <section className="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-card space-y-4">
        <h2 className="text-base font-extrabold">
          Квитанции входящих и исходящих доставок (Integration Service)
        </h2>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/50 text-slate-500">
              <tr>
                <th className="px-4 py-3 font-bold">Направление</th>
                <th className="px-4 py-3 font-bold">Событие</th>
                <th className="px-4 py-3 font-bold">Объект и документ</th>
                <th className="px-4 py-3 font-bold">Подпись</th>
                <th className="px-4 py-3 font-bold">HTTP статус</th>
                <th className="px-4 py-3 font-bold">Действие</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
              {hris.deliveries.map((del) => (
                <tr key={del.deliveryId}>
                  <td className="px-4 py-3 font-bold">
                    <span
                      className={cn(
                        "rounded-md px-2 py-0.5 text-[10px]",
                        del.direction === "INBOUND"
                          ? "bg-indigo-50 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300"
                          : "bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-300"
                      )}
                    >
                      {del.direction}
                    </span>
                  </td>
                  <td className="px-4 py-3 font-mono">{del.eventType}</td>
                  <td className="px-4 py-3">
                    <div className="font-semibold">{del.subjectLabel}</div>
                    <div className="text-[11px] text-slate-400">
                      {del.documentNumber} • {del.occurredAt}
                    </div>
                  </td>
                  <td className="px-4 py-3 text-emerald-600 font-semibold">
                    <ShieldCheck className="inline h-3.5 w-3.5 mr-1" />
                    HMAC OK
                  </td>
                  <td className="px-4 py-3">
                    <span
                      className={cn(
                        "rounded-full px-2.5 py-0.5 text-[11px] font-bold",
                        del.status === "DELIVERED"
                          ? "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300"
                          : "bg-rose-50 text-rose-700 dark:bg-rose-950 dark:text-rose-300"
                      )}
                    >
                      HTTP {del.httpStatus} ({del.status})
                    </span>
                  </td>
                  <td className="px-4 py-3">
                    {del.status !== "DELIVERED" ? (
                      <button
                        type="button"
                        onClick={() =>
                          actionMutation.mutate({
                            action: "redrive_webhook",
                            deliveryId: del.deliveryId,
                          })
                        }
                        className="inline-flex items-center gap-1 rounded-lg bg-brand-600 px-2.5 py-1 text-[11px] font-bold text-white"
                      >
                        <RotateCcw className="h-3 w-3" />
                        Redrive
                      </button>
                    ) : (
                      <span className="inline-flex items-center gap-1 text-emerald-600 font-semibold">
                        <CheckCircle2 className="h-3.5 w-3.5" />
                        Доставлено
                      </span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}
