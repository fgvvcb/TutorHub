package availability

import (
	"fmt"
	"sort"
	"time"
)

func buildAvailableIntervals(
	schedule Schedule,
	from time.Time,
	to time.Time,
) ([]Interval, error) {
	available := make([]Interval, 0)
	unavailable := make([]Interval, 0)

	for _, rule := range schedule.Rules {
		intervals, err := expandRule(rule, from, to)
		if err != nil {
			return nil, err
		}

		available = append(available, intervals...)
	}

	for _, exception := range schedule.Exceptions {
		interval, ok := clipInterval(
			Interval{
				Start: exception.StartsAt.UTC(),
				End:   exception.EndsAt.UTC(),
			},
			from,
			to,
		)

		if !ok {
			continue
		}

		switch exception.Kind {
		case KindAvailable:
			available = append(available, interval)

		case KindUnavailable:
			unavailable = append(unavailable, interval)

		default:
			return nil, ErrInvalidExceptionKind
		}
	}

	available = mergeIntervals(available)
	unavailable = mergeIntervals(unavailable)

	return subtractIntervals(available, unavailable), nil
}

func expandRule(
	rule Rule,
	from time.Time,
	to time.Time,
) ([]Interval, error) {
	location, err := time.LoadLocation(rule.Timezone)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidTimezone, rule.Timezone)
	}

	startClock, err := time.Parse("15:04", rule.LocalStart)
	if err != nil {
		return nil, fmt.Errorf("parse rule start: %w", err)
	}

	endClock, err := time.Parse("15:04", rule.LocalEnd)
	if err != nil {
		return nil, fmt.Errorf("parse rule end: %w", err)
	}

	startOffset := time.Duration(
		startClock.Hour()*60+startClock.Minute(),
	) * time.Minute

	endOffset := time.Duration(
		endClock.Hour()*60+endClock.Minute(),
	) * time.Minute

	intervals := make([]Interval, 0)

	cursor := from.UTC()
	limit := to.UTC()

	for cursor.Before(limit) {
		local := cursor.In(location)

		_, offsetSeconds := local.Zone()
		_, zoneEnd := local.ZoneBounds()

		periodEnd := limit

		if !zoneEnd.IsZero() && zoneEnd.Before(periodEnd) {
			periodEnd = zoneEnd.UTC()
		}

		if !periodEnd.After(cursor) {
			return nil, fmt.Errorf("invalid timezone transition")
		}

		offset := time.Duration(offsetSeconds) * time.Second

		localFrom := cursor.Add(offset)
		localTo := periodEnd.Add(offset)

		day := time.Date(
			localFrom.Year(),
			localFrom.Month(),
			localFrom.Day(),
			0, 0, 0, 0,
			time.UTC,
		)

		for day.Before(localTo) {
			if matchesRuleDate(rule, day) {
				start := day.Add(startOffset).Add(-offset)
				end := day.Add(endOffset).Add(-offset)

				interval, ok := clipInterval(
					Interval{
						Start: start,
						End:   end,
					},
					cursor,
					periodEnd,
				)

				if ok {
					intervals = append(intervals, interval)
				}
			}

			day = day.AddDate(0, 0, 1)
		}

		cursor = periodEnd
	}

	return intervals, nil
}

func matchesRuleDate(rule Rule, day time.Time) bool {
	weekday := int(day.Weekday())

	if weekday == 0 {
		weekday = 7
	}

	if weekday != rule.Weekday {
		return false
	}

	validFrom := calendarDate(rule.ValidFrom)

	if day.Before(validFrom) {
		return false
	}

	if rule.ValidUntil != nil {
		validUntil := calendarDate(*rule.ValidUntil)

		if day.After(validUntil) {
			return false
		}
	}

	return true
}

func calendarDate(value time.Time) time.Time {
	return time.Date(
		value.Year(),
		value.Month(),
		value.Day(),
		0, 0, 0, 0,
		time.UTC,
	)
}

func clipInterval(
	interval Interval,
	from time.Time,
	to time.Time,
) (Interval, bool) {
	if interval.Start.Before(from) {
		interval.Start = from
	}

	if interval.End.After(to) {
		interval.End = to
	}

	if !interval.Start.Before(interval.End) {
		return Interval{}, false
	}

	return interval, true
}

func mergeIntervals(intervals []Interval) []Interval {
	if len(intervals) == 0 {
		return []Interval{}
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i].Start.Before(intervals[j].Start)
	})

	merged := make([]Interval, 0, len(intervals))

	current := intervals[0]

	for _, next := range intervals[1:] {
		if !next.Start.After(current.End) {
			if next.End.After(current.End) {
				current.End = next.End
			}

			continue
		}

		merged = append(merged, current)
		current = next
	}

	merged = append(merged, current)

	return merged
}

func subtractIntervals(
	available []Interval,
	unavailable []Interval,
) []Interval {
	result := make([]Interval, 0)

	blockIndex := 0

	for _, interval := range available {
		current := interval.Start

		for blockIndex < len(unavailable) &&
			!unavailable[blockIndex].End.After(current) {
			blockIndex++
		}

		for i := blockIndex; i < len(unavailable); i++ {
			block := unavailable[i]

			if !block.Start.Before(interval.End) {
				break
			}

			if block.Start.After(current) {
				result = append(result, Interval{
					Start: current,
					End:   block.Start,
				})
			}

			if block.End.After(current) {
				current = block.End
			}

			if !current.Before(interval.End) {
				break
			}
		}

		if current.Before(interval.End) {
			result = append(result, Interval{
				Start: current,
				End:   interval.End,
			})
		}
	}

	return result
}

func generateSlots(
	intervals []Interval,
	duration time.Duration,
	now time.Time,
) []Slot {
	slots := make([]Slot, 0)

	for _, interval := range intervals {
		start := interval.Start

		if start.Before(now) {
			start = now
		}

		start = roundUp(start, SlotStep)

		for !start.Add(duration).After(interval.End) {
			if start.After(now) {
				slots = append(slots, Slot{
					StartsAt: start.UTC(),
					EndsAt:   start.Add(duration).UTC(),
				})
			}

			start = start.Add(SlotStep)
		}
	}

	return slots
}

func roundUp(value time.Time, step time.Duration) time.Time {
	value = value.UTC()

	rounded := value.Truncate(step)

	if rounded.Before(value) {
		rounded = rounded.Add(step)
	}

	return rounded
}

func IsIntervalAvailable(
	schedule Schedule,
	start time.Time,
	end time.Time,
) (bool, error) {
	if !start.Before(end) {
		return false, ErrInvalidInterval
	}

	intervals, err := buildAvailableIntervals(
		schedule,
		start.UTC(),
		end.UTC(),
	)
	if err != nil {
		return false, err
	}

	for _, interval := range intervals {
		if !interval.Start.After(start) &&
			!interval.End.Before(end) {
			return true, nil
		}
	}

	return false, nil
}
