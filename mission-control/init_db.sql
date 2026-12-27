CREATE TABLE IF NOT EXISTS agent_status (
    agent_id TEXT PRIMARY KEY,
    status TEXT,
    progress INT,
    updated_at TIMESTAMP WITH TIME ZONE
);
