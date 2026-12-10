package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/helmedeiros/homerow/internal/adapters/content"
	"github.com/helmedeiros/homerow/internal/adapters/memstore"
	"github.com/helmedeiros/homerow/internal/app"
)

func newPracticeHarness(t *testing.T, text string) *harness {
	t.Helper()
	clock := newClock()
	store := memstore.New()
	trainer := app.NewTrainer(content.Catalog{}, store, func() uint64 { return 7 })
	plan, err := trainer.Practice("main.go", text)
	if err != nil {
		t.Fatal(err)
	}
	m := NewPractice(trainer, plan, Options{Now: clock.Now, Seed: func() uint64 { return 7 }, tick: manualTicks})
	h := &harness{t: t, model: m, clock: clock, store: store}
	h.run(m.Init())
	return h
}

func quits(h *harness, msg tea.Msg) bool {
	_, cmd := h.model.Update(msg)
	if cmd == nil {
		return false
	}
	next := cmd()
	if _, ok := next.(tea.QuitMsg); ok {
		return true
	}
	if _, ok := next.(leaveLessonMsg); ok {
		_, cmd = h.model.Update(next)
		_, ok = cmd().(tea.QuitMsg)
		return ok
	}
	return false
}

func TestPracticeOpensStraightOnTheFirstBlock(t *testing.T) {
	h := newPracticeHarness(t, "x := 1\n\ny := 2\n")

	view := h.view()
	if !strings.Contains(view, "Practice · main.go") || !strings.Contains(view, "x := 1") {
		t.Fatalf("view:\n%s", view)
	}
	if !quits(h, special(tea.KeyEsc)) {
		t.Fatal("esc should quit a practice run")
	}
}

func TestPracticeShowsSpeedWithoutStarsAndCanRunAgain(t *testing.T) {
	h := newPracticeHarness(t, "x := 1\n\ny := 2\n")

	h.typeDrill()
	h.typeDrill()

	view := h.view()
	if !strings.Contains(view, "wpm") || strings.Contains(view, "★") || !strings.Contains(view, "enter done · r again") {
		t.Fatalf("view:\n%s", view)
	}
	board, _ := h.store.Load()
	if len(board.History()) != 1 || len(board.Entries()) != 0 {
		t.Fatalf("history = %v, entries = %v", board.History(), board.Entries())
	}

	h.send(runes("r"))
	if !strings.Contains(h.view(), "x := 1") {
		t.Fatalf("r should start the text again:\n%s", h.view())
	}
}

func TestPracticeQuitsAfterTheResults(t *testing.T) {
	h := newPracticeHarness(t, "x := 1\n")
	h.typeDrill()

	if !quits(h, special(tea.KeyEnter)) {
		t.Fatalf("enter should quit after the results:\n%s", h.view())
	}
}
