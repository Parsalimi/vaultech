#!/usr/bin/env bash
set -euo pipefail

# Move to the repository root.
cd "$(dirname "$0")/.."

ROOT_DIR="$(pwd)"

# Create the binary directory if necessary.
mkdir -p "$ROOT_DIR/bin"

echo "Building Vaultech API..."

# Build from the directory containing go.mod.
(
    cd "$ROOT_DIR/backend"
    go build -o "$ROOT_DIR/bin/api" ./cmd/api
)

echo "Starting Vaultech API..."

exec "$ROOT_DIR/bin/api"
