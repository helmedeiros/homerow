package main

import (
	"strings"
	"testing"
)

func TestHeatMapShadesEachKeyByItsMisses(t *testing.T) {
	got := heatMap(map[rune]int{'f': 8, 'F': 0, 'J': 4, 'd': 1, '?': 2, '~': 6, ' ': 8, '\n': 3})

	want := strings.Join([]string{
		"` 1 2 3 4 5 6 7 8 9 0 - =",
		"▓ · · · · · · · · · · · ·",
		"   q w e r t y u i o p [ ] \\",
		"   · · · · · · · · · · · · ·",
		"    a s d f g h j k l ; '",
		"    · · ░ █ · · ▒ · · · ·",
		"     z x c v b n m , . /",
		"     · · · · · · · · · ░",
		"     space █  tab ·  enter ▒",
		"",
	}, "\n")
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestHeatMapIsEmptyWithoutMisses(t *testing.T) {
	if got := heatMap(map[rune]int{'f': 0}); got != "" {
		t.Fatalf("got %q", got)
	}
}
