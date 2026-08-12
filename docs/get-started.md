# Tutorial: Get started with the boilerplate

In this tutorial we will start the service, create and manage a task through the
HTTP API, run the test suite, and locate the canonical feature slice you will
copy for your own features.

When you finish, you will have:

- a running service on `:8080`,
- hands-on experience with every task endpoint,
- a mental map of where each architectural layer lives.

> This is a **tutorial** — it teaches by doing, step by step. For the *why*
> behind the architecture, read [architecture.md](architecture.md) afterwards.

## What you'll need

- **Go 1.26 or newer**
- **make**
- **curl**
- a second terminal (you'll leave the server running in one)

That's all. The service runs on an **in-memory store by default**, so there is
no database to stand up for this tutorial.

## 1. Start the service

From the repository root:

```bash
make run
```

`make run` builds the binary and starts it. You'll see a log line saying the
service is using the **in-memory store**, and another saying the HTTP server is
listening on `:8080`.

```text
... using in-memory store (set database.password in config.yaml for postgres)
... http server listening addr=:8080
```

Leave this terminal running. **Open a second terminal** for the rest of the
tutorial.

## 2. Check that it's alive

```bash
curl localhost:8080/healthz
```

The output should look like:

```json
{"status":"ok","time":"2026-08-12T12:00:00Z"}
```

The service is up. (There is also a `GET /readyz` endpoint that pings the
backing store.)

## 3. Create your first task

```bash
curl -s -X POST localhost:8080/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Write the README","description":"my first task"}'
```

You should get a `201 Created` with the full task:

```json
{
  "id": "b5e2f9a0-1c3d-4e5f-8a2b-9c1e4d7f0a33",
  "title": "Write the README",
  "description": "my first task",
  "status": "TODO",
  "due_at": null,
  "created_at": "2026-08-12T12:00:00Z",
  "updated_at": "2026-08-12T12:00:00Z"
}
```

Notice that:

- the `id` is **generated for you** (your value will differ — copy it for the
  next steps),
- a new task starts in status `TODO`,
- `due_at` is `null` because we didn't send one.

> In the commands below, replace `YOUR_TASK_ID` with the `id` you just received.

## 4. List and read tasks

List every task:

```bash
curl -s localhost:8080/v1/tasks
```

```json
{"tasks":[ { ...the task you just created... } ]}
```

Read a single task by id:

```bash
curl -s localhost:8080/v1/tasks/YOUR_TASK_ID
```

You can also filter the list by status:

```bash
curl -s 'localhost:8080/v1/tasks?status=TODO'
```

## 5. Move the task through its lifecycle

A task follows the transition `TODO → IN_PROGRESS → DONE`, and `DONE` is
terminal. Advance it one step:

```bash
curl -s -X POST localhost:8080/v1/tasks/YOUR_TASK_ID/status \
  -H 'Content-Type: application/json' \
  -d '{"status":"IN_PROGRESS"}'
```

The response echoes the task, now with `"status":"IN_PROGRESS"`. Finish it:

```bash
curl -s -X POST localhost:8080/v1/tasks/YOUR_TASK_ID/status \
  -H 'Content-Type: application/json' \
  -d '{"status":"DONE"}'
```

Now try to move a `DONE` task backwards:

```bash
curl -s -o /dev/null -w '%{http_code}\n' -X POST localhost:8080/v1/tasks/YOUR_TASK_ID/status \
  -H 'Content-Type: application/json' \
  -d '{"status":"IN_PROGRESS"}'
```

```text
409
```

Notice that the **business rule is enforced**: `DONE → IN_PROGRESS` is illegal,
so the service returns `409 Conflict`. That rule lives in the domain core, not
in the HTTP layer — we'll see exactly where in step 8.

## 6. Explore the generated API docs

With the server still running, open this in a browser:

```text
http://localhost:8080/swagger/
```

You'll see the Swagger UI generated from the handlers. Every endpoint you just
called is documented there, including request and response shapes.

## 7. Run the tests

The service works end to end. Now run the test suite — in a terminal (you can
stop the server first with `Ctrl-C`):

```bash
make test
```

All tests pass, with the race detector enabled (`go test -race ./...`).

## 8. Tour the layout

Open these files in your editor and follow the path a single feature takes
through the architecture. We'll trace **creating a task**.

**The composition root** — [`main.go`](../main.go)

Everything is wired here by hand: the store, the use cases, and the HTTP server.
Find the line that builds the create-task use case:

```go
createTaskUC := taskUC.NewCreateTaskUsecase(store, eventPublisher, newID)
```

The use case is then handed to the HTTP handler. This is the only place that
knows about concrete implementations.

**The domain** — [`internal/domain/task.go`](../internal/domain/task.go)

The `Task` entity and its rules live here. This file imports **nothing outside
the standard library**. The lifecycle rule you hit in step 5 (`DONE` is
terminal) is defined in this package.

**The ports** — the core's sockets to the outside world:

- *Driver port* (what the outside world may call):
  [`internal/application/ports/driver/usecases/task/create_task.go`](../internal/application/ports/driver/usecases/task/create_task.go)
  — an interface named `TaskCreator`.
- *Driven port* (what the core needs):
  [`internal/application/ports/driven/repositories/task_repository.go`](../internal/application/ports/driven/repositories/task_repository.go)
  — the `TaskRepository` interface.

**The use case** —
[`internal/application/usecases/task/create_task.go`](../internal/application/usecases/task/create_task.go)

This is the "do stuff" layer. It depends only on ports and domain — never on
HTTP or a database.

**The HTTP adapter** —
[`internal/adapters/http/task/handler.go`](../internal/adapters/http/task/handler.go)

Notice that the handler stores **driver ports**, not concrete use cases:

```go
createTask driver.TaskCreator
```

It translates HTTP into a call on `TaskCreator` and maps the result back. It has
no idea *how* the task is created or where it is stored.

**The storage adapter** —
[`internal/adapters/repositories/memory/store.go`](../internal/adapters/repositories/memory/store.go)

This implements the *driven* port `TaskRepository`. Swap this file for the
Postgres implementation (`internal/adapters/repositories/postgres/tasks.go`) and
nothing in the core changes. That is the whole point of the hexagonal boundary.

## What you accomplished

You started the boilerplate, exercised every task endpoint, confirmed that the
domain enforces its own rules, ran the test suite, and traced one feature
(domain → ports → use case → adapters) all the way through the codebase. You now
know exactly which slice to copy when adding your own feature.

## Where to go next

- **[architecture.md](architecture.md)** — the *why*: layers, dependency rules,
  and the canonical-slice checklist.
- **[04-testing.md](../scripts/rules/04-testing.md)** — testing conventions:
  how this codebase writes and organizes tests.
- **[migrations.md](migrations.md)** — how to switch from the in-memory store to
  PostgreSQL.
- **Add your own feature slice** — copy the `task` slice end to end (a new
  domain entity → driven/driver ports → use cases → adapters → wire in
  `main.go`). See [add-a-feature-slice.md](add-a-feature-slice.md).
