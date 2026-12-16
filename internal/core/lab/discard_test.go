package lab

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// experimentLab is a lab an experiment minted and whose preflight passed.
func experimentLab(t *testing.T, r *gittest.Repo) Minted {
	t.Helper()
	m, err := MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Preflight(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	return m
}

func present(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// An experiment that never started leaves no lab: its home goes, the registry
// says when it was discarded, the listing holds it apart, and no verb opens it.
// Another experiment's lab beside it is untouched, and discarding it again
// changes nothing.
func TestAnExperimentsUnstartedLabIsDiscarded(t *testing.T) {
	r, home := fixture(t)
	m := experimentLab(t, r)
	now = func() time.Time { return time.Date(2026, 9, 25, 10, 11, 13, 0, time.UTC) }
	other := experimentLab(t, r)
	if err := DiscardExperiment(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	if present(labDir(home, m)) {
		t.Error("the discarded lab's home is still there")
	}
	if !present(filepath.Join(labDir(home, other), "snapshot", "README.md")) {
		t.Error("another experiment's lab went with it")
	}
	ls, err := List(r.Root())
	if err != nil || len(ls.Labs) != 1 || ls.Labs[0].ID != other.ID {
		t.Fatalf("the listing = %+v, %v; want the other lab alone", ls.Labs, err)
	}
	if len(ls.Discarded) != 1 || ls.Discarded[0].ID != m.ID || ls.Discarded[0].Discarded != "2026-09-25T10:11:13Z" || ls.Discarded[0].Question != m.Question {
		t.Errorf("the registry says %+v was discarded; want %s, and when", ls.Discarded, m.ID)
	}
	if _, err := OpenProcedure(r.Root(), m.ID); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "discarded at 2026-09-25T10:11:13Z") {
		t.Errorf("opening the discarded lab = %v; want it refused, saying it was discarded", err)
	}
	index := filepath.Join(filepath.Dir(labDir(home, m)), indexName)
	before := read(t, index)
	if err := DiscardExperiment(r.Root(), m.ID); err != nil || read(t, index) != before {
		t.Errorf("discarding it again = %v; want nothing changed", err)
	}
}

// A removal cut short is finished by the next discard.
func TestADiscardCutShortIsFinishedByTheNext(t *testing.T) {
	r, home := fixture(t)
	m := experimentLab(t, r)
	if err := DiscardExperiment(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(labDir(home, m), "snapshot", "left.txt"), "left\n")
	if err := DiscardExperiment(r.Root(), m.ID); err != nil || present(labDir(home, m)) {
		t.Errorf("the second discard = %v; want what was left removed", err)
	}
}

// A halted preflight's own records are the experiment's, so its lab goes too.
func TestAnExperimentsHaltedLabIsDiscarded(t *testing.T) {
	r, home := fixture(t)
	m, err := MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, filepath.Join(labDir(home, m), "snapshot"), "remote", "add", "origin", "nowhere")
	if _, err := Preflight(r.Root(), m.ID); !errors.Is(err, ErrHalted) {
		t.Fatalf("the preflight = %v; want it halted", err)
	}
	if err := DiscardExperiment(r.Root(), m.ID); err != nil || present(labDir(home, m)) {
		t.Errorf("discarding a halted lab = %v; want it removed", err)
	}
}

// A discard removes only what the mint made. It refuses, changing nothing, a
// lab a run is recorded in, a lab a person minted, and one holding anything
// the experiment did not make or a link where something it made stood.
func TestADiscardRefusesWhatTheMintDidNotMake(t *testing.T) {
	for name, c := range map[string]struct {
		change func(t *testing.T, r *gittest.Repo, dir string, m Minted)
		want   string
	}{
		"a recorded run": {func(t *testing.T, r *gittest.Repo, _ string, m Minted) {
			p, err := OpenProcedureAs(r.Root(), m.ID, DriverExperiment)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			if err := p.WriteState("mx-260925101112-ab12/run.json", []byte("{}")); err != nil {
				t.Fatal(err)
			}
		}, "a run is recorded"},
		"a person's notes": {func(t *testing.T, _ *gittest.Repo, dir string, _ Minted) {
			write(t, filepath.Join(dir, "notes.md"), "mine\n")
		}, "notes.md"},
		"a file in its bin": {func(t *testing.T, _ *gittest.Repo, dir string, _ Minted) {
			write(t, filepath.Join(dir, "bin", "abcd"), "x")
		}, "bin/abcd"},
		"a linked snapshot": {func(t *testing.T, _ *gittest.Repo, dir string, _ Minted) {
			if err := os.Rename(filepath.Join(dir, "snapshot"), filepath.Join(t.TempDir(), "moved")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(t.TempDir(), filepath.Join(dir, "snapshot")); err != nil {
				t.Fatal(err)
			}
		}, "snapshot"},
	} {
		t.Run(name, func(t *testing.T) {
			r, home := fixture(t)
			m := experimentLab(t, r)
			dir := labDir(home, m)
			c.change(t, r, dir, m)
			index := filepath.Join(filepath.Dir(dir), indexName)
			before := read(t, index)
			if err := DiscardExperiment(r.Root(), m.ID); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), home) {
				t.Errorf("the discard = %v; want it refused naming %q, with no home path", err, c.want)
			}
			if !present(filepath.Join(dir, "INTENTION.md")) || read(t, index) != before {
				t.Error("the refused discard changed the lab or its registry line")
			}
		})
	}
	r, home := fixture(t)
	hand := mint(t, r)
	if err := DiscardExperiment(r.Root(), hand.ID); !errors.Is(err, ErrRefused) || !present(labDir(home, hand)) {
		t.Errorf("discarding a person's lab = %v; want it refused", err)
	}
	for _, id := range []string{"../" + hand.ID, "lab-260925101112-0000000"} {
		if err := DiscardExperiment(r.Root(), id); !errors.Is(err, ErrRefused) {
			t.Errorf("discarding %q = %v; want it refused", id, err)
		}
	}
}

// A link in the lab's place or inside its snapshot is never followed: what it
// points at stands.
func TestADiscardFollowsNoLink(t *testing.T) {
	r, home := fixture(t)
	m := experimentLab(t, r)
	dir, outside := labDir(home, m), t.TempDir()
	write(t, filepath.Join(outside, "keep.txt"), "keep\n")
	if err := os.Symlink(outside, filepath.Join(dir, "snapshot", "out")); err != nil {
		t.Fatal(err)
	}
	if err := DiscardExperiment(r.Root(), m.ID); err != nil || present(dir) {
		t.Errorf("a discard past a link in the snapshot = %v; want the lab removed", err)
	}
	if !present(filepath.Join(outside, "keep.txt")) {
		t.Error("the discard followed a link out of the snapshot")
	}

	now = func() time.Time { return time.Date(2026, 9, 25, 10, 11, 13, 0, time.UTC) }
	m = experimentLab(t, r)
	dir = labDir(home, m)
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, dir); err != nil {
		t.Fatal(err)
	}
	if err := DiscardExperiment(r.Root(), m.ID); !errors.Is(err, ErrRefused) || !present(filepath.Join(moved, "INTENTION.md")) || !present(dir) {
		t.Errorf("a discard of a linked home = %v; want it refused and nothing removed", err)
	}
}

// A discarded lab is the newest one minted, and is still no shadow run's.
func TestAShadowPairPassesADiscardedLab(t *testing.T) {
	r, _ := fixture(t)
	hand := mint(t, r)
	now = func() time.Time { return time.Date(2026, 9, 25, 10, 11, 13, 0, time.UTC) }
	if err := DiscardExperiment(r.Root(), experimentLab(t, r).ID); err != nil {
		t.Fatal(err)
	}
	if id, _, err := RecordPair(r.Root(), Pair{Type: "duplicate-match", Kind: "choose", StateSHA256: strings.Repeat("a", 64), Host: "iss-1"}); err != nil || id != hand.ID {
		t.Errorf("the pair went to %s (%v); want the person's lab %s", id, err, hand.ID)
	}
}
