"use client";
import { useSyncExternalStore } from "react";
const event = "careeria:bookmarks";
function subscribe(notify: () => void) {
  window.addEventListener("storage", notify);
  window.addEventListener(event, notify);
  return () => {
    window.removeEventListener("storage", notify);
    window.removeEventListener(event, notify);
  };
}
function ids(raw: string) {
  try {
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed))
      return new Set<string>(parsed.filter((id) => typeof id === "string"));
  } catch {}
  return new Set<string>();
}
export function useBookmarks(user?: string) {
  const key = event + ":" + (user || "guest");
  const read = () => {
    try {
      return localStorage.getItem(key) || "[]";
    } catch {
      return "[]";
    }
  };
  const saved = ids(useSyncExternalStore(subscribe, read, () => "[]"));
  function toggle(id: string) {
    const next = ids(read());
    if (next.has(id)) next.delete(id);
    else next.add(id);
    try {
      localStorage.setItem(key, JSON.stringify([...next]));
      window.dispatchEvent(new Event(event));
      return true;
    } catch {
      return false;
    }
  }
  return { saved, toggle };
}
