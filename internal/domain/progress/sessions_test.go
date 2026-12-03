package progress_test

import (
	"slices"
	"testing"
	"time"

	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func TestSessionsAverageEachDayAndKeepTheMostRecent(t *testing.T) {
	day := func(d, hour int) time.Time { return time.Date(2026, 12, d, hour, 0, 0, 0, time.UTC) }
	history := []progress.Attempt{
		{At: day(1, 9), WPM: 10, Accuracy: 90},
		{At: day(2, 9), WPM: 12, Accuracy: 92},
		{At: day(2, 21), WPM: 16, Accuracy: 96},
		{At: day(3, 8), WPM: 20, Accuracy: 98},
	}

	got := progress.Sessions(history, 2)

	want := []progress.Session{
		{Day: "2026-12-02", Attempts: 2, WPM: 14, Accuracy: 94},
		{Day: "2026-12-03", Attempts: 1, WPM: 20, Accuracy: 98},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Sessions = %+v, want %+v", got, want)
	}
	if got := progress.Sessions(nil, 7); len(got) != 0 {
		t.Fatalf("Sessions(nil) = %+v", got)
	}
}
