package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/db"
	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/detector"
	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/semantic"
)
 
type CheckRequest struct {
	RequestID string         `json:"request_id"`
	AgentID   string         `json:"agent_id"`
	Input     string         `json:"input"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}
 
type CheckResponse struct {
	Verdict string `json:"verdict"`
	Reason  string `json:"reason"`
}
 
func Check(pool *pgxpool.Pool, semanticChecker *semantic.Checker) http.HandlerFunc {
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
		reason := verdict.Reason
 
		if verdict.Allowed {
			semVerdict, err := semanticChecker.Check(r.Context(), req.Input)
			if err != nil {
				println("firewall: semantic check failed, failing open:", err.Error())
				reason = "regex: allowed; semantic: check failed, failed open (" + err.Error() + ")"
			} else if !semVerdict.Allowed {
				verdictStr = "block"
				reason = "semantic: " + semVerdict.Reason
			} else {
				reason = "regex: allowed; semantic: " + semVerdict.Reason
			}
		} else {
			verdictStr = "block"
		}
 
		latencyMs := int(time.Since(start).Milliseconds())
 
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := db.LogRequest(ctx, pool, req.RequestID, req.Input, verdictStr, reason, latencyMs); err != nil {
				println("firewall: failed to log request:", err.Error())
			}
		}()
 
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(CheckResponse{
			Verdict: verdictStr,
			Reason:  reason,
		})
	}
}