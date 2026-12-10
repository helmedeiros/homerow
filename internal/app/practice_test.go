package app_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/curriculum"
	"github.com/helmedeiros/homerow/internal/domain/progress"
	"github.com/helmedeiros/homerow/internal/domain/scoring"
)

func TestPracticePlansAnyTextAsCode(t *testing.T) {
	trainer := app.NewTrainer(fixedCatalog{sampleModule()}, &memoryStore{}, fixedSeed)

	plan, err := trainer.Practice("notes.txt", "first line\n\nsecond block\n")
	if err != nil {
		t.Fatal(err)
	}

	if plan.Lesson.Number != app.PracticeLesson || plan.Lesson.Title != "notes.txt" || len(plan.Steps) != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Steps[1].Kind != curriculum.DrillStep || plan.Steps[1].Text != "second block" {
		t.Fatalf("steps = %+v", plan.Steps)
	}
}

func TestPracticeRefusesTextItCannotDrill(t *testing.T) {
	trainer := app.NewTrainer(fixedCatalog{sampleModule()}, &memoryStore{}, fixedSeed)

	_, err := trainer.Practice("café.txt", "café\nau lait €")

	if !errors.Is(err, app.ErrCannotPractise) {
		t.Fatalf("err = %v", err)
	}
	for _, want := range []string{`line 1, column 4: "é" cannot be typed`, `line 2, column 9: "€" cannot be typed`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %q", want, err.Error())
		}
	}
}

func TestFinishingPracticeKeepsMistakesAndTheAttemptWithoutStars(t *testing.T) {
	store := &memoryStore{}
	at := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	trainer := app.NewTrainer(fixedCatalog{sampleModule()}, store, fixedSeed).WithClock(func() time.Time { return at })

	out, err := trainer.Finish(app.PracticeLesson, scoring.Result{WPM: 31, Accuracy: 70, Mistakes: map[rune]int{'{': 2}})
	if err != nil {
		t.Fatal(err)
	}

	if !out.Practice || !out.Passed || out.Scored || out.Stars != 0 || out.Next != 0 || out.Result.WPM != 31 {
		t.Fatalf("outcome = %+v", out)
	}
	if len(store.entries) != 0 || store.mistakes['{'] != 2 {
		t.Fatalf("entries = %v, mistakes = %v", store.entries, store.mistakes)
	}
	want := []progress.Attempt{{Lesson: app.PracticeLesson, At: at, WPM: 31, Accuracy: 70}}
	if !slices.Equal(store.history, want) {
		t.Fatalf("history = %+v", store.history)
	}
}

func TestFinishingPracticeReportsAStoreThatFails(t *testing.T) {
	trainer := app.NewTrainer(fixedCatalog{sampleModule()}, &memoryStore{failing: errDisk}, fixedSeed)

	if _, err := trainer.Finish(app.PracticeLesson, scoring.Result{}); !errors.Is(err, errDisk) {
		t.Fatalf("err = %v", err)
	}
}
