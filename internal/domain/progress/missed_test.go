package progress_test

import (
	"slices"
	"testing"

	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func TestMostMissedKeysComeFirstThenInKeyOrder(t *testing.T) {
	b := progress.NewBoard(nil)
	b.AddMistakes(map[rune]int{'s': 4, ';': 9, 'd': 4, 'a': 1})

	got := b.MostMissed(3)

	want := []progress.Miss{{Key: ';', Count: 9}, {Key: 'd', Count: 4}, {Key: 's', Count: 4}}
	if !slices.Equal(got, want) {
		t.Fatalf("MostMissed = %v, want %v", got, want)
	}
	if got := b.MostMissed(10); len(got) != 4 {
		t.Fatalf("MostMissed(10) = %v", got)
	}
	if got := progress.NewBoard(nil).MostMissed(3); len(got) != 0 {
		t.Fatalf("MostMissed on a fresh board = %v", got)
	}
}
