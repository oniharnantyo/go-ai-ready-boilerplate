#!/usr/bin/env bash
# Regenerates per-harness rule files from the canonical scripts/rules/ directory.
# Usage: make rules   (or run this file directly)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SRC="$ROOT/scripts/rules"
CLAUDE_DIR="$ROOT/.claude/rules"
CURSOR_DIR="$ROOT/.cursor/rules"

mkdir -p "$CLAUDE_DIR" "$CURSOR_DIR"

# "file-name|one-line description for frontmatter"
SECTIONS=(
  "01-project-overview|Project identity, stack, and what AI-ready means in this repo"
  "02-architecture|Hexagonal architecture: layer boundaries and dependency direction"
  "03-workflow|How to make, verify, and finish a change"
  "04-testing|Testing conventions and coverage expectations"
  "05-coding-standards|Go coding standards: formatting, naming, errors, DB, context"
  "06-commit-protocol|Conventional commits and commit hygiene"
  "07-documentation|Documentation rules; AGENTS.md and CLAUDE.md stay minimal"
  "08-testing-standards|Mandatory testing framework: testify/suite + mockery-generated mocks"
  "karpathy-guidelines|Karpathy behavioral guidelines: think first, stay simple, surgical changes"
)

for section in "${SECTIONS[@]}"; do
  name="${section%%|*}"
  desc="${section#*|}"
  src="$SRC/$name.md"
  [[ -f "$src" ]] || { echo "ERROR: missing $src" >&2; exit 1; }

  # Claude Code rules (.md with frontmatter)
  {
    printf -- '---\ndescription: "%s"\n---\n' "$desc"
    cat "$src"
  } > "$CLAUDE_DIR/$name.md"

  # Cursor rules (.mdc with frontmatter, alwaysApply)
  {
    printf -- '---\ndescription: "%s"\nglobs:\nalwaysApply: true\n---\n' "$desc"
    cat "$src"
  } > "$CURSOR_DIR/$name.mdc"

  echo "synced $name"
done

echo "OK: rules synced to .claude/rules/ and .cursor/rules/"
echo "Note: AGENTS.md and CLAUDE.md stay minimal pointers by design."
