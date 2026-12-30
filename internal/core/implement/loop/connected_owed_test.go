package loop

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// The claim a drive owes a run it passed over (spc-2612281014127771 steps 4
// and 5).

// TestAClaimIsStillOwedWhenTheProcessListCannotBeRead: with no process list
// the drive cannot tell its claim, so it keeps owing it, and lets it go once
// the list can be read.
func TestAClaimIsStillOwedWhenTheProcessListCannotBeRead(t *testing.T) {
	c := newConnectedTerminal(t, Options{})
	c.step(c.runID)
	root := c.terminalWorld.repo.Root()
	term := &terminal{repoRoot: root, o: c.options(t)}
	term.o.Options.driverIsSelf = true
	if err := ClaimDriver(root, c.runID, term.o.Options); err != nil {
		t.Fatal(err)
	}
	claimed := func() bool {
		ctl, err := runControl(root, c.runID)
		if err != nil {
			t.Fatal(err)
		}
		return ctl.Driver != nil
	}
	old := readProcs
	t.Cleanup(func() { readProcs = old })
	readProcs = func() (sessionname.Table, error) { return sessionname.Table{}, errors.New("no process list") }
	if err := term.passConnected(stateOnDisk(t, root, c.runID), "its connected review waits"); err != nil {
		t.Fatal(err)
	}
	// A drive's end tries for a while, and does not hang on it.
	lockPatience(t, 100*time.Millisecond)
	term.letGoOwed(true)
	if !claimed() {
		t.Fatal("premise: the claim stands while the list cannot be read")
	}
	readProcs = old
	term.letGoOwed(false)
	if claimed() {
		t.Fatalf("the claim was taken for let go:\n%s", strings.Join(c.lines, "\n"))
	}
	wantSays(t, "the drive's lines", strings.Join(c.lines, "\n"), "claim on it is kept")
}

// TestAnotherProcesssClaimIsNotTheDrivesToOwe: a drive's claim names its own
// process, so a claim naming another is not the drive's, process list or none.
func TestAnotherProcesssClaimIsNotTheDrivesToOwe(t *testing.T) {
	c := newConnectedTerminal(t, Options{})
	c.step(c.runID)
	root := c.terminalWorld.repo.Root()
	term := &terminal{repoRoot: root, o: c.options(t)}
	term.o.Options.driverIsSelf = true
	if err := ClaimDriver(root, c.runID, term.o.Options); err != nil {
		t.Fatal(err)
	}
	oldSelf, oldProcs := hereSelf, readProcs
	t.Cleanup(func() { hereSelf, readProcs = oldSelf, oldProcs })
	// The claim made above is now another process's.
	other := oldSelf() + 1
	hereSelf = func() int { return other }
	readProcs = func() (sessionname.Table, error) { return sessionname.Table{}, errors.New("no process list") }
	if err := term.passConnected(stateOnDisk(t, root, c.runID), "its connected review waits"); err != nil {
		t.Fatal(err)
	}
	if len(term.owedClaims) != 0 || strings.Contains(strings.Join(c.lines, "\n"), "claim on it is kept") {
		t.Fatalf("the drive owes a claim that is not its own: %v\n%s", term.owedClaims, strings.Join(c.lines, "\n"))
	}
}
