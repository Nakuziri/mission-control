package models

import (
	"time"
	"github.com/google/uuid"
)

type Heartbeat struct {
	AgentID  string `json:"agent_id"`
	Status   string `json:"status"`
	Progress int    `json:"progress"`
}

type AgentStatus struct {
	ID        uuid.UUID `json:"id"`
	AgentID   string    `json:"agent_id"`
	Status    string    `json:"status"`
	Progress  int       `json:"progress"`
	UpdatedAt time.Time  `json:"updated_at"`
}
