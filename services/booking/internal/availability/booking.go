package availability

import "time"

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
