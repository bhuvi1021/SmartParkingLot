package timeutils

import (
	"testing"
	"time"
)

func TestRoundDurationUpToHour(t *testing.T) {
	testCases := []struct {
		name     string
		duration time.Duration
		expected int
	}{
		{name: "zero duration", duration: 0, expected: 0},
		{name: "negative duration", duration: -time.Minute, expected: 0},
		{name: "exact one hour", duration: time.Hour, expected: 1},
		{name: "one hour and one minute", duration: time.Hour + time.Minute, expected: 2},
		{name: "fifty nine minutes", duration: 59 * time.Minute, expected: 1},
		{name: "two hours exact", duration: 2 * time.Hour, expected: 2},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := RoundDurationUpToHour(tc.duration)
			if got != tc.expected {
				t.Fatalf("expected %d, got %d", tc.expected, got)
			}
		})
	}
}

func TestTimeWindowOverlaps(t *testing.T) {
	loc := time.UTC
	baseDate := time.Date(2026, 5, 28, 0, 0, 0, 0, loc)
	window := TimeWindow{StartHour: 7, StartMinute: 0, EndHour: 10, EndMinute: 0}

	testCases := []struct {
		name     string
		start    time.Time
		end      time.Time
		overlaps bool
	}{
		{
			name:     "fully inside",
			start:    baseDate.Add(7*time.Hour + 10*time.Minute),
			end:      baseDate.Add(8 * time.Hour),
			overlaps: true,
		},
		{
			name:     "partial overlap before start",
			start:    baseDate.Add(6*time.Hour + 30*time.Minute),
			end:      baseDate.Add(7*time.Hour + 30*time.Minute),
			overlaps: true,
		},
		{
			name:     "partial overlap after end",
			start:    baseDate.Add(9*time.Hour + 30*time.Minute),
			end:      baseDate.Add(10*time.Hour + 30*time.Minute),
			overlaps: true,
		},
		{
			name:     "touches start boundary only",
			start:    baseDate.Add(6 * time.Hour),
			end:      baseDate.Add(7 * time.Hour),
			overlaps: false,
		},
		{
			name:     "touches end boundary only",
			start:    baseDate.Add(10 * time.Hour),
			end:      baseDate.Add(11 * time.Hour),
			overlaps: false,
		},
		{
			name:     "no overlap before window",
			start:    baseDate.Add(5 * time.Hour),
			end:      baseDate.Add(6 * time.Hour),
			overlaps: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := window.Overlaps(tc.start, tc.end)
			if got != tc.overlaps {
				t.Fatalf("expected overlap=%v, got %v", tc.overlaps, got)
			}
		})
	}
}

func TestOverlapsAnyWindow(t *testing.T) {
	loc := time.UTC
	baseDate := time.Date(2026, 5, 28, 0, 0, 0, 0, loc)
	windows := []TimeWindow{
		{StartHour: 7, StartMinute: 0, EndHour: 10, EndMinute: 0},
		{StartHour: 16, StartMinute: 0, EndHour: 19, EndMinute: 0},
	}

	if !OverlapsAnyWindow(baseDate.Add(6*time.Hour+50*time.Minute), baseDate.Add(7*time.Hour+10*time.Minute), windows) {
		t.Fatalf("expected overlap with morning window")
	}

	if !OverlapsAnyWindow(baseDate.Add(18*time.Hour+30*time.Minute), baseDate.Add(19*time.Hour+30*time.Minute), windows) {
		t.Fatalf("expected overlap with evening window")
	}

	if OverlapsAnyWindow(baseDate.Add(11*time.Hour), baseDate.Add(12*time.Hour), windows) {
		t.Fatalf("expected no overlap")
	}
}

func TestIsWeekday(t *testing.T) {
	thursday := time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC)
	saturday := time.Date(2026, 5, 30, 0, 0, 0, 0, time.UTC)

	if !IsWeekday(thursday) {
		t.Fatalf("expected thursday to be weekday")
	}

	if IsWeekday(saturday) {
		t.Fatalf("expected saturday to not be weekday")
	}
}
