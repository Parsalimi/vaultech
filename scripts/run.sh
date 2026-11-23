#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

echo "Building Vaultech API..."
go build -o ./bin/api ./backend/cmd/api

echo "Starting Vaultech API..."
exec ./bin/api