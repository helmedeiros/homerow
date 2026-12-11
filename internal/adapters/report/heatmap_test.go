package report

import (
	"strings"
	"testing"
)

func TestHeatMapShadesEachKeyByItsMisses(t *testing.T) {
	got := HeatMap(map[rune]int{'f': 8, 'F': 0, 'J': 4, 'd': 1, '?': 2, '~': 6, ' ': 8, '\n': 3})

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
	if got := HeatMap(map[rune]int{'f': 0}); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestKeyNamesSpellOutTheBlankKeys(t *testing.T) {
	for key, want := range map[rune]string{' ': "space", '\t': "tab", '\n': "enter", 'q': "q", 'Q': "Q"} {
		if got := KeyName(key); got != want {
			t.Errorf("KeyName(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestHeatMapLetsTheCallerPaintEachKey(t *testing.T) {
	paint := func(key rune, text string) string { return "<" + KeyName(key) + ":" + text + ">" }

	got := PaintedHeatMap(map[rune]int{'f': 2, '\n': 1}, paint)

	for _, want := range []string{"<f:f>", "<f:█>", "<g:·>", "<space:space ·>", "<enter:enter ▒>"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
