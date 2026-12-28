-- Add metadata fields to agent_status
ALTER TABLE agent_status ADD COLUMN description TEXT;
ALTER TABLE agent_status ADD COLUMN epic_id TEXT;
ALTER TABLE agent_status ADD COLUMN milestone_id TEXT;
ALTER TABLE agent_status ADD COLUMN linear_url TEXT;
