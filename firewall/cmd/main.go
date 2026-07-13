package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/db"
	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/embeddings"
	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/handler"
	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/semantic"
)
 
func main() {
	ctx := context.Background()
 
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://ai_lab:ai_lab_dev@localhost:5432/ai_lab"
	}
 
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
 
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("firewall: OPENAI_API_KEY is required for v1 semantic checking")
	}
 
	threshold := 0.15
	if v := os.Getenv("SEMANTIC_THRESHOLD"); v != "" {
		parsed, err := strconv.ParseFloat(v, 64)
		if err != nil {
			log.Fatalf("firewall: invalid SEMANTIC_THRESHOLD: %v", err)
		}
		threshold = parsed
	}
 
	pool, err := db.New(ctx, dsn)
	if err != nil {
		log.Fatalf("firewall: failed to connect to postgres: %v", err)
	}
	defer pool.Close()
 
	embedder := embeddings.NewClient(apiKey)
	semanticChecker := semantic.NewChecker(pool, embedder, threshold)
 
	mux := http.NewServeMux()
	mux.HandleFunc("POST /check", handler.Check(pool, semanticChecker))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
 
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
 
	log.Printf("firewall: listening on :%s (semantic threshold=%.4f)", port, threshold)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("firewall: server error: %v", err)
	}
}