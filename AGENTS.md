# AGENTS.md

Hexagonal-architecture **Go boilerplate**, built to be developed *with* AI agents.
Not an AI application — "AI-ready" = ready for AI-assisted development.

## Where the rules live (read them all before working)
- **Canonical (source of truth):** [`scripts/rules/`](scripts/rules/README.md)
- **Claude Code:** `.claude/rules/` (auto-loaded)
- **Cursor:** `.cursor/rules/`
- **Codex / Antigravity / Kiro:** read `scripts/rules/` directly — this file stays minimal by design.

## Non-negotiables (details + everything else in `rules/`)
1. Follow the architecture boundaries — domain imports nothing; only ports are shared across the wire. (`rules/02`).
2. Copy the canonical `task` slice for every new feature.
3. Finish only when `make test && make lint && make arch` pass.
4. Conventional commits: `feat(scope): short summary`.

**Keep this file and `CLAUDE.md` minimal.** Edit rules only in `scripts/rules/`, then run `make rules`.
