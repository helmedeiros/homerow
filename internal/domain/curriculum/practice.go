package curriculum

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/helmedeiros/homerow/internal/domain/keyboard"
)

const (
	PracticeLines = 12
	practiceGoal  = 8
)

func PracticeBlocks(text string) []string {
	var blocks []string
	var block []string
	flush := func() {
		for len(block) > 0 {
			n := min(len(block), PracticeLines)
			blocks = append(blocks, strings.Join(block[:n], "\n"))
			block = block[n:]
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line == "" {
			flush()
			continue
		}
		block = append(block, line)
	}
	flush()
	return blocks
}

func PracticeLesson(title, text string) Lesson {
	blocks := PracticeBlocks(text)
	var keys []rune
	for _, r := range Typed(strings.Join(blocks, "\n")) {
		keys = append(keys, r)
		if key, ok := keyboard.Lookup(r); ok && key.Shifted {
			keys = append(keys, key.Base)
		}
	}
	slices.Sort(keys)
	return Lesson{Title: title, Kind: Code, Snippets: blocks, Keys: slices.Compact(keys), GoalWPM: practiceGoal}
}

const CodeWidth = 48

type Problem struct {
	Line   int
	Column int
	Reason string
}

func (p Problem) Error() string {
	switch {
	case p.Line == 0:
		return p.Reason
	case p.Column == 0:
		return fmt.Sprintf("line %d %s", p.Line, p.Reason)
	default:
		return fmt.Sprintf("line %d, column %d: %s", p.Line, p.Column, p.Reason)
	}
}

func CheckPractice(text string) []Problem {
	if len(PracticeBlocks(text)) == 0 {
		return []Problem{{Reason: "there is nothing to type"}}
	}
	var problems []Problem
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimRight(line, " \t\r")
		for column, r := range []rune(line) {
			if _, ok := keyboard.Lookup(r); !ok {
				problems = append(problems, Problem{Line: i + 1, Column: column + 1, Reason: fmt.Sprintf("%q cannot be typed", string(r))})
			}
		}
		if width := utf8.RuneCountInString(strings.ReplaceAll(line, "\t", "    ")); width > CodeWidth {
			problems = append(problems, Problem{Line: i + 1, Reason: fmt.Sprintf("is wider than %d columns", CodeWidth)})
		}
	}
	return problems
}
