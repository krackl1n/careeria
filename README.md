# Careeria

Careeria — рекрутинговая платформа полного цикла: профиль кандидата, вакансии, отклики, этапы найма, оценивание, коммуникации, видеособеседования, файлы и уведомления.

## Локальный запуск сайта и сервисов

Из корня проекта выполните `make site`. Откройте [Careeria](http://localhost:3000) и [Mailpit с кодами регистрации](http://localhost:8025). Для остановки с сохранением данных используйте `make site-stop`.

[Инструкция по запуску и ручной проверке найма от публикации вакансии до принятия в штат](web/README.md)

## Целевой стек

- Frontend: Next.js, React, TypeScript, Tailwind CSS, TanStack Query, React Hook Form и Zod.
- Backend: Go, gRPC, Protobuf, `grpc-gateway`, `pgx`, `sqlc` и Goose.
- Данные: PostgreSQL, transactional outbox и MinIO/S3 API.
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
