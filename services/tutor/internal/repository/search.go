package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"tutorhub/tutor/internal/tutor"
)

type SearchRepository struct {
	db *pgxpool.Pool
}

func NewSearchRepository(db *pgxpool.Pool) *SearchRepository {
	return &SearchRepository{
		db: db,
	}
}

func (r *SearchRepository) Search(
	ctx context.Context,
	filter tutor.SearchFilter,
) ([]tutor.SearchItem, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	query, args, err := buildSearchQuery(filter)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search tutors: %w", err)
	}
	defer rows.Close()

	items := make([]tutor.SearchItem, 0, filter.Limit)

	for rows.Next() {
		var item tutor.SearchItem

		if err := rows.Scan(
			&item.ID,
			&item.DisplayName,
			&item.Headline,
			&item.Rating,
			&item.ReviewsCount,
			&item.PriceFromMinor,
			&item.Currency,
			&item.OnlineEnabled,
			&item.OfflineEnabled,
			&item.SortValue,
		); err != nil {
			return nil, fmt.Errorf("scan tutor search item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tutor search results: %w", err)
	}

	return items, nil
}

func buildSearchQuery(
	filter tutor.SearchFilter,
) (string, []any, error) {
	var query strings.Builder

	args := make([]any, 0, 8)

	addArg := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf("$%d", len(args))
	}

	query.WriteString(`
		WITH matching_tutors AS (
			SELECT
				tp.id,
				tp.display_name,
				tp.headline,
				tp.rating,
				tp.reviews_count,
				tp.online_enabled,
				tp.offline_enabled,
				MIN(ts.price_minor) AS price_from_minor,
				ts.currency
			FROM tutor_profiles tp
			JOIN tutor_subjects ts
				ON ts.tutor_id = tp.id
			JOIN subjects s
				ON s.id = ts.subject_id
			WHERE tp.status = 'PUBLISHED'
			  AND s.is_active = TRUE
	`)

	if filter.SubjectID != nil {
		query.WriteString(" AND ts.subject_id = ")
		query.WriteString(addArg(*filter.SubjectID))
	}

	if filter.PriceMin != nil {
		query.WriteString(" AND ts.price_minor >= ")
		query.WriteString(addArg(*filter.PriceMin))
	}

	if filter.PriceMax != nil {
		query.WriteString(" AND ts.price_minor <= ")
		query.WriteString(addArg(*filter.PriceMax))
	}

	if filter.RatingMin != nil {
		query.WriteString(" AND tp.rating >= ")
		query.WriteString(addArg(*filter.RatingMin))
		query.WriteString("::bigint / 100.0")
	}

	switch filter.Format {
	case tutor.FormatOnline:
		query.WriteString(" AND tp.online_enabled = TRUE")

	case tutor.FormatOffline:
		query.WriteString(" AND tp.offline_enabled = TRUE")

	case "":

	default:
		return "", nil, tutor.ErrInvalidSearchFormat
	}

	query.WriteString(`
			GROUP BY tp.id, ts.currency
		)
		SELECT
			id,
			display_name,
			headline,
			rating,
			reviews_count,
			price_from_minor,
			currency,
			online_enabled,
			offline_enabled,
	`)

	var sortColumn string
	var direction string
	var comparison string

	switch filter.Sort {
	case tutor.SortRatingDesc:
		sortColumn = "(rating * 100)::bigint"
		direction = "DESC"
		comparison = "<"

	case tutor.SortPriceAsc:
		sortColumn = "price_from_minor"
		direction = "ASC"
		comparison = ">"

	case tutor.SortPriceDesc:
		sortColumn = "price_from_minor"
		direction = "DESC"
		comparison = "<"

	default:
		return "", nil, tutor.ErrInvalidSearchSort
	}

	query.WriteString(sortColumn)
	query.WriteString(" AS sort_value FROM matching_tutors")

	if filter.Cursor != nil {
		valueArg := addArg(filter.Cursor.Value)
		idArg := addArg(filter.Cursor.ID)

		fmt.Fprintf(
			&query,
			" WHERE (%s, id) %s (%s::bigint, %s::uuid)",
			sortColumn,
			comparison,
			valueArg,
			idArg,
		)
	}

	fmt.Fprintf(
		&query,
		" ORDER BY sort_value %s, id %s",
		direction,
		direction,
	)

	query.WriteString(" LIMIT ")
	query.WriteString(addArg(filter.Limit))

	return query.String(), args, nil
}
