// HTTP handler for POST /check. Decodes request body, runs detector,
// logs to Postgres in a goroutine (doesn't block the response), returns
// verdict as JSON.

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/db"
	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/detector"
)

// CheckRequest matches shared/schemas/request.schema.json -- keep these
// in sync manually for now; this is exactly the kind of drift the
// integration capstone is supposed to catch.
type CheckRequest struct {
	RequestID string         `json:"request_id"`
	AgentID   string         `json:"agent_id"`
	Input     string         `json:"input"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}
 
type CheckResponse struct {
	Verdict string `json:"verdict"` // "allow" | "block"
	Reason  string `json:"reason"`
}
 
func Check(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
 
		var req CheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		if req.RequestID == "" || req.Input == "" {
			http.Error(w, "request_id and input are required", http.StatusBadRequest)
			return
		}
 
		verdict := detector.Check(req.Input)
 
		verdictStr := "allow"
		if !verdict.Allowed {
			verdictStr = "block"
		}
 
		latencyMs := int(time.Since(start).Milliseconds())
		if latencyMs == 0 {
			latencyMs = 1 // Round sub-millisecond executions up to 1ms
		}
 
		// Log asynchronously-ish: don't fail the HTTP response if logging
		// fails, but don't fire-and-forget silently either -- v0 just
		// logs the DB error to stderr via the standard logger for now.
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := db.LogRequest(ctx, pool, req.RequestID, req.Input, verdictStr, verdict.Reason, latencyMs); err != nil {
				// v1 TODO: replace with structured logger (slog) once
				// you care about parsing these logs downstream.
				println("firewall: failed to log request:", err.Error())
			}
		}()
 
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(CheckResponse{
			Verdict: verdictStr,
			Reason:  verdict.Reason,
		})
	}
}
 