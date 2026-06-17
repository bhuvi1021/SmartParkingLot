package timeutils

import "time"

func RoundDurationUpToHour(duration time.Duration) int {
	if duration <= 0 {
		return 0
	}

	fullHours := duration / time.Hour
	if duration%time.Hour == 0 {
		return int(fullHours)
	}

	return int(fullHours) + 1
}

func OverlapsAnyWindow(segmentStart, segmentEnd time.Time, windows []TimeWindow) bool {
	for _, window := range windows {
		if window.Overlaps(segmentStart, segmentEnd) {
			return true
		}
	}

	return false
}

func IsWeekday(t time.Time) bool {
	day := t.Weekday()
	return day >= time.Monday && day <= time.Friday
}

type TimeWindow struct {
	StartHour   int
	StartMinute int
	EndHour     int
	EndMinute   int
}

func (w TimeWindow) Overlaps(segmentStart, segmentEnd time.Time) bool {
	windowStart := time.Date(
		segmentStart.Year(),
		segmentStart.Month(),
		segmentStart.Day(),
		w.StartHour,
		w.StartMinute,
		0,
		0,
		segmentStart.Location(),
	)
	windowEnd := time.Date(
		segmentStart.Year(),
		segmentStart.Month(),
		segmentStart.Day(),
		w.EndHour,
		w.EndMinute,
		0,
		0,
		segmentStart.Location(),
	)

	return segmentStart.Before(windowEnd) && segmentEnd.After(windowStart)
}
