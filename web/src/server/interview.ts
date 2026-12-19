import type { InterviewSession, JobApplication } from "@/domain/types";

export type InterviewRow = {
  version?: string;
  id: string;
  applicationId: string;
  interviewType: string;
  status: string;
  format: string;
  scheduledStartAt: string;
  scheduledEndAt: string;
  participants: { identityId: string; role: string }[];
  feedback: { interviewerIdentityId: string; score: number }[];
};

const reviewers = new Set([
  "PARTICIPANT_ROLE_LEAD_INTERVIEWER",
  "PARTICIPANT_ROLE_INTERVIEWER",
  "PARTICIPANT_ROLE_HIRING_MANAGER",
  "PARTICIPANT_ROLE_RECRUITER",
  "PARTICIPANT_ROLE_BAR_RAISER",
]);

export function interviewSummary(
  row: InterviewRow,
  app: JobApplication,
): InterviewSession {
  const panel = row.participants
    .filter((p) => reviewers.has(p.role))
    .map((p) => p.identityId);
  return {
    interviewId: row.id,
    applicationId: app.applicationId,
    vacancyId: app.vacancyId,
    vacancyTitle: app.vacancyTitle,
    candidateId: app.candidateId,
    candidateName: app.candidateName,
    candidateInitials: app.candidateInitials,
    type: row.interviewType.replace(
      /^INTERVIEW_TYPE_/,
      "",
    ) as InterviewSession["type"],
    status: row.status.replace(
      /^INTERVIEW_STATUS_/,
      "",
    ) as InterviewSession["status"],
    format: row.format.replace(
      /^MEETING_FORMAT_/,
      "",
    ) as InterviewSession["format"],
    scheduledAt: row.scheduledStartAt,
    durationMinutes: Math.round(
      (Date.parse(row.scheduledEndAt) - Date.parse(row.scheduledStartAt)) /
        60000,
    ),
    hasReviewerFeedback:
      row.applicationId === app.applicationId &&
      row.feedback.some(
        (f) =>
          f.score >= 1 &&
          f.score <= 5 &&
          panel.includes(f.interviewerIdentityId),
      ),
    interviewerNames: panel.map(() => "Интервьюер"),
    livekitRoomName: "",
    taskTitle: "",
    taskDescription: "",
    taskConstraints: [],
    language: "text",
    code: "",
    testResults: [],
    checklistCriteria: [],
  };
}
