import type { StoredFile } from "./objects";
import crypto from "crypto";
import {
  calculateAssessmentScore,
  canChangeCompanyMemberRole,
  buildPipelineStages,
  hasAssessment,
  getAllowedNextStages,
  checkOfferEligibility,
  evaluateVacancyReadiness,
} from "@/domain/policies";
import type {
  AuditEventRecord,
  CandidateAssessmentAssignment,
  CandidateProfile,
  ChatMessage,
  CompanyMember,
  CompanyProfile,
  Conversation,
  EvaluationChecklistTemplate,
  HrisIntegrationConfig,
  InAppNotification,
  InterviewCriterionScore,
  InterviewSession,
  JobApplication,
  JobOffer,
  MeetingFormat,
  PipelineStage,
  RejectCode,
  Resume,
  ResumeVersion,
  SessionUser,
  UserRole,
  Vacancy,
} from "@/domain/types";

export interface CareeriaDataStore {
  sessions?: Record<string, number>;
  objects?: Map<string, StoredFile>;
  files?: Map<string, Blob>;
  companyIntegrations?: Map<string, HrisIntegrationConfig>;
  users: Record<string, SessionUser & { password: string }>;
  companies: CompanyProfile[];
  invitations?: (CompanyMember & { expiresAt: string; companyId: string })[];
  companyMembers: CompanyMember[];
  vacancies: Vacancy[];
  candidates: CandidateProfile[];
  shortlists?: Map<string, Set<string>>;
  applications: JobApplication[];
  interviews: InterviewSession[];
  offers: JobOffer[];
  conversations: Conversation[];
  checklists: EvaluationChecklistTemplate[];
  assessments: CandidateAssessmentAssignment[];
  hrisConfig: HrisIntegrationConfig;
  auditEvents: AuditEventRecord[];
  notifications: InAppNotification[];
}

export function createInitialStore(): CareeriaDataStore {
  const users: CareeriaDataStore["users"] = {
    "dmitry.sokolov@mail.ru": {
      id: "usr-cand-sokolov",
      subject: "sub-cand-84920",
      email: "dmitry.sokolov@mail.ru",
      phoneNumber: "+79165551842",
      givenName: "Дмитрий",
      familyName: "Соколов",
      middleName: "Андреевич",
      displayName: "Соколов Дмитрий Андреевич",
      initials: "ДС",
      role: "CANDIDATE",
      candidateId: "cand-sokolov",
      emailVerified: true,
      assuranceLevel: "IDENTITY_VERIFIED",
      password: "Password2026!",
    },
    "e.romanova@careeria.ru": {
      id: "usr-rec-romanova",
      subject: "sub-rec-101",
      email: "e.romanova@careeria.ru",
      phoneNumber: "+79261112233",
      givenName: "Елена",
      familyName: "Романова",
      middleName: "Сергеевна",
      displayName: "Романова Елена Сергеевна",
      initials: "ЕР",
      role: "RECRUITER",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      companyRole: "RECRUITER",
      department: "HR-департамент",
      emailVerified: true,
      assuranceLevel: "ORGANIZATION_ASSERTED",
      password: "Password2026!",
    },
    "a.volkov@careeria.ru": {
      id: "usr-mgr-volkov",
      subject: "sub-mgr-102",
      email: "a.volkov@careeria.ru",
      phoneNumber: "+79262223344",
      givenName: "Алексей",
      familyName: "Волков",
      middleName: "Игоревич",
      displayName: "Волков Алексей Игоревич",
      initials: "АВ",
      role: "HIRING_MANAGER",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      companyRole: "HIRING_MANAGER",
      department: "IT и разработка",
      emailVerified: true,
      assuranceLevel: "ORGANIZATION_ASSERTED",
      password: "Password2026!",
    },
    "v.orlov@careeria.ru": {
      id: "usr-adm-orlov",
      subject: "sub-adm-100",
      email: "v.orlov@careeria.ru",
      phoneNumber: "+79263334455",
      givenName: "Виктор",
      familyName: "Орлов",
      middleName: "Петрович",
      displayName: "Орлов Виктор Петрович",
      initials: "ВО",
      role: "COMPANY_ADMIN",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      companyRole: "OWNER",
      department: "Управление компанией",
      emailVerified: true,
      assuranceLevel: "ORGANIZATION_ASSERTED",
      password: "Password2026!",
    },
  };

  const companies: CompanyProfile[] = [
    {
      companyId: "comp-careeria",
      name: "ООО «Карерия Технологии»",
      legalName:
        "Общество с ограниченной ответственностью «Карерия Технологии»",
      code: "CT",
      inn: "7704891204",
      ogrn: "1247700512908",
      industry: "Enterprise SaaS & HR-Tech платформа",
      website: "https://careeria.tech",
      headquarters: "Москва",
      employeesRange: "250–500 сотрудников",
      verified: true,
      accreditedIt: true,
      description:
        "Разработчик высоконагруженной облачной платформы автоматизации рекрутинга полного цикла, оценки компетенций Live Coding и встроенных видеоинтервью.",
      departments: [
        "Отдел платформы",
        "Отдел основных продуктов",
        "IT и разработка",
        "HR-департамент",
        "Информационная безопасность",
      ],
    },
    {
      companyId: "comp-fintech",
      name: "ФинТех Платформа",
      legalName: "АО «ФинТех Платформа»",
      code: "FP",
      inn: "7813654321",
      ogrn: "1217800112233",
      industry: "Банковский процессинг и DWH",
      website: "https://fintech-platform.ru",
      headquarters: "Санкт-Петербург",
      employeesRange: "1 000+ сотрудников",
      verified: true,
      accreditedIt: true,
      description:
        "Платформа межбанковских расчётов реального времени, аналитических хранилищ данных и корпоративных платёжных шлюзов.",
      departments: ["Системный анализ", "DWH & Data Engineering"],
    },
    {
      companyId: "comp-cloud",
      name: "Cloud Solutions",
      legalName: "ООО «Клауд Солюшенс»",
      code: "CS",
      inn: "7736987412",
      ogrn: "1227700987654",
      industry: "Облачная инфраструктура и Kubernetes",
      website: "https://cloud-solutions.dev",
      headquarters: "Москва / Удаленно",
      employeesRange: "150–300 сотрудников",
      verified: true,
      accreditedIt: true,
      description:
        "Управляемые Kubernetes-кластеры, дизайн-системы панелей управления облаком и инструменты наблюдаемости.",
      departments: ["Cloud Console UI", "Core Infrastructure"],
    },
    {
      companyId: "comp-datastream",
      name: "DataStream",
      legalName: "ООО «ДатаСтрим Аналитика»",
      code: "DS",
      inn: "7709123789",
      ogrn: "1237700456123",
      industry: "Потоковая обработка данных и QA-платформы",
      website: "https://datastream.io",
      headquarters: "Москва",
      employeesRange: "100–250 сотрудников",
      verified: true,
      accreditedIt: false,
      description:
        "Инструменты потоковой доставки событий Apache Kafka и сквозной автоматизации тестирования.",
      departments: ["QA Automation", "Streaming Core"],
    },
  ];

  const companyMembers: CompanyMember[] = [
    {
      memberId: "mem-volkov",
      identityId: "usr-mgr-volkov",
      fullName: "Волков Алексей Игоревич",
      initials: "АВ",
      department: "IT и разработка",
      email: "a.volkov@careeria.ru",
      role: "HIRING_MANAGER",
      accessibleDepartments: "Отдел разработки (3 вакансии)",
      vacanciesCount: 3,
      status: "ACTIVE",
      joinedAt: "2026-09-02T09:00:00Z",
    },
    {
      memberId: "mem-romanova",
      identityId: "usr-rec-romanova",
      fullName: "Романова Елена Сергеевна",
      initials: "ЕР",
      department: "HR-департамент",
      email: "e.romanova@careeria.ru",
      role: "RECRUITER",
      accessibleDepartments: "Все открытые вакансии компании",
      vacanciesCount: 5,
      status: "ACTIVE",
      joinedAt: "2026-09-02T09:10:00Z",
    },
    {
      memberId: "mem-orlov",
      identityId: "usr-adm-orlov",
      fullName: "Орлов Виктор Петрович",
      initials: "ВО",
      department: "Управление компанией",
      email: "v.orlov@careeria.ru",
      role: "OWNER",
      accessibleDepartments: "Полный доступ к настройкам",
      status: "ACTIVE",
      joinedAt: "2026-09-01T08:00:00Z",
    },
  ];

  const checklists: EvaluationChecklistTemplate[] = [
    {
      companyId: "comp-careeria",
      checklistId: "chk-go-senior",
      title: "Эталонный чек-лист Senior Go Backend Developer",
      department: "Отдел платформы",
      seniority: "SENIORITY_LEVEL_SENIOR",
      scoringStrategy: "WEIGHTED",
      autoWeightPercent: 40,
      manualWeightPercent: 60,
      passingScore: 78,
      criteria: [
        {
          id: "crit-arch",
          title: "1. Архитектура решения",
          description:
            "Декомпозиция конкурентности, контроль утечек горутин и отмена по context.Context",
          weight: 1,
        },
        {
          id: "crit-quality",
          title: "2. Качество кода",
          description:
            "Идиоматичный Go 1.23, потокобезопасность, отсутствие data race и чистота обработки ошибок",
          weight: 1,
        },
        {
          id: "crit-db",
          title: "3. Работа с БД",
          description:
            "Транзакции PostgreSQL, уровни изоляции, индексы и паттерн Transactional Outbox",
          weight: 1,
        },
      ],
      taskTitle:
        "Параллельный обработчик задач с ограничением воркеров (ProcessTasks)",
      taskType: "LIVE_CODING",
      timeLimitMinutes: 45,
      updatedAt: "2026-11-10T10:00:00Z",
    },
    {
      companyId: "comp-careeria",
      checklistId: "chk-sys-analyst",
      title:
        "Матрица оценки Ведущего системного аналитика (IDEF0 / C4 / OpenAPI)",
      department: "Отдел основных продуктов",
      seniority: "SENIORITY_LEVEL_LEAD",
      scoringStrategy: "RUBRIC",
      autoWeightPercent: 0,
      manualWeightPercent: 100,
      passingScore: 80,
      criteria: [
        {
          id: "crit-c4",
          title: "1. Проектирование контрактов Protobuf / OpenAPI",
          description:
            "Консистентность ресурсов, версионирование, идемпотентность и коды ошибок",
          weight: 1,
        },
        {
          id: "crit-events",
          title: "2. Событийное моделирование Kafka / Outbox",
          description:
            "Границы агрегатов, Avro-схемы и гарантии доставки At-Least-Once",
          weight: 1,
        },
      ],
      taskTitle: "Декомпозиция сервиса кадровых вебхуков Standard Webhooks",
      taskType: "PRACTICAL_CODE",
      timeLimitMinutes: 60,
      updatedAt: "2026-11-08T14:30:00Z",
    },
  ];

  const vacancies: Vacancy[] = [
    {
      vacancyId: "vac-go-senior",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      companyCode: "CT",
      companyVerified: true,
      accreditedIt: true,
      department: "Отдел платформы",
      authorId: "usr-rec-romanova",
      authorName: "Елена Романова",
      status: "VACANCY_STATUS_PUBLISHED",
      version: 4,
      title: "Старший разработчик серверных систем (Go / PostgreSQL)",
      specialization: "SOFTWARE_DEV",
      seniority: "SENIORITY_LEVEL_SENIOR",
      description:
        "Ищем опытного бэкенд-инженера для проектирования распределенных сервисов с высокой нагрузкой (до 150k RPS). Предстоит разрабатывать архитектуру транзакционных хранилищ, оптимизировать SQL-запросы и координировать масштабирование gRPC-кластеров.",
      responsibilities: [
        "Разработка высоконагруженных серверных компонентов и сервисов обработки данных на Go 1.23.",
        "Проектирование надежной архитектуры решений, оптимизация запросов PostgreSQL и паттерна Transactional Outbox.",
        "Участие в код-ревью, развитие контрактов Protobuf/gRPC и менторинг младших специалистов команды.",
      ],
      conditions: [
        "Полностью удаленный или гибридный формат работы с гибким началом рабочего дня.",
        "ДМС со стоматологией с первого месяца, компенсация техники Apple/ThinkPad и рабочего места.",
        "Прозрачная система профессионального роста, годовой бонус до 20% и регулярный пересмотр дохода.",
      ],
      location: "Москва / Удаленно",
      workFormat: "WORK_FORMAT_REMOTE",
      employmentType: "EMPLOYMENT_TYPE_FULL_TIME",
      requiredExperienceYears: 5,
      compensation: {
        minimum: 380000,
        maximum: 450000,
        currency: "RUB",
        period: "COMPENSATION_PERIOD_MONTH",
        taxBasis: "TAX_BASIS_NET",
        bonus: "Годовой бонус до 20%",
      },
      skills: [
        { skillKey: "go", displayName: "Go" },
        { skillKey: "postgresql", displayName: "PostgreSQL" },
        { skillKey: "microservices", displayName: "Микросервисы" },
        { skillKey: "docker", displayName: "Docker" },
        { skillKey: "kubernetes", displayName: "Kubernetes" },
        { skillKey: "grpc", displayName: "gRPC" },
        { skillKey: "kafka", displayName: "Kafka" },
      ],
      badges: ["Активная вакансия", "Аккредитованная IT"],
      checklistId: "chk-go-senior",
      checklistName: "Эталонный чек-лист Senior Go Backend Developer",
      checklistCriteriaCount: 12,
      pipelineStages: [
        "1. Новый отклик",
        "2. Первичный отбор",
        "3. Тестовое задание",
        "4. Собеседование",
        "5. Оффер",
      ],
      applicationsCount: 8,
      targetDaysToFill: 26,
      daysInWork: 11,
      publishedAt: "2026-12-09T12:15:00Z",
      createdAt: "2026-11-28T10:00:00Z",
      updatedAt: "2026-12-09T12:15:00Z",
    },
    {
      vacancyId: "vac-analyst-lead",
      companyId: "comp-fintech",
      companyName: "ФинТех Платформа",
      companyCode: "FP",
      companyVerified: true,
      accreditedIt: true,
      department: "Системный анализ",
      authorId: "usr-rec-romanova",
      authorName: "Елена Романова",
      status: "VACANCY_STATUS_PUBLISHED",
      version: 2,
      title: "Ведущий системный аналитик (FinTech / DWH)",
      specialization: "ANALYTICS",
      seniority: "SENIORITY_LEVEL_LEAD",
      description:
        "Проектирование банковских интеграционных сценариев, декомпозиция бизнес-требований в детальные технические спецификации OpenAPI, проработка схем сущностей для корпоративного хранилища данных.",
      responsibilities: [
        "Формализация процессов AS-IS и TO-BE в нотациях IDEF0, UML и C4 Model.",
        "Проектирование синхронных REST/gRPC и событийных Kafka/Avro контрактов.",
        "Сопровождение команд разработки и приемочного тестирования по ГОСТ и FURPS+.",
      ],
      conditions: [
        "Гибридный график в Санкт-Петербурге или удаленный формат по РФ.",
        "Гибкая квартальная и годовая бонусная система, расширенный пакет ДМС.",
      ],
      location: "Санкт-Петербург / Гибрид",
      workFormat: "WORK_FORMAT_HYBRID",
      employmentType: "EMPLOYMENT_TYPE_FULL_TIME",
      requiredExperienceYears: 4,
      compensation: {
        minimum: 320000,
        currency: "RUB",
        period: "COMPENSATION_PERIOD_MONTH",
        taxBasis: "TAX_BASIS_NET",
        bonus: "гибкая бонусная система",
      },
      skills: [
        { skillKey: "uml", displayName: "UML" },
        { skillKey: "bpmn", displayName: "BPMN" },
        { skillKey: "sql", displayName: "SQL" },
        { skillKey: "rest-api", displayName: "REST API" },
        { skillKey: "enterprise-arch", displayName: "Enterprise Architecture" },
        { skillKey: "kafka", displayName: "Kafka" },
      ],
      badges: ["Активная вакансия", "Аккредитованная IT"],
      checklistId: "chk-sys-analyst",
      checklistName: "Матрица оценки Ведущего системного аналитика",
      checklistCriteriaCount: 8,
      pipelineStages: [
        "1. Новый отклик",
        "2. Первичный отбор",
        "3. Собеседование",
        "4. Оффер",
      ],
      applicationsCount: 5,
      targetDaysToFill: 26,
      daysInWork: 8,
      publishedAt: "2026-12-08T15:00:00Z",
      createdAt: "2026-12-01T09:00:00Z",
      updatedAt: "2026-12-08T15:00:00Z",
    },
    {
      vacancyId: "vac-frontend-senior",
      companyId: "comp-cloud",
      companyName: "Cloud Solutions",
      companyCode: "CS",
      companyVerified: true,
      accreditedIt: true,
      department: "Cloud Console UI",
      authorId: "usr-rec-romanova",
      authorName: "Елена Романова",
      status: "VACANCY_STATUS_PUBLISHED",
      version: 3,
      title: "Senior Frontend Developer (React / TypeScript)",
      specialization: "SOFTWARE_DEV",
      seniority: "SENIORITY_LEVEL_SENIOR",
      description:
        "Развитие дизайн-системы и комплексных интерактивных панелей управления облачной инфраструктурой. Фокус на оптимизацию Web Vitals, построение архитектуры Next.js App Router + BFF и менторинг коллег.",
      responsibilities: [
        "Архитектура клиентских приложений на Next.js 14, React, TypeScript и TanStack Query.",
        "Интеграция WebSocket-каналов реального времени и WebRTC медиакомпонентов.",
        "Развитие доступных UI-компонентов (WCAG 2.1 AA) и дизайн-токенов Tailwind CSS.",
      ],
      conditions: [
        "Полностью удаленная работа из любого города, официальное оформление по ТК РФ.",
        "Бюджет на профильные конференции и технику с первого рабочего дня.",
      ],
      location: "Полностью удаленно",
      workFormat: "WORK_FORMAT_REMOTE",
      employmentType: "EMPLOYMENT_TYPE_FULL_TIME",
      requiredExperienceYears: 4,
      compensation: {
        minimum: 350000,
        maximum: 420000,
        currency: "RUB",
        period: "COMPENSATION_PERIOD_MONTH",
        taxBasis: "TAX_BASIS_NET",
        bonus: "официальное оформление",
      },
      skills: [
        { skillKey: "react", displayName: "React" },
        { skillKey: "typescript", displayName: "TypeScript" },
        { skillKey: "nextjs", displayName: "Next.js" },
        { skillKey: "tailwindcss", displayName: "Tailwind CSS" },
        { skillKey: "tanstack-query", displayName: "TanStack Query" },
        { skillKey: "vitest", displayName: "Vitest" },
      ],
      badges: ["Горячая вакансия", "Быстрый оффер"],
      checklistId: "chk-go-senior",
      checklistName: "Чек-лист Senior Frontend Engineer",
      checklistCriteriaCount: 10,
      pipelineStages: [
        "1. Новый отклик",
        "2. Первичный отбор",
        "3. Live Coding",
        "4. Оффер",
      ],
      applicationsCount: 12,
      targetDaysToFill: 24,
      daysInWork: 6,
      publishedAt: "2026-12-06T11:20:00Z",
      createdAt: "2026-12-03T11:20:00Z",
      updatedAt: "2026-12-06T11:20:00Z",
    },
    {
      vacancyId: "vac-qa-lead",
      companyId: "comp-datastream",
      companyName: "DataStream",
      companyCode: "DS",
      companyVerified: true,
      accreditedIt: false,
      department: "QA Automation",
      authorId: "usr-rec-romanova",
      authorName: "Елена Романова",
      status: "VACANCY_STATUS_PUBLISHED",
      version: 1,
      title: "QA Automation Lead (Python)",
      specialization: "QA",
      seniority: "SENIORITY_LEVEL_LEAD",
      description:
        "Построение комплексной стратегии сквозного автоматизированного тестирования потоков данных, внедрение тест-фреймворка на базе Python/PyTest, настройка параллельного запуска тестов в CI/CD пайплайнах.",
      responsibilities: [
        "Руководство командой инженеров автоматизации тестирования (6 специалистов).",
        "Развитие контрактного и нагрузочного тестирования gRPC и Kafka потоков.",
      ],
      conditions: [
        "Гибридный формат работы в современном офисе в центре Москвы.",
        "ДМС, оплата спорта и профильных сертификаций.",
      ],
      location: "Москва (Офис / Гибрид)",
      workFormat: "WORK_FORMAT_HYBRID",
      employmentType: "EMPLOYMENT_TYPE_FULL_TIME",
      requiredExperienceYears: 5,
      compensation: {
        minimum: 300000,
        maximum: 370000,
        currency: "RUB",
        period: "COMPENSATION_PERIOD_MONTH",
        taxBasis: "TAX_BASIS_NET",
      },
      skills: [
        { skillKey: "python", displayName: "Python" },
        { skillKey: "pytest", displayName: "PyTest" },
        { skillKey: "selenium", displayName: "Selenium" },
        { skillKey: "cicd", displayName: "CI/CD" },
        { skillKey: "allure", displayName: "Allure" },
        { skillKey: "postman", displayName: "Postman" },
      ],
      badges: ["Активная вакансия", "Лидирование QA-команды"],
      checklistId: "chk-sys-analyst",
      checklistName: "Чек-лист QA Automation Lead",
      checklistCriteriaCount: 9,
      pipelineStages: [
        "1. Новый отклик",
        "2. Первичный отбор",
        "3. Тех. интервью",
        "4. Оффер",
      ],
      applicationsCount: 6,
      targetDaysToFill: 26,
      daysInWork: 9,
      publishedAt: "2026-12-05T09:40:00Z",
      createdAt: "2026-12-01T09:40:00Z",
      updatedAt: "2026-12-05T09:40:00Z",
    },
    {
      vacancyId: "vac-platform-draft",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      companyCode: "CT",
      companyVerified: true,
      accreditedIt: true,
      department: "Информационная безопасность",
      authorId: "usr-rec-romanova",
      authorName: "Елена Романова",
      status: "VACANCY_STATUS_DRAFT",
      version: 1,
      title: "Инженер по безопасности приложений (AppSec / OpenFGA)",
      specialization: "SOFTWARE_DEV",
      seniority: "SENIORITY_LEVEL_SENIOR",
      description:
        "Развитие контура ReBAC-авторизации на базе OpenFGA, аудит защищённости OAuth 2.0 / OIDC потоков, проверка криптографических подписей вебхуков и изоляции песочницы запуска кода.",
      responsibilities: [
        "Моделирование и тестирование политик доступа OpenFGA.",
        "Развитие DevSecOps проверок в конвейерах CI/CD.",
      ],
      conditions: ["Удаленная работа по РФ, аккредитованная ИТ-компания."],
      location: "Москва / Удаленно",
      workFormat: "WORK_FORMAT_REMOTE",
      employmentType: "EMPLOYMENT_TYPE_FULL_TIME",
      requiredExperienceYears: 4,
      compensation: {
        minimum: 360000,
        maximum: 430000,
        currency: "RUB",
        period: "COMPENSATION_PERIOD_MONTH",
        taxBasis: "TAX_BASIS_NET",
      },
      skills: [
        { skillKey: "go", displayName: "Go" },
        { skillKey: "openfga", displayName: "OpenFGA" },
        { skillKey: "oauth2", displayName: "OAuth 2.0 / OIDC" },
        { skillKey: "kubernetes", displayName: "Kubernetes" },
      ],
      badges: ["Черновик"],
      checklistId: "chk-go-senior",
      checklistName: "Эталонный чек-лист Senior Go Backend Developer",
      checklistCriteriaCount: 12,
      pipelineStages: [
        "1. Новый отклик",
        "2. Первичный отбор",
        "3. Тестовое задание",
        "4. Собеседование",
        "5. Оффер",
      ],
      applicationsCount: 0,
      targetDaysToFill: 26,
      daysInWork: 0,
      createdAt: "2026-12-09T10:00:00Z",
      updatedAt: "2026-12-09T10:00:00Z",
    },
  ];

  const candidates: CandidateProfile[] = [
    {
      candidateId: "cand-sokolov",
      publicCode: "#84920",
      identityId: "usr-cand-sokolov",
      familyName: "Соколов",
      givenName: "Дмитрий",
      middleName: "Андреевич",
      displayName: "Соколов Дмитрий Андреевич",
      initials: "ДС",
      headline:
        "Старший разработчик программного обеспечения (Senior Go Backend)",
      about:
        "Проектирую отказоустойчивые микросервисы на Go с транзакционными хранилищами PostgreSQL, паттерном Transactional Outbox и событийной интеграцией Apache Kafka.",
      location: "г. Москва",
      timezone: "Europe/Moscow",
      totalExperienceYears: 6,
      expectedSalaryNet: 400000,
      currency: "RUB",
      preferredFormats: ["WORK_FORMAT_REMOTE", "WORK_FORMAT_HYBRID"],
      noticePeriodLabel: "2 недели",
      englishLevel: "Английский (B2 — Upper-Intermediate)",
      searchStatus: "JOB_SEARCH_STATUS_OPEN_TO_WORK",
      visibility: "PROFILE_VISIBILITY_RECRUITERS",
      contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
      phone: "+7 (916) 555-18-42",
      email: "d.sokolov@mail.ru",
      telegram: "@dmitry_sokolov",
      github: "github.com/dmitry-sokolov",
      contactsUnlockedForCompanyIds: [],
      skills: [
        {
          skillKey: "go",
          displayName: "Язык Go (Golang 1.23)",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 5,
          verifiedScore: 98,
          subTags: ["Go 1.23", "Concurrency"],
        },
        {
          skillKey: "postgresql",
          displayName: "Базы данных PostgreSQL",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 5,
          subTags: ["SQL", "pgx / sqlc"],
        },
        {
          skillKey: "grpc",
          displayName: "Проектирование API (gRPC & Protobuf)",
          selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
          years: 4,
          subTags: ["REST/gRPC"],
        },
        {
          skillKey: "kafka",
          displayName: "Очереди сообщений Apache Kafka",
          selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
          years: 3,
          subTags: ["Kafka/RabbitMQ", "Outbox"],
        },
        {
          skillKey: "docker",
          displayName: "Контейнеризация Docker & Kubernetes",
          selfAssessedLevel: "SKILL_LEVEL_INTERMEDIATE",
          years: 3,
          subTags: ["Docker Compose", "K8s basics"],
        },
        {
          skillKey: "microservices",
          displayName: "Микросервисы и авторизация (RBAC / ReBAC)",
          selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
          years: 4,
          subTags: ["OpenFGA", "JWT"],
        },
      ],
      experiences: [
        {
          experienceId: "exp-1",
          title: "Ведущий разработчик / Руководитель группы (Team Lead)",
          companyName: "ООО «ФинТех Решения»",
          companySubtitle: "Высоконагруженная банковская платформа",
          description:
            "Разработка и сопровождение высоконагруженных серверных приложений до 25k RPS, микросервисная архитектура, оптимизация запросов к БД. Внедрение асинхронной обработки сообщений (Apache Kafka) и снижение задержки p99 отклика сервисов на 35%.",
          startedOn: { year: 2023, month: 8, day: 1 },
          tags: [
            "Go (Golang)",
            "PostgreSQL",
            "Apache Kafka",
            "gRPC",
            "Prometheus",
          ],
          version: 1,
        },
        {
          experienceId: "exp-2",
          title: "Senior Backend Developer",
          companyName: "ИТ-Холдинг / E-commerce платформы",
          description:
            "Разработка платежного шлюза и сервиса биллинга. Интеграция с 12 банковскими эквайрингами, построение отказоустойчивой архитектуры ретраев и идемпотентности запросов.",
          startedOn: { year: 2020, month: 6, day: 1 },
          endedOn: { year: 2023, month: 7, day: 31 },
          tags: ["Go", "Redis", "Docker", "CI/CD"],
          version: 1,
        },
      ],
      educations: [
        {
          educationId: "edu-1",
          institution: "МГТУ «СТАНКИН»",
          degree: "Специалитет",
          fieldOfStudy:
            "Прикладная информатика (Высшее образование, Информационные системы и технологии)",
          program: "Диплом с отличием по направлению распределенных систем",
          startedOn: { year: 2015, month: 9, day: 1 },
          endedOn: { year: 2020, month: 6, day: 30 },
          version: 1,
        },
      ],
      resumes: [
        {
          resumeId: "res-main",
          candidateId: "cand-sokolov",
          title: "Резюме_Соколов_Разработчик_2026.pdf",
          language: "ru",
          isPrimary: true,
          activeVersionId: "rv-1",
          versions: [
            {
              resumeVersionId: "rv-1",
              resumeId: "res-main",
              ordinal: 1,
              originalFilename: "Резюме_Соколов_Разработчик_2026.pdf",
              mimeType: "application/pdf",
              sizeBytes: 1468006,
              status: "RESUME_VERSION_STATUS_READY",
              checksum: "sha256:9f86d081884c7d659a2feaa0c55ad015",
              createdAt: "2026-12-08T14:20:00Z",
              readyAt: "2026-12-08T14:20:02Z",
              version: 1,
            },
          ],
          updatedAt: "2026-12-08T14:20:02Z",
          version: 1,
        },
        {
          resumeId: "res-arch",
          candidateId: "cand-sokolov",
          title: "Резюме_Соколов_Архитектор.docx",
          language: "ru",
          isPrimary: false,
          activeVersionId: "rv-2",
          versions: [
            {
              resumeVersionId: "rv-2",
              resumeId: "res-arch",
              ordinal: 1,
              originalFilename: "Резюме_Соколов_Архитектор.docx",
              mimeType:
                "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
              sizeBytes: 2202009,
              status: "RESUME_VERSION_STATUS_READY",
              checksum: "sha256:4b227777d4dd1fc61c6f884f48641d02",
              createdAt: "2026-01-12T11:00:00Z",
              readyAt: "2026-01-12T11:00:03Z",
              version: 1,
            },
          ],
          updatedAt: "2026-01-12T11:00:03Z",
          version: 1,
        },
      ],
      version: 3,
      updatedAt: "2026-12-09T14:20:00Z",
    },
    {
      candidateId: "cand-morozov",
      publicCode: "#71204",
      identityId: "usr-cand-morozov",
      familyName: "Морозов",
      givenName: "Алексей",
      displayName: "Морозов Алексей Владимирович",
      initials: "АМ",
      headline: "Senior Backend Developer (Go / Distributed Systems)",
      about:
        "7 лет разработки распределённых сервисов, кластеров PostgreSQL и брокеров сообщений.",
      location: "г. Санкт-Петербург",
      timezone: "Europe/Moscow",
      totalExperienceYears: 7,
      expectedSalaryNet: 430000,
      currency: "RUB",
      preferredFormats: ["WORK_FORMAT_REMOTE"],
      noticePeriodLabel: "2 недели",
      englishLevel: "Английский (C1 — Advanced)",
      searchStatus: "JOB_SEARCH_STATUS_OPEN_TO_WORK",
      visibility: "PROFILE_VISIBILITY_RECRUITERS",
      contactVisibility: "CONTACT_VISIBILITY_AUTHORIZED_RECRUITERS",
      phone: "+7 (921) 740-11-90",
      email: "a.morozov@devmail.ru",
      telegram: "@alex_morozov_go",
      github: "github.com/alexmorozov",
      contactsUnlockedForCompanyIds: ["comp-careeria"],
      skills: [
        {
          skillKey: "go",
          displayName: "Go",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 6,
        },
        {
          skillKey: "postgresql",
          displayName: "PostgreSQL",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 7,
        },
        {
          skillKey: "kubernetes",
          displayName: "Kubernetes",
          selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
          years: 4,
        },
        {
          skillKey: "grpc",
          displayName: "gRPC",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 5,
        },
        {
          skillKey: "kafka",
          displayName: "Kafka",
          selfAssessedLevel: "SKILL_LEVEL_ADVANCED",
          years: 4,
        },
      ],
      experiences: [
        {
          experienceId: "exp-m1",
          title: "Principal Go Engineer",
          companyName: "CloudCore Systems",
          description:
            "Проектирование ядра оркестрации микросервисов и шардирования PostgreSQL.",
          startedOn: { year: 2021, month: 3, day: 1 },
          tags: ["Go", "PostgreSQL", "Kubernetes", "gRPC"],
          version: 1,
        },
      ],
      educations: [
        {
          educationId: "edu-m1",
          institution: "Университет ИТМО",
          degree: "Магистратура",
          fieldOfStudy: "Программная инженерия",
          endedOn: { year: 2019, month: 6, day: 30 },
          version: 1,
        },
      ],
      resumes: [],
      version: 1,
      updatedAt: "2026-12-08T11:00:00Z",
    },
    {
      candidateId: "cand-vasilyev",
      publicCode: "#69411",
      identityId: "usr-cand-vasilyev",
      familyName: "Васильев",
      givenName: "Константин",
      displayName: "Васильев Константин Сергеевич",
      initials: "КВ",
      headline: "Go / Cloud Архитектор",
      about:
        "Архитектор облачных сервисов, Kubernetes операторов и высоконагруженных API.",
      location: "г. Москва",
      timezone: "Europe/Moscow",
      totalExperienceYears: 8,
      expectedSalaryNet: 450000,
      currency: "RUB",
      preferredFormats: ["WORK_FORMAT_HYBRID", "WORK_FORMAT_REMOTE"],
      noticePeriodLabel: "1 месяц",
      englishLevel: "Английский (B2)",
      searchStatus: "JOB_SEARCH_STATUS_OPEN_TO_OFFERS",
      visibility: "PROFILE_VISIBILITY_RECRUITERS",
      contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
      phone: "+7 (903) 881-55-19",
      email: "k.vasilyev@cloudarch.ru",
      telegram: "@k_vasilyev",
      github: "github.com/kvasilyev",
      contactsUnlockedForCompanyIds: [],
      skills: [
        {
          skillKey: "go",
          displayName: "Go",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 7,
        },
        {
          skillKey: "docker",
          displayName: "Docker",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 7,
        },
        {
          skillKey: "kubernetes",
          displayName: "Kubernetes",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 6,
        },
        {
          skillKey: "microservices",
          displayName: "Микросервисы",
          selfAssessedLevel: "SKILL_LEVEL_EXPERT",
          years: 7,
        },
      ],
      experiences: [
        {
          experienceId: "exp-v1",
          title: "Cloud Architect",
          companyName: "InfraScale",
          description:
            "Разработка Kubernetes контроллеров и сервисной сетки Envoy/gRPC.",
          startedOn: { year: 2020, month: 2, day: 1 },
          tags: ["Go", "Kubernetes", "Envoy"],
          version: 1,
        },
      ],
      educations: [],
      resumes: [],
      version: 1,
      updatedAt: "2026-12-07T16:15:00Z",
    },
  ];

  const offers: JobOffer[] = [
    {
      offerId: "off-2026-904",
      offerNumber: "OFF-2026-904",
      applicationId: "app-2026-481",
      vacancyId: "vac-go-senior",
      candidateId: "cand-sokolov",
      positionTitle: "Старший разработчик ПО",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел основных продуктов",
      salaryNet: 430000,
      currency: "RUB",
      workFormatLabel: "Удаленная работа (полный день 5/2)",
      startDate: "21 декабря 2026 г.",
      expiresAt: "18 декабря 2026 г.",
      benefits: [
        "ДМС со стоматологией",
        "Годовой бонус до 20%",
        "Техника Apple / ThinkPad",
        "Обучение за счет компании",
      ],
      digitalSignatureVerified: false,
      managerApproved: true,
      status: "SENT",
      createdAt: "2026-12-09T10:30:00Z",
      updatedAt: "2026-12-09T10:45:00Z",
    },
  ];

  const interviews: InterviewSession[] = [
    {
      interviewId: "iv-sokolov-go",
      applicationId: "app-2026-481",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик ПО",
      candidateId: "cand-sokolov",
      candidateName: "Дмитрий Соколов",
      candidateInitials: "ДС",
      type: "TECHNICAL",
      format: "ONLINE_LIVEKIT",
      status: "IN_PROGRESS",
      scheduledAt: "2026-12-09T15:00:00Z",
      durationMinutes: 60,
      livekitRoomName: "careeria-room-sokolov-481",
      interviewerNames: [
        "Алексей Волков (Руководитель)",
        "Елена Романова (Рекрутер)",
      ],
      taskTitle:
        "Параллельный обработчик очереди задач с ограничением воркеров",
      taskDescription:
        "Реализуйте функцию ProcessTasks(ctx context.Context, tasks []int, limit int) []string, которая конкурентно обрабатывает входной срез задач с ограничением не более limit одновременных горутин, сохраняет порядок результатов, потокобезопасно записывает ответы и корректно завершает работу при отмене контекста ctx.",
      taskConstraints: [
        "Не более limit одновременно активных воркеров (семафор на буферизованном канале).",
        "Отсутствие гонок данных (проверка флагом go test -race).",
        "Немедленное прекращение запуска новых задач при ctx.Done().",
        "Лимит ресурсов песочницы Code Execution Runner: 2 vCPU, 512 МБ RAM.",
      ],
      language: "go",
      code: `package main

import (
\t"context"
\t"fmt"
\t"sync"
)

// ProcessTasks выполняет параллельную обработку очереди с ограничением воркеров
func ProcessTasks(ctx context.Context, tasks []int, limit int) []string {
\tif limit <= 0 {
\t\tlimit = 1
\t}
\tresults := make([]string, len(tasks))
\tsem := make(chan struct{}, limit)
\tvar mu sync.Mutex
\tvar wg sync.WaitGroup

\tfor idx, taskID := range tasks {
\t\tif ctx.Err() != nil {
\t\t\tbreak
\t\t}
\t\twg.Add(1)
\t\tsem <- struct{}{}
\t\tgo func(i, val int) {
\t\t\tdefer wg.Done()
\t\t\tdefer func() { <-sem }()
\t\t\tselect {
\t\t\tcase <-ctx.Done():
\t\t\t\treturn
\t\t\tdefault:
\t\t\t\tprocessed := fmt.Sprintf("task-%d:ok", val)
\t\t\t\tmu.Lock()
\t\t\t\tresults[i] = processed
\t\t\t\tmu.Unlock()
\t\t\t}
\t\t}(idx, taskID)
\t}

\twg.Wait()
\treturn results
}`,
      testResults: [
        {
          id: "tc-1",
          name: "Тест 1: Базовый",
          category: "BASIC",
          passed: true,
          durationMs: 14,
          memoryMb: 18.4,
          details: "Обработано 32 задачи при limit=4, порядок сохранён (14 мс)",
        },
        {
          id: "tc-2",
          name: "Тест 2: Граничные случаи",
          category: "EDGE_CASES",
          passed: true,
          durationMs: 9,
          memoryMb: 16.2,
          details:
            "Пустой список, limit=1 и отмена context.WithCancel пройдены без утечек горутин",
        },
        {
          id: "tc-3",
          name: "Тест 3: Нагрузка",
          category: "LOAD",
          passed: true,
          durationMs: 62,
          memoryMb: 44.8,
          details:
            "10 000 задач при limit=32, детектор гонок (-race): 0 предупреждений",
        },
      ],
      checklistCriteria: [
        {
          criterionId: "c1",
          title: "1. Архитектура решения",
          weight: 1,
          score: 5,
        },
        { criterionId: "c2", title: "2. Качество кода", weight: 1, score: 5 },
        { criterionId: "c3", title: "3. Работа с БД", weight: 1, score: 4 },
      ],
    },
    {
      interviewId: "iv-morozov-done",
      applicationId: "app-kan-morozov",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      candidateId: "cand-morozov",
      candidateName: "Алексей Морозов",
      candidateInitials: "АМ",
      type: "TECHNICAL",
      format: "ONLINE_LIVEKIT",
      status: "COMPLETED",
      scheduledAt: "2026-12-08T14:00:00Z",
      durationMinutes: 60,
      livekitRoomName: "careeria-room-morozov",
      interviewerNames: ["Алексей Волков (Руководитель)"],
      taskTitle: "Transactional Outbox Worker",
      taskDescription:
        "Реализация идемпотентного воркера чтения outbox_messages.",
      taskConstraints: [],
      language: "go",
      code: "package outbox // решение проверено",
      testResults: [
        {
          id: "tc-m1",
          name: "Тест 1: Идемпотентность",
          category: "BASIC",
          passed: true,
          durationMs: 18,
          memoryMb: 21,
          details: "Все тесты пройдены",
        },
      ],
      checklistCriteria: [
        {
          criterionId: "c1",
          title: "1. Архитектура решения",
          weight: 1,
          score: 5,
        },
        { criterionId: "c2", title: "2. Качество кода", weight: 1, score: 5 },
        { criterionId: "c3", title: "3. Работа с БД", weight: 1, score: 4 },
      ],
      feedback: {
        feedbackId: "fb-morozov",
        interviewId: "iv-morozov-done",
        reviewerId: "usr-mgr-volkov",
        reviewerName: "Алексей Волков",
        criteria: [
          {
            criterionId: "c1",
            title: "1. Архитектура решения",
            weight: 1,
            score: 5,
          },
          { criterionId: "c2", title: "2. Качество кода", weight: 1, score: 5 },
          { criterionId: "c3", title: "3. Работа с БД", weight: 1, score: 4 },
        ],
        averageScore: 4.8,
        recommended: true,
        summaryNote:
          "Глубокое понимание PostgreSQL блокировок SKIP LOCKED и архитектуры Go.",
        codeSnapshot: "package outbox",
        passedTests: 3,
        totalTests: 3,
        submittedAt: "2026-12-08T15:05:00Z",
        immutable: true,
      },
    },
  ];

  const applications: JobApplication[] = [
    {
      applicationId: "app-2026-481",
      applicationCode: "#APP-2026-481",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик программного обеспечения",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел основных продуктов",
      candidateId: "cand-sokolov",
      candidateName: "Дмитрий Соколов",
      candidateInitials: "ДС",
      candidateHeadline: "Senior Go Developer • Опыт 6 лет",
      candidateExperienceYears: 6,
      candidateSkills: ["Go 1.23", "PostgreSQL", "Kafka"],
      resumeId: "res-main",
      resumeFilename: "Резюме_Соколов_Разработчик_2026.pdf",
      source: "Отклик с платформы",
      currentStage: "OFFER_PENDING",
      matchScore: 96,
      waitingHours: 1,
      managerApproved: true,
      managerApprovalNote: "Согласован руководителем А. Волковым",
      interviewScore: 4.7,
      interviewId: "iv-sokolov-go",
      offerId: "off-2026-904",
      hrisSyncStatus: "NOT_SENT",
      transitions: [
        {
          id: "tr-1",
          applicationId: "app-2026-481",
          fromStage: null,
          toStage: "APPLIED",
          actorId: "usr-cand-sokolov",
          actorName: "Дмитрий Соколов",
          actorRole: "CANDIDATE",
          reason: "Подан отклик с прикреплённым основным резюме PDF",
          occurredAt: "2026-11-10T09:20:00Z",
        },
        {
          id: "tr-2",
          applicationId: "app-2026-481",
          fromStage: "APPLIED",
          toStage: "SCREENING",
          actorId: "usr-rec-romanova",
          actorName: "Елена Романова",
          actorRole: "RECRUITER",
          reason:
            "Первичный скрининг пройден за 4 часа (96% совпадение навыков)",
          occurredAt: "2026-11-12T11:00:00Z",
        },
        {
          id: "tr-3",
          applicationId: "app-2026-481",
          fromStage: "SCREENING",
          toStage: "TECH_ASSESSMENT",
          actorId: "usr-rec-romanova",
          actorName: "Елена Романова",
          actorRole: "RECRUITER",
          reason: "Назначено проверочное тестирование по архитектуре Go и SQL",
          occurredAt: "2026-11-14T10:00:00Z",
        },
        {
          id: "tr-4",
          applicationId: "app-2026-481",
          fromStage: "TECH_ASSESSMENT",
          toStage: "INTERVIEW",
          actorId: "usr-mgr-volkov",
          actorName: "Алексей Волков",
          actorRole: "HIRING_MANAGER",
          reason:
            "Тест сдан на 98/100, назначено онлайн-интервью с Live Coding",
          occurredAt: "2026-11-17T15:00:00Z",
        },
        {
          id: "tr-5",
          applicationId: "app-2026-481",
          fromStage: "INTERVIEW",
          toStage: "OFFER_PENDING",
          actorId: "usr-rec-romanova",
          actorName: "Елена Романова",
          actorRole: "RECRUITER",
          reason:
            "Сформировано и отправлено официальное предложение о работе № OFF-2026-904",
          occurredAt: "2026-12-09T10:45:00Z",
        },
      ],
      appliedAt: "2026-11-10T09:20:00Z",
      updatedAt: "2026-12-09T10:45:00Z",
    },
    {
      applicationId: "app-kan-sokolov-screen",
      applicationCode: "#APP-2026-512",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел платформы",
      candidateId: "cand-sokolov",
      candidateName: "Дмитрий Соколов",
      candidateInitials: "ДС",
      candidateHeadline: "Senior Go Developer • Опыт 6 лет",
      candidateExperienceYears: 6,
      candidateSkills: ["Go 1.23", "PostgreSQL", "Kafka"],
      resumeId: "res-arch",
      resumeFilename: "Резюме_Соколов_Архитектор.docx",
      source: "Шорт-лист базы талантов",
      currentStage: "SCREENING",
      matchScore: 96,
      waitingHours: 2,
      managerApproved: true,
      managerApprovalNote: "Согласован руководителем ✓",
      transitions: [
        {
          id: "tr-s1",
          applicationId: "app-kan-sokolov-screen",
          fromStage: null,
          toStage: "APPLIED",
          actorId: "usr-rec-romanova",
          actorName: "Елена Романова",
          actorRole: "RECRUITER",
          reason: "Кандидат добавлен в воронку Отдела платформы",
          occurredAt: "2026-12-08T10:15:00Z",
        },
        {
          id: "tr-s2",
          applicationId: "app-kan-sokolov-screen",
          fromStage: "APPLIED",
          toStage: "SCREENING",
          actorId: "usr-mgr-volkov",
          actorName: "Алексей Волков",
          actorRole: "HIRING_MANAGER",
          reason:
            "Успешный отбор и согласование руководителем для перевода на собеседование",
          occurredAt: "2026-12-09T11:30:00Z",
        },
      ],
      appliedAt: "2026-12-08T10:15:00Z",
      updatedAt: "2026-12-09T11:30:00Z",
    },
    {
      applicationId: "app-kan-petrov",
      applicationCode: "#APP-2026-519",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел платформы",
      candidateId: "cand-petrov",
      candidateName: "Иван Петров",
      candidateInitials: "ИП",
      candidateHeadline: "Go-разработчик • 3 года опыта",
      candidateExperienceYears: 3,
      candidateSkills: ["Go", "PostgreSQL"],
      source: "Отклик с сайта • 10:42",
      currentStage: "APPLIED",
      matchScore: 78,
      waitingHours: 3,
      managerApproved: false,
      transitions: [
        {
          id: "tr-p1",
          applicationId: "app-kan-petrov",
          fromStage: null,
          toStage: "APPLIED",
          actorId: "cand-petrov",
          actorName: "Иван Петров",
          actorRole: "CANDIDATE",
          reason: "Отклик через публичный каталог вакансий",
          occurredAt: "2026-12-09T10:42:00Z",
        },
      ],
      appliedAt: "2026-12-09T10:42:00Z",
      updatedAt: "2026-12-09T10:42:00Z",
    },
    {
      applicationId: "app-kan-smirnov",
      applicationCode: "#APP-2026-515",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел платформы",
      candidateId: "cand-smirnov",
      candidateName: "Сергей Смирнов",
      candidateInitials: "СС",
      candidateHeadline: "Backend Engineer • 4 года",
      candidateExperienceYears: 4,
      candidateSkills: ["Go", "Docker", "gRPC"],
      source: "Отклик с сайта • Вчера",
      currentStage: "APPLIED",
      matchScore: 84,
      waitingHours: 5,
      managerApproved: false,
      transitions: [
        {
          id: "tr-sm1",
          applicationId: "app-kan-smirnov",
          fromStage: null,
          toStage: "APPLIED",
          actorId: "cand-smirnov",
          actorName: "Сергей Смирнов",
          actorRole: "CANDIDATE",
          reason: "Отклик через публичный каталог вакансий",
          occurredAt: "2026-12-08T18:20:00Z",
        },
      ],
      appliedAt: "2026-12-08T18:20:00Z",
      updatedAt: "2026-12-08T18:20:00Z",
    },
    {
      applicationId: "app-kan-semenova",
      applicationCode: "#APP-2026-508",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел платформы",
      candidateId: "cand-semenova",
      candidateName: "Мария Семенова",
      candidateInitials: "МС",
      candidateHeadline: "Golang Dev • 2.5 года",
      candidateExperienceYears: 3,
      candidateSkills: ["Go", "REST API"],
      source: "Импорт из архива • 2 дня",
      currentStage: "APPLIED",
      matchScore: 71,
      waitingHours: 14,
      managerApproved: false,
      transitions: [
        {
          id: "tr-sem1",
          applicationId: "app-kan-semenova",
          fromStage: null,
          toStage: "APPLIED",
          actorId: "cand-semenova",
          actorName: "Мария Семенова",
          actorRole: "CANDIDATE",
          reason: "Поступление анкеты на рассмотрение",
          occurredAt: "2026-12-07T15:00:00Z",
        },
      ],
      appliedAt: "2026-12-07T15:00:00Z",
      updatedAt: "2026-12-07T15:00:00Z",
    },
    {
      applicationId: "app-kan-kozlov",
      applicationCode: "#APP-2026-504",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел платформы",
      candidateId: "cand-kozlov",
      candidateName: "Андрей Козлов",
      candidateInitials: "АК",
      candidateHeadline: "Middle+ Go Developer • Опыт 4 года",
      candidateExperienceYears: 4,
      candidateSkills: ["Go", "gRPC", "Redis"],
      source: "Скрининг завершен, ожидает резюме тимлида",
      currentStage: "SCREENING",
      matchScore: 86,
      waitingHours: 6,
      managerApproved: false,
      transitions: [
        {
          id: "tr-k1",
          applicationId: "app-kan-kozlov",
          fromStage: "APPLIED",
          toStage: "SCREENING",
          actorId: "usr-rec-romanova",
          actorName: "Елена Романова",
          actorRole: "RECRUITER",
          reason:
            "Отправлен на согласование нанимающему руководителю А. Волкову",
          occurredAt: "2026-12-08T16:40:00Z",
        },
      ],
      appliedAt: "2026-12-07T12:00:00Z",
      updatedAt: "2026-12-08T16:40:00Z",
    },
    {
      applicationId: "app-kan-morozov",
      applicationCode: "#APP-2026-492",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел платформы",
      candidateId: "cand-morozov",
      candidateName: "Алексей Морозов",
      candidateInitials: "АМ",
      candidateHeadline: "Senior Backend Developer • Опыт 7 лет",
      candidateExperienceYears: 7,
      candidateSkills: ["Go", "PostgreSQL", "Kubernetes", "gRPC"],
      source: "Техническое интервью проведено",
      currentStage: "INTERVIEW",
      matchScore: 95,
      waitingHours: 4,
      managerApproved: true,
      interviewScore: 4.8,
      interviewId: "iv-morozov-done",
      transitions: [
        {
          id: "tr-m1",
          applicationId: "app-kan-morozov",
          fromStage: "SCREENING",
          toStage: "INTERVIEW",
          actorId: "usr-rec-romanova",
          actorName: "Елена Романова",
          actorRole: "RECRUITER",
          reason: "Проведено техническое интервью, оценка эксперта 4.8 из 5.0",
          occurredAt: "2026-12-08T15:05:00Z",
        },
      ],
      appliedAt: "2026-12-03T09:00:00Z",
      updatedAt: "2026-12-08T15:05:00Z",
    },
    {
      applicationId: "app-kan-vasilyev",
      applicationCode: "#APP-2026-497",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел платформы",
      candidateId: "cand-vasilyev",
      candidateName: "Константин Васильев",
      candidateInitials: "КВ",
      candidateHeadline: "Go / Cloud Архитектор",
      candidateExperienceYears: 8,
      candidateSkills: ["Go", "Kubernetes", "Docker"],
      source: "Прямой отклик",
      currentStage: "INTERVIEW",
      matchScore: 91,
      waitingHours: 2,
      managerApproved: true,
      nextInterviewLabel: "Интервью завтра в 11:00",
      transitions: [
        {
          id: "tr-v1",
          applicationId: "app-kan-vasilyev",
          fromStage: "SCREENING",
          toStage: "INTERVIEW",
          actorId: "usr-rec-romanova",
          actorName: "Елена Романова",
          actorRole: "RECRUITER",
          reason: "Назначено архитектурное интервью в LiveKit комнате",
          occurredAt: "2026-12-09T09:30:00Z",
        },
      ],
      appliedAt: "2026-12-05T11:00:00Z",
      updatedAt: "2026-12-09T09:30:00Z",
    },
    {
      applicationId: "app-kan-gromov",
      applicationCode: "#APP-2026-440",
      vacancyId: "vac-go-senior",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyId: "comp-careeria",
      companyName: "ООО «Карерия Технологии»",
      department: "Отдел платформы",
      candidateId: "cand-gromov",
      candidateName: "Павел Громов",
      candidateInitials: "ПГ",
      candidateHeadline: "Senior Go-разработчик",
      candidateExperienceYears: 6,
      candidateSkills: ["Go", "PostgreSQL", "Kafka"],
      source: "Оффер подписан • Выход: 1 декабря",
      currentStage: "HIRED",
      matchScore: 97,
      waitingHours: 0,
      managerApproved: true,
      interviewScore: 4.9,
      hrisSyncStatus: "SYNCED_1C",
      hrisDocumentNumber: "№ПР-00412",
      transitions: [
        {
          id: "tr-g1",
          applicationId: "app-kan-gromov",
          fromStage: "OFFER_ACCEPTED",
          toStage: "HIRED",
          actorId: "usr-adm-orlov",
          actorName: "1С:ЗУП Вебхук",
          actorRole: "COMPANY_ADMIN",
          reason:
            "Получено подтверждение о приеме сотрудника в штат (Документ №ПР-00412, 420 000 ₽ на руки)",
          occurredAt: "2026-12-09T16:30:00Z",
        },
      ],
      appliedAt: "2026-11-05T10:00:00Z",
      updatedAt: "2026-12-09T16:30:00Z",
    },
    {
      applicationId: "app-sokolov-cloud",
      applicationCode: "#APP-2026-501",
      vacancyId: "vac-frontend-senior",
      vacancyTitle: "Senior Frontend Developer (React / TypeScript)",
      companyId: "comp-cloud",
      companyName: "Cloud Solutions",
      department: "Cloud Console UI",
      candidateId: "cand-sokolov",
      candidateName: "Дмитрий Соколов",
      candidateInitials: "ДС",
      candidateHeadline: "Fullstack / Backend Engineer",
      candidateExperienceYears: 6,
      candidateSkills: ["TypeScript", "Next.js", "Go"],
      resumeId: "res-main",
      resumeFilename: "Резюме_Соколов_Разработчик_2026.pdf",
      source: "Отклик с платформы",
      currentStage: "TECH_ASSESSMENT",
      matchScore: 85,
      waitingHours: 4,
      managerApproved: true,
      transitions: [
        {
          id: "tr-cl1",
          applicationId: "app-sokolov-cloud",
          fromStage: "SCREENING",
          toStage: "TECH_ASSESSMENT",
          actorId: "usr-rec-romanova",
          actorName: "HR Cloud Solutions",
          actorRole: "RECRUITER",
          reason: "Открыт доступ к проверочному тесту по архитектуре Web & API",
          occurredAt: "2026-12-08T12:00:00Z",
        },
      ],
      appliedAt: "2026-12-06T14:00:00Z",
      updatedAt: "2026-12-08T12:00:00Z",
    },
  ];

  const conversations: Conversation[] = [
    {
      conversationId: "conv-481",
      contextType: "APPLICATION",
      applicationId: "app-2026-481",
      vacancyTitle: "Старший разработчик программного обеспечения",
      companyName: "ООО «Карерия Технологии»",
      participantName: "Елена Романова",
      participantInitials: "ЕР",
      participantSubtitle: "Ведущий IT-рекрутер • В сети",
      participantOnline: true,
      readOnly: false,
      unreadCount: 1,
      updatedAt: "2026-12-09T10:45:00Z",
      messages: [
        {
          messageId: "msg-1",
          conversationId: "conv-481",
          senderId: "usr-rec-romanova",
          senderName: "Елена Романова",
          senderInitials: "ЕР",
          senderRole: "RECRUITER",
          body: "Дмитрий, здравствуйте! Ваше резюме одобрено руководителем. Выберите удобное время для онлайн-собеседования на нашей платформе:",
          interviewWidget: {
            interviewId: "iv-sokolov-go",
            scheduledLabel: "14 ноября, 15:00 — Встреча проведена ✓",
            completed: true,
          },
          reactions: [{ emoji: "👍", count: 1 }],
          readByRecipient: true,
          createdAt: "2026-11-14T14:10:00Z",
        },
        {
          messageId: "msg-2",
          conversationId: "conv-481",
          senderId: "usr-cand-sokolov",
          senderName: "Дмитрий Соколов",
          senderInitials: "ДС",
          senderRole: "CANDIDATE",
          body: "Елена, добрый день! Спасибо за отличную организацию технического собеседования — встроенный редактор кода и видеосвязь в одном окне очень удобны.",
          reactions: [],
          readByRecipient: true,
          createdAt: "2026-11-17T16:15:00Z",
        },
        {
          messageId: "msg-3",
          conversationId: "conv-481",
          senderId: "usr-rec-romanova",
          senderName: "Елена Романова",
          senderInitials: "ЕР",
          senderRole: "RECRUITER",
          body: "Дмитрий, благодарим за собеседование! Направляем вам официальное предложение о работе — условия открыты в правой части экрана.",
          attachmentName: "Offer_Sokolov_Careeria_OFF-2026-904.pdf",
          attachmentSizeLabel: "1.4 МБ",
          reactions: [{ emoji: "🎉", count: 1 }],
          readByRecipient: false,
          createdAt: "2026-12-09T10:45:00Z",
        },
      ],
    },
    {
      conversationId: "conv-team-volkov",
      contextType: "DIRECT",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyName: "ООО «Карерия Технологии»",
      participantName: "Алексей Волков",
      participantInitials: "АВ",
      participantSubtitle: "Нанимающий руководитель • IT и разработка",
      participantOnline: true,
      readOnly: false,
      unreadCount: 0,
      updatedAt: "2026-12-09T11:35:00Z",
      messages: [
        {
          messageId: "msg-t1",
          conversationId: "conv-team-volkov",
          senderId: "usr-mgr-volkov",
          senderName: "Алексей Волков",
          senderInitials: "АВ",
          senderRole: "HIRING_MANAGER",
          body: "Елена, согласовал анкету Дмитрия Соколова и протокол Алексея Морозова (4.8/5.0). Можем переводить на финальные шаги.",
          reactions: [{ emoji: "✅", count: 1 }],
          readByRecipient: true,
          createdAt: "2026-12-09T11:35:00Z",
        },
      ],
    },
  ];

  const assessments: CandidateAssessmentAssignment[] = [
    {
      sessionId: "asmt-go-sql",
      applicationId: "app-2026-481",
      vacancyTitle: "Старший разработчик серверных систем (Go / PostgreSQL)",
      companyName: "ООО «Карерия Технологии»",
      title:
        "Архитектура высоконагруженных сервисов Go 1.23, PostgreSQL и Kafka",
      type: "QUIZ",
      status: "EVALUATED",
      timeLimitMinutes: 30,
      passingScore: 75,
      finalScore: 98,
      dueAt: "2026-12-15T23:59:00Z",
      questions: [
        {
          id: "q1",
          prompt:
            "Какой паттерн гарантирует атомарную фиксацию бизнес-изменения в PostgreSQL и последующую публикацию события в Apache Kafka без распределённой двухфазной транзакции (2PC)?",
          options: [
            "Прямой синхронный вызов Kafka Producer до COMMIT транзакции",
            "Transactional Outbox + чтение журнала WAL коннектором Debezium CDC",
            "Отправка события из фоновой горутины после ответа клиенту",
            "Хранение очереди событий исключительно в памяти процесса",
          ],
          correctIndex: 1,
          selectedIndex: 1,
        },
        {
          id: "q2",
          prompt:
            "Где в архитектуре Web Application с серверным BFF должен храниться одноразовый Refresh Token пользователя для защиты от XSS?",
          options: [
            "В localStorage браузера в открытом JSON",
            "В query-параметрах адресной строки",
            "На серверной стороне BFF / в защищённой HttpOnly + Secure + SameSite cookie без доступа из клиентского JS",
            "В глобальной переменной window",
          ],
          correctIndex: 2,
          selectedIndex: 2,
        },
        {
          id: "q3",
          prompt:
            "Какая конструкция PostgreSQL позволяет нескольким воркерам конкурентно разбирать очередь задач без взаимной блокировки на уже захваченных строках?",
          options: [
            "SELECT * FROM jobs FOR UPDATE SKIP LOCKED",
            "LOCK TABLE jobs IN ACCESS EXCLUSIVE MODE",
            "SELECT DISTINCT ON (status) * FROM jobs",
            "TRUNCATE jobs RESTART IDENTITY",
          ],
          correctIndex: 0,
          selectedIndex: 0,
        },
      ],
    },
    {
      sessionId: "asmt-cloud-arch",
      applicationId: "app-sokolov-cloud",
      vacancyTitle: "Senior Frontend Developer (React / TypeScript)",
      companyName: "Cloud Solutions",
      title: "Тестирование: Next.js App Router, BFF Security & Web Vitals",
      type: "QUIZ",
      status: "IN_PROGRESS",
      timeLimitMinutes: 25,
      passingScore: 70,
      dueAt: new Date(Date.now() + 7 * 86400000).toISOString(),
      questions: [
        {
          id: "cq1",
          prompt:
            "Какой механизм защищает изменяющие POST/PATCH/DELETE запросы из браузера к серверному BFF при использовании cookie-сессий?",
          options: [
            "Проверка CSRF-токена (Double-Submit Cookie + заголовок X-CSRF-Token) и SameSite политика",
            "Отключение CORS на сервере",
            "Передача пароля в каждом заголовке",
            "Использование HTTP GET для изменения состояния",
          ],
          correctIndex: 0,
        },
        {
          id: "cq2",
          prompt:
            "Как выполняется безопасная загрузка файлов резюме (до 50 МБ) в приватное хранилище MinIO согласно архитектуре Careeria?",
          options: [
            "Прямой публичный доступ на запись в S3 бакет без авторизации",
            "Получение краткоживущего Presigned URL через API -> загрузка файла -> антивирусная и MIME верификация перед переводом в READY",
            "Кодирование 50 МБ файла в URL строку запроса",
            "Хранение бинарных PDF файлов внутри JWT токена",
          ],
          correctIndex: 1,
        },
        {
          id: "cq3",
          prompt:
            "Для чего в мутирующих методах Candidate и Vacancy API передаётся поле expectedVersion?",
          options: [
            "Для выбора версии протокола HTTP/1.1 или HTTP/2",
            "Для оптимистичной блокировки (Optimistic Concurrency Control) и защиты агрегата от потери конкурентных изменений",
            "Для переключения темы оформления интерфейса",
            "Для указания версии браузера",
          ],
          correctIndex: 1,
        },
      ],
    },
  ];

  const hrisConfig: HrisIntegrationConfig = {
    connectionId: "hris-1c-zup-corp",
    systemName: "1С:Зарплата и управление персоналом",
    versionLabel: "версия КОРП (8.3.25)",
    endpointUrl: "https://erp-gateway.careeria.internal/webhooks/1c-zup/v1",
    connected: false,
    syncIntervalMinutes: 15,
    exportOnOfferAccepted: true,
    importHireConfirmation: true,
    signingKeyFingerprint:
      "whsec_sha256_94c8...e21b (Standard Webhooks HMAC-SHA256)",
    lastSyncAt: "Сегодня, 16:30",
    lastTransferredSummary:
      "Последняя передача: Сотрудник П. Громов — Прием в штат • Сегодня, в 16:30 • Документ №ПР-00412",
    deliveries: [
      {
        deliveryId: "wh-del-412",
        direction: "INBOUND",
        eventType: "hris.employee.hired_confirmed",
        subjectLabel: "Громов Павел — Старший разработчик ПО",
        documentNumber: "№ПР-00412",
        httpStatus: 200,
        status: "DELIVERED",
        attempts: 1,
        signatureValid: true,
        occurredAt: "Сегодня, 16:30",
      },
      {
        deliveryId: "wh-del-411",
        direction: "OUTBOUND",
        eventType: "hiring.offer.accepted",
        subjectLabel: "Громов Павел — Проект приказа о приеме",
        documentNumber: "№ОФ-2026-889",
        httpStatus: 202,
        status: "DELIVERED",
        attempts: 1,
        signatureValid: true,
        occurredAt: "Сегодня, 16:12",
      },
      {
        deliveryId: "wh-del-409",
        direction: "OUTBOUND",
        eventType: "company.department.synced",
        subjectLabel: "Синхронизация штатного расписания Отдела платформы",
        documentNumber: "№ШР-0019",
        httpStatus: 503,
        status: "FAILED",
        attempts: 3,
        signatureValid: true,
        occurredAt: "Вчера, 19:45",
      },
    ],
  };

  const auditEvents: AuditEventRecord[] = [
    {
      id: "aud-1",
      actorName: "Елена Романова",
      actorInitials: "ЕР",
      actorRole: "RECRUITER",
      category: "STAGE_CHANGE",
      badgeLabel: "Смена этапа",
      summary:
        "Е. Романова перевела кандидата Д. Соколова на этап «Предложение о работе» (OFF-2026-904)",
      targetId: "app-2026-481",
      occurredAt: "Сегодня, 16:42",
    },
    {
      id: "aud-2",
      actorName: "Алексей Волков",
      actorInitials: "АВ",
      actorRole: "HIRING_MANAGER",
      category: "APPROVAL",
      badgeLabel: "Согласование",
      summary:
        "А. Волков согласовал анкету кандидата Д. Соколова для перехода к собеседованию и офферу",
      targetId: "app-kan-sokolov-screen",
      occurredAt: "Сегодня, 16:15",
    },
    {
      id: "aud-3",
      actorName: "Елена Романова",
      actorInitials: "ЕР",
      actorRole: "RECRUITER",
      category: "PUBLICATION",
      badgeLabel: "Публикация",
      summary:
        "Е. Романова опубликовала вакансию «Старший разработчик серверных систем (Go / PostgreSQL)» в открытом каталоге",
      targetId: "vac-go-senior",
      occurredAt: "Сегодня, 15:50",
    },
    {
      id: "aud-4",
      actorName: "1С:ЗУП Интеграция",
      actorInitials: "1С",
      actorRole: "COMPANY_ADMIN",
      category: "HRIS_SYNC",
      badgeLabel: "Кадровый обмен",
      summary:
        "Подтверждена подпись HMAC-SHA256 входящего вебхука приема в штат П. Громова (Документ №ПР-00412)",
      targetId: "app-kan-gromov",
      occurredAt: "Сегодня, 15:30",
    },
    {
      id: "aud-5",
      actorName: "Виктор Орлов",
      actorInitials: "ВО",
      actorRole: "COMPANY_ADMIN",
      category: "SECURITY",
      badgeLabel: "OpenFGA ReBAC",
      summary:
        "Синхронизированы отношения доступа сотрудников ООО «Карерия Технологии» с моделью OpenFGA",
      occurredAt: "Сегодня, 12:10",
    },
  ];

  const notifications: InAppNotification[] = [
    {
      id: "notif-1",
      recipientRole: "CANDIDATE",
      title: "Получено предложение о работе № OFF-2026-904",
      body: "ООО «Карерия Технологии» направило вам официальный оффер на должность Старший разработчик ПО (430 000 ₽ на руки).",
      category: "OFFER",
      href: "/candidate/applications/app-2026-481",
      read: false,
      createdAt: "15 мин назад",
    },
    {
      id: "notif-2",
      recipientRole: "CANDIDATE",
      title: "Новое сообщение в чате с Еленой Романовой",
      body: "Дмитрий, благодарим за собеседование! Направляем вам официальное предложение о работе.",
      category: "CHAT",
      href: "/candidate/applications/app-2026-481",
      read: false,
      createdAt: "20 мин назад",
    },
    {
      id: "notif-3",
      recipientRole: "RECRUITER",
      title: "Новый отклик: Иван Петров (Go / PostgreSQL)",
      body: "Ожидает первичного ответа в пределах SLA 24 часов (осталось 21 ч).",
      category: "APPLICATION",
      href: "/recruiter/pipeline",
      read: false,
      createdAt: "3 ч назад",
    },
    {
      id: "notif-4",
      recipientRole: "HIRING_MANAGER",
      title: "Анкета Андрея Козлова ожидает вашего согласования",
      body: "Рекрутер Е. Романова завершила скрининг по вакансии Старший разработчик серверных систем.",
      category: "APPLICATION",
      href: "/manager/approvals",
      read: false,
      createdAt: "1 ч назад",
    },
    {
      id: "notif-5",
      recipientRole: "COMPANY_ADMIN",
      title: "Требуется повтор отправки вебхука №ШР-0019",
      body: "Внешний шлюз 1С:ЗУП вернул HTTP 503 при синхронизации штатного расписания.",
      category: "SYSTEM",
      href: "/admin/integrations",
      read: false,
      createdAt: "2 ч назад",
    },
  ];

  checklists[0].quiz = assessments[0].questions.map(
    ({ selectedIndex: _old, ...q }) => q,
  );
  checklists[1].quiz = [
    {
      id: "api",
      prompt: "Что описывает OpenAPI?",
      options: ["HTTP API", "Таблицы базы данных", "Только UI"],
      correctIndex: 0,
    },
    {
      id: "outbox",
      prompt: "Что хранится в Transactional Outbox?",
      options: ["Кэш ответов", "События для публикации", "Секреты приложения"],
      correctIndex: 1,
    },
  ];
  return {
    users,
    companies,
    companyMembers,
    vacancies,
    candidates,
    applications,
    interviews,
    offers,
    conversations,
    checklists,
    assessments,
    hrisConfig,
    auditEvents,
    notifications,
  };
}

declare global {
  var __careeriaStore: CareeriaDataStore | undefined;
}


export function getStore(): CareeriaDataStore {
  if (!globalThis.__careeriaStore) {
    globalThis.__careeriaStore = createInitialStore();
  }
  return globalThis.__careeriaStore;
}

export function getPersonaUser(role: UserRole): SessionUser {
  const store = getStore();
  const entry = Object.values(store.users).find((u) => u.role === role);
  const chosen = entry ?? Object.values(store.users)[0];
  const { password: _pw, ...sessionUser } = chosen;
  return sessionUser;
}

type PortalSide = "CANDIDATE" | "EMPLOYER";

function sessionForPortal(
  found: CareeriaDataStore["users"][string] | undefined,
  portalSide?: PortalSide,
): SessionUser | null {
  if (!found) return null;
  const options = workspaceUsers(found.id);
  return (
    options.find(
      (user) =>
        !portalSide ||
        (portalSide === "CANDIDATE") === (user.role === "CANDIDATE"),
    ) ?? null
  );
}

export function workspaceUsers(id: string): SessionUser[] {
  const store = getStore();
  const account = Object.values(store.users).find((u) => u.id === id);
  if (!account) return [];
  const { password: _password, ...base } = account;
  const users: SessionUser[] = base.role === "CANDIDATE" ? [base] : [];
  for (const m of store.companyMembers) {
    if (m.identityId !== id || m.status !== "ACTIVE") continue;
    const company = store.companies.find(
      (c) => c.companyId === (m.companyId ?? "comp-careeria"),
    );
    if (!company || company.status === "BLOCKED") continue;
    users.push({
      ...base,
      candidateId: undefined,
      companyId: company.companyId,
      companyName: company.name,
      companyRole: m.role,
      department: m.department,
      role: m.role === "OWNER" || m.role === "ADMIN" ? "COMPANY_ADMIN" : m.role,
    });
  }
  return users;
}

export function pendingInvitations() {
  const store = getStore();
  return (store.invitations ??= []).filter(
    (i) => Date.parse(i.expiresAt) > Date.now(),
  );
}

export function resolveInvitation(
  id: string,
  actor: SessionUser,
  accept: boolean,
) {
  const store = getStore();
  const invite = pendingInvitations().find((i) => i.memberId === id);
  if (
    !invite ||
    (accept
      ? invite.identityId !== actor.id
      : invite.companyId !== actor.companyId || actor.role !== "COMPANY_ADMIN")
  )
    return;
  const company = store.companies.find((c) => c.companyId === invite.companyId);
  if (!company || company.status === "BLOCKED") return;
  if (accept) {
    const existing = store.companyMembers.find(
      (m) =>
        m.identityId === actor.id &&
        (m.companyId ?? "comp-careeria") === invite.companyId,
    );
    if (existing && existing.status !== "REMOVED") return;
    const member: CompanyMember = {
      ...invite,
      expiresAt: undefined,
      status: "ACTIVE",
      joinedAt: new Date().toISOString(),
      memberId: existing?.memberId ?? invite.memberId,
      version: (existing?.version ?? 0) + 1,
    };
    if (existing) Object.assign(existing, member);
    else store.companyMembers.push(member);
  }
  store.invitations = store.invitations?.filter((i) => i !== invite);
  store.auditEvents.unshift({
    companyId: invite.companyId,
    id: crypto.randomUUID(),
    actorName: actor.displayName,
    actorInitials: actor.initials,
    actorRole: actor.role,
    category: "ROLE_CHANGE",
    badgeLabel: "Приглашение",
    summary: accept
      ? `${actor.displayName} принял(а) приглашение`
      : `Отозвано приглашение для ${invite.fullName}`,
    targetId: id,
    occurredAt: "Только что",
  });
  return invite.companyId;
}

export function resolveGatewayUser(
  identity: { subject?: string; email?: string; emailVerified?: boolean },
  portalSide: PortalSide,
) {
  const users = Object.values(getStore().users);
  const found =
    users.find((user) => user.subject === identity.subject) ??
    users.find(
      (user) =>
        identity.emailVerified &&
        user.email.toLowerCase() === identity.email?.toLowerCase(),
    );
  return sessionForPortal(found, portalSide);
}

export function authenticateStoreUser(
  identifier: string,
  password: string,
  portalSide?: PortalSide,
): SessionUser | null {
  const normalized = identifier.trim().toLowerCase();
  const found = Object.values(getStore().users).find(
    (user) =>
      user.email.toLowerCase() === normalized ||
      user.phoneNumber === normalized,
  );
  return found && password === found.password
    ? sessionForPortal(found, portalSide)
    : null;
}

export function registerStoreUser(input: {
  role: UserRole;
  familyName: string;
  givenName: string;
  middleName?: string;
  email: string;
  phoneNumber?: string;
  companyName?: string;
  password: string;
}): SessionUser {
  const store = getStore();
  const emailKey = input.email.trim().toLowerCase();
  const id = `usr-${crypto.randomUUID().slice(0, 8)}`;
  const initials =
    `${input.familyName[0] ?? "П"}${input.givenName[0] ?? "К"}`.toUpperCase();
  const displayName = [input.familyName, input.givenName, input.middleName]
    .filter(Boolean)
    .join(" ");

  let candidateId: string | undefined;
  let companyId: string | undefined;
  let companyName: string | undefined;

  if (input.role === "CANDIDATE") {
    candidateId = `cand-${crypto.randomUUID().slice(0, 8)}`;
    store.candidates.unshift({
      candidateId,
      publicCode: `#${Math.floor(10000 + Math.random() * 89999)}`,
      identityId: id,
      familyName: input.familyName,
      givenName: input.givenName,
      middleName: input.middleName,
      displayName,
      initials,
      headline: "Специалист в поиске новых карьерных возможностей",
      about: "",
      location: "г. Москва",
      timezone: "Europe/Moscow",
      totalExperienceYears: 0,
      expectedSalaryNet: 0,
      currency: "RUB",
      preferredFormats: ["WORK_FORMAT_REMOTE"],
      noticePeriodLabel: "2 недели",
      englishLevel: "Английский (B1)",
      searchStatus: "JOB_SEARCH_STATUS_OPEN_TO_WORK",
      visibility: "PROFILE_VISIBILITY_RECRUITERS",
      contactVisibility: "CONTACT_VISIBILITY_HIDDEN",
      phone: input.phoneNumber || "",
      email: emailKey,
      telegram: "",
      github: "",
      contactsUnlockedForCompanyIds: [],
      skills: [],
      experiences: [],
      educations: [],
      resumes: [],
      version: 1,
      updatedAt: new Date().toISOString(),
    });
  } else {
    companyId = "comp-" + crypto.randomUUID();
    companyName = input.companyName?.trim() || displayName;
    store.companies.push({
      companyId,
      name: companyName,
      legalName: companyName,
      code: initials,
      inn: "",
      ogrn: "",
      industry: "",
      website: "",
      headquarters: "",
      employeesRange: "",
      verified: false,
      accreditedIt: false,
      description: "",
      departments: [],
    });
    store.companyMembers.push({
      companyId,
      memberId: crypto.randomUUID(),
      identityId: id,
      fullName: displayName,
      initials,
      department: "Основной департамент",
      email: emailKey,
      role: input.role === "COMPANY_ADMIN" ? "OWNER" : "RECRUITER",
      accessibleDepartments: "Основной департамент",
      status: "ACTIVE",
      joinedAt: new Date().toISOString(),
    });
    const configs = (store.companyIntegrations ??= new Map<
      string,
      HrisIntegrationConfig
    >());
    configs.set(companyId, {
      ...store.hrisConfig,
      connected: false,
      endpointUrl: "",
      signingKeyFingerprint: "",
      exportOnOfferAccepted: false,
      importHireConfirmation: false,
      lastSyncAt: "—",
      lastTransferredSummary: "Нет передач",
      deliveries: [],
    });
    store.checklists.push(
      ...store.checklists
        .filter(
          (c) =>
            c.companyId === "comp-careeria" &&
            ["chk-go-senior", "chk-sys-analyst"].includes(c.checklistId),
        )
        .map((c) => ({
          ...c,
          companyId: companyId!,
          checklistId: crypto.randomUUID(),
        })),
    );
  }

  const record: SessionUser & { password: string } = {
    id,
    subject: `sub-${id}`,
    email: emailKey,
    phoneNumber: input.phoneNumber,
    givenName: input.givenName,
    familyName: input.familyName,
    middleName: input.middleName,
    displayName,
    initials,
    role: input.role,
    candidateId,
    companyId,
    companyName,
    companyRole:
      input.role === "COMPANY_ADMIN"
        ? "OWNER"
        : input.role === "HIRING_MANAGER"
          ? "HIRING_MANAGER"
          : input.role === "RECRUITER"
            ? "RECRUITER"
            : undefined,
    department: input.role === "CANDIDATE" ? undefined : "Основной департамент",
    emailVerified: false,
    assuranceLevel: "SELF_DECLARED",
    password: input.password,
  };

  store.users[emailKey] = record;
  const { password: _pw, ...sessionUser } = record;
  return sessionUser;
}

export function transitionStoreApplication(params: {
  applicationId: string;
  toStage: PipelineStage;
  actor: SessionUser;
  reason: string;
  rejectCode?: RejectCode;
  scheduledAt?: string;
  notifyCandidate?: boolean;
  notifyManager?: boolean;
  meetingFormat?: MeetingFormat;
  interviewers?: string[];
  comment?: string;
}): { ok: boolean; error?: string; application?: JobApplication } {
  const store = getStore();
  const app = store.applications.find(
    (a) => a.applicationId === params.applicationId,
  );
  if (!app) {
    return { ok: false, error: "Отклик не найден." };
  }

  const vacancy = store.vacancies.find((v) => v.vacancyId === app.vacancyId);
  const vacancyStages = vacancy?.pipelineStages;
  if (
    !getAllowedNextStages(app.currentStage, vacancyStages).includes(
      params.toStage,
    )
  ) {
    return {
      ok: false,
      error: `Недопустимый переход FSM из «${app.currentStage}» в «${params.toStage}».`,
    };
  }

  if (params.toStage === "OFFER_PENDING") {
    const appInterviews = store.interviews.filter(
      (iv) => iv.applicationId === app.applicationId,
    );
    const eligibility = checkOfferEligibility(app.currentStage, appInterviews);
    if (!eligibility.eligible) {
      return { ok: false, error: eligibility.reason };
    }
  }

  const prevStage = app.currentStage;
  if (params.toStage === "TECH_ASSESSMENT") {
    const template = store.checklists.find(
      (c) => c.checklistId === vacancy?.checklistId,
    );
    if (!template?.quiz?.length)
      return { ok: false, error: "В чек-листе не заданы вопросы теста" };
    const questions = template.quiz;
    store.assessments.unshift({
      sessionId: crypto.randomUUID(),
      applicationId: app.applicationId,
      vacancyTitle: app.vacancyTitle,
      companyName: app.companyName,
      title: template.title,
      type: "QUIZ",
      passingScore: template.passingScore,
      timeLimitMinutes: template.timeLimitMinutes,
      status: "SCHEDULED",
      dueAt: new Date(Date.now() + 7 * 86400000).toISOString(),
      questions: questions.map((q) => ({
        id: q.id,
        prompt: q.prompt,
        options: [...q.options],
        correctIndex: q.correctIndex,
      })),
    });
  }
  if (params.toStage === "INTERVIEW" && prevStage !== "OFFER_PENDING") {
    if (!app.managerApproved)
      return { ok: false, error: "Сначала получите согласование руководителя" };
    if (
      prevStage === "TECH_ASSESSMENT" &&
      !store.assessments.some(
        (a) =>
          a.applicationId === app.applicationId &&
          a.status === "EVALUATED" &&
          (a.finalScore ?? 0) >= a.passingScore,
      )
    )
      return { ok: false, error: "Дождитесь успешного прохождения теста" };
    const template = store.checklists.find(
      (c) => c.checklistId === vacancy?.checklistId,
    );
    if (!template) return { ok: false, error: "Не найден чек-лист вакансии" };
    const time = Date.parse(params.scheduledAt ?? "");
    if (!Number.isFinite(time) || time <= Date.now())
      return { ok: false, error: "Укажите будущие дату и время интервью" };
    const scheduledAt = new Date(time).toISOString();
    const label =
      new Date(time).toLocaleString("ru-RU", {
        timeZone: "Europe/Moscow",
        dateStyle: "medium",
        timeStyle: "short",
      }) + " МСК";
    const interviewId = "iv-" + crypto.randomUUID();
    app.interviewId = interviewId;
    app.nextInterviewLabel = label;
    const go = template.taskTitle.includes("ProcessTasks");
    store.interviews.push({
      interviewId,
      applicationId: app.applicationId,
      vacancyId: app.vacancyId,
      vacancyTitle: app.vacancyTitle,
      candidateId: app.candidateId,
      candidateName: app.candidateName,
      candidateInitials: app.candidateInitials,
      type: "TECHNICAL",
      format: params.meetingFormat ?? "ONLINE_LIVEKIT",
      status: "SCHEDULED",
      confirmation: "PENDING",
      scheduledAt,
      durationMinutes: template.timeLimitMinutes,
      livekitRoomName: "careeria-" + interviewId,
      interviewerNames: params.interviewers?.length
        ? params.interviewers
        : [params.actor.displayName],
      taskTitle: template.taskTitle,
      taskDescription: go
        ? "Реализуйте ProcessTasks с ограничением параллелизма и отменой через context.Context."
        : template.taskTitle,
      taskConstraints: template.criteria.map((c) => c.description),
      language: go ? "go" : "text",
      code: "",
      testResults: [],
      scoringStrategy: template.scoringStrategy,
      autoWeightPercent: template.autoWeightPercent,
      passingScore: template.passingScore,
      checklistCriteria: template.criteria.map((c) => ({
        criterionId: c.id,
        title: c.title,
        weight: c.weight,
        score: 0,
      })),
    });
    let conv = store.conversations.find(
      (c) => c.applicationId === app.applicationId,
    );
    if (!conv) {
      conv = {
        conversationId: crypto.randomUUID(),
        contextType: "APPLICATION",
        applicationId: app.applicationId,
        vacancyTitle: app.vacancyTitle,
        companyName: app.companyName,
        participantName: params.actor.displayName,
        participantInitials: params.actor.initials,
        participantSubtitle: "Рекрутер",
        participantOnline: false,
        readOnly: false,
        unreadCount: 0,
        updatedAt: new Date().toISOString(),
        messages: [],
      };
      store.conversations.push(conv);
    }
    const invitation = appendStoreChatMessage({
      conversationId: conv.conversationId,
      sender: params.actor,
      body:
        "Предлагаем собеседование " +
        (params.meetingFormat === "ONSITE" ? "очно" : "онлайн") +
        ". Подтвердите время или попросите перенос.",
    });
    if (invitation.message)
      invitation.message.interviewWidget = {
        interviewId,
        scheduledLabel: label,
        completed: false,
      };
    if (params.notifyManager !== false)
      store.notifications.unshift({
        id: crypto.randomUUID(),
        companyId: app.companyId,
        recipientRole: "HIRING_MANAGER",
        category: "INTERVIEW",
        title: app.vacancyTitle,
        body: app.candidateName + " • " + label,
        href: "/interview/" + interviewId,
        read: false,
        createdAt: new Date().toISOString(),
      });
  }

  app.currentStage = params.toStage;
  app.waitingHours = 0;
  app.updatedAt = new Date().toISOString();
  if (["WITHDRAWN", "CANCELLED", "REJECTED"].includes(params.toStage)) {
    const conv = store.conversations.find(
      (c) => c.applicationId === app.applicationId,
    );
    if (conv) conv.readOnly = true;
    const iv = store.interviews.find(
      (i) => i.applicationId === app.applicationId && i.status === "SCHEDULED",
    );
    if (iv) iv.status = "CANCELLED";
    const offer = store.offers.find(
      (o) => o.applicationId === app.applicationId && o.status === "SENT",
    );
    if (offer) offer.status = "REVOKED";
  }

  if (
    params.toStage === "OFFER_ACCEPTED" &&
    (app.companyId === "comp-careeria"
      ? store.hrisConfig
      : store.companyIntegrations?.get(app.companyId)
    )?.exportOnOfferAccepted
  ) {
    app.hrisSyncStatus = "QUEUED";
  }

  app.transitions.push({
    id: `tr-${crypto.randomUUID().slice(0, 8)}`,
    applicationId: app.applicationId,
    fromStage: prevStage,
    toStage: params.toStage,
    actorId: params.actor.id,
    actorName: params.actor.displayName,
    actorRole: params.actor.role,
    reason: params.reason,
    rejectCode: params.rejectCode,
    comment: params.comment,
    occurredAt: new Date().toISOString(),
  });

  store.auditEvents.unshift({
    companyId: app.companyId,
    id: `aud-${crypto.randomUUID().slice(0, 8)}`,
    actorName: params.actor.displayName,
    actorInitials: params.actor.initials,
    actorRole: params.actor.role,
    category: "STAGE_CHANGE",
    badgeLabel: "Смена этапа",
    summary: `${params.actor.displayName} перевел(а) кандидата ${app.candidateName} из «${prevStage}» в «${params.toStage}» (${params.reason})`,
    targetId: app.applicationId,
    occurredAt: "Только что",
  });

  if (params.toStage === "SCREENING")
    store.notifications.unshift({
      id: crypto.randomUUID(),
      recipientRole: "HIRING_MANAGER",
      companyId: app.companyId,
      title: "Нужно согласование",
      body: app.candidateName + " • " + app.vacancyTitle,
      href: "/manager/approvals",
      read: false,
      category: "APPLICATION",
      createdAt: app.updatedAt,
    });
  if (params.notifyCandidate !== false)
    store.notifications.unshift({
      id: `notif-${crypto.randomUUID().slice(0, 8)}`,
      recipientRole: "CANDIDATE",
      candidateId: app.candidateId,
      title: `Обновлён этап отклика: ${app.vacancyTitle}`,
      body: `Ваша заявка ${app.applicationCode} переведена на этап «${params.toStage}».`,
      category: "APPLICATION",
      href:
        params.toStage === "TECH_ASSESSMENT"
          ? "/candidate/assessments"
          : `/candidate/applications/${app.applicationId}`,
      read: false,
      createdAt: "Только что",
    });

  return { ok: true, application: app };
}

export function submitStoreInterviewProtocol(params: {
  interviewId: string;
  actor: SessionUser;
  criteria: InterviewCriterionScore[];
  summaryNote: string;
  codeSnapshot: string;
}): { ok: boolean; error?: string; interview?: InterviewSession } {
  const store = getStore();
  const iv = store.interviews.find(
    (item) => item.interviewId === params.interviewId,
  );
  if (!iv) {
    return { ok: false, error: "Сессия собеседования не найдена." };
  }
  if (iv.feedback?.immutable) {
    return {
      ok: false,
      error:
        "Отправленный протокол собеседования неизменяем (защита аудита ТЗ 4.2.5).",
    };
  }

  if (
    iv.status === "CANCELLED" ||
    (iv.confirmation && iv.confirmation !== "CONFIRMED")
  )
    return { ok: false, error: "Дождитесь подтверждения времени кандидатом" };
  const criteria = iv.checklistCriteria.map((expected) => ({
    ...expected,
    score:
      params.criteria.find((c) => c?.criterionId === expected.criterionId)
        ?.score ?? 0,
  }));
  if (
    !criteria.length ||
    criteria.length !== params.criteria.length ||
    criteria.some(
      (c) => !Number.isInteger(c.score) || c.score < 1 || c.score > 5,
    )
  )
    return { ok: false, error: "Оцените каждый критерий от 1 до 5" };
  if (
    iv.scoringStrategy &&
    iv.scoringStrategy !== "RUBRIC" &&
    (!iv.testResults.length || params.codeSnapshot !== iv.code)
  )
    return { ok: false, error: "Запустите тесты для текущей версии решения" };
  const passedTests = iv.testResults.filter((t) => t.passed).length;
  const totalTests = iv.testResults.length;
  const scoreRes = calculateAssessmentScore({
    strategy: iv.scoringStrategy ?? "WEIGHTED",
    passedTests,
    totalTests,
    criteria,
    autoWeightPercent: iv.autoWeightPercent,
    passingScore: iv.passingScore,
  });

  iv.checklistCriteria = criteria;
  iv.code = params.codeSnapshot;
  iv.status = "COMPLETED";
  iv.feedback = {
    feedbackId: `fb-${crypto.randomUUID().slice(0, 8)}`,
    interviewId: iv.interviewId,
    reviewerId: params.actor.id,
    reviewerName: params.actor.displayName,
    criteria,
    averageScore: scoreRes.averageFivePoint,
    recommended: scoreRes.recommended,
    summaryNote: params.summaryNote,
    codeSnapshot: params.codeSnapshot,
    passedTests,
    totalTests,
    submittedAt: new Date().toISOString(),
    immutable: true,
  };

  const relatedApps = store.applications.filter(
    (a) => a.applicationId === iv.applicationId,
  );
  for (const app of relatedApps) {
    app.interviewScore = scoreRes.averageFivePoint;
  }

  store.auditEvents.unshift({
    companyId: params.actor.companyId,
    id: `aud-${crypto.randomUUID().slice(0, 8)}`,
    actorName: params.actor.displayName,
    actorInitials: params.actor.initials,
    actorRole: params.actor.role,
    category: "APPROVAL",
    badgeLabel: "Протокол оценки",
    summary: `${params.actor.displayName} сохранил неизменяемый протокол интервью ${iv.candidateName}: ${scoreRes.averageFivePoint} из 5.0`,
    targetId: iv.interviewId,
    occurredAt: "Только что",
  });

  return { ok: true, interview: iv };
}

export function upsertStoreVacancy(params: {
  vacancyId?: string;
  actor: SessionUser;
  publish: boolean;
  input: {
    title: string;
    seniority: Vacancy["seniority"];
    specialization: Vacancy["specialization"];
    workFormat: Vacancy["workFormat"];
    employmentType: Vacancy["employmentType"];
    location: string;
    department: string;
    salaryMin: number;
    salaryMax: number;
    taxBasis: Vacancy["compensation"]["taxBasis"];
    skills: Vacancy["skills"];
    description: string;
    checklistId: string;
    includeAssessment?: boolean;
  };
}): { ok: boolean; error?: string; vacancy?: Vacancy } {
  const store = getStore();
  const checklist = store.checklists.find(
    (c) =>
      c.companyId === params.actor.companyId &&
      c.checklistId === params.input.checklistId,
  );

  const previous = store.vacancies.find(
    (v) => v.vacancyId === params.vacancyId,
  )?.pipelineStages;
  const pipelineStages =
    params.input.includeAssessment === undefined && previous
      ? previous
      : buildPipelineStages(params.input.includeAssessment ?? true, previous);

  if (params.publish) {
    if (hasAssessment(pipelineStages) && !checklist?.quiz?.length)
      return {
        ok: false,
        error: "Добавьте вопросы в чек-лист или отключите тестовое задание",
      };
    const readiness = evaluateVacancyReadiness({
      title: params.input.title,
      location: params.input.location,
      salaryMin: params.input.salaryMin,
      salaryMax: params.input.salaryMax,
      description: params.input.description,
      skillsCount: params.input.skills.length,
      stagesCount: pipelineStages.length,
      hasChecklist: Boolean(checklist),
    });
    if (!readiness.ready) {
      return {
        ok: false,
        error:
          "Заполните все 4 обязательных блока готовности перед публикацией вакансии.",
      };
    }
  }

  const now = new Date().toISOString();
  const lines = params.input.description
    .split("\n")
    .map((l) => l.replace(/^[•\-*]\s*/, "").trim())
    .filter(Boolean);

  if (params.vacancyId) {
    const existing = store.vacancies.find(
      (v) => v.vacancyId === params.vacancyId,
    );
    if (!existing) return { ok: false, error: "Вакансия не найдена." };
    existing.title = params.input.title;
    existing.seniority = params.input.seniority;
    existing.specialization = params.input.specialization;
    existing.workFormat = params.input.workFormat;
    existing.employmentType = params.input.employmentType;
    existing.location = params.input.location;
    existing.department = params.input.department;
    existing.compensation = {
      minimum: params.input.salaryMin,
      maximum: params.input.salaryMax,
      currency: "RUB",
      period: "COMPENSATION_PERIOD_MONTH",
      taxBasis: params.input.taxBasis,
    };
    existing.skills = params.input.skills;
    existing.description = params.input.description;
    existing.responsibilities = lines.slice(0, 4);
    existing.checklistId = checklist?.checklistId;
    existing.checklistName = checklist?.title;
    existing.pipelineStages = pipelineStages;
    existing.version += 1;
    existing.updatedAt = now;
    if (params.publish) {
      existing.status = "VACANCY_STATUS_PUBLISHED";
      existing.publishedAt = existing.publishedAt || now;
      existing.badges = ["Активная вакансия", "Аккредитованная IT"];
    }
    return { ok: true, vacancy: existing };
  }

  const company = store.companies.find(
    (c) => c.companyId === params.actor.companyId,
  );
  if (!company) return { ok: false, error: "Компания не найдена" };
  const created: Vacancy = {
    vacancyId: `vac-${crypto.randomUUID().slice(0, 8)}`,
    companyId: company.companyId,
    companyName: company.name,
    companyCode: company.code,
    companyVerified: company.verified,
    accreditedIt: company.accreditedIt,
    department: params.input.department,
    authorId: params.actor.id,
    authorName: params.actor.displayName,
    status: params.publish
      ? "VACANCY_STATUS_PUBLISHED"
      : "VACANCY_STATUS_DRAFT",
    version: 1,
    title: params.input.title,
    specialization: params.input.specialization,
    seniority: params.input.seniority,
    description: params.input.description,
    responsibilities: lines.length > 0 ? lines : [params.input.description],
    conditions: [
      "Официальное оформление по ТК РФ с первого дня, аккредитованная ИТ-компания.",
      "ДМС со стоматологией, компенсация техники и обучения.",
    ],
    location: params.input.location,
    workFormat: params.input.workFormat,
    employmentType: params.input.employmentType,
    requiredExperienceYears:
      params.input.seniority === "SENIORITY_LEVEL_LEAD"
        ? 5
        : params.input.seniority === "SENIORITY_LEVEL_SENIOR"
          ? 4
          : 2,
    compensation: {
      minimum: params.input.salaryMin,
      maximum: params.input.salaryMax,
      currency: "RUB",
      period: "COMPENSATION_PERIOD_MONTH",
      taxBasis: params.input.taxBasis,
    },
    skills: params.input.skills,
    badges: params.publish ? ["Активная вакансия", "Новая"] : ["Черновик"],
    checklistId: checklist?.checklistId,
    checklistName: checklist?.title,
    checklistCriteriaCount: checklist?.criteria.length ?? 12,
    pipelineStages,
    applicationsCount: 0,
    targetDaysToFill: 26,
    daysInWork: 0,
    publishedAt: params.publish ? now : undefined,
    createdAt: now,
    updatedAt: now,
  };

  store.vacancies.unshift(created);
  store.auditEvents.unshift({
    companyId: params.actor.companyId,
    id: `aud-${crypto.randomUUID().slice(0, 8)}`,
    actorName: params.actor.displayName,
    actorInitials: params.actor.initials,
    actorRole: params.actor.role,
    category: "PUBLICATION",
    badgeLabel: params.publish ? "Публикация" : "Черновик",
    summary: `${params.actor.displayName} ${params.publish ? "опубликовал(а)" : "сохранил(а) черновик"} вакансии «${created.title}»`,
    targetId: created.vacancyId,
    occurredAt: "Только что",
  });

  return { ok: true, vacancy: created };
}

export function addStoreResumeUpload(params: {
  candidateId: string;
  filename: string;
  mimeType: string;
  sizeBytes: number;
  content: Buffer;
}): { ok: boolean; error?: string; resume?: Resume } {
  const store = getStore();
  const cand = store.candidates.find(
    (c) => c.candidateId === params.candidateId,
  );
  if (!cand) return { ok: false, error: "Профиль кандидата не найден." };

  const allowedTypes = [
    "application/pdf",
    "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  ];
  const lower = params.filename.toLowerCase();
  const pdf =
    lower.endsWith(".pdf") &&
    params.content.subarray(0, 5).toString() === "%PDF-";
  const docx =
    lower.endsWith(".docx") &&
    params.content.subarray(0, 4).equals(Buffer.from([80, 75, 3, 4])) &&
    params.content.includes(Buffer.from("word/document.xml"));
  const type = allowedTypes[pdf ? 0 : 1];
  if ((!pdf && !docx) || (params.mimeType && params.mimeType !== type))
    return { ok: false, error: "Проверьте содержимое файла PDF или DOCX" };
  if (params.sizeBytes > 50 * 1024 * 1024) {
    return { ok: false, error: "Размер файла превышает лимит 50 МБ." };
  }

  const resumeId = `res-${crypto.randomUUID().slice(0, 8)}`;
  const rvId = `rv-${crypto.randomUUID().slice(0, 8)}`;
  const now = new Date().toISOString();

  const version: ResumeVersion = {
    resumeVersionId: rvId,
    resumeId,
    ordinal: 1,
    originalFilename: params.filename,
    mimeType:
      params.mimeType ||
      (lower.endsWith(".pdf")
        ? "application/pdf"
        : "application/vnd.openxmlformats-officedocument.wordprocessingml.document"),
    sizeBytes: params.sizeBytes,
    status: "RESUME_VERSION_STATUS_READY",
    checksum:
      "sha256:" +
      crypto.createHash("sha256").update(params.content).digest("hex"),
    createdAt: now,
    readyAt: now,
    version: 1,
  };

  const resume: Resume = {
    downloadable: true,
    resumeId,
    candidateId: cand.candidateId,
    title: params.filename,
    language: "ru",
    isPrimary: cand.resumes.length === 0,
    activeVersionId: rvId,
    versions: [version],
    updatedAt: now,
    version: 1,
  };

  const files = (store.files ??= new Map<string, Blob>());
  files.set(resumeId, new Blob([new Uint8Array(params.content)], { type }));
  cand.resumes.unshift(resume);
  cand.version += 1;
  cand.updatedAt = now;

  return { ok: true, resume };
}

export function appendStoreChatMessage(params: {
  conversationId: string;
  sender: SessionUser;
  body: string;
  attachmentName?: string;
}): { ok: boolean; error?: string; message?: ChatMessage } {
  const store = getStore();
  const conv = store.conversations.find(
    (c) => c.conversationId === params.conversationId,
  );
  if (!conv) return { ok: false, error: "Диалог не найден." };
  if (conv.readOnly) {
    return {
      ok: false,
      error:
        "Контекстный чат переведён в режим «Только чтение» после закрытия заявки.",
    };
  }

  const msg: ChatMessage = {
    messageId: `msg-${crypto.randomUUID().slice(0, 8)}`,
    conversationId: conv.conversationId,
    senderId: params.sender.id,
    senderName: params.sender.displayName,
    senderInitials: params.sender.initials,
    senderRole: params.sender.role,
    body: params.body.trim(),
    attachmentName: params.attachmentName,

    reactions: [],
    readByRecipient: false,
    createdAt: new Date().toISOString(),
  };

  conv.messages.push(msg);
  conv.updatedAt = msg.createdAt;
  conv.unreadCount = 0;

  return { ok: true, message: msg };
}

export function updateStoreCompanyMemberRole(params: {
  version: number;
  memberId: string;
  role: CompanyMember["role"];
  status?: CompanyMember["status"];
  actor: SessionUser;
}): { ok: boolean; error?: string; member?: CompanyMember } {
  const store = getStore();
  const members = store.companyMembers.filter(
    (m) => (m.companyId ?? "comp-careeria") === params.actor.companyId,
  );
  const check = canChangeCompanyMemberRole(
    members,
    params.memberId,
    params.role,
    params.status ?? "ACTIVE",
  );
  if (!check.allowed) {
    return { ok: false, error: check.reason };
  }
  const target = members.find((m) => m.memberId === params.memberId);
  if (!target) return { ok: false, error: "Сотрудник не найден." };

  if (
    (target.version ?? 0) !== params.version ||
    target.status === "REMOVED" ||
    target.status === "INVITED"
  )
    return { ok: false, error: "Данные изменились. Обновите список." };
  if (
    (target.role === "OWNER" || params.role === "OWNER") &&
    params.actor.companyRole !== "OWNER"
  )
    return {
      ok: false,
      error: "Только владелец может управлять правами владельца.",
    };
  if (
    params.role !== target.role &&
    (target.status !== "ACTIVE" || params.status !== undefined)
  )
    return {
      ok: false,
      error: "Изменить роль можно только у активного сотрудника.",
    };
  if (
    params.status &&
    (params.status === target.status ||
      (params.status === "ACTIVE" && target.status !== "SUSPENDED"))
  )
    return { ok: false, error: "Недопустимый переход статуса." };
  target.version = params.version + 1;
  target.role = params.role;
  if (params.status) target.status = params.status;

  store.auditEvents.unshift({
    companyId: params.actor.companyId,
    id: `aud-${crypto.randomUUID().slice(0, 8)}`,
    actorName: params.actor.displayName,
    actorInitials: params.actor.initials,
    actorRole: params.actor.role,
    category: "ROLE_CHANGE",
    badgeLabel: "Роли сотрудников",
    summary: params.status
      ? `${target.fullName} · ${params.status === "ACTIVE" ? "Доступ восстановлен" : params.status === "REMOVED" ? "Сотрудник удалён" : "Доступ приостановлен"}`
      : `${params.actor.displayName} изменил корпоративную роль ${target.fullName} на «${params.role}»`,
    targetId: target.memberId,
    occurredAt: "Только что",
  });

  return { ok: true, member: target };
}
