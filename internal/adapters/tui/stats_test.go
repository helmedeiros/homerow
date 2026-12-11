package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/helmedeiros/homerow/internal/adapters/memstore"
	"github.com/helmedeiros/homerow/internal/app"
	"github.com/helmedeiros/homerow/internal/domain/progress"
)

type switchableStore struct {
	app.ProgressStore
	broken bool
}

func (s *switchableStore) Load() (*progress.Board, error) {
	if s.broken {
		return nil, errors.New("disk on fire")
	}
	return s.ProgressStore.Load()
}

func TestSOnTheLessonListOpensTheStats(t *testing.T) {
	h := newHarness(t)

	h.send(runes("s"))

	if _, ok := h.current().(statsScreen); !ok {
		t.Fatalf("not on the stats screen:\n%s", h.view())
	}
	for _, want := range []string{"Module", "Home Row", "Weakest keys   none yet", "esc back"} {
		if !strings.Contains(h.view(), want) {
			t.Errorf("stats are missing %q:\n%s", want, h.view())
		}
	}
}

func TestEscLeavesTheStatsOnTheSameLesson(t *testing.T) {
	h := newHarness(t)
	h.send(special(tea.KeyDown))
	h.send(special(tea.KeyDown))
	before := h.current().(mapScreen).selected()

	h.send(runes("s"))
	h.send(special(tea.KeyEsc))

	m, ok := h.current().(mapScreen)
	if !ok || m.selected() != before {
		t.Fatalf("expected the lesson list on lesson %d:\n%s", before, h.view())
	}
}

func TestStatsCloseWithQOrSAndQuitWithCtrlC(t *testing.T) {
	for _, key := range []tea.KeyMsg{runes("q"), runes("s")} {
		h := newHarness(t)
		h.send(runes("s"))
		h.send(key)
		if _, ok := h.current().(mapScreen); !ok {
			t.Errorf("%v did not close the stats:\n%s", key, h.view())
		}
	}
	var s screen = statsScreen{}
	if _, cmd := s.Update(special(tea.KeyCtrlC)); message(cmd) != tea.Quit() {
		t.Fatal("ctrl+c should quit")
	}
	if _, cmd := s.Update(runes("x")); cmd != nil {
		t.Fatal("other keys should do nothing")
	}
}

func TestStatsThatCannotLoadStayOnTheLessonList(t *testing.T) {
	store := &switchableStore{ProgressStore: memstore.New()}
	h := newHarnessWith(t, store)
	store.broken = true

	h.send(runes("s"))

	if _, ok := h.current().(mapScreen); !ok || !strings.Contains(h.view(), "disk on fire") {
		t.Fatalf("expected the error on the lesson list:\n%s", h.view())
	}
}

func TestTheLessonListMentionsTheStats(t *testing.T) {
	if view := newMapScreen(sampleOverview()).View(); !strings.Contains(view, "s stats") {
		t.Fatalf("help line is missing the stats key:\n%s", view)
	}
}

func TestTheHeatMapSitsBesideTheTable(t *testing.T) {
	s := statsScreen{stats: app.Stats{
		Modules:  []app.ModuleStats{{Number: 1, Title: "Home Row", Summary: progress.Summary{Lessons: 2}}},
		Total:    progress.Summary{Lessons: 2},
		Weakest:  []progress.Miss{{Key: 'j', Count: 3}},
		Mistakes: map[rune]int{'j': 3},
		Sessions: []progress.Session{{Day: "2026-12-01", Attempts: 1, WPM: 12, Accuracy: 92}},
	}}

	lines := strings.Split(s.View(), "\n")

	if !strings.HasSuffix(strings.TrimRight(lines[2], " "), "Misses by key") || !strings.HasPrefix(lines[2], "Module") {
		t.Fatalf("expected the heat map beside the table:\n%s", s.View())
	}
	for _, line := range lines {
		if width := len([]rune(line)); width > 80 {
			t.Errorf("line is %d columns wide: %q", width, line)
		}
	}
}

func TestTheHeatMapIsPaintedInFingerColours(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })

	s := statsScreen{stats: app.Stats{Mistakes: map[rune]int{'a': 1}}}

	for _, want := range []string{"38;2;59;130;246m█", "38;2;239;68;68m"} {
		if !strings.Contains(s.View(), want) {
			t.Errorf("missing %q in %q", want, s.View())
		}
	}
	if missed, clean := paintHeat('a', "█"), paintHeat('a', "·"); missed == clean || !strings.Contains(clean, "[2;") {
		t.Errorf("a key without misses should be faint: %q", clean)
	}
}

func TestStatsAfterALessonShowTheAttemptAndItsMisses(t *testing.T) {
	h := newHarness(t)
	h.send(startLessonMsg{number: 4})
	h.send(runes("x"))
	h.typeDrill()
	h.send(special(tea.KeyEsc))

	h.send(runes("s"))

	view := h.view()
	for _, want := range []string{"Recent sessions", " 1 attempt ", "Misses by key", "█"} {
		if !strings.Contains(view, want) {
			t.Errorf("stats are missing %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "none yet") {
		t.Errorf("the miss is not among the weakest keys:\n%s", view)
	}
	h.send(special(tea.KeyEsc))
	if got := h.current().(mapScreen).selected(); got != 5 {
		t.Fatalf("selected = %d, want 5", got)
	}
}
