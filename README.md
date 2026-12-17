# VAULTECH

**A university course management and professor review platform.**

VAULTECH is a software project designed to help university students make informed academic decisions through access to course information, professor reviews, and academic planning tools.

The project emphasizes software engineering principles, maintainability, scalable backend architecture, and real-world usability.

## Project Overview

VAULTECH aims to provide a centralized platform where students can:

- Explore university courses and academic information.
- Discover professors and read student reviews.
- Share structured feedback about professors.
- Access tools that simplify academic planning and course management.

## Development Status

> **Status: Early Development**

The current implementation target is the intentionally reduced [MVP v0.1 scope](docs/MVP_SCOPE.md): authentication, academic-term context, and basic course/offering management. Calendar, course content, professor features, reviews, and other broader product capabilities are not part of this release.

VAULTECH is currently in its initial development phase.

The project follows an incremental development approach, beginning with a solid architectural foundation and essential functionality before introducing more advanced features.

Development progress, architectural decisions, and improvements will be documented as the project evolves.

## API Configuration

The API loads `.env` from the repository root when started with `scripts/run.sh`. Existing process environment variables take precedence, so production deployments can provide configuration through their environment without changing `.env`.

`DATABASE_URL` is required. `ADDR` defaults to `localhost` and `PORT` defaults to `8000`; `PORT` must be between 1 and 65535. Copy `.env.example` for local development. Production should set `DATABASE_URL`, `ADDR`, and `PORT` in the process environment and keep secrets out of tracked files.

Database migrations are run separately from API startup with `./scripts/migrate.sh`; see [Database migrations](docs/DATABASE.md) for the `golang-migrate` setup and disposable test-database workflow.

The authentication bootstrap command is intentionally separate from HTTP startup. After migrations, provide `DATABASE_URL`, `ADMIN_USERNAME`, `ADMIN_EMAIL`, and `ADMIN_PASSWORD` and run `go run ./cmd/bootstrap-admin` from `backend` once. Configure `SMTP_HOST`, `SMTP_FROM`, `SMTP_USERNAME`, `SMTP_PASSWORD`, and `PUBLIC_APP_URL` before enabling activation/reset delivery.

The frontend scaffold is under `frontend/`; run `npm install` and `npm run build` while connected. See [Offline development](docs/OFFLINE_DEVELOPMENT.md) before preparing a disconnected environment.

## Development Commitment

VAULTECH is developed publicly to document its engineering evolution and demonstrate the design and implementation of a real-world software product.

The repository provides visibility into architectural decisions, technical challenges, and development progress.

Although the source code is publicly accessible, VAULTECH is proprietary software and is not distributed under an open-source license.

## Contributing

VAULTECH is currently developed and maintained by its core development team.

While external code contributions are not being accepted during early development, bug reports, feedback, and feature suggestions are welcome through GitHub Issues.

The contribution policy may be revisited as the project matures.

## License

**Copyright © 2026 Parsa Salimi and Emaan Ahmad khaniha. All rights reserved.**

VAULTECH is proprietary software. The source code is publicly accessible for viewing and evaluation, but no general permission is granted to use, modify, redistribute, or commercially exploit it.

See [LICENSE.md](LICENSE.md) for further information.

Earlier versions released under the MIT License remain subject to their original licensing terms.
