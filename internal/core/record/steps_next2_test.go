package record

import (
	"strings"
	"testing"
)

// steppedIntent writes a ready itd-8 whose one open spec, spc-6, carries body.
func steppedIntent(t *testing.T, body string) string {
	t.Helper()
	repo := t.TempDir()
	intentFixture(t, repo, "planned", "itd-8", "stepless",
		"---\nid: itd-8\nslug: stepless\nspec_id: spc-6\nkind: standalone\n---\n\n# S\n\n## Scope Conditions\n\nNone stated.\n\n## Acceptance Criteria\n\n- **Given** x, **then** y.\n"+recordGrounds)
	write(t, repo, ".abcd/development/specs/open/spc-6-stepless.md",
		"---\nid: spc-6\nslug: stepless\nintent: itd-8\n---\n# stepless\n\nA real body: build the thing against these words.\n"+body)
	return repo
}

// TestASpecWithNoStepsIsSentToItsClose: a spec that lists no steps is built as one,
// so once its intent is ready the close is the next move.
func TestASpecWithNoStepsIsSentToItsClose(t *testing.T) {
	repo := steppedIntent(t, "")
	for _, id := range []string{"itd-8", "spc-6"} {
		d, err := Describe(repo, id)
		if err != nil {
			t.Fatal(err)
		}
		if d.NextCommand != "abcd spec close spc-6" {
			t.Errorf("%s: a spec with no steps closes next: %q %v", id, d.NextCommand, d.NextMoves)
		}
	}
}

// TestStepsThatCannotBeReadAreNotSentToTheClose: a Steps section the parser refuses
// says nothing about what is landed, so the next move is never the close; it sends the
// reader to `abcd intent ready`, whose steps row names the fault and its remedy.
func TestStepsThatCannotBeReadAreNotSentToTheClose(t *testing.T) {
	repo := steppedIntent(t, "\n## Steps\n\nA stray line of prose.\n1. **The parser**\n   - packages: internal/core/spec\n   - tests: the parser\n")
	for _, id := range []string{"itd-8", "spc-6"} {
		d, err := Describe(repo, id)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(d.NextCommand, "spec close") {
			t.Errorf("%s: unreadable steps are sent to the close: %q %v", id, d.NextCommand, d.NextMoves)
		}
		if d.NextCommand != "abcd intent ready itd-8" {
			t.Errorf("%s: the next command reads the steps' fault: %q", id, d.NextCommand)
		}
		if moves := strings.Join(d.NextMoves, "\n"); !strings.Contains(moves, "could not be read") || !strings.Contains(moves, "spc-6") {
			t.Errorf("%s: the move says the steps could not be read: %v", id, d.NextMoves)
		}
	}
}
