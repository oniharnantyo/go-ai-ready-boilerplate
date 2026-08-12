<div align="center">

# Go AI-Ready Boilerplate

A hexagonal-architecture Go service template — built to be developed **with** AI agents.

[![go](https://img.shields.io/badge/go-1.26%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![license](https://img.shields.io/badge/license-MIT-blue?style=for-the-badge)](#license)
[![CI](https://img.shields.io/github/actions/workflow/status/oniharnantyo/go-ai-ready-boilerplate/ci.yml?style=for-the-badge)](https://github.com/oniharnantyo/go-ai-ready-boilerplate/actions)
[![stars](https://img.shields.io/github/stars/oniharnantyo/go-ai-ready-boilerplate?style=for-the-badge)](https://github.com/oniharnantyo/go-ai-ready-boilerplate/stargazers)

</div>

## What is this?

**Go AI-Ready Boilerplate** is a production-oriented starting point for Go services built on **hexagonal (ports & adapters) architecture**. It ships one complete, machine-enforced vertical slice — the canonical `task` feature — so every new capability has a ready-made shape to copy, plus a linter that fails the build if anyone (human or AI agent) crosses a layer boundary.

> "AI-ready" means ready to be developed with AI — **not** an AI/LLM application. No AI plumbing unless you ask for it.

## Why this boilerplate?

- **Add a feature by copying one slice.** A new capability is a vertical run through the layers — domain → ports → use cases → adapters — and the `task` aggregate is the complete example to copy (see [Designed to extend](#designed-to-extend) below).
- **Swap adapters without touching the core.** The core only knows its ports, so you change storage (memory ↔ Postgres), add a publisher, or plug in an event consumer without editing business logic.
- **Boundaries you can't accidentally break.** `go-arch-lint` checks every import against the hexagonal rules and fails the build — so an AI agent literally cannot wire a layer the wrong way.
- **Rules that travel with the code.** The conventions an AI agent needs live in `scripts/rules/` and are auto-loaded by Claude Code and Cursor (and read via `AGENTS.md` by Codex, Antigravity, Kiro). Edit one source, regenerate for every harness.
- **Minimal, intentional dependencies.** stdlib-first: `log/slog`, Echo, pgx, urfave/cli. Nothing you'll regret in six months.
- **Zero-config to running.** In-memory store by default — `make run` and you're calling the API. Flip one config value to switch to Postgres.

## Designed to extend

A new feature is a **vertical slice** that runs straight through the layers — copy the
canonical `task` slice once and the architecture handles the rest. The core owns its
ports, so adapters plug in on either side without the core knowing or caring which
implementation is attached:

```
        ┌──────────────────────────────────────────┐
        │             driver adapters              │
        │          (http  ·  consumer)             │   add endpoints / inbound consumers
        └────────────────────┬─────────────────────┘
                         driver port
        ┌────────────────────┴─────────────────────┐
        │                   CORE                    │
        │          usecases   ·   domain            │   a new feature = a slice through here
        └────────────────────┬─────────────────────┘
                         driven port
        ┌────────────────────┴─────────────────────┐
        │             driven adapters               │
        │       (repositories  ·  publishers)      │   swap freely: memory ↔ postgres
        └──────────────────────────────────────────┘
```

Add a feature by copying each layer of the `task` slice:

| Layer           | Copy from `task`                                           | New file                          |
| --------------- | ---------------------------------------------------------- | --------------------------------- |
| Domain entity   | `domain/task.go`                                           | `domain/<entity>.go`              |
| Driven port     | `application/ports/driven/repositories/task_repository.go` | `<entity>_repository.go`          |
| Driver port     | `application/ports/driver/usecases/task/`                  | `ports/driver/usecases/<entity>/` |
| Use case        | `application/usecases/task/`                               | `usecases/<entity>/`              |
| Storage adapter | `adapters/repositories/memory/` + `postgres/`              | both implement the same port      |
| HTTP adapter    | `adapters/http/task/`                                      | `adapters/http/<entity>/`         |
| Wiring          | `main.go`                                                  | wire the new constructors         |

Because the core talks only to the port, you can move storage from in-memory to Postgres
(or add a publisher, or an event consumer) without touching a line of business logic. The
full step-by-step is in [add-a-feature-slice.md](docs/add-a-feature-slice.md).

## What's included

| Capability    | Out of the box                                                                |
| ------------- | ----------------------------------------------------------------------------- |
| HTTP API      | Echo v4 server with a health check + task CRUD; Swagger UI at `/swagger/`     |
| CLI           | urfave/cli/v3 with `api` and `migrate` subcommands                            |
| Storage       | In-memory repository (default) + PostgreSQL (pgx) behind the same driven port |
| Config        | `config.yaml` + environment overrides                                         |
| Migrations    | Versioned SQL in `migrations/`, applied via `make migrate`                    |
| Quality gates | `golangci-lint` (strict) + `go-arch-lint` (hexagonal enforcement)             |
| AI rules      | Per-harness rule files generated from one source (`scripts/rules/`)           |

## Prerequisites

- **Go 1.26+**, **git**, **make**
- Optional: **Docker** (for Postgres via `make db-up`)
- Dev linters install on demand with `make bootstrap`

## Quick start (try the demo)

```bash
make run          # build + start on :8080 with the in-memory store
curl localhost:8080/healthz
curl -X POST localhost:8080/v1/tasks -H 'Content-Type: application/json' \
     -d '{"title":"hello"}'
```

Interactive API docs: **http://localhost:8080/swagger/** while the server runs.

Want Postgres instead?

```bash
make db-up           # docker compose postgres
make migrate         # apply migrations/ (needs DATABASE_URL)
DATABASE_URL=postgres://app:app@localhost:5432/app?sslmode=disable make run
```

Full stack (db + api): `make up`.

## Make it yours

Turn this template into your own AI-ready service in a few minutes. (Full walkthrough: [start-a-project.md](docs/start-a-project.md).)

```bash
# 1. Copy the repo
git clone <your-fork-url> my-service && cd my-service

# 2. Rename the Go module to your path (macOS sed — see note below)
find . -type f -name '*.go' -exec sed -i '' \
  's|github.com/oniharnantyo/go-ai-ready-boilerplate|github.com/you/my-service|g' {} +
go mod edit -module github.com/you/my-service
go mod tidy && go build ./...

# 3. Install dev tools, verify, and run
make bootstrap && make test && make run
```

Then:

- **Configure** — edit [`config.yaml`](config.yaml) (`http_addr`, `database.postgres`).
- **Keep or drop the example slice** — `task` / `audit` are a working reference, not a dependency. Remove them once you have your own.
- **Add your first feature** — copy the canonical slice end to end ([add-a-feature-slice.md](docs/add-a-feature-slice.md)).
- **Tune the rules** — edit `scripts/rules/`, then run `make rules`. Never edit `.claude/rules/` or `.cursor/rules/` by hand.

> macOS `sed` needs the `''` after `-i` (shown above). On Linux, drop it.

## Project structure

```text
main.go                                  entrypoint + CLI commands (urfave/cli/v3) + DI wiring
config.yaml                              default application configuration
config/                                  YAML configuration loader (config.yaml + env overrides)
internal/
  domain/                                business entities, one file per aggregate — pure, zero deps
  application/
    ports/
      driver/usecases/                   driver ports: capabilities the outside world may call
      driven/repositories/               driven ports: what the core needs from the outside
    usecases/                            use case implementations, grouped per domain (task/, audit/)
  adapters/
    http/                                echo adapter: server + errors + health/ + middleware/ + task/
    repositories/
      memory/                            in-process repository (default)
      postgres/                          pgx repository
migrations/                              SQL migrations
pkg/                                     shared utilities (id, logger)
docs/                                    architecture guide, OpenAPI spec, how-tos
scripts/rules/                           agent rules (single source of truth — edit here)
```

## Make targets

| Target                         | Purpose                                         |
| ------------------------------ | ----------------------------------------------- |
| `make bootstrap`               | install dev tools (golangci-lint, go-arch-lint) |
| `make test`                    | `go test -race ./...`                           |
| `make lint`                    | golangci-lint (strict)                          |
| `make arch`                    | hexagonal boundary enforcement                  |
| `make fmt` / `make vet`        | formatting + vet                                |
| `make build` / `make run`      | compile / run                                   |
| `make migrate`                 | apply migrations                                |
| `make migration-create NAME=…` | scaffold a new migration                        |
| `make db-up` / `db-down`       | manage Postgres                                 |
| `make up`                      | full stack via docker compose                   |
| `make rules`                   | regenerate agent rules from `scripts/rules/`    |
| `make swagger` / `swag-init`   | regenerate / set up API docs                    |

## Documentation

| Resource                                                    | Description                                                    |
| ----------------------------------------------------------- | -------------------------------------------------------------- |
| [Get started (tutorial)](docs/get-started.md)               | Run the service, call the API, tour the layout                 |
| [Start a project (how-to)](docs/start-a-project.md)         | Turn this boilerplate into your own AI-ready service           |
| [Add a feature slice (how-to)](docs/add-a-feature-slice.md) | Copy the canonical slice for a new aggregate                   |
| [Architecture & extension guide](docs/architecture.md)      | Layers, ports, the canonical slice, agent checklist            |
| [What "AI-ready" means](docs/ai-ready.md)                   | The rules system, agent harnesses, machine-enforced guardrails |
| [Database migrations](docs/migrations.md)                   | Creating and applying SQL migrations                           |
| [API spec (OpenAPI)](docs/openapi.yaml)                     | REST endpoint definitions                                      |
| [Rules for AI agents](scripts/rules/README.md)              | Source-of-truth rule files; edit here, run `make rules`        |

## Contributing

This boilerplate improves when its conventions are copied consistently. To add a feature, follow the canonical `task` slice end to end (see [add-a-feature-slice.md](docs/add-a-feature-slice.md)) and keep `make test`, `make lint`, and `make arch` green. Rule edits go in `scripts/rules/` — never in the generated `.claude/rules/` or `.cursor/rules/`.

<a href="https://github.com/oniharnantyo/go-ai-ready-boilerplate/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=oniharnantyo/go-ai-ready-boilerplate" />
</a>

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---
