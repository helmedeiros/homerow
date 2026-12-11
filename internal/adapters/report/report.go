package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func Write(out io.Writer, s app.Stats) {
	_, _ = io.WriteString(out, Overview(s))
	if heat := HeatMap(s.Mistakes); heat != "" {
		_, _ = io.WriteString(out, "\nMisses by key\n\n"+heat)
	}
	if sessions := Sessions(s.Sessions); sessions != "" {
		_, _ = io.WriteString(out, "\n"+sessions)
	}
}

func Overview(s app.Stats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "homerow · %d%% progress · %d stars\n\n", s.Total.Percent(), s.Total.Stars)
	fmt.Fprintf(&b, "%-14s %-7s %5s %9s %9s\n", "Module", "Done", "Stars", "Best wpm", "Accuracy")
	for _, m := range s.Modules {
		printSummary(&b, m.Title, m.Summary)
	}
	printSummary(&b, "All", s.Total)
	fmt.Fprintf(&b, "\nWeakest keys   %s\n", Weakest(s.Weakest))
	return b.String()
}

func Sessions(sessions []progress.Session) string {
	if len(sessions) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Recent sessions\n\n")
	for _, s := range sessions {
		attempts := "attempts"
		if s.Attempts == 1 {
			attempts = "attempt"
		}
		fmt.Fprintf(&b, "%-14s %2d %-8s %7.1f wpm %6.1f%%\n", s.Day, s.Attempts, attempts, s.WPM, s.Accuracy)
	}
	if len(sessions) > 1 {
		first, last := sessions[0], sessions[len(sessions)-1]
		fmt.Fprintf(&b, "%-26s %+7.1f wpm %+6.1f%%\n", "Trend", last.WPM-first.WPM, last.Accuracy-first.Accuracy)
	}
	return b.String()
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

func Weakest(misses []progress.Miss) string {
	if len(misses) == 0 {
		return "none yet"
	}
	parts := make([]string, len(misses))
	for i, m := range misses {
		parts[i] = fmt.Sprintf("%s %d", KeyName(m.Key), m.Count)
	}
	return strings.Join(parts, " · ")
}

func KeyName(key rune) string {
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
