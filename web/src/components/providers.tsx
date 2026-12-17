"use client";

import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import {
  QueryClient,
  QueryClientProvider,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { CheckCircle2, AlertCircle, Info, X } from "lucide-react";
import type { BffSessionResponse, UserRole } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { getRoleDefaultPath } from "@/lib/utils";
import { AuthModal } from "@/components/auth-modal";

type ThemeMode = "light" | "dark";
type LangCode = "ru" | "en";

interface ToastItem {
  id: string;
  title: string;
  kind: "success" | "error" | "info";
}

interface AppUiContextValue {
  theme: ThemeMode;
  toggleTheme: () => void;
  lang: LangCode;
  toggleLang: () => void;
  t: (ru: string, en: string) => string;
  authModalOpen: boolean;
  authDefaultSide: "CANDIDATE" | "EMPLOYER";
  openAuthModal: (side?: "CANDIDATE" | "EMPLOYER", nextUrl?: string) => void;
  closeAuthModal: () => void;
  pendingRedirectUrl: string | null;
  notify: (title: string, kind?: ToastItem["kind"]) => void;
}

const AppUiContext = createContext<AppUiContextValue | null>(null);

export function useAppUi() {
  const ctx = useContext(AppUiContext);
  if (!ctx) {
    throw new Error("useAppUi must be used inside AppProviders");
  }
  return ctx;
}

export function useSessionQuery() {
  return useQuery<BffSessionResponse>({
    queryKey: ["bff", "session"],
    queryFn: () => bffFetch<BffSessionResponse>("/api/bff/session"),
    staleTime: 30_000,
  });
}

export function usePersonaSwitch() {
  const qc = useQueryClient();
  const router = useRouter();
  const { notify } = useAppUi();

  return useMutation({
    mutationFn: (role: UserRole | "GUEST") =>
      bffFetch<{ authenticated: boolean; user: BffSessionResponse["user"] }>(
        "/api/bff/auth/persona",
        { method: "POST", json: { role } },
      ),
    onError: () =>
      notify("Войдите под учётной записью с нужными правами", "error"),
    onSuccess: async (res, role) => {
      qc.clear();
      if (role === "GUEST" || !res.user) {
        notify("Вы вышли в публичный режим гостя", "info");
        router.push("/");
      } else {
        notify(
          `Активировано рабочее место: ${res.user.displayName}`,
          "success",
        );
        router.push(getRoleDefaultPath(res.user.role));
      }
    },
  });
}

export function AppProviders({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            refetchOnWindowFocus: false,
            retry: 1,
          },
        },
      }),
  );

  const [theme, setTheme] = useState<ThemeMode>("light");
  const [lang, setLang] = useState<LangCode>("ru");
  const [authModalOpen, setAuthModalOpen] = useState(false);
  const [authDefaultSide, setAuthDefaultSide] = useState<
    "CANDIDATE" | "EMPLOYER"
  >("CANDIDATE");
  const [pendingRedirectUrl, setPendingRedirectUrl] = useState<string | null>(
    null,
  );
  const [toasts, setToasts] = useState<ToastItem[]>([]);

  useEffect(() => {
    const savedTheme = window.localStorage.getItem(
      "careeria_theme",
    ) as ThemeMode | null;
    const savedLang = window.localStorage.getItem(
      "careeria_lang",
    ) as LangCode | null;
    if (savedTheme === "dark" || savedTheme === "light") {
      setTheme(savedTheme);
      document.documentElement.classList.toggle("dark", savedTheme === "dark");
    }
    if (savedLang === "ru" || savedLang === "en") {
      setLang(savedLang);
    }
  }, []);

  const toggleTheme = useCallback(() => {
    setTheme((prev) => {
      const next = prev === "light" ? "dark" : "light";
      window.localStorage.setItem("careeria_theme", next);
      document.documentElement.classList.toggle("dark", next === "dark");
      return next;
    });
  }, []);

  const toggleLang = useCallback(() => {
    setLang((prev) => {
      const next = prev === "ru" ? "en" : "ru";
      window.localStorage.setItem("careeria_lang", next);
      return next;
    });
  }, []);

  const t = useCallback(
    (ru: string, en: string) => (lang === "en" ? en : ru),
    [lang],
  );

  const openAuthModal = useCallback(
    (side: "CANDIDATE" | "EMPLOYER" = "CANDIDATE", nextUrl?: string) => {
      setAuthDefaultSide(side);
      setPendingRedirectUrl(nextUrl ?? null);
      setAuthModalOpen(true);
    },
    [],
  );

  const closeAuthModal = useCallback(() => {
    setAuthModalOpen(false);
    setPendingRedirectUrl(null);
  }, []);

  const notify = useCallback(
    (title: string, kind: ToastItem["kind"] = "success") => {
      const id = `${Date.now()}-${Math.random()}`;
      setToasts((prev) => [...prev.slice(-3), { id, title, kind }]);
      window.setTimeout(() => {
        setToasts((prev) => prev.filter((item) => item.id !== id));
      }, 4200);
    },
    [],
  );

  const value = useMemo<AppUiContextValue>(
    () => ({
      theme,
      toggleTheme,
      lang,
      toggleLang,
      t,
      authModalOpen,
      authDefaultSide,
      openAuthModal,
      closeAuthModal,
      pendingRedirectUrl,
      notify,
    }),
    [
      theme,
      toggleTheme,
      lang,
      toggleLang,
      t,
      authModalOpen,
      authDefaultSide,
      openAuthModal,
      closeAuthModal,
      pendingRedirectUrl,
      notify,
    ],
  );

  return (
    <QueryClientProvider client={queryClient}>
      <AppUiContext.Provider value={value}>
        {children}
        <AuthModal />
        {toasts.length > 0 && (
          <div
            aria-live="polite"
            className="fixed bottom-5 right-5 z-[90] flex flex-col gap-2.5 max-w-md"
          >
            {toasts.map((item) => (
              <div
                key={item.id}
                className="flex items-center gap-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-4 py-3 shadow-elevated text-sm font-medium text-slate-800 dark:text-slate-100"
              >
                {item.kind === "success" && (
                  <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-600" />
                )}
                {item.kind === "error" && (
                  <AlertCircle className="h-4 w-4 shrink-0 text-rose-600" />
                )}
                {item.kind === "info" && (
                  <Info className="h-4 w-4 shrink-0 text-brand-600" />
                )}
                <span className="flex-1 leading-snug">{item.title}</span>
                <button
                  type="button"
                  onClick={() =>
                    setToasts((prev) =>
                      prev.filter((tItem) => tItem.id !== item.id),
                    )
                  }
                  className="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
            ))}
          </div>
        )}
      </AppUiContext.Provider>
    </QueryClientProvider>
  );
}
