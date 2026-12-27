package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"mission-control/internal/hub"
	"mission-control/internal/models"
)

func main() {
	// Satisfy compiler
	_, _ = json.Marshal(nil)
	_ = http.DefaultServeMux

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@db:5432/mission_control"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Unable to open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Unable to ping database: %v", err)
	}

	h := hub.NewHub()
	go h.Run()

	r := gin.Default()

	r.POST("/heartbeat", func(c *gin.Context) {
		var hb models.Heartbeat
		if err := c.ShouldBindJSON(&hb); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		fmt.Printf("Received Heartbeat: %+v\n", hb)

		_, err := db.Exec("INSERT INTO agent_status (agent_id, status, progress, updated_at) VALUES ($1, $2, $3, NOW()) ON CONFLICT (agent_id) DO UPDATE SET status = $2, progress = $3, updated_at = NOW()",
			hb.AgentID, hb.Status, hb.Progress)
		
		if err != nil {
			log.Printf("DB Error: %v", err)
		}

		h.Broadcast(hb)
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.GET("/events", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("Access-Control-Allow-Origin", "*")

		flusher, ok := c.Writer.(http.Flusher)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming unsupported"})
			return
		}

		h.Register(c.Writer)
		defer h.Unregister(c.Writer)

		rows, err := db.Query("SELECT agent_id, status, progress FROM agent_status ORDER BY updated_at DESC")
		if err != nil {
			c.Error(err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var hb models.Heartbeat
			if err := rows.Scan(&hb.AgentID, &hb.Status, &hb.Progress); err != nil {
				c.Error(err)
				return
			}
			data, _ := json.Marshal(hb)
			_, _ = c.Writer.Write([]byte("data: "))
			_, _ = c.Writer.Write(data)
			_, _ = c.Writer.Write([]byte("\n\n"))
		}
		flusher.Flush()

		<-c.Request.Context().Done()
	})

	fmt.Println("Mission Control Backend listening on :8080")
	r.Run(":8080")
}
