#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
docker buildx version >/dev/null
python3 scripts/local/environment.py
python3 scripts/local/fixtures.py
compose=(docker compose -f docker-compose.local.yaml)
"${compose[@]}" up -d postgres redis kafka openfga minio clamav
python3 scripts/local/openfga.py
DOCKER_BUILDKIT=1 COMPOSE_PARALLEL_LIMIT=2 "${compose[@]}" build \
  identity identity-migrate api-gateway \
  hiring hiring-migrate candidate candidate-migrate vacancy vacancy-migrate \
  company company-migrate notification notification-migrate \
  file file-migrate communication communication-migrate assessment assessment-migrate
"${compose[@]}" stop api-gateway assessment communication hiring candidate vacancy company notification
"${compose[@]}" up -d --no-build
python3 scripts/local/fixtures.py --seed
go run scripts/local/*.go | tee .local/smoke-last.log
"${compose[@]}" ps
