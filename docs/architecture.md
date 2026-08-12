# Architecture

This repository is a **Go hexagonal-architecture boilerplate** built to be
developed *with* AI agents. It enforces its own boundaries with
`go-arch-lint` (see `.go-arch-lint.yml`), so layer violations fail `make arch`.

## The model

A **port** is the core's socket to the outside world - nothing more. The
core (application) owns its boundary; adapters are the only "outside"
things that plug into it.

```
         OUTSIDE WORLD - adapters
   ┌───────────────────────────────────────────────────────────┐
   │ driver adapters (http, consumer)         - plug in        │
   │ driven adapters (repositories, publishers)- plug in       │
   └───────────────────────────────────────────────────────────┘
                 │                 ▲
        Driver-Port          Driven-Port
        (ports/driver)       (ports/driven)
                 ▼                 │
   ┌───────────────────────────────────────────────────────────┐
   │ CORE - application/usecases (do stuff)                    │
   │         domain underneath                                 │
   └───────────────────────────────────────────────────────────┘
```

```mermaid
flowchart LR
    subgraph outside["outside world"]
        http["driver adapter: http (echo)"]
        cons["driver adapter: consumer (events)"]
        mem["driven adapter: repositories (memory/postgres)"]
        pub["driven adapter: publishers (memory)"]
    end

    subgraph core["application core"]
        ports["ports: driver + driven interfaces"]
        uc["usecases: one struct per use case (do stuff)"]
        dom["domain: Task entity + events"]
    end

    http -->|calls driver port| ports
    cons -->|calls driver port| ports
    uc -->|implements driver port| ports
    dom --> uc
    mem -->|implements driven port| ports
    pub -->|implements driven port| ports
    uc -.->|uses driven port| ports
```

## Layers and dependency rules

| Component | May import | Must not import |
|---|---|---|
| `internal/domain/` | stdlib only | everything else |
| `internal/application/ports/` | `internal/domain` | usecases, adapters, vendors |
| `internal/application/usecases/` | ports, domain, pkg | adapters |
| `internal/adapters/http/` | ports, domain, pkg + `echo` | repository/publisher adapters (even in tests) |
| `internal/adapters/consumer/` | ports, domain, pkg | repository/publisher/http adapters |
| `internal/adapters/repositories/` | ports, domain, pkg + `pgx`, `sqlbuilder` | usecases, other adapters |
| `internal/adapters/publishers/` | ports, domain, pkg | usecases, repository/http/consumer adapters |
| `config/` | `yaml` | everything else |
| `pkg/` | stdlib only | everything else |
| `main.go` | anything (composition root + `cli` + `pgx`) | — |

## The canonical slice: task

Every new feature copies this shape. The `task` slice is:

| Layer | Package | Responsibility |
|---|---|---|
| domain | `internal/domain/` | `Task` and `AuditLog` entities, `Status` state machine, domain errors & events |
| driver port | `internal/application/ports/driver/usecases/` | one behavior-named interface per capability (`TaskCreator`, `TasksBatchCreator`, `TaskLister`, `AuditLogRecorder`, `AuditLogLister`, ...) |
| driven port | `internal/application/ports/driven/repositories/`, `events/` | driven persistence (`TaskRepository`, `AuditLogRepository`, `UnitOfWork`) and publisher ports (`TaskEventPublisher`) |
| use cases | `internal/application/usecases/<domain>/` | one standalone struct per use case (`task/`, `audit/`); `NewXxx` ctor returns the port interface; `main.go` inits them directly and wires them through ports |
| HTTP adapter | `internal/adapters/http/` | echo handlers (`task`, `audit`, `health`), DTOs, middleware, error mapping |
| consumer adapter | `internal/adapters/consumer/` | event-driven driver adapters (`TaskConsumer`, `AuditConsumer`) |
| storage repositories | `internal/adapters/repositories/memory/`, `postgres/` | port implementations (hand-written, swappable) |
| composition root | `main.go` | entrypoint, CLI commands (urfave/cli/v3), construct and inject everything |

### Adding a feature slice (agent checklist)
1. `internal/domain/<aggregate>.go` - entity + invariants + errors (+ `New` constructor, `Update`, transitions)
2. `internal/application/ports/driver/usecases/<capability>.go` - one driver port per capability
3. `internal/application/ports/driven/repositories/<repository>.go` - driven port(s) the core needs (repositories, caches, ...)
4. `internal/application/usecases/<domain>/` - service struct + one file per use case
5. `internal/adapters/repositories/<backend>/` - memory (default + tests) and postgres implementations
6. `internal/adapters/http/` - echo adapter: `server.go` (bootstrap/routes/middleware stack),
   `errors.go` (envelope + error mapping), `health/` (healthz/readyz), `middleware/` (request logging),
   `task/` (handlers + DTOs for the tasks resource)
7. `main.go` - wire constructor args
8. Tests at every layer, update `docs/openapi.yaml` + `docs/architecture.md`

## HTTP specifics

- **Echo v4** server built in `internal/adapters/http/server.go` (`Handler()` returns the wired `*echo.Echo`).
- Middleware chain: `Recover` -> `RequestID` -> `CORS` -> slog request logging.
- All responses use one **error envelope**: `{"error": {"code", "message"}}`. Domain errors are mapped in `errors.go`:
  `task_not_found` (404), `task_invalid` (422), `invalid_status_transition` (409), `invalid_request` (400), `not_found` (route 404), `internal_error` (500).

### Swagger/OpenAPI Documentation

The API includes interactive Swagger UI documentation powered by **swaggo/swag**:

- **Swagger UI**: Available at `/swagger/` when the server is running
- **Auto-generated**: Docs are generated from Go annotations in handler files
- **Make commands**:
  - `make swagger` - Regenerate swagger docs from annotations
  - `make swag-init` - First-time initialization (creates `docs/` directory)

**Adding Swagger annotations to handlers:**

```go
// @Summary		Create a task
// @Description	Create a new task with title, description, and optional due date
// @Tags			tasks
// @Accept			json
// @Produce		json
// @Param			request	body	createTaskRequest	true	"Task creation request"
// @Success		201	{object}	taskResponse
// @Failure		400	{object}	http.ErrorBody
// @Failure		422	{object}	http.ErrorBody
// @Router			/v1/tasks [post]
func (h *Handler) create(c echo.Context) error {
    // handler implementation
}
```

**Error Response Types:**
- `http.ErrorBody` - Standard error envelope returned for all error responses
- Structure: `{"error": {"code": "error_code", "message": "error message"}}`

**Generated documentation files:**
- `docs/swagger.json` - OpenAPI 2.0 JSON specification
- `docs/swagger.yaml` - OpenAPI 2.0 YAML specification  
- `docs/docs.go` - Go package embedding the swagger docs

After modifying handler annotations, run `make swagger` to regenerate the documentation before committing changes.
- `/healthz` = liveness; `/readyz` = store ping (2s timeout).

## Testing strategy

- Domain: pure unit tests (`task_test.go`)
- Use cases: service tests with hand-written fakes of the driven port
- HTTP: `httptest` against the full echo chain with a hand-written fake of the **driver port**; no use cases or driven adapters involved
- Postgres adapter: not covered by `make test` (requires a live DB - run `make db-up` and add a `+db` build tag test if you need integration coverage)

## Configuration

Loaded from `config.yaml` (customizable via `--config` / `CONFIG_FILE`) with environment variable overrides:

| YAML Key | Env Var | Default | Purpose |
|---|---|---|---|
| `env` | `APP_ENV` | `development` | runtime env label |
| `http_addr` | `HTTP_ADDR` | `:8080` | listen address |
| `log_level` | `LOG_LEVEL` | `info` | slog level (debug/info/warn/error) |
| `cors_origins` | `CORS_ALLOWED_ORIGINS` | `*` | CORS origin header |
| `database_url` | `DATABASE_URL` | empty | postgres DSN; empty = in-memory store |

## Tooling

| Command | Checks |
|---|---|
| `make test` | `go test -race ./...` |
| `make lint` | `golangci-lint run ./...` (config in `.golangci.yml`) |
| `make arch` | `go-arch-lint check` (config in `.go-arch-lint.yml`) |
| `make fmt` | gofmt |
| `make migrate` | applies `migrations/*.sql` in order via `go run . migrate` |
| `make db-up` / `make up` | postgres only / full docker stack |

## Project decisions

- **Echo v4** for HTTP; stdlib elsewhere.
- **slog** for JSON structured logs; request-id middleware tags every line.
- **In-memory store as default**: zero-config `make run`; `DATABASE_URL` switches to Postgres transparently.
- **Migrations**: plain SQL in `migrations/`, applied transactionally and tracked in `schema_migrations` (no ORM).
- **Per-capability ports**: driver ports are one interface per use case; the composition root inits one use case per port and passes instances to adapters directly (no facade).
- **Not included on purpose**: DI frameworks, mock generators, hot-reload - the repo is built for agents and humans to extend predictably.
