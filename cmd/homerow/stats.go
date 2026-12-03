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
	printSessions(out, s.Sessions)
	return nil
}

func printSessions(out io.Writer, sessions []progress.Session) {
	if len(sessions) == 0 {
		return
	}
	_, _ = fmt.Fprint(out, "\nRecent sessions\n\n")
	for _, s := range sessions {
		attempts := "attempts"
		if s.Attempts == 1 {
			attempts = "attempt"
		}
		_, _ = fmt.Fprintf(out, "%-14s %2d %-8s %7.1f wpm %6.1f%%\n", s.Day, s.Attempts, attempts, s.WPM, s.Accuracy)
	}
	if len(sessions) > 1 {
		first, last := sessions[0], sessions[len(sessions)-1]
		_, _ = fmt.Fprintf(out, "%-26s %+7.1f wpm %+6.1f%%\n", "Trend", last.WPM-first.WPM, last.Accuracy-first.Accuracy)
	}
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
