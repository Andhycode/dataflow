# DataFlow

DataFlow is a native Linux data-management application built around a
1.5-million-record benchmark dataset. It combines a dark-only React dashboard,
cursor-paginated record browsing with search/filter/sort, JWT authentication,
and role-based user management on top of a Go API and PostgreSQL.

The project is implemented through Stage 15.1. Frontend production builds can
already be served by the Go backend as a single same-origin process through the
one-command `./run.sh` runner; a complete systemd deployment setup is still
pending. Everything runs natively without Docker.

## Main Features

- JWT authentication (HS256) with bcrypt password hashing and tokens kept in
  `sessionStorage`.
- Role-based access control with `admin`, `operator`, and `viewer` roles.
  Roles are read from the database on every authenticated request.
- Admin-only user management: cursor-paginated user list and role updates,
  with protection against demoting the last admin.
- Dashboard overview: summary counts, 8-category distribution, 3-status
  distribution, and 5 live recent records.
- Records API and UI using keyset/cursor pagination without `OFFSET` or a full
  `COUNT(*)` per request.
- Search by exact record code or case-insensitive name substring, category and
  status filters, and sorting by `created_at` or `amount`.
- Dark-only responsive UI with card layouts on small screens and tables on
  larger screens.
- Reproducible 1.5-million-record generator and k6 load-test scripts.
- Direct Page Navigation (Tahap 1–3): dense page anchor tables, a standalone
  CLI builder for the unfiltered default sort, `GET /api/v1/records?page=N` for
  `limit=20`, `sort=created_at`, `order=desc` without filters, and a direct
  page number input on Records (Enter submits, Escape resets, no Go button)
  enabled only for that scope; other contexts keep cursor pagination. See
  [`docs/page-anchors.md`](docs/page-anchors.md).

## Architecture

```mermaid
flowchart LR
    Browser["Browser / SPA<br/>React + TypeScript + Vite + Tailwind"]
    API["Go + Gin API<br/>JWT auth, RBAC, validation, pgxpool"]
    DB[("PostgreSQL 16")]
    CLI["Go CLI<br/>migrate, seed, anchor-builder"]
    K6["k6 load tests"]

    Browser -->|"/api/v1, /healthz"| API
    API -->|"parameterized SQL"| DB
    CLI -->|"SQL migrations and COPY batches"| DB
    K6 -->|"HTTP"| API
```

- **Development:** the Vite dev server runs the frontend and proxies `/api`
  and `/healthz` to the Go API. The Go backend does not serve static files.
- **Production:** `npm run build` produces `frontend/dist`; the Go backend with
  `APP_ENV=production` serves the SPA and API from the same origin, so CORS is
  not needed.
- **Database:** one shared read-only `records` table, one `users` table, and
  page-anchor metadata tables for Direct Page Navigation. There is no
  `datasets` table and there are no foreign keys to `records` in the MVP
  design.

## Tech Stack

| Part | Technology |
|---|---|
| Frontend | React, TypeScript, Vite, Tailwind CSS v4, TanStack Query, Axios |
| Backend | Go 1.22, Gin, pgx/pgxpool |
| Database | PostgreSQL 16 with `pg_trgm` |
| Auth | JWT HS256, bcrypt |
| Testing | Go `testing`, Node test runner, k6 |
| Runtime | Native Linux, no Docker |

## Prerequisites

The repository was developed and tested with:

- Linux Mint 22.3 (kernel 6.8), 2-core CPU, about 3.2 GiB RAM
- PostgreSQL 16 with `postgresql-contrib` available; migration `001_init.sql`
  creates the `pg_trgm` extension
- Go 1.22.2
- Node.js v24.21.0 and npm 12.2.1
- k6 v2.4.0 (optional; only for load tests)

These are the versions used during development and benchmarking, not
independently verified minimum versions.

## Quick Start (Native Linux)

### 1. Start PostgreSQL and create databases

```bash
sudo systemctl start postgresql
sudo systemctl status postgresql --no-pager
```

Create a database role and databases. Replace the example password with your
own; never commit real credentials. The examples below use `change-me`; if you
choose a different password, replace it consistently in `DATABASE_URL`,
`SEED_DATABASE_URL`, and `TEST_DATABASE_URL`.

```bash
sudo -u postgres psql <<'SQL'
CREATE ROLE dataflow WITH LOGIN PASSWORD 'change-me';
CREATE DATABASE dataflow OWNER dataflow;
CREATE DATABASE dataflow_test OWNER dataflow;
SQL
```

`dataflow_test` is used only by integration tests. If you already have a
PostgreSQL role and database, use those credentials instead. The migration
creates the `pg_trgm` extension; if the database owner is not allowed to create
extensions, run `CREATE EXTENSION IF NOT EXISTS pg_trgm;` as a PostgreSQL
superuser once in the target database.

### 2. Configure the backend

Both `cmd/api` and `cmd/migrate` load an `.env` file from the current working
directory; because the commands below run from `backend/`, they load
`backend/.env`. Environment variables already set in the shell take precedence.

```bash
cd backend
cp .env.example .env
chmod 600 .env
```

Edit `backend/.env` and set at least:

- `DATABASE_URL` to your PostgreSQL connection string.
- `JWT_SECRET` to a random secret of at least 32 bytes, for example the output
  of `openssl rand -hex 32`.

`cmd/migrate` validates the same configuration as the API, so a valid
`JWT_SECRET` must be present before running migrations.

### 3. Apply migrations

From `backend/` (the working directory left by step 2):

```bash
go run ./cmd/migrate
```

The migration runner applies SQL files in order and records each one in
`schema_migrations`, so running it again is safe:

1. `001_init.sql` — `pg_trgm` extension, `users`, `records`, constraints, and
   user email unique index.
2. `002_records_indexes.sql` — record code unique index, composite indexes,
   and GIN trigram index on `name`.
3. `003_records_category_status_amount_index.sql` — composite index for
   `category` + `status` + `amount` sorting.
4. `004_users_rbac.sql` — `users.role` with default `viewer` and a CHECK
   constraint for `admin`/`operator`/`viewer`.
5. `005_page_anchors.sql` — dense page anchor tables for Direct Page
   Navigation (`page_anchor_generations`, `page_anchors`).

### 4. Seed the record dataset

`cmd/seed` uses `SEED_DATABASE_URL` explicitly. It does not read `.env` and
has no fallback to `DATABASE_URL`. If you changed the example password in step
1, replace `change-me` in the URL below with that same password.

Still in `backend/`:

```bash
SEED_DATABASE_URL='postgres://dataflow:change-me@127.0.0.1:5432/dataflow?sslmode=disable' \
  go run ./cmd/seed
```

The default is 1,500,000 deterministic records inserted in batches of 5,000
using `pgx.CopyFrom`, with each batch committed separately. The command checks
that the expected `records` schema exists and verifies the final row count. It
does not create indexes or run `VACUUM`; run migrations first.

Seed flags:

| Flag | Default | Behavior |
|---|---:|---|
| `--records` | `1500000` | Number of records to generate; must be greater than 0 |
| `--batch-size` | `5000` | Rows per `CopyFrom` batch; allowed range 1–50000 |
| `--truncate` | `false` | Clear `records` with `TRUNCATE ... RESTART IDENTITY` before seeding; only for disposable databases |
| `--confirm-truncate` | `false` | Required together with `--truncate` |

If `records` already contains data and `--truncate` is not supplied, the seed
command fails instead of adding duplicate rows. Do not re-seed or truncate a
shared benchmark database.

### 5. Build dense page anchors (Tahap 1–2)

After migrations and seeding, build anchors with the separate CLI. It reads
`ANCHOR_DATABASE_URL` explicitly (no `.env` loading and no fallback to
`DATABASE_URL`), writes only anchor tables, scans with keyset (no `OFFSET`),
and publishes a new generation only after the whole build succeeds:

```bash
ANCHOR_DATABASE_URL='postgres://dataflow:change-me@127.0.0.1:5432/dataflow_benchmark?sslmode=disable' \
  go run ./cmd/anchor-builder --database benchmark --limit 20 --sort created_at --order desc
```

`--database benchmark` requires the connection to point at
`dataflow_benchmark`; `--database test` requires `dataflow_test`. This step is
optional for normal cursor-based API/frontend usage, but `page>=2` requests on
`GET /api/v1/records` require an active generation for the unfiltered default
sort. Migration, rebuild, active-generation query, scope limits, API behavior,
and measured results are documented in [`docs/page-anchors.md`](docs/page-anchors.md).

### 6. Run the backend (development)

Still in `backend/`:

```bash
go run ./cmd/api
```

The API listens on `HTTP_ADDR` (default `:8080`). Check health with:

```bash
curl http://127.0.0.1:8080/healthz
```

At startup the API also starts a background dashboard cache prewarm with a
20-second timeout. It does not block startup, and shutdown waits for the
prewarm goroutine to finish before closing the database pool.

### 7. Run the frontend (development)

In a separate terminal, from the repository root (if reusing the terminal from
step 5, run `cd ..` first):

```bash
cd frontend
npm ci
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/api` and `/healthz` to
`DEV_PROXY_TARGET` (default `http://127.0.0.1:8080`).

### 8. Production build and one-command runner

Prepare `backend/.env` (step 2), apply migrations (step 3), and install frontend
dependencies once (`cd frontend && npm ci`). Then, from the repository root, run
one of the two modes:

```bash
./run.sh           # lokal saja: http://127.0.0.1:8080/
./run.sh --share   # lokal + Cloudflare Quick Tunnel
```

`run.sh` validates that `node`, `npm`, and `go` are available and that
`frontend/node_modules` and the backend configuration exist. It then builds the
frontend (`npm run build`, including TypeScript typecheck), builds the Go API to
`backend/bin/api`, and starts it with `APP_ENV=production` from the `backend/`
directory so the static path `../frontend/dist` resolves correctly. The local
URL `http://127.0.0.1:8080/` is always printed as plain text and as a clickable
OSC 8 terminal hyperlink (terminal support varies; plain text remains as the
fallback). Pressing Ctrl+C stops the API with its graceful shutdown.

`--share` additionally requires `cloudflared` in `PATH`; if it is missing,
`run.sh` exits before building and prints native Linux installation
instructions. In share mode the script:

- starts the backend as a child process and waits until `127.0.0.1:8080` is
  ready before starting `cloudflared tunnel --url http://127.0.0.1:8080`;
- captures cloudflared output in a temporary log file, detects the
  `https://<acak>.trycloudflare.com` URL automatically, displays it as a
  clickable OSC 8 hyperlink plus plain-text fallback, and deletes the log file
  on exit;
- keeps the local application running with an error message if the tunnel
  fails or stops;
- never starts the tunnel if the backend fails to start;
- stops both the backend and tunnel cleanly on Ctrl+C.

**Security note:** a Cloudflare Quick Tunnel is public to anyone who has its
URL. The random URL is not authentication: keep the application's login enabled
and use only demo accounts without sensitive data. The runner does not expose
PostgreSQL or print `JWT_SECRET`/environment variables.

The manual equivalent is:

```bash
cd frontend
npm ci
npm run build

cd ../backend
go build -o bin/api ./cmd/api
APP_ENV=production ./bin/api
```

`APP_ENV=production` enables serving `frontend/dist` and rejects the example
placeholder `JWT_SECRET` from `.env.example`. The backend expects both
`frontend/dist/index.html` and `frontend/dist/assets` to exist. If either is
missing, it logs a `DATAFLOW ERROR`, disables static serving, and returns JSON
404 responses for SPA/assets while the API keeps running.

Open `http://127.0.0.1:8080/` (or the `HTTP_ADDR` configured in
`backend/.env`).

## First Admin Bootstrap

There are no default accounts or passwords. Public registration always creates
a `viewer` account, even if the email matches `BOOTSTRAP_ADMIN_EMAIL`.

1. Keep `BOOTSTRAP_ADMIN_EMAIL` empty and start the API.
2. Register an account through `/register` or `POST /api/v1/auth/register`.
3. Put that **already registered** email into `BOOTSTRAP_ADMIN_EMAIL` in
   `backend/.env` and restart the API.
4. If no admin exists yet, startup promotes that account to `admin`. If the
   email is not registered, startup does nothing and does not create an
   account.
5. Verify the `Admin` role in the UI, then clear `BOOTSTRAP_ADMIN_EMAIL` and
   restart the API again.

Once an admin exists, the bootstrap step does not change any role.

## Roles and Routes

| Role | Dashboard (`/app`) | Records (`/records`) | User management (`/users`) |
|---|---|---|---|
| `admin` | Allowed | Allowed | Allowed: list users and change roles |
| `operator` | Allowed | Allowed | Denied (`403 FORBIDDEN`) |
| `viewer` | Allowed | Allowed | Denied (`403 FORBIDDEN`) |

| Route | Access | Description |
|---|---|---|
| `/` | Public | Redirects to `/app` when authenticated, otherwise `/login` |
| `/login`, `/register` | Public only | Login and registration; authenticated users are redirected to `/app` |
| `/app` | Any authenticated role | Dashboard overview |
| `/records` | Any authenticated role | Records browser with cursor pagination, search, filters, and sorting |
| `/users` | `admin` only | User list and role management; non-admins are redirected to `/app` |
| `/foundation` | Any authenticated role | Component/style reference page, not linked from main navigation |

Records are read-only: there is no create, update, delete, or import API. The
`operator` and `viewer` roles currently have the same read access to records;
only the admin role has additional user-management access.

## Environment Variables

`.env` files are gitignored except for `.env.example`. Never commit real
secrets, database URLs, or tokens.

### Backend (`backend/.env`)

| Variable | Default | Notes |
|---|---|---|
| `APP_ENV` | `development` | Set to `production` to serve `frontend/dist` and enforce production config checks |
| `HTTP_ADDR` | `:8080` | HTTP listen address |
| `DATABASE_URL` | required | PostgreSQL connection string used by API and migrations |
| `DB_MAX_CONNS` | `5` | Allowed range 1–5 |
| `DB_MIN_CONNS` | `1` | Allowed range 0–`DB_MAX_CONNS` |
| `SHUTDOWN_TIMEOUT` | `10s` | Positive Go duration for graceful shutdown |
| `JWT_SECRET` | required | At least 32 bytes; the `.env.example` placeholder is rejected in production |
| `JWT_TTL` | `1h` | Positive Go duration for token lifetime |
| `BOOTSTRAP_ADMIN_EMAIL` | empty | Optional already-registered account to promote when no admin exists; clear after verification |

### Seed command (`SEED_DATABASE_URL`)

| Variable | Default | Notes |
|---|---|---|
| `SEED_DATABASE_URL` | required | Explicit PostgreSQL connection string for `cmd/seed`; no fallback to `DATABASE_URL`, and not loaded from `backend/.env` |

### Anchor builder (`ANCHOR_DATABASE_URL`)

| Variable | Default | Notes |
|---|---|---|
| `ANCHOR_DATABASE_URL` | required | Explicit PostgreSQL connection string for `cmd/anchor-builder`; no fallback to `DATABASE_URL`, and not loaded from `backend/.env` |

The CLI's required `--database benchmark|test` flag must match
`current_database()` (`dataflow_benchmark` or `dataflow_test`). Other targets,
including `dataflow_dev`, are rejected before a generation is created.

### Integration tests (`TEST_DATABASE_URL`)

| Variable | Default | Notes |
|---|---|---|
| `TEST_DATABASE_URL` | unset | When unset, integration tests are skipped. When set, the target database name must be exactly `dataflow_test`; otherwise the test fails before modifying data. |

Integration tests apply migrations and insert/delete their own test rows in
the `dataflow_test` database. Never point `TEST_DATABASE_URL` at a development
or benchmark database.

### Frontend (`frontend/.env`)

| Variable | Default | Notes |
|---|---|---|
| `VITE_API_BASE_URL` | empty | Optional backend origin (scheme + host + port, not `/api/v1`); empty means same-origin. Public build-time value; never place secrets in `VITE_*`. |
| `DEV_PROXY_TARGET` | `http://127.0.0.1:8080` | Vite dev-server proxy target for `/api` and `/healthz`; server-side only |

## API Overview

Base path is `/api/v1`. Successful responses use `{ "data": ... }`; record
lists add `page: { limit, has_more_forward, has_more_reverse, next_cursor, prev_cursor }`,
and user lists add `page: { limit, has_more, next_cursor }`. Errors use:

```json
{ "error": { "code": "VALIDATION_ERROR", "message": "limit harus 1-100" } }
```

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/healthz` | None | Process and database ping |
| `POST` | `/api/v1/auth/register` | None | Register a `viewer` account |
| `POST` | `/api/v1/auth/login` | None | Login and receive a JWT |
| `GET` | `/api/v1/auth/me` | Bearer, any role | Current user profile and role |
| `GET` | `/api/v1/records` | Bearer, any role | Paginated, searchable, filterable, sortable records |
| `GET` | `/api/v1/records/count` | Bearer, any role | Filtered record count (cached 5 minutes per filter context) |
| `GET` | `/api/v1/dashboard` | Bearer, any role | Summary stats, distributions, and 5 recent records |
| `GET` | `/api/v1/users` | Bearer, admin | Cursor-paginated user list |
| `PATCH` | `/api/v1/users/:id/role` | Bearer, admin | Change a user's role |

### Records query parameters

| Parameter | Default | Validation / behavior |
|---|---|---|
| `limit` | `20` | Integer 1–100; must be `20` when `page` is used |
| `cursor` | none | Opaque `next_cursor` from the previous page; maximum 512 bytes; cannot be combined with `page` |
| `page` | none | Positive integer direct page; supported only for `limit=20`, `sort=created_at`, `order=desc`, `direction=forward`, no filters/search, and requires an active anchor generation (Tahap 2) |
| `q` | none | Exact `code` match or case-insensitive `name` substring; trimmed length 3–100 characters |
| `category` | none | One of `electronics`, `fashion`, `home`, `books`, `sports`, `toys`, `food`, `health` |
| `status` | none | `active`, `inactive`, or `pending` |
| `sort` | `created_at` | `created_at` or `amount` |
| `order` | `desc` | `asc` or `desc` |
| `direction` | `forward` | `forward` or `reverse`; `reverse` without a cursor reads the last page, and with `cursor=prev_cursor` reads the preceding page |

Cursor version 2 stores a SHA-256 hash of the active `category`, `status`, and
`q` context as well as the sort/order and position. A cursor is rejected if
the request changes sort, order, filters, or search text. The frontend resets
its page descriptors whenever those parameters change. Jumping to the last
page uses `direction=reverse` without a cursor and a limit of
`count % limit` (or `limit` when evenly divisible), then Previous uses
`direction=reverse` with `prev_cursor`; no `OFFSET` is used. `amount` is
returned as a decimal string with two fractional digits to preserve
`NUMERIC(14,2)` precision. Direct page `page=1` uses the normal keyset path;
`page>=2` resolves the active page-anchor cursor in one statement and feeds it
into the same keyset list query. Unsupported combinations or out-of-range
pages return `400 VALIDATION_ERROR`; missing/invalid anchor snapshots return
safe `503` codes (`PAGE_GENERATION_UNAVAILABLE`, `PAGE_ANCHOR_NOT_FOUND`,
`PAGE_ANCHOR_INVALID`, `PAGE_GENERATION_INVALID`). The frontend does not use
`page` yet and keeps its cursor/reverse flow.

### Dashboard behavior and caching

- Summary and distribution stats are computed with one parameterized
  `GROUP BY category, status` query and cached in memory per API process for
  5 minutes. Concurrent refreshes use a single flight.
- While a refresh is running after the TTL expires, concurrent requests can
  receive the last cached stats (stale-while-revalidate); the request that
  starts the refresh waits for it. The 5 recent records are always read live
  from the database.
- On startup the API runs a background dashboard prewarm with a 20-second
  timeout. Shutdown waits for it before closing the database pool.
- On the test hardware, a cold dashboard aggregation can take roughly 9–15
  seconds. The dashboard handler timeout is 15 seconds and the frontend
  dashboard request timeout is 25 seconds (the global Axios timeout remains
  10 seconds). The records handler timeout is 3 seconds.

### Authentication and security notes

- Passwords are 8–72 bytes and stored as bcrypt hashes. Login errors use a
  generic message.
- JWT claims include `sub` (user ID), `iss`, `iat`, and `exp`; roles are not
  trusted from the token and are reloaded from the database per request.
- Login and registration are rate-limited to 10 requests per minute per IP.
  `/api/v1/auth/me` is not subject to that limiter.
- Request bodies are limited to 1 MiB globally, with a 4 KiB limit on auth
  JSON handlers.
- Security headers include CSP, `X-Frame-Options: DENY`,
  `X-Content-Type-Options: nosniff`, and `Referrer-Policy`.
- Responses from `/api/v1/auth/*` and `/api/v1/users*` use
  `Cache-Control: no-store`.

## Testing

### Backend

From the repository root:

```bash
cd backend
go test ./...
go build ./...
```

Unit tests run without a database. Integration tests are skipped unless
`TEST_DATABASE_URL` is set. Still in `backend/`, to run them against a dedicated
`dataflow_test` database:

```bash
TEST_DATABASE_URL='postgres://dataflow:change-me@127.0.0.1:5432/dataflow_test?sslmode=disable' \
  go test ./... -run Integration -v
```

If you changed the example password in step 1, replace `change-me` in the URL
above with that same password. The tests check the connected database name and
fail if it is anything other than `dataflow_test`.

### Frontend

From the repository root (if you are still in `backend/`, return with `cd ..`
first):

```bash
cd frontend
npm ci
npm run typecheck
npm run lint
npm test
npm run build
```

`npm test` runs the Node test runner tests in `frontend/tests/` (currently the
dashboard timeout and API error normalization tests).

### Load tests (k6)

The k6 scripts are in `testing/k6/dataflow-load.js` and
`testing/k6/run.sh`. They expect `BASE_URL`, `EMAIL`, and `PASSWORD` from the
environment and run login plus records scenarios against the API. From the
repository root (if you are still in `frontend/`, return with `cd ..` first):

```bash
export BASE_URL=http://127.0.0.1:8080
export EMAIL='<test-account@example.com>'
export PASSWORD='<test-account-password>'
./testing/k6/run.sh smoke
./testing/k6/run.sh load5
```

Run the benchmark against an API pointed at a 1.5-million-record database and
do not re-seed or truncate that database. Credentials and JWTs are not stored
in the repository.

## Benchmark Results and Performance Limits

Benchmarks were run on one local machine: Linux Mint 22.3, AMD A4-9125
2-core CPU, about 3.2 GiB RAM, PostgreSQL 16.16, with the 1.5-million-record
dataset. Results apply to that environment and dataset, not as a guarantee for
other hardware or workloads.

- **Post-index benchmark:** the pre-003 single-query `EXPLAIN` run recorded Q6
  name search at **153.634 ms** (all seven single-query executions were below
  3 s). A later warm search measurement on the same test hardware recorded
  about **116 ms**; that is a separate follow-up measurement, not the Q6
  post-index result.
- **Cold-cache records search:** a later measurement on the same test hardware
  recorded about **6.2 seconds** with a cold disk cache. This does **not** meet
  the 3-second target; the target is not claimed for cold-cache search.
- **Dashboard cold aggregation:** roughly **9–15 seconds** on the test
  hardware. The 5-minute cache, startup prewarm, single-flight refresh, and
  stale-while-revalidate behavior reduce repeated request cost but do not
  eliminate the first cold aggregation.
- **k6 records results:** smoke (1 VU, records p95 **6.21 ms**) and load5
  (5 VUs, records p95 **18.75 ms**) both passed all thresholds with 0 errors.
  load10 (10 VUs) had records p95 **48.78 ms** but produced 5 transient errors
  and a login p95 of **2.06 seconds** due to CPU saturation on the 2-core test
  machine; it is **not a full pass**. 5 VU is the validated load on this
  machine.

The p95 < 3 seconds target applies to the recorded list-endpoint scenarios on
the test environment; it is not a guarantee for every cache state, filter
combination, or concurrency level. See the benchmark reports for full tables,
plans, and caveats:

- [`docs/benchmark-before-index.md`](docs/benchmark-before-index.md)
- [`docs/benchmark-after-index.md`](docs/benchmark-after-index.md)
- [`docs/benchmark-load.md`](docs/benchmark-load.md)

## Current Scope and Limits

- Records are read-only; CRUD, import/export, and per-user ownership are not
  implemented.
- Record lists use keyset cursors and avoid `OFFSET`; total pages are fetched
  separately via `/api/v1/records/count`, cached in memory for 5 minutes per
  filter context. The Last button jumps directly to the last page through
  reverse keyset pagination.
- Direct page `GET /api/v1/records?page=N` is supported only for unfiltered
  `limit=20`, `sort=created_at`, `order=desc`; filters, other sorts/limits, and
  `direction=reverse` with `page` are rejected. The Records input for direct
  page is disabled outside that scope, where cursor pagination remains in use.
  Dense page anchors are built only by `cmd/anchor-builder`. Anchors are a
  manual snapshot with no automatic invalidation on record changes (CRUD is not
  available); changing records requires rebuilding anchors.
- There is no refresh token or server-side token revocation; JWTs expire after
  `JWT_TTL` (default 1 hour).
- Production static serving, the one-command `./run.sh` runner, and optional
  public sharing via `./run.sh --share` (Cloudflare Quick Tunnel) are
  implemented; final native systemd deployment packaging and runbook are still
  pending.
- Docker is not supported or required.

## Documentation

- [`docs/architecture.md`](docs/architecture.md) — architecture, frontend
  design system, query flow, security, and dashboard behavior.
- [`docs/mvp-design.md`](docs/mvp-design.md) — MVP decisions, API contracts,
  schema, indexes, generator, and query strategy.
- [`docs/roadmap.md`](docs/roadmap.md) — implementation stages and checklists.
- [`docs/demo-guide.md`](docs/demo-guide.md) — guided demo flow and
  troubleshooting.
- [`docs/page-anchors.md`](docs/page-anchors.md) — Direct Page Navigation
  Tahap 1–3: migration, anchor builder CLI, generations, rebuild, API
  `?page=N`, frontend input/state, validation/errors, consistency, tests, scope
  limits, and measured results.
- [`docs/benchmark-before-index.md`](docs/benchmark-before-index.md),
  [`docs/benchmark-after-index.md`](docs/benchmark-after-index.md), and
  [`docs/benchmark-load.md`](docs/benchmark-load.md) — query and load
  benchmarks.
- [`AGENTS.md`](AGENTS.md) — contributor and agent guidelines.
- [`backend/.env.example`](backend/.env.example) and
  [`frontend/.env.example`](frontend/.env.example) — environment templates.
- [`testing/k6/dataflow-load.js`](testing/k6/dataflow-load.js) and
  [`testing/k6/run.sh`](testing/k6/run.sh) — k6 load-test scripts.
