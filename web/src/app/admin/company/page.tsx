"use client";
import { WorkspaceError } from "@/components/workspace-state";
import { Progress } from "@/components/ui/progress";
import { Building2, CheckCircle2, Circle } from "lucide-react";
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
  const { data, isError, refetch } = useQuery<{ company: Profile }>({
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
  if (isError) return <WorkspaceError retry={() => refetch()} />;
  if (!company) return <p role="status">Загружаем профиль…</p>;
  const ready =
    company.legalName && company.country && company.registrationNumber;
  const parts = [
    ["Название", company.name],
    ["Сайт", company.website],
    ["Описание", company.description],
    ["Реквизиты", ready],
  ] as const;
  const completed = parts.filter(([, v]) => v).length;
  return (
    <div className="workspace-page">
      <Card className="flex flex-wrap items-center gap-5 p-6 sm:p-8">
        <div className="grid size-20 place-items-center rounded-2xl bg-brand-600 text-white">
          <Building2 size={36} />
        </div>
        <div className="min-w-0 flex-1 basis-52 [overflow-wrap:anywhere]">
          <p className="text-sm text-muted-foreground">Профиль организации</p>
          <h1 className="mt-1 text-3xl font-semibold">{company.name}</h1>
          {company.website && (
            <p className="mt-1 text-sm text-muted-foreground">
              {company.website}
            </p>
          )}
        </div>
        <Badge variant="outline">{labels[company.verification]}</Badge>
      </Card>
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_17rem]">
        <Card className="space-y-5 p-6">
          <h2 className="text-lg font-semibold">Сведения о компании</h2>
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
                <Input
                  type="url"
                  name="website"
                  defaultValue={company.website}
                />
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
        <aside className="space-y-5">
          <Card className="space-y-4 p-5">
            <h2 className="font-semibold">
              Заполнено {completed} из {parts.length}
            </h2>
            <Progress
              aria-label="Заполненность профиля компании"
              value={(completed / parts.length) * 100}
            />
            {parts.map(([name, value]) => (
              <div key={name} className="flex items-center gap-3 text-sm">
                {value ? (
                  <CheckCircle2
                    aria-label="Заполнено"
                    className="size-4 text-brand-600"
                  />
                ) : (
                  <Circle
                    aria-label="Не заполнено"
                    className="size-4 text-muted-foreground"
                  />
                )}
                {name}
              </div>
            ))}
          </Card>
          <Card className="space-y-2 p-5">
            <h2 className="font-semibold">Проверка компании</h2>
            <p className="text-sm leading-6 text-muted-foreground">
              {company.verification === "VERIFIED"
                ? "Реквизиты подтверждены."
                : company.verification === "PENDING"
                  ? "Заявка отправлена. Здесь появится результат проверки."
                  : !company.canManage
                    ? "Отправить заявку может владелец компании."
                    : !ready
                      ? "Укажите полное наименование, код страны и регистрационный номер. Сайт и описание можно добавить позже."
                      : "Сохраните изменения и отправьте реквизиты на проверку."}
            </p>
          </Card>
        </aside>
      </div>
    </div>
  );
}
