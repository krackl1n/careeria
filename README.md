# Careeria

Careeria — рекрутинговая платформа полного цикла: профиль кандидата, вакансии, отклики, этапы найма, оценивание, коммуникации, видеособеседования, файлы и уведомления.

## Запуск веб-приложения с постоянными данными

Выполните `make up` и откройте [локальный стенд](http://127.0.0.1:13000). Вход и регистрация проходят через Identity. Код регистрации поступает в [Mailpit](http://127.0.0.1:8025). Получите его командой `make mail EMAIL=user@example.test`, подставив адрес из формы. [Инструкция по запуску и проверке](deploy/workspace/README.md) описывает хранение данных, OpenFGA, проверку файлов, подпись офферов и ограничения стенда.

Для наполнения работающего стенда выполните `make seed`. [Учётные записи и совместный редактор](deploy/workspace/README.md#демонстрационные-данные).

## Целевой стек

- Frontend: Next.js, React, TypeScript, Tailwind CSS, TanStack Query, React Hook Form и Zod.
- Backend: Go, gRPC, Protobuf, `grpc-gateway`, `pgx`, `sqlc` и Goose.
- Данные: PostgreSQL, transactional outbox и SeaweedFS/S3 API.
- События: Apache Kafka, Avro, Apicurio Registry и Debezium PostgreSQL Connector.
- Identity и доступ: OAuth 2.0/OIDC, JWT, Keycloak и OpenFGA.
- Realtime и медиа: Centrifugo/WebSocket и LiveKit/WebRTC.
- Наблюдаемость: OpenTelemetry, Prometheus, Grafana и Loki.

Подробное описание контейнеров, протоколов, владения данными и командной сегментации находится в [документации C4-PlantUML](docs/architecture/c4/README.md).

## Документация

```sh
make docs
```

Команда собирает Docker-образ с MkDocs, PlantUML и Java, запускает готовый сайт на `http://localhost:18882` и открывает браузер. Изменения Markdown и PlantUML автоматически обновляют сайт. Остановка — `make docs-stop`.

Для документации нужен Docker с Compose. Node.js, Python и Java на рабочей машине не требуются.

```sh
make docs-build              # Статический сайт в .site-docs/
make docs-test               # Проверка страниц, схем и ссылок
make architecture-validate   # Проверка исходников PlantUML
cp docs/.env.example docs/.env  # Один раз: локальные настройки сайта
make docs
```

- [Обзор документации](docs/index.md).
- [Как писать документацию](docs/contributing/index.md) — структура страниц, IDEF0 и PlantUML.
- [IDEF0-диаграммы кодом](docs/contributing/idef0/index.md) — вложенность, SVG и настройки цветов.
- Конфигурация сайта: `mkdocs.yml`; зависимости: `docs/requirements.txt`.
- Локальные настройки контейнера: `docs/.env` (шаблон — `docs/.env.example`).
- Схемы C4-PlantUML: `docs/architecture/c4/plantuml/`.
