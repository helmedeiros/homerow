package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPracticeNeedsAFile(t *testing.T) {
	var out, errOut bytes.Buffer

	if code := run([]string{"practice"}, nil, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "practice FILE") {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut.String())
	}
}

func TestPracticeReportsAMissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	missing := filepath.Join(t.TempDir(), "nope.go")

	code := run([]string{"--data", filepath.Join(t.TempDir(), "p.json"), "practice", missing}, nil, &out, &errOut)

	if code != 1 || !strings.Contains(errOut.String(), "nope.go") {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut.String())
	}
}

func TestPracticeListsWhatItCannotTake(t *testing.T) {
	var out, errOut bytes.Buffer
	data := filepath.Join(t.TempDir(), "p.json")

	code := run([]string{"--data", data, "practice", "-"}, strings.NewReader("naïve\n"), &out, &errOut)

	if code != 1 || !strings.Contains(errOut.String(), `line 1, column 3: "ï" cannot be typed`) {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut.String())
	}
	if _, err := os.Stat(data); !os.IsNotExist(err) {
		t.Fatal("a refused text should not touch the progress file")
	}
}

func TestPracticeTitleIsTheFileName(t *testing.T) {
	for path, want := range map[string]string{"-": "stdin", "src/app/main.go": "main.go"} {
		if got := practiceTitle(path); got != want {
			t.Errorf("practiceTitle(%q) = %q, want %q", path, got, want)
		}
	}
}
