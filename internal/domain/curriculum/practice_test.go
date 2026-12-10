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

func TestCheckPracticeFindsWhatTheDrillCannotTake(t *testing.T) {
	text := "ok := true\nname := \"José\"\n\t" + strings.Repeat("x", curriculum.CodeWidth-3) + "\n\t" + strings.Repeat("y", curriculum.CodeWidth-4)

	got := curriculum.CheckPractice(text)

	want := []string{
		`line 2, column 13: "é" cannot be typed`,
		"line 3 is wider than 48 columns",
	}
	if len(got) != len(want) {
		t.Fatalf("problems = %v", got)
	}
	for i := range want {
		if got[i].Error() != want[i] {
			t.Errorf("problem %d = %q, want %q", i, got[i].Error(), want[i])
		}
	}
}

func TestCheckPracticeNeedsSomethingToType(t *testing.T) {
	got := curriculum.CheckPractice(" \n\t\n")

	if len(got) != 1 || got[0].Error() != "there is nothing to type" {
		t.Fatalf("problems = %v", got)
	}
	if got := curriculum.CheckPractice("fine"); len(got) != 0 {
		t.Fatalf("problems = %v", got)
	}
}
