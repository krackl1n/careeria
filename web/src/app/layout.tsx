import { CookieNotice } from "@/components/cookie-notice";
import { SiteExtras } from "@/components/site-extras";
import { LegalFooter } from "@/components/legal-footer";
import type { Metadata } from "next";
import "./globals.css";
import { AppProviders } from "@/components/providers";

export const metadata: Metadata = {
  title: "Careeria — Платформа подбора, оценки и найма персонала полного цикла",
  description:
    "Цифровая рекрутинговая платформа полного цикла Careeria: каталог вакансий, профили и резюме, этапы отбора, чаты реального времени, WebRTC видеособеседования и Live Coding.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="ru" suppressHydrationWarning>
      <body className="min-h-screen font-sans">
        <AppProviders>
          {children}
          <SiteExtras>
            <LegalFooter />
            <CookieNotice />
          </SiteExtras>
        </AppProviders>
      </body>
    </html>
  );
}
