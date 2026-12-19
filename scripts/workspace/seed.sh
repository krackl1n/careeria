#!/bin/sh
set -eu
umask 077
dir="$PWD/.local/workspace/demo"
mkdir -p "$dir"
if [ ! -s "$dir/users.json" ]; then python3 scripts/workspace/accounts.py; fi
case "$(docker info --format '{{.Architecture}}')" in
  aarch64|arm64) export GOARCH=arm64 ;;
  x86_64|amd64) export GOARCH=amd64 ;;
  *) exit 1 ;;
esac
GOOS=linux CGO_ENABLED=0 go build -o "$dir/seed" scripts/local/*.go
grep -E '^(OPENFGA_STORE_ID|OPENFGA_AUTHORIZATION_MODEL_ID|SERVICE_IDENTITIES)=' .env >"$dir/seed.env"
docker run --rm --network careeria_default --env-file "$dir/seed.env" \
 -v "$PWD/web/public/job-template.html:/demo/job-template.html:ro" -v "$dir/seed:/seed:ro" -v "$dir/users.json:/demo/users.json:ro" \
 -v "$PWD/deploy/openfga:/deploy/openfga:ro" -w / --entrypoint /seed careeria-company:local --seed-demo
