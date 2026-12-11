package report

import (
	"strings"

	"github.com/helmedeiros/homerow/internal/domain/keyboard"
)

var (
	shades  = []string{"·", "░", "▒", "▓", "█"}
	indents = []int{0, 3, 4, 5}
)

func HeatMap(mistakes map[rune]int) string {
	byKey, most := map[rune]int{}, 0
	for char, n := range mistakes {
		key, ok := keyboard.Lookup(char)
		if !ok || n <= 0 {
			continue
		}
		byKey[key.Base] += n
		most = max(most, byKey[key.Base])
	}
	if most == 0 {
		return ""
	}
	shade := func(key rune) string {
		return shades[(byKey[key]*(len(shades)-1)+most-1)/most]
	}
	var b strings.Builder
	for i, row := range append([]string{"`" + keyboard.Rows()[0]}, keyboard.Rows()[1:]...) {
		indent := strings.Repeat(" ", indents[i])
		keys, marks := make([]string, 0, len(row)), make([]string, 0, len(row))
		for _, key := range row {
			keys = append(keys, string(key))
			marks = append(marks, shade(key))
		}
		b.WriteString(indent + strings.Join(keys, " ") + "\n")
		b.WriteString(indent + strings.Join(marks, " ") + "\n")
	}
	b.WriteString("     space " + shade(' ') + "  tab " + shade('\t') + "  enter " + shade('\n') + "\n")
	return b.String()
}
