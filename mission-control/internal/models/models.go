package models

import "time"

type WorkTask struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Status      string    `json:"status"`
	Progress    float64   `json:"progress"`
	LinearURL   string    `json:"linear_url,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type WorkMilestone struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Status    string     `json:"status"`
	Progress  float64    `json:"progress"`
	Tasks     []WorkTask `json:"tasks"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type AgentStatus struct {
	MissionID   string            `json:"mission_id"`
	AgentID     string            `json:"agent_id"`
	AgentType   string            `json:"agent_type"`
	RunID       string            `json:"run_id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Status      string            `json:"status"`
	Progress    float64           `json:"progress"`
	CurrentTask string            `json:"current_task,omitempty"`
	BlockerMsg  string            `json:"blocker_msg,omitempty"`
	EpicID      string            `json:"epic_id"`
	MilestoneID string            `json:"milestone_id"`
	LinearURL   string            `json:"linear_url"`
	Metadata    map[string]string `json:"metadata"`
	Milestones  []WorkMilestone   `json:"milestones"`
	LastUpdated time.Time         `json:"last_updated"`
}

// AgentUpdate is the partial state sent by an agent during a run.
// Progress is a pointer so an agent can explicitly update progress to 0.
type AgentUpdate struct {
	EventID     string            `json:"event_id"`
	EventType   string            `json:"event_type"`
	Sequence    int64             `json:"sequence"`
	MissionID   string            `json:"mission_id"`
	AgentID     string            `json:"agent_id"`
	AgentType   string            `json:"agent_type"`
	RunID       string            `json:"run_id"`
	Name        string            `json:"name,omitempty"`
	Description string            `json:"description,omitempty"`
	Status      string            `json:"status"`
	Progress    *float64          `json:"progress"`
	CurrentTask string            `json:"current_task"`
	BlockerMsg  string            `json:"blocker_msg"`
	EpicID      string            `json:"epic_id,omitempty"`
	MilestoneID string            `json:"milestone_id,omitempty"`
	LinearURL   string            `json:"linear_url,omitempty"`
	Metadata    map[string]string `json:"metadata"`
	Milestones  *[]WorkMilestone  `json:"milestones,omitempty"`
}
