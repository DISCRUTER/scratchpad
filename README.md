# ScratchPad

**Self-expiring text snippets, built with Go.**

ScratchPad is a server-rendered Go web application for creating and sharing text snippets that delete themselves automatically. Users sign up, publish a snippet with a title and body, and choose how long it lives — one day, one week, or one year — before it disappears.

[![CI](https://github.com/DISCRUTER/scratchpad/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/DISCRUTER/scratchpad/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2CA5E0?style=for-the-badge&logo=docker&logoColor=white)
![Prometheus](https://img.shields.io/badge/Prometheus-000000?style=for-the-badge&logo=prometheus&labelColor=000000)
![Grafana](https://img.shields.io/badge/Grafana-F2F4F9?style=for-the-badge&logo=grafana&logoColor=orange&labelColor=F2F4F9)
![GitHub Actions](https://img.shields.io/badge/github%20actions-%232671E5.svg?style=for-the-badge&logo=githubactions&logoColor=white)

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Generate TLS certificates](#generate-tls-certificates)
  - [Run the full stack](#run-the-full-stack-recommended)
  - [Run locally](#run-locally)
- [Configuration](#configuration)
- [Routes](#routes)
- [Metrics](#metrics)
- [Database and Migrations](#database-and-migrations)
- [Testing](#testing)
- [Project Layout](#project-layout)
- [Make Targets](#make-targets)
- [Security Notes](#security-notes)
- [Contributing](#contributing)

## Overview

ScratchPad is a small, deliberately dependency-light web application built on the Go standard library. It uses `net/http`'s method-and-path routing (Go 1.22+), PostgreSQL for persistence and sessions, embedded templates, and a separate Prometheus listener for metrics.

The project is designed to be easy to run locally and to demonstrate a complete, production-shaped Go web stack: HTTPS-only serving, cookie-based sessions with CSRF protection, bcrypt password hashing, structured logging, schema migrations, and containerized observability.

## Features

**Core**

- Create, view, and expire text snippets after 1 day, 1 week, or 1 year
- Home page listing the 10 most recent, unexpired snippets
- User signup, login, and logout
- Flash messages for form submissions

**Security**

- Passwords hashed with bcrypt (cost 12)
- PostgreSQL-backed sessions with CSRF protection on all POST forms
- HTTPS with TLS 1.3 and a hardened cipher/curve configuration
- Security headers (CSP, `X-Content-Type-Options`, frame protection)
- `Secure` session and CSRF cookies

**Operations**

- JSON structured logging via `log/slog`
- Prometheus metrics on a dedicated port with bounded-cardinality labels
- Templates and static assets embedded into the binary with `embed`
- Schema managed by [golang-migrate](https://github.com/golang-migrate/migrate) and applied automatically in the container stack
- Panic recovery middleware with consistent error responses

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.26 |
| HTTP server | Standard library `net/http` (Go 1.22 method + path routing) |
| Database | PostgreSQL 17 (`lib/pq`) |
| Sessions | `alexedwards/scs/v2` with `postgresstore` |
| Metrics | `prometheus/client_golang` on a dedicated metrics server |
| CSRF protection | `justinas/nosurf` |
| Middleware chaining | `justinas/alice` |
| Form decoding | `go-playground/form/v4` |
| Password hashing | `golang.org/x/crypto/bcrypt` |
| Templating | `html/template` with an embedded filesystem |
| Deployment | Podman Compose or Docker Compose v2 |
| Observability | Prometheus + Grafana (plus pgAdmin for the database) |

## Architecture

Every request passes through a fixed middleware pipeline before reaching a handler:

```text
trackMetrics → recoverPanic → logRequest → commonHeaders → ServeMux
    ├─ dynamic routes:   sessionManager.LoadAndSave → noSurf → authenticate
    └─ protected routes: dynamic → requireAuthentication
```

- **Handlers** are registered in `cmd/web/routes.go` using Go 1.22+ patterns such as `GET /pads/view/{id}`.
- **Rendering** always goes through `app.render`, which executes into a buffer first so template errors surface as `500` responses rather than partial pages.
- **Persistence** is isolated behind interfaces in `internal/models`, which keeps the `cmd/web` tests offline.
- **Metrics** are recorded by the outermost middleware using the matched route pattern as the `endpoint` label. The scrape handler runs on its own listener and registry.

For a deeper description of the request pipeline and its invariants, see `AGENTS.md`.

## Getting Started

### Prerequisites

- Go 1.26 or newer
- PostgreSQL 17 (via the container stack, or an existing local instance)
- Podman with `podman-compose`, or Docker Compose v2

### Generate TLS certificates

The server only accepts HTTPS connections and reads its certificate and key from `./tls/cert.pem` and `./tls/key.pem` (both are gitignored). Generate a self-signed pair for local development:

```sh
mkdir -p tls
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout tls/key.pem -out tls/cert.pem -days 365 \
  -subj "/CN=localhost"
```

### Run the full stack (recommended)

```sh
podman-compose up -d --build
# or: docker compose up -d --build
# or: make compose-up
```

The stack builds the application image and a small migrator image, waits for the database to become healthy, applies pending migrations, and then starts the remaining services.

| Service | URL | Credentials |
|---|---|---|
| ScratchPad (HTTPS) | https://localhost:8080 | Sign up in the app |
| Grafana | http://localhost:3000 | `admin` / `password` |
| Prometheus | http://localhost:9090 | n/a |
| pgAdmin | http://localhost:5050 | `admin@scratchpad.com` / `password` |
| PostgreSQL | Internal only (`db:5432` on `scratchpad_net`) | `scratchpad` / `password`, database `scratchpad` |

The application container mounts `./tls` read-only, so the certificates must exist before the stack starts.

> **Note:** All credentials above are development defaults defined in `docker-compose.yml`. Replace them before exposing the stack outside your machine.

### Run locally

**1. Start PostgreSQL**

Start only the database from the compose stack:

```sh
podman-compose up -d db
# or: docker compose up -d db
```

Alternatively, point `DSN` at any existing PostgreSQL instance.

**2. Apply migrations**

```sh
make migrate-up
# roll back the most recent migration: make migrate-down
```

Raw CLI equivalent:

```sh
migrate -path=./migrations \
  -database="postgres://scratchpad:password@localhost/scratchpad?sslmode=disable" up
```

**3. Run the application**

```sh
make run
```

Open https://localhost:8080 and accept the self-signed certificate warning. Metrics are served separately at http://localhost:8081/metrics.

## Configuration

Every setting is a CLI flag whose default can be supplied through an environment variable:

| Setting | Flag | Environment variable | Default |
|---|---|---|---|
| Application port | `-port` | `PORT` | `8080` |
| Metrics port | `-metrics_port` | `METRICS_PORT` | `8081` |
| PostgreSQL DSN | `-dsn` | `DSN` | `postgres://scratchpad:password@localhost/scratchpad?sslmode=disable` |
| Max open DB connections | `-db-max-open-conns` | – | `25` |
| Max idle DB connections | `-db-max-idle-conns` | – | `25` |
| Max idle connection time | `-db-max-idle-time` | – | `15m` |

> **Note:** The application serves HTTPS only. Session and CSRF cookies are marked `Secure`, so the site will not function over plain HTTP.

## Routes

| Method | Path | Authentication | Description |
|---|---|---|---|
| GET | `/` | Public | Home page with the 10 latest active snippets |
| GET | `/pads/view/{id}` | Public | View a single snippet |
| GET | `/pads/create` | Required | Show the create-snippet form |
| POST | `/pads/create` | Required | Create a snippet |
| GET | `/user/signup` | Public | Show the signup form |
| POST | `/user/signup` | Public | Create an account |
| GET | `/user/login` | Public | Show the login form |
| POST | `/user/login` | Public | Log in |
| POST | `/user/logout` | Required | Log out |
| GET | `/ping` | Public | Health check; responds `OK` |
| GET | `/static/` | Public | Static assets |
| GET | `/metrics` | Internal | Prometheus scrape endpoint (separate port) |

## Metrics

Metrics are exposed on their own listener (default `:8081`) and a dedicated Prometheus registry, so scrape traffic never passes through the application mux.

| Metric | Type | Labels |
|---|---|---|
| `scratchpad_http_request_total` | Counter | `method`, `endpoint`, `status_code` |
| `scratchpad_http_request_duration_seconds` | Histogram | `method`, `endpoint` |
| `scratchpad_http_active_requests` | Gauge | – |

The `endpoint` label always contains the matched **route pattern** (for example `GET /pads/view/{id}`), never the raw request path, which keeps label cardinality bounded. Requests that match no route are labeled `unmatched`.

Panics recovered by middleware still produce a recorded `500` series, and the active-request gauge is decremented on panic paths as well.

Grafana's Prometheus datasource is provisioned from `grafana/datasources.yaml`, and the scrape configuration lives in `prometheus/prometheus.yml`.

## Database and Migrations

Three versioned migrations create the schema:

| Migration | Purpose |
|---|---|
| `000001_create_pads_table` | Snippets with title, content, and expiry |
| `000002_create_users_table` | Users with a unique email constraint |
| `000003_create_session_table` | Session token, data, and expiry used by `postgresstore` |

```sh
make migrate-up     # Apply all pending migrations
make migrate-down   # Roll back the most recent migration

# Target a different database
DSN="postgres://user:pass@host/dbname?sslmode=disable" make migrate-up
```

In the container stack, the one-shot `migrate` service runs before the application starts (`depends_on: service_completed_successfully`), so `down` followed by `up` safely reapplies pending migrations.

## Testing

```sh
make test         # Verbose go test ./...
make test-race    # Race detector, no test caching (matches CI)
```

- `cmd/web` — handler, middleware, template, and metrics tests run fully offline against model mocks using `httptest` and the embedded templates.
- `internal/models` — data-layer integration tests that connect to PostgreSQL using the default local DSN. Their fixtures **reset** the `users`, `pads`, and `sessions` tables, so run them against a disposable database.
- CI (`.github/workflows/ci.yml`) builds, vets, and runs the full suite with `-race` against a `postgres:17` service container.

## Project Layout

```text
cmd/web/               Application entrypoint: main, routes, handlers,
                       middleware, helpers, templates, context keys
internal/metrics/      Prometheus collectors, registry wiring, /metrics handler
internal/models/       Data access layer for pads and users, sentinel errors,
                       and mocks used by offline tests
internal/validator/    Form validation helpers embedded in form structs
internal/assert/       Small generic test assertion helpers
migrations/            golang-migrate SQL migrations (up/down pairs)
prometheus/            Scrape configuration mounted into Prometheus
grafana/               Datasource provisioning mounted into Grafana
ui/                    Embedded HTML templates, static CSS, and assets
Dockerfile             Multi-stage build for the application binary
Containerfile.migrate  Builds the pinned golang-migrate CLI image
docker-compose.yml     Full stack: db, migrate, app, Prometheus, Grafana, pgAdmin
Makefile               Common development tasks
tls/                   TLS certificates (gitignored)
```

## Make Targets

| Target | Description |
|---|---|
| `make fmt` | Format all Go source files |
| `make vet` | Format sources and run `go vet` |
| `make build` | Vet and build the binary to `./build/web` |
| `make run` | Build and run the server |
| `make test` | Run the test suite verbosely |
| `make test-race` | Run the suite with the race detector (`-race -count=1`) |
| `make migrate-up` | Apply pending migrations (honors `DSN=`) |
| `make migrate-down` | Roll back the most recent migration |
| `make compose-up` | Build and start the container stack with `docker compose` |
| `make compose-down` | Tear down the container stack |

## Security Notes

This repository is configured for local development. Before deploying it anywhere else:

- Replace the default database, Grafana, and pgAdmin credentials in `docker-compose.yml`.
- Use a certificate issued by a trusted authority instead of the self-signed certificate.
- Keep the metrics port internal to the deployment network; the compose stack does not publish it.
- Review the session lifetime, cookie settings, and connection pool limits for your environment.

## Contributing

Bug reports and pull requests are welcome. Before submitting a change, run:

```sh
make fmt
make vet
make test-race
```
