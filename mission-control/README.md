# Mission Control backend

Go/Gin service that owns the Mission Control registry, durable PostgreSQL projection/event log, and SSE stream consumed by the React frontend.

## Endpoints

- `POST /register` — idempotent session registration/reconciliation.
- `POST /pulse` — partial progress, context, metadata, milestone, and ticket updates. Requires `event_id` when PostgreSQL persistence is enabled.
- `GET /registries` — current mission projections.
- `GET /events` — SSE snapshots for the frontend.

Registration preserves existing mission context on resume. Use `POST /pulse` for intentional partial updates.

## Persistence

The service creates/updates `mission_runs` and `mission_events` on startup through `internal/store`. The `migrations/` directory documents the schema history and current tables; `EnsureSchema` remains the executable bootstrap so a fresh Compose database is self-initializing.

Run locally:

```bash
go test ./...
docker compose -f ../docker-compose.yml up --build
```
