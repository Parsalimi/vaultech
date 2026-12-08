#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

ROOT_DIR="$(pwd)"
CACHE_DIR="\${OFFLINE_CACHE_DIR:-$ROOT_DIR/.offline}"
if [[ ! -x "$CACHE_DIR/bin/migrate" ]]; then
	echo "missing cached migrate CLI: run ./scripts/cache-offline.sh while connected" >&2
	exit 1
fi
(
	cd "$ROOT_DIR/backend"
	GOMODCACHE="$CACHE_DIR/go-mod-cache" GOPROXY=off GOSUMDB=off go mod verify
	GOMODCACHE="$CACHE_DIR/go-mod-cache" GOPROXY=off GOSUMDB=off go test ./...
)
"$CACHE_DIR/bin/migrate" -help >/dev/null
docker image inspect "\${POSTGRES_IMAGE:-postgres:16.4-alpine}" >/dev/null
git bundle verify "$CACHE_DIR/vaultech.git.bundle"
echo "Offline verification passed."
