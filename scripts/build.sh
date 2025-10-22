#!/usr/bin/env bash
set -euo pipefail
echo "Building farmer-platform..."
go build -o farmer-api main.go
echo "Built ./farmer-api"
