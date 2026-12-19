"use client";
import { useSessionQuery } from "./providers";
import { PublicHeader } from "./public-header";
import Admin from "@/app/admin/layout";
import Manager from "@/app/manager/layout";
import Candidate from "@/app/candidate/layout";
import Recruiter from "@/app/recruiter/layout";
const layouts = {
  COMPANY_ADMIN: Admin,
  HIRING_MANAGER: Manager,
  CANDIDATE: Candidate,
  RECRUITER: Recruiter,
};
export function CatalogShell({ children }: { children: React.ReactNode }) {
  const { data, isPending } = useSessionQuery();
  if (isPending) return <div className="h-16 border-b" aria-busy="true" />;
  const Layout = data?.user && layouts[data.user.role];
  return Layout ? (
    <Layout>{children}</Layout>
  ) : (
    <>
      <PublicHeader />
      {children}
    </>
  );
}
