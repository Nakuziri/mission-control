-- Create the work_registries table to serve as the mission backbone
CREATE TABLE IF NOT EXISTS work_registries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id TEXT UNIQUE NOT NULL,
    mission_name TEXT NOT NULL,
    description TEXT,
    epic_id TEXT,
    milestone_ids TEXT[], -- Array of IDs
    linear_url TEXT,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Ensure agent_id is unique and indexed for fast lookups
CREATE UNIQUE INDEX IF NOT EXISTS idx_agent_id ON work_registries(agent_id);
