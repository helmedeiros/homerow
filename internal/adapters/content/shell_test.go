package content_test

import (
	"testing"

	"github.com/helmedeiros/homerow/internal/adapters/content"
	"github.com/helmedeiros/homerow/internal/domain/curriculum"
)

func TestShellIsTheNinthModule(t *testing.T) {
	m := content.Course().Modules[8]

	if m.Number != 9 || m.Title != "Shell" || m.Lessons[0].Number != 241 || m.Lessons[0].Kind != curriculum.Intro {
		t.Fatalf("module = %d %q starting at %d", m.Number, m.Title, m.Lessons[0].Number)
	}
}

func TestShellVariablesQuotingAndFlags(t *testing.T) {
	teaches(t, map[int]string{
		242: `echo "hello $name"`, 243: `echo 'home is $HOME'`, 244: "--oneline",
		245: `cd "$dir" || exit 1`, 246: "set -euo pipefail",
	})
}

func TestShellPipesRedirectsAndSubstitution(t *testing.T) {
	teaches(t, map[int]string{
		247: "| uniq -c |", 248: "> test.log 2>&1", 249: `"$(date +%F)"`, 250: `>> report.txt`,
	})
}

func TestShellTestsLoopsAndFunctions(t *testing.T) {
	teaches(t, map[int]string{
		251: "if [[ -f go.mod ]]; then", 252: "for f in *.go; do", 253: "while IFS= read -r line; do", 254: `local name="$1"`,
	})
}
