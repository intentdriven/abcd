package receipt

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/refusal"
)

// reasonOf is the gate's reason for refusing err, or "" when err admits.
func reasonOf(t *testing.T, err error) Reason {
	t.Helper()
	if err == nil {
		return ""
	}
	var r *Refusal
	if !errors.As(err, &r) {
		t.Fatalf("Consume failed without a gate refusal: %v", err)
	}
	if refusal.CodeOf(err) != refusal.DryRunRequired {
		t.Errorf("the refusal carries %q, want %q", refusal.CodeOf(err), refusal.DryRunRequired)
	}
	return r.Reason
}

func TestConsumeAdmitsOnlyAFreshMatchingDryRunAndOnlyOnce(t *testing.T) {
	repo := t.TempDir()
	file := filepath.Join(repo, "record.md")
	if err := os.WriteFile(file, []byte("before\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := Checkout(repo)
	call := Call{Command: "capture resolve", Args: []string{"iss-1", "fixed", "--impact=fix"}}
	targets := []Target{{Show: "record.md", Abs: file}, {Show: "gone.md", Abs: filepath.Join(repo, "gone.md")}}
	observe := func() State { return Observe("abc123", targets) }

	if got := reasonOf(t, Consume(s, call, observe())); got != Missing {
		t.Fatalf("a real run with no dry run: reason %q, want %q", got, Missing)
	}
	if _, err := Record(s, call, observe()); err != nil {
		t.Fatal(err)
	}
	other := Call{Command: "capture resolve", Args: []string{"iss-1", "another note", "--impact=fix"}}
	if got := reasonOf(t, Consume(s, other, observe())); got != Missing {
		t.Fatalf("another call over the same state: reason %q, want %q", got, Missing)
	}
	if err := Consume(s, call, observe()); err != nil {
		t.Fatalf("the real run after a matching dry run was refused: %v", err)
	}
	if got := reasonOf(t, Consume(s, call, observe())); got != Missing {
		t.Fatalf("a second real run on one dry run: reason %q, want %q", got, Missing)
	}

	if _, err := Record(s, call, observe()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("after\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Consume(s, call, observe())
	if got := reasonOf(t, err); got != Mismatch {
		t.Fatalf("a real run over a changed file: reason %q, want %q", got, Mismatch)
	}
	var r *Refusal
	if errors.As(err, &r) && (len(r.Changed) != 1 || r.Changed[0] != "record.md") {
		t.Errorf("the mismatch names %v, want [record.md]", r.Changed)
	}
	if _, err := Record(s, call, observe()); err != nil {
		t.Fatal(err)
	}
	if got := reasonOf(t, Consume(s, call, Observe("def456", targets))); got != Mismatch {
		t.Fatalf("a real run at another HEAD: reason %q, want %q", got, Mismatch)
	}

	if _, err := Record(s, call, observe()); err != nil {
		t.Fatal(err)
	}
	defer func(was func() time.Time) { now = was }(now)
	now = func() time.Time { return time.Now().Add(Bound + time.Second) }
	if got := reasonOf(t, Consume(s, call, observe())); got != Stale {
		t.Fatalf("a real run past the bound: reason %q, want %q", got, Stale)
	}
}

func TestTheHomeStoreKeepsItsReceiptsInAbcdsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	s, err := Home()
	if err != nil {
		t.Fatal(err)
	}
	call := Call{Command: "history discard", Args: []string{"x.raw", "--pending=true"}}
	if _, err := Record(s, call, Observe("", nil)); err != nil {
		t.Fatal(err)
	}
	got, _ := filepath.Glob(filepath.Join(abcdhome.Path(home, HomeLeaf), "*.json"))
	if len(got) != 1 {
		t.Fatalf("the home store holds %v, want one receipt", got)
	}
	if fi, err := os.Stat(filepath.Dir(got[0])); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("the home store's mode is %v (%v), want 0700", fi.Mode().Perm(), err)
	}
	if err := Consume(s, call, Observe("", nil)); err != nil {
		t.Fatalf("the real run after its dry run was refused: %v", err)
	}
}

// TestAReceiptDatedAheadOfTheClockIsRefusedAsSuch: a receipt written more than
// a minute ahead of the clock (the clock stepped back since the dry run) is
// refused under its own reason and wording, never as one older than the bound.
func TestAReceiptDatedAheadOfTheClockIsRefusedAsSuch(t *testing.T) {
	s := Checkout(t.TempDir())
	call := Call{Command: "capture wontfix", Args: []string{"iss-1", "declined"}}
	st := Observe("abc123", nil)
	if _, err := Record(s, call, st); err != nil {
		t.Fatal(err)
	}
	real := now
	t.Cleanup(func() { now = real })
	now = func() time.Time { return real().Add(-2 * time.Minute) }
	err := Consume(s, call, st)
	if got := reasonOf(t, err); got != Future {
		t.Errorf("a receipt dated two minutes ahead: reason %q, want %q", got, Future)
	}
	if err != nil && (strings.Contains(err.Error(), "older than") || !strings.Contains(err.Error(), "ahead of")) {
		t.Errorf("the refusal reads %q, want it to say the dry run is dated ahead of the clock", err.Error())
	}
}

// TestAReceiptBehindASymlinkedLevelAdmitsNothing: the checkout store is read
// only through real directories, as it is written, so a receipt that stands
// behind a symlinked level of the local tier does not admit the run.
func TestAReceiptBehindASymlinkedLevelAdmitsNothing(t *testing.T) {
	elsewhere, repo := t.TempDir(), t.TempDir()
	call := Call{Command: "capture resolve", Args: []string{"iss-1", "fixed", "--impact=fix"}}
	st := Observe("abc123", nil)
	if _, err := Record(Checkout(elsewhere), call, st); err != nil {
		t.Fatal(err)
	}
	// The local tier's own level is a symlink to another checkout's, whose
	// store holds the matching receipt.
	tier := filepath.Dir(filepath.FromSlash(LocalRelDir))
	if err := os.MkdirAll(filepath.Join(repo, filepath.Dir(tier)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(elsewhere, tier), filepath.Join(repo, tier)); err != nil {
		t.Fatal(err)
	}
	if err := Consume(Checkout(repo), call, st); err == nil {
		t.Fatal("a receipt behind a symlinked local tier admitted the run")
	}
	if left, _ := filepath.Glob(filepath.Join(elsewhere, filepath.FromSlash(LocalRelDir), "*.json")); len(left) != 1 {
		t.Errorf("the refused read removed the receipt it was refused: %v left", left)
	}
}

// TestItemsKeysAPlanOverThingsOtherThanFiles: a plan that removes worktrees
// or deletes branches keys its state on what it judged of each, so a branch
// that moved, or one the real run would act on that the dry run did not
// name, refuses the run as mismatched and names it.
func TestItemsKeysAPlanOverThingsOtherThanFiles(t *testing.T) {
	s := Checkout(t.TempDir())
	call := Call{Command: "reserve", Args: []string{"--sweep=true"}}
	judged := map[string]string{"refs/heads/abcd/claims/iss-1": "commit:aaa", "refs/heads/abcd/claims/iss-2": "commit:bbb"}
	if _, err := Record(s, call, Items("h", judged)); err != nil {
		t.Fatal(err)
	}
	moved := map[string]string{"refs/heads/abcd/claims/iss-1": "commit:ccc", "refs/heads/abcd/claims/iss-2": "commit:bbb"}
	err := Consume(s, call, Items("h", moved))
	var r *Refusal
	if got := reasonOf(t, err); got != Mismatch || !errors.As(err, &r) || len(r.Changed) != 1 || r.Changed[0] != "refs/heads/abcd/claims/iss-1" {
		t.Fatalf("a branch that moved: %v, want a mismatch naming it", err)
	}
	if _, err := Record(s, call, Items("h", judged)); err != nil {
		t.Fatal(err)
	}
	more := map[string]string{"refs/heads/abcd/claims/iss-3": "commit:ddd"}
	for k, v := range judged {
		more[k] = v
	}
	if got := reasonOf(t, Consume(s, call, Items("h", more))); got != Mismatch {
		t.Fatalf("a branch the dry run did not name: reason %q, want %q", got, Mismatch)
	}
	if _, err := Record(s, call, Items("h", judged)); err != nil {
		t.Fatal(err)
	}
	if err := Consume(s, call, Items("h", map[string]string{"refs/heads/abcd/claims/iss-2": "commit:bbb", "refs/heads/abcd/claims/iss-1": "commit:aaa"})); err != nil {
		t.Fatalf("the same items in another order were refused: %v", err)
	}
}
