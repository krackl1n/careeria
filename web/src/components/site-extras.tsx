"use client";
import { usePathname } from "next/navigation";
export function SiteExtras({ children }: { children: React.ReactNode }) {
  const path = usePathname();
  return /^\/(live|interview)\//.test(path) ? null : children;
}
