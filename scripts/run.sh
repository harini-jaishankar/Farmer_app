#!/usr/bin/env bash
set -euo pipefail
echo "Starting farmer-platform..."
if [ -f config/app.env ]; then
  set -a
  source config/app.env
  set +a
fi
go run main.go
