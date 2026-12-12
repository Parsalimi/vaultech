# Offline development kit

The repository now contains a React + TypeScript + Vite frontend scaffold. The frontend package lock must be generated while connected before the offline cache can be prepared. The backend dependency lockfile is [backend/go.sum](../backend/go.sum); the migration CLI and PostgreSQL image are pinned by the cache script.

## Prepare while connected

    ./scripts/cache-offline.sh

If the frontend lockfile has not been generated yet, run this once while connected:

    cd frontend
    npm install
    cd ..

This caches:

- Go modules from [backend/go.mod](../backend/go.mod) and [backend/go.sum](../backend/go.sum)
- The PostgreSQL-enabled golang-migrate CLI (v4.19.0)
- PostgreSQL 16.4-alpine as a local Docker image archive
- A repository file manifest and Git bundle
- A version manifest under .offline/versions.txt

The .offline/ directory is intentionally ignored by Git because it contains generated caches and potentially large image archives.

## Verify without external access

    ./scripts/offline-verify.sh

The script sets GOPROXY=off and GOSUMDB=off, verifies the Go module cache, runs all backend tests, verifies the cached migration CLI, checks the local PostgreSQL image, and verifies the repository bundle.

Start PostgreSQL from the cached image if Compose has not already created it:

    docker load --input .offline/postgres-image.tar
    docker compose --env-file backend/.env up -d postgres

Run schema migrations separately with [scripts/migrate.sh](../scripts/migrate.sh). API startup never runs migrations.
