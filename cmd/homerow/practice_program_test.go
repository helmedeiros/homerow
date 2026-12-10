package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"

	"github.com/helmedeiros/homerow/internal/adapters/content"
	"github.com/helmedeiros/homerow/internal/adapters/filestore"
	"github.com/helmedeiros/homerow/internal/adapters/tui"
	"github.com/helmedeiros/homerow/internal/app"
)

const goFile = `package main

func main() {
	for i := range 3 {
		println(i)
	}
}
`

func typeBlock(tm *teatest.TestModel, block string) {
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		tm.Type(strings.TrimLeft(line, "\t "))
		if i < len(lines)-1 {
			tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
		}
	}
}

func TestPractisingARealGoFileSavesTheAttempt(t *testing.T) {
	dir := t.TempDir()
	source, data := filepath.Join(dir, "main.go"), filepath.Join(dir, "progress.json")
	if err := os.WriteFile(source, []byte(goFile), 0o600); err != nil {
		t.Fatal(err)
	}
	text, _ := readPractice(source, nil)
	trainer := app.NewTrainer(content.Catalog{}, filestore.New(data), func() uint64 { return 1 })
	plan, err := trainer.Practice(practiceTitle(source), string(text))
	if err != nil {
		t.Fatal(err)
	}
	tm := teatest.NewTestModel(t, tui.NewPractice(trainer, plan, tuiOptions()), teatest.WithInitialTermSize(100, 40))

	waitFor(t, tm, "Practice · main.go")
	tm.Type("pakc")
	for range 2 {
		tm.Send(tea.KeyMsg{Type: tea.KeyBackspace})
	}
	tm.Type("ckage main")
	waitFor(t, tm, "func main() {")
	typeBlock(tm, plan.Steps[1].Text)
	waitFor(t, tm, "enter done · r again")
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})
	tm.WaitFinished(t, teatest.WithFinalTimeout(5*time.Second))

	board, err := filestore.New(data).Load()
	if err != nil {
		t.Fatal(err)
	}
	if h := board.History(); len(h) != 1 || h[0].Lesson != app.PracticeLesson || h[0].Accuracy >= 100 {
		t.Fatalf("history = %+v", h)
	}
	if board.Mistakes()['k'] == 0 || len(board.Entries()) != 0 {
		t.Fatalf("mistakes = %v, entries = %v", board.Mistakes(), board.Entries())
	}
}
