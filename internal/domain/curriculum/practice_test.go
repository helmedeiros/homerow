package curriculum_test

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/helmedeiros/homerow/internal/domain/curriculum"
)

func TestPracticeBlocksSplitAtBlankLines(t *testing.T) {
	text := "package main\r\n\r\nfunc main() {  \n\tprintln(1)\n}\n\n\n\t\n"

	got := curriculum.PracticeBlocks(text)

	want := []string{"package main", "func main() {\n\tprintln(1)\n}"}
	if !slices.Equal(got, want) {
		t.Fatalf("blocks = %q, want %q", got, want)
	}
}

func TestLongBlocksAreCutIntoPieces(t *testing.T) {
	lines := make([]string, curriculum.PracticeLines+3)
	for i := range lines {
		lines[i] = "x"
	}

	got := curriculum.PracticeBlocks(strings.Join(lines, "\n"))

	if len(got) != 2 || strings.Count(got[0], "\n") != curriculum.PracticeLines-1 || got[1] != "x\nx\nx" {
		t.Fatalf("blocks = %q", got)
	}
}

func TestAPracticeLessonDrillsEachBlockAsCode(t *testing.T) {
	l := curriculum.PracticeLesson("main.go", "a := 1\n\nb := 2\n")

	if l.Number != 0 || l.Title != "main.go" || l.Kind != curriculum.Code || l.Validate() != nil {
		t.Fatalf("lesson = %+v, %v", l, l.Validate())
	}
	steps := l.Steps(rand.New(rand.NewPCG(1, 1)))
	if len(steps) != 2 || steps[0].Text != "a := 1" || steps[1].Kind != curriculum.DrillStep {
		t.Fatalf("steps = %+v", steps)
	}
}
