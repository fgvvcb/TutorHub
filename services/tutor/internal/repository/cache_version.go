package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CacheVersionRepository struct {
	db *pgxpool.Pool
}

func NewCacheVersionRepository(
	db *pgxpool.Pool,
) *CacheVersionRepository {
	return &CacheVersionRepository{
		db: db,
	}
}

func (r *CacheVersionRepository) CurrentVersion(
	ctx context.Context,
) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		SELECT version
		FROM tutor_cache_version
		WHERE id = 1
	`

	var version int64

	err := r.db.QueryRow(ctx, query).Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("get tutor cache version: %w", err)
	}

	return version, nil
}
