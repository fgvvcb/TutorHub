package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"tutorhub/tutor/internal/tutor"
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

func (r *CacheVersionRepository) ProfileVersion(ctx context.Context, id uuid.UUID) (int64, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	var version, catalog int64
	err := r.db.QueryRow(ctx, `
		SELECT p.version, c.catalog_version
		FROM tutor_profiles p CROSS JOIN tutor_cache_version c
		WHERE p.id = $1 AND p.status = $2 AND c.id = 1`,
		id, tutor.StatusPublished).Scan(&version, &catalog)
	return version, catalog, err
}
