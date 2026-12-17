#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
mkdir -p .local
compose=(docker compose -f docker-compose.local.yaml)
override=.local/gateway-stream-test.compose.yaml
cat > "$override" <<'YAML'
services:
  notification:
    environment:
      NOTIFICATION_STREAM_MAX_CONNECTIONS: "2"
YAML
restore() {
  for service in identity candidate company vacancy hiring file communication assessment; do
    "${compose[@]}" unpause "$service" >/dev/null 2>&1 || true
  done
  "${compose[@]}" up -d --no-build identity notification >/dev/null
  rm -f "$override"
}
trap restore EXIT
"${compose[@]}" -f "$override" up -d --no-build notification >/dev/null
args=("$@")
if [[ ${#args[@]} -eq 0 ]]; then args=(--exceptions); fi
go run scripts/local/*.go "${args[@]}"
