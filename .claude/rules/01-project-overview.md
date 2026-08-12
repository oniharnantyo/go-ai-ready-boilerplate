---
description: "Project identity, stack, and what AI-ready means in this repo"
---
# Rule: Project Overview

## What this project is
- A **Go boilerplate** using **hexagonal architecture** (ports & adapters).
- The repository is **AI-ready**: built to be developed *with* AI agents (Claude Code, Cursor, Codex, Antigravity, Kiro, ...).
- It is **NOT** an AI/LLM application. Keep it that way: no AI plumbing unless explicitly requested by the human.

## Stack (change only with the human's explicit approval)
- Go 1.26+
- **urfave/cli/v3** (`urfave/cli/v3`) for CLI commands and subcommands
- **Echo v4** (`labstack/echo`) for the HTTP driver adapter
- `log/slog` for structured logging
- `jackc/pgx/v5` + `huandu/go-sqlbuilder` for PostgreSQL (repository adapter; in-memory is the default)
- `gopkg.in/yaml.v3` for YAML configuration (`config.yaml`)
- `golangci-lint` + `go-arch-lint` for machine-checked code quality and architecture
- Minimal dependencies on purpose (see 05-coding-standards.md)

## Layout at a glance
| Path | Responsibility |
|---|---|
| `main.go` | entry point, CLI commands (urfave/cli/v3), manual dependency wiring (DI) |
| `config/` | configuration loader (`config.yaml` + env overrides) |
| `internal/domain/` | business entities - one file per aggregate - pure, zero deps |
| `internal/application/ports/driver/usecases/` | **driver ports**: capabilities the outside world may call (usecases) |
| `internal/application/ports/driven/repositories/` | **driven ports**: what the core needs from the outside world (repositories) |
| `internal/application/usecases/` | use case implementations grouped per domain (`task/`, `audit/`) |
| `internal/adapters/http/` | **HTTP adapter**: REST API endpoints, middleware, error mapping (Echo) |
| `internal/adapters/repositories/` | **storage repositories**: implementations of persistence driven ports (memory, postgres) |
| `pkg/` | genuinely small shared utilities (logger, id) |

## The canonical pattern
Every new feature copies the shape of **the task slice** (domain -> driver/driven ports -> use cases -> adapters -> tests). When a new slice lands, extend `docs/architecture.md` so the next agent can copy *that* slice.
