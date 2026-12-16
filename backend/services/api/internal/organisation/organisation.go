// Package organisation owns the organisation model and scoped persistence —
// the root of every tenant boundary (spec §12.3).
package organisation

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Ensure returns the id of the organisation with slug, creating it if needed.
func (s *Store) Ensure(ctx context.Context, name, slug string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO organisations (name, slug)
		VALUES ($1, $2)
		ON CONFLICT (slug) DO UPDATE SET name = organisations.name
		RETURNING id`, name, slug).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("ensure organisation: %w", err)
	}
	return id, nil
}
