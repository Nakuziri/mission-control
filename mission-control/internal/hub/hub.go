package hub

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"mission-control/internal/models"
	"mission-control/internal/registry"
	"mission-control/internal/store"
)

type Hub struct {
	Registry *registry.Registry
	Store    *store.Store
}

func NewHub(r *registry.Registry, persistence *store.Store) *Hub {
	return &Hub{Registry: r, Store: persistence}
}

func (h *Hub) RegisterRoutes(router *gin.Engine) {
	router.POST("/register", func(c *gin.Context) {
		var status models.AgentStatus
		if err := c.ShouldBindJSON(&status); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if status.Name == "" && status.MissionID == "" && status.AgentID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name, mission_id, or agent_id is required"})
			return
		}
		status.LastUpdated = time.Now()
		h.Registry.Register(&status)
		if h.Store != nil {
			if err := h.Store.SaveRun(c.Request.Context(), h.Registry.GetByID(status.MissionID)); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"status":     "registered",
			"mission_id": status.MissionID,
			"run_id":     status.RunID,
		})
	})

	router.GET("/registries", func(c *gin.Context) {
		c.JSON(http.StatusOK, h.Registry.GetMissions())
	})

	router.POST("/pulse", func(c *gin.Context) {
		var update models.AgentUpdate
		if err := c.ShouldBindJSON(&update); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if update.MissionID == "" && update.AgentID == "" && update.RunID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "mission_id, agent_id, or run_id is required"})
			return
		}
		mission, ok := h.Registry.Update(update)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "mission run not found"})
			return
		}
		if h.Store != nil {
			if update.EventID == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "event_id is required for durable updates"})
				return
			}
			inserted, err := h.Store.AppendEvent(c.Request.Context(), update, mission.MissionID, time.Now())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if inserted {
				if err := h.Store.SaveRun(c.Request.Context(), mission); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "updated", "mission": mission})
	})

	router.GET("/events", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		flusher, ok := c.Writer.(http.Flusher)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming unsupported"})
			return
		}

		events, unsubscribe := h.Registry.Subscribe()
		defer unsubscribe()
		for {
			select {
			case <-c.Request.Context().Done():
				return
			case missions, open := <-events:
				if !open {
					return
				}
				data, err := json.Marshal(missions)
				if err != nil {
					return
				}
				_, _ = c.Writer.Write([]byte("data: " + string(data) + "\n\n"))
				flusher.Flush()
			}
		}
	})
}

func (h *Hub) LoadPersisted(ctx context.Context) error {
	if h.Store == nil {
		return nil
	}
	missions, err := h.Store.LoadRuns(ctx)
	if err != nil {
		return err
	}
	for _, mission := range missions {
		h.Registry.Register(mission)
	}
	return nil
}
