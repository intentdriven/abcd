package dashboard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/rules"
)

// countingHolder is a holder whose build is counted and whose fingerprint
// the test moves.
func countingHolder(t *testing.T, src Sources) (*Holder, *atomic.Int64, *atomic.Value) {
	t.Helper()
	h := NewHolder(src)
	var builds atomic.Int64
	inner := h.build
	h.build = func(ctx context.Context) *Snapshot {
		builds.Add(1)
		return inner(ctx)
	}
	var fp atomic.Value
	fp.Store("one")
	h.fingerprint = func() string { return fp.Load().(string) }
	h.busyFingerprint = func() string { return "" }
	return h, &builds, &fp
}

// TestOneSnapshotServesEveryViewer: many viewers reading at once share one
// snapshot, built once; a poll whose fingerprint stands builds nothing, and
// one whose fingerprint moved builds once more for all of them.
func TestOneSnapshotServesEveryViewer(t *testing.T) {
	f := newFixture(t)
	h, builds, fp := countingHolder(t, f.sources())
	var wg sync.WaitGroup
	got := make([]*Snapshot, 40)
	for i := range got {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got[i] = h.Current(context.Background())
		}(i)
	}
	wg.Wait()
	for i, s := range got {
		if s == nil || s != got[0] {
			t.Fatalf("viewer %d read another snapshot", i)
		}
	}
	if n := builds.Load(); n != 1 {
		t.Errorf("forty viewers caused %d builds, want 1", n)
	}
	h.Poll(context.Background())
	if n := builds.Load(); n != 1 {
		t.Errorf("a poll with the fingerprint standing built: %d builds", n)
	}
	fp.Store("two")
	h.Poll(context.Background())
	if n := builds.Load(); n != 2 {
		t.Errorf("a poll after the fingerprint moved: %d builds, want 2", n)
	}
	if h.Current(context.Background()) == got[0] {
		t.Error("the rebuilt snapshot did not replace the old one")
	}
}

// treeState is every entry under root with its mode, time and content hash.
func treeState(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		v := info.Mode().String() + " " + info.ModTime().String()
		if info.Mode().IsRegular() {
			data, _ := os.ReadFile(p)
			sum := sha256.Sum256(data)
			v += " " + string(sum[:])
		}
		out[p] = v
		return nil
	})
	return out
}

// TestLiveRefreshIsARead: Live's refresh rebuilds through the same path as
// the poll, at most once every five seconds for the whole holder, and the
// checkout, its worktree and the person's home are as they were after it.
func TestLiveRefreshIsARead(t *testing.T) {
	f := newFixture(t)
	clock := fixedNow
	src := f.sources()
	src.Now = func() time.Time { return clock }
	h, builds, _ := countingHolder(t, src)
	h.Current(context.Background())
	beforeRepo, beforeWT, beforeHome := treeState(t, f.repo.Root()), treeState(t, f.worktree), treeState(t, f.home)

	if _, rebuilt := h.Fresh(context.Background()); !rebuilt {
		t.Fatal("the first refresh was held back")
	}
	clock = clock.Add(2 * time.Second)
	if _, rebuilt := h.Fresh(context.Background()); rebuilt {
		t.Error("a second refresh two seconds on rebuilt")
	}
	clock = clock.Add(FreshEvery)
	if _, rebuilt := h.Fresh(context.Background()); !rebuilt {
		t.Error("a refresh past the limit was held back")
	}
	if n := builds.Load(); n != 3 {
		t.Errorf("%d builds, want 3 (the first, and two refreshes)", n)
	}
	for name, pair := range map[string][2]map[string]string{
		"the checkout": {beforeRepo, treeState(t, f.repo.Root())}, "the worktree": {beforeWT, treeState(t, f.worktree)},
		"the home": {beforeHome, treeState(t, f.home)}} {
		before, after := pair[0], pair[1]
		if len(before) != len(after) {
			t.Errorf("%s changed its entries: %d before, %d after", name, len(before), len(after))
		}
		for p, v := range before {
			if after[p] != v {
				t.Errorf("%s: the refresh changed %s", name, p)
			}
		}
	}
}

// TestSnapshotTellsWhichSectionsChanged: a rebuild that changes the status
// row moves the generation and tells each subscriber the section; one that
// changes nothing keeps the generation and sends nothing.
func TestSnapshotTellsWhichSectionsChanged(t *testing.T) {
	f := newFixture(t)
	h, _, fp := countingHolder(t, f.sources())
	first := h.Current(context.Background())
	ch, done := h.Subscribe()
	defer done()
	fp.Store("moved, nothing changed")
	h.Poll(context.Background())
	if g := h.Current(context.Background()).Generation(); g != first.Generation() {
		t.Errorf("a rebuild with nothing changed moved the generation to %d", g)
	}
	select {
	case c := <-ch:
		t.Errorf("a rebuild with nothing changed sent %+v", c)
	default:
	}
	f.fill(t, "s-new", rules.FillRecord{Model: "Sonnet", RootCommit: f.rootCommit})
	fp.Store("moved again")
	h.Poll(context.Background())
	select {
	case c := <-ch:
		if c.Generation != first.Generation()+1 || len(c.Sections) != 1 || c.Sections[0] != SectionStatus {
			t.Errorf("the change sent %+v, want generation %d and the status section", c, first.Generation()+1)
		}
	default:
		t.Error("a rebuild that changed the status row sent nothing")
	}
}

// TestSnapshotMakesNoNetworkCall: building the snapshot runs no command
// that reaches a network: git is spied on and no fetch, pull, push,
// ls-remote or remote update runs, and no forge client, Tailscale, ssh,
// curl or wget runs at all.
func TestSnapshotMakesNoNetworkCall(t *testing.T) {
	f := newFixture(t)
	f.repo.Git("remote", "add", "origin", "https://example.invalid/project.git")
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	spy := t.TempDir()
	log := filepath.Join(spy, "calls.log")
	gitSpy := "#!/bin/sh\nprintf 'git %s\\n' \"$*\" >> '" + log + "'\nexec '" + realGit + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(spy, "git"), []byte(gitSpy), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"gh", "tailscale", "ssh", "curl", "wget"} {
		body := "#!/bin/sh\nprintf '" + name + " %s\\n' \"$*\" >> '" + log + "'\nexit 1\n"
		if err := os.WriteFile(filepath.Join(spy, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", spy+string(os.PathListSeparator)+os.Getenv("PATH"))
	preview(t, f.repo.Root(), launch.PreflightReport{At: fixedNow.Add(-time.Hour), Verdict: launch.VerdictClear})
	f.fill(t, "s1", rules.FillRecord{Model: "Opus", RootCommit: f.rootCommit})

	h := NewHolder(f.sources())
	h.Current(context.Background())
	h.Fresh(context.Background())
	data, _ := os.ReadFile(log)
	if !bytes.Contains(data, []byte("git ")) {
		t.Fatal("the spy saw no git at all; it is not armed")
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] != "git" {
			t.Errorf("the snapshot ran %q", line)
			continue
		}
		for _, verb := range []string{"fetch", "pull", "push", "ls-remote", "clone"} {
			for _, a := range fields[1:] {
				if a == verb {
					t.Errorf("the snapshot ran %q", line)
				}
			}
		}
		if strings.Contains(line, "remote update") {
			t.Errorf("the snapshot ran %q", line)
		}
	}
}

// TestNoRouteReadsTranscripts: session transcripts, in the person's store
// and in the checkout's local tier, never reach the board model.
func TestNoRouteReadsTranscripts(t *testing.T) {
	f := newFixture(t)
	const canary = "transcript-canary-words"
	for _, dir := range []string{
		abcdhome.Path(f.home, "transcripts", f.rootCommit, "records"),
		filepath.Join(f.repo.Root(), ".abcd", ".work.local", "transcripts"),
	} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "s1.jsonl"), []byte(`{"text":"`+canary+`"}`+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	snap := NewHolder(f.sources()).Current(context.Background())
	if bytes.Contains(snap.BoardJSON(), []byte(canary)) {
		t.Error("a transcript's words reached the board model")
	}
}

// TestPollReadsNothingBeforeARequest: until a request asks for the board,
// the poll neither builds a snapshot nor reads the fingerprint, so a server
// no admitted device has opened reads nothing of the project.
func TestPollReadsNothingBeforeARequest(t *testing.T) {
	f := newFixture(t)
	h, builds, _ := countingHolder(t, f.sources())
	var looked atomic.Int64
	h.fingerprint = func() string { looked.Add(1); return "one" }
	h.Poll(context.Background())
	h.Poll(context.Background())
	if builds.Load() != 0 || looked.Load() != 0 {
		t.Errorf("before any request the poll built %d and read the fingerprint %d times", builds.Load(), looked.Load())
	}
	h.Current(context.Background())
	h.Poll(context.Background())
	if builds.Load() != 1 || looked.Load() < 2 {
		t.Errorf("after a request: %d builds and %d fingerprint reads, want 1 and at least 2", builds.Load(), looked.Load())
	}
}

// TestABuildOutlivesTheRequestThatAskedForIt: the snapshot every viewer
// shares is read in full even when the request that asked for it has gone,
// so one device closing its page cannot leave the others a board read in
// part.
func TestABuildOutlivesTheRequestThatAskedForIt(t *testing.T) {
	f := newFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	b := decodeBoard(t, NewHolder(f.sources()).Current(ctx))
	if tl := tile(t, b, "checkout"); tl.State == StateNotRecorded {
		t.Errorf("a build asked for by a request already gone read the checkout as %q", tl.State)
	}
}
