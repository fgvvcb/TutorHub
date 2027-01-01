package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"tutorhub/booking/internal/availability"
)

func (c *TutorClient) CheckPublished(
	ctx context.Context,
	tutorID uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	url := c.baseURL + "/api/v1/tutors/" + tutorID.String()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return fmt.Errorf("create public tutor request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	if requestID := middleware.GetReqID(ctx); requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return availability.ErrUnavailable
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:

	case http.StatusNotFound:
		return availability.ErrTutorNotFound

	default:
		return availability.ErrUnavailable
	}

	var profile struct {
		ID uuid.UUID `json:"id"`
	}

	reader := io.LimitReader(resp.Body, 256<<10)

	if err := json.NewDecoder(reader).Decode(&profile); err != nil {
		return availability.ErrUnavailable
	}

	if profile.ID != tutorID {
		return availability.ErrUnavailable
	}

	return nil
}
