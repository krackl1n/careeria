"use client";

import React from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import type { CandidateProfile, JobApplication } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { JOB_SEARCH_STATUS_LABELS } from "@/lib/utils";
import { Button } from "@/components/ui/button";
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
  const { data } = useQuery<{ profile: CandidateProfile }>({
    queryKey: ["bff", "candidates", "me"],
    queryFn: () => bffFetch("/api/bff/candidates/me"),
  });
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
      searchPlaceholder="Поиск вакансий"
      headerRightSlot={
        data && (
          <Button
            asChild
            size="sm"
            variant="secondary"
            className="hidden sm:inline-flex"
          >
            <Link href="/candidate/profile#search-status">
              {JOB_SEARCH_STATUS_LABELS[data.profile.searchStatus]}
            </Link>
          </Button>
        )
      }
    >
      {children}
    </WorkspaceShell>
  );
}
