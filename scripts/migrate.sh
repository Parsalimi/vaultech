#!/usr/bin/env bash
set -euo pipefail

# Run database migrations independently from the API process.
cd "$(dirname "$0")/.."

ROOT_DIR="$(pwd)"
MIGRATIONS_DIR="${MIGRATIONS_DIR:-$ROOT_DIR/backend/migrations}"
MIGRATE_ACTION="${1:-up}"
shift || true

if [[ -z "${DATABASE_URL:-}" ]]; then
    echo "DATABASE_URL is required" >&2
    exit 1
fi

MIGRATE_ARGS=(
    -path "${MIGRATIONS_DIR}"
    -database "${DATABASE_URL}"
    "${MIGRATE_ACTION}"
    "$@"
)

if command -v migrate >/dev/null 2>&1; then
    exec migrate "${MIGRATE_ARGS[@]}"
fi

echo "migrate CLI not found; running golang-migrate with the PostgreSQL build tag" >&2
(
    cd "$ROOT_DIR/backend"
    exec go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.0 "${MIGRATE_ARGS[@]}"
)
