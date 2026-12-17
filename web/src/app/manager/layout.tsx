"use client";

import React from "react";
import Link from "next/link";
import {
  CheckSquare,
  ClipboardList,
  FileBadge,
  MessageSquare,
  Video,
} from "lucide-react";
import {
  WorkspaceShell,
  type SidebarNavItem,
} from "@/components/workspace-shell";

const MANAGER_NAV: SidebarNavItem[] = [
  {
    href: "/manager/approvals",
    label: "Согласование кандидатов",
    icon: CheckSquare,
  },
  {
    href: "/manager/checklists",
    label: "Шаблоны оценки",
    icon: ClipboardList,
  },
  {
    href: "/manager/calendar",
    label: "Календарь встреч",
    icon: Video,
  },
  {
    href: "/manager/offers",
    label: "Итоги оценки и офферы",
    icon: FileBadge,
  },
  {
    href: "/manager/messages",
    label: "Рабочий чат с HR",
    icon: MessageSquare,
  },
];

export default function ManagerWorkspaceLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <WorkspaceShell
      roleBadge="Руководитель"
      navItems={MANAGER_NAV}
      topBreadcrumb={
        <span>
          Кабинет интервьюера <span className="mx-1 text-slate-400">›</span>{" "}
          <strong className="text-slate-800 dark:text-slate-100">
            Собеседования
          </strong>
        </span>
      }
      headerRightSlot={
        <Link
          href="/manager/calendar"
          className="hidden sm:inline-flex items-center gap-1.5 rounded-xl bg-brand-600 hover:bg-brand-700 px-3.5 py-1.5 text-xs font-semibold text-white shadow-sm"
        >
          <Video className="h-3.5 w-3.5" />
          Календарь встреч
        </Link>
      }
    >
      {children}
    </WorkspaceShell>
  );
}
