"use client";
import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Popover, PopoverTrigger, PopoverContent } from "./ui/popover";

import React, { useState } from "react";
import { Choice } from "./choice";
import { Input } from "./ui/input";
import { Button } from "./ui/button";
import { Dialog, DialogContent, DialogTrigger, DialogTitle } from "./ui/dialog";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ChevronRight,
  Bell,
  Briefcase,
  LogOut,
  Menu,
  Moon,
  Search,
  Sun,
} from "lucide-react";
import type { InAppNotification } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import {
  cn,
  ROLE_LABELS,
  COMPANY_ROLE_LABELS,
  getRoleDefaultPath,
} from "@/lib/utils";
import { useAppUi, useSessionQuery } from "@/components/providers";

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
  defaultUserName,
  defaultUserRole,
  defaultInitials,

  searchPlaceholder,
  headerRightSlot,
  children,
}: {
  roleBadge?: string;
  portalSubtitle?: string;
  navItems: SidebarNavItem[];
  defaultUserName: string;
  defaultUserRole: string;
  defaultInitials: string;

  searchPlaceholder?: string;
  headerRightSlot?: React.ReactNode;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const qc = useQueryClient();
  const { theme, toggleTheme, notify } = useAppUi();
  const { data: session } = useSessionQuery();

  const changeWorkspace = useMutation({
    mutationFn: (json: { workspace: string } | { invitationId: string }) =>
      bffFetch<{ user: import("@/domain/types").SessionUser }>(
        "/api/bff/session",
        { json },
      ),
    onSuccess: ({ user }) =>
      window.location.assign(getRoleDefaultPath(user.role)),
    onError: (err) => {
      notify(err.message, "error");
      qc.invalidateQueries({ queryKey: ["bff", "session"] });
    },
  });
  const invitations = session?.invitations ?? [];
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [notifOpen, setNotifOpen] = useState(false);
  const [quickSearch, setQuickSearch] = useState("");

  const { data: notifData } = useQuery<{
    notifications: InAppNotification[];
    unreadCount: number;
  }>({
    queryKey: ["bff", "notifications", session?.user?.id],
    enabled: !!session?.authenticated,
    refetchInterval: notifOpen ? 10000 : false,
    queryFn: () => bffFetch("/api/bff/notifications"),
  });

  const markReadMutation = useMutation({
    mutationFn: () =>
      bffFetch("/api/bff/notifications", { method: "PATCH", json: {} }),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["bff", "notifications"] }),
  });

  const respond = useMutation({
    mutationFn: ({ id, accept }: { id: string; accept: boolean }) =>
      bffFetch("/api/bff/notifications", {
        method: "PATCH",
        json: { action: "respond", id, accept },
      }),
    onSuccess: async (_, answer) => {
      await qc.invalidateQueries({ queryKey: ["bff", "notifications"] });
      notify(
        answer.accept ? "Контакты открыты для компании" : "Запрос отклонён",
      );
    },
    onError: (error) => notify(error.message, "error"),
  });

  const logoutMutation = useMutation({
    mutationFn: () => bffFetch("/api/bff/session", { method: "DELETE" }),
    onError: (err) => notify(err.message, "error"),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["bff"] });
      notify("Сессия завершена", "info");
      router.push("/");
    },
  });

  const home = session?.user ? getRoleDefaultPath(session.user.role) : "/";
  const section = navItems
    .filter(
      (i) =>
        i.href === pathname || (!i.exact && pathname.startsWith(i.href + "/")),
    )
    .sort((a, b) => b.href.length - a.href.length)[0];
  const detail = pathname.startsWith("/vacancies/")
    ? "Вакансия"
    : pathname.startsWith("/companies/")
      ? "Компания"
      : pathname.startsWith("/recruiter/talents/")
        ? "Анкета кандидата"
        : pathname.startsWith("/candidate/applications/")
          ? "Отклик"
          : pathname.startsWith("/recruiter/vacancies/")
            ? pathname.endsWith("/new")
              ? "Новая вакансия"
              : "Редактирование вакансии"
            : undefined;
  const parent = pathname.startsWith("/vacancies/")
    ? { href: "/", label: "Каталог вакансий" }
    : section;
  const activeName = session?.user?.displayName || defaultUserName;
  const activeInitials = session?.user?.initials || defaultInitials;
  const activeRoleLabel = session?.user
    ? ROLE_LABELS[session.user.role]
    : defaultUserRole;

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
              <span className="text-base font-semibold tracking-tight text-white">
                Careeria
              </span>
              {roleBadge && (
                <Badge
                  variant="outline"
                  className="rounded-md bg-slate-700/80 px-2 py-0.5 text-[10px] font-semibold text-slate-200"
                >
                  {roleBadge}
                </Badge>
              )}
            </div>
            {portalSubtitle && (
              <div className="text-xs text-brand-300">{portalSubtitle}</div>
            )}
          </div>
        </Link>
      </div>

      {/* Navigation items */}
      <nav className="flex-1 space-y-1 overflow-y-auto px-3 py-4">
        {navItems.map((item) => {
          const Icon = item.icon;
          const isActive = item.exact
            ? pathname === item.href ||
              (item.href === "/" && pathname.startsWith("/vacancies/"))
            : pathname === item.href || pathname.startsWith(`${item.href}/`);
          return (
            <Button asChild variant="plain" size="auto" key={item.href}>
              <Link
                aria-current={isActive ? "page" : undefined}

                href={item.href}
                onClick={() => setMobileMenuOpen(false)}
                className={cn(
                  "flex items-center justify-between rounded-lg px-3 py-2 text-sm font-medium transition-colors",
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
                  <Badge
                    variant="outline"
                    className={cn(
                      "rounded-full px-2 py-0.5 text-[11px] font-semibold",
                      isActive
                        ? "bg-white/20 text-white"
                        : "bg-slate-700 text-slate-200",
                    )}
                  >
                    {item.badge}
                  </Badge>
                )}
              </Link>
            </Button>
          );
        })}
      </nav>
    </div>
  );

  return (
    <div className="flex min-h-screen bg-[#f5f7fb] dark:bg-slate-950 text-slate-900 dark:text-slate-100">
      {/* Desktop Sidebar */}
      <aside className="hidden lg:block w-64 shrink-0">
        <div className="workspace-sidebar fixed inset-y-0 left-0 z-30 w-64">
          {sidebarContent}
        </div>
      </aside>

      {/* Main Workspace Area */}
      <div className="flex flex-1 flex-col min-w-0">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between gap-3 border-b border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 px-4 sm:px-6">
          <div className="flex items-center gap-3 min-w-0">
            <Dialog open={mobileMenuOpen} onOpenChange={setMobileMenuOpen}>
              <DialogTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  className="lg:hidden"
                  aria-label="Меню"
                >
                  <Menu />
                </Button>
              </DialogTrigger>
              <DialogContent
                aria-describedby={undefined}
                className="left-0 top-0 h-dvh max-h-dvh w-72 max-w-[90vw] translate-x-0 translate-y-0 gap-0 border-none p-0 text-white sm:rounded-none"
              >
                <DialogTitle className="sr-only">Навигация</DialogTitle>
                {sidebarContent}
              </DialogContent>
            </Dialog>
            <nav aria-label="Хлебные крошки" className="min-w-0 text-sm">
              <ol className="flex items-center gap-1.5">
                <li className="hidden shrink-0 items-center gap-1.5 text-muted-foreground sm:flex">
                  <Link className="hover:underline" href={home}>
                    Мой кабинет
                  </Link>
                  <ChevronRight className="size-4" aria-hidden />
                </li>
                {detail && parent && (
                  <li className="hidden shrink-0 items-center gap-1.5 text-muted-foreground md:flex">
                    <Link className="hover:underline" href={parent.href}>
                      {parent.label}
                    </Link>
                    <ChevronRight className="size-4" aria-hidden />
                  </li>
                )}
                <li aria-current="page" className="truncate font-medium">
                  {detail || section?.label || roleBadge}
                </li>
              </ol>
            </nav>{" "}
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
                className="relative hidden md:block w-44 2xl:w-60"
              >
                <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
                <Input
                  aria-label={searchPlaceholder}
                  type="search"
                  value={quickSearch}
                  onChange={(e) => setQuickSearch(e.target.value)}
                  placeholder={searchPlaceholder}
                  className="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 py-1.5 pl-8 pr-3 text-xs text-slate-800 dark:text-slate-100 focus:border-brand-500 focus:outline-none"
                />
              </form>
            )}

            {headerRightSlot}

            <Button
              variant="plain"
              size="auto"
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
            </Button>

            <Popover
              open={notifOpen}
              onOpenChange={(open) => {
                setNotifOpen(open);
                if (open)
                  qc.invalidateQueries({ queryKey: ["bff", "session"] });
                if (open)
                  qc.invalidateQueries({ queryKey: ["bff", "notifications"] });
              }}
            >
              <PopoverTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label="Уведомления"
                  className="relative rounded-xl p-2 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
                >
                  <Bell className="h-4 w-4" />
                  {(notifData?.unreadCount ?? 0) + invitations.length > 0 && (
                    <span className="absolute right-1 top-1 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-brand-600 px-1 text-[10px] font-semibold text-white">
                      {(notifData?.unreadCount ?? 0) + invitations.length}
                    </span>
                  )}
                </Button>
              </PopoverTrigger>
              <PopoverContent
                aria-label="Центр уведомлений"
                align="end"
                collisionPadding={16}
                className="max-h-[var(--radix-popover-content-available-height)] w-96 max-w-[calc(100vw-2rem)] overflow-auto"
              >
                <div className="flex items-center justify-between pb-2.5 border-b border-slate-100 dark:border-slate-800">
                  <span className="text-sm font-semibold">
                    Центр уведомлений
                  </span>
                  <Button
                    variant="link"
                    size="auto"
                    type="button"
                    onClick={() => markReadMutation.mutate()}
                    className="text-xs font-medium text-brand-600 hover:underline"
                  >
                    Прочитать все
                  </Button>
                </div>
                <div className="mt-2 max-h-72 space-y-2 overflow-y-auto">
                  {invitations.map((i) => (
                    <div key={i.id} className="space-y-1 border-b py-2 text-sm">
                      <p className="font-medium">{i.company}</p>
                      <p>{COMPANY_ROLE_LABELS[i.role]}</p>
                      <p className="text-xs text-muted-foreground">
                        Действует до{" "}
                        {new Date(i.expiresAt).toLocaleString("ru-RU")}
                      </p>
                      <Button
                        size="sm"
                        disabled={changeWorkspace.isPending}
                        onClick={() =>
                          changeWorkspace.mutate({ invitationId: i.id })
                        }
                      >
                        Принять приглашение
                      </Button>
                    </div>
                  ))}
                  {!invitations.length &&
                  (notifData?.notifications ?? []).length === 0 ? (
                    <p className="py-4 text-center text-xs text-slate-400">
                      Новых уведомлений нет
                    </p>
                  ) : (
                    notifData?.notifications.map((n) => (
                      <div key={n.id}>
                        <Link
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
                        {n.contactRequest &&
                          (n.contactRequest.status === "pending" ? (
                            <div className="mt-2 flex flex-wrap gap-2">
                              <Button
                                size="sm"
                                disabled={respond.isPending}
                                onClick={() =>
                                  respond.mutate({ id: n.id, accept: true })
                                }
                              >
                                Открыть контакты компании
                              </Button>
                              <Button
                                variant="outline"
                                size="sm"
                                disabled={respond.isPending}
                                onClick={() =>
                                  respond.mutate({ id: n.id, accept: false })
                                }
                              >
                                Отклонить
                              </Button>
                            </div>
                          ) : (
                            <p className="mt-1 text-xs text-muted-foreground">
                              {n.contactRequest.status === "accepted"
                                ? "Доступ предоставлен"
                                : "Запрос отклонён"}
                            </p>
                          ))}
                      </div>
                    ))
                  )}
                </div>
              </PopoverContent>
            </Popover>

            <Popover>
              <PopoverTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  className="rounded-full"
                  aria-label="Меню профиля"
                >
                  <Avatar className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-600 text-xs font-semibold text-white">
                    <AvatarFallback className="bg-transparent">
                      {activeInitials}
                    </AvatarFallback>
                  </Avatar>
                </Button>
              </PopoverTrigger>
              <PopoverContent
                align="end"
                className="w-80 max-w-[calc(100vw-2rem)] p-3"
              >
                <div className="space-y-1 px-2 py-2 text-sm text-muted-foreground [overflow-wrap:anywhere]">
                  <p className="text-base font-semibold text-foreground">
                    {activeName}
                  </p>
                  <p>
                    {[activeRoleLabel, session?.user?.companyName]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                  {[
                    session?.user?.email,
                    session?.user?.phoneNumber,
                    session?.user?.city,
                  ].map((v) => v && <p key={v}>{v}</p>)}
                </div>
                {(session?.workspaces?.length ?? 0) > 1 && (
                  <div className="py-2">
                    <Choice
                      label="Рабочее пространство"
                      className="w-full text-xs"
                      options={session!.workspaces!}
                      value={session?.user?.companyId ?? "personal"}
                      onChange={(workspace) =>
                        changeWorkspace.mutate({ workspace })
                      }
                    />
                  </div>
                )}

                <div className="border-t pt-2">
                  {session?.user && (
                    <Button
                      asChild
                      variant="ghost"
                      className="w-full justify-start"
                    >
                      <Link
                        href={
                          "/" +
                          getRoleDefaultPath(session.user.role).split("/")[1] +
                          "/settings"
                        }
                      >
                        Настройки аккаунта
                      </Link>
                    </Button>
                  )}
                  <Button
                    variant="ghost"
                    className="w-full justify-start"
                    disabled={logoutMutation.isPending}
                    onClick={() => logoutMutation.mutate()}
                  >
                    <LogOut /> Выйти из аккаунта
                  </Button>
                </div>
              </PopoverContent>
            </Popover>
          </div>
        </header>

        {pathname === "/" || /^\/(companies|vacancies)(\/|$)/.test(pathname) ? (
          children
        ) : (
          <main className="w-full min-w-0 flex-1 p-4 sm:p-6 lg:p-8">
            {children}
          </main>
        )}
      </div>
    </div>
  );
}
