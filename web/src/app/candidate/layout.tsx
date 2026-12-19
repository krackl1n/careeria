"use client";

import React from "react";

import { useQuery } from "@tanstack/react-query";
import type { JobApplication } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";

import {
  Building2,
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
  { href: "/companies", label: "Компании", icon: Building2 },
  { href: "/candidate/applications", label: "Мои отклики", icon: Send },
  { href: "/candidate/profile", label: "Мой профиль и резюме", icon: FileUser },
  {
    href: "/candidate/assessments",
    label: "Тесты и задания",
    icon: ClipboardCheck,
  },
  {
    href: "/candidate/messages",
    label: "Сообщения",
    icon: MessageSquare,
  },
  {
    href: "/candidate/calendar",
    label: "Календарь интервью",
    icon: Video,
  },
  { href: "/candidate/settings", label: "Настройки", icon: Settings },
];

export default function CandidateWorkspaceLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const { data: applications } = useQuery<{ applications: JobApplication[] }>({
    queryKey: ["bff", "applications", "candidate"],
    queryFn: () => bffFetch("/api/bff/applications?scope=candidate"),
  });
  return (
    <WorkspaceShell
      roleBadge="Соискатель"
      navItems={CANDIDATE_NAV.map((item) =>
        item.href === "/candidate/applications"
          ? { ...item, badge: applications?.applications.length }
          : item,
      )}
      defaultUserName="Профиль"
      defaultUserRole="Соискатель"
      defaultInitials=""
      searchPlaceholder="Поиск вакансий"
    >
      {children}
    </WorkspaceShell>
  );
}
