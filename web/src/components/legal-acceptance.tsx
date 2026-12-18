"use client";
import Link from "next/link";
import { Checkbox } from "@/components/ui/checkbox";

export function LegalAcceptance({
  accepted,
  onChange,
}: {
  accepted: boolean;
  onChange: (value: boolean) => void;
}) {
  return (
    <div className="space-y-2 text-sm leading-5">
      <label className="flex items-start gap-2">
        <Checkbox
          className="mt-0.5"
          checked={accepted}
          onCheckedChange={(v) => onChange(v === true)}
        />
        <span>
          Принимаю условия{" "}
          <Link className="underline" target="_blank" href="/legal/terms">
            пользовательского соглашения
          </Link>
        </span>
      </label>
      <p className="text-slate-600 dark:text-slate-300">
        Как используются ваши данные, описано в{" "}
        <Link className="underline" target="_blank" href="/legal/privacy">
          политике конфиденциальности
        </Link>
        .
      </p>
    </div>
  );
}
