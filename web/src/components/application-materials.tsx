import { FileDown } from "lucide-react";
import type { JobApplication } from "@/domain/types";

export function ApplicationMaterials({ app }: { app: JobApplication }) {
  if (!app.resumeFilename && !app.coverLetter) return null;
  return (
    <section className="min-w-0 space-y-3 rounded-xl border bg-card p-4 text-sm">
      {app.resumeFilename && (
        <div>
          <h3 className="mb-1 font-semibold">Резюме из отклика</h3>
          {app.resumeDownloadable ? (
            <a
              className="inline-flex max-w-full items-start gap-2 text-brand-600 hover:underline dark:text-brand-400"
              href={`/api/bff/applications/${app.applicationId}/resume`}
              download
            >
              <FileDown className="mt-0.5 size-4 shrink-0" />
              <span className="break-all">{app.resumeFilename}</span>
            </a>
          ) : (
            <p className="break-all text-muted-foreground">
              {app.resumeFilename}
            </p>
          )}
        </div>
      )}
      {app.coverLetter && (
        <div>
          <h3 className="mb-1 font-semibold">Сопроводительное письмо</h3>
          <p className="max-h-44 overflow-auto whitespace-pre-wrap [overflow-wrap:anywhere]">
            {app.coverLetter}
          </p>
        </div>
      )}
    </section>
  );
}
