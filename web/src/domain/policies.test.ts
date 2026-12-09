import { describe, expect, it } from "vitest";
import {
  calculateAssessmentScore,
  canChangeCompanyMemberRole,
  canTransitionStage,
  checkOfferEligibility,
  evaluateVacancyReadiness,
  getAllowedNextStages,
  isTerminalStage,
  maskCandidateContacts,
} from "./policies";
import { vacancyBuilderSchema, loginFormSchema } from "./schemas";
import type { CandidateProfile, CompanyMember, InterviewSession } from "./types";

describe("Hiring Pipeline FSM Policy", () => {
  it("allows valid forward transitions along the pipeline", () => {
    expect(canTransitionStage("APPLIED", "SCREENING")).toBe(true);
    expect(canTransitionStage("SCREENING", "TECH_ASSESSMENT")).toBe(true);
    expect(canTransitionStage("SCREENING", "INTERVIEW")).toBe(true);
    expect(canTransitionStage("TECH_ASSESSMENT", "INTERVIEW")).toBe(true);
    expect(canTransitionStage("INTERVIEW", "OFFER_PENDING")).toBe(true);
    expect(canTransitionStage("OFFER_PENDING", "OFFER_ACCEPTED")).toBe(true);
    expect(canTransitionStage("OFFER_ACCEPTED", "HIRED")).toBe(true);
  });

  it("blocks forbidden shortcut transitions and transitions out of terminal stages", () => {
    expect(canTransitionStage("APPLIED", "OFFER_PENDING")).toBe(false);
    expect(canTransitionStage("APPLIED", "HIRED")).toBe(false);
    expect(canTransitionStage("HIRED", "REJECTED")).toBe(false);
    expect(canTransitionStage("REJECTED", "SCREENING")).toBe(false);
    expect(isTerminalStage("HIRED")).toBe(true);
    expect(isTerminalStage("REJECTED")).toBe(true);
    expect(getAllowedNextStages("HIRED")).toHaveLength(0);
  });
});

describe("OfferEligibilityPolicy", () => {
  const baseInterview: InterviewSession = {
    interviewId: "iv-1",
    applicationId: "app-1",
    vacancyId: "vac-1",
    vacancyTitle: "Senior Go Developer",
    candidateId: "cand-1",
    candidateName: "Дмитрий Соколов",
    candidateInitials: "ДС",
    type: "TECHNICAL",
    format: "ONLINE_LIVEKIT",
    status: "COMPLETED",
    scheduledAt: "2026-11-14T12:00:00Z",
    durationMinutes: 60,
    livekitRoomName: "careeria-iv-1",
    interviewerNames: ["Алексей Волков"],
    taskTitle: "Worker Pool",
    taskDescription: "Process tasks concurrently",
    taskConstraints: [],
    language: "go",
    code: "package main",
    testResults: [],
    checklistCriteria: [],
    feedback: {
      feedbackId: "fb-1",
      interviewId: "iv-1",
      reviewerId: "mgr-1",
      reviewerName: "Алексей Волков",
      criteria: [{ criterionId: "c1", title: "Архитектура", weight: 1, score: 5 }],
      averageScore: 4.7,
      recommended: true,
      summaryNote: "Отличное решение",
      codeSnapshot: "package main",
      passedTests: 3,
      totalTests: 3,
      submittedAt: "2026-11-14T13:00:00Z",
      immutable: true,
    },
  };

  it("permits offer only in INTERVIEW stage with completed passing feedback", () => {
    expect(checkOfferEligibility("INTERVIEW", [baseInterview]).eligible).toBe(true);
    expect(checkOfferEligibility("SCREENING", [baseInterview]).eligible).toBe(false);
    expect(
      checkOfferEligibility("INTERVIEW", [{ ...baseInterview, feedback: undefined }]).eligible
    ).toBe(false);
  });
});

describe("Vacancy Readiness & Zod Validation", () => {
  it("requires all 4 readiness blocks before allowing publication", () => {
    const incomplete = evaluateVacancyReadiness({
      title: "Go",
      location: "Москва",
      salaryMin: 380000,
      salaryMax: 450000,
      description: "Коротко",
      skillsCount: 1,
      stagesCount: 5,
      hasChecklist: false,
    });
    expect(incomplete.ready).toBe(false);
    expect(incomplete.passedCount).toBe(0);

    const ready = evaluateVacancyReadiness({
      title: "Старший разработчик программного обеспечения",
      location: "Москва",
      salaryMin: 380000,
      salaryMax: 450000,
      description:
        "Разработка высоконагруженных серверных компонентов, проектирование архитектуры транзакционных хранилищ PostgreSQL и gRPC сервисов.",
      skillsCount: 4,
      stagesCount: 5,
      hasChecklist: true,
    });
    expect(ready.ready).toBe(true);
    expect(ready.passedCount).toBe(4);
  });

  it("rejects inverted salary bounds in vacancyBuilderSchema", () => {
    const parsed = vacancyBuilderSchema.safeParse({
      title: "Senior Go Developer",
      seniority: "SENIORITY_LEVEL_SENIOR",
      specialization: "SOFTWARE_DEV",
      workFormat: "WORK_FORMAT_REMOTE",
      employmentType: "EMPLOYMENT_TYPE_FULL_TIME",
      location: "Москва",
      department: "Отдел платформы",
      salaryMin: 500000,
      salaryMax: 350000,
      taxBasis: "TAX_BASIS_NET",
      skills: [
        { skillKey: "go", displayName: "Go" },
        { skillKey: "postgresql", displayName: "PostgreSQL" },
      ],
      description:
        "Разработка распределённых микросервисов на Go, работа с PostgreSQL, Kafka и OpenFGA.",
      checklistId: "chk-1",
    });
    expect(parsed.success).toBe(false);
  });

  it("accepts valid email or E.164 phone in loginFormSchema", () => {
    expect(
      loginFormSchema.safeParse({
        portalSide: "CANDIDATE",
        identifier: "dmitry.sokolov@mail.ru",
        password: "StrongPassword2026!",
        rememberMe: true,
      }).success
    ).toBe(true);

    expect(
      loginFormSchema.safeParse({
        portalSide: "EMPLOYER",
        identifier: "+79991234542",
        password: "StrongPassword2026!",
        rememberMe: false,
      }).success
    ).toBe(true);
  });
});

describe("Assessment Scoring, 152-FZ Contact Masking & Company Owner Invariant", () => {
  it("computes weighted and rubric assessment scores accurately", () => {
    const res = calculateAssessmentScore({
      strategy: "WEIGHTED",
      passedTests: 3,
      totalTests: 3,
      criteria: [
        { criterionId: "1", title: "Архитектура решения", weight: 1, score: 5 },
        { criterionId: "2", title: "Качество кода", weight: 1, score: 5 },
        { criterionId: "3", title: "Работа с БД", weight: 1, score: 4 },
      ],
      autoWeightPercent: 40,
    });
    expect(res.averageFivePoint).toBe(4.7);
    expect(res.normalizedHundredPoint).toBeGreaterThanOrEqual(94);
    expect(res.recommended).toBe(true);
  });

  it("masks personal contact details when contactVisibility is HIDDEN and company is unauthorized", () => {
    const profile = {
      contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
      phone: "+7 (916) 555-18-42",
      email: "d.sokolov@mail.ru",
      telegram: "@dmitry_sokolov",
      github: "github.com/dmitry-sokolov",
      contactsUnlockedForCompanyIds: ["comp-authorized"],
    } as CandidateProfile;

    const masked = maskCandidateContacts(profile, "comp-other", false);
    expect(masked.unlocked).toBe(false);
    expect(masked.phone).toBe("+7 (***) ***-**-42");
    expect(masked.email).toContain("***");

    const unlocked = maskCandidateContacts(profile, "comp-authorized", false);
    expect(unlocked.unlocked).toBe(true);
    expect(unlocked.phone).toBe("+7 (916) 555-18-42");
  });

  it("prevents demoting the sole active OWNER of a company", () => {
    const members: CompanyMember[] = [
      {
        memberId: "m-1",
        identityId: "id-1",
        fullName: "Орлов Виктор Петрович",
        initials: "ВО",
        department: "Управление компанией",
        email: "v.orlov@careeria.ru",
        role: "OWNER",
        accessibleDepartments: "Полный доступ",
        status: "ACTIVE",
        joinedAt: "2026-09-01T00:00:00Z",
      },
    ];
    expect(canChangeCompanyMemberRole(members, "m-1", "ADMIN", "ACTIVE").allowed).toBe(
      false
    );
  });
});
