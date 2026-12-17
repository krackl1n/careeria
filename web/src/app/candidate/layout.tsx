"use client";

import React from "react";
import {
  ClipboardCheck,
  FileUser,
  MessageSquare,
  Search,
  Send,
  Settings,
} from "lucide-react";
import {
  WorkspaceShell,
  type SidebarNavItem,
} from "@/components/workspace-shell";

const CANDIDATE_NAV: SidebarNavItem[] = [
  { href: "/", label: "Каталог вакансий", icon: Search, exact: true },
  { href: "/candidate/applications", label: "Мои отклики", icon: Send },
  { href: "/candidate/profile", label: "Мой профиль и резюме", icon: FileUser },
  {
    href: "/candidate/assessments",
    label: "Тесты и задания",
    icon: ClipboardCheck,
  },
  {
    href: "/candidate/messages",
    label: "Сообщения и чат",
    icon: MessageSquare,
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
      topBreadcrumb={
        <span>
          Кабинет кандидата <span className="mx-1 text-slate-400">›</span>{" "}
          <strong className="text-slate-800 dark:text-slate-100">
            Личное пространство
          </strong>
        </span>
      }
      searchPlaceholder="Поиск по платформе..."
    >
      {children}
    </WorkspaceShell>
  );
}
