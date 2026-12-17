"use client";

import React from "react";
import { PublicHeader } from "@/components/public-header";
import { AuthModalCard } from "@/components/auth-modal";

export default function LoginPage() {
  return (
    <div className="min-h-screen flex flex-col bg-[#f5f7fb] dark:bg-slate-950">
      <PublicHeader />
      <main className="flex flex-1 items-center justify-center p-4 sm:p-8">
        <AuthModalCard standalone />
      </main>
    </div>
  );
}
