"use client";
import { useParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { Printer } from "lucide-react";
import { ExperienceList } from "@/features/work-history";
import { ContactCandidate } from "@/features/contact-candidate";
import { durationLabel, experienceMonths } from "@/domain/experience";
import { Skeleton } from "@/components/ui/skeleton";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { WorkspaceError } from "@/components/workspace-state";
import type { CandidateProfile } from "@/domain/types";
import { bffFetch } from "@/lib/bff-client";
import {
  WORK_FORMAT_LABELS,
  formatRubles,
  SKILL_LEVEL_LABELS,
} from "@/lib/utils";
import { useSessionQuery } from "@/components/providers";

export default function RecruiterCandidateCardPage() {
  const { id } = useParams<{ id: string }>();
  const { data: session } = useSessionQuery();
  const { data, isLoading, refetch } = useQuery<{
    candidate: CandidateProfile;
  }>({
    queryKey: [
      "bff",
      "candidates",
      id,
      session?.user?.id,
      session?.user?.companyId,
    ],
    queryFn: () => bffFetch("/api/bff/candidates/" + id),
  });
  if (isLoading) return <Skeleton className="h-52 w-full" />;
  const c = data?.candidate;
  if (!c) return <WorkspaceError retry={refetch} />;
  return (
    <div className="workspace-page [overflow-wrap:anywhere]">
      <Card className="flex flex-wrap items-center justify-between gap-5 p-5 sm:p-8">
        <div className="space-y-2">
          <h1>{c.displayName}</h1>
          {c.headline && <p className="text-lg font-medium">{c.headline}</p>}
          <p className="text-sm text-muted-foreground">
            {[
              c.location,
              ...c.preferredFormats.map((f) => WORK_FORMAT_LABELS[f]),
              c.expectedSalaryNet > 0 &&
                "от " + formatRubles(c.expectedSalaryNet),
            ]
              .filter(Boolean)
              .join(" · ")}
          </p>
        </div>
        <div className="flex flex-wrap gap-2 print:hidden">
          <ContactCandidate candidate={c} />
          <Button variant="outline" onClick={() => window.print()}>
            <Printer />
            Печать
          </Button>
        </div>
      </Card>
      {c.about && (
        <Card className="space-y-3 p-5 sm:p-6">
          <h2>О себе</h2>
          <p className="whitespace-pre-wrap text-sm leading-7">{c.about}</p>
        </Card>
      )}
      {c.experiences.length > 0 && (
        <Card className="space-y-4 p-5 sm:p-6">
          <h2>
            Опыт работы · {durationLabel(experienceMonths(c.experiences))}
          </h2>
          <ExperienceList items={c.experiences} />
        </Card>
      )}
      {c.skills.length > 0 && (
        <Card className="space-y-4 p-5 sm:p-6">
          <h2>Навыки</h2>
          <div className="flex flex-wrap gap-2">
            {c.skills.map((s) => (
              <Badge key={s.skillKey} variant="outline">
                {[s.displayName, SKILL_LEVEL_LABELS[s.selfAssessedLevel]]
                  .filter(Boolean)
                  .join(" · ")}
              </Badge>
            ))}
          </div>
        </Card>
      )}
      {c.educations.length > 0 && (
        <Card className="space-y-4 p-5 sm:p-6">
          <h2>Образование</h2>
          {c.educations.map((e) => (
            <div key={e.educationId}>
              <h3 className="font-medium">{e.institution}</h3>
              <p className="text-sm text-muted-foreground">
                {[e.degree, e.fieldOfStudy, e.program]
                  .filter(Boolean)
                  .join(" · ")}
              </p>
            </div>
          ))}
        </Card>
      )}
    </div>
  );
}
