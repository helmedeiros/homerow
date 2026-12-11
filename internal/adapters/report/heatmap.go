package report

import (
	"strings"

	"github.com/helmedeiros/homerow/internal/domain/keyboard"
)

var (
	shades  = []string{"·", "░", "▒", "▓", "█"}
	indents = []int{0, 3, 4, 5}
)

type Paint func(key rune, text string) string

func HeatMap(mistakes map[rune]int) string {
	return PaintedHeatMap(mistakes, func(_ rune, text string) string { return text })
}

func PaintedHeatMap(mistakes map[rune]int, paint Paint) string {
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
			keys = append(keys, paint(key, string(key)))
			marks = append(marks, paint(key, shade(key)))
		}
		b.WriteString(indent + strings.Join(keys, " ") + "\n")
		b.WriteString(indent + strings.Join(marks, " ") + "\n")
	}
	blanks := make([]string, 0, 3)
	for _, key := range []rune{' ', '\t', '\n'} {
		blanks = append(blanks, paint(key, KeyName(key)+" "+shade(key)))
	}
	b.WriteString("     " + strings.Join(blanks, "  ") + "\n")
	return b.String()
}
