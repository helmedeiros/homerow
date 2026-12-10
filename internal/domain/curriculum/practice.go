package curriculum

import (
	"slices"
	"strings"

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
