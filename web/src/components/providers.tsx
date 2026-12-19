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
  useQuery,
} from "@tanstack/react-query";
import { Toaster } from "./ui/sonner";
import { toast } from "sonner";
import type { BffSessionResponse } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import { AuthModal } from "@/components/auth-modal";

type ThemeMode = "light" | "dark";
type LangCode = "ru" | "en";

type ToastKind = "success" | "error" | "info";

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
  notify: (title: string, kind?: ToastKind) => void;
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
    refetchOnWindowFocus: "always",
    refetchInterval: (query) =>
      query.state.data?.authenticated ? 30000 : false,
  });
}

function usePreference<T extends string>(
  key: string,
  initial: T,
  alternative: T,
) {
  const current = React.useSyncExternalStore(
    React.useCallback((listener: () => void) => {
      window.addEventListener("storage", listener);
      return () => window.removeEventListener("storage", listener);
    }, []),
    () =>
      window.localStorage.getItem(key) === alternative ? alternative : initial,
    () => initial,
  );
  const toggle = useCallback(() => {
    window.localStorage.setItem(
      key,
      current === initial ? alternative : initial,
    );
    window.dispatchEvent(new Event("storage"));
  }, [key, current, initial, alternative]);
  return [current, toggle] as const;
}

function SessionWatch({ client }: { client: QueryClient }) {
  const { data } = useSessionQuery();
  const authenticated = React.useRef(false);
  useEffect(() => {
    const exit = () => {
      client.clear();
      window.location.replace("/");
    };
    const privateRoute =
      /^\/(candidate|recruiter|admin|manager|interview|live)(\/|$)/.test(
        window.location.pathname,
      );
    if (
      !data?.authenticated &&
      data &&
      (authenticated.current || privateRoute)
    ) {
      exit();
      return;
    }
    if (data) authenticated.current = !!data.authenticated;
    function expired() {
      if (authenticated.current || privateRoute) exit();
    }
    window.addEventListener("careeria:expired", expired);
    const timer = data?.expiresAt
      ? window.setTimeout(
          () => client.invalidateQueries({ queryKey: ["bff", "session"] }),
          Math.max(0, data.expiresAt - Date.now() + 100),
        )
      : undefined;
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener("careeria:expired", expired);
    };
  }, [client, data]);
  return null;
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

  const [theme, setTheme] = usePreference<ThemeMode>(
    "careeria_theme",
    "light",
    "dark",
  );
  const [lang, setLang] = usePreference<LangCode>("careeria_lang", "ru", "en");
  const [authModalOpen, setAuthModalOpen] = useState(false);
  const [authDefaultSide, setAuthDefaultSide] = useState<
    "CANDIDATE" | "EMPLOYER"
  >("CANDIDATE");
  const [pendingRedirectUrl, setPendingRedirectUrl] = useState<string | null>(
    null,
  );

  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
  }, [theme]);
  const toggleTheme = setTheme;
  const toggleLang = setLang;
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

  const notify = useCallback((title: string, kind: ToastKind = "success") => {
    toast[kind](title);
  }, []);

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
      <SessionWatch client={queryClient} />
      <AppUiContext.Provider value={value}>
        {children}
        <AuthModal />
        <Toaster
          theme={theme}
          closeButton
          duration={4200}
          position="bottom-right"
        />
      </AppUiContext.Provider>
    </QueryClientProvider>
  );
}
