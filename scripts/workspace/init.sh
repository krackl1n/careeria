#!/bin/sh
set -eu
umask 077
python3 scripts/local/environment.py
python3 - <<'PY'
from pathlib import Path
import secrets
p=Path(".env")
values=dict(line.split("=",1) for line in p.read_text().splitlines() if "=" in line)
for key in ("CAREERIA_RUNNER_TOKEN","RUNNER_DATABASE_PASSWORD"):
    if not values.get(key):
        values[key]=secrets.token_hex(32)
p.write_text("".join(f"{key}={value}\n" for key,value in values.items()))
PY
python3 scripts/local/fixtures.py
dir=.local/workspace
mkdir -p "$dir"
chmod 700 "$dir"
cd "$dir"
if [ ! -s session ]; then openssl rand -hex 32 >session; fi
if [ ! -s identity.pem ]; then openssl genpkey -algorithm ED25519 -out identity.pem; fi
chmod 444 session identity.pem
if [ ! -s offer.p12 ]; then
  openssl rand -hex 32 >signing
  openssl req -x509 -nodes -newkey rsa:3072 -days 365 -subj '/CN=Careeria Local Offer Service' \
    -addext 'keyUsage=critical,digitalSignature' -addext 'basicConstraints=critical,CA:FALSE' -keyout offer.key -out offer.crt
  openssl pkcs12 -export -in offer.crt -inkey offer.key -out offer.p12 -passout file:signing
  rm offer.key
fi
chmod 444 offer.crt offer.p12 signing
