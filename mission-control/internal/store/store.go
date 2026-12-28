package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"mission-control/internal/models"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) EnsureSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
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
ALTER TABLE mission_runs ADD COLUMN IF NOT EXISTS milestones JSONB NOT NULL DEFAULT '[]'::jsonb;
CREATE TABLE IF NOT EXISTS mission_events (
  event_id TEXT PRIMARY KEY,
  mission_id TEXT NOT NULL,
  event_type TEXT NOT NULL,
  sequence BIGINT NOT NULL DEFAULT 0,
  payload JSONB NOT NULL,
  occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (mission_id, sequence)
);`)
	return err
}

func (s *Store) LoadRuns(ctx context.Context) ([]*models.AgentStatus, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT mission_id, agent_id, agent_type, run_id, name, description, status, progress, current_task, blocker_msg, epic_id, milestone_id, linear_url, metadata, milestones, last_updated FROM mission_runs ORDER BY last_updated DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*models.AgentStatus
	for rows.Next() {
		var mission models.AgentStatus
		var metadata, milestones []byte
		if err := rows.Scan(&mission.MissionID, &mission.AgentID, &mission.AgentType, &mission.RunID, &mission.Name, &mission.Description, &mission.Status, &mission.Progress, &mission.CurrentTask, &mission.BlockerMsg, &mission.EpicID, &mission.MilestoneID, &mission.LinearURL, &metadata, &milestones, &mission.LastUpdated); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(metadata, &mission.Metadata); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(milestones, &mission.Milestones); err != nil {
			return nil, err
		}
		result = append(result, &mission)
	}
	return result, rows.Err()
}

func (s *Store) SaveRun(ctx context.Context, mission *models.AgentStatus) error {
	metadata, err := json.Marshal(mission.Metadata)
	if err != nil {
		return err
	}
	milestones, err := json.Marshal(mission.Milestones)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO mission_runs (mission_id, agent_id, agent_type, run_id, name, description, status, progress, current_task, blocker_msg, epic_id, milestone_id, linear_url, metadata, milestones, last_updated)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
ON CONFLICT (mission_id) DO UPDATE SET agent_id=$2, agent_type=$3, run_id=$4, name=$5, description=$6, status=$7, progress=$8, current_task=$9, blocker_msg=$10, epic_id=$11, milestone_id=$12, linear_url=$13, metadata=$14, milestones=$15, last_updated=$16`,
		mission.MissionID, mission.AgentID, mission.AgentType, mission.RunID, mission.Name, mission.Description, mission.Status, mission.Progress, mission.CurrentTask, mission.BlockerMsg, mission.EpicID, mission.MilestoneID, mission.LinearURL, metadata, milestones, mission.LastUpdated)
	return err
}

func (s *Store) AppendEvent(ctx context.Context, update models.AgentUpdate, missionID string, occurredAt time.Time) (bool, error) {
	if update.EventID == "" {
		return false, fmt.Errorf("event_id is required")
	}
	payload, err := json.Marshal(update)
	if err != nil {
		return false, err
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO mission_events (event_id, mission_id, event_type, sequence, payload, occurred_at) VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (event_id) DO NOTHING`, update.EventID, missionID, eventType(update.EventType), update.Sequence, payload, occurredAt)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}

func eventType(value string) string {
	if value == "" {
		return "run.updated"
	}
	return value
}
