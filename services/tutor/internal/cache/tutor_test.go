package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"tutorhub/tutor/internal/config"
	"tutorhub/tutor/internal/tutor"
)

type memoryStore map[string][]byte

func (m memoryStore) Get(_ context.Context, key string, dst any) (bool, error) {
	data, ok := m[key]
	if !ok {
		return false, nil
	}
	return true, json.Unmarshal(data, dst)
}

func (m memoryStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	data, err := json.Marshal(value)
	m[key] = data
	return err
}

type source struct {
	id      uuid.UUID
	version int64
	catalog int64
	search  int64
	hidden  bool
	reads   int
	queries int
}

func (s *source) CurrentVersion(context.Context) (int64, error) {
	return s.search, nil
}

func (s *source) ProfileVersion(context.Context, uuid.UUID) (int64, int64, error) {
	if s.hidden {
		return 0, 0, tutor.ErrProfileNotFound
	}
	return s.version, s.catalog, nil
}

func (s *source) GetProfile(context.Context, uuid.UUID) (*tutor.Profile, error) {
	s.reads++
	if s.hidden {
		return nil, tutor.ErrProfileNotFound
	}
	return &tutor.Profile{ID: s.id, Version: s.version, Status: tutor.StatusPublished}, nil
}

func (s *source) Search(context.Context, tutor.SearchFilter) ([]tutor.SearchItem, error) {
	s.queries++
	return []tutor.SearchItem{{ID: s.id}}, nil
}

func TestProfileInvalidation(t *testing.T) {
	s := &source{id: uuid.New(), version: 1}
	c := NewTutorCache(s, s, memoryStore{}, s, slog.Default(), config.CacheConfig{})
	read := func(want int) {
		t.Helper()
		p, err := c.GetProfile(context.Background(), s.id)
		if err != nil || p.Version != s.version || s.reads != want {
			t.Fatalf("reads=%d want=%d err=%v", s.reads, want, err)
		}
	}
	read(1)
	s.search++
	read(1)
	s.version++
	read(2)
	s.catalog++
	read(3)
	s.hidden = true
	if _, err := c.GetProfile(context.Background(), s.id); !errors.Is(err, tutor.ErrProfileNotFound) {
		t.Fatalf("hidden profile returned from cache: %v", err)
	}
}

func TestSearchAfterNormalization(t *testing.T) {
	s := &source{id: uuid.New()}
	cache := NewTutorCache(s, s, memoryStore{}, s, slog.Default(), config.CacheConfig{})
	uc := tutor.NewSearchUseCase(cache)
	ctx := context.Background()
	for _, input := range []tutor.SearchInput{
		{},
		{Sort: tutor.SortRatingDesc, PageSize: tutor.DefaultPageSize},
	} {
		if _, err := uc.Search(ctx, input); err != nil {
			t.Fatal(err)
		}
	}
	if s.queries != 1 {
		t.Fatal("equivalent filters missed the cache")
	}
	s.search++
	if _, err := uc.Search(ctx, tutor.SearchInput{}); err != nil || s.queries != 2 {
		t.Fatalf("search invalidation: queries=%d error=%v", s.queries, err)
	}
}
