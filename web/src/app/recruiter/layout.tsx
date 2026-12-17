"use client";

import React from "react";
import Link from "next/link";
import {
  BarChart3,
  Briefcase,
  Calendar,
  Kanban,
  MessageSquare,
  Plus,
  Settings,
  Users,
} from "lucide-react";
import {
  WorkspaceShell,
  type SidebarNavItem,
} from "@/components/workspace-shell";

const RECRUITER_NAV: SidebarNavItem[] = [
  { href: "/recruiter/vacancies", label: "Вакансии", icon: Briefcase },
  { href: "/recruiter/pipeline", label: "Воронка найма", icon: Kanban },
  { href: "/recruiter/talents", label: "База талантов", icon: Users },
  { href: "/recruiter/calendar", label: "Календарь встреч", icon: Calendar },
  { href: "/recruiter/messages", label: "Сообщения", icon: MessageSquare },
  { href: "/recruiter/analytics", label: "Аналитика", icon: BarChart3 },
  { href: "/candidate/settings", label: "Настройки", icon: Settings },
];

export default function RecruiterWorkspaceLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <WorkspaceShell
      portalSubtitle="ENTERPRISE HR"
      navItems={RECRUITER_NAV}
      defaultUserName="Елена Романова"
      defaultUserRole="Рекрутер"
      defaultInitials="ЕР"
      topBreadcrumb={
        <span>
          Рабочее место подбора <span className="mx-1 text-slate-400">›</span>{" "}
          <strong className="text-slate-800 dark:text-slate-100">
            ООО «Карерия Технологии»
          </strong>
        </span>
      }
      searchPlaceholder="Поиск кандидатов, вакансий..."
      headerRightSlot={
        <Link
          href="/recruiter/vacancies/new"
          className="hidden sm:inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-3.5 py-1.5 text-xs font-semibold text-white shadow-sm transition"
        >
          <Plus className="h-3.5 w-3.5" />
          Создать вакансию
        </Link>
      }
    >
      {children}
    </WorkspaceShell>
  );
}
