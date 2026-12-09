"use client";

import React from "react";
import {
  ClipboardCheck,
  FileUser,
  MessageSquare,
  Search,
  Send,
  Settings,
  Video,
} from "lucide-react";
import {
  WorkspaceShell,
  type SidebarNavItem,
} from "@/components/workspace-shell";

const CANDIDATE_NAV: SidebarNavItem[] = [
  { href: "/", label: "Каталог вакансий", icon: Search, exact: true },
  { href: "/candidate/applications", label: "Мои отклики", icon: Send, badge: 2 },
  { href: "/candidate/profile", label: "Мой профиль и резюме", icon: FileUser },
  { href: "/candidate/assessments", label: "Тесты и задания", icon: ClipboardCheck },
  { href: "/candidate/messages", label: "Сообщения и чат", icon: MessageSquare },
  {
    href: "/interview/iv-sokolov-go",
    label: "Комната собеседования",
    icon: Video,
  },
  { href: "/candidate/settings", label: "Настройки", icon: Settings },
];

export default function CandidateWorkspaceLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <WorkspaceShell
      roleBadge="Соискатель"
      navItems={CANDIDATE_NAV}
      defaultUserName="Дмитрий Соколов"
      defaultUserRole="Соискатель"
      defaultInitials="ДС"
      topBreadcrumb={
        <span>
          Кабинет кандидата <span className="mx-1 text-slate-400">›</span>{" "}
          <strong className="text-slate-800 dark:text-slate-100">
            Личное пространство
          </strong>
        </span>
      }
      searchPlaceholder="Поиск по платформе..."
      headerRightSlot={
        <span className="hidden sm:inline-flex items-center gap-1.5 rounded-full bg-emerald-50 dark:bg-emerald-950/70 border border-emerald-200 dark:border-emerald-800 px-3 py-1 text-xs font-semibold text-emerald-700 dark:text-emerald-300">
          <span className="h-2 w-2 rounded-full bg-emerald-500" />
          Активно ищу работу
        </span>
      }
    >
      {children}
    </WorkspaceShell>
  );
}
