package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/helmedeiros/homerow/internal/adapters/memstore"
	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/curriculum"
	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func twoModuleCourse() fixedCourse {
	return fixedCourse{curriculum.Course{Modules: []curriculum.Module{
		{Number: 1, Title: "Home Row", Lessons: []curriculum.Lesson{
			{Number: 1, Title: "Welcome", Kind: curriculum.Intro, Pages: []string{"hi"}},
			{Number: 2, Title: "Review", Kind: curriculum.Review, Keys: []rune("fj"), GoalWPM: 10},
		}},
		{Number: 2, Title: "Top Row", Lessons: []curriculum.Lesson{
			{Number: 3, Title: "Review", Kind: curriculum.Review, Keys: []rune("fjru"), GoalWPM: 10},
		}},
	}}}
}

func TestStatsPrintsAModuleTableAndTheWeakestKeys(t *testing.T) {
	store := memstore.New()
	board := progress.NewBoard(map[int]progress.Entry{
		1: {Completed: true},
		2: {Completed: true, Stars: 4, WPM: 18.25, Accuracy: 96.5},
	})
	board.AddMistakes(map[rune]int{'j': 3, ' ': 1})
	_ = store.Save(board)
	var out bytes.Buffer

	if err := printStats(app.NewTrainer(twoModuleCourse(), store, func() uint64 { return 1 }), &out); err != nil {
		t.Fatal(err)
	}

	want := "homerow · 66% progress · 4 stars\n\n" +
		"Module         Done    Stars  Best wpm  Accuracy\n" +
		"Home Row       2/2         4      18.2     96.5%\n" +
		"Top Row        0/1         0         —         —\n" +
		"All            2/3         4      18.2     96.5%\n\n" +
		"Weakest keys   j 3 · space 1\n\n" +
		"Misses by key\n\n"
	if !strings.HasPrefix(out.String(), want) || !strings.Contains(out.String(), "    · · · · · · █ · · · ·\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestStatsBeforeAnyMistakes(t *testing.T) {
	var out bytes.Buffer

	if err := printStats(app.NewTrainer(twoModuleCourse(), memstore.New(), func() uint64 { return 1 }), &out); err != nil {
		t.Fatal(err)
	}

	if want := "Weakest keys   none yet\n"; !bytes.HasSuffix(out.Bytes(), []byte(want)) {
		t.Fatalf("got:\n%s", out.String())
	}
}

func TestKeyNamesSpellOutTheBlankKeys(t *testing.T) {
	for key, want := range map[rune]string{' ': "space", '\t': "tab", '\n': "enter", 'q': "q", 'Q': "Q"} {
		if got := keyName(key); got != want {
			t.Errorf("keyName(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestStatsShowsTheTrendOverRecentSessions(t *testing.T) {
	store := memstore.New()
	board := progress.NewBoard(nil)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) }
	board.Log(progress.Attempt{Lesson: 2, At: day(1), WPM: 12, Accuracy: 92})
	board.Log(progress.Attempt{Lesson: 2, At: day(3), WPM: 15.5, Accuracy: 95})
	board.Log(progress.Attempt{Lesson: 3, At: day(3), WPM: 16.5, Accuracy: 97})
	_ = store.Save(board)
	var out bytes.Buffer

	if err := printStats(app.NewTrainer(twoModuleCourse(), store, func() uint64 { return 1 }), &out); err != nil {
		t.Fatal(err)
	}

	want := "\nRecent sessions\n\n" +
		"2026-12-01      1 attempt     12.0 wpm   92.0%\n" +
		"2026-12-03      2 attempts    16.0 wpm   96.0%\n" +
		"Trend                         +4.0 wpm   +4.0%\n"
	if !strings.HasSuffix(out.String(), want) {
		t.Fatalf("got:\n%s\nwant suffix:\n%s", out.String(), want)
	}
}

func TestOneSessionHasNoTrendYet(t *testing.T) {
	store := memstore.New()
	board := progress.NewBoard(nil)
	board.Log(progress.Attempt{Lesson: 2, At: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), WPM: 12, Accuracy: 92})
	_ = store.Save(board)
	var out bytes.Buffer

	_ = printStats(app.NewTrainer(twoModuleCourse(), store, func() uint64 { return 1 }), &out)

	if !strings.HasSuffix(out.String(), "attempt     12.0 wpm   92.0%\n") || strings.Contains(out.String(), "Trend") {
		t.Fatalf("got:\n%s", out.String())
	}
}
