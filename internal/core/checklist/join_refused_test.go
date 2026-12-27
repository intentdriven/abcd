package checklist_test

import (
	"errors"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// join_refused_test.go — no write and no move puts a list the reader refuses at
// a list's names, the join of two files among them.

// patterned is a repository scanner config with one hard-fail pattern.
func patterned(t *testing.T, root, expr string) {
	t.Helper()
	plantScannerConfig(t, root, `{"patterns":{"planted_kind":{"regex":"`+expr+`","kind":"planted_kind","severity":"hard_fail"}}}`)
}

// twoTitles is a list not yet moved and one beside it, holding one id under
// two titles, so the join makes a second id.
func twoTitles(t *testing.T) string {
	t.Helper()
	root := newRepo(t)
	plant(t, abs(root, liveRel), marshal(t, listAt("20", open("slug", "A"))))
	plant(t, abs(root, oldRel), marshal(t, listAt("10", open("slug", "B"))))
	return root
}

// An id the join makes up that a secret pattern matches, where neither file's
// own id does, gives way to another: the read, the session start and the write
// all go through, and a later join finds the entry again.
func TestAMadeUpIDThatMatchesASecretPatternGivesWay(t *testing.T) {
	for name, tc := range map[string]struct {
		move  func(*testing.T, string) error
		added bool
	}{
		"a session start": {move: func(t *testing.T, root string) error {
			_, err := checklist.Protect(t.Context(), root)
			return err
		}},
		"a write": {move: func(_ *testing.T, root string) error { return addEntry(root, "added") }, added: true},
	} {
		t.Run(name, func(t *testing.T) {
			root := twoTitles(t)
			patterned(t, root, "slug-[0-9]")
			want := map[string]string{"slug": "A", "listed-again-2": "B"}
			wantTitles(t, "the read", checklist.Read(root).Checklist, want)
			if err := tc.move(t, root); err != nil {
				t.Fatal(err)
			}
			res := checklist.Read(root)
			if tc.added {
				want["added"] = titles(res.Checklist)["added"]
			}
			if res.Unread || res.PassedOver {
				t.Fatalf("the list the move saved does not read: %s", res.Reason)
			}
			wantTitles(t, "after the move", res.Checklist, want)
			// The old name's file put back is joined to the same entries.
			if err := os.RemoveAll(abs(root, oldRel)); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, oldRel), marshal(t, listAt("10", open("slug", "B"))))
			wantTitles(t, "joined again", checklist.Read(root).Checklist, want)
		})
	}
}

// refusedJoin checks what a join no write may save leaves: every file as it
// was, the entries still shown, and a refusal that says what clears it.
func refusedJoin(t *testing.T, root, clears string) {
	t.Helper()
	files := func() map[string]string {
		out := tierFiles(t, root)
		delete(out, "checklist.lock")
		return out
	}
	before := files()
	same := func(what string) {
		t.Helper()
		if after := files(); !maps.Equal(after, before) {
			t.Errorf("%s changed the files: %v", what, namesIn(t, root))
		}
	}
	var open *checklist.OpenError
	if _, err := checklist.Protect(t.Context(), root); !errors.As(err, &open) {
		t.Fatalf("a session start moved the list, or did not say why not: %v", err)
	}
	same("a session start")
	if res := checklist.Read(root); len(res.Checklist.Items) != 2 {
		t.Errorf("the entries are not shown: %s", res.Reason)
	}
	err := addEntry(root, "added")
	if err == nil || checklist.Wrote(err) || !strings.Contains(err.Error(), clears) {
		t.Fatalf("the write is not refused saying what clears it: %v", err)
	}
	same("the write")
}

// Two files that each read can make a list over what the reader takes.
func TestAJoinOverTheReadCapIsNotSaved(t *testing.T) {
	root := newRepo(t)
	one := listAt("20", open("one", strings.Repeat("a", 150)))
	two := listAt("10", open("two", strings.Repeat("b", 150)))
	plant(t, abs(root, liveRel), marshal(t, one))
	plant(t, abs(root, oldRel), marshal(t, two))
	t.Cleanup(checklist.SetReadCapForTest(int64(len(marshal(t, one))) + 60))
	refusedJoin(t, root, "move one of")
}

// Where the id that gives way is matched too, nothing is saved.
func TestAJoinWithNoCleanSecondIDIsNotSaved(t *testing.T) {
	root := twoTitles(t)
	patterned(t, root, "(slug|listed-again)-[0-9]")
	refusedJoin(t, root, "move one of")
}
