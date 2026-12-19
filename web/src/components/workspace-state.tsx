import Link from "next/link";
import {
  MessageSquarePlus,
  CalendarDays,
  BriefcaseBusiness,
  ClipboardList,
  FileText,
  Users,
  Search,
  Send,
  RefreshCw,
  CloudOff,
  GraduationCap,
  Shapes,
} from "lucide-react";
import { Button } from "./ui/button";
import { cn } from "@/lib/utils";
const icons = {
  messages: MessageSquarePlus,
  calendar: CalendarDays,
  job: BriefcaseBusiness,
  task: ClipboardList,
  file: FileText,
  people: Users,
  filter: Search,
  application: Send,
  education: GraduationCap,
  skills: Shapes,
  error: CloudOff,
};
type Action =
  { label: string; href: string } | { label: string; onClick: () => void };
export function WorkspaceState({
  kind,
  title,
  description,
  action,
  compact = false,
}: {
  kind: keyof typeof icons;
  title: string;
  description: string;
  action?: Action;
  compact?: boolean;
}) {
  const Icon = icons[kind];
  return (
    <div
      role={kind === "error" ? "alert" : undefined}
      className={cn(
        "flex w-full min-w-0 items-center gap-4 rounded-xl border",
        compact
          ? "bg-muted/40 p-4"
          : "flex-col justify-center bg-card px-5 py-12 text-center sm:py-16",
      )}
    >
      <span
        className={cn(
          "grid shrink-0 place-items-center rounded-xl bg-brand-50 text-brand-700 dark:bg-brand-950 dark:text-brand-300",
          compact ? "size-10" : "size-14",
        )}
      >
        <Icon aria-hidden size={compact ? 20 : 26} strokeWidth={1.75} />
      </span>
      <div className="min-w-0 max-w-md space-y-1 [overflow-wrap:anywhere]">
        <p className={cn("font-semibold", compact ? "text-sm" : "text-lg")}>
          {title}
        </p>
        <p className="text-sm leading-6 text-muted-foreground">{description}</p>
      </div>
      {action &&
        ("href" in action ? (
          <Button asChild>
            <Link href={action.href}>{action.label}</Link>
          </Button>
        ) : (
          <Button variant="outline" type="button" onClick={action.onClick}>
            {kind === "error" && <RefreshCw />}
            {action.label}
          </Button>
        ))}
    </div>
  );
}
export function WorkspaceError({ retry }: { retry: () => void }) {
  return (
    <WorkspaceState
      kind="error"
      title="Не удалось загрузить данные"
      description="Проверьте соединение и попробуйте ещё раз."
      action={{ label: "Повторить", onClick: retry }}
    />
  );
}
