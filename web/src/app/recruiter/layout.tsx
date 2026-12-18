"use client";

import { Button } from "@/components/ui/button";
import React from "react";
import { usePathname } from "next/navigation";
import { useSessionQuery } from "@/components/providers";
import { getRoleDefaultPath } from "@/lib/utils";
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
  { href: "/recruiter/settings", label: "Настройки", icon: Settings },
];

export default function RecruiterWorkspaceLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const path = usePathname();
  const { data: session } = useSessionQuery();
  if (
    path.startsWith("/recruiter/talents/") &&
    session?.user &&
    session.user.role !== "RECRUITER"
  ) {
    return (
      <main className="mx-auto max-w-6xl space-y-4 p-4">
        <Button asChild variant="outline">
          <Link href={getRoleDefaultPath(session.user.role)}>
            Вернуться в кабинет
          </Link>
        </Button>
        {children}
      </main>
    );
  }
  return (
    <WorkspaceShell
      portalSubtitle="ENTERPRISE HR"
      navItems={
        session?.user?.companyRole === "OWNER"
          ? [
              ...RECRUITER_NAV,
              { href: "/admin", label: "Управление компанией", icon: Settings },
            ]
          : RECRUITER_NAV
      }
      defaultUserName="Профиль"
      defaultUserRole="Рекрутер"
      defaultInitials=""
      topBreadcrumb={
        <span>
          Рабочее место подбора <span className="mx-1 text-slate-400">›</span>{" "}
          <strong className="text-slate-800 dark:text-slate-100">
            {session?.user?.companyName}
          </strong>
        </span>
      }
      searchPlaceholder="Поиск вакансий"
      headerRightSlot={
        <Button asChild size="sm" className="hidden sm:inline-flex">
          <Link href="/recruiter/vacancies/new">
            <Plus className="h-3.5 w-3.5" />
            Создать вакансию
          </Link>
        </Button>
      }
    >
      {children}
    </WorkspaceShell>
  );
}
