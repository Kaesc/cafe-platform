# Cafe Platform

A full-stack café management platform designed around a mobile-first digital menu and QR-based table ordering. Customers will be able to browse a menu, place orders from their table, and track order progress without creating an account. Staff will manage menus, table visits, orders, kitchen operations, and checkout from dedicated interfaces.

**Project status:** Early development — the monorepo, frontend, backend, PostgreSQL, Redis, and local infrastructure have been initialized. Business features and production deployment are not yet implemented.

## Architecture

The project follows a monorepo strategy with independently deployable Next.js and Go applications. The backend is designed as a feature-based modular monolith, providing clear domain boundaries without introducing unnecessary microservice complexity.

```mermaid
flowchart TD
    Browser[Customer and staff browsers] --> Web[Next.js web application]
    Web --> API[Go Fiber REST API]
    API --> DB[(PostgreSQL)]
    API --> Cache[(Redis)]
    API -. planned .-> Media[Object storage]
```

PostgreSQL is the source of truth for persistent data. Redis is intended for caching and rate limiting, not as the primary store for orders or payments. In local development, Docker Compose runs the database and cache while both applications run directly on the host.

## Technology stack

| Layer | Technology | Status |
| --- | --- | --- |
| Frontend | Next.js, React, TypeScript, Tailwind CSS | Initialized |
| Backend | Go, Fiber v3 | Initialized |
| Database | PostgreSQL 17 | Initialized |
| Database access | pgx / pgxpool | Initialized |
| Cache | Redis 8, go-redis | Initialized |
| Configuration | godotenv, environment variables | Initialized |
| Schema management | Goose | Planned |
| Type-safe SQL | sqlc | Planned |
| API contract | REST, OpenAPI | REST foundation initialized; OpenAPI planned |
| Media storage | S3-compatible object storage (Cloudflare R2) | Planned |
| Local infrastructure | Docker Compose | Initialized |
| Deployment | Docker, Nginx, GitHub Actions, GHCR, Linux VPS | Planned |
| Observability | Prometheus, Grafana, Loki, Alloy | Planned |
| Future orchestration | Kubernetes | Optional, as scaling needs justify |

## Repository structure

```text
cafe-platform/
├── apps/
│   ├── web/                      # Next.js frontend
│   │   ├── src/app/
│   │   ├── public/
│   │   └── package.json
│   └── api/                      # Go Fiber backend
│       ├── cmd/api/               # Application entry point
│       ├── internal/
│       │   ├── config/            # Application configuration
│       │   ├── modules/           # Business modules (planned)
│       │   └── platform/          # Database and Redis connections
│       ├── db/
│       │   ├── migrations/        # Goose migrations (planned)
│       │   ├── queries/           # SQL queries (planned)
│       │   └── generated/         # sqlc-generated code (planned)
│       └── go.mod
├── docs/                         # Project documentation
├── infra/                        # Future infrastructure configuration
├── scripts/                      # Development and deployment scripts
├── .env.example                   # Compose environment template
├── .gitignore
└── compose.yml                    # Local PostgreSQL and Redis services
```

## Getting started

### Prerequisites

- Node.js (supported LTS version compatible with the installed Next.js release)
- pnpm
- Go (use the version required by `apps/api/go.mod`)
- Docker Engine and Docker Compose
- Git

### 1. Clone the repository

```bash
git clone https://github.com/Kaesc/cafe-platform.git
cd cafe-platform
```

### 2. Configure the environment

```bash
cp .env.example .env
cp apps/api/.env.example apps/api/.env
```

Edit the root `.env` with your local PostgreSQL database name, username, and password. Update `apps/api/.env` so the database connection URL uses the same credentials and database name. For example, a local development configuration may look like:

```dotenv
APP_ENV=development
HTTP_ADDR=127.0.0.1:8080
DATABASE_URL=postgres://cafe_user:CHANGE_ME@localhost:5433/cafe_db?sslmode=disable
REDIS_URL=redis://localhost:6381/0
```

Replace the example password with the actual local password. Percent-encode reserved characters in connection URLs (for example, `@` becomes `%40`). The underlying PostgreSQL password must remain unchanged.

Do not commit real credentials or `.env` files. The `sslmode=disable` setting and unauthenticated Redis are intended only for this loopback-bound local development setup.

### 3. Start PostgreSQL and Redis

From the repository root:

```bash
docker compose config --quiet
docker compose up -d --wait
docker compose ps
```

PostgreSQL data is stored in a named Docker volume. The database and Redis are bound to the localhost interface rather than exposed publicly.

### 4. Start the backend

In a separate terminal, from the repository root:

```bash
cd apps/api
go mod download
go run ./cmd/api
```

### 5. Start the frontend

In another terminal, from the repository root:

```bash
cd apps/web
pnpm install --frozen-lockfile
pnpm dev
```

### Development endpoints

| Service | Address |
| --- | --- |
| Next.js web | <http://localhost:3000> |
| Go API | <http://localhost:8080> |
| PostgreSQL | `127.0.0.1:5433` |
| Redis | `127.0.0.1:6381` |

### Verify the API

```bash
curl http://localhost:8080/api/v1/health
curl http://localhost:8080/health/live
curl http://localhost:8080/health/ready
```

The liveness endpoint confirms that the server process is running. The readiness endpoint checks PostgreSQL connectivity and reports Redis availability. A Redis connection failure may result in degraded readiness while PostgreSQL remains available.

### Stop local infrastructure

```bash
docker compose down
```

Do not add `-v` unless you intend to delete the PostgreSQL data volume.

## Planned QR ordering workflow

1. Staff opens a table visit and generates a temporary visit PIN.
2. A customer scans the QR code at their table and browses the menu.
3. The customer joins the active visit using the PIN and receives a guest session.
4. The customer selects products, variants, quantities, and optional notes, then submits an order.
5. Staff reviews the pending order. Accepted orders become visible to the kitchen.
6. Kitchen staff update preparation status, and waitstaff mark orders as served.
7. The cashier settles the shared table bill and closes the visit. Previous guest sessions can no longer order from the table.

The initial implementation is intended to support one café branch while maintaining branch-scoped records for future expansion. Orders will use server-validated prices, immutable price snapshots, transactional writes, and idempotency keys. Automated payment gateways, split bills, inventory, and advanced POS features are deferred until the core flow is stable.

## Development roadmap

- [x] Initialize monorepo and independent frontend/backend applications
- [x] Configure PostgreSQL and Redis with Docker Compose
- [x] Configure backend connections and health endpoints
- [ ] Configure Goose migrations and sqlc code generation
- [ ] Implement branch data model and staff authentication
- [ ] Implement dynamic categories, products, variants, and menu management
- [ ] Implement table QR codes, table visits, and guest sessions
- [ ] Implement cart, order submission, and customer order tracking
- [ ] Implement cashier dashboard and kitchen display
- [ ] Implement checkout, payment recording, and basic reporting
- [ ] Add media storage, Redis caching, and security controls
- [ ] Add automated tests and CI/CD workflows
- [ ] Deploy to staging and production
- [ ] Add observability, backups, and recovery procedures
- [ ] Evaluate Kubernetes when required by operational needs

## Development conventions

- Keep frontend, backend, infrastructure, and documentation changes scoped to their respective directories.
- Use small feature-based commits with Conventional Commit messages (e.g. `chore: configure database tooling`, `feat(order): implement order submission`).
- Manage schema changes through migrations rather than manually modifying the database once migration tooling is configured.
- Keep generated database code synchronized with its SQL sources once sqlc is configured.
- Never store secrets or production credentials in source control.

Business requirements, the system design, and the ERD are maintained as project design references and can be placed in `docs/` as the project develops.
