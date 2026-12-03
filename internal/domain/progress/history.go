package progress

import (
	"slices"
	"time"
)

const HistoryLimit = 1000

type Attempt struct {
	Lesson   int
	At       time.Time
	WPM      float64
	Accuracy float64
}

func (b *Board) Log(a Attempt) {
	b.history = append(b.history, a)
	if extra := len(b.history) - HistoryLimit; extra > 0 {
		b.history = slices.Delete(b.history, 0, extra)
	}
}

func (b *Board) History() []Attempt {
	return slices.Clone(b.history)
}
