package tutor

import "github.com/google/uuid"

type SearchSort string

const (
	SortRatingDesc SearchSort = "rating_desc"
	SortPriceAsc   SearchSort = "price_asc"
	SortPriceDesc  SearchSort = "price_desc"
)

type LessonFormat string

const (
	FormatOnline  LessonFormat = "ONLINE"
	FormatOffline LessonFormat = "OFFLINE"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type SearchInput struct {
	SubjectID *uuid.UUID

	PriceMin *int64
	PriceMax *int64

	Format    LessonFormat
	RatingMin *int64

	Sort     SearchSort
	PageSize int
	Cursor   string
}

type SearchFilter struct {
	SubjectID *uuid.UUID

	PriceMin *int64
	PriceMax *int64

	Format    LessonFormat
	RatingMin *int64

	Sort   SearchSort
	Limit  int
	Cursor *SearchCursor
}

type SearchCursor struct {
	ID    uuid.UUID  `json:"id"`
	Value int64      `json:"value"`
	Sort  SearchSort `json:"sort"`
}

type SearchItem struct {
	ID           uuid.UUID
	DisplayName  string
	Headline     string
	Rating       float64
	ReviewsCount int

	PriceFromMinor int64
	Currency       string

	OnlineEnabled  bool
	OfflineEnabled bool

	SortValue int64
}

type SearchResult struct {
	Items      []SearchItem
	NextCursor *string
}
