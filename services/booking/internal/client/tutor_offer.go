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

	"tutorhub/booking/internal/booking"
)

type tutorOfferResponse struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"display_name"`

	Subjects []struct {
		SubjectID              uuid.UUID `json:"subject_id"`
		Name                   string    `json:"name"`
		PriceMinor             int64     `json:"price_minor"`
		Currency               string    `json:"currency"`
		DefaultDurationMinutes int       `json:"default_duration_minutes"`
	} `json:"subjects"`
}

func (c *TutorClient) GetOffer(
	ctx context.Context,
	tutorID uuid.UUID,
	subjectID uuid.UUID,
) (*booking.Offer, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/api/v1/tutors/"+tutorID.String(),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create tutor offer request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	if requestID := middleware.GetReqID(ctx); requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, booking.ErrUnavailable
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:

	case http.StatusNotFound:
		return nil, booking.ErrTutorNotFound

	default:
		return nil, booking.ErrUnavailable
	}

	var profile tutorOfferResponse

	reader := io.LimitReader(resp.Body, 256<<10)

	if err := json.NewDecoder(reader).Decode(&profile); err != nil {
		return nil, booking.ErrUnavailable
	}

	if profile.ID != tutorID || profile.DisplayName == "" {
		return nil, booking.ErrUnavailable
	}

	for _, subject := range profile.Subjects {
		if subject.SubjectID != subjectID {
			continue
		}

		if subject.Name == "" ||
			subject.PriceMinor < 0 ||
			subject.Currency != "RUB" ||
			subject.DefaultDurationMinutes <= 0 {
			return nil, booking.ErrUnavailable
		}

		return &booking.Offer{
			TutorID:         profile.ID,
			TutorName:       profile.DisplayName,
			SubjectID:       subject.SubjectID,
			SubjectName:     subject.Name,
			PriceMinor:      subject.PriceMinor,
			Currency:        subject.Currency,
			DurationMinutes: subject.DefaultDurationMinutes,
		}, nil
	}

	return nil, booking.ErrSubjectNotFound
}
