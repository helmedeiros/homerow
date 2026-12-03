package progress_test

import (
	"testing"
	"time"

	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func TestHistoryKeepsAttemptsInOrder(t *testing.T) {
	b := progress.NewBoard(nil)
	monday := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)

	b.Log(progress.Attempt{Lesson: 3, At: monday, WPM: 12, Accuracy: 94})
	b.Log(progress.Attempt{Lesson: 4, At: monday.Add(time.Minute), WPM: 14, Accuracy: 97})

	got := b.History()
	if len(got) != 2 || got[0].Lesson != 3 || got[1].WPM != 14 {
		t.Fatalf("History = %+v", got)
	}
	got[0].Lesson = 99
	if b.History()[0].Lesson != 3 {
		t.Fatal("changing History() changed the board")
	}
}

func TestHistoryForgetsTheOldestAttempts(t *testing.T) {
	b := progress.NewBoard(nil)
	start := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)

	for i := range progress.HistoryLimit + 2 {
		b.Log(progress.Attempt{Lesson: i, At: start.Add(time.Duration(i) * time.Minute)})
	}

	got := b.History()
	if len(got) != progress.HistoryLimit || got[0].Lesson != 2 || got[len(got)-1].Lesson != progress.HistoryLimit+1 {
		t.Fatalf("kept %d attempts from %d to %d", len(got), got[0].Lesson, got[len(got)-1].Lesson)
	}
}
