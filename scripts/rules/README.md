# Rules — canonical source of truth

Every rule for **all agent harnesses** lives in this directory (9 files):

| File | Covers |
|---|---|
| 01-project-overview.md | identity, stack, what AI-ready means here |
| 02-architecture.md | hexagonal boundaries, layer rules, slice pattern |
| 03-workflow.md | the change procedure, pre- and post-conditions |
| 04-testing.md | test conventions, no-test=incomplete |
| 05-coding-standards.md | Go style: gofmt, naming, types/files, errors, context |
| 06-commit-protocol.md | conventional commits & commit hygiene |
| 07-documentation.md | doc rules; AGENTS.md/CLAUDE.md stay minimal |
| 08-testing-standards.md | mandatory testing framework: testify/suite + mockery mocks |
| karpathy-guidelines.md | behavioral guidelines: think first, simple, surgical |

**Edit workflow:** edit only `rules/*.md`, then run:

    make rules      # regenerates .claude/rules/*.md and .cursor/rules/*.mdc

Never edit derived copies by hand. `AGENTS.md` and `CLAUDE.md` are minimal pointers and must stay minimal.
