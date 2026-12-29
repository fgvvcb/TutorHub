package tutor

import (
	"context"

	"github.com/google/uuid"
)

type SearchRepository interface {
	Search(
		ctx context.Context,
		filter SearchFilter,
	) ([]SearchItem, error)
}

type SearchUseCase struct {
	repo SearchRepository
}

func NewSearchUseCase(repo SearchRepository) *SearchUseCase {
	return &SearchUseCase{
		repo: repo,
	}
}

func (uc *SearchUseCase) Search(
	ctx context.Context,
	input SearchInput,
) (*SearchResult, error) {
	if err := validateSearchInput(&input); err != nil {
		return nil, err
	}

	cursor, err := decodeCursor(input.Cursor, input.Sort)
	if err != nil {
		return nil, err
	}

	filter := SearchFilter{
		SubjectID: input.SubjectID,

		PriceMin: input.PriceMin,
		PriceMax: input.PriceMax,

		Format:    input.Format,
		RatingMin: input.RatingMin,

		Sort:   input.Sort,
		Limit:  input.PageSize + 1,
		Cursor: cursor,
	}

	items, err := uc.repo.Search(ctx, filter)
	if err != nil {
		return nil, err
	}

	result := &SearchResult{
		Items: items,
	}

	if len(items) > input.PageSize {
		result.Items = items[:input.PageSize]

		last := result.Items[len(result.Items)-1]

		nextCursor, err := encodeCursor(SearchCursor{
			ID:    last.ID,
			Value: last.SortValue,
			Sort:  input.Sort,
		})
		if err != nil {
			return nil, err
		}

		result.NextCursor = &nextCursor
	}

	return result, nil
}

func validateSearchInput(input *SearchInput) error {
	if input.SubjectID != nil && *input.SubjectID == uuid.Nil {
		return ErrInvalidSubject
	}

	if input.PriceMin != nil && *input.PriceMin < 0 {
		return ErrInvalidSearchPrice
	}

	if input.PriceMax != nil && *input.PriceMax < 0 {
		return ErrInvalidSearchPrice
	}

	if input.PriceMin != nil &&
		input.PriceMax != nil &&
		*input.PriceMin > *input.PriceMax {
		return ErrInvalidSearchPrice
	}

	if input.RatingMin != nil &&
		(*input.RatingMin < 0 || *input.RatingMin > 500) {
		return ErrInvalidSearchRating
	}

	switch input.Format {
	case "", FormatOnline, FormatOffline:
	default:
		return ErrInvalidSearchFormat
	}

	if input.Sort == "" {
		input.Sort = SortRatingDesc
	}

	switch input.Sort {
	case SortRatingDesc, SortPriceAsc, SortPriceDesc:
	default:
		return ErrInvalidSearchSort
	}

	if input.PageSize == 0 {
		input.PageSize = DefaultPageSize
	}

	if input.PageSize < 1 || input.PageSize > MaxPageSize {
		return ErrInvalidPageSize
	}

	return nil
}
