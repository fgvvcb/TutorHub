package client

import (
	"context"
	"errors"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"tutorhub/booking/internal/availability"
	"tutorhub/booking/internal/booking"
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

func (c *TutorClient) getPublicProfile(ctx context.Context, tutorID uuid.UUID) (*tutorOfferResponse, error) {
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

	if profile.ID != tutorID {
		return nil, booking.ErrUnavailable
	}

	return &profile, nil
}

func (c *TutorClient) CheckPublished(ctx context.Context, tutorID uuid.UUID) error {
	_, err := c.getPublicProfile(ctx, tutorID)
	if errors.Is(err, booking.ErrTutorNotFound) {
		return availability.ErrTutorNotFound
	}
	if err != nil {
		return availability.ErrUnavailable
	}
	return nil
}

func (c *TutorClient) GetOffer(
	ctx context.Context,
	tutorID uuid.UUID,
	subjectID uuid.UUID,
) (*booking.Offer, error) {
	profile, err := c.getPublicProfile(ctx, tutorID)
	if err != nil {
		return nil, err
	}
	if profile.DisplayName == "" {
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
