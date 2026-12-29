package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"tutorhub/tutor/internal/tutor"
)

type SearchUseCase interface {
	Search(
		ctx context.Context,
		input tutor.SearchInput,
	) (*tutor.SearchResult, error)
}

type SearchHandler struct {
	useCase SearchUseCase
}

func NewSearchHandler(useCase SearchUseCase) *SearchHandler {
	return &SearchHandler{
		useCase: useCase,
	}
}

type SearchItemResponse struct {
	ID           uuid.UUID   `json:"id"`
	DisplayName  string      `json:"display_name"`
	Headline     string      `json:"headline"`
	Rating       float64     `json:"rating"`
	ReviewsCount int         `json:"reviews_count"`
	PriceFrom    json.Number `json:"price_from"`
	Currency     string      `json:"currency"`
	Formats      []string    `json:"formats"`
}

type SearchResponse struct {
	Items      []SearchItemResponse `json:"items"`
	NextCursor *string              `json:"next_cursor"`
}

func (h *SearchHandler) Search(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, err := parseSearchInput(r)
	if err != nil {
		handleSearchError(w, r, err)
		return
	}

	result, err := h.useCase.Search(r.Context(), input)
	if err != nil {
		handleSearchError(w, r, err)
		return
	}

	items := make([]SearchItemResponse, 0, len(result.Items))

	for _, item := range result.Items {
		items = append(items, searchItemResponse(item))
	}

	writeJSON(w, http.StatusOK, SearchResponse{
		Items:      items,
		NextCursor: result.NextCursor,
	})
}

func parseSearchInput(r *http.Request) (tutor.SearchInput, error) {
	query := r.URL.Query()

	input := tutor.SearchInput{
		Format: tutor.LessonFormat(query.Get("format")),
		Sort:   tutor.SearchSort(query.Get("sort")),
		Cursor: query.Get("cursor"),
	}

	if query.Has("subject_id") {
		id, err := uuid.Parse(query.Get("subject_id"))
		if err != nil {
			return tutor.SearchInput{}, tutor.ErrInvalidSubject
		}

		input.SubjectID = &id
	}

	if query.Has("price_min") {
		value, err := parseHundredths(query.Get("price_min"))
		if err != nil {
			return tutor.SearchInput{}, tutor.ErrInvalidSearchPrice
		}

		input.PriceMin = &value
	}

	if query.Has("price_max") {
		value, err := parseHundredths(query.Get("price_max"))
		if err != nil {
			return tutor.SearchInput{}, tutor.ErrInvalidSearchPrice
		}

		input.PriceMax = &value
	}

	if query.Has("rating_min") {
		value, err := parseHundredths(query.Get("rating_min"))
		if err != nil {
			return tutor.SearchInput{}, tutor.ErrInvalidSearchRating
		}

		input.RatingMin = &value
	}

	if query.Has("page_size") {
		size, err := strconv.Atoi(query.Get("page_size"))

		if err != nil || size <= 0 {
			return tutor.SearchInput{}, tutor.ErrInvalidPageSize
		}

		input.PageSize = size
	}

	return input, nil
}

func parseHundredths(raw string) (int64, error) {
	whole, fraction, hasFraction := strings.Cut(raw, ".")

	if whole == "" {
		return 0, errors.New("empty number")
	}

	if hasFraction && (fraction == "" || len(fraction) > 2) {
		return 0, errors.New("invalid decimal precision")
	}

	for _, digit := range whole + fraction {
		if digit < '0' || digit > '9' {
			return 0, errors.New("invalid number")
		}
	}

	switch len(fraction) {
	case 0:
		fraction = "00"
	case 1:
		fraction += "0"
	}

	value, err := strconv.ParseInt(whole+fraction, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse decimal value: %w", err)
	}

	return value, nil
}

func formatPrice(minor int64) json.Number {
	whole := minor / 100
	fraction := minor % 100

	if fraction == 0 {
		return json.Number(strconv.FormatInt(whole, 10))
	}

	return json.Number(fmt.Sprintf("%d.%02d", whole, fraction))
}

func searchItemResponse(item tutor.SearchItem) SearchItemResponse {
	formats := make([]string, 0, 2)

	if item.OnlineEnabled {
		formats = append(formats, string(tutor.FormatOnline))
	}

	if item.OfflineEnabled {
		formats = append(formats, string(tutor.FormatOffline))
	}

	return SearchItemResponse{
		ID:           item.ID,
		DisplayName:  item.DisplayName,
		Headline:     item.Headline,
		Rating:       item.Rating,
		ReviewsCount: item.ReviewsCount,
		PriceFrom:    formatPrice(item.PriceFromMinor),
		Currency:     item.Currency,
		Formats:      formats,
	}
}

func handleSearchError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	switch {
	case errors.Is(err, tutor.ErrInvalidSubject):
		writeError(w, r, 400, "INVALID_SUBJECT",
			"invalid subject ID")

	case errors.Is(err, tutor.ErrInvalidSearchPrice):
		writeError(w, r, 400, "INVALID_PRICE_RANGE",
			"invalid price range")

	case errors.Is(err, tutor.ErrInvalidSearchFormat):
		writeError(w, r, 400, "INVALID_FORMAT",
			"format must be ONLINE or OFFLINE")

	case errors.Is(err, tutor.ErrInvalidSearchRating):
		writeError(w, r, 400, "INVALID_RATING",
			"rating must be between 0 and 5")

	case errors.Is(err, tutor.ErrInvalidSearchSort):
		writeError(w, r, 400, "INVALID_SORT",
			"unsupported sort order")

	case errors.Is(err, tutor.ErrInvalidPageSize):
		writeError(w, r, 400, "INVALID_PAGE_SIZE",
			"page size must be between 1 and 100")

	case errors.Is(err, tutor.ErrInvalidCursor):
		writeError(w, r, 400, "INVALID_CURSOR",
			"invalid search cursor")

	default:
		handleTutorError(w, r, err)
	}
}
