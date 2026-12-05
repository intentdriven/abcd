package dashboard

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// TestABuildStopsWaitingForAReaderAtItsBound: the ledger, fill and report
// readers answer within the build's bound or read as not recorded yet, so a
// reader that does not answer cannot hold the board every viewer waits on.
func TestABuildStopsWaitingForAReaderAtItsBound(t *testing.T) {
	f := newFixture(t)
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	oldTimeout, oldPayloads, oldLedger, oldPreview := buildTimeout, readPayloads, readLedger, readLatestPreview
	t.Cleanup(func() {
		buildTimeout, readPayloads, readLedger, readLatestPreview = oldTimeout, oldPayloads, oldLedger, oldPreview
	})
	buildTimeout = 300 * time.Millisecond
	readPayloads = func(string) ([]rules.FillRecord, error) { <-release; return nil, nil }
	readLedger = func(string, runner.LedgerQuery) (runner.LedgerListing, error) {
		<-release
		return runner.LedgerListing{}, nil
	}
	readLatestPreview = func(string, time.Time) (launch.PreviewSummary, bool, error) {
		<-release
		return launch.PreviewSummary{}, false, nil
	}

	done := make(chan *Snapshot, 1)
	go func() { done <- NewHolder(f.sources()).Current(context.Background()) }()
	select {
	case snap := <-done:
		b := decodeBoard(t, snap)
		for _, key := range []string{"usage", "spend"} {
			if tl := tile(t, b, key); tl.State != StateNotRecorded {
				t.Errorf("the %s tile, whose reader did not answer, reads %q", key, tl.State)
			}
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the build was still waiting for its readers ten seconds after a bound of 300 ms")
	}
}

// TestAccountWideActivityRebuildsAtMostOnceInAWhile: every session on the
// account rewrites its fill file on each status-line refresh, whatever
// project it is in, so a refresh every two seconds rebuilds the board once
// every busyEvery, not on every poll; a change in this project's own
// sources still rebuilds on the next poll.
func TestAccountWideActivityRebuildsAtMostOnceInAWhile(t *testing.T) {
	f := newFixture(t)
	var clock atomic.Int64
	clock.Store(fixedNow.UnixNano())
	src := f.sources()
	src.Now = func() time.Time { return time.Unix(0, clock.Load()).UTC() }
	h := NewHolder(src)
	var builds atomic.Int64
	inner := h.build
	h.build = func(ctx context.Context) *Snapshot { builds.Add(1); return inner(ctx) }
	ctx := context.Background()
	h.Current(ctx)

	const polls = 14 // 28 s of polls, short of the backstop
	for i := range polls {
		f.fill(t, fmt.Sprintf("another-session-%d", i), rules.FillRecord{})
		clock.Add(int64(PollEvery))
		h.Poll(ctx)
	}
	want := int64(1 + (polls*PollEvery)/busyEvery)
	if got := builds.Load(); got > want || got < 2 {
		t.Errorf("a fill file rewritten on each of %d polls built %d times, want between 2 and %d", polls, got, want)
	}

	before := builds.Load()
	if err := os.WriteFile(filepath.Join(f.repo.Root(), "NOTES.md"), []byte("a change\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.repo.Git("add", "NOTES.md")
	clock.Add(int64(PollEvery))
	h.Poll(ctx)
	if builds.Load() != before+1 {
		t.Errorf("a change to this project's index built %d times on the next poll, want 1", builds.Load()-before)
	}
}

// TestASnapshotIsRebuiltAtTheBackstopWithNoChange: with nothing moving in
// any source, a poll rebuilds nothing until the snapshot is backstopEvery
// old, and then rebuilds it, so a figure that turns with the clock alone (a
// usage window starting again) is redrawn.
func TestASnapshotIsRebuiltAtTheBackstopWithNoChange(t *testing.T) {
	f := newFixture(t)
	var clock atomic.Int64
	clock.Store(fixedNow.UnixNano())
	src := f.sources()
	src.Now = func() time.Time { return time.Unix(0, clock.Load()).UTC() }
	h := NewHolder(src)
	var builds atomic.Int64
	inner := h.build
	h.build = func(ctx context.Context) *Snapshot { builds.Add(1); return inner(ctx) }
	ctx := context.Background()
	h.Current(ctx)
	fp, busy := h.fingerprint(), h.busyFingerprint()

	clock.Add(int64(backstopEvery - time.Second))
	h.Poll(ctx)
	if got := builds.Load(); got != 1 {
		t.Fatalf("a poll short of the backstop with nothing changed built %d times, want only the first", got)
	}
	clock.Add(int64(time.Second))
	h.Poll(ctx)
	if got := builds.Load(); got != 2 {
		t.Errorf("a poll at the backstop with nothing changed built %d times in all, want 2", got)
	}
	clock.Add(int64(backstopEvery))
	h.Poll(ctx)
	if got := builds.Load(); got != 3 {
		t.Errorf("a poll a backstop after the rebuild built %d times in all, want 3", got)
	}
	if h.fingerprint() != fp || h.busyFingerprint() != busy {
		t.Error("a source moved during the test, so it does not show the backstop alone")
	}
}

// TestTheBoardNamesNoCheckoutBySpelling: a checkout served through a link
// is masked in the model as it was spelled, not only as it resolves.
func TestTheBoardNamesNoCheckoutBySpelling(t *testing.T) {
	f := newFixture(t)
	link := filepath.Join(t.TempDir(), "linked-project")
	if err := os.Symlink(f.repo.Root(), link); err != nil {
		t.Fatal(err)
	}
	f.repo.Git("checkout", "-q", "-b", "see="+link)
	src := f.sources()
	src.Root = link
	body := string(NewHolder(src).Current(context.Background()).BoardJSON())
	if strings.Contains(body, link) {
		t.Errorf("the board names the checkout as it was spelled (%s):\n%s", link, body)
	}
	if !strings.Contains(body, "see=.") {
		t.Errorf("the branch's words lost more than the checkout's spelling:\n%s", body)
	}
}
