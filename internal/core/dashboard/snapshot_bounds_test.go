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

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// holdReaders makes the ledger, fill, report and drain readers wait until
// the test ends, counting the runs of each still going in running, and
// shortens the build's bound to 300 ms.
func holdReaders(t *testing.T) (running map[string]*atomic.Int64) {
	t.Helper()
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	oldTimeout, oldPayloads, oldLedger, oldPreview, oldDrain := buildTimeout, readPayloads, readLedger, readLatestPreview, readDrain
	t.Cleanup(func() {
		buildTimeout, readPayloads, readLedger, readLatestPreview, readDrain = oldTimeout, oldPayloads, oldLedger, oldPreview, oldDrain
	})
	running = map[string]*atomic.Int64{"fill": {}, "ledger": {}, "report": {}, "drain": {}}
	hold := func(name string) {
		running[name].Add(1)
		defer running[name].Add(-1)
		<-release
	}
	buildTimeout = 300 * time.Millisecond
	readPayloads = func(string) ([]rules.FillRecord, error) { hold("fill"); return nil, nil }
	readLedger = func(string, runner.LedgerQuery) (runner.LedgerListing, error) {
		hold("ledger")
		return runner.LedgerListing{}, nil
	}
	readLatestPreview = func(string, time.Time) (launch.PreviewSummary, bool, error) {
		hold("report")
		return launch.PreviewSummary{}, false, nil
	}
	readDrain = func(string) (loop.DrainState, bool, error) {
		hold("drain")
		return loop.DrainState{}, false, nil
	}
	return running
}

// TestABuildStopsWaitingForAReaderAtItsBound: the ledger, fill, report and
// drain readers answer within the build's bound or read as not recorded
// yet, so a reader that does not answer cannot hold the board every viewer
// waits on.
func TestABuildStopsWaitingForAReaderAtItsBound(t *testing.T) {
	f := newFixture(t)
	holdReaders(t)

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
		if snap.drain.read {
			t.Error("the drain's part, whose reader did not answer, reads as read")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the build was still waiting for its readers ten seconds after a bound of 300 ms")
	}
}

// TestAReaderStillGoingIsNotStartedAgain: a reader the build stopped
// waiting for is not started again by the builds after it while its last
// run has not returned, however many there are; each of those builds reads
// it as not recorded yet.
func TestAReaderStillGoingIsNotStartedAgain(t *testing.T) {
	f := newFixture(t)
	running := holdReaders(t)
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

	const polls = 4
	for i := range polls {
		f.fill(t, fmt.Sprintf("another-session-%d", i), rules.FillRecord{})
		clock.Add(int64(busyEvery))
		h.Poll(ctx)
	}
	if got := builds.Load(); got != 1+polls {
		t.Fatalf("%d builds, want %d: the polls did not each rebuild", got, 1+polls)
	}
	for name, n := range running {
		if got := n.Load(); got != 1 {
			t.Errorf("%d runs of the %s reader are going after %d builds, want 1", got, name, 1+polls)
		}
	}
	b := decodeBoard(t, h.Current(ctx))
	for _, key := range []string{"usage", "spend"} {
		if tl := tile(t, b, key); tl.State != StateNotRecorded {
			t.Errorf("the %s tile, whose reader is still going, reads %q", key, tl.State)
		}
	}
}

// TestLiveRefreshLimitCountsFromTheRebuildsEnd: the five seconds between
// two of Live's refreshes count from when the last one's rebuild ended, and
// a refresh asked while one rebuilds does not start another.
func TestLiveRefreshLimitCountsFromTheRebuildsEnd(t *testing.T) {
	f := newFixture(t)
	var clock atomic.Int64
	clock.Store(fixedNow.UnixNano())
	src := f.sources()
	src.Now = func() time.Time { return time.Unix(0, clock.Load()).UTC() }
	h := NewHolder(src)
	ctx := context.Background()
	h.Current(ctx)

	inner := h.build
	entered, release := make(chan struct{}, 1), make(chan struct{})
	var builds atomic.Int64
	h.build = func(ctx context.Context) *Snapshot {
		builds.Add(1)
		entered <- struct{}{}
		<-release
		clock.Add(int64(4 * time.Second)) // a rebuild that takes four seconds
		return inner(ctx)
	}
	first := make(chan bool, 1)
	go func() { _, rebuilt := h.Fresh(ctx); first <- rebuilt }()
	<-entered
	second := make(chan bool, 1)
	go func() { _, rebuilt := h.Fresh(ctx); second <- rebuilt }()
	select {
	case rebuilt := <-second:
		if rebuilt {
			t.Error("a refresh asked while another rebuilds rebuilt too")
		}
	case <-entered:
		t.Error("a refresh asked while another rebuilds started a rebuild of its own")
		release <- struct{}{}
	case <-time.After(10 * time.Second):
		t.Error("a refresh asked while another rebuilds waited for it")
	}
	close(release)
	if !<-first {
		t.Fatal("the first refresh was held back")
	}
	// Five seconds after the first refresh began, one after its rebuild
	// ended: still inside the limit.
	clock.Add(int64(time.Second))
	if _, rebuilt := h.Fresh(ctx); rebuilt {
		t.Error("a refresh one second after the last rebuild ended rebuilt")
	}
	if got := builds.Load(); got != 1 {
		t.Errorf("%d rebuilds for Live's refresh, want 1", got)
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
