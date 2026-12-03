package claim

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lease"
)

// MergeHoldsContext is MergeHolds read-only and bound to a ctx, for the stop
// check (iss-2612021123210747): it judges by MergeHolds' rule from the same
// view, but keeps no first sighting, so a release dated ahead that this copy
// has not sighted is in Ahead and holds nothing, and nothing is written; once
// MergeHolds, land's judgement, has kept the sighting, both answer the same
// hold. A ctx already ended starts no git and answers its error.

// stateFiles is every path under the reservation tier of dir, with its size
// and modification time.
func stateFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(filepath.Join(dir, stateRelDir), func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		out[p] = info.ModTime().String() + " " + info.Mode().String()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMergeHoldsContextJudgesAsLandDoesAndKeepsNothing(t *testing.T) {
	ahead := t0.Add(fiveYears)
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	w.pushTipAt("rel-v0.16.0", releaseText("rel-v0.16.0", ahead, ahead.Add(lease.Max)), ahead)
	if _, err := fetch(p.dir, t0, noReservation, reservations); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	before := stateFiles(t, p.dir)
	m, err := MergeHoldsContext(ctx, p.dir, t0, p.opts())
	if err != nil || m.Held() || len(m.Ahead) != 1 || m.Ahead[0].Release != "v0.16.0" {
		t.Fatalf("a release dated ahead and not sighted = %+v, %v; want it in Ahead, holding nothing", m, err)
	}
	if after := stateFiles(t, p.dir); !reflect.DeepEqual(after, before) {
		t.Errorf("the read-only judgement wrote in the reservation tier:\nbefore %v\nafter  %v", before, after)
	}

	want, err := MergeHolds(p.dir, t0, p.opts())
	if err != nil || !want.Held() {
		t.Fatalf("land's judgement keeps the sighting and is held: %+v, %v", want, err)
	}
	got, err := MergeHoldsContext(ctx, p.dir, t0, p.opts())
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("once sighted, MergeHoldsContext = %+v, %v\nwant MergeHolds' %+v", got, err, want)
	}

	calls, _ := gitOnPath(t, 0, nil)
	spent, stop := context.WithCancel(context.Background())
	stop()
	if m, err := MergeHoldsContext(spent, p.dir, t0, p.opts()); !errors.Is(err, context.Canceled) || m.Held() || len(m.Ahead) != 0 {
		t.Errorf("a spent ctx = %+v, %v; want no hold and ctx's error", m, err)
	}
	if n := calls(); len(n) != 0 {
		t.Errorf("a spent ctx still started git %d time(s): %q", len(n), n)
	}
}

// keyedWorktrees adds n worktrees beside p's checkout, each keeping a copy
// key in its own local tier.
func keyedWorktrees(t *testing.T, p *participant, n int) {
	t.Helper()
	for i := range n {
		name := fmt.Sprintf("keyed-%d", i)
		dir := filepath.Join(t.TempDir(), name)
		p.git("worktree", "add", "-q", "-b", name, dir)
		if err := os.MkdirAll(filepath.Join(dir, ".abcd", ".work.local"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := CopyKey(dir); err != nil {
			t.Fatal(err)
		}
	}
}

// TestTheReadOnlyHoldJudgementStartsNoGitPerHoldOrWorktree: a hold of the
// person's own from another copy is not named on the stop path, so
// MergeHoldsContext lists no worktree and reads no worktree's key for it, and
// it asks git once whether the kept first sightings may be read: the git it
// starts is the same for one such hold among one keyed worktree, four such
// holds, and one among four keyed worktrees. Each release is dated five
// years ahead and sighted first by land's judgement (MergeHolds), so the
// stop's judgement reads a kept sighting for each and counts it as a hold.
// Each hold's words name another copy of the person's, never another
// computer.
func TestTheReadOnlyHoldJudgementStartsNoGitPerHoldOrWorktree(t *testing.T) {
	ahead := t0.Add(fiveYears)
	starts := map[string]int{}
	for _, c := range []struct{ holds, worktrees int }{{1, 1}, {4, 1}, {1, 4}} {
		name := fmt.Sprintf("%d holds, %d worktrees", c.holds, c.worktrees)
		w := newWorld(t)
		p := w.clone("1234+octo@users.noreply.github.com", "")
		keyedWorktrees(t, p, c.worktrees)
		for i := range c.holds {
			subject := fmt.Sprintf("rel-v0.16.%d", i)
			msg := strings.Replace(releaseText(subject, ahead, ahead.Add(lease.Max)), "Abcd-Holder: quinn\n", "Abcd-Holder: octo\n", 1)
			w.pushTipAt(subject, msg, ahead)
		}
		if _, err := fetch(p.dir, t0, noReservation, reservations); err != nil {
			t.Fatal(err)
		}
		if m, err := MergeHolds(p.dir, t0, p.opts()); err != nil || len(m.Holds) != c.holds {
			t.Fatalf("%s: land's judgement keeps a sighting of each and is held by each: %+v, %v", name, m, err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
		calls, _ := gitOnPath(t, 0, nil)
		m, err := MergeHoldsContext(ctx, p.dir, t0, p.opts())
		started := calls()
		cancel()
		if err != nil || len(m.Holds) != c.holds {
			t.Fatalf("%s: %+v, %v; want %d holds", name, m, err, c.holds)
		}
		for _, h := range m.Holds {
			if !h.Mine || h.Own || h.Sibling != "" {
				t.Fatalf("%s: %+v; want the person's own hold from another copy, not named", name, h)
			}
		}
		if r := m.Reason(); !strings.Contains(r, "is being cut by another copy of yours, until") {
			t.Errorf("%s: the reason names another copy of the person's: %s", name, r)
		}
		starts[name] = len(started)
	}
	if starts["4 holds, 1 worktrees"] != starts["1 holds, 1 worktrees"] || starts["1 holds, 4 worktrees"] != starts["1 holds, 1 worktrees"] {
		t.Errorf("the git the judgement starts grows with the holds or the worktrees: %v", starts)
	}
}
