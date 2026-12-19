import { descriptionContent } from "@/domain/vacancy-content";
import type {
  CandidateProfile,
  CompanyMember,
  InterviewCriterionScore,
  InterviewSession,
  PipelineStage,
  ScoringStrategyType,
  Vacancy,
} from "./types";

/**
 * Deterministic Finite State Machine (FSM) for Careeria Hiring Pipeline
 * per TZ-GOST 4.2.5 & 4.3.1:
 * S = {APPLIED, SCREENING, TECH_ASSESSMENT, INTERVIEW, OFFER_PENDING, OFFER_ACCEPTED, HIRED, REJECTED, WITHDRAWN, CANCELLED}
 * F = {HIRED, REJECTED, WITHDRAWN, CANCELLED}
 */
export const TERMINAL_STAGES: ReadonlySet<PipelineStage> =
  new Set<PipelineStage>(["HIRED", "REJECTED", "WITHDRAWN", "CANCELLED"]);

const ALLOWED_TRANSITIONS: Record<PipelineStage, readonly PipelineStage[]> = {
  APPLIED: ["SCREENING", "REJECTED", "WITHDRAWN", "CANCELLED"],
  SCREENING: [
    "TECH_ASSESSMENT",
    "INTERVIEW",
    "REJECTED",
    "WITHDRAWN",
    "CANCELLED",
  ],
  TECH_ASSESSMENT: ["INTERVIEW", "REJECTED", "WITHDRAWN", "CANCELLED"],
  INTERVIEW: ["OFFER_PENDING", "REJECTED", "WITHDRAWN", "CANCELLED"],
  OFFER_PENDING: [
    "OFFER_ACCEPTED",
    "INTERVIEW",
    "REJECTED",
    "WITHDRAWN",
    "CANCELLED",
  ],
  OFFER_ACCEPTED: ["HIRED", "REJECTED", "WITHDRAWN", "CANCELLED"],
  HIRED: [],
  REJECTED: [],
  WITHDRAWN: [],
  CANCELLED: [],
};

export function isTerminalStage(stage: PipelineStage): boolean {
  return TERMINAL_STAGES.has(stage);
}

export function hasAssessment(stages: readonly string[]) {
  return stages.some((stage) => /тестовое задание/i.test(stage));
}

export function buildPipelineStages(
  includeAssessment: boolean,
  existing?: readonly string[],
) {
  const stages = existing?.length
    ? existing.map((stage) => stage.replace(/^\d+\.\s*/, ""))
    : ["Новый отклик", "Первичный отбор", "Собеседование", "Оффер"];
  if (includeAssessment && !hasAssessment(stages))
    stages.splice(2, 0, "Тестовое задание");
  return stages
    .filter((stage) => includeAssessment || !hasAssessment([stage]))
    .map((stage, i) => `${i + 1}. ${stage}`);
}

export function getAllowedNextStages(
  current: PipelineStage,
  stages?: readonly string[],
): readonly PipelineStage[] {
  const next = ALLOWED_TRANSITIONS[current] ?? [];
  return stages && !hasAssessment(stages)
    ? next.filter((stage) => stage !== "TECH_ASSESSMENT")
    : next;
}

export function canTransitionStage(
  from: PipelineStage,
  to: PipelineStage,
): boolean {
  if (from === to) return false;
  return getAllowedNextStages(from).includes(to);
}

/**
 * Domain Policy: OfferEligibilityPolicy (services/hiring/README.md 3.2 & TZ-GOST 4.2.5)
 * Application must be in INTERVIEW stage and have at least one COMPLETED interview
 * with submitted passing feedback (averageScore >= 3.5 and recommended).
 */
export interface OfferEligibilityResult {
  eligible: boolean;
  reason?: string;
}

export function checkOfferEligibility(
  currentStage: PipelineStage,
  interviews: InterviewSession[],
): OfferEligibilityResult {
  if (currentStage !== "INTERVIEW" && currentStage !== "OFFER_PENDING") {
    return {
      eligible: false,
      reason:
        "Выставление оффера доступно только для кандидатов на этапе «Собеседование».",
    };
  }
  const hasPassingCompletedInterview = interviews.some(
    (iv) =>
      iv.status === "COMPLETED" &&
      (iv.hasReviewerFeedback ??
        (iv.feedback !== undefined &&
          iv.feedback.averageScore >= 3.5 &&
          iv.feedback.recommended)),
  );
  if (!hasPassingCompletedInterview) {
    return {
      eligible: false,
      reason: "Требуется завершённое собеседование с оценкой интервьюера.",
    };
  }
  return { eligible: true };
}

/**
 * Vacancy Publication Readiness Policy (Fig 4.17 & TZ-GOST 4.2.4):
 * Checks the 4 mandatory readiness blocks before allowing publication.
 */
export interface VacancyReadinessCheck {
  id: string;
  label: string;
  passed: boolean;
}

export interface VacancyReadinessReport {
  ready: boolean;
  passedCount: number;
  totalCount: number;
  checks: VacancyReadinessCheck[];
}

export function evaluateVacancyReadiness(input: {
  title?: string;
  location?: string;
  salaryMin?: number;
  salaryMax?: number;
  description?: string;
  skillsCount: number;
  stagesCount?: number;
  hasChecklist?: boolean;
}): VacancyReadinessReport {
  const titleValid = Boolean(input.title && input.title.trim().length >= 5);
  const locationValid = Boolean(
    input.location && input.location.trim().length >= 2,
  );
  const salaryValid =
    typeof input.salaryMin === "number" &&
    input.salaryMin >= 30000 &&
    input.salaryMax !== undefined &&
    input.salaryMax >= input.salaryMin;

  const check1 = titleValid && locationValid && salaryValid;
  const check2 = Boolean(
    input.description && descriptionContent(input.description).length >= 50,
  );
  const check3 = input.skillsCount >= 2;
  const check4 = (input.stagesCount ?? 0) >= 3 && Boolean(input.hasChecklist);

  const checks: VacancyReadinessCheck[] = [
    {
      id: "title_compensation",
      label: "Указано название должности и условия оплаты",
      passed: check1,
    },
    {
      id: "description",
      label: "Заполнено подробное описание задач",
      passed: check2,
    },
    {
      id: "skills",
      label: "Добавлены ключевые навыки для поиска",
      passed: check3,
    },
    ...(input.hasChecklist === undefined && input.stagesCount === undefined
      ? []
      : [
          {
            id: "pipeline_checklist",
            label: "Выбраны этапы отбора и чек-лист оценки",
            passed: check4,
          },
        ]),
  ];

  const passedCount = checks.filter((c) => c.passed).length;
  return {
    ready: passedCount === checks.length,
    passedCount,
    totalCount: checks.length,
    checks,
  };
}

/**
 * ScoringStrategy calculator (TZ-GOST 4.2.6 & 4.3.1):
 * Returns normalized final score in [0, 100] and 5-point rubric average.
 */
export function calculateAssessmentScore(params: {
  strategy: ScoringStrategyType;
  passedTests: number;
  totalTests: number;
  criteria: InterviewCriterionScore[];
  autoWeightPercent?: number;
  passingScore?: number;
}): {
  averageFivePoint: number;
  normalizedHundredPoint: number;
  recommended: boolean;
} {
  const totalTests = Math.max(1, params.totalTests);
  const autoRatio = Math.min(1, Math.max(0, params.passedTests / totalTests));

  const totalWeight = params.criteria.reduce(
    (acc, c) => acc + (c.weight || 1),
    0,
  );
  const weightedFiveSum = params.criteria.reduce(
    (acc, c) => acc + Math.min(5, Math.max(0, c.score)) * (c.weight || 1),
    0,
  );
  const averageFivePoint =
    totalWeight > 0 ? Number((weightedFiveSum / totalWeight).toFixed(1)) : 0;
  const manualHundred = (averageFivePoint / 5) * 100;

  let normalizedHundredPoint = 0;
  if (params.strategy === "STRICT_AUTO") {
    normalizedHundredPoint =
      params.passedTests === params.totalTests
        ? 100
        : Math.round(autoRatio * 60);
  } else if (params.strategy === "RUBRIC") {
    normalizedHundredPoint = Math.round(manualHundred);
  } else {
    const autoW = (params.autoWeightPercent ?? 40) / 100;
    const manualW = 1 - autoW;
    normalizedHundredPoint = Math.round(
      autoRatio * 100 * autoW + manualHundred * manualW,
    );
  }

  return {
    averageFivePoint,
    normalizedHundredPoint,
    recommended:
      averageFivePoint >= 3.8 &&
      normalizedHundredPoint >= (params.passingScore ?? 70),
  };
}

/**
 * Privacy & 152-FZ Contact Masking Policy (Fig 4.15, Fig 4.16 & TZ-GOST 4.2.2)
 */
export function maskCandidateContacts(
  profile: CandidateProfile,
  viewerCompanyId?: string,
  isSelf?: boolean,
): {
  unlocked: boolean;
  phone: string;
  email: string;
  telegram: string;
  github: string;
} {
  const unlocked =
    Boolean(isSelf) ||
    (Boolean(viewerCompanyId) &&
      profile.contactVisibility ===
        "CONTACT_VISIBILITY_AUTHORIZED_RECRUITERS") ||
    Boolean(
      viewerCompanyId &&
      profile.contactsUnlockedForCompanyIds.includes(viewerCompanyId),
    );

  if (unlocked) {
    return {
      unlocked: true,
      phone: profile.phone,
      email: profile.email,
      telegram: profile.telegram,
      github: profile.github,
    };
  }

  const tail = profile.phone.slice(-2) || "42";
  const [localPart = "candidate", domainPart = "mail.ru"] =
    profile.email.split("@");
  const tld = domainPart.split(".").pop() ?? "ru";
  const maskedEmail = `${localPart.slice(0, 6)}***@***.${tld}`;

  return {
    unlocked: false,
    phone: `+7 (***) ***-**-${tail}`,
    email: maskedEmail,
    telegram: `${profile.telegram.slice(0, 8)}***`,
    github: "github.com/d***",
  };
}

/**
 * Profile Completeness Indicator (Fig 4.15)
 */
export function calculateProfileCompleteness(profile: CandidateProfile): {
  percent: number;
  hint: string;
} {
  const steps: [boolean, number, string][] = [
    [
      !!profile.displayName && !!profile.headline,
      20,
      "Укажите желаемую должность.",
    ],
    [
      profile.expectedSalaryNet > 0 && profile.preferredFormats.length > 0,
      15,
      "Укажите желаемый доход и формат работы.",
    ],
    [
      (profile.about?.trim().length ?? 0) >= 80,
      8,
      "Расскажите о себе хотя бы в 80 символах.",
    ],
    [profile.skills.length >= 3, 20, "Добавьте три ключевых навыка."],
    [
      profile.experiences.length > 0,
      20,
      "Добавьте место работы или стажировку.",
    ],
    [profile.educations.length > 0, 10, "Укажите, где учились."],
    [profile.resumes.length > 0, 7, "Загрузите файл резюме."],
  ];
  return {
    percent: steps.reduce((n, [done, points]) => (done ? n + points : n), 0),
    hint: steps.find(([done]) => !done)?.[2] ?? "Все разделы заполнены.",
  };
}

/**
 * Company Owner Invariant Policy (TZ-GOST 4.2.3):
 * Prevents removing or demoting the last active OWNER of an organization.
 */
export function canChangeCompanyMemberRole(
  members: CompanyMember[],
  targetMemberId: string,
  nextRole: CompanyMember["role"],
  nextStatus: CompanyMember["status"] = "ACTIVE",
): { allowed: boolean; reason?: string } {
  const activeOwners = members.filter(
    (m) => m.status === "ACTIVE" && m.role === "OWNER",
  );
  const target = members.find((m) => m.memberId === targetMemberId);
  if (!target) {
    return { allowed: false, reason: "Сотрудник не найден." };
  }
  const isTargetActiveOwner =
    target.status === "ACTIVE" && target.role === "OWNER";
  const losesOwnership = nextRole !== "OWNER" || nextStatus !== "ACTIVE";

  if (isTargetActiveOwner && losesOwnership && activeOwners.length <= 1) {
    return {
      allowed: false,
      reason:
        "В организации должен оставаться минимум один активный владелец (OWNER).",
    };
  }
  return { allowed: true };
}

/**
 * Vacancy-Candidate Match Score Estimator (Fig 4.16 & Fig 4.18)
 */
export function calculateVacancyMatchScore(
  candidate: Pick<CandidateProfile, "skills" | "totalExperienceYears">,
  vacancy: Pick<Vacancy, "skills" | "requiredExperienceYears">,
): number {
  if (vacancy.skills.length === 0) return 85;
  const candidateKeys = new Set(
    candidate.skills.map((s) => s.skillKey.toLowerCase()),
  );
  const matched = vacancy.skills.filter((vs) =>
    candidateKeys.has(vs.skillKey.toLowerCase()),
  ).length;
  const skillRatio = matched / vacancy.skills.length;
  const expRatio =
    vacancy.requiredExperienceYears <= 0
      ? 1
      : Math.min(
          1,
          candidate.totalExperienceYears / vacancy.requiredExperienceYears,
        );
  return Math.min(
    99,
    Math.max(45, Math.round(skillRatio * 75 + expRatio * 23)),
  );
}
