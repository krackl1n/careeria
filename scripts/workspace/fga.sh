#!/bin/sh
set -eu
umask 077
dir="$PWD/.local/workspace/fga"
mkdir -p "$dir"
grep -E '^(OPENFGA_STORE_ID|OPENFGA_AUTHORIZATION_MODEL_ID|COMPANY_INVITATION_EXPIRY_ACTOR)=' .env >"$dir/.env"
docker run --rm --network careeria_default -e ALLOW_COMPANY_REGISTRATION=true -e OPENFGA_BOOTSTRAP_URL=http://openfga:8080 \
  -v "$dir:/work" -v "$PWD/scripts/local:/work/scripts/local:ro" -v "$PWD/deploy/openfga:/work/deploy/openfga:ro" \
  python:3.12-slim python /work/scripts/local/openfga.py
python3 - <<'PY'
from pathlib import Path
p=Path('.env')
values=dict(line.split('=',1) for line in Path('.local/workspace/fga/.env').read_text().splitlines())
p.write_text(''.join(f"{line.split('=',1)[0]}={values[line.split('=',1)[0]]}\n" if line.split('=',1)[0] in values else line for line in p.read_text().splitlines(True)))
PY
