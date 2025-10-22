#!/usr/bin/env bash
set -euo pipefail
if [ -z "${DATABASE_URL:-}" ]; then
  echo "DATABASE_URL not set; loading from config/app.env if present"
  if [ -f config/app.env ]; then
    set -a; source config/app.env; set +a
  fi
fi
psql "$DATABASE_URL" -f migrations/seed.sql
echo "Seeded DB"
