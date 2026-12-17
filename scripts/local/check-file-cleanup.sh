#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
compose=(docker compose -f docker-compose.local.yaml)
override=.local/scenario-file-cleanup.compose.yaml
cat > "$override" <<'YAML'
services:
  file:
    environment:
      FILE_UPLOAD_SESSION_TTL: "30s"
      FILE_UPLOAD_UPLOAD_URL_TTL: "10s"
      FILE_RETENTION_WRITE_GRACE: "30s"
      FILE_BINDING_DOWNLOAD_URL_TTL: "10s"
      FILE_WORKER_POLL_INTERVAL: "1s"
YAML
restore() {
  "${compose[@]}" up -d --no-build file >/dev/null
  rm -f "$override"
}
trap restore EXIT
"${compose[@]}" -f "$override" up -d --no-build file >/dev/null
go run scripts/local/*.go --scenario-cleanup
