"use client";

import { Button } from "@/components/ui/button";
import React from "react";
import Candidate from "../candidate/layout";
import Admin from "../admin/layout";
import Manager from "../manager/layout";
import { useSessionQuery } from "@/components/providers";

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
  const { data: session } = useSessionQuery();
  if (session?.user?.role === "CANDIDATE")
    return <Candidate>{children}</Candidate>;
  if (session?.user?.role === "COMPANY_ADMIN") return <Admin>{children}</Admin>;
  if (session?.user?.role === "HIRING_MANAGER")
    return <Manager>{children}</Manager>;
  return (
    <WorkspaceShell
      portalSubtitle="Подбор персонала"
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
