package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"tutorhub/booking/internal/availability"
)

type TutorClient struct {
	baseURL string
	client  *http.Client
}

func NewTutorClient(baseURL string) *TutorClient {
	return &TutorClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: 3 * time.Second,
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

type tutorProfileResponse struct {
	ID       uuid.UUID `json:"id"`
	Timezone string    `json:"timezone"`
}

func (c *TutorClient) GetOwnProfile(
	ctx context.Context,
	authorization string,
) (availability.TutorProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/api/v1/tutors/me/profile",
		nil,
	)
	if err != nil {
		return availability.TutorProfile{},
			fmt.Errorf("create tutor request: %w", err)
	}

	req.Header.Set("Authorization", authorization)
	req.Header.Set("Accept", "application/json")

	if requestID := middleware.GetReqID(ctx); requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return availability.TutorProfile{},
			availability.ErrUnavailable
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:

	case http.StatusUnauthorized:
		return availability.TutorProfile{},
			availability.ErrUnauthorized

	case http.StatusForbidden:
		return availability.TutorProfile{},
			availability.ErrForbidden

	case http.StatusNotFound:
		return availability.TutorProfile{},
			availability.ErrTutorNotFound

	default:
		return availability.TutorProfile{},
			availability.ErrUnavailable
	}

	var profile tutorProfileResponse

	reader := io.LimitReader(resp.Body, 64<<10)

	if err := json.NewDecoder(reader).Decode(&profile); err != nil {
		return availability.TutorProfile{},
			availability.ErrUnavailable
	}

	if profile.ID == uuid.Nil || profile.Timezone == "" {
		return availability.TutorProfile{},
			availability.ErrUnavailable
	}

	return availability.TutorProfile{
		ID:       profile.ID,
		Timezone: profile.Timezone,
	}, nil
}
