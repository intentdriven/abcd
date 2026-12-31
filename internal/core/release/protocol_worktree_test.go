package release_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/release"
)

// commitAsk matches a step's request for a commit: the verb, imperative, at the
// start of a sentence or after "and".
var commitAsk = regexp.MustCompile(`(^|[.:;] |and )[Cc]ommit (each|every|the|them)\b`)

// TestReceiptsProtocolNamesTheWorktreeForEveryCommit holds that no step of the
// release asks for a commit without saying where: an agent is refused one in a
// main checkout, so each such step names the release's worktree, and the first
// names the command that makes one and leaves a person's own terminal open.
func TestReceiptsProtocolNamesTheWorktreeForEveryCommit(t *testing.T) {
	armed := "jobs:\n  verify:\n    steps:\n      - run: |\n" +
		"          go run ./cmd/record-lint --release-gate \"$content\" \\\n" +
		"            --require-gate docs-currency-reviewer\n"
	for name, tc := range map[string]struct {
		workflow string
		asks     int
	}{
		"armed":   {armed, 4},
		"unarmed": {"jobs:\n  verify:\n    steps:\n      - run: go build ./...\n", 1},
		"absent":  {"", 1},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if tc.workflow != "" {
				writeWorkflow(t, root, tc.workflow)
			}
			p, err := release.ReceiptsProtocolFor(root)
			if err != nil {
				t.Fatal(err)
			}
			asks := 0
			for _, s := range p.Steps {
				if !commitAsk.MatchString(s) {
					continue
				}
				asks++
				if !strings.Contains(s, "worktree") {
					t.Errorf("a step asks for a commit and names no worktree:\n%s", s)
				}
				if asks > 1 {
					continue
				}
				for _, want := range []string{"`abcd ahoy worktree add <name>`", "main checkout", "own terminal"} {
					if !strings.Contains(s, want) {
						t.Errorf("the first step asking for a commit must carry %q:\n%s", want, s)
					}
				}
			}
			if asks != tc.asks {
				t.Errorf("%d steps ask for a commit, want %d:\n%s", asks, tc.asks, strings.Join(p.Steps, "\n"))
			}
		})
	}
}
