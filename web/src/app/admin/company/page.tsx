"use client";
import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Badge } from "@/components/ui/badge";
import { Card } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Button } from "@/components/ui/button";
import { bffFetch } from "@/lib/bff-client";
import { useAppUi } from "@/components/providers";

const labels = {
  UNVERIFIED: "Компания не проверена",
  PENDING: "На проверке",
  VERIFIED: "Компания проверена",
  REJECTED: "Заявка отклонена",
};
type Profile = {
  canManage: boolean;
  name: string;
  website: string;
  description: string;
  legalName: string;
  country: string;
  registrationNumber: string;
  version: string;
  verification: keyof typeof labels;
};
export default function AdminCompanyProfilePage() {
  const qc = useQueryClient();
  const { notify } = useAppUi();
  const { data, isError } = useQuery<{ company: Profile }>({
    queryKey: ["bff", "admin"],
    queryFn: () => bffFetch("/api/bff/admin"),
  });
  const [dirty, setDirty] = useState(false);
  const mutation = useMutation({
    mutationFn: (details: FormData | null) =>
      bffFetch("/api/bff/admin", {
        method: details ? "PATCH" : "POST",
        json: {
          action: details ? "update_company_profile" : "submit_verification",
          version: data?.company.version,
          ...(details ? Object.fromEntries(details) : {}),
        },
      }),
    onSuccess: async (_, details) => {
      setDirty(false);
      await qc.invalidateQueries({ queryKey: ["bff", "admin"] });
      notify(details ? "Изменения сохранены" : "Заявка отправлена", "success");
    },
  });
  const company = data?.company;
  if (!company)
    return (
      <p>{isError ? "Не удалось загрузить компанию" : "Загружаем профиль…"}</p>
    );
  const ready =
    company.legalName && company.country && company.registrationNumber;
  return (
    <main className="mx-auto max-w-3xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">Профиль организации</h1>
        <Badge variant="outline">{labels[company.verification]}</Badge>
      </div>
      <Card className="p-6">
        <form
          key={company.version}
          onChange={() => setDirty(true)}
          onSubmit={(event) => {
            event.preventDefault();
            mutation.mutate(new FormData(event.currentTarget));
          }}
        >
          <fieldset
            disabled={!company.canManage || mutation.isPending}
            className="grid gap-4 sm:grid-cols-2"
          >
            <Label className="grid gap-2">
              Название компании
              <Input
                name="name"
                required
                maxLength={200}
                defaultValue={company.name}
              />
            </Label>
            <Label className="grid gap-2">
              Сайт
              <Input type="url" name="website" defaultValue={company.website} />
            </Label>
            <Label className="grid gap-2 sm:col-span-2">
              О компании
              <Textarea
                name="description"
                rows={4}
                defaultValue={company.description}
              />
            </Label>
            <h2 className="font-semibold sm:col-span-2">
              Реквизиты для проверки
            </h2>
            <Label className="grid gap-2 sm:col-span-2">
              Полное наименование
              <Input name="legalName" defaultValue={company.legalName} />
            </Label>
            <Label className="grid gap-2">
              Код страны
              <Input
                name="country"
                placeholder="RU"
                maxLength={2}
                pattern="[a-zA-Z]{2}"
                defaultValue={company.country}
              />
            </Label>
            <Label className="grid gap-2">
              Регистрационный номер
              <Input
                name="registrationNumber"
                defaultValue={company.registrationNumber}
              />
            </Label>
            <Button type="submit" disabled={!dirty}>
              Сохранить изменения
            </Button>
            {company.verification !== "VERIFIED" &&
              company.verification !== "PENDING" && (
                <Button
                  type="button"
                  variant="outline"
                  disabled={dirty || !ready}
                  onClick={() => mutation.mutate(null)}
                >
                  Отправить на проверку
                </Button>
              )}
          </fieldset>
          {mutation.error && (
            <p role="alert" className="mt-4 text-sm text-red-600">
              {mutation.error.message}
            </p>
          )}
        </form>
      </Card>
    </main>
  );
}
