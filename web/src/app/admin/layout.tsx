"use client";

import { useSessionQuery } from "@/components/providers";
import React from "react";
import {
  ArrowLeftRight,
  Building2,
  Briefcase,
  History,
  Settings,
  Users,
} from "lucide-react";
import {
  WorkspaceShell,
  type SidebarNavItem,
} from "@/components/workspace-shell";

const ADMIN_NAV: SidebarNavItem[] = [
  { href: "/admin/company", label: "Профиль компании", icon: Building2 },
  { href: "/admin", label: "Сотрудники и роли", icon: Users, exact: true },
  {
    href: "/admin/integrations",
    label: "Связь с кадровой системой",
    icon: ArrowLeftRight,
  },
  { href: "/admin/audit", label: "История проверок", icon: History },
  { href: "/admin/settings", label: "Настройки", icon: Settings },
];

export default function AdminWorkspaceLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const { data } = useSessionQuery();
  return (
    <WorkspaceShell
      portalSubtitle="УПРАВЛЕНИЕ"
      navItems={
        data?.user?.companyRole === "OWNER"
          ? [
              ...ADMIN_NAV,
              {
                href: "/recruiter/vacancies",
                label: "Вакансии",
                icon: Briefcase,
              },
            ]
          : ADMIN_NAV
      }
      defaultUserName="Профиль"
      defaultUserRole="Администратор"
      defaultInitials=""
      topBreadcrumb={
        <span className="flex min-w-0 items-center gap-2 font-semibold text-slate-800 dark:text-slate-100">
          <Building2 className="h-4 w-4 shrink-0 text-slate-500" />
          <span className="truncate">
            {data?.user?.companyName ?? "Организация"}
          </span>
        </span>
      }
    >
      {children}
    </WorkspaceShell>
  );
}
