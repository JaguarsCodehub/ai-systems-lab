package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// New opens a new pgx connection against the given DSN and verifies the connection by pinging the database.
// Fail fast at startup rather than waiting for the first query to fail.
func New(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)

	if err != nil {
		return nil, fmt.Errorf("db: Failed to create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: Failed to ping postgres: %w", err)
	}

	log.Println("db: Connected to postgres")

	return  pool, nil
}

// LogRequest logs a request to the database.
func LogRequest(ctx context.Context, pool *pgxpool.Pool, requestId, rawInput, verdict, reason string, latencyMs int) error {
	
	const q = `
		INSERT INTO firewall.request_log (
			request_id,
			raw_input,
			verdict,
			reason,
			latency_ms
		) VALUES ($1, $2, $3, $4, $5)
	`

	_, err := pool.Exec(ctx, q, requestId, rawInput, verdict, reason, latencyMs)
	if err != nil {
		return fmt.Errorf("db: failed to log request: %w", err)
	}
	
	log.Println("db: Logged request", requestId)
	return nil
}
