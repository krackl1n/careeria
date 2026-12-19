"use client";

import { useSessionQuery } from "@/components/providers";
import React from "react";
import {
  ArrowLeftRight,
  Building2,
  Briefcase,
  MessageSquare,
  Kanban,
  UsersRound,
  Calendar,
  BarChart3,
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
  { href: "/admin/messages", label: "Сообщения", icon: MessageSquare },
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
      portalSubtitle="Управление компанией"
      navItems={
        data?.user?.companyRole === "OWNER"
          ? [
              {
                href: "/recruiter/pipeline",
                label: "Воронка найма",
                icon: Kanban,
              },
              {
                href: "/recruiter/talents",
                label: "База талантов",
                icon: UsersRound,
              },
              {
                href: "/recruiter/calendar",
                label: "Календарь встреч",
                icon: Calendar,
              },
              {
                href: "/recruiter/analytics",
                label: "Аналитика",
                icon: BarChart3,
              },
              {
                href: "/recruiter/vacancies",
                label: "Вакансии",
                icon: Briefcase,
              },
              ...ADMIN_NAV,
            ]
          : ADMIN_NAV
      }
      defaultUserName="Профиль"
      defaultUserRole="Администратор"
      defaultInitials=""
    >
      {children}
    </WorkspaceShell>
  );
}
