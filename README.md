# Mission Control

Mission Control is a local agent-operations console. It tracks one durable run per orchestrating agent session, receives contract-shaped updates from agent hooks, persists the current projection and event log in PostgreSQL, and streams the current registry to a React UI over SSE.

## Repository layout

| Path | Purpose |
| --- | --- |
| `frontend/` | React + TypeScript + Vite mission overview UI, including the animated drawer, milestone/ticket disclosure, status states, and session workspace path. |
| `mission-control/` | Go/Gin backend, contracts, registry, PostgreSQL store, SSE endpoint, and schema documentation. |
| `mission-control/migrations/` | Versioned SQL documentation for the database shape. Runtime schema bootstrap is idempotent in `internal/store`. |
| `agent-client/` | Agent-agnostic Python `missionctl` client and Claude lifecycle hook adapter. |
| `mission-control-plugin/` | Separate Claude user plugin that invokes `missionctl`; it does not modify `agent-kit`. |
| `docker-compose.yml` | Local development stack: PostgreSQL, backend on `8080`, frontend on `3000`. |
| `docker-compose.unraid.yml` | Unraid deployment stack: PostgreSQL, backend on `18080`, frontend on `13000`. |

## Data flow

```text
Agent lifecycle hook
  → missionctl register/update/context
  → POST /register or POST /pulse
  → PostgreSQL mission_runs + mission_events
  → GET /events (SSE)
  → React mission overview
```

Registration is idempotent by default. Resume/startup registration preserves existing progress, Linear context, metadata, and milestones. Use `missionctl update` for progress/activity and `missionctl context` for partial or bulk mission-detail updates.

## Local development

```bash
docker compose up --build
```

Open `http://localhost:3000`.

Backend checks:

```bash
cd mission-control
go test ./...
```

Frontend checks:

```bash
cd frontend
npm install
npm run build
```

## Agent client

```bash
cd agent-client
pip install -e .
export MISSION_CONTROL_URL=http://localhost:8080
missionctl update --run-id run-123 --progress 40 --current-task "Wiring the API"
missionctl context --run-id run-123 --linear-url https://linear.app/example/ENG-123
```

The Claude plugin is intentionally separate from `agent-kit`. See [`mission-control-plugin/README.md`](mission-control-plugin/README.md) for the orchestrator/subagent model and hook configuration.

## Unraid deployment

The production-style stack uses the repository's Unraid compose file:

```bash
docker compose -f docker-compose.unraid.yml up -d --build
```

On the current Unraid host, the Compose Manager project is named `mission-control` and uses the runtime project identity `mission-control-unraid`. The deployed UI is exposed on port `13000`; the API is exposed on port `18080`.

Do not commit `frontend/.env`, build output, `node_modules`, Python caches, or compiled Go binaries. Use [`frontend/.env.example`](frontend/.env.example) for local API configuration.
