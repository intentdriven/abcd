package capture

import (
	"errors"
	"strings"
	"testing"
)

// The hand-back's need on the issue (iss-2612100701545475;
// dcn-2612100722567241): a drive's hand-back that is not a judgement's, taken
// in by a person's next drain, writes `handed_back:` holding what the
// hand-back needs onto the open issue and changes nothing else in the record.

// TestTheHandedBackLineIsTheOnlyChangeToTheRecord: the need is one line added
// to the frontmatter, every other byte of the record kept; the reader carries
// it on the Issue; writing the same need again writes nothing, and a new need
// replaces the old one, naming it. No decision_needed: is written.
func TestTheHandedBackLineIsTheOnlyChangeToTheRecord(t *testing.T) {
	f := newDrainFixture(t)
	f.file("iss-1", SeverityMinor, "bug", "guard the owner check in the hook")
	path := f.recordOf("iss-1")
	before := readFile(t, path)

	const need = "handed back as stuck at validate (preflight): its preflight failed 3 times in a row\nthe run's log: abcd implement status --run run-2612100000000001"
	res, err := MarkHandedBack(HandedBackRequest{RepoRoot: f.repo, IssuesRoot: f.ir, ID: "iss-1", Need: need})
	if err != nil {
		t.Fatalf("MarkHandedBack: %v", err)
	}
	const folded = "handed back as stuck at validate (preflight): its preflight failed 3 times in a row the run's log: abcd implement status --run run-2612100000000001"
	if res.Need != folded || res.Unchanged || res.Previous != "" || res.Status != StateOpen {
		t.Fatalf("the result names the folded need written: %+v", res)
	}
	after := readFile(t, path)
	line := ""
	for _, ln := range strings.SplitAfter(after, "\n") {
		if strings.HasPrefix(ln, "handed_back: ") {
			line = ln
		}
	}
	if line == "" || strings.Replace(after, line, "", 1) != before {
		t.Fatalf("the record gains the handed_back: line and nothing else:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if strings.Contains(after, "decision_needed:") {
		t.Fatalf("the need is written as a decision marker:\n%s", after)
	}
	lr, err := List(ListRequest{RepoRoot: f.repo, IssuesRoot: f.ir, State: StateOpen})
	if err != nil || len(lr.Issues) != 1 || len(lr.Skipped) != 0 || lr.Issues[0].HandedBack != folded || lr.Issues[0].DecisionNeeded != "" {
		t.Fatalf("the reader carries the need: %+v (skipped %v) %v", lr.Issues, lr.Skipped, err)
	}
	if held, err := HandedBackHolds(f.repo, "iss-1", need); err != nil || !held {
		t.Fatalf("the record holds the need as written: %v %v", held, err)
	}

	again, err := MarkHandedBack(HandedBackRequest{RepoRoot: f.repo, IssuesRoot: f.ir, ID: "iss-1", Need: need})
	if err != nil || !again.Unchanged || readFile(t, path) != after {
		t.Fatalf("the same need again writes nothing: %+v %v", again, err)
	}
	other, err := MarkHandedBack(HandedBackRequest{RepoRoot: f.repo, IssuesRoot: f.ir, ID: "iss-1", Need: "a user-visible change to look at: the page gains a flag"})
	if err != nil || other.Previous != folded || other.Unchanged {
		t.Fatalf("a new need replaces the old one, naming it: %+v %v", other, err)
	}
	if got := readFile(t, path); strings.Count(got, "handed_back: ") != 1 || !strings.Contains(got, "the page gains a flag") {
		t.Fatalf("one line, the new need:\n%s", got)
	}
}

// TestTheHandedBackLineIsRefusedWithNothingWritten: an empty need, a
// malformed id, an id the ledger does not hold and a record that is not open
// are each refused, and the record is left as it was.
func TestTheHandedBackLineIsRefusedWithNothingWritten(t *testing.T) {
	f := newDrainFixture(t)
	f.file("iss-1", SeverityMinor, "bug", "guard the owner check in the hook")
	path := f.recordOf("iss-1")
	before := readFile(t, path)
	for _, req := range []HandedBackRequest{
		{ID: "iss-1", Need: " \n\t "},
		{ID: "iss-1/../x", Need: "a need"},
		{ID: "iss-9", Need: "a need"},
	} {
		req.RepoRoot, req.IssuesRoot = f.repo, f.ir
		if _, err := MarkHandedBack(req); err == nil {
			t.Errorf("%+v is not refused", req)
		}
	}
	if readFile(t, path) != before {
		t.Fatal("a refused need changed the record")
	}
	if _, err := Resolve(ResolveRequest{RepoRoot: f.repo, IssuesRoot: f.ir, ID: "iss-1", Resolution: "fixed", Impact: "fix"}); err != nil {
		t.Fatalf("resolving the fixture: %v", err)
	}
	_, err := MarkHandedBack(HandedBackRequest{RepoRoot: f.repo, IssuesRoot: f.ir, ID: "iss-1", Need: "a need"})
	if !errors.Is(err, ErrTransitionConflict) {
		t.Fatalf("a record that is not open is refused as a transition conflict: %v", err)
	}
}
