# How to start a project from this boilerplate

This guide shows you how to turn this repository into your own project —
rebranded, configured, and wired so an AI agent picks up your conventions
automatically. It is for someone who has decided to use the boilerplate and
wants it ready for AI-assisted development.

If you instead want to understand *why* the repo is built this way, read
[what "AI-ready" means](ai-ready.md). To just run the example service, see the
[get-started tutorial](get-started.md).

## What you need

- **Go 1.26 or newer**
- **git**, **make**
- an AI agent you develop with (Claude Code, Cursor, Codex, Antigravity, Kiro, …)

## 1. Copy the repo

Make your own copy and enter it:

```bash
git clone <your-fork-url> my-service
cd my-service
```

If you used GitHub's *Use this template*, clone the resulting repo the same way.

## 2. Rename the Go module

The boilerplate's module path is
`github.com/oniharnantyo/go-ai-ready-boilerplate`. Replace it with your own
everywhere it is imported, then update `go.mod`:

```bash
# macOS (BSD sed). On Linux, drop the '' after -i.
find . -type f -name '*.go' -exec sed -i '' \
  's|github.com/oniharnantyo/go-ai-ready-boilerplate|github.com/you/my-service|g' {} +
go mod edit -module github.com/you/my-service
go mod tidy
```

Confirm it compiles:

```bash
go build ./...
```

Optionally also rename the CLI app name in `main.go` (`Name: "app"`) and the
build output in the Makefile (`build: ... -o bin/api`) to match your service.

## 3. Configure the service

Edit [`config.yaml`](../config.yaml):

- `http_addr` — the port to listen on (default `:8080`).
- `database.postgres` — set a `password` to switch from the in-memory store to
  PostgreSQL. Leave it empty to keep the zero-config in-memory store while
  developing.

For Postgres setup and migrations, see [migrations.md](migrations.md).

## 4. Keep or remove the example slice

The `task` and `audit` slices are a working reference, not a dependency. Choose:

- **Keep them** while you learn the pattern — they are the canonical example to
  copy (see [add-a-feature-slice.md](add-a-feature-slice.md)).
- **Remove them** once you have your own slice: delete `internal/domain/task.go`
  and `audit_log.go`, their ports, use cases, adapters, and the wiring in
  `main.go`, then `go build ./...` until it compiles.

## 5. Point your AI agent at the rules

This is the "AI-ready" part. The rules that keep an agent on-rails already live
in the repo — your agent just needs to see them:

- **Claude Code** — `.claude/rules/*.md` is auto-loaded. Open the repo and work;
  no setup.
- **Cursor** — `.cursor/rules/*.mdc` is auto-loaded (always-on). Open the repo.
- **Codex, Antigravity, Kiro, or any other agent** — they read
  [`AGENTS.md`](../AGENTS.md), which points at the rule source in
  [`scripts/rules/`](../scripts/rules/). Point the agent at `AGENTS.md`.

Every agent should start from `AGENTS.md`. It is intentionally short — the full
rules live in `scripts/rules/`.

## 6. Edit the rules for your project

Rules have **one source of truth**: the Markdown files in
[`scripts/rules/`](../scripts/rules/README.md). Edit those, then regenerate the
per-harness copies:

```bash
# edit a rule, e.g. the project overview
$EDITOR scripts/rules/01-project-overview.md

# regenerate .claude/rules/*.md and .cursor/rules/*.mdc
make rules
```

Never edit `.claude/rules/` or `.cursor/rules/` by hand — they are generated.
Commit the `scripts/rules/` source together with the regenerated copies in the
same change.

To add a brand-new rule: create `scripts/rules/<name>.md`, add a line to the
`SECTIONS` array in `scripts/rules/sync-rules.sh`, and run `make rules`.

## 7. Verify the setup

Install the dev tools and run the gates:

```bash
make bootstrap   # golangci-lint + go-arch-lint
make test        # go test -race ./...
make run         # build + start on :8080
curl localhost:8080/healthz
```

`{"status":"ok"}` means the service is up and your wiring is intact.

## 8. Build your first feature

Copy the canonical slice to add your first real aggregate — see
[add-a-feature-slice.md](add-a-feature-slice.md).

## Summary

You have renamed the module, configured the service, decided on the example
slice, made your AI agent rules-aware, and learned where the rule source lives.
The project is now yours and AI-ready.
