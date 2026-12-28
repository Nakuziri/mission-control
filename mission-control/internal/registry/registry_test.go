package registry

import (
	"testing"
	"time"

	"mission-control/internal/models"
)

func TestRegisterIsIdempotentAndPreservesMissionContext(t *testing.T) {
	r := NewRegistry()
	first := &models.AgentStatus{
		MissionID:   "mission-1",
		AgentID:     "agent-1",
		RunID:       "run-1",
		Name:        "Integration mission",
		Description: "Full integration delivery",
		Status:      "active",
		Progress:    47,
		EpicID:      "ENG-100",
		MilestoneID: "ENG-120",
		LinearURL:   "https://linear.app/example/ENG-100",
		Metadata:    map[string]string{"priority": "high"},
		LastUpdated: time.Now(),
	}
	r.Register(first)

	resume := &models.AgentStatus{
		MissionID:   "mission-1",
		AgentID:     "agent-1",
		RunID:       "run-1",
		Name:        "Claude / project",
		Description: "Orchestrating Claude session",
		Status:      "active",
		Progress:    0,
		Metadata:    map[string]string{"run_scope": "orchestrator"},
		LastUpdated: time.Now(),
	}
	r.Register(resume)

	got := r.GetByID("mission-1")
	if got.Progress != 47 || got.Name != "Integration mission" || got.Description != "Full integration delivery" {
		t.Fatalf("resume registration reset mission context: %+v", got)
	}
	if got.EpicID != "ENG-100" || got.MilestoneID != "ENG-120" || got.LinearURL == "" {
		t.Fatalf("resume registration erased Linear context: %+v", got)
	}
	if got.Metadata["priority"] != "high" || got.Metadata["run_scope"] != "orchestrator" {
		t.Fatalf("resume registration did not merge metadata: %+v", got.Metadata)
	}
}

func TestUpdatePatchesMissionDetailsWithoutReplacingOtherFields(t *testing.T) {
	r := NewRegistry()
	r.Register(&models.AgentStatus{
		MissionID:   "mission-2",
		AgentID:     "agent-2",
		Name:        "Original mission",
		Description: "Original description",
		Progress:    25,
		EpicID:      "EP-1",
		LinearURL:   "https://linear.app/example/EP-1",
		Metadata:    map[string]string{"owner": "naku"},
	})

	updated, ok := r.Update(models.AgentUpdate{
		MissionID:   "mission-2",
		Name:        "Renamed mission",
		MilestoneID: "MS-2",
		Metadata:    map[string]string{"priority": "high"},
	})
	if !ok {
		t.Fatal("expected mission update to resolve")
	}
	if updated.Name != "Renamed mission" || updated.Description != "Original description" || updated.Progress != 25 {
		t.Fatalf("partial update replaced unrelated fields: %+v", updated)
	}
	if updated.EpicID != "EP-1" || updated.LinearURL == "" || updated.MilestoneID != "MS-2" {
		t.Fatalf("partial update did not preserve or add context: %+v", updated)
	}
	if updated.Metadata["owner"] != "naku" || updated.Metadata["priority"] != "high" {
		t.Fatalf("partial metadata update did not merge: %+v", updated.Metadata)
	}
}
