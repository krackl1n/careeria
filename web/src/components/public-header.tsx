"use client";

import React from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Briefcase, Moon, Sun, Menu, ChevronRight } from "lucide-react";
import { cn, getRoleDefaultPath, ROLE_LABELS } from "@/lib/utils";
import { useAppUi, useSessionQuery } from "@/components/providers";
import { Button } from "./ui/button";

export function PublicHeader() {
  const pathname = usePathname();
  const { theme, toggleTheme, lang, toggleLang, t, openAuthModal } = useAppUi();
  const { data: session } = useSessionQuery();
  const [expanded, setExpanded] = React.useState(false);

  const navItems = [
    { href: "/", label: t("Каталог вакансий", "Vacancies") },
    { href: "/companies", label: t("Компании", "Companies") },
    { href: "/about", label: t("О платформе", "Platform") },
    { href: "/help", label: t("Помощь", "Help") },
    { href: "/developers", label: t("Разработчикам", "Developers") },
  ];

  const registration = !session?.authenticated && (
    <Button asChild variant="outline">
      <Link href="/register">{t("Регистрация", "Register")}</Link>
    </Button>
  );
  const navigation = navItems.map((item) => {
    const active =
      item.href === "/"
        ? pathname === "/" || pathname.startsWith("/vacancies")
        : pathname.startsWith(item.href);
    return (
      <Link
        key={item.href}
        href={item.href}
        onClick={() => setExpanded(false)}
        aria-current={active ? "page" : undefined}
        className={cn(
          "whitespace-nowrap py-2 text-sm font-medium hover:text-brand-600 dark:hover:text-brand-400",
          active
            ? "text-brand-600 dark:text-brand-400"
            : "text-muted-foreground",
        )}
      >
        {item.label}
      </Link>
    );
  });
  return (
    <header className="sticky top-0 z-40 border-b border-border bg-background">
      <div className="mx-auto flex h-16 max-w-7xl items-center justify-between gap-2 px-4 sm:px-6">
        <Link href="/" className="flex items-center gap-2 font-semibold">
          <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary text-white">
            <Briefcase className="size-5" />
          </span>
          <span>
            Careeria
            <span className="hidden text-xs font-normal text-muted-foreground xl:block">
              {t("Платформа подбора персонала", "Full-Cycle Recruitment")}
            </span>
          </span>
        </Link>
        <nav className="hidden gap-5 lg:flex">{navigation}</nav>
        <div className="flex items-center gap-1 sm:gap-2">
          <Button
            variant="ghost"
            size="icon"
            aria-label={t("Переключить тему", "Toggle theme")}
            onClick={toggleTheme}
          >
            {theme === "dark" ? <Sun /> : <Moon />}
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="hidden text-xs sm:inline-flex"
            onClick={toggleLang}
          >
            {lang.toUpperCase()}
          </Button>
          {session?.authenticated && session.user ? (
            <Button asChild>
              <Link href={getRoleDefaultPath(session.user.role)}>
                {session.user.initials}
                <span className="hidden xl:inline">
                  {ROLE_LABELS[session.user.role]}
                </span>
                <ChevronRight />
              </Link>
            </Button>
          ) : (
            <>
              <div className="hidden sm:block">{registration}</div>
              <Button
                className="px-3"
                onClick={() => {
                  setExpanded(false);
                  openAuthModal("CANDIDATE");
                }}
              >
                {t("Войти", "Sign in")}
              </Button>
            </>
          )}
          <Button
            variant="ghost"
            size="icon"
            className="xl:hidden"
            aria-label={t("Меню", "Menu")}
            aria-expanded={expanded}
            aria-controls="public-menu"
            onClick={() => setExpanded(!expanded)}
          >
            <Menu />
          </Button>
        </div>
      </div>
      <div
        id="public-menu"
        hidden={!expanded}
        className="max-h-[calc(100dvh-4rem)] overflow-auto border-t border-border p-4 xl:hidden"
        onKeyDown={(e) => {
          if (e.key === "Escape") setExpanded(false);
        }}
      >
        <nav className="mb-3 grid lg:hidden">{navigation}</nav>
        <div className="flex flex-wrap gap-2">
          <div className="flex gap-2 sm:hidden">
            <Button variant="ghost" onClick={toggleLang}>
              {lang.toUpperCase()}
            </Button>
            {registration}
          </div>
        </div>
      </div>
    </header>
  );
}
