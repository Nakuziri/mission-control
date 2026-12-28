package registry

import (
	"sync"
	"time"

	"mission-control/internal/models"
)

type Registry struct {
	mu          sync.RWMutex
	Missions    map[string]*models.AgentStatus
	subscribers map[chan []*models.AgentStatus]struct{}
}

func NewRegistry() *Registry {
	return &Registry{
		Missions:    make(map[string]*models.AgentStatus),
		subscribers: make(map[chan []*models.AgentStatus]struct{}),
	}
}

func (r *Registry) Register(status *models.AgentStatus) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if status.MissionID == "" {
		status.MissionID = status.AgentID
		if status.MissionID == "" {
			status.MissionID = status.Name
		}
	}
	if status.AgentID == "" {
		status.AgentID = status.MissionID
	}
	if status.RunID == "" {
		status.RunID = status.MissionID
	}
	if existing, ok := r.Missions[status.MissionID]; ok {
		merged := clone(existing)
		// Registration is a heartbeat/reconciliation operation. It may fill
		// missing identity fields, but a resume/startup payload must not erase
		// durable mission context or reset progress to its zero value.
		if merged.AgentID == "" && status.AgentID != "" {
			merged.AgentID = status.AgentID
		}
		if merged.AgentType == "" && status.AgentType != "" {
			merged.AgentType = status.AgentType
		}
		if merged.RunID == "" && status.RunID != "" {
			merged.RunID = status.RunID
		}
		if merged.Name == "" && status.Name != "" {
			merged.Name = status.Name
		}
		if merged.Description == "" && status.Description != "" {
			merged.Description = status.Description
		}
		if merged.EpicID == "" && status.EpicID != "" {
			merged.EpicID = status.EpicID
		}
		if merged.MilestoneID == "" && status.MilestoneID != "" {
			merged.MilestoneID = status.MilestoneID
		}
		if merged.LinearURL == "" && status.LinearURL != "" {
			merged.LinearURL = status.LinearURL
		}
		if len(merged.Metadata) == 0 && status.Metadata != nil {
			merged.Metadata = status.Metadata
		} else {
			if merged.Metadata == nil {
				merged.Metadata = make(map[string]string)
			}
			for key, value := range status.Metadata {
				if _, exists := merged.Metadata[key]; !exists {
					merged.Metadata[key] = value
				}
			}
		}
		if len(merged.Milestones) == 0 && len(status.Milestones) > 0 {
			merged.Milestones = cloneMilestones(status.Milestones)
		}
		if status.Status != "" {
			merged.Status = status.Status
		}
		if status.CurrentTask != "" {
			merged.CurrentTask = status.CurrentTask
		}
		if status.BlockerMsg != "" {
			merged.BlockerMsg = status.BlockerMsg
		}
		if !status.LastUpdated.IsZero() {
			merged.LastUpdated = status.LastUpdated
		}
		*status = *merged
	}
	r.Missions[status.MissionID] = clone(status)
	r.publishLocked()
}

func (r *Registry) Update(update models.AgentUpdate) (*models.AgentStatus, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	missionID := update.MissionID
	if missionID == "" {
		missionID = update.RunID
	}
	if missionID == "" {
		missionID = update.AgentID
	}
	mission, ok := r.Missions[missionID]
	if !ok {
		for id, candidate := range r.Missions {
			if candidate.AgentID == update.AgentID || candidate.RunID == update.RunID {
				missionID, mission, ok = id, candidate, true
				break
			}
		}
	}
	if !ok {
		return nil, false
	}

	if update.Status != "" {
		mission.Status = update.Status
	}
	if update.Name != "" {
		mission.Name = update.Name
	}
	if update.Description != "" {
		mission.Description = update.Description
	}
	if update.EpicID != "" {
		mission.EpicID = update.EpicID
	}
	if update.MilestoneID != "" {
		mission.MilestoneID = update.MilestoneID
	}
	if update.LinearURL != "" {
		mission.LinearURL = update.LinearURL
	}
	if update.Progress != nil {
		mission.Progress = *update.Progress
	}
	if update.CurrentTask != "" {
		mission.CurrentTask = update.CurrentTask
	}
	if update.BlockerMsg != "" || mission.Status != "blocked" {
		mission.BlockerMsg = update.BlockerMsg
	}
	if update.Metadata != nil {
		if mission.Metadata == nil {
			mission.Metadata = make(map[string]string)
		}
		for key, value := range update.Metadata {
			mission.Metadata[key] = value
		}
	}
	if update.Milestones != nil {
		mission.Milestones = cloneMilestones(*update.Milestones)
	}
	mission.LastUpdated = now()
	r.Missions[missionID] = clone(mission)
	r.publishLocked()
	return clone(mission), true
}

func (r *Registry) GetMissions() []*models.AgentStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.snapshotLocked()
}

func (r *Registry) GetByID(missionID string) *models.AgentStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	mission, ok := r.Missions[missionID]
	if !ok {
		return nil
	}
	return clone(mission)
}

func (r *Registry) Subscribe() (<-chan []*models.AgentStatus, func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch := make(chan []*models.AgentStatus, 1)
	r.subscribers[ch] = struct{}{}
	ch <- r.snapshotLocked()
	unsubscribe := func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if _, ok := r.subscribers[ch]; ok {
			delete(r.subscribers, ch)
			close(ch)
		}
	}
	return ch, unsubscribe
}

func (r *Registry) snapshotLocked() []*models.AgentStatus {
	list := make([]*models.AgentStatus, 0, len(r.Missions))
	for _, mission := range r.Missions {
		list = append(list, clone(mission))
	}
	return list
}

func (r *Registry) publishLocked() {
	snapshot := r.snapshotLocked()
	for ch := range r.subscribers {
		select {
		case <-ch:
		default:
		}
		select {
		case ch <- snapshot:
		default:
		}
	}
}

func clone(status *models.AgentStatus) *models.AgentStatus {
	copy := *status
	if status.Metadata != nil {
		copy.Metadata = make(map[string]string, len(status.Metadata))
		for key, value := range status.Metadata {
			copy.Metadata[key] = value
		}
	}
	copy.Milestones = cloneMilestones(status.Milestones)
	return &copy
}

func cloneMilestones(milestones []models.WorkMilestone) []models.WorkMilestone {
	if milestones == nil {
		return nil
	}
	copy := make([]models.WorkMilestone, len(milestones))
	for i, milestone := range milestones {
		copy[i] = milestone
		copy[i].Tasks = append([]models.WorkTask(nil), milestone.Tasks...)
	}
	return copy
}

// Isolated for deterministic tests and to keep time ownership in this package.
var now = func() time.Time { return time.Now() }
