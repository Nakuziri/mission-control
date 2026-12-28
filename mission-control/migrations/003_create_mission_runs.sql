-- Durable Mission Control projection and idempotent inbound event log.
-- The backend applies this shape idempotently at startup in internal/store.
CREATE TABLE IF NOT EXISTS mission_runs (
    mission_id TEXT PRIMARY KEY,
    agent_id TEXT NOT NULL,
    agent_type TEXT NOT NULL DEFAULT '',
    run_id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'registered',
    progress DOUBLE PRECISION NOT NULL DEFAULT 0,
    current_task TEXT NOT NULL DEFAULT '',
    blocker_msg TEXT NOT NULL DEFAULT '',
    epic_id TEXT NOT NULL DEFAULT '',
    milestone_id TEXT NOT NULL DEFAULT '',
    linear_url TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    milestones JSONB NOT NULL DEFAULT '[]'::jsonb,
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS mission_events (
    event_id TEXT PRIMARY KEY,
    mission_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    sequence BIGINT NOT NULL DEFAULT 0,
    payload JSONB NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (mission_id, sequence)
);
