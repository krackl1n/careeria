#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
status=0
./scripts/local/check-gateway.sh --scenarios || status=$?
./scripts/local/check-file-cleanup.sh || status=1
exit "$status"
