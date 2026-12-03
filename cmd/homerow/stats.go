package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func printStats(trainer *app.Trainer, out io.Writer) error {
	s, err := trainer.Stats()
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "homerow · %d%% progress · %d stars\n\n", s.Total.Percent(), s.Total.Stars)
	_, _ = fmt.Fprintf(out, "%-14s %-7s %5s %9s %9s\n", "Module", "Done", "Stars", "Best wpm", "Accuracy")
	for _, m := range s.Modules {
		printSummary(out, m.Title, m.Summary)
	}
	printSummary(out, "All", s.Total)
	_, _ = fmt.Fprintf(out, "\nWeakest keys   %s\n", weakest(s.Weakest))
	if heat := heatMap(s.Mistakes); heat != "" {
		_, _ = fmt.Fprintf(out, "\nMisses by key\n\n%s", heat)
	}
	return nil
}

func printSummary(out io.Writer, title string, s progress.Summary) {
	speed, accuracy := "—", "—"
	if s.BestWPM > 0 {
		speed = fmt.Sprintf("%.1f", s.BestWPM)
	}
	if s.Accuracy > 0 {
		accuracy = fmt.Sprintf("%.1f%%", s.Accuracy)
	}
	done := fmt.Sprintf("%d/%d", s.Done, s.Lessons)
	_, _ = fmt.Fprintf(out, "%-14s %-7s %5d %9s %9s\n", title, done, s.Stars, speed, accuracy)
}

func weakest(misses []progress.Miss) string {
	if len(misses) == 0 {
		return "none yet"
	}
	parts := make([]string, len(misses))
	for i, m := range misses {
		parts[i] = fmt.Sprintf("%s %d", keyName(m.Key), m.Count)
	}
	return strings.Join(parts, " · ")
}

func keyName(key rune) string {
	switch key {
	case ' ':
		return "space"
	case '\t':
		return "tab"
	case '\n':
		return "enter"
	default:
		return string(key)
	}
}
