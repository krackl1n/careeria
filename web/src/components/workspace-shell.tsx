"use client";

import React, { useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Bell,
  Briefcase,
  LogOut,
  Menu,
  Moon,
  Search,
  Sun,
  X,
} from "lucide-react";
import type { InAppNotification, UserRole } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { cn, ROLE_LABELS } from "@/lib/utils";
import {
  useAppUi,
  usePersonaSwitch,
  useSessionQuery,
} from "@/components/providers";

export interface SidebarNavItem {
  href: string;
  label: string;
  icon: React.ComponentType<{ className?: string }>;
  badge?: string | number;
  exact?: boolean;
}

export function WorkspaceShell({
  roleBadge,
  portalSubtitle,
  navItems,
  topBreadcrumb,
  searchPlaceholder,
  headerRightSlot,
  children,
}: {
  roleBadge?: string;
  portalSubtitle?: string;
  navItems: SidebarNavItem[];
  topBreadcrumb?: React.ReactNode;
  searchPlaceholder?: string;
  headerRightSlot?: React.ReactNode;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const qc = useQueryClient();
  const { theme, toggleTheme, notify } = useAppUi();
  const { data: session, isLoading: loading } = useSessionQuery();
  const personaSwitch = usePersonaSwitch();

  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [notifOpen, setNotifOpen] = useState(false);
  const [quickSearch, setQuickSearch] = useState("");

  const { data: notifData } = useQuery<{
    notifications: InAppNotification[];
    unreadCount: number;
  }>({
    queryKey: ["bff", "notifications", session?.user?.role],
    queryFn: () => bffFetch("/api/bff/notifications"),
    enabled: !!session?.user,
    refetchInterval: 15000,
  });

  const markReadMutation = useMutation({
    mutationFn: () =>
      bffFetch("/api/bff/notifications", { method: "PATCH", json: {} }),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["bff", "notifications"] }),
  });

  const logoutMutation = useMutation({
    mutationFn: () => bffFetch("/api/bff/session", { method: "DELETE" }),
    onSuccess: async () => {
      qc.clear();
      notify("Сессия завершена", "info");
      router.push("/");
    },
  });

  const portal = pathname.split("/")[1];
  const required: Record<string, UserRole> = {
    candidate: "CANDIDATE",
    recruiter: "RECRUITER",
    manager: "HIRING_MANAGER",
    admin: "COMPANY_ADMIN",
  };
  if (loading) return <main className="p-8">Загрузка…</main>;
  if (!session?.user || !session.roles.includes(required[portal]))
    return (
      <main className="p-8">
        Для этого раздела нужен доступ.{" "}
        <Link className="text-brand-600" href="/login">
          Войти в кабинет
        </Link>
      </main>
    );
  const activeName = session.user.displayName;
  const activeInitials = session.user.initials;
  const activeRoleLabel = ROLE_LABELS[session.user.role];

  const sidebarContent = (
    <div className="flex h-full flex-col bg-sidebar text-slate-200 select-none">
      {/* Brand header */}
      <div className="flex h-16 items-center justify-between px-5 border-b border-sidebar-border">
        <Link href="/" className="flex items-center gap-2.5">
          <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-brand-600 text-white shadow-sm">
            <Briefcase className="h-4 w-4" />
          </div>
          <div>
            <div className="flex items-center gap-2">
              <span className="text-base font-bold tracking-tight text-white">
                Careeria
              </span>
              {roleBadge && (
                <span className="rounded-md bg-slate-700/80 px-2 py-0.5 text-[10px] font-semibold text-slate-200">
                  {roleBadge}
                </span>
              )}
            </div>
            {portalSubtitle && (
              <div className="text-[10px] font-semibold uppercase tracking-wider text-brand-400">
                {portalSubtitle}
              </div>
            )}
          </div>
        </Link>
        <button
          type="button"
          onClick={() => setMobileMenuOpen(false)}
          className="lg:hidden text-slate-400 hover:text-white"
        >
          <X className="h-5 w-5" />
        </button>
      </div>

      {/* Navigation items */}
      <nav className="flex-1 space-y-1 overflow-y-auto px-3 py-4">
        {navItems.map((item) => {
          const Icon = item.icon;
          const isActive = item.exact
            ? pathname === item.href
            : pathname === item.href || pathname.startsWith(`${item.href}/`);
          return (
            <Link
              key={item.href}
              href={item.href}
              onClick={() => setMobileMenuOpen(false)}
              className={cn(
                "flex items-center justify-between rounded-xl px-3.5 py-2.5 text-sm font-medium transition",
                isActive
                  ? "bg-brand-600 text-white shadow-sm"
                  : "text-slate-300 hover:bg-sidebar-hover hover:text-white",
              )}
            >
              <span className="flex items-center gap-3">
                <Icon
                  className={cn(
                    "h-4 w-4 shrink-0",
                    isActive ? "text-white" : "text-slate-400",
                  )}
                />
                <span>{item.label}</span>
              </span>
              {item.badge !== undefined && (
                <span
                  className={cn(
                    "rounded-full px-2 py-0.5 text-[11px] font-semibold",
                    isActive
                      ? "bg-white/20 text-white"
                      : "bg-slate-700 text-slate-200",
                  )}
                >
                  {item.badge}
                </span>
              )}
            </Link>
          );
        })}
      </nav>

      {/* Bottom User Card */}
      <div className="border-t border-sidebar-border p-3">
        <div className="flex items-center justify-between rounded-xl bg-sidebar-hover/70 px-3 py-2.5">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-brand-600 text-xs font-bold text-white">
              {activeInitials}
            </div>
            <div className="min-w-0">
              <div className="truncate text-xs font-semibold text-white">
                {activeName}
              </div>
              <div className="truncate text-[11px] text-slate-400">
                {activeRoleLabel}
              </div>
            </div>
          </div>
          <button
            type="button"
            onClick={() => logoutMutation.mutate()}
            title="Выйти из аккаунта"
            className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-700 hover:text-white transition"
          >
            <LogOut className="h-4 w-4" />
          </button>
        </div>
      </div>
    </div>
  );

  return (
    <div className="flex min-h-screen bg-[#f5f7fb] dark:bg-slate-950 text-slate-900 dark:text-slate-100">
      {/* Desktop Sidebar */}
      <aside className="hidden lg:block w-64 shrink-0">
        <div className="sticky top-0 h-screen">{sidebarContent}</div>
      </aside>

      {/* Mobile Sidebar Drawer */}
      {mobileMenuOpen && (
        <div className="fixed inset-0 z-50 flex lg:hidden">
          <div
            className="fixed inset-0 bg-slate-900/60"
            onClick={() => setMobileMenuOpen(false)}
          />
          <div className="relative w-72 max-w-[85vw] h-full z-10">
            {sidebarContent}
          </div>
        </div>
      )}

      {/* Main Workspace Area */}
      <div className="flex flex-1 flex-col min-w-0">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between gap-3 border-b border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 px-4 sm:px-6">
          <div className="flex items-center gap-3 min-w-0">
            <button
              type="button"
              onClick={() => setMobileMenuOpen(true)}
              className="lg:hidden rounded-lg p-2 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              <Menu className="h-5 w-5" />
            </button>
            {topBreadcrumb && (
              <div className="truncate text-xs sm:text-sm font-medium text-slate-600 dark:text-slate-300">
                {session.user.companyName || topBreadcrumb}
              </div>
            )}
          </div>

          <div className="flex items-center gap-2.5">
            {searchPlaceholder && (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  if (quickSearch.trim()) {
                    router.push(
                      `/?q=${encodeURIComponent(quickSearch.trim())}`,
                    );
                  }
                }}
                className="relative hidden md:block w-60"
              >
                <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
                <input
                  type="text"
                  value={quickSearch}
                  onChange={(e) => setQuickSearch(e.target.value)}
                  placeholder={searchPlaceholder}
                  className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 py-1.5 pl-8 pr-3 text-xs text-slate-800 dark:text-slate-100 focus:border-brand-500 focus:outline-none"
                />
              </form>
            )}

            {session.roles.length > 1 && (
              <select
                aria-label="Рабочее место"
                value={session.user.role}
                onChange={(event) =>
                  personaSwitch.mutate(event.target.value as UserRole)
                }
                className="rounded-xl border bg-white px-2 py-2 text-xs dark:bg-slate-900"
              >
                {session.roles.map((role) => (
                  <option key={role} value={role}>
                    {ROLE_LABELS[role]}
                  </option>
                ))}
              </select>
            )}

            {headerRightSlot}

            <button
              type="button"
              onClick={toggleTheme}
              aria-label="Сменить тему"
              className="rounded-xl p-2 text-slate-500 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800"
            >
              {theme === "dark" ? (
                <Sun className="h-4 w-4 text-amber-400" />
              ) : (
                <Moon className="h-4 w-4" />
              )}
            </button>

            {/* Notifications Popover */}
            <div className="relative">
              <button
                type="button"
                onClick={() => setNotifOpen((o) => !o)}
                aria-label="Уведомления"
                className="relative rounded-xl p-2 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
              >
                <Bell className="h-4 w-4" />
                {(notifData?.unreadCount ?? 0) > 0 && (
                  <span className="absolute right-1 top-1 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-brand-600 px-1 text-[10px] font-bold text-white">
                    {notifData?.unreadCount}
                  </span>
                )}
              </button>

              {notifOpen && (
                <div className="absolute right-0 mt-2 w-80 sm:w-96 rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-4 shadow-elevated z-50">
                  <div className="flex items-center justify-between pb-2.5 border-b border-slate-100 dark:border-slate-800">
                    <span className="text-sm font-bold">Центр уведомлений</span>
                    <button
                      type="button"
                      onClick={() => markReadMutation.mutate()}
                      className="text-xs font-medium text-brand-600 hover:underline"
                    >
                      Прочитать все
                    </button>
                  </div>
                  <div className="mt-2 max-h-72 space-y-2 overflow-y-auto">
                    {(notifData?.notifications ?? []).length === 0 ? (
                      <p className="py-4 text-center text-xs text-slate-400">
                        Новых уведомлений нет
                      </p>
                    ) : (
                      notifData?.notifications.map((n) => (
                        <Link
                          key={n.id}
                          href={n.href}
                          onClick={() => setNotifOpen(false)}
                          className={cn(
                            "block rounded-xl p-2.5 text-xs transition",
                            n.read
                              ? "bg-slate-50 dark:bg-slate-800/50"
                              : "bg-brand-50/70 dark:bg-brand-950/40 border border-brand-200/70 dark:border-brand-800",
                          )}
                        >
                          <div className="flex items-center justify-between gap-2 font-semibold text-slate-800 dark:text-slate-100">
                            <span>{n.title}</span>
                            <span className="text-[10px] font-normal text-slate-400 shrink-0">
                              {n.createdAt}
                            </span>
                          </div>
                          <p className="mt-1 text-slate-600 dark:text-slate-300 leading-relaxed">
                            {n.body}
                          </p>
                        </Link>
                      ))
                    )}
                  </div>
                </div>
              )}
            </div>

            <div className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-600 text-xs font-bold text-white">
              {activeInitials}
            </div>
          </div>
        </header>

        <main className="flex-1 p-4 sm:p-6 lg:p-7">{children}</main>
      </div>
    </div>
  );
}
