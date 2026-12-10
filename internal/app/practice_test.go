package app_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/curriculum"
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
