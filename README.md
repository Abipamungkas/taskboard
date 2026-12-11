# Taskboard

A small full-stack project: a **Go REST API** (standard library only) and a **React + TypeScript** kanban frontend.

```
api/   Go 1.22 service: net/http, method-based routing, mutex-guarded store, JSON-file persistence
web/   React + TypeScript + Vite frontend (proxies /api to the Go server)
```

## API
| Method | Path | Description |
|---|---|---|
| GET | `/api/health` | Health check |
| GET | `/api/tasks` | List tasks |
| POST | `/api/tasks` | Create a task `{"title": "..."}` |
| PATCH | `/api/tasks/{id}` | Update `title` and/or `status` (`todo`, `doing`, `done`) |
| DELETE | `/api/tasks/{id}` | Delete a task |

Input is validated (empty or over-long titles, unknown JSON fields, invalid status or id) and request bodies are size-limited. Writes go to a temp file and are renamed, so a crash cannot leave a half-written file.

## Run it
```bash
# terminal 1: API (env: ADDR=:8080, DATA_FILE=tasks.json)
cd api && go run .

# terminal 2: frontend
cd web && npm install && npm run dev    # http://localhost:5173
```

## Demo data
On first start (empty store) the API seeds 10 sample tasks across all three columns. Set `SEED=off` to disable. Existing data is never overwritten.

## Tests
```bash
cd api && go test -race ./...     # handlers, validation, persistence, seeding, concurrent writes
cd web && npm test                # API client and column logic (Vitest)
```

> On some newer macOS versions, Go 1.22.0 test binaries abort with `missing LC_UUID`. Upgrading Go fixes it; as a workaround use `go test -ldflags=-linkmode=external ./...`.
