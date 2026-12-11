package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/progress"
)

func text(s app.Stats) string {
	var out bytes.Buffer
	Write(&out, s)
	return out.String()
}

func TestReportListsEachModuleAndTheWholeCourse(t *testing.T) {
	got := text(app.Stats{
		Modules: []app.ModuleStats{
			{Number: 1, Title: "Home Row", Summary: progress.Summary{Lessons: 2, Done: 2, Stars: 4, BestWPM: 18.25, Accuracy: 96.5}},
			{Number: 2, Title: "Top Row", Summary: progress.Summary{Lessons: 1}},
		},
		Total: progress.Summary{Lessons: 3, Done: 2, Stars: 4, BestWPM: 18.25, Accuracy: 96.5},
	})

	want := "homerow · 66% progress · 4 stars\n\n" +
		"Module         Done    Stars  Best wpm  Accuracy\n" +
		"Home Row       2/2         4      18.2     96.5%\n" +
		"Top Row        0/1         0         —         —\n" +
		"All            2/3         4      18.2     96.5%\n\n" +
		"Weakest keys   none yet\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestReportNamesTheWeakestKeysAndShadesTheirMisses(t *testing.T) {
	got := text(app.Stats{
		Weakest:  []progress.Miss{{Key: 'j', Count: 3}, {Key: ' ', Count: 1}},
		Mistakes: map[rune]int{'j': 3, ' ': 1},
	})

	if !strings.Contains(got, "Weakest keys   j 3 · space 1\n\nMisses by key\n\n") || !strings.Contains(got, "    · · · · · · █ · · · ·\n") {
		t.Fatalf("got:\n%s", got)
	}
}

func TestReportShowsTheTrendOverRecentSessions(t *testing.T) {
	got := text(app.Stats{Sessions: []progress.Session{
		{Day: "2026-12-01", Attempts: 1, WPM: 12, Accuracy: 92},
		{Day: "2026-12-03", Attempts: 2, WPM: 16, Accuracy: 96},
	}})

	want := "\nRecent sessions\n\n" +
		"2026-12-01      1 attempt     12.0 wpm   92.0%\n" +
		"2026-12-03      2 attempts    16.0 wpm   96.0%\n" +
		"Trend                         +4.0 wpm   +4.0%\n"
	if !strings.HasSuffix(got, want) {
		t.Fatalf("got:\n%s\nwant suffix:\n%s", got, want)
	}
}

func TestOneSessionHasNoTrendYet(t *testing.T) {
	got := text(app.Stats{Sessions: []progress.Session{{Day: "2026-12-01", Attempts: 1, WPM: 12, Accuracy: 92}}})

	if !strings.HasSuffix(got, "attempt     12.0 wpm   92.0%\n") || strings.Contains(got, "Trend") {
		t.Fatalf("got:\n%s", got)
	}
}
