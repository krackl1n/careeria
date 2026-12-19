#!/bin/sh
set -eu

docker exec careeria-web-1 sh -ec '
  test ! -d node_modules/pg
  test ! -d tests
  if env | cut -d= -f1 | grep -Eq "^(PGHOST|PGPASSWORD|DATABASE_URL|POSTGRES_.*|S3_SECRET_KEY)$"; then
    echo "Unexpected database or storage credentials in web" >&2
    exit 1
  fi
'
docker exec -i careeria-postgres-1 sh -e <<'CHECK'
for db in identity candidate company vacancy hiring notification assessment communication file runner openfga postgres; do
  count=$(psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$db" -Atc "SELECT count(*) FROM pg_tables WHERE tablename IN ('web_state', 'deleted_objects')")
  if [ "$count" != 0 ]; then
    echo "Legacy BFF tables found in $db" >&2
    exit 1
  fi
done
CHECK
