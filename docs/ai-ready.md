# What "AI-ready" means

This repository is described as an *AI-ready* Go boilerplate. That phrase means
something specific, and it is not what it usually sounds like.

## Not an AI application

"AI-ready" does **not** mean the service calls a language model, embeds
vectors, or ships any AI plumbing. It is a plain Go service — hexagonal
architecture, a task API, a Postgres option. Read it as *ready to be developed
with* AI agents (Claude Code, Cursor, Codex, Antigravity, Kiro, …), not
*ready to run* AI features. Keeping that distinction matters: if AI tooling
creeps into the service code without an explicit decision, the boilerplate has
lost its purpose.

## The problem it solves

An AI agent is only as useful as the context it has. Drop an agent into an
unfamiliar repo and it will guess at conventions — where layers go, how errors
are returned, how to commit, what "done" means. Sometimes it guesses right;
often it does not, and the human spends more time correcting it than the work
saved.

This repo's bet is that **the conventions are worth stating once, explicitly,
and feeding to every agent automatically** — so the agent starts each task
already knowing the rules, instead of inferring them from the code.

## Rules with a single source of truth

Every convention lives as Markdown in one place:
[`scripts/rules/`](../scripts/rules/). Nine files cover the project identity,
the architecture, the workflow, testing, coding standards, commits,
documentation, mandatory test frameworks, and behavioural guidelines for the
agent itself.

That source is **authoritative but not directly loaded** by most agents. Instead
a tiny script, run via `make rules`, converts each file into the format a given
harness expects:

- **Claude Code** reads `.claude/rules/*.md` — the source with a `description`
  frontmatter block.
- **Cursor** reads `.cursor/rules/*.mdc` — the same content with Cursor's
  `alwaysApply: true` frontmatter.

The reason for the indirection is that agents disagree about *how* to load
rules, but agree about none of the details. Writing the rules once and
generating the per-harness copies means a convention change is made in one file
and reaches every agent on the next `make rules` — there is no second copy to
drift.

## Why the entry files stay minimal

[`AGENTS.md`](../AGENTS.md) and [`CLAUDE.md`](../CLAUDE.md) are deliberately
short — a few pointers and a handful of non-negotiables. They are *entry halls*,
not the rulebook. If the full rules were duplicated into them, they would
inevitably drift from `scripts/rules/`, and an agent reading the entry file
would see stale rules. Keeping them minimal forces every agent back to the
single source.

For harnesses with no native rule format — Codex, Antigravity, Kiro, or a future
tool — `AGENTS.md` is the universal fallback: it names the conventions briefly
and points at `scripts/rules/` for the detail.

## Guardrails, not just guidance

Telling an agent the rules is one thing; trusting it to follow them is another.
Two checks turn the rules into something the agent cannot quietly ignore:

- **`make arch`** encodes the hexagonal boundaries in `.go-arch-lint.yml` and
  fails when a layer imports the wrong direction — e.g. a domain file reaching
  into a database driver, or a use case importing the HTTP framework. Because
  the check is by path pattern, it covers new code automatically.
- **`make test`** (with the race detector) and the testing standards in
  `scripts/rules/08-testing-standards.md` keep the agent honest about coverage:
  a change without tests is not finished.

The combination is the point. Rules give the agent *context*; the checks give
the human *confidence* that the context was respected. An agent that ignores a
written rule still cannot ship if the boundary check or the tests fail.

## The canonical slice as a shared template

Beyond rules and checks, the repo offers the `task` slice as a concrete example
of a complete feature: domain, ports, use cases, adapters, tests. Rather than
each agent (or human) reinventing the shape of a feature, everyone copies the
same one. That shared template is what keeps features vertically coherent as the
service grows.

## Putting it together

"AI-ready" is the sum of three choices: **state the conventions once**
(`scripts/rules/`), **propagate them to every agent** (`make rules`), and
**enforce them mechanically** (`make arch`, `make test`). The payoff is that an
agent working in this repo starts with the rules, works within the boundaries,
and copies a known-good pattern — so the human reviews intent rather than
policing convention.
