package app

import (
	"fmt"

	"github.com/helmedeiros/homerow/internal/domain/progress"
)

const (
	weakestShown  = 5
	sessionsShown = 7
)

type ModuleStats struct {
	Number  int
	Title   string
	Summary progress.Summary
}

type Stats struct {
	Modules  []ModuleStats
	Total    progress.Summary
	Weakest  []progress.Miss
	Mistakes map[rune]int
	Sessions []progress.Session
}

func (t *Trainer) Stats() (Stats, error) {
	board, err := t.store.Load()
	if err != nil {
		return Stats{}, fmt.Errorf("loading progress: %w", err)
	}
	var s Stats
	var all []int
	for _, m := range t.catalog.Course().Modules {
		var numbers []int
		for _, l := range m.Lessons {
			numbers = append(numbers, l.Number)
		}
		all = append(all, numbers...)
		s.Modules = append(s.Modules, ModuleStats{Number: m.Number, Title: m.Title, Summary: board.Summary(numbers)})
	}
	s.Total = board.Summary(all)
	s.Weakest = board.MostMissed(weakestShown)
	s.Mistakes = board.Mistakes()
	s.Sessions = progress.Sessions(board.History(), sessionsShown)
	return s, nil
}
