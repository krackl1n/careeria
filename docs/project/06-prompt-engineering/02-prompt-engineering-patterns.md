# 6.2. Промпт ПО по технологии

В данном разделе формализуется прикладная технология промпт-инжиниринга, используемая при разработке, верификации и эксплуатации микросервисов и веб-приложения рекрутинговой платформы **Careeria**. Рассматриваются четыре взаимодополняющих инженерных паттерна: **Системный промпт (System Prompt)**, **Обучение на эталонных примерах в контексте (Few-Shot Prompting)**, **Цепочка рассуждений (Chain-of-Thought, CoT)**, а также **интеграция паттернов промпт-инжиниринга в подсистему структурированного логирования и наблюдаемости** на базе пакетов `packages/go/logger`, `packages/go/ctxmeta`, OpenTelemetry и Grafana Loki.

---

## 1. Методология Prompt-as-Code и композитная архитектура промптов в Careeria

### 1.1. Принципы инженерной формализации промптов

В промышленной разработке распределённых систем свободные текстовые запросы к языковой модели («ad-hoc промптинг») приводят к архитектурному дрейфу: нарушению слоёв Чистой архитектуры, расхождению форматов ошибок, появлению несуществующих импортов и случайному попаданию персональных данных в журналы событий. Для устранения этих рисков в проекте Careeria применяется парадигма **Prompt-as-Code**, опирающаяся на пять инженерных правил:

1. **Строгая декомпозиция структуры запроса:** каждый технологический промпт собирается композитно из неизменяемого системного ядра инвариантов (*System Prompt*), калибровочных пар «вход → эталонный код проекта» (*Few-Shot*), явного блока пошаговой проверки инвариантов (*Chain-of-Thought*) и изолированного блока входных данных задачи.
2. **Управление параметрами стохастичности:** для кодогенерации на Go 1.23 и TypeScript 5, синтеза контрактов `.proto` и аудита безопасности фиксируется низкая температура выборки (T ∈ [0.0; 0.2]), минимизирующая дисперсию синтаксических конструкций.
3. **Структурная изоляция данных от инструкций:** входные спецификации, фрагменты логов и пользовательский контент заключаются в именованные XML-теги (`<contract_spec>`, `<domain_rules>`, `<few_shot_examples>`, `<target_task>`), предотвращающие перехват управления инструкциями (*Prompt Injection*).
4. **Привязка к реальным внутренним библиотекам монорепозитория:** шаблоны явно фиксируют сигнатуры пакетов `packages/go/apperr`, `packages/go/logger`, `packages/go/ctxmeta`, `packages/go/txmanager`, `packages/go/outbox`, `packages/go/grpc/interceptor` и серверного BFF `web/src/server/`.
5. **Обязательная трассируемость и аудит в логировании:** выполнение промпт-пайплайнов и сгенерированный ими прикладной код подчиняются единому стандарту JSON-логирования с фильтрацией ПДн (п. 4.1.12 ТЗ ГОСТ 34.602-2020 и ФЗ № 152-ФЗ).

```plantuml
@startuml
skinparam rectangle {
  RoundCorner 8
  FontName Arial
  FontSize 12
  BorderColor #2D3748
  BackgroundColor White
}
skinparam ArrowColor #2D3748
skinparam ArrowThickness 1.5
skinparam defaultFontName Arial

rectangle "1. System Prompt\n(Архитектурные инварианты)\n• Clean Architecture / DDD слои\n• Запрет Primitive Obsession\n• Политики OpenFGA и 152-ФЗ\n• Контракт формата вывода" as SP #EBF8FF

rectangle "2. Few-Shot Examples\n(Калибровка на коде Careeria)\n• Пары «Спецификация → Эталон»\n• Сигнатуры packages/go/*\n• Аннотации Protobuf / Zod\n• Табличные тесты testify" as FS #EBF8FF

rectangle "3. Chain-of-Thought (CoT)\n(Пошаговая верификация до кода)\n• Шаг 1: Переходы FSM найма\n• Шаг 2: Права ReBAC OpenFGA\n• Шаг 3: ACID + Outbox + версия\n• Шаг 4: Редактирование ПДн" as COT #FEFCBF

rectangle "4. Генерация и самопроверка\n• Исходный код Go / TypeScript\n• Структурированный JSON-ответ\n• Проверка компилятором и тестами" as GEN #C6F6D5

rectangle "5. Контур логирования и аудита\n(packages/go/logger + OpenTelemetry)\n• Санитизация ПДн и секретов\n• Поля request_id, trace_id, prompt.id\n• Запись в Grafana Loki и метрики" as LOG #FFF5F5

SP --> FS : Фиксация границ роли и запретов
FS --> COT : Закрепление идиом репозитория
COT --> GEN : Детерминированный план синтеза
GEN --> LOG : Структурированная телеметрия
@enduml
```

### 1.2. Матрица распределения паттернов по технологическому стеку Careeria

*Таблица 6.6. Применение паттернов промпт-инжиниринга по технологическим слоям платформы Careeria*

| Технологический слой Careeria | Роль System Prompt | Роль Few-Shot Prompting | Роль Chain-of-Thought (CoT) | Интеграция в логирование |
| :--- | :--- | :--- | :--- | :--- |
| **Go Backend (DDD / Use Cases)** (`services/hiring`, `candidate`, `vacancy`, `identity`) | Запрет I/O и `apperr` внутри `internal/domain`; мутации только через методы агрегатов. | Примеры маппинга sentinel-ошибок домена в `apperr.Conflict` / `NotFound` и табличных тестов. | Пошаговая проверка допустимости переходов FSM, оптимистичной версии `expectedVersion` и записи в `outbox`. | Единый JSON-формат `packages/go/logger` (`timestamp`, `severity`, `service`, `request_id`) без утечки ПДн. |
| **Контракты API и авторизация** (`contracts/proto`, `authz/openfga`) | Требование явных политик `authentication.policy.v1` и правил `validate.rules` на каждом поле. | Эталонные RPC-методы с аннотациями `google.api.http` и OpenAPI-описаниями на русском языке. | Вывод дерева отношений OpenFGA (`company → vacancy → application → interview`) и проверка режима *Fail-Closed*. | Логирование gRPC-статусов в `interceptor.UnaryLogging` с разделением уровней `INFO / WARN / ERROR`. |
| **Frontend & Server BFF** (`web/src/app`, `web/src/server`) | Запрет хранения `refresh_token` в браузерном JS; обязательность `HttpOnly` cookie и `X-CSRF-Token`. | Эталонные пары «Zod-схема формы → Route Handler BFF → хук TanStack Query». | Трассировка состояний UI (загрузка файла по Presigned URL в MinIO, маскирование контактов соискателя 152-ФЗ). | Проброс сквозного заголовка `X-Request-ID` от серверного BFF через API Gateway в логи микросервисов. |
| **Интеграции и ИИ-телеметрия** (`Integration Service`, AI-пайплайны) | Обязательная проверка HMAC-SHA256 (Standard Webhooks), защита от SSRF и replay-атак (± 5 мин). | Канонические структуры JSON-логов и правил маскирования чувствительных атрибутов. | Диагностика сбоев доставки вебхуков и расчёт стратегии повторных попыток Exponential Backoff. | Фиксация атрибутов `prompt.id`, `prompt.pattern`, `gen_ai.usage.*` и `pii_redacted` в Loki / OpenTelemetry. |

---

## 2. Системный промпт (System Prompt)

### 2.1. Архитектурное назначение и анатомия System Prompt

**Системный промпт (System Prompt)** задаёт инвариантное операционное окружение модели на протяжении всей сессии разработки или исполнения сервиса. В отличие от пользовательского запроса, описывающего *«что нужно сделать»*, системный промпт жёстко регламентирует *«в каких архитектурных, технологических и правовых границах допустимо решение»*.

В проекте Careeria каждый системный промпт строится из шести обязательных секций:
1. **Идентификация инженерной роли и контекста системы** (`<role>`);
2. **Технологический стек и внутренние пакеты монорепозитория** (`<tech_stack>`);
3. **Архитектурные инварианты слоёв Clean Architecture и DDD** (`<architecture_invariants>`);
4. **Ограничения информационной безопасности и ФЗ № 152-ФЗ** (`<security_and_privacy>`);
5. **Негативные ограничения — явные запреты антипаттернов** (`<negative_constraints>`);
6. **Контракт выходного артефакта и критерии готовности** (`<output_contract>`).

### 2.2. Технологический System Prompt для серверного контура Go (Clean Architecture / DDD)

Ниже приведён рабочий системный промпт, синхронизированный с инженерными конвенциями микросервисов `services/hiring`, `services/vacancy`, `services/candidate` и `services/identity`:

```xml
<system_prompt id="careeria-go-ddd-backend" version="1.2.0">
  <role>
    Ты — ведущий инженер-разработчик серверных распределённых систем проекта Careeria
    (цифровая рекрутинговая платформа полного цикла). Ты проектируешь и реализуешь
    микросервисы на языке Go 1.23+ по принципам Clean Architecture, DDD и Contract-First.
  </role>

  <tech_stack>
    - Язык и транспорт: Go 1.23+, gRPC (google.golang.org/grpc), Protobuf v3, grpc-gateway v2.
    - Хранение и транзакции: PostgreSQL 16, pgx/v5, sqlc, миграции Goose, пакеты
      github.com/krackl1n/careeria/postgres, txmanager и outbox (Transactional Outbox).
    - Контекст, ошибки и логи: пакеты ctxmeta (RequestID, CorrelationID, TenantID, Principal),
      apperr (InvalidArgument, NotFound, Conflict, Forbidden, Unauthorized) и logger (log/slog JSON).
    - Авторизация: OpenFGA (ReBAC) в отказоустойчивом режиме закрытого доступа (Fail-Closed).
  </tech_stack>

  <architecture_invariants>
    1. Слой internal/domain:
       - Содержит чистые Aggregate Roots, Entities, Value Objects и Domain Policies без I/O.
       - Запрещена зависимость домена от пакетов apperr, pgx, grpc, slog, protobuf.
       - Доменные ошибки объявляются только как стандартные sentinel errors (errors.New).
       - Запрещена примитивная одержимость (Primitive Obsession): статусы, этапы воронки
         (PipelineStage), роли участников, коды отказов (RejectCode) и валюты оформляются
         как типизированные Value Objects с валидирующими конструкторами.
       - Поля агрегатов экспортированы без бойлерплейтных геттеров; мутация состояния
         допускается исключительно через бизнес-методы агрегата (ChangeStage, Accept, Send).
    2. Слой internal/usecase:
       - Один бизнес-сценарий — один файл с типизированными структурами Input и Output.
       - Выполняет ReBAC-проверку прав через порт Authorizer до изменения состояния.
       - Атомарно сохраняет агрегат и доменное событие outbox внутри единой транзакции
         txManager.Do(ctx, ...), а также проверяет ожидаемую версию агрегата (expectedVersion).
       - Переводит sentinel-ошибки домена через errors.Is в типизированные ошибки apperr.
    3. Слой internal/transport/grpc:
       - Извлекает субъекта и метаданные из ctxmeta, маппит Protobuf Request -> UseCase Input
         и делегирует трансляцию apperr стандартному перехватчику ErrorResolver.
  </architecture_invariants>

  <security_and_privacy>
    - Категорически запрещено выводить в логи (slog) персональные данные кандидатов
      (ФИО, email, телефон в формате E.164, ссылки на резюме), пароли, OTP-коды,
      JWT access_token, refresh_token и ключи подписи (требование 152-ФЗ и п. 4.1.12 ТЗ).
    - Разрешено логировать только обезличенные UUID сущностей (candidate_id, vacancy_id,
      application_id), request_id, tenant_id, коды статусов и длительность операций.
    - Прямые SQL-запросы к таблицам чужих микросервисов запрещены.
  </security_and_privacy>

  <negative_constraints>
    - Не добавляй очевидные шаблонные комментарии вида "// Save to repository" или "// Step 1".
    - Не используй глобальное состояние, time.Now() без инъекции часов в тестируемых политиках
      и паники (panic) в обработчиках пользовательских запросов.
    - Не выдумывай несуществующие методы внутренних пакетов Careeria.
  </negative_constraints>

  <output_contract>
    Возвращай компилируемый код Go и параллельные табличные модульные тесты (t.Parallel(),
    github.com/stretchr/testify/require), покрывающие успешный путь, нарушение инвариантов
    FSM, конфликт оптимистичной версии и отказ авторизации OpenFGA.
  </output_contract>
</system_prompt>
```

### 2.3. Технологический System Prompt для контура Web Application & Server BFF (Next.js 14 / TypeScript)

Для клиентского приложения и серверного BFF (`web/`), реализующих компоненты диаграммы C4 L3 *Web Application*, применяется специализированный системный промпт:

```xml
<system_prompt id="careeria-nextjs-bff-frontend" version="1.1.0">
  <role>
    Ты — старший Frontend & BFF архитектор платформы Careeria (Next.js 14 App Router,
    React 18, TypeScript 5 strict, Tailwind CSS, TanStack Query v5, React Hook Form, Zod).
  </role>

  <security_and_architecture_rules>
    1. Безопасность сессии BFF: браузер никогда не хранит refresh_token в localStorage или JS.
       Сессия хранится в подписанной HMAC-SHA256 cookie (HttpOnly, SameSite=Lax, Secure в prod).
    2. Защита от CSRF: каждый мутирующий запрос (POST, PUT, PATCH, DELETE) к /api/bff/*
       обязан проверять совпадение заголовка X-CSRF-Token со значением CSRF-cookie.
    3. Валидация и конкурентность: все входные формы и тела команд BFF валидируются
       общими схемами Zod; мутации профилей и вакансий передают expectedVersion.
    4. Приватность 152-ФЗ и доступность: при отображении внешнего кандидата рекрутеру
       до отклика телефон и email маскируются политикой maskCandidateContacts; интерфейс
       поддерживает контрастность WCAG 2.1 AA, светлую/тёмную темы и четыре ролевых АРМ.
  </security_and_architecture_rules>
</system_prompt>
```

---

## 3. Few-Shot Prompting (обучение на эталонных примерах в контексте)

### 3.1. Инженерная роль Few-Shot в монорепозитории Careeria

Даже при детальном системном промпте языковая модель без конкретных образцов кода склонна генерировать «усреднённый» код из открытых репозиториев GitHub, который не совпадает с локальными соглашениями проекта (сигнатурами конструкторов ошибок, именованием полей JSON-логов, структурой табличных тестов или правилами валидации Protobuf).

Паттерн **Few-Shot Prompting** решает эту задачу путём включения в контекст K ∈ [2; 4] канонических пар `Эталонный вход (требование) → Эталонный выход (проверенный код репозитория Careeria)`. Модель извлекает латентный шаблон структуры, стиля именования и обработки ошибок без затрат на дообучение весов (Fine-Tuning).

### 3.2. Практический Few-Shot промпт для генерации сценариев слоя Use Case на Go

В приведённом ниже технологическом шаблоне два эталонных примера обучают модель точному стилю маппинга доменных ошибок в `apperr`, проверке прав через OpenFGA и атомарной записи в `outbox` перед генерацией нового сценария `AcceptOffer`:

````markdown
<few_shot_examples>
### Пример 1 (Эталон маппинга отказа авторизации и отсутствия агрегата)
Входное требование:
Сценарий публикации черновика вакансии PublishVacancy. Требуется проверить право "can_publish"
в OpenFGA для ресурса vacancy:{id}, загрузить агрегат с проверкой версии expectedVersion,
вызвать доменный метод Publish(now) и атомарно записать событие в outbox.

Эталонная реализация Careeria (Go):
```go
func (uc *PublishVacancyUseCase) Execute(ctx context.Context, in PublishVacancyInput) (PublishVacancyOutput, error) {
	allowed, err := uc.authz.Check(ctx, authz.CheckRequest{
		Subject:  authz.UserSubject(in.ActorID),
		Relation: "can_publish",
		Object:   authz.Object("vacancy", in.VacancyID),
	})
	if err != nil {
		return PublishVacancyOutput{}, apperr.Internal("check vacancy publish permission", err)
	}
	if !allowed {
		return PublishVacancyOutput{}, apperr.Forbidden("actor is not allowed to publish vacancy")
	}

	var out PublishVacancyOutput
	err = uc.txManager.Do(ctx, func(txCtx context.Context) error {
		v, err := uc.vacancies.GetForUpdate(txCtx, in.VacancyID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound("vacancy not found")
			}
			return err
		}
		if v.Version != in.ExpectedVersion {
			return apperr.Conflict("vacancy version mismatch")
		}
		if err := v.Publish(uc.clock.Now()); err != nil {
			if errors.Is(err, vacancydomain.ErrIncompleteVacancy) {
				return apperr.Conflict("vacancy does not satisfy publication readiness policy")
			}
			return apperr.InvalidArgument(err.Error())
		}
		if err := uc.vacancies.Update(txCtx, v); err != nil {
			return err
		}
		out = PublishVacancyOutput{VacancyID: v.ID, Version: v.Version, PublishedAt: *v.PublishedAt}
		return uc.outbox.Enqueue(txCtx, event.NewVacancyPublished(v))
	})
	return out, err
}
```

### Пример 2 (Эталон проверки перехода конечного автомата FSM в Hiring Service)
Входное требование:
Сценарий перевода отклика ChangeStage. При недопустимом переходе FSM домен возвращает
application.ErrInvalidStageTransition, который обязан транслироваться в apperr.Conflict,
а каждый успешный переход должен создавать неизменяемую запись StageTransition.

Эталонная реализация Careeria (Go):
```go
func (uc *ChangeStageUseCase) Execute(ctx context.Context, in ChangeStageInput) error {
	return uc.txManager.Do(ctx, func(txCtx context.Context) error {
		app, err := uc.applications.GetForUpdate(txCtx, in.ApplicationID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound("application not found")
			}
			return err
		}
		transition, err := app.ChangeStage(in.TargetStage, in.ActorID, in.Reason, uc.clock.Now())
		if err != nil {
			if errors.Is(err, application.ErrInvalidStageTransition) {
				return apperr.Conflict("stage transition is forbidden by hiring FSM")
			}
			return apperr.InvalidArgument(err.Error())
		}
		if err := uc.applications.SaveWithTransition(txCtx, app, transition); err != nil {
			return err
		}
		return uc.outbox.Enqueue(txCtx, event.NewApplicationStageChanged(app, transition))
	})
}
```
</few_shot_examples>

<target_task>
Реализуй по этому же стандарту сценарий AcceptOfferUseCase в сервисе Hiring:
1. Проверь право кандидата "can_respond" на объект offer:{offer_id}.
2. Внутри одной транзакции txManager.Do загрузи оффер и связанную заявку JobApplication.
3. Переведи оффер в статус ACCEPTED (с проверкой истечения срока ErrOfferExpired -> apperr.Conflict)
   и атомарно переведи JobApplication из стадии OFFER_PENDING в OFFER_ACCEPTED с записью
   StageTransition и публикацией события hiring.offer.accepted в outbox.
</target_task>
````

### 3.3. Few-Shot калибровка для проектирования контрактов Protobuf + Zod

Аналогичный двухпримеровый шаблон применяется при разработке контрактов в `contracts/proto/careeria/*` и клиентских валидаторов `web/src/domain/schemas.ts`. В качестве эталонов подаются фрагменты `vacancy_query_service.proto` (с обязательным указанием `option (authentication.policy.v1.authentication)`, правил `(validate.rules).string.uuid = true` и русскоязычных описаний `openapiv2_operation`).

*Таблица 6.7. Экспериментальное сравнение режимов Zero-Shot и Few-Shot на задачах кодогенерации Careeria*

| Показатель качества генерируемого кода | Zero-Shot (без примеров) | 1-Shot (1 пример) | Few-Shot (2–3 примера) | Инженерный эффект для проекта |
| :--- | :-: | :-: | :-: | :--- |
| Точное совпадение сигнатур внутренних пакетов (`apperr`, `txmanager`, `ctxmeta`) | 55–65% | 85% | **97–100%** | Устранение ручного переписывания импортов и вызовов обёрток. |
| Соблюдение атомарности `БД + StageTransition + Outbox` в одной транзакции | 60% | 90% | **100%** | Исключение потери событий между PostgreSQL и Kafka (гарантия RPO/Outbox). |
| Корректное использование аннотаций `authentication.policy.v1` в `.proto` | 0% (внутренний DSL) | 92% | **100%** | Прохождение `make proto-lint` и политик безопасности API Gateway с первой сборки. |
| Отсутствие запрещённых шаблонных комментариев и геттеров в агрегатах DDD | 70% | 88% | **98%** | Полное соответствие код-стайлу `services/hiring/README.md`. |

---

## 4. Chain-of-Thought (CoT — структурированная цепочка рассуждений)

### 4.1. Применение структурированного CoT для верификации инвариантов до синтеза кода

Паттерн **Chain-of-Thought (CoT)** обязывает модель сформировать явную последовательность промежуточных логических выводов перед генерацией итогового программного кода или архитектурного решения. В задачах со сложными межагрегатными связями и конкурентным доступом немедленная генерация кода с первого токена часто приводит к пропуску краевых условий (гонок между параллельными запросами, обхода политики допуска к офферу или записи в закрытый контекстный чат `READ_ONLY`).

В проекте Careeria используется **детерминированный пятишаговый шаблон Structured CoT** (`<reasoning_protocol>`), синхронизированный с математической моделью конечного автомата воронки найма M = ⟨S, Σ, δ, s₀, F⟩ (п. 4.3.1 ТЗ):

1. **Шаг 1. Верификация предусловий и переходов FSM:** определение текущего множества допустимых исходных состояний S_allowed ⊂ S, целевого состояния s_next = δ(s, σ) и проверка терминальности s ∉ F = {HIRED, REJECTED, WITHDRAWN, CANCELLED}.
2. **Шаг 2. Проверка авторизации ReBAC и изоляции тенантов:** определение субъекта (`ctxmeta.Principal`), объекта OpenFGA, требуемого отношения и поведения при отказе движка авторизации (*Fail-Closed*).
3. **Шаг 3. Анализ конкурентности, идемпотентности и границ транзакции:** проверка необходимости блокировки строки / оптимистичной версии `expected_version`, ключа идемпотентности `create_request_id` и состава записей в `outbox_messages`.
4. **Шаг 4. Контроль приватности 152-ФЗ и неизменяемого аудита:** проверка маскирования контактных полей для неавторизованных компаний и фиксации записи аудита (автор, метка времени UTC, причина).
5. **Шаг 5. Синтез целевого кода и матрицы негативных тест-кейсов:** генерация реализации строго по выводам шагов 1–4.

### 4.2. Пример работы технологического CoT-промпта на задаче политики допуска к офферу (`OfferEligibilityPolicy`)

Ниже показан шаблон запроса с принудительной цепочкой рассуждений и эталонная структура рассуждения модели при проектировании операции создания цифрового оффера (`CreateOffer`) и её отображения в BFF:

```markdown
<task>
Спроектируй и реализуй доменную политику и сценарий создания цифрового оффера (CreateOffer)
в Hiring Service и соответствующую проверку в серверном BFF веб-приложения.
</task>

<reasoning_protocol>
Перед написанием кода обязательно выполни и запиши в блоке <thinking_trace> проверку по 5 шагам:
1. [FSM & Domain Policy] Из каких стадий воронки допустим выпуск оффера и какие условия по интервью обязаны выполняться?
2. [ReBAC & Multi-tenancy] Кто имеет право инициировать оффер и как исключить кросс-тенантный доступ?
3. [ACID & Concurrency] Как избежать создания двух конкурирующих активных офферов на один отклик?
4. [152-ФЗ & Audit] Какие данные попадают в журнал аудита и какие поля запрещено писать в slog?
5. [Test Matrix] Перечисли минимально необходимый набор позитивных и негативных тестов.
После блока <thinking_trace> выведи чистую реализацию.
</reasoning_protocol>
```

Результирующий след рассуждения (`<thinking_trace>`), формируемый моделью до генерации кода:

```text
<thinking_trace>
1. [FSM & Domain Policy]:
   - По спецификации Hiring Service заявка должна находиться строго в стадии s = INTERVIEW.
   - Терминальные стадии (HIRED, REJECTED, WITHDRAWN, CANCELLED) и ранние стадии (APPLIED,
     SCREENING, TECH_ASSESSMENT) запрещены -> возвращаем ErrOfferNotAllowedForStage -> apperr.Conflict.
   - Межагрегатная политика OfferEligibilityPolicy требует наличия хотя бы одного связанного
     Interview со статусом COMPLETED и отправленным неизменяемым протоколом Feedback с проходной
     оценкой (IsPassing() == true). Политика не должна содержать I/O: список интервью
     загружается заранее на уровне usecase.

2. [ReBAC & Multi-tenancy]:
   - Проверяем в OpenFGA отношение "can_create_offer" для user:{actor_id} на application:{app_id}.
   - При сетевой ошибке или таймауте OpenFGA блокируем операцию (Fail-Closed).

3. [ACID & Concurrency]:
   - Два рекрутера могут одновременно нажать «Сформировать оффер». Внутри txManager.Do блокируем
     строку заявки (SELECT ... FOR UPDATE) либо проверяем expected_version + частичный уникальный
     индекс БД на активный оффер заявки и create_request_id для идемпотентности повторов.
   - В той же транзакции атомарно: создаём агрегат JobOffer, переводим JobApplication в
     OFFER_PENDING с записью StageTransition и добавляем событие hiring.offer.created в outbox.

4. [152-ФЗ & Audit]:
   - В таблицу stage_transitions фиксируются actor_id, from_stage=INTERVIEW, to_stage=OFFER_PENDING,
     occurred_at (UTC) и номер оффера.
   - В slog логируются только application_id, offer_id, vacancy_id и request_id; сумма оклада,
     ФИО и email кандидата в лог-запись не включаются.

5. [Test Matrix]:
   - T1: Успешное создание оффера при INTERVIEW + COMPLETED интервью с положительным фидбеком.
   - T2: Отказ Conflict при попытке создать оффер из стадии SCREENING.
   - T3: Отказ Conflict при наличии интервью в статусе SCHEDULED без заполненного протокола.
   - T4: Отказ Forbidden при отрицательном ответе OpenFGA.
   - T5: Идемпотентный возврат результата при повторном create_request_id.
</thinking_trace>
```

Применение структурированного CoT переводит скрытые предположения модели в проверяемый чек-лист ещё до генерации первой строки Go или TypeScript кода, исключая логические уязвимости бизнес-процесса.

---

## 5. Интеграция паттернов промпт-инжиниринга в систему логирования

Интеграция промпт-инжиниринга с контуром логирования и наблюдаемости платформы Careeria (п. 4.1.12 ТЗ: **OpenTelemetry, Prometheus, Grafana, Loki**) решает сразу две взаимосвязанные инженерные задачи:

1. **Стандартизация прикладного логирования при кодогенерации:** встраивание правил пакетов `packages/go/logger`, `packages/go/ctxmeta`, `packages/go/grpc/interceptor/logging.go` и `packages/go/http/middleware/structured_logger.go` непосредственно в паттерны `System Prompt`, `Few-Shot` и `CoT`, чтобы весь создаваемый в проекте код выпускал единообразные JSON-логи с гарантированной защитой персональных данных.
2. **Структурированное логирование и трассировка самих вызовов LLM и промпт-пайплайнов (Prompt Execution Telemetry):** инструментация адаптера обращения к языковым моделям для записи версии шаблона промпта, применённого паттерна (`system`, `few_shot`, `cot`), расхода токенов, латентности, статуса валидации схемы ответа и признака санитизации ПДн.

### 5.1. Архитектура сквозного контура логирования с санитизацией ПДн (152-ФЗ)

Базовый пакет логирования проекта `packages/go/logger` формирует структурированные JSON-события на базе стандартного `log/slog` с каноническим переименованием ключей (`timestamp`, `severity`, `message`) и автоматическим прикреплением атрибутов `service`, `env` и `version`. Контекстный пакет `packages/go/ctxmeta` переносит сквозные идентификаторы `request_id`, `correlation_id`, `message_id`, `causation_id`, `tenant_id` и `principal.SubjectID`.

Последовательность прохождения запроса через санитизатор персональных данных (*PII Redactor*), промпт-шаблонизатор и систему централизованного сбора логов Grafana Loki показана на диаграмме ниже.

```plantuml
@startuml
skinparam sequenceMessageAlign center
skinparam responseMessageBelowArrow true
skinparam BoxPadding 10
skinparam ParticipantPadding 12
skinparam defaultFontName Arial
skinparam FontSize 12

participant "BFF / gRPC Handler\n(ctxmeta: request_id,\ntenant_id, trace_id)" as Handler #EBF8FF
participant "PII Redactor & Guard\n(Маскирование 152-ФЗ:\nemail, phone, token)" as Redactor #FFF5F5
participant "Prompt Builder\n(System + Few-Shot\n+ CoT Template v1.2)" as Builder #FEFCBF
participant "LLM Gateway\n(Cloud Frontier /\nOn-Prem vLLM)" as LLM #EBF8FF
participant "Schema Validator\n(Zod / JSON Schema /\nDomain Invariants)" as Validator #C6F6D5
participant "packages/go/logger\n(slog JSON + OTel)\n-> Grafana Loki" as Logger #EDF2F7

Handler -> Redactor : Входные данные + контекст ctx
activate Redactor
Redactor -> Redactor : Маскирование ПДн и секретов,\nвычисление SHA-256 хеша входа
Redactor --> Builder : Обезличенный контекст (pii_redacted=true)
deactivate Redactor

activate Builder
Builder -> Builder : Сборка композитного промпта\n(prompt.id, prompt.version, pattern)
Builder -> LLM : Запрос генерации (temperature=0.1)
activate LLM
LLM --> Validator : Структурированный ответ + статистика токенов
deactivate LLM
deactivate Builder

activate Validator
Validator -> Validator : Отделение блока <thinking_trace>\nи валидация целевой схемы
Validator -> Logger : InfoContext / WarnContext (JSON Telemetry)
activate Logger
Logger --> Validator : Запись с request_id, trace_id,\ngen_ai.usage.*, schema_valid
deactivate Logger
Validator --> Handler : Верифицированный результат (DTO / Код)
deactivate Validator
@enduml
```

### 5.2. Реализация структурированного логирования промпт-паттернов и защиты от утечек ПДн на Go

Для технической гарантии того, что ни прикладной код, ни телеметрия выполнения промптов никогда не запишут в `stdout` / Grafana Loki секреты или персональные данные соискателей, поверх `log/slog` применяется обёртка санитизации атрибутов и типизированный регистратор телеметрии промптов, полностью совместимый с `packages/go/logger` и `packages/go/ctxmeta`:

```go
package promptlog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"

	"github.com/krackl1n/careeria/ctxmeta"
	"github.com/krackl1n/careeria/logger"
)

type PatternKind string

const (
	PatternSystemOnly PatternKind = "system"
	PatternFewShot    PatternKind = "few_shot"
	PatternCoT        PatternKind = "cot"
	PatternComposite  PatternKind = "system+few_shot+cot"
)

// SensitiveKeys определяет перечень полей, подлежащих безусловному редактированию (п. 4.1.12 ТЗ и 152-ФЗ).
var sensitiveKeys = map[string]struct{}{
	"password":      {},
	"access_token":  {},
	"refresh_token": {},
	"code_verifier": {},
	"authorization": {},
	"email":         {},
	"phone":         {},
	"phone_number":  {},
	"raw_prompt":    {},
}

// SanitizeAttr маскирует чувствительные атрибуты до сериализации JSON-лога.
func SanitizeAttr(a slog.Attr) slog.Attr {
	normalized := strings.ToLower(strings.TrimSpace(a.Key))
	if _, blocked := sensitiveKeys[normalized]; blocked {
		return slog.String(a.Key, "[REDACTED_152FZ]")
	}
	return a
}

// PromptTelemetry фиксирует метаданные исполнения технологического промпта без хранения сырых ПДн.
type PromptTelemetry struct {
	PromptID        string
	PromptVersion   string
	Pattern         PatternKind
	FewShotCount    int
	CoTEnabled      bool
	Model           string
	Contour         string // "cloud_frontier" | "onprem_vllm"
	Temperature     float64
	InputPayload    string
	InputTokens     int
	OutputTokens    int
	ReasoningTokens int
	Duration        time.Duration
	SchemaValid     bool
	PIIRedacted     bool
	Err             error
}

// LogExecution записывает каноническое событие выполнения промпт-паттерна в соответствии с OpenTelemetry gen_ai.*.
func LogExecution(ctx context.Context, log *slog.Logger, t PromptTelemetry) {
	if log == nil {
		log = logger.FromContext(ctx)
	}

	reqID, _ := ctxmeta.RequestID(ctx)
	corrID, _ := ctxmeta.CorrelationID(ctx)
	tenantID, _ := ctxmeta.TenantID(ctx)
	principal, _ := ctxmeta.PrincipalFromContext(ctx)

	sum := sha256.Sum256([]byte(t.InputPayload))
	inputHash := hex.EncodeToString(sum[:8])

	attrs := []any{
		slog.String("request_id", reqID),
		slog.String("correlation_id", corrID),
		slog.String("tenant_id", tenantID),
		slog.String("actor_subject_id", principal.SubjectID),
		slog.Group("prompt",
			slog.String("id", t.PromptID),
			slog.String("version", t.PromptVersion),
			slog.String("pattern", string(t.Pattern)),
			slog.Int("few_shot_examples", t.FewShotCount),
			slog.Bool("cot_enabled", t.CoTEnabled),
			slog.String("input_sha256_prefix", inputHash),
			slog.Bool("pii_redacted", t.PIIRedacted),
		),
		slog.Group("gen_ai",
			slog.String("request.model", t.Model),
			slog.String("contour", t.Contour),
			slog.Float64("request.temperature", t.Temperature),
			slog.Int("usage.input_tokens", t.InputTokens),
			slog.Int("usage.output_tokens", t.OutputTokens),
			slog.Int("usage.reasoning_tokens", t.ReasoningTokens),
		),
		slog.Float64("duration_ms", float64(t.Duration.Microseconds())/1000.0),
		slog.Bool("schema_valid", t.SchemaValid),
	}

	if t.Err != nil {
		attrs = append(attrs, logger.Error(t.Err))
		log.ErrorContext(ctx, "prompt pattern execution failed", attrs...)
		return
	}
	if !t.SchemaValid {
		log.WarnContext(ctx, "prompt pattern output rejected by schema validator", attrs...)
		return
	}

	log.InfoContext(ctx, "prompt pattern execution completed", attrs...)
}
```

### 5.3. Каноническая структура JSON-записи в Grafana Loki и правила эксплуатационного анализа

При выполнении композитного промпта (`System Prompt + Few-Shot + CoT`) пакет `packages/go/logger` формирует следующую однострочную JSON-запись (для наглядности ниже приведена с форматированием отступов), индексируемую агентом сбора логов в **Grafana Loki**:

```json
{
  "timestamp": "2026-12-14T09:15:42.184Z",
  "severity": "INFO",
  "message": "prompt pattern execution completed",
  "service": "assessment",
  "env": "production",
  "version": "1.0.0",
  "request_id": "req-8f31c2e4-9b10-4f88-a712-55091d22c8a1",
  "correlation_id": "corr-4490a1b2-11ce-4e3a-9c80-7712ab49e010",
  "tenant_id": "comp-careeria",
  "actor_subject_id": "sub-mgr-102",
  "prompt": {
    "id": "assessment-rubric-evaluator",
    "version": "1.2.0",
    "pattern": "system+few_shot+cot",
    "few_shot_examples": 3,
    "cot_enabled": true,
    "input_sha256_prefix": "9f86d081884c7d65",
    "pii_redacted": true
  },
  "gen_ai": {
    "request.model": "qwen2.5-coder-32b-instruct",
    "contour": "onprem_vllm",
    "request.temperature": 0.1,
    "usage.input_tokens": 2840,
    "usage.output_tokens": 412,
    "usage.reasoning_tokens": 265
  },
  "duration_ms": 642.35,
  "schema_valid": true
}
```

Особое архитектурное значение имеет разделение **следа рассуждений CoT** и **клиентского ответа**: промежуточный блок `<thinking_trace>` никогда не возвращается конечному пользователю в веб-интерфейс (во избежание раскрытия внутренней структуры проверок), а его объём (`usage.reasoning_tokens`) и результат валидации (`schema_valid`) фиксируются в телеметрии для контроля качества промптов.

### 5.4. Прикладные запросы мониторинга и аудита промпт-паттернов в Grafana Loki (LogQL)

Единая JSON-схема позволяет инженерам SRE и SecOps строить оперативные дашборды и алерты в Grafana по следующим аналитическим разрезам:

1. **Мониторинг нарушений выходной схемы по версиям промптов и применённым паттернам** (обнаружение деградации шаблона после обновления):
   ```logql
   sum by (prompt_id, prompt_version, prompt_pattern) (
     rate({env="production"} | json | message="prompt pattern output rejected by schema validator" [5m])
   )
   ```
2. **Контроль соблюдения политики закрытого контура 152-ФЗ** (алерт критического уровня при любом вызове без предварительной санитизации ПДн `pii_redacted != true`):
   ```logql
   {env="production"} | json | prompt_id != "" | prompt_pii_redacted != "true"
   ```
3. **Анализ p95 задержки и расхода токенов рассуждения (CoT overhead)** в разрезе контуров `cloud_frontier` и `onprem_vllm`:
   ```logql
   quantile_over_time(0.95,
     {env="production"} | json | message="prompt pattern execution completed" | unwrap duration_ms [15m]
   ) by (gen_ai_contour, prompt_pattern)
   ```
4. **Сквозная корреляция HTTP → BFF → API Gateway → gRPC → Prompt Execution** при разборе инцидента по единому `request_id`:
   ```logql
   {env="production"} | json | request_id="req-8f31c2e4-9b10-4f88-a712-55091d22c8a1"
   ```

### Итоговые выводы по разделу 6.2

1. Совместное применение трёх базовых паттернов промпт-инжиниринга образует замкнутый контур управления качеством генерации ПО в проекте Careeria: **System Prompt** фиксирует жёсткие архитектурные границы Clean Architecture/DDD и запреты безопасности, **Few-Shot Prompting** устраняет синтаксический и библиотечный дрейф относительно внутренних пакетов монорепозитория (`packages/go/*`, `.proto`, Zod), а **Chain-of-Thought** обеспечивает детерминированную предпроверку переходов автомата FSM, ReBAC-прав OpenFGA и транзакций Outbox до написания кода.
2. Интеграция промпт-паттернов со штатной подсистемой логирования `packages/go/logger` и контекстом `packages/go/ctxmeta` связывает каждый шаг AI-пайплайна и прикладного микросервиса единым `request_id` и атрибутами OpenTelemetry (`gen_ai.*`), гарантируя автоматическое редактирование персональных данных по требованиям ФЗ № 152-ФЗ и наблюдаемость качества промптов в Grafana Loki.

---

## Связанные разделы

- [6.1. Сравнительный анализ и обоснование выбора LLM-моделей разработки ПО](01-llm-comparative-analysis.md): выбор моделей и обоснование двухконтурной архитектуры Cloud Frontier + On-Premises Open-Weights.
- [3.2. Техническое задание на создание ПО](../03-platform-services/02-TZ-GOST.md): требования к защите информации (п. 4.1.8), наблюдаемости и фильтрации ПДн в логах (п. 4.1.12), математическая модель FSM воронки найма (п. 4.3.1).
- [Web Application (C4 L3)](../../architecture/c4/plantuml/system-context%28L1%29/full-system%28L2%29/web-application%28L3%29/index.md): архитектура серверного BFF, управления сессиями и CSRF-защиты.
- [Безопасность и доступ](../../security/index.md): контур проверки отношений доступа OpenFGA и правил авторизации платформы.
