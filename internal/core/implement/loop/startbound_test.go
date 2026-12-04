package loop

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// The drain's context reaches its plan's release-tag listing
// (iss-2612022354309162): an interrupt while that listing's start hangs ends
// the plan at once, not at procgroup.RunToEOF's start bound. Each test here
// defers a record in the ledger the plan reads (origin's, or the checkout's
// own where there is no origin), so the plan lists the tags, stalls only that
// listing's start, and ends the context from inside it, as an interrupt would.

// isReleaseTagListing reports whether args are the release-tag listing's.
func isReleaseTagListing(args []string) bool {
	return slices.Contains(args, "tag") && slices.Contains(args, "--list") && slices.Contains(args, "v*")
}

// cancelledAtTagListing is a context that ends when the release-tag listing's
// start is entered, and a channel closed then. That listing's start stalls
// under a bound of an hour (procgroup.StallStartsForTest), so a listing not
// bound to the context waits there; every other start starts as it would.
func cancelledAtTagListing(t *testing.T) (context.Context, <-chan struct{}) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	entered := make(chan struct{})
	var once sync.Once
	release := procgroup.StallStartsForTest(time.Hour, func(c *exec.Cmd) bool {
		if !isReleaseTagListing(c.Args) {
			return false
		}
		once.Do(func() { cancel(); close(entered) })
		return true
	})
	t.Cleanup(release)
	return ctx, entered
}

// answerAfterTheListing is call's answer, failing the test when call has not
// answered 10s after the release-tag listing's start was entered, or has
// neither answered nor entered it within 5 minutes.
func answerAfterTheListing(t *testing.T, entered <-chan struct{}, call func() error) error {
	t.Helper()
	answer := make(chan error, 1)
	go func() { answer <- call() }()
	select {
	case err := <-answer:
		return err
	case <-entered:
	case <-time.After(5 * time.Minute):
		t.Fatal("the call had neither answered nor started the release-tag listing after 5 minutes")
	}
	select {
	case err := <-answer:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("the call had not answered 10s after its context ended in the release-tag listing's stalled start")
		return nil
	}
}

// deferIn gives id's open record in the checkout at dir a deferral past
// after, the pair `capture defer` writes.
func deferIn(t *testing.T, dir, id, after string) {
	t.Helper()
	matches, _ := filepath.Glob(filepath.Join(dir, ".abcd", "work", "issues", "open", id+"-*.md"))
	if len(matches) != 1 {
		t.Fatalf("%s holds no open record of %s", dir, id)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(raw), "\nslug: ", "\ndeferred_after: \""+after+"\"\ndeferral_reason: a person's reason\nslug: ", 1)
	if s == string(raw) {
		t.Fatalf("%s's record has no slug line to write the deferral before", id)
	}
	if err := os.WriteFile(matches[0], []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// deferOnOrigin gives id's open record on origin's main a deferral past
// after (deferIn), pushed from another copy.
func deferOnOrigin(t *testing.T, bare, id, after string) {
	t.Helper()
	pushFromOtherCopy(t, bare, "defer "+id, func(dir string) { deferIn(t, dir, id, after) })
}

// TestADrainMoveEndsAStalledTagListingAtItsContextsEnd: a drain move plans
// from origin's view under the drain's context (DrainOptions.Context, through
// movePlan and planFromOrigin), so the plan's release-tag listing ends with
// that context: an interrupt while the listing's start hangs ends the move at
// once, answering the context's end.
func TestADrainMoveEndsAStalledTagListingAtItsContextsEnd(t *testing.T) {
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	deferOnOrigin(t, bare, eligibleIssue, "v0.1.0")
	ctx, entered := cancelledAtTagListing(t)
	err := answerAfterTheListing(t, entered, func() error {
		_, err := Drain(repo.Root(), Options{}, DrainOptions{Context: ctx})
		return err
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Drain = %v; want the end of the drain's context (context.Canceled)", err)
	}
}

// TestADrainMoveWithNoOriginEndsAStalledTagListingAtItsContextsEnd: in a
// checkout with no remote named origin, a drain move plans from the
// checkout's own ledger under the drain's context (movePlan's no-origin
// plan), so the plan's release-tag listing ends with that context: an
// interrupt while the listing's start hangs ends the move at once, answering
// the context's end.
func TestADrainMoveWithNoOriginEndsAStalledTagListingAtItsContextsEnd(t *testing.T) {
	repo := drainRepo(t)
	if has, err := claim.HasOrigin(repo.Root()); err != nil || has {
		t.Fatalf("the fixture names a remote called origin (%v, %v); this test is of a checkout with none", has, err)
	}
	deferIn(t, repo.Root(), eligibleIssue, "v0.1.0")
	repo.Commit("defer " + eligibleIssue)
	ctx, entered := cancelledAtTagListing(t)
	err := answerAfterTheListing(t, entered, func() error {
		_, err := Drain(repo.Root(), Options{}, DrainOptions{Context: ctx})
		return err
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Drain = %v; want the end of the drain's context (context.Canceled)", err)
	}
}

// TestReadIssueLedgerEndsAStalledTagListingAtItsContextsEnd: readIssueLedger
// plans from origin's view under the context it is given, so the plan's
// release-tag listing ends with that context: an interrupt while the
// listing's start hangs ends the read at once, answering the context's end.
// It holds the wiring from readIssueLedger's context to the listing; no
// production caller gives it one yet (a build's start check passes
// context.Background, so there the start bound alone holds the listing).
func TestReadIssueLedgerEndsAStalledTagListingAtItsContextsEnd(t *testing.T) {
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	deferOnOrigin(t, bare, eligibleIssue, "v0.1.0")
	ctx, entered := cancelledAtTagListing(t)
	err := answerAfterTheListing(t, entered, func() error {
		return readIssueLedger(ctx, repo.Root(), &peerSnapshot{now: time.Now()})
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("readIssueLedger = %v; want the end of its context (context.Canceled)", err)
	}
}
