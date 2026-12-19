export type UserRole =
  "CANDIDATE" | "RECRUITER" | "HIRING_MANAGER" | "COMPANY_ADMIN";

export type CompanyMemberRole =
  "OWNER" | "ADMIN" | "RECRUITER" | "HIRING_MANAGER";

export type WorkFormat =
  | "WORK_FORMAT_UNSPECIFIED"
  | "WORK_FORMAT_OFFICE"
  | "WORK_FORMAT_REMOTE"
  | "WORK_FORMAT_HYBRID";

export type EmploymentType =
  | "EMPLOYMENT_TYPE_UNSPECIFIED"
  | "EMPLOYMENT_TYPE_FULL_TIME"
  | "EMPLOYMENT_TYPE_PART_TIME"
  | "EMPLOYMENT_TYPE_CONTRACT"
  | "EMPLOYMENT_TYPE_INTERNSHIP";

export type SeniorityLevel =
  | "SENIORITY_LEVEL_UNSPECIFIED"
  | "SENIORITY_LEVEL_INTERN"
  | "SENIORITY_LEVEL_JUNIOR"
  | "SENIORITY_LEVEL_MIDDLE"
  | "SENIORITY_LEVEL_SENIOR"
  | "SENIORITY_LEVEL_LEAD";

export type SkillLevel =
  | "SKILL_LEVEL_UNSPECIFIED"
  | "SKILL_LEVEL_BEGINNER"
  | "SKILL_LEVEL_INTERMEDIATE"
  | "SKILL_LEVEL_ADVANCED"
  | "SKILL_LEVEL_EXPERT";

export type JobSearchStatus =
  | "JOB_SEARCH_STATUS_UNSPECIFIED"
  | "JOB_SEARCH_STATUS_OPEN_TO_WORK"
  | "JOB_SEARCH_STATUS_OPEN_TO_OFFERS"
  | "JOB_SEARCH_STATUS_NOT_LOOKING";

export type ProfileVisibility =
  | "PROFILE_VISIBILITY_UNSPECIFIED"
  | "PROFILE_VISIBILITY_PRIVATE"
  | "PROFILE_VISIBILITY_RECRUITERS";

export type ContactVisibility =
  | "CONTACT_VISIBILITY_UNSPECIFIED"
  | "CONTACT_VISIBILITY_HIDDEN"
  | "CONTACT_VISIBILITY_AUTHORIZED_RECRUITERS";

export type VacancyStatus =
  | "VACANCY_STATUS_UNSPECIFIED"
  | "VACANCY_STATUS_DRAFT"
  | "VACANCY_STATUS_PUBLISHED"
  | "VACANCY_STATUS_ARCHIVED"
  | "VACANCY_STATUS_CLOSED";

export type TaxBasis =
  "TAX_BASIS_UNSPECIFIED" | "TAX_BASIS_GROSS" | "TAX_BASIS_NET";

export type CompensationPeriod =
  | "COMPENSATION_PERIOD_UNSPECIFIED"
  | "COMPENSATION_PERIOD_HOUR"
  | "COMPENSATION_PERIOD_MONTH"
  | "COMPENSATION_PERIOD_YEAR";

export type ResumeVersionStatus =
  | "RESUME_VERSION_STATUS_UNSPECIFIED"
  | "RESUME_VERSION_STATUS_UPLOADING"
  | "RESUME_VERSION_STATUS_CHECKING"
  | "RESUME_VERSION_STATUS_READY"
  | "RESUME_VERSION_STATUS_REJECTED"
  | "RESUME_VERSION_STATUS_EXPIRED"
  | "RESUME_VERSION_STATUS_CANCELLED";

export type PipelineStage =
  | "APPLIED"
  | "SCREENING"
  | "TECH_ASSESSMENT"
  | "INTERVIEW"
  | "OFFER_PENDING"
  | "OFFER_ACCEPTED"
  | "HIRED"
  | "REJECTED"
  | "WITHDRAWN"
  | "CANCELLED";

export type RejectCode =
  | "NOT_QUALIFIED"
  | "ASSESSMENT_FAILED"
  | "CULTURE_MISMATCH"
  | "SALARY_MISMATCH"
  | "POSITION_CLOSED"
  | "CANDIDATE_NO_SHOW";

export type InterviewType =
  | "SCREENING"
  | "TECHNICAL"
  | "SYSTEM_DESIGN"
  | "BEHAVIORAL"
  | "BAR_RAISER"
  | "EXECUTIVE";

export type MeetingFormat = "ONLINE_LIVEKIT" | "ONSITE" | "EXTERNAL_LINK";

export type InterviewStatus =
  "SCHEDULED" | "IN_PROGRESS" | "COMPLETED" | "CANCELLED";

export type OfferStatus =
  "DRAFT" | "SENT" | "ACCEPTED" | "DECLINED" | "REVOKED" | "EXPIRED";

export type AssessmentType = "QUIZ" | "PRACTICAL_CODE" | "LIVE_CODING";
export type AssessmentSessionStatus =
  "SCHEDULED" | "IN_PROGRESS" | "SUBMITTED" | "EVALUATED" | "EXPIRED";

export type ScoringStrategyType = "STRICT_AUTO" | "WEIGHTED" | "RUBRIC";

export interface CalendarDate {
  year: number;
  month: number;
  day: number;
}

export interface SessionUser {
  city?: string;
  id: string;
  subject: string;
  email: string;
  phoneNumber?: string;
  givenName: string;
  familyName: string;
  middleName?: string;
  displayName: string;
  initials: string;
  role: UserRole;
  companyId?: string;
  companyName?: string;
  companyRole?: CompanyMemberRole;
  candidateId?: string;
  department?: string;
  emailVerified: boolean;
  assuranceLevel:
    "SELF_DECLARED" | "ORGANIZATION_ASSERTED" | "IDENTITY_VERIFIED";
}

export interface BffSessionResponse {
  expiresAt?: number;
  googleEnabled?: boolean;
  workspaces?: { value: string; label: string }[];
  invitations?: {
    id: string;
    company: string;
    role: CompanyMemberRole;
    expiresAt: string;
  }[];
  authenticated: boolean;
  user: SessionUser | null;
  csrfToken: string;
  gatewayMode: "gateway";
  gatewayConnected: boolean;
}

export interface Compensation {
  minimum?: number;
  maximum?: number;
  currency: string;
  period: CompensationPeriod;
  taxBasis: TaxBasis;
  bonus?: string;
}

export interface VacancySkill {
  skillKey: string;
  displayName: string;
}

export interface Vacancy {
  vacancyId: string;
  companyId: string;
  companyName: string;
  companyCode: string;
  companyVerified: boolean;
  accreditedIt?: boolean;
  department: string;
  authorId: string;
  authorName: string;
  status: VacancyStatus;
  version: number;
  title: string;
  specialization:
    | "UNSPECIFIED"
    | "SOFTWARE_DEV"
    | "ANALYTICS"
    | "QA"
    | "DESIGN_UX"
    | "MANAGEMENT";
  seniority: SeniorityLevel;
  description: string;
  responsibilities: string[];
  conditions: string[];
  location: string;
  workFormat: WorkFormat;
  employmentType: EmploymentType;
  requiredExperienceYears: number;
  compensation: Compensation;
  skills: VacancySkill[];
  badges: string[];
  checklistId?: string;
  checklistName?: string;
  checklistCriteriaCount?: number;
  pipelineStages: string[];
  applicationsCount: number;
  targetDaysToFill: number;
  daysInWork: number;
  publishedAt?: string;
  createdAt: string;
  updatedAt: string;
}

export interface CandidateSkill {
  skillKey: string;
  displayName: string;
  selfAssessedLevel: SkillLevel;
  years?: number;
  verifiedScore?: number;
  subTags?: string[];
}

export interface WorkExperience {
  experienceId: string;
  title: string;
  companyName: string;
  companySubtitle?: string;
  description: string;
  startedOn: CalendarDate;
  endedOn?: CalendarDate;
  tags: string[];
  version: number;
}

export interface Education {
  educationId: string;
  institution: string;
  degree: string;
  fieldOfStudy: string;
  program?: string;
  startedOn?: CalendarDate;
  endedOn?: CalendarDate;
  version: number;
}

export interface ResumeVersion {
  resumeVersionId: string;
  resumeId: string;
  ordinal: number;
  originalFilename: string;
  mimeType: string;
  sizeBytes: number;
  status: ResumeVersionStatus;
  checksum?: string;
  createdAt: string;
  readyAt?: string;
  version: number;
}

export interface Resume {
  downloadable?: boolean;
  resumeId: string;
  candidateId: string;
  title: string;
  language: "ru" | "en";
  isPrimary: boolean;
  activeVersionId?: string;
  versions: ResumeVersion[];
  updatedAt: string;
  version: number;
}

export interface CandidateProfile {
  candidateId: string;
  publicCode: string;
  identityId: string;
  familyName: string;
  givenName: string;
  middleName?: string;
  displayName: string;
  initials: string;
  headline: string;
  about: string;
  location: string;
  timezone: string;
  totalExperienceYears: number;
  expectedSalaryNet: number;
  currency: string;
  preferredFormats: WorkFormat[];
  noticePeriodLabel: string;
  englishLevel: string;
  searchStatus: JobSearchStatus;
  visibility: ProfileVisibility;
  contactVisibility: ContactVisibility;
  phone: string;
  email: string;
  telegram: string;
  github: string;
  contactsUnlockedForCompanyIds: string[];
  skills: CandidateSkill[];
  experiences: WorkExperience[];
  educations: Education[];
  resumes: Resume[];
  version: number;
  updatedAt: string;
}

export interface StageTransitionRecord {
  id: string;
  applicationId: string;
  fromStage: PipelineStage | null;
  toStage: PipelineStage;
  actorId: string;
  actorName: string;
  actorRole: UserRole;
  reason: string;
  rejectCode?: RejectCode;
  comment?: string;
  occurredAt: string;
}

export interface JobOffer {
  offerId: string;
  offerNumber: string;
  applicationId: string;
  vacancyId: string;
  candidateId: string;
  positionTitle: string;
  companyName: string;
  department: string;
  salaryNet: number;
  currency: string;
  workFormatLabel: string;
  startDate: string;
  expiresAt: string;
  benefits: string[];
  digitalSignatureVerified: boolean;
  signedPdfSha256?: string;
  managerApproved: boolean;
  status: OfferStatus;
  createdAt: string;
  updatedAt: string;
}

export interface InterviewCriterionScore {
  criterionId: string;
  title: string;
  weight: number;
  score: number;
}

export interface InterviewFeedbackProtocol {
  feedbackId: string;
  interviewId: string;
  reviewerId: string;
  reviewerName: string;
  criteria: InterviewCriterionScore[];
  averageScore: number;
  recommended: boolean;
  summaryNote: string;
  codeSnapshot: string;
  passedTests: number;
  totalTests: number;
  submittedAt: string;
  immutable: true;
}

export interface TestCaseResult {
  id: string;
  name: string;
  category: "BASIC" | "EDGE_CASES" | "LOAD";
  passed: boolean;
  durationMs: number;
  memoryMb: number;
  details: string;
}

export interface InterviewSession {
  hasReviewerFeedback?: boolean;
  revision?: number;
  messages?: { id: string; author: string; text: string; time: string }[];
  scoringStrategy?: ScoringStrategyType;
  autoWeightPercent?: number;
  passingScore?: number;
  confirmation?: "PENDING" | "CONFIRMED" | "DECLINED";
  interviewId: string;
  applicationId: string;
  vacancyId: string;
  vacancyTitle: string;
  candidateId: string;
  candidateName: string;
  candidateInitials: string;
  type: InterviewType;
  format: MeetingFormat;
  status: InterviewStatus;
  scheduledAt: string;
  durationMinutes: number;
  livekitRoomName: string;
  interviewerNames: string[];
  taskTitle: string;
  taskDescription: string;
  taskConstraints: string[];
  language: "go" | "typescript" | "python" | "sql" | "text";
  code: string;
  testResults: TestCaseResult[];
  checklistCriteria: InterviewCriterionScore[];
  feedback?: InterviewFeedbackProtocol;
}

export interface JobApplication {
  submissionRevision?: string;
  resumeDownloadable?: boolean;
  applicationId: string;
  applicationCode: string;
  vacancyId: string;
  vacancyTitle: string;
  companyId: string;
  companyName: string;
  department: string;
  candidateId: string;
  candidateName: string;
  candidateInitials: string;
  candidateHeadline: string;
  candidateExperienceYears: number;
  candidateSkills: string[];
  resumeId?: string;
  resumeFilename?: string;
  resumeVersionId?: string;
  coverLetter?: string;
  source: string;
  currentStage: PipelineStage;
  matchScore: number;
  waitingHours: number;
  reviewStatus?: "REQUESTED" | "APPROVED" | "DECLINED";
  managerApproved: boolean;
  managerApprovalNote?: string;
  interviewScore?: number;
  interviewId?: string;
  nextInterviewLabel?: string;
  offerId?: string;
  hrisSyncStatus?: "NOT_SENT" | "QUEUED" | "SYNCED_1C";
  hrisDocumentNumber?: string;
  transitions: StageTransitionRecord[];
  appliedAt: string;
  updatedAt: string;
}

export interface ChatMessage {
  automatic?: boolean;
  messageId: string;
  conversationId: string;
  senderId: string;
  senderName: string;
  senderInitials: string;
  senderRole: UserRole;
  body: string;
  attachmentName?: string;
  attachmentSizeLabel?: string;
  interviewWidget?: {
    interviewId: string;
    scheduledLabel: string;
    completed: boolean;
  };
  reactions: { emoji: string; count: number }[];
  readByRecipient: boolean;
  editedAt?: string;
  softDeleted?: boolean;
  createdAt: string;
}

export interface Conversation {
  conversationId: string;
  contextType: "APPLICATION" | "INTERVIEW" | "DIRECT";
  applicationId?: string;
  vacancyTitle?: string;
  companyName?: string;
  participantName: string;
  participantInitials: string;
  participantSubtitle: string;
  participantOnline: boolean;
  readOnly: boolean;
  unreadCount: number;
  messages: ChatMessage[];
  updatedAt: string;
}

export interface EvaluationChecklistTemplate {
  quiz?: CandidateAssessmentAssignment["questions"];
  companyId: string;
  checklistId: string;
  title: string;
  department: string;
  seniority: SeniorityLevel;
  scoringStrategy: ScoringStrategyType;
  autoWeightPercent: number;
  manualWeightPercent: number;
  passingScore: number;
  criteria: {
    id: string;
    title: string;
    description: string;
    weight: number;
  }[];
  taskTitle: string;
  taskType: AssessmentType;
  timeLimitMinutes: number;
  updatedAt: string;
}

export interface CandidateAssessmentAssignment {
  sessionId: string;
  applicationId: string;
  vacancyTitle: string;
  companyName: string;
  title: string;
  type: AssessmentType;
  status: AssessmentSessionStatus;
  timeLimitMinutes: number;
  passingScore: number;
  finalScore?: number;
  dueAt: string;
  questions: {
    id: string;
    prompt: string;
    options: string[];
    correctIndex: number;
    selectedIndex?: number;
  }[];
}

export interface CompanyMember {
  companyId?: string;
  memberId: string;
  identityId: string;
  fullName: string;
  initials: string;
  department: string;
  email: string;
  role: CompanyMemberRole;
  accessibleDepartments: string;
  vacanciesCount?: number;
  status: "ACTIVE" | "INVITED" | "SUSPENDED" | "REMOVED";
  version?: number;
  expiresAt?: string;
  joinedAt: string;
}

export interface CompanyProfile {
  status?: "ACTIVE" | "BLOCKED";
  companyId: string;
  name: string;
  legalName: string;
  code: string;
  inn: string;
  ogrn: string;
  industry: string;
  website: string;
  headquarters: string;
  employeesRange: string;
  verified: boolean;
  accreditedIt: boolean;
  description: string;
  departments: string[];
}

export interface HrisWebhookDelivery {
  deliveryId: string;
  direction: "OUTBOUND" | "INBOUND";
  eventType: string;
  subjectLabel: string;
  documentNumber: string;
  httpStatus: number;
  status: "DELIVERED" | "FAILED" | "RETRYING";
  attempts: number;
  signatureValid: boolean;
  occurredAt: string;
}

export interface HrisIntegrationConfig {
  connectionId: string;
  systemName: string;
  versionLabel: string;
  endpointUrl: string;
  connected: boolean;
  syncIntervalMinutes: number;
  exportOnOfferAccepted: boolean;
  importHireConfirmation: boolean;
  signingKeyFingerprint: string;
  lastSyncAt: string;
  lastTransferredSummary: string;
  simulation?: {
    count: number;
    at: string;
    exportEnabled: boolean;
    importEnabled: boolean;
  };
  deliveries: HrisWebhookDelivery[];
}

export interface AuditEventRecord {
  companyId?: string;
  id: string;
  actorName: string;
  actorInitials: string;
  actorRole: UserRole;
  category:
    | "STAGE_CHANGE"
    | "APPROVAL"
    | "PUBLICATION"
    | "SECURITY"
    | "HRIS_SYNC"
    | "ROLE_CHANGE";
  badgeLabel: string;
  summary: string;
  targetId?: string;
  occurredAt: string;
}

export interface InAppNotification {
  contactRequest?: {
    candidateId: string;
    companyId: string;
    status: "pending" | "accepted" | "declined";
  };
  id: string;
  recipientRole: UserRole;
  candidateId?: string;
  companyId?: string;
  title: string;
  body: string;
  category: "APPLICATION" | "INTERVIEW" | "OFFER" | "CHAT" | "SYSTEM";
  href: string;
  read: boolean;
  createdAt: string;
}
