package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"tutorhub/tutor/internal/handler"
	"tutorhub/tutor/internal/tutor"
)

type searchStub struct {
	calls int
}

func (s *searchStub) Search(context.Context, tutor.SearchInput) (*tutor.SearchResult, error) {
	s.calls++
	return &tutor.SearchResult{}, nil
}

func TestTutorSearchRoute(t *testing.T) {
	for _, path := range []string{
		"/api/v1/tutors",
		"/api/v1/tutors/",
		"/api/v1/tutors?sort=rating_desc&page_size=20",
	} {
		t.Run(path, func(t *testing.T) {
			search := &searchStub{}
			router := NewRouter(RouterDeps{
				Logger:  slog.Default(),
				Health:  &handler.HealthHandler{},
				Tutor:   &handler.TutorHandler{},
				Subject: &handler.SubjectHandler{},
				Search:  handler.NewSearchHandler(search),
			})

			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, path, nil))

			if resp.Code != http.StatusOK || search.calls != 1 {
				t.Fatalf("GET %s: status=%d calls=%d body=%s", path, resp.Code, search.calls, resp.Body.String())
			}
			var result handler.SearchResponse
			if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.Items == nil || len(result.Items) != 0 {
				t.Fatalf("expected empty items array, got %s", resp.Body.String())
			}
		})
	}
}
