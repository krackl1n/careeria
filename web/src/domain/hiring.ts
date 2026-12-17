import type { PipelineStage } from "./types";
export interface ApplicationRow {
  applicationId: string;
  applicationCode: string;
  vacancyId: string;
  vacancyTitle: string;
  companyId: string;
  companyName: string;
  department: string;
  candidateId: string;
  candidateName: string;
  currentStage: PipelineStage;
  version: string;
  appliedAt: string;
  updatedAt: string;
  resumeFilename?: string;
  coverLetter?: string;
}
export interface Interview {
  id: string;
  applicationId: string;
  status: string;
  version: string;
  format: string;
  scheduledStartAt: string;
  scheduledEndAt: string;
  feedback: { score: number; notes: string }[];
}
export interface Offer {
  id: string;
  version: string;
  status: string;
  compensation: string;
  currency: string;
  grade: string;
  expiresAt: string;
}
export interface ApplicationData {
  application: ApplicationRow;
  offer?: Offer;
  interviews: Interview[];
  transitions: {
    id: string;
    toStage: string;
    changedAt: string;
    reason: string;
  }[];
  conversationId?: string;
}
