package tutor

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

const maxCursorLength = 512

func encodeCursor(cursor SearchCursor) (string, error) {
	data, err := json.Marshal(cursor)
	if err != nil {
		return "", fmt.Errorf("marshal search cursor: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decodeCursor(
	raw string,
	sort SearchSort,
) (*SearchCursor, error) {
	if raw == "" {
		return nil, nil
	}

	if len(raw) > maxCursorLength {
		return nil, ErrInvalidCursor
	}

	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, ErrInvalidCursor
	}

	var decoded struct {
		ID    uuid.UUID  `json:"id"`
		Value *int64     `json:"value"`
		Sort  SearchSort `json:"sort"`
	}

	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, ErrInvalidCursor
	}

	if decoded.ID == uuid.Nil ||
		decoded.Value == nil ||
		*decoded.Value < 0 {
		return nil, ErrInvalidCursor
	}

	if decoded.Sort != sort {
		return nil, ErrInvalidCursor
	}

	if sort == SortRatingDesc && *decoded.Value > 500 {
		return nil, ErrInvalidCursor
	}

	return &SearchCursor{
		ID:    decoded.ID,
		Value: *decoded.Value,
		Sort:  decoded.Sort,
	}, nil
}
