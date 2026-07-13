package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/db"
	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/handler"
)

func main() {
	// v0: this will become an HTTP middleware that inspects
	// inbound prompts for injection patterns before they reach the LLM.


	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		// Matches the credentials in docker-compose.yml for local dev.
		dsn = "postgres://ai_lab:ai_lab_dev@127.0.0.1:5433/ai_lab?sslmode=disable"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	pool, err := db.New(ctx, dsn)
	if err != nil {
		log.Fatalf("firewall: failed to connect to postgres: %w", err)
	}

	defer pool.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /check", handler.Check(pool))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	log.Printf("firewall: listening on :%s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("firewall: server error: %v", err)
	}
}
