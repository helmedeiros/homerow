package storetest

import (
	"testing"
	"time"

	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func Contract(t *testing.T, open func(t *testing.T) app.ProgressStore) {
	t.Run("starts empty", func(t *testing.T) {
		board, err := open(t).Load()
		if err != nil {
			t.Fatal(err)
		}
		if len(board.Entries()) != 0 {
			t.Fatalf("entries = %v", board.Entries())
		}
	})

	t.Run("returns what was saved", func(t *testing.T) {
		store := open(t)
		want := map[int]progress.Entry{
			1: {Completed: true},
			4: {Completed: true, Stars: 4, WPM: 11.5, Accuracy: 96.25},
		}
		if err := store.Save(progress.NewBoard(want)); err != nil {
			t.Fatal(err)
		}

		board, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		got := board.Entries()
		if len(got) != len(want) || got[1] != want[1] || got[4] != want[4] {
			t.Fatalf("loaded %v, want %v", got, want)
		}
	})

	t.Run("later saves replace earlier ones", func(t *testing.T) {
		store := open(t)
		_ = store.Save(progress.NewBoard(map[int]progress.Entry{1: {Completed: true}}))
		_ = store.Save(progress.NewBoard(map[int]progress.Entry{2: {Stars: 1}}))

		board, _ := store.Load()
		if got := board.Entries(); len(got) != 1 || got[2].Stars != 1 {
			t.Fatalf("loaded %v", got)
		}
	})

	t.Run("keeps mistakes per key", func(t *testing.T) { keepsMistakes(t, open(t)) })
	t.Run("keeps the history of attempts", func(t *testing.T) { keepsHistory(t, open(t)) })
}

func keepsHistory(t *testing.T, store app.ProgressStore) {
	t.Helper()
	board := progress.NewBoard(nil)
	at := time.Date(2026, 12, 3, 9, 30, 0, 0, time.UTC)
	want := []progress.Attempt{
		{Lesson: 3, At: at, WPM: 12.5, Accuracy: 96},
		{Lesson: 6, At: at.Add(time.Minute), WPM: 15, Accuracy: 91.25},
	}
	for _, a := range want {
		board.Log(a)
	}
	if err := store.Save(board); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	got := loaded.History()
	if len(got) != len(want) {
		t.Fatalf("history = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].Lesson != want[i].Lesson || !got[i].At.Equal(want[i].At) || got[i].WPM != want[i].WPM || got[i].Accuracy != want[i].Accuracy {
			t.Fatalf("history = %+v, want %+v", got, want)
		}
	}
}

func keepsMistakes(t *testing.T, store app.ProgressStore) {
	t.Helper()
	board := progress.NewBoard(nil)
	board.AddMistakes(map[rune]int{'f': 2, '\t': 1})
	if err := store.Save(board); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Mistakes(); len(got) != 2 || got['f'] != 2 || got['\t'] != 1 {
		t.Fatalf("mistakes = %v", got)
	}
}
