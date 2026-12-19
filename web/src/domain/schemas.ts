import { currentMonth, monthNumber } from "./experience";
import { descriptionContent, maxDescription } from "@/domain/vacancy-content";
import { z } from "zod";

const e164PhoneRegex = /^\+[1-9]\d{9,14}$/;

export const loginFormSchema = z.object({
  portalSide: z.enum(["CANDIDATE", "EMPLOYER"]),
  identifier: z
    .string()
    .trim()
    .min(3, "Введите электронную почту или телефон в формате +7...")
    .refine(
      (val) =>
        z.string().email().safeParse(val).success || e164PhoneRegex.test(val),
      "Укажите корректный email или телефон в международном формате E.164 (+79991234567)",
    ),
  password: z.string().min(8, "Пароль должен содержать не менее 8 символов"),
  rememberMe: z.boolean().default(true),
});

export type LoginFormValues = z.infer<typeof loginFormSchema>;

export const registerFormSchema = z.object({
  role: z.enum(["CANDIDATE", "RECRUITER", "COMPANY_ADMIN"]),
  familyName: z.string().trim().min(2, "Укажите фамилию"),
  givenName: z.string().trim().min(2, "Укажите имя"),
  middleName: z.string().trim().max(255).optional(),
  city: z.string().trim().max(120).optional(),
  email: z.string().trim().email("Укажите корректный адрес электронной почты"),
  phoneNumber: z
    .string()
    .trim()
    .transform((value) => value.replace(/[ ()-]/g, ""))
    .optional()
    .refine(
      (val) => !val || e164PhoneRegex.test(val),
      "Телефон должен быть в формате E.164, например +79991234567",
    ),
  companyName: z.string().trim().optional(),
  password: z.string().min(8, "Минимум 8 символов"),
});

export type RegisterFormValues = z.infer<typeof registerFormSchema>;

export const otpVerificationSchema = z.object({
  code: z
    .string()
    .trim()
    .regex(/^\d{6}$/, "Введите шестизначный одноразовый код"),
});

export type OtpVerificationValues = z.infer<typeof otpVerificationSchema>;

export const candidateProfileUpdateSchema = z.object({
  preferredFormats: z
    .array(
      z.enum([
        "WORK_FORMAT_OFFICE",
        "WORK_FORMAT_REMOTE",
        "WORK_FORMAT_HYBRID",
      ]),
    )
    .max(3)
    .optional(),
  displayName: z.string().trim().min(3, "Укажите имя для резюме"),
  headline: z.string().trim().min(3, "Укажите желаемую должность"),
  location: z.string().trim().min(2, "Укажите город"),
  expectedSalaryNet: z.coerce
    .number()
    .min(30000, "Укажите ожидаемый доход от 30 000 ₽")
    .max(5000000, "Слишком большое значение"),
  about: z.string().trim().max(2000, "До 2000 символов").optional().default(""),
  searchStatus: z.enum([
    "JOB_SEARCH_STATUS_OPEN_TO_WORK",
    "JOB_SEARCH_STATUS_OPEN_TO_OFFERS",
    "JOB_SEARCH_STATUS_NOT_LOOKING",
  ]),
  visibility: z.enum([
    "PROFILE_VISIBILITY_RECRUITERS",
    "PROFILE_VISIBILITY_PRIVATE",
  ]),
  contactVisibility: z.enum([
    "CONTACT_VISIBILITY_HIDDEN",
    "CONTACT_VISIBILITY_AUTHORIZED_RECRUITERS",
  ]),
});

export type CandidateProfileUpdateValues = z.infer<
  typeof candidateProfileUpdateSchema
>;

export const addSkillSchema = z.object({
  displayName: z.string().trim().min(1, "Укажите название технологии"),
  selfAssessedLevel: z.enum([
    "SKILL_LEVEL_BEGINNER",
    "SKILL_LEVEL_INTERMEDIATE",
    "SKILL_LEVEL_ADVANCED",
    "SKILL_LEVEL_EXPERT",
  ]),
});

export type AddSkillValues = z.infer<typeof addSkillSchema>;

const careerYear = z.coerce
  .number({ error: "Выберите год" })
  .int("Выберите год")
  .min(1900, "Выберите год начиная с 1900")
  .max(9999, "Проверьте год");
const careerMonth = z.coerce
  .number({ error: "Выберите месяц" })
  .int("Выберите месяц")
  .min(1, "Выберите месяц")
  .max(12, "Выберите месяц");
export const addExperienceSchema = z
  .object({
    title: z.string().trim().min(1, "Укажите должность").max(300),
    companyName: z.string().trim().min(1, "Укажите компанию").max(300),
    startYear: careerYear,
    startMonth: careerMonth.default(1),
    endYear: careerYear.optional(),
    endMonth: careerMonth.optional(),
    description: z.string().trim().max(10000).default(""),
    tags: z.string().optional(),
  })
  .superRefine((v, ctx) => {
    const start = monthNumber({ year: v.startYear, month: v.startMonth });
    const now = monthNumber(currentMonth());
    const end = v.endYear
      ? monthNumber({
          year: v.endYear,
          month:
            v.endMonth ??
            (v.endYear === currentMonth().year ? currentMonth().month : 12),
        })
      : now;
    if (v.endMonth && !v.endYear)
      ctx.addIssue({ code: "custom", message: "Укажите год окончания работы" });
    if (start > now || end > now)
      ctx.addIssue({
        code: "custom",
        message: "Период работы не может быть в будущем",
      });
    if (end < start)
      ctx.addIssue({
        code: "custom",
        message: "Окончание работы раньше начала",
      });
  });
export type AddExperienceValues = z.infer<typeof addExperienceSchema>;

export const vacancyBuilderSchema = z
  .object({
    title: z
      .string()
      .trim()
      .min(5, "Укажите название должности (минимум 5 символов)"),
    seniority: z.enum([
      "SENIORITY_LEVEL_INTERN",
      "SENIORITY_LEVEL_JUNIOR",
      "SENIORITY_LEVEL_MIDDLE",
      "SENIORITY_LEVEL_SENIOR",
      "SENIORITY_LEVEL_LEAD",
    ]),
    specialization: z.enum([
      "SOFTWARE_DEV",
      "ANALYTICS",
      "QA",
      "DESIGN_UX",
      "MANAGEMENT",
    ]),
    workFormat: z.enum([
      "WORK_FORMAT_REMOTE",
      "WORK_FORMAT_HYBRID",
      "WORK_FORMAT_OFFICE",
    ]),
    employmentType: z
      .enum([
        "EMPLOYMENT_TYPE_FULL_TIME",
        "EMPLOYMENT_TYPE_PART_TIME",
        "EMPLOYMENT_TYPE_CONTRACT",
        "EMPLOYMENT_TYPE_INTERNSHIP",
      ])
      .default("EMPLOYMENT_TYPE_FULL_TIME"),
    location: z.string().trim().min(2, "Укажите город размещения"),
    department: z.string().trim().default(""),
    requiredExperienceYears: z.coerce
      .number()
      .int("Укажите целое число лет")
      .min(0)
      .max(50, "Укажите опыт до 50 лет")
      .default(0),
    salaryMin: z.coerce
      .number()
      .min(30000, "Укажите нижнюю границу от 30 000 ₽"),
    salaryMax: z.coerce.number().min(30000, "Укажите верхнюю границу"),
    taxBasis: z
      .enum(["TAX_BASIS_NET", "TAX_BASIS_GROSS"])
      .default("TAX_BASIS_NET"),
    skills: z
      .array(
        z.object({
          skillKey: z.string().min(1),
          displayName: z.string().min(1),
        }),
      )
      .min(2, "Добавьте минимум 2 ключевых навыка для фильтрации"),
    description: z
      .string()
      .trim()
      .max(maxDescription, "Сократите описание")
      .refine(
        (v) => descriptionContent(v).html.length <= maxDescription,
        "Сократите разметку описания",
      )
      .refine(
        (v) => descriptionContent(v).length >= 50,
        "Добавьте описание задач и условий от 50 символов без учёта разметки",
      ),
    includeAssessment: z.boolean().optional(),
    checklistId: z.string().default(""),
  })
  .refine((data) => data.salaryMax >= data.salaryMin, {
    message: "Верхняя граница зарплаты не может быть меньше нижней",
    path: ["salaryMax"],
  });

export type VacancyBuilderValues = z.infer<typeof vacancyBuilderSchema>;

export const stageTransitionSchema = z.object({
  toStage: z.enum([
    "APPLIED",
    "SCREENING",
    "TECH_ASSESSMENT",
    "INTERVIEW",
    "OFFER_PENDING",
    "OFFER_ACCEPTED",
    "HIRED",
    "REJECTED",
    "WITHDRAWN",
    "CANCELLED",
  ]),
  reason: z
    .string()
    .trim()
    .min(3, "Укажите причину решения для журнала аудита"),
  rejectCode: z
    .enum([
      "NOT_QUALIFIED",
      "ASSESSMENT_FAILED",
      "CULTURE_MISMATCH",
      "SALARY_MISMATCH",
      "POSITION_CLOSED",
      "CANDIDATE_NO_SHOW",
    ])
    .optional(),
  scheduledAt: z.string().datetime({ offset: true }).optional(),
  notifyCandidate: z.boolean().default(true),
  notifyManager: z.boolean().default(true),
  meetingFormat: z.enum(["ONLINE_LIVEKIT", "ONSITE"]).default("ONLINE_LIVEKIT"),
  interviewers: z.array(z.string()).default([]),
  comment: z.string().trim().max(1000).optional(),
});

export type StageTransitionValues = z.infer<typeof stageTransitionSchema>;

export const createOfferSchema = z.object({
  positionTitle: z.string().trim().min(3, "Укажите должность"),
  department: z.string().trim().min(2, "Укажите подразделение"),
  salaryNet: z.coerce.number().min(30000, "Укажите оклад на руки"),
  workFormatLabel: z.string().trim().min(3, "Укажите формат работы"),
  startDate: z.string().trim().min(3, "Укажите дату выхода"),
});

export type CreateOfferValues = z.infer<typeof createOfferSchema>;

export const chatMessageSchema = z.object({
  body: z
    .string()
    .trim()
    .min(1, "Введите текст сообщения")
    .max(4000, "Максимальная длина сообщения — 4 000 символов"),
});

export type ChatMessageValues = z.infer<typeof chatMessageSchema>;

export const inviteCompanyMemberSchema = z.object({
  email: z.string().trim().email("Укажите корпоративный email"),
  department: z.string().trim().min(2, "Укажите подразделение"),
  role: z.enum(["ADMIN", "RECRUITER", "HIRING_MANAGER"]),
  accessibleDepartments: z.string().trim().min(2, "Укажите область доступа"),
});

export type InviteCompanyMemberValues = z.infer<
  typeof inviteCompanyMemberSchema
>;
