"use client";

import { Button } from "@/components/ui/button";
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
    label: "Заявки и чек-листы",
    icon: ClipboardList,
  },
  {
    href: "/manager/calendar",
    label: "Календарь интервью",
    icon: Video,
  },
  {
    href: "/manager/offers",
    label: "Итоги оценки и офферы",
    icon: FileBadge,
  },
  {
    href: "/recruiter/messages",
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
      defaultUserName="Алексей Волков"
      defaultUserRole="Нанимающий руководитель"
      defaultInitials="АВ"
      topBreadcrumb={
        <span>
          Кабинет интервьюера <span className="mx-1 text-slate-400">›</span>{" "}
          <strong className="text-slate-800 dark:text-slate-100">
            Отдел разработки и платформы
          </strong>
        </span>
      }
      headerRightSlot={
        <Button asChild size="auto">
          <Link
            href="/manager/calendar"
            className="hidden sm:inline-flex gap-1.5 px-3.5 py-1.5 text-xs"
          >
            <Video className="h-3.5 w-3.5" />
            Открыть календарь
          </Link>
        </Button>
      }
    >
      {children}
    </WorkspaceShell>
  );
}
