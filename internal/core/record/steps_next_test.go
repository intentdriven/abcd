package record

import (
	"strings"
	"testing"
)

// TestTheNextMoveNamesAStepNotYetLanded: a ready intent whose open spec still has a
// step without `landed:` is sent to build that step, not to close the spec; once
// every step carries `landed:`, the close is the next move.
func TestTheNextMoveNamesAStepNotYetLanded(t *testing.T) {
	repo := t.TempDir()
	intentFixture(t, repo, "planned", "itd-7", "stepped",
		"---\nid: itd-7\nslug: stepped\nspec_id: spc-5\nkind: standalone\n---\n\n# S\n\n## Scope Conditions\n\nNone stated.\n\n## Acceptance Criteria\n\n- **Given** x, **then** y.\n"+recordGrounds)
	const head = "---\nid: spc-5\nslug: stepped\nintent: itd-7\n---\n# stepped\n\nA real body: build the thing against these words.\n\n## Steps\n\n" +
		"1. **The parser**\n   - packages: internal/core/spec\n   - tests: the parser\n   - landed: #12\n" +
		"2. **The live run**\n   - packages: internal/core/runner\n   - tests: a receipt\n"
	write(t, repo, ".abcd/development/specs/open/spc-5-stepped.md", head)
	for _, id := range []string{"itd-7", "spc-5"} {
		d, err := Describe(repo, id)
		if err != nil {
			t.Fatal(err)
		}
		if d.NextCommand == "abcd spec close spc-5" {
			t.Errorf("%s: a spec with step 2 not landed is sent to its close: %q %v", id, d.NextCommand, d.NextMoves)
		}
		if d.NextCommand != "abcd build itd-7" {
			t.Errorf("%s: the next command builds the step still owed: %q", id, d.NextCommand)
		}
		moves := strings.Join(d.NextMoves, "\n")
		if !strings.Contains(moves, "step 2") || !strings.Contains(moves, "The live run") || !strings.Contains(moves, "spec close spc-5") {
			t.Errorf("%s: the move names the step not landed and when the close comes: %v", id, d.NextMoves)
		}
	}
	write(t, repo, ".abcd/development/specs/open/spc-5-stepped.md", head+"   - landed: abc1234\n")
	for _, id := range []string{"itd-7", "spc-5"} {
		d, err := Describe(repo, id)
		if err != nil {
			t.Fatal(err)
		}
		if d.NextCommand != "abcd spec close spc-5" {
			t.Errorf("%s: every step landed, the close is next: %q %v", id, d.NextCommand, d.NextMoves)
		}
	}
}
