package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func statsOf(t *testing.T) app.Stats {
	t.Helper()
	store := &memoryStore{
		entries: map[int]progress.Entry{
			1: {Completed: true},
			3: {Completed: true, Stars: 4, WPM: 14, Accuracy: 95},
			6: {Completed: true, Stars: 2, WPM: 20, Accuracy: 89},
		},
		mistakes: map[rune]int{'r': 3, 'f': 1},
	}
	trainer := app.NewTrainer(courseCatalog{twoModules()}, store, fixedSeed)

	s, err := trainer.Stats()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestStatsSummariseEachModuleAndTheCourse(t *testing.T) {
	s := statsOf(t)

	if len(s.Modules) != 2 || s.Modules[0].Title != "Home Row" || s.Modules[1].Number != 2 {
		t.Fatalf("modules = %+v", s.Modules)
	}
	if home := s.Modules[0].Summary; home.Lessons != 4 || home.Done != 2 || home.Stars != 4 || home.BestWPM != 14 {
		t.Fatalf("home row = %+v", home)
	}
	if s.Total.Lessons != 6 || s.Total.Done != 3 || s.Total.Stars != 6 || s.Total.Accuracy != 92 {
		t.Fatalf("total = %+v", s.Total)
	}
}

func TestStatsRankTheWeakestKeys(t *testing.T) {
	s := statsOf(t)

	if len(s.Weakest) != 2 || s.Weakest[0] != (progress.Miss{Key: 'r', Count: 3}) {
		t.Fatalf("weakest = %v", s.Weakest)
	}
	if s.Mistakes['f'] != 1 {
		t.Fatalf("mistakes = %v", s.Mistakes)
	}
}

func TestStatsReportAStoreThatFails(t *testing.T) {
	trainer := app.NewTrainer(courseCatalog{twoModules()}, &memoryStore{failing: errDisk}, fixedSeed)

	if _, err := trainer.Stats(); !errors.Is(err, errDisk) {
		t.Fatalf("err = %v", err)
	}
}

func TestStatsShowTheRecentSessions(t *testing.T) {
	store := &memoryStore{}
	start := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	for d := range 9 {
		store.history = append(store.history, progress.Attempt{Lesson: 3, At: start.AddDate(0, 0, d), WPM: float64(10 + d), Accuracy: 90})
	}
	trainer := app.NewTrainer(courseCatalog{twoModules()}, store, fixedSeed)

	s, err := trainer.Stats()
	if err != nil {
		t.Fatal(err)
	}

	if len(s.Sessions) != 7 || s.Sessions[0].Day != "2026-11-22" || s.Sessions[6].WPM != 18 {
		t.Fatalf("sessions = %+v", s.Sessions)
	}
}
