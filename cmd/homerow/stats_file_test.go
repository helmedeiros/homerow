package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStatsReadsAProgressFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	saved := `{
  "version": 3,
  "lessons": {"1": {"completed": true}, "3": {"completed": true, "stars": 5, "wpm": 21.4, "accuracy": 98.5}},
  "mistakes": {"k": 4, "J": 2},
  "history": [
    {"lesson": 3, "at": "2026-12-02T09:00:00Z", "wpm": 18.4, "accuracy": 95.5},
    {"lesson": 3, "at": "2026-12-03T09:00:00Z", "wpm": 21.4, "accuracy": 98.5}
  ]
}`
	if err := os.WriteFile(path, []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer

	if code := run([]string{"--data", path, "stats"}, nil, &out, &errOut); code != 0 {
		t.Fatalf("exit code = %d: %s", code, errOut.String())
	}
	for _, want := range []string{
		"homerow · 0% progress · 5 stars",
		"Home Row       2/23        5      21.4     98.5%",
		"SQL            0/18        0         —         —",
		"Weakest keys   k 4 · J 2",
		"    · · · · · · ▒ █ · · ·",
		"Trend                         +3.0 wpm   +3.0%",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q:\n%s", want, out.String())
		}
	}
}

func TestStatsReportsACorruptProgressFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	_ = os.WriteFile(path, []byte(`{"version": 9}`), 0o600)
	var out, errOut bytes.Buffer

	if code := run([]string{"--data", path, "stats"}, nil, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "corrupt") {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut.String())
	}
}
