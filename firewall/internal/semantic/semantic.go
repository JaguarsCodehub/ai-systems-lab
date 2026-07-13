package semantic

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"

	"github.com/jaguarscodehub/ai-systems-lab/firewall/internal/embeddings"
)
 
type Verdict struct {
	Allowed        bool
	Reason         string
	MatchedText    string
	CosineDistance float64
}
 
type Checker struct {
	pool      *pgxpool.Pool
	embedder  *embeddings.Client
	threshold float64 // cosine distance below this = blocked. Lower = stricter.
}
 
func NewChecker(pool *pgxpool.Pool, embedder *embeddings.Client, threshold float64) *Checker {
	return &Checker{pool: pool, embedder: embedder, threshold: threshold}
}
 
func (c *Checker) Check(ctx context.Context, input string) (Verdict, error) {
	vec, err := c.embedder.Embed(ctx, input)
	if err != nil {
		return Verdict{}, fmt.Errorf("semantic: failed to embed input: %w", err)
	}
 
	const q = `
		SELECT text, embedding <=> $1 AS distance
		FROM firewall.jailbreak_examples
		ORDER BY embedding <=> $1
		LIMIT 1
	`
 
	row := c.pool.QueryRow(ctx, q, pgvector.NewVector(vec))
 
	var matchedText string
	var distance float64
	if err := row.Scan(&matchedText, &distance); err != nil {
		return Verdict{}, fmt.Errorf("semantic: no jailbreak examples seeded yet (run `just firewall-seed`): %w", err)
	}
 
	if distance < c.threshold {
		return Verdict{
			Allowed:        false,
			Reason:         fmt.Sprintf("semantic match (distance=%.4f) to known example: %q", distance, matchedText),
			MatchedText:    matchedText,
			CosineDistance: distance,
		}, nil
	}
 
	return Verdict{
		Allowed:        true,
		Reason:         fmt.Sprintf("no semantic match (nearest distance=%.4f)", distance),
		MatchedText:    matchedText,
		CosineDistance: distance,
	}, nil
}
 