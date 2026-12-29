package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"tutorhub/tutor/internal/config"
	"tutorhub/tutor/internal/tutor"
)

type Store interface {
	Get(
		ctx context.Context,
		key string,
		dst any,
	) (bool, error)

	Set(
		ctx context.Context,
		key string,
		value any,
		ttl time.Duration,
	) error

	Delete(
		ctx context.Context,
		key string,
	) error
}

type VersionReader interface {
	CurrentVersion(ctx context.Context) (int64, error)
}

type ProfileUseCase interface {
	CreateProfile(
		ctx context.Context,
		userID uuid.UUID,
		input tutor.CreateProfileInput,
	) (*tutor.Profile, error)

	GetProfile(
		ctx context.Context,
		id uuid.UUID,
	) (*tutor.Profile, error)

	UpdateProfile(
		ctx context.Context,
		userID uuid.UUID,
		input tutor.UpdateProfileInput,
	) (*tutor.Profile, error)

	UpdateStatus(
		ctx context.Context,
		id uuid.UUID,
		status tutor.Status,
	) error
}

type SearchUseCase interface {
	Search(
		ctx context.Context,
		input tutor.SearchInput,
	) (*tutor.SearchResult, error)
}

type TutorCache struct {
	profiles ProfileUseCase
	search   SearchUseCase
	store    Store
	versions VersionReader
	logger   *slog.Logger
	cfg      config.CacheConfig
}

func NewTutorCache(
	profiles ProfileUseCase,
	search SearchUseCase,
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

func (c *TutorCache) GetProfile(
	ctx context.Context,
	id uuid.UUID,
) (*tutor.Profile, error) {
	version, err := c.versions.CurrentVersion(ctx)
	if err != nil {
		c.logger.WarnContext(ctx,
			"cannot read profile cache version",
			"error", err,
		)

		return c.profiles.GetProfile(ctx, id)
	}

	key := profileCacheKey(id, version)

	var cached *tutor.Profile

	found, err := c.store.Get(ctx, key, &cached)
	if err != nil {
		c.logger.WarnContext(ctx,
			"profile cache read failed",
			"error", err,
		)

		return c.profiles.GetProfile(ctx, id)
	}

	if found &&
		cached != nil &&
		cached.ID == id &&
		cached.Status == tutor.StatusPublished {
		return cached, nil
	}

	profile, err := c.profiles.GetProfile(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := c.store.Set(
		ctx,
		key,
		profile,
		c.cfg.ProfileTTL,
	); err != nil {
		c.logger.WarnContext(ctx,
			"profile cache write failed",
			"error", err,
		)
	}

	return profile, nil
}

func (c *TutorCache) CreateProfile(
	ctx context.Context,
	userID uuid.UUID,
	input tutor.CreateProfileInput,
) (*tutor.Profile, error) {
	return c.profiles.CreateProfile(ctx, userID, input)
}

func (c *TutorCache) UpdateProfile(
	ctx context.Context,
	userID uuid.UUID,
	input tutor.UpdateProfileInput,
) (*tutor.Profile, error) {
	version, versionErr := c.versions.CurrentVersion(ctx)

	profile, err := c.profiles.UpdateProfile(ctx, userID, input)
	if err != nil {
		return nil, err
	}

	if versionErr == nil {
		c.deleteProfile(ctx, profile.ID, version)
	}

	return profile, nil
}

func (c *TutorCache) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	status tutor.Status,
) error {
	version, versionErr := c.versions.CurrentVersion(ctx)

	if err := c.profiles.UpdateStatus(ctx, id, status); err != nil {
		return err
	}

	if versionErr == nil {
		c.deleteProfile(ctx, id, version)
	}

	return nil
}

func (c *TutorCache) Search(
	ctx context.Context,
	input tutor.SearchInput,
) (*tutor.SearchResult, error) {
	version, err := c.versions.CurrentVersion(ctx)
	if err != nil {
		c.logger.WarnContext(ctx,
			"cannot read search cache version",
			"error", err,
		)

		return c.search.Search(ctx, input)
	}

	key, err := searchCacheKey(input, version)
	if err != nil {
		return c.search.Search(ctx, input)
	}

	var cached *tutor.SearchResult

	found, err := c.store.Get(ctx, key, &cached)
	if err != nil {
		c.logger.WarnContext(ctx,
			"search cache read failed",
			"error", err,
		)

		return c.search.Search(ctx, input)
	}

	if found && cached != nil {
		return cached, nil
	}

	result, err := c.search.Search(ctx, input)
	if err != nil {
		return nil, err
	}

	if err := c.store.Set(
		ctx,
		key,
		result,
		c.cfg.SearchTTL,
	); err != nil {
		c.logger.WarnContext(ctx,
			"search cache write failed",
			"error", err,
		)
	}

	return result, nil
}

func (c *TutorCache) deleteProfile(
	ctx context.Context,
	id uuid.UUID,
	version int64,
) {
	key := profileCacheKey(id, version)

	if err := c.store.Delete(ctx, key); err != nil {
		c.logger.WarnContext(ctx,
			"profile cache invalidation failed",
			"error", err,
		)
	}
}

func profileCacheKey(
	id uuid.UUID,
	version int64,
) string {
	return fmt.Sprintf(
		"tutorhub:tutor:profile:%s:%d",
		id.String(),
		version,
	)
}

func searchCacheKey(
	input tutor.SearchInput,
	version int64,
) (string, error) {
	if input.Sort == "" {
		input.Sort = tutor.SortRatingDesc
	}

	if input.PageSize == 0 {
		input.PageSize = tutor.DefaultPageSize
	}

	data, err := json.Marshal(input)
	if err != nil {
		return "", fmt.Errorf("marshal search input: %w", err)
	}

	hash := sha256.Sum256(data)

	return fmt.Sprintf(
		"tutorhub:tutor:search:%d:%s",
		version,
		hex.EncodeToString(hash[:]),
	), nil
}
