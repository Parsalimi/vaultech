#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

ROOT_DIR="$(pwd)"
CACHE_DIR="${OFFLINE_CACHE_DIR:-$ROOT_DIR/.offline}"
MIGRATE_VERSION="${MIGRATE_VERSION:-v4.19.0}"
POSTGRES_IMAGE="${POSTGRES_IMAGE:-postgres:16.4-alpine}"

mkdir -p "$CACHE_DIR/bin" "$CACHE_DIR/go-mod-cache" "$CACHE_DIR/npm-cache"
(
	cd "$ROOT_DIR/backend"
	GOMODCACHE="$CACHE_DIR/go-mod-cache" go mod download
	GOBIN="$CACHE_DIR/bin" GOMODCACHE="$CACHE_DIR/go-mod-cache" \
		go install -tags postgres "github.com/golang-migrate/migrate/v4/cmd/migrate@$MIGRATE_VERSION"
)

if [[ -f "$ROOT_DIR/frontend/package-lock.json" ]]; then
	(
		cd "$ROOT_DIR/frontend"
		npm ci --cache "$CACHE_DIR/npm-cache" --prefer-offline
	)
elif [[ -f "$ROOT_DIR/frontend/package.json" ]]; then
	echo "frontend/package-lock.json is missing; run npm install in frontend while connected first" >&2
	exit 1
else
	echo "No frontend package found; frontend cache step skipped."
fi

docker pull "$POSTGRES_IMAGE"
docker save --output "$CACHE_DIR/postgres-image.tar" "$POSTGRES_IMAGE"

{
	echo "go: $(go version)"
	echo "go toolchain: $(go env GOTOOLCHAIN)"
	echo "migrate: $("$CACHE_DIR/bin/migrate" -version)"
	echo "postgres image: $POSTGRES_IMAGE"
	echo "postgres image id: $(docker image inspect --format '{{.Id}}' "$POSTGRES_IMAGE")"
	echo "repository commit: $(git rev-parse HEAD)"
} > "$CACHE_DIR/versions.txt"

git ls-files > "$CACHE_DIR/repository-files.txt"
git bundle create "$CACHE_DIR/vaultech.git.bundle" --all
echo "Offline cache prepared in $CACHE_DIR"
