import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";
import type {
  CompanyMemberRole,
  Compensation,
  JobSearchStatus,
  PipelineStage,
  RejectCode,
  SeniorityLevel,
  SkillLevel,
  UserRole,
  VacancyStatus,
  WorkFormat,
} from "@/domain/types";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatNumberRu(value: number): string {
  return new Intl.NumberFormat("ru-RU").format(value);
}

export function formatRubles(amount: number): string {
  return `${formatNumberRu(amount)} ₽`;
}

export function formatCompensation(comp: Compensation): {
  primary: string;
  subtitle: string;
} {
  const symbol =
    comp.currency === "USD" ? "$" : comp.currency === "EUR" ? "€" : "₽";
  let primary = "По договорённости";
  if (comp.minimum && comp.maximum) {
    primary = `${formatNumberRu(comp.minimum)} – ${formatNumberRu(comp.maximum)} ${symbol}`;
  } else if (comp.minimum) {
    primary = `от ${formatNumberRu(comp.minimum)} ${symbol}`;
  } else if (comp.maximum) {
    primary = `до ${formatNumberRu(comp.maximum)} ${symbol}`;
  }

  const subtitle =
    comp.bonus ||
    (comp.taxBasis === "TAX_BASIS_NET"
      ? "на руки после вычета"
      : "до вычета НДФЛ");

  return { primary, subtitle };
}

export function formatBytes(bytes: number): string {
  if (bytes >= 1024 * 1024) {
    return `${(bytes / (1024 * 1024)).toFixed(1)} МБ`;
  }
  return `${Math.max(1, Math.round(bytes / 1024))} КБ`;
}

export function getRoleDefaultPath(role: UserRole): string {
  switch (role) {
    case "CANDIDATE":
      return "/candidate/profile";
    case "RECRUITER":
      return "/recruiter/vacancies";
    case "HIRING_MANAGER":
      return "/manager/approvals";
    case "COMPANY_ADMIN":
      return "/admin";
  }
}

export const ROLE_LABELS: Record<UserRole, string> = {
  CANDIDATE: "Соискатель",
  RECRUITER: "Рекрутер",
  HIRING_MANAGER: "Нанимающий руководитель",
  COMPANY_ADMIN: "Администратор компании",
};

export const COMPANY_ROLE_LABELS: Record<CompanyMemberRole, string> = {
  OWNER: "Администратор компании (OWNER)",
  ADMIN: "Администратор компании",
  RECRUITER: "Специалист по подбору",
  HIRING_MANAGER: "Нанимающий руководитель",
};

export const WORK_FORMAT_LABELS: Record<WorkFormat, string> = {
  WORK_FORMAT_UNSPECIFIED: "Любой формат",
  WORK_FORMAT_REMOTE: "Удаленно",
  WORK_FORMAT_HYBRID: "Гибридный формат",
  WORK_FORMAT_OFFICE: "В офисе компании",
};

export const SENIORITY_LABELS: Record<SeniorityLevel, string> = {
  SENIORITY_LEVEL_UNSPECIFIED: "Любой уровень",
  SENIORITY_LEVEL_INTERN: "Стажёр (Intern)",
  SENIORITY_LEVEL_JUNIOR: "Младший (Junior)",
  SENIORITY_LEVEL_MIDDLE: "Средний (Middle)",
  SENIORITY_LEVEL_SENIOR: "Старший (Senior)",
  SENIORITY_LEVEL_LEAD: "Ведущий (Lead / Principal)",
};

export const SKILL_LEVEL_LABELS: Record<SkillLevel, string> = {
  SKILL_LEVEL_UNSPECIFIED: "Базовый",
  SKILL_LEVEL_BEGINNER: "Начальный",
  SKILL_LEVEL_INTERMEDIATE: "Средний",
  SKILL_LEVEL_ADVANCED: "Продвинутый",
  SKILL_LEVEL_EXPERT: "Эксперт",
};

export const JOB_SEARCH_STATUS_LABELS: Record<JobSearchStatus, string> = {
  JOB_SEARCH_STATUS_UNSPECIFIED: "Не указан",
  JOB_SEARCH_STATUS_OPEN_TO_WORK: "Активно ищу работу",
  JOB_SEARCH_STATUS_OPEN_TO_OFFERS: "Рассматриваю предложения",
  JOB_SEARCH_STATUS_NOT_LOOKING: "Не ищу работу",
};

export const VACANCY_STATUS_LABELS: Record<VacancyStatus, string> = {
  VACANCY_STATUS_UNSPECIFIED: "Не указан",
  VACANCY_STATUS_DRAFT: "Черновик",
  VACANCY_STATUS_PUBLISHED: "Опубликована",
  VACANCY_STATUS_CLOSED: "Закрыта",
  VACANCY_STATUS_ARCHIVED: "В архиве",
};

export const PIPELINE_STAGE_LABELS: Record<PipelineStage, string> = {
  APPLIED: "Новый отклик",
  SCREENING: "Первичный отбор",
  TECH_ASSESSMENT: "Тестовое задание",
  INTERVIEW: "Собеседование",
  OFFER_PENDING: "Предложение о работе",
  OFFER_ACCEPTED: "Оффер принят",
  HIRED: "Принят в штат",
  REJECTED: "Отказ",
  WITHDRAWN: "Отозван кандидатом",
  CANCELLED: "Отменён",
};

export const REJECT_CODE_LABELS: Record<RejectCode, string> = {
  NOT_QUALIFIED: "Недостаточно профильного опыта по стеку",
  ASSESSMENT_FAILED: "Не набран проходной балл тестирования",
  CULTURE_MISMATCH: "Несовпадение по командным процессам",
  SALARY_MISMATCH: "Расхождение по финансовым ожиданиям",
  POSITION_CLOSED: "Вакансия закрыта другим финалистом",
  CANDIDATE_NO_SHOW: "Кандидат не вышел на запланированную встречу",
};
