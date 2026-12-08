# Database migrations

Schema changes are versioned SQL files under [`backend/migrations`](../backend/migrations). The project uses the `golang-migrate` CLI with its PostgreSQL build tag. Migrations are deliberately not run by the API during HTTP startup; run them as a deployment or development step before starting the API.

## Run locally

Start PostgreSQL first:

```bash
docker compose up -d postgres
```

Install the CLI, if it is not already available:

```bash
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.0
```

Run the migration against the development database:

```bash
export DATABASE_URL='postgres://vaultech:change-me@localhost:5432/vaultech?sslmode=disable'
./scripts/migrate.sh up
```

`scripts/migrate.sh` also downloads and runs the same CLI automatically when `migrate` is not on `PATH`.

## Disposable migration verification database

Use a separate database for migration tests. Never use a production database for the down/up checks:

```bash
createdb -h localhost -U vaultech vaultech_test
export DATABASE_URL='postgres://vaultech:change-me@localhost:5432/vaultech_test?sslmode=disable'

./scripts/migrate.sh up       # applies all pending migrations
./scripts/migrate.sh down     # rolls back the latest migration
./scripts/migrate.sh up       # applies it again
./scripts/migrate.sh up       # reports no change
```

The CLI records applied versions in its `schema_migrations` table. Inspect that table to verify migration history:

```bash
psql "$DATABASE_URL" -c 'SELECT version, dirty FROM schema_migrations;'
```

Remove the disposable database when finished:

```bash
dropdb -h localhost -U vaultech vaultech_test
```

The first migration creates the `universities` table and its supporting index. Every migration must have matching numbered `.up.sql` and `.down.sql` files.
