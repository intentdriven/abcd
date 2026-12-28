package cli

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/surface"
)

// checklist_dropped_heads_test.go — what a person and a session are told about
// the drop tips' file (iss-2612241552008275).

// TestChecklistSaysAtTheTerminalThatTheTipsFileWasPassedOver: the list reads
// clean, so only a line of its own tells anyone.
func TestChecklistSaysAtTheTerminalThatTheTipsFileWasPassedOver(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	heads := filepath.Join(root, filepath.FromSlash(checklist.TierRelPath+"/checklist.dropped-heads.json"))
	if err := os.WriteFile(heads, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	const line = "checklist.dropped-heads.json were passed over"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "Drop tips passed over"},
		{[]string{"--list"}, "Drop tips passed over"},
		{[]string{"show", "build-the-verbs"}, line},
		{[]string{"render"}, line},
	} {
		if out := mustChecklist(t, tc.args...); !strings.Contains(out, tc.want) {
			t.Errorf("checklist %v does not say %q:\n%s", tc.args, tc.want, out)
		}
	}
	if so := hookStart(t, root, "startup"); !strings.Contains(so, line) {
		t.Errorf("a session start does not say %q:\n%s", line, so)
	}
}

// TestChecklistUnreadableExplainsTheTipsFileApartFromTheList: nobody is told to
// move a healthy list aside over a bad tips' file.
func TestChecklistUnreadableExplainsTheTipsFileApartFromTheList(t *testing.T) {
	e, ok := refusal.Lookup(refusal.ChecklistUnreadable)
	if !ok {
		t.Fatal("checklist/unreadable is not registered")
	}
	text := strings.Join(strings.Fields(e.Explanation), " ")
	for _, want := range []string{
		"If the list cannot be read",
		"If only the drop tips",
		"leave the list and checklist.last-good.json where they are",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the explanation does not say %q:\n%s", want, e.Explanation)
		}
	}
}

// TestChecklistWritersNameTheTipsFileTheyWrite: the sentence of add and of
// set, which the reference and the command list render, names every file they
// write.
func TestChecklistWritersNameTheTipsFileTheyWrite(t *testing.T) {
	for _, path := range []string{"abcd checklist add", "abcd checklist set"} {
		sentence, ok := surface.SentenceFor(path)
		if !ok {
			t.Fatalf("%s has no sentence", path)
		}
		if !strings.Contains(sentence, "and checklist.dropped-heads.json; refuses") {
			t.Errorf("%s does not name the tips file it writes: %s", path, sentence)
		}
	}
}

// TestChecklistSetReadsNoTipForABranchItAlreadyNamed: a change other than a
// drop fills in no missing tip, so the branch stays owed up to the item's next
// drop, which is what the refusal and the pages tell the person.
func TestChecklistSetReadsNoTipForABranchItAlreadyNamed(t *testing.T) {
	root := checklistCheckout(t)
	gitAt(t, root, "-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "seed")
	gitAt(t, root, "branch", "feat/superseded")
	gitAt(t, root, "branch", "feat/second")
	mustChecklist(t, "add", "Superseded", "--owner-ref", "branch:feat/superseded")
	mustChecklist(t, "set", "superseded", "--state", "dropped")
	heads := filepath.Join(root, filepath.FromSlash(checklist.TierRelPath+"/checklist.dropped-heads.json"))
	if err := os.Rename(heads, heads+".aside"); err != nil {
		t.Fatal(err)
	}
	set := func(args ...string) map[string]string {
		t.Helper()
		return decodeJSON[checklistItemOutput](t, mustChecklist(t, append(append([]string{"set", "superseded"}, args...), "--json")...)).Item.DroppedHeads
	}
	if h := set("--owner-ref", "pr:9"); len(h) != 0 {
		t.Errorf("a change of references recorded %v with no new drop", h)
	}
	if h := set("--owner-ref", "branch:feat/second"); len(h) != 1 || h["feat/second"] == "" {
		t.Errorf("a newly named branch recorded %v, want feat/second alone", h)
	}
	if h := set("--state", "dropped"); len(h) != 2 {
		t.Errorf("dropping the item again recorded %v, want both branches", h)
	}
}

// TestChecklistWriteNamesTheTipsFileGitTracks: where git holds the tips' file
// and neither list file, the refusal names it, so there is something to untrack.
func TestChecklistWriteNamesTheTipsFileGitTracks(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "Build the verbs")
	rel := checklist.TierRelPath + "/checklist.dropped-heads.json"
	heads := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.WriteFile(heads, []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "add", "-f", rel)
	_, errOut, code := runChecklist(t, "add", "A second item")
	if code != 2 {
		t.Fatalf("add over a tracked tips file: exit %d\n%s", code, errOut)
	}
	if want := "git rm --cached -r -f -- ':(top,literal)" + rel + "'"; !strings.Contains(errOut, want) {
		t.Errorf("the refusal does not say %q:\n%s", want, errOut)
	}
}

// TestChecklistSetAnswersTheCommitsTheFileHolds: a drop repeated after the
// branch was deleted reads no commit anew, and the file keeps the one it had.
// The answer of `set` is the item as stored, the same as `show` gives.
func TestChecklistSetAnswersTheCommitsTheFileHolds(t *testing.T) {
	root := checklistCheckout(t)
	gitAt(t, root, "-c", "user.email=t@example.com", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "seed")
	gitAt(t, root, "branch", "feat/superseded")
	mustChecklist(t, "add", "Superseded", "--owner-ref", "branch:feat/superseded")
	mustChecklist(t, "set", "superseded", "--state", "dropped")
	gitAt(t, root, "branch", "-q", "-D", "feat/superseded")
	set := decodeJSON[checklistItemOutput](t, mustChecklist(t, "set", "superseded", "--state", "dropped", "--json")).Item.DroppedHeads
	show := decodeJSON[checklistItemOutput](t, mustChecklist(t, "show", "superseded", "--json")).Item.DroppedHeads
	if len(show) != 1 || !maps.Equal(set, show) {
		t.Errorf("set answered %v and show gives %v", set, show)
	}
}

// TestASessionStartSaysTheTipsFileWasPassedOverWhateverElseFits: at every size
// of the checklist's part, the sentence is in the context or on stderr.
func TestASessionStartSaysTheTipsFileWasPassedOverWhateverElseFits(t *testing.T) {
	const inReason = "so no tip holds, one the list itself carries included."
	for name, lay := range map[string]func(t *testing.T) string{
		"one clean list": func(t *testing.T) string {
			root := checklistCheckout(t)
			mustChecklist(t, "add", "Build the verbs")
			return root
		},
		"two lists and a move not made": func(t *testing.T) string { return differing(t, 8, 8) },
	} {
		t.Run(name, func(t *testing.T) {
			root := lay(t)
			if err := os.WriteFile(checklistPath(root, ".abcd/.work.local/checklist.dropped-heads.json"), []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
			full, _ := startPart(root, 1<<20)
			for budget := 0; budget <= len(full)+10; budget += 7 {
				text, errs := startPart(root, budget)
				if !strings.Contains(text, inReason) && !strings.Contains(text+errs, checklist.TipsPassedOverLine) {
					t.Fatalf("within %d bytes nothing says the drop tips were passed over\ncontext: %q\nstderr: %q", budget, text, errs)
				}
			}
		})
	}
}
