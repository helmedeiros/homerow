package progress_test

import (
	"testing"

	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func TestSummaryAddsUpASetOfLessons(t *testing.T) {
	b := progress.NewBoard(map[int]progress.Entry{
		1: {Completed: true},
		2: {Completed: true, Stars: 4, WPM: 18, Accuracy: 96},
		3: {Completed: false, Stars: 0, WPM: 25, Accuracy: 70},
		9: {Completed: true, Stars: 5, WPM: 40, Accuracy: 99},
	})

	got := b.Summary([]int{1, 2, 3, 4})

	want := progress.Summary{Lessons: 4, Done: 2, Stars: 4, BestWPM: 25, Accuracy: 83}
	if got != want {
		t.Fatalf("Summary = %+v, want %+v", got, want)
	}
	if got.Percent() != 50 {
		t.Fatalf("Percent = %d, want 50", got.Percent())
	}
}

func TestSummaryOfNothingPlayedIsEmpty(t *testing.T) {
	got := progress.NewBoard(nil).Summary([]int{1, 2})

	if got != (progress.Summary{Lessons: 2}) || got.Percent() != 0 {
		t.Fatalf("Summary = %+v", got)
	}
	if (progress.Summary{}).Percent() != 0 {
		t.Fatal("an empty summary should be 0%")
	}
}
