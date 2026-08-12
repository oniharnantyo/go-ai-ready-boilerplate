# How to add a feature slice

This guide shows you how to add a new aggregate end to end — domain, ports, use
case, storage, HTTP, and wiring — by copying the canonical slice.

It assumes you have already worked through the
[get-started tutorial](get-started.md) and know where each layer lives. We will
add a small `Note` aggregate (a title and a body, with create + list). The same
steps apply to any aggregate; rename as you go.

> The two reference slices to keep open while you read this:
> [`task`](../internal/domain/task.go) (full: events, state machine, Postgres)
> and [`audit_log`](../internal/domain/audit_log.go) (minimal). This guide
> mirrors `audit_log` because it is the smallest complete vertical.

## The slice at a glance

A slice is one file per layer. Create them in this order — each depends on the
one above it:

| # | File | Layer | Reference to copy |
|---|---|---|---|
| 1 | `internal/domain/note.go` | domain entity | [`audit_log.go`](../internal/domain/audit_log.go) |
| 2 | `internal/application/ports/driven/repositories/note_repository.go` | driven port | [`audit_log_repository.go`](../internal/application/ports/driven/repositories/audit_log_repository.go) |
| 3 | `internal/application/ports/driver/usecases/note/create_note.go` | driver port | [`create_task.go`](../internal/application/ports/driver/usecases/task/create_task.go) |
| 4 | `internal/application/usecases/note/create_note.go` | use case | [`record_audit_log.go`](../internal/application/usecases/audit/record_audit_log.go) |
| 5 | `internal/adapters/repositories/memory/notes.go` | storage adapter | [`audit_logs.go`](../internal/adapters/repositories/memory/audit_logs.go) |
| 6 | `internal/adapters/http/note/handler.go` + `dto.go` | HTTP adapter | [`audit/handler.go`](../internal/adapters/http/audit/handler.go) |
| 7 | `main.go` + `internal/adapters/http/server.go` | wiring | see step 7 |

Add tests next to each file (see the [testing conventions](../scripts/rules/04-testing.md)).

## 1. The domain entity

All aggregates are **files in the single `domain` package** — they share
`domain.ID` and the unexported `validateID`. Do not create a package per
aggregate.

`internal/domain/note.go`:

```go
package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrNoteTitleEmpty = errors.New("note title must not be empty")

// Note is an immutable recorded note.
type Note struct {
	ID        ID
	Title     string
	Body      string
	CreatedAt time.Time
}

// NewNote creates a validated Note.
func NewNote(id ID, title, body string, now time.Time) (Note, error) {
	if err := validateID(id); err != nil {
		return Note{}, err
	}
	if strings.TrimSpace(title) == "" {
		return Note{}, ErrNoteTitleEmpty
	}
	return Note{
		ID:        id,
		Title:     strings.TrimSpace(title),
		Body:      strings.TrimSpace(body),
		CreatedAt: now.UTC(),
	}, nil
}
```

Rule: this file imports **only the standard library**. If you need a third-party
import here, it belongs in a port or adapter, not in the domain.

## 2. The driven port (what the core needs)

`internal/application/ports/driven/repositories/note_repository.go`:

```go
package repositories

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// NoteRepository is the driven port for note persistence.
type NoteRepository interface {
	Create(ctx context.Context, n domain.Note) error
	List(ctx context.Context) ([]domain.Note, error)
}
```

Return `domain.ErrNotFound` (or a note-specific error) when a record is missing;
the HTTP adapter will map it. Keep the interface small — add methods only as the
core actually needs them.

## 3. The driver port (what the outside world may call)

One behavior-named interface per capability. `NoteCreator` lives in its own
package `note` under `ports/driver/usecases`.

`internal/application/ports/driver/usecases/note/create_note.go`:

```go
package note

import (
	"context"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// NoteCreator is the driver port for creating a note.
type NoteCreator interface {
	CreateNote(ctx context.Context, in CreateNoteInput) (domain.Note, error)
}

// CreateNoteInput is the port-level input of CreateNote.
type CreateNoteInput struct {
	Title string
	Body  string
}
```

Need a list capability? Add `note/list_notes.go` with a `NoteLister` interface —
same shape, one file per capability (see `task/list_tasks.go`).

## 4. The use case

`internal/application/usecases/note/create_note.go` — a standalone struct whose
constructor **returns the driver port interface** (not the concrete struct):

```go
package note

import (
	"context"
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/note"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

type CreateNoteUsecase struct {
	repo repositories.NoteRepository
	id   func() domain.ID
	now  func() time.Time
}

// NewCreateNoteUsecase returns the driver.NoteCreator port.
func NewCreateNoteUsecase(repo repositories.NoteRepository, newID func() domain.ID) driver.NoteCreator {
	return &CreateNoteUsecase{repo: repo, id: newID, now: time.Now}
}

func (u *CreateNoteUsecase) CreateNote(ctx context.Context, in driver.CreateNoteInput) (domain.Note, error) {
	now := u.now()
	n, err := domain.NewNote(u.id(), in.Title, in.Body, now)
	if err != nil {
		return domain.Note{}, err
	}
	if err := u.repo.Create(ctx, n); err != nil {
		return domain.Note{}, err
	}
	return n, nil
}
```

Inject `id` and `now` as functions so tests are deterministic — the composition
root supplies the real implementations. This layer imports **ports, domain, and
`pkg` only** — never a database driver or Echo.

> Need to publish a domain event when a note is created? Add an
> `events.NoteEventPublisher` driven port and inject it, exactly as
> [`create_task.go`](../internal/application/usecases/task/create_task.go) injects
> `events.TaskEventPublisher`. Skip it if you don't need it yet.

## 5. The storage adapter

`internal/adapters/repositories/memory/notes.go` — implements the driven port,
constructor returns the interface:

```go
package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

type noteStore struct {
	mu    sync.RWMutex
	notes map[domain.ID]domain.Note
}

// NewNoteRepository returns an in-memory repositories.NoteRepository.
func NewNoteRepository() repositories.NoteRepository {
	return &noteStore{notes: make(map[domain.ID]domain.Note)}
}

func (s *noteStore) Create(_ context.Context, n domain.Note) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notes[n.ID] = n
	return nil
}

func (s *noteStore) List(_ context.Context) ([]domain.Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Note, 0, len(s.notes))
	for _, n := range s.notes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
```

For Postgres, add `internal/adapters/repositories/postgres/notes.go` the same way
(see `postgres/tasks.go`). `main.go` decides which one to construct.

## 6. The HTTP adapter

`internal/adapters/http/note/dto.go`:

```go
package note

import (
	"time"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

type createNoteRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type noteResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

func newNoteResponse(n domain.Note) noteResponse {
	return noteResponse{ID: string(n.ID), Title: n.Title, Body: n.Body, CreatedAt: n.CreatedAt}
}

type listNotesResponse struct {
	Notes []noteResponse `json:"notes"`
}
```

`internal/adapters/http/note/handler.go` — the handler holds **driver ports**,
never concrete use cases:

```go
package note

import (
	"net/http"

	"github.com/labstack/echo/v4"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/note"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

type Handler struct {
	createNote driver.NoteCreator
	listNotes  driver.NoteLister // add this port the same way as NoteCreator
}

func NewHandler(createNote driver.NoteCreator, listNotes driver.NoteLister) *Handler {
	return &Handler{createNote: createNote, listNotes: listNotes}
}

func (h *Handler) RegisterRoutes(g *echo.Group) {
	g.POST("", h.create)
	g.GET("", h.list)
}

func (h *Handler) create(c echo.Context) error {
	var req createNoteRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
	}
	n, err := h.createNote.CreateNote(c.Request().Context(), driver.CreateNoteInput{Title: req.Title, Body: req.Body})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, newNoteResponse(n))
}

func (h *Handler) list(c echo.Context) error {
	items, err := h.listNotes.ListNotes(c.Request().Context())
	if err != nil {
		return err
	}
	resp := listNotesResponse{Notes: make([]noteResponse, 0, len(items))}
	for _, n := range items {
		resp.Notes = append(resp.Notes, newNoteResponse(n))
	}
	return c.JSON(http.StatusOK, resp)
}
```

For the uniform error envelope and `422` mapping, follow
[`task/handler.go`](../internal/adapters/http/task/handler.go) and the shared
error handler in [`http/errors.go`](../internal/adapters/http/errors.go) rather
than the inline `BadRequest` shown above.

## 7. Wire it in

Two edits, both small.

In `internal/adapters/http/server.go`, add a `notes` field, a constructor
parameter, and a route group:

```go
type Server struct {
	tasks  *task.Handler
	audit  *audit.Handler
	notes  *note.Handler   // add
	health *health.Handler
	origins string
}

func NewServer(tasks *task.Handler, audit *audit.Handler, notes *note.Handler, health *health.Handler, allowedOrigins string) *Server {
	return &Server{tasks: tasks, audit: audit, notes: notes, health: health, origins: allowedOrigins}
}

func (s *Server) routes(e *echo.Echo) {
	s.health.RegisterRoutes(e)
	s.tasks.RegisterRoutes(e.Group("/v1/tasks"))
	s.audit.RegisterRoutes(e.Group("/v1/audit-logs"))
	s.notes.RegisterRoutes(e.Group("/v1/notes"))   // add
	e.GET("/swagger/*", echoSwagger.WrapHandler)
}
```

Add the `note` import to `server.go` (`internal/adapters/http/note`).

Then in [`main.go`](../main.go), build the storage, use case, and handler, and
pass them to `NewServer`. Next to the existing audit/task wiring:

```go
noteRepo := memory.NewNoteRepository()
createNoteUC := noteUC.NewCreateNoteUsecase(noteRepo, newID)
listNotesUC := noteUC.NewListNotesUsecase(noteRepo)
notes := note.NewHandler(createNoteUC, listNotesUC)

server := http.NewServer(tasks, auditHandler, notes, health.NewHandler(store), cfg.CORSOrigins)
```

Add the imports `noteUC "...usecases/note"` and `note "...http/note"`.

## 8. Run it and check the boundaries

Start the service and create a note:

```bash
make run
curl -s -X POST localhost:8080/v1/notes -H 'Content-Type: application/json' -d '{"title":"hello","body":"my first note"}'
curl -s localhost:8080/v1/notes
```

Then, before you finish, run the three gates:

```bash
make arch   # hexagonal boundaries — see below
make test   # go test -race ./...
make lint   # golangci-lint
```

`make arch` is the one that matters most. `go-arch-lint` matches components by
**path glob** (`internal/domain/**`, `internal/application/usecases/**`, …), so
your new packages are covered automatically — **you do not edit
`.go-arch-lint.yml`.** Follow the layering above and `make arch` passes; if a
file crosses a boundary (a use case importing Echo, a domain file importing a
port), it fails and names the offending import, file, and line exactly.

## Reference

- Full slice (events, state machine, Postgres): [`task`](../internal/domain/task.go).
- Minimal slice (what this guide mirrors): [`audit_log`](../internal/domain/audit_log.go).
- Layering rules and the canonical-slice checklist: [architecture.md](architecture.md).
- Testing conventions: [04-testing.md](../scripts/rules/04-testing.md).
