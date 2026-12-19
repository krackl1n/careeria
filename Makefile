SHELL := /bin/sh

.DEFAULT_GOAL := help

GO ?= go
NPM ?= npm

COMPOSE_LOCAL ?= docker compose -p careeria -f docker-compose.local.yaml -f docker-compose.app.yaml
APP_SERVICES := identity company candidate vacancy hiring communication notification assessment file
COMPOSE_SERVER ?= docker compose -f docker-compose.server.yaml
COMPOSE ?= $(COMPOSE_LOCAL)

GO_TOOL_BIN := $(shell $(GO) env GOBIN)
ifeq ($(strip $(GO_TOOL_BIN)),)
GO_TOOL_BIN := $(shell $(GO) env GOPATH)/bin
endif

BUF_VERSION ?= v1.69.0
GOOSE_VERSION ?= v3.27.2
PROTOC_GEN_GO_VERSION ?= v1.36.11
PROTOC_GEN_GO_GRPC_VERSION ?= v1.5.1
GRPC_GATEWAY_VERSION ?= v2.29.0
PROTOC_GEN_VALIDATE_VERSION ?= v1.3.3

OPENFGA_CLI_VERSION ?= v0.7.20
OPENFGA_CLI_IMAGE ?= openfga/cli:$(OPENFGA_CLI_VERSION)
OPENFGA_CLI_API_URL ?= http://host.docker.internal:$(OPENFGA_HTTP_PORT)
OPENFGA_HTTP_PORT ?= 18081
OPENFGA_STORE_NAME ?= careeria

PLANTUML_VERSION ?= 1.2026.8
PLANTUML_IMAGE ?= plantuml/plantuml:$(PLANTUML_VERSION)
PLANTUML_JAR ?=
DOCS_DIR := docs
-include $(DOCS_DIR)/.env
DOCS_PORT ?= 18882
DOCS_OPEN ?= 1
DOCS_START_TIMEOUT ?= 300
DOCS_COMPOSE := DOCS_PORT=$(DOCS_PORT) docker compose --env-file $(DOCS_DIR)/.env -f $(DOCS_DIR)/docker-compose.yml
DOCS_ENV := $(DOCS_DIR)/.env

BUF ?= $(GO_TOOL_BIN)/buf
GOOSE ?= $(GO_TOOL_BIN)/goose

CONTRACTS_DIR := contracts
PROTO_DIR := $(CONTRACTS_DIR)/proto
PROTO_VENDOR_DIR := $(CONTRACTS_DIR)/vendor

OPENFGA_MODEL_DIR := $(CURDIR)/authz/openfga
OPENFGA_MODEL_FILE := /model/model.fga
OPENFGA_TEST_FILE := /model/model.fga.yaml

PLANTUML_ARCHITECTURE_DIR := docs/architecture/c4
PLANTUML_ARCHITECTURE_SOURCE_DIR := $(PLANTUML_ARCHITECTURE_DIR)/plantuml
PLANTUML_ARCHITECTURE_OUTPUT_DIR := $(PLANTUML_ARCHITECTURE_DIR)/images/generated
PLANTUML_ARCHITECTURE_SOURCES := $(shell find $(PLANTUML_ARCHITECTURE_SOURCE_DIR) -type f -name '*.puml' ! -path '*/common/*' ! -path '*/model/*' | sort | sed "s/.*/'&'/")

MODULE_DIRS := $(shell find . \( -path './.local' -o -name node_modules -o -name vendor \) -prune -o -name go.mod -exec dirname {} \; | sort)
MIGRATION_SERVICES := identity vacancy candidate hiring company notification file communication assessment

.PHONY: \
	help \
	bootstrap deps tools proto-tools install-goose smoke gateway-exceptions company-smoke scenario-audit \
	proto-deps proto-deps-check proto-vendor proto-vendor-check \
	up up-d up-server up-server-d \
	server-openfga-bootstrap local-bootstrap local-bootstrap-roles \
	down down-server clean restart logs ps \
	docker-build compose-config compose-config-server \
	build test vet check fmt \
	authz-model-test authz-store-create authz-model-write \
	docs docs-build docs-stop docs-test idef0-render \
	architecture-validate \
	plantuml-architecture plantuml-architecture-validate \
	run-gateway run-identity run-vacancy run-candidate run-hiring run-web run-company run-notification run-file run-communication run-assessment \
  web-install web-build web-test web-typecheck \
	migrate-new migrate-up migrate-status migrate-version \
	proto-generate proto-lint proto-format

help: ## Print available commands.
	@awk 'BEGIN {FS = ":.*##"; print "Usage: make <target>\n"} /^[a-zA-Z0-9_-]+:.*##/ {printf "  %-24s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

bootstrap: deps tools ## Prepare a development machine without changing vendored proto dependencies.

deps: ## Download every Go module dependency.
	@set -e; \
	for module in $(MODULE_DIRS); do \
		(cd "$$module" && GOWORK=off $(GO) mod download); \
	done

tools: proto-tools install-goose ## Install all development tools.

proto-tools: ## Install tools required for protobuf generation.
	@test -x "$(GO_TOOL_BIN)/buf" || $(GO) install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	@test -x "$(GO_TOOL_BIN)/protoc-gen-go" || $(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	@test -x "$(GO_TOOL_BIN)/protoc-gen-go-grpc" || $(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION)
	@test -x "$(GO_TOOL_BIN)/protoc-gen-validate" || $(GO) install github.com/envoyproxy/protoc-gen-validate@$(PROTOC_GEN_VALIDATE_VERSION)
	@test -x "$(GO_TOOL_BIN)/protoc-gen-grpc-gateway" || $(GO) install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@$(GRPC_GATEWAY_VERSION)
	@test -x "$(GO_TOOL_BIN)/protoc-gen-openapiv2" || $(GO) install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@$(GRPC_GATEWAY_VERSION)

install-goose: ## Install Goose using go install.
	$(GO) install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)

proto-deps: proto-vendor-check ## Compatibility alias: verify locally vendored protobuf dependencies.

proto-deps-check: proto-vendor-check ## Compatibility alias for offline protobuf dependency verification.

proto-vendor: proto-vendor-check ## Verify protobuf dependencies vendored in the repository.

proto-vendor-check: ## Verify files required for offline protobuf generation.
	@test -f "$(PROTO_VENDOR_DIR)/manifest.yaml"
	@test -f "$(PROTO_VENDOR_DIR)/envoyproxy/protoc-gen-validate/validate/validate.proto"
	@test -f "$(PROTO_VENDOR_DIR)/googleapis/googleapis/google/api/annotations.proto"
	@test -f "$(PROTO_VENDOR_DIR)/grpc-ecosystem/grpc-gateway/protoc-gen-openapiv2/options/openapiv2.proto"

.PHONY: init check-app mail seed
init: ## Prepare local credentials and signing keys.
	@sh scripts/workspace/init.sh

up: init ## Start Careeria and Mailpit in the background.
	$(COMPOSE) up -d postgres redis kafka openfga seaweedfs clamav mailpit
	@sh scripts/workspace/fga.sh
	@sh scripts/workspace/build.sh
	$(COMPOSE) build $(APP_SERVICES) api-gateway runner web
	$(COMPOSE) up -d --no-build $(APP_SERVICES) livekit
	docker run --rm --network careeria_default --entrypoint /app/provision careeria-identity:local
	$(COMPOSE) up -d --no-build --no-deps --force-recreate api-gateway
	$(COMPOSE) up -d --no-deps --wait --wait-timeout 180 web
	@echo "Careeria  http://127.0.0.1:13000"
	@printf 'Mailpit   http://%s\n' "$$($(COMPOSE) port mailpit 8025)"

up-d: up ## Start Careeria in the background.

up-server: ## Start the server stack without published service or database ports.
	$(COMPOSE_SERVER) up --build

up-server-d: ## Start the server stack in the background without published ports.
	$(COMPOSE_SERVER) up --build --detach

server-openfga-bootstrap: ## Create or reuse the server OpenFGA store, publish the current model, and update .env IDs.
	./scripts/openfga/bootstrap-server.sh

local-bootstrap: ## Build the local stack, migrate databases and run smoke checks.
	./scripts/bootstrap-local.sh

smoke: ## Check public operations through HTTP Gateway and the real service integrations.
	$(GO) run scripts/local/*.go

scenario-audit: ## Check documented business scenarios through Gateway and write a readiness report.
	./scripts/local/check-scenarios.sh

company-smoke: ## Check Company invitations, membership lifecycle and Identity dependency failures through Gateway.
	./scripts/local/check-gateway.sh --company-invitation

gateway-exceptions: ## Check every public RPC through the HTTP gateway and write a per-route report.
	./scripts/local/check-gateway.sh

local-bootstrap-roles: ## Create missing baseline roles; ORGANIZATION_ID and OWNER_SUB are required.
	@test -n "$(ORGANIZATION_ID)" || { \
		printf '%s\n' 'ORGANIZATION_ID is required' >&2; \
		exit 2; \
	}
	@test -n "$(OWNER_SUB)" || { \
		printf '%s\n' 'OWNER_SUB is required' >&2; \
		exit 2; \
	}
	./scripts/organization/bootstrap-roles.sh \
		--organization-id "$(ORGANIZATION_ID)" \
		--owner-sub "$(OWNER_SUB)"

down: ## Stop and remove local containers and the network.
	$(COMPOSE) down

down-server: ## Stop and remove the server Compose stack.
	$(COMPOSE_SERVER) down

clean: ## Stop the stack and remove local PostgreSQL data.
	$(COMPOSE) down --volumes --remove-orphans

restart: ## Restart running local services.
	$(COMPOSE) restart

logs: ## Follow local service logs.
	$(COMPOSE) logs --follow

ps: ## Show local service status.
	$(COMPOSE) ps

docker-build: init ## Build Docker images without starting services.
	@sh scripts/workspace/build.sh
	$(COMPOSE) build $(APP_SERVICES) api-gateway runner web

compose-config: ## Validate and render the local Compose configuration.
	$(COMPOSE) config

compose-config-server: ## Validate and render the server Compose configuration.
	$(COMPOSE_SERVER) config

build: ## Compile every Go module.
	@set -e; \
	for module in $(MODULE_DIRS); do \
		(cd "$$module" && $(GO) build ./...); \
	done

test: ## Run tests in every Go module.
	@set -e; \
	for module in $(MODULE_DIRS); do \
		(cd "$$module" && $(GO) test ./...); \
	done

vet: ## Run go vet in every Go module.
	@set -e; \
	for module in $(MODULE_DIRS); do \
		(cd "$$module" && $(GO) vet ./...); \
	done

check: test vet proto-lint authz-model-test architecture-validate ## Run the local verification suite.

fmt: ## Format all Go source files.
	@gofmt -w $$(find . -name '*.go' -not -path '*/vendor/*')

authz-model-test: ## Validate the OpenFGA model and run its authorization tests.
	docker run --rm \
		-v "$(OPENFGA_MODEL_DIR):/model:ro" \
		$(OPENFGA_CLI_IMAGE) \
		model test --tests $(OPENFGA_TEST_FILE)

authz-store-create: ## Create an OpenFGA store with the current model and print both generated IDs.
	docker run --rm \
		--add-host host.docker.internal:host-gateway \
		-e FGA_API_URL="$(OPENFGA_CLI_API_URL)" \
		-v "$(OPENFGA_MODEL_DIR):/model:ro" \
		$(OPENFGA_CLI_IMAGE) \
		store create \
			--name "$(OPENFGA_STORE_NAME)" \
			--model $(OPENFGA_MODEL_FILE)

authz-model-write: ## Write a new immutable model version; OPENFGA_STORE_ID is required.
	@test -n "$(OPENFGA_STORE_ID)" || { \
		printf '%s\n' 'OPENFGA_STORE_ID is required' >&2; \
		exit 2; \
	}
	docker run --rm \
		--add-host host.docker.internal:host-gateway \
		-e FGA_API_URL="$(OPENFGA_CLI_API_URL)" \
		-v "$(OPENFGA_MODEL_DIR):/model:ro" \
		$(OPENFGA_CLI_IMAGE) \
		model write \
			--store-id "$(OPENFGA_STORE_ID)" \
			--file $(OPENFGA_MODEL_FILE)

$(DOCS_ENV): $(DOCS_DIR)/.env.example
	@cp "$<" "$@"

docs-build: $(DOCS_ENV) ## Build the static documentation site in a container.
	@$(DOCS_COMPOSE) run --build --rm docs python -m mkdocs build --config-file mkdocs.yml --strict

docs: $(DOCS_ENV) ## Start the documentation container with live reload.
	@set -eu; \
	port='$(DOCS_PORT)'; \
	while lsof -nP -iTCP:"$$port" -sTCP:LISTEN >/dev/null 2>&1; do \
		port=$$((port + 1)); \
	done; \
	url="http://localhost:$$port/"; \
	env DOCS_PORT="$$port" docker compose --env-file $(DOCS_DIR)/.env -f $(DOCS_DIR)/docker-compose.yml up --build --detach --force-recreate docs; \
	attempt=0; \
	until curl --fail --silent --output /dev/null "$$url"; do \
		if [ "$$attempt" -ge "$(DOCS_START_TIMEOUT)" ]; then \
			printf '%s\n' "Документация не стала доступна за $(DOCS_START_TIMEOUT) с: $$url" >&2; \
			env DOCS_PORT="$$port" docker compose --env-file $(DOCS_DIR)/.env -f $(DOCS_DIR)/docker-compose.yml logs --tail=100 docs >&2; \
			exit 1; \
		fi; \
		if ! env DOCS_PORT="$$port" docker compose --env-file $(DOCS_DIR)/.env -f $(DOCS_DIR)/docker-compose.yml ps --status running --services | grep -qx docs; then \
			printf '%s\n' 'Контейнер документации завершился до запуска. Последние логи:' >&2; \
			env DOCS_PORT="$$port" docker compose --env-file $(DOCS_DIR)/.env -f $(DOCS_DIR)/docker-compose.yml logs --tail=100 docs >&2; \
			exit 1; \
		fi; \
		attempt=$$((attempt + 1)); \
		sleep 1; \
	done; \
	if [ "$(DOCS_OPEN)" != "0" ]; then \
		case "$(shell uname -s)" in Darwin) open "$$url" ;; Linux) xdg-open "$$url" ;; esac; \
	fi; \
	printf '%s\n' "Документация: $$url · остановка: make docs-stop"

docs-stop: ## Stop the documentation container.
	@$(DOCS_COMPOSE) down

docs-test: $(DOCS_ENV) ## Build and verify documentation in a container.
	@$(DOCS_COMPOSE) run --build --rm docs sh -c 'python -m unittest discover -s docs/tools -p "test_idef0*.py" && python -m mkdocs build --config-file mkdocs.yml --strict && python docs/tools/idef0_render.py --check && python docs/tools/idef0_inline.py --check && python docs/tools/check.py'

idef0-render: $(DOCS_ENV) ## Render all IDEF0-SVG models in the documentation.
	@$(DOCS_COMPOSE) run --build --rm docs sh -c 'python docs/tools/idef0_render.py && python docs/tools/idef0_inline.py'

architecture-validate: plantuml-architecture-validate ## Validate the PlantUML architecture sources.

plantuml-architecture: ## Render C4-PlantUML diagrams using Docker, or Java when Docker is unavailable.
	@PLANTUML_VERSION="$(PLANTUML_VERSION)" PLANTUML_IMAGE="$(PLANTUML_IMAGE)" PLANTUML_JAR="$(PLANTUML_JAR)" \
		./docs/tools/plantuml.sh render $(PLANTUML_ARCHITECTURE_SOURCES)

plantuml-architecture-validate: ## Validate all C4-PlantUML architecture diagrams.
	@PLANTUML_VERSION="$(PLANTUML_VERSION)" PLANTUML_IMAGE="$(PLANTUML_IMAGE)" PLANTUML_JAR="$(PLANTUML_JAR)" \
		./docs/tools/plantuml.sh validate $(PLANTUML_ARCHITECTURE_SOURCES)

c4-l4-generate: ## Generate C4 Level 4 PlantUML and Markdown specs from Go domain code.
	@$(GO) run ./packages/go/contracts/cmd/c4gen -config docs/architecture/c4-l4.yaml

run-gateway: ## Run API Gateway from source.
	$(GO) -C services/api-gateway run ./cmd/gateway

run-identity: ## Run Identity from source.
	$(GO) -C services/identity run ./cmd/service

run-candidate: ## Run Candidate using the local Compose configuration.
	$(COMPOSE) up --build candidate

run-vacancy: ## Run Vacancy using the local Compose configuration.
	$(COMPOSE) up --build vacancy

run-hiring: ## Run Hiring using the local Compose configuration.
	$(COMPOSE) up --build hiring

run-company: ## Run Company using the local Compose configuration.
	$(COMPOSE) up --build company

run-notification: ## Run Notification using the local Compose configuration.
	$(COMPOSE) up --build notification

run-file: ## Run File with SeaweedFS and ClamAV using local Compose.
	$(COMPOSE) up --build file

run-web: ## Run Next.js Web Application & Server BFF on http://localhost:3000.
	@test -d web/node_modules || $(NPM) --prefix web install
	$(NPM) --prefix web run dev

web-install: ## Install frontend npm dependencies.
	$(NPM) --prefix web install

web-build: ## Build production Next.js standalone bundle.
	$(NPM) --prefix web run build

web-test: ## Run frontend Vitest unit tests.
	$(NPM) --prefix web run test

web-typecheck: ## Run TypeScript compiler checks for frontend.
	$(NPM) --prefix web run typecheck
run-communication: ## Run Communication using the local Compose configuration.
	$(COMPOSE) up --build communication

run-assessment: ## Run Assessment using the local Compose configuration.
	$(COMPOSE) up --build assessment

migrate-new: install-goose ## Create a Goose SQL migration; SERVICE and NAME are required.
	@case "$(SERVICE)" in \
		identity|vacancy|candidate|hiring|company|notification|file|communication|assessment) ;; \
		*) \
			printf '%s\n' 'SERVICE must be one of: $(MIGRATION_SERVICES)' >&2; \
			exit 2; \
			;; \
	esac
	@test -n "$(NAME)" || { \
		printf '%s\n' 'NAME is required, for example NAME=create_meetings' >&2; \
		exit 2; \
	}
	@mkdir -p services/$(SERVICE)/db/migrations
	$(GOOSE) \
		-dir services/$(SERVICE)/db/migrations \
		create $(NAME) sql

migrate-up: ## Apply migrations through the service Goose runner; SERVICE is required.
	$(call require_migration_service)
	$(call run_migration,up)
	
migrate-status: ## Show migration status through the service Goose runner; SERVICE is required.
	$(call require_migration_service)
	$(call run_migration,status)

migrate-version: ## Show the current migration version; SERVICE is required.
	$(call require_migration_service)
	$(call run_migration,version)

define run_migration
	@case "$(SERVICE)" in \
		hiring|candidate|vacancy|company|notification|file|communication|assessment) $(COMPOSE) run --rm --build $(SERVICE)-migrate $(1) ;; \
		*) $(GO) -C services/$(SERVICE) run ./cmd/migrate $(1) ;; \
	esac
endef

define require_migration_service
	@case "$(SERVICE)" in \
		identity|vacancy|candidate|hiring|company|notification|file|communication|assessment|meeting|document|organization) ;; \
		*) \
			printf '%s\n' 'SERVICE must be one of: $(MIGRATION_SERVICES)' >&2; \
			exit 2; \
			;; \
	esac
endef

proto-generate: proto-tools proto-vendor-check ## Generate Go protobuf and gRPC code using vendored dependencies.
	@if test -z "$$(find "$(PROTO_DIR)" -name '*.proto' -print -quit)"; then \
		printf '%s\n' 'No .proto files found under $(PROTO_DIR); generation skipped.'; \
	else \
		(cd "$(CONTRACTS_DIR)" && PATH="$(GO_TOOL_BIN):$$PATH" $(BUF) generate --template buf.gen.policy.yaml && PATH="$(GO_TOOL_BIN):$$PATH" $(BUF) generate); \
		if [ -f packages/go/contracts/cmd/openapi-normalize/main.go ]; then \
			GOWORK=off $(GO) -C packages/go/contracts run ./cmd/openapi-normalize \
				-file openapi/careeria.swagger.json; \
		fi; \
		GOWORK=off $(GO) -C packages/go/contracts mod tidy; \
	fi

proto-lint: proto-tools proto-vendor-check ## Lint protobuf files using vendored dependencies.
	@if test -z "$$(find "$(PROTO_DIR)" -name '*.proto' -print -quit)"; then \
		printf '%s\n' 'No .proto files found under $(PROTO_DIR); lint skipped.'; \
	else \
		(cd "$(CONTRACTS_DIR)" && $(BUF) lint); \
	fi

proto-format: proto-tools ## Format protobuf files with Buf.
	@if test -z "$$(find "$(PROTO_DIR)" -name '*.proto' -print -quit)"; then \
		printf '%s\n' 'No .proto files found under $(PROTO_DIR); formatting skipped.'; \
	else \
		(cd "$(CONTRACTS_DIR)" && $(BUF) format --write proto && $(BUF) format --write authentication-policy/proto); \
	fi

check-app: ## Exercise the real HTTP gateway with an isolated test account.
	@sh scripts/workspace/check.sh
	@sh scripts/workspace/runner-test.sh
	cd web && $(NPM) run test:gateway

mail: ## Read a verification code from local Mailpit with EMAIL=user@example.test.
	@docker run --rm -i --network careeria_default python:3.12-slim python - "$$EMAIL" <scripts/workspace/mail.py

seed: ## Populate the running local workspace with demo accounts and vacancies.
	@sh scripts/workspace/seed.sh
