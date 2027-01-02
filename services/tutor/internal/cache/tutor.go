package cache

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"tutorhub/tutor/internal/config"
	"tutorhub/tutor/internal/tutor"
)

type Store interface {
	Get(context.Context, string, any) (bool, error)
	Set(context.Context, string, any, time.Duration) error
}

type VersionReader interface {
	CurrentVersion(context.Context) (int64, error)
	ProfileVersion(context.Context, uuid.UUID) (int64, int64, error)
}

type ProfileReader interface {
	GetProfile(context.Context, uuid.UUID) (*tutor.Profile, error)
}

type TutorCache struct {
	profiles ProfileReader
	search   tutor.SearchRepository
	store    Store
	versions VersionReader
	logger   *slog.Logger
	cfg      config.CacheConfig
}

func NewTutorCache(
	profiles ProfileReader,
	search tutor.SearchRepository,
	store Store,
	versions VersionReader,
	logger *slog.Logger,
	cfg config.CacheConfig,
) *TutorCache {
	return &TutorCache{
		profiles: profiles,
		search:   search,
		store:    store,
		versions: versions,
		logger:   logger,
		cfg:      cfg,
	}
}

func (c *TutorCache) GetProfile(ctx context.Context, id uuid.UUID) (*tutor.Profile, error) {
	version, catalog, err := c.versions.ProfileVersion(ctx, id)
	if err != nil {
		return c.profiles.GetProfile(ctx, id)
	}

	key := fmt.Sprintf("tutorhub:tutor:profile:%s:%d:%d", id, version, catalog)
	var profile tutor.Profile
	found, err := c.store.Get(ctx, key, &profile)
	if err != nil {
		c.logger.WarnContext(ctx, "profile cache read failed", "error", err)
		return c.profiles.GetProfile(ctx, id)
	}
	if found && profile.ID == id && profile.Version == version && profile.Status == tutor.StatusPublished {
		return &profile, nil
	}

	result, err := c.profiles.GetProfile(ctx, id)
	if err != nil {
		return nil, err
	}
	if result.Version == version && result.Status == tutor.StatusPublished {
		c.save(ctx, key, result, c.cfg.ProfileTTL)
	}
	return result, nil
}

func (c *TutorCache) Search(ctx context.Context, filter tutor.SearchFilter) ([]tutor.SearchItem, error) {
	version, err := c.versions.CurrentVersion(ctx)
	if err != nil {
		return c.search.Search(ctx, filter)
	}
	data, err := json.Marshal(filter)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("tutorhub:tutor:search:rows:%d:%x", version, sha256.Sum256(data))
	var items []tutor.SearchItem
	found, err := c.store.Get(ctx, key, &items)
	if err != nil {
		c.logger.WarnContext(ctx, "search cache read failed", "error", err)
		return c.search.Search(ctx, filter)
	}
	if found && items != nil {
		return items, nil
	}
	items, err = c.search.Search(ctx, filter)
	if err != nil {
		return nil, err
	}
	c.save(ctx, key, items, c.cfg.SearchTTL)
	return items, nil
}

func (c *TutorCache) save(ctx context.Context, key string, value any, ttl time.Duration) {
	if err := c.store.Set(ctx, key, value, ttl); err != nil {
		c.logger.WarnContext(ctx, "cache write failed", "error", err)
	}
}
