package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"mission-control/internal/hub"
	"mission-control/internal/registry"
	"mission-control/internal/store"
)

func main() {
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	reg := registry.NewRegistry()
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:password@db:5432/mission_control?sslmode=disable"
	}
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	persistence := store.New(db)
	if err := persistence.EnsureSchema(ctx); err != nil {
		panic(err)
	}

	h := hub.NewHub(reg, persistence)
	if err := h.LoadPersisted(ctx); err != nil {
		panic(err)
	}
	// Register standard routes via the hub
	h.RegisterRoutes(r)

	fmt.Println("Mission Control Backend listening on :8080")
	r.Run(":8080")
}
