import { NextResponse } from "next/server";
import type {
  JobApplication,
  SessionUser,
  InterviewSession,
} from "@/domain/types";
import { getStore } from "./store";

export function denied(message = "Нет доступа к этой операции", status = 403) {
  return NextResponse.json({ error: { message } }, { status });
}

export function canReadApplication(
  user: SessionUser | undefined,
  app: JobApplication,
) {
  if (!user) return false;
  if (user.role === "CANDIDATE") return app.candidateId === user.candidateId;
  return (
    (user.role === "RECRUITER" || user.role === "HIRING_MANAGER") &&
    app.companyId === user.companyId
  );
}

export function applicationIds(user: SessionUser) {
  return new Set(
    getStore()
      .applications.filter((a) => canReadApplication(user, a))
      .map((a) => a.applicationId),
  );
}

export function canEnter(
  user: SessionUser | undefined,
  interview: InterviewSession,
) {
  if (interview.status === "CANCELLED") return false;
  return getStore().applications.some(
    (app) =>
      app.applicationId === interview.applicationId &&
      app.candidateId === interview.candidateId &&
      app.vacancyId === interview.vacancyId &&
      canReadApplication(user, app),
  );
}

export function interviewView(user: SessionUser, interview: InterviewSession) {
  return user.role === "CANDIDATE"
    ? { ...interview, feedback: undefined, checklistCriteria: [] }
    : interview;
}
