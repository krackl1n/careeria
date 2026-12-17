"use client";

import React from "react";
import {
  ArrowLeftRight,
  Building2,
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
  { href: "/admin/audit", label: "Журнал действий", icon: History },
  { href: "/candidate/settings", label: "Настройки", icon: Settings },
];

export default function AdminWorkspaceLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <WorkspaceShell
      portalSubtitle="УПРАВЛЕНИЕ"
      navItems={ADMIN_NAV}
      defaultUserName="Виктор Орлов"
      defaultUserRole="Администратор"
      defaultInitials="ВО"
      topBreadcrumb={
        <span className="inline-flex items-center gap-2 font-bold text-slate-800 dark:text-slate-100">
          <Building2 className="h-4 w-4 text-slate-500" />
          Организация: ООО «Карерия Технологии»
        </span>
      }
    >
      {children}
    </WorkspaceShell>
  );
}
