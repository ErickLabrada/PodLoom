#!/bin/sh
# Runs db/seed.sql on a fresh database (mounted into docker-entrypoint-initdb.d).
set -eu

if [ -z "${SEED_USER_PASSWORD:-}" ]; then
    echo "seed.sh: SEED_USER_PASSWORD is not set; add it to .env" >&2
    exit 1
fi

psql -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
    -v seed_password="$SEED_USER_PASSWORD" \
    -f /seed/seed.sql
