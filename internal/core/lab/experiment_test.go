package lab

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// An experiment's lab of abcd's own repository is held to no work binary: its
// preflight passes with none built, each dual-binary check says why it does
// not apply, and neither the INTENTION nor a probe record asks for bin/abcd. A
// lab minted by hand at the same commit is still held to one.
func TestAnExperimentsLabIsHeldToNoWorkBinary(t *testing.T) {
	r, home := fixture(t)
	m, err := MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if m.Driver != DriverExperiment {
		t.Fatalf("the lab's driver = %q; want %q", m.Driver, DriverExperiment)
	}
	res, err := Preflight(r.Root(), m.ID)
	if err != nil || !res.Passed {
		t.Fatalf("Preflight = %+v, %v; want a pass with no work binary", res, err)
	}
	binaries := 0
	for _, c := range res.Checks {
		if c.Group != GroupDualBinary {
			if c.NotApplicable {
				t.Errorf("%s is not applicable; an experiment's lab is held to every isolation check", c.ID)
			}
			continue
		}
		binaries++
		if !c.OK || !c.NotApplicable || !strings.Contains(c.Detail, "experiment") {
			t.Errorf("%s = %+v; want it not applicable, saying an experiment drives the lab", c.ID, c)
		}
	}
	if binaries != 3 {
		t.Errorf("the artefact judges %d binary checks; want all three named", binaries)
	}
	if doc := read(t, filepath.Join(labDir(home, m), "INTENTION.md")); strings.Contains(doc, "bin/abcd") {
		t.Errorf("the INTENTION maps a work binary the lab has none of:\n%s", doc)
	}
	if next := strings.Join(m.Next, "\n"); strings.Contains(next, "bin/abcd") {
		t.Errorf("the next steps ask for a work binary: %s", next)
	}
	p, err := Record(r.Root(), m.ID, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.Artefact, "not applicable") || !strings.Contains(p.Artefact, "experiment") {
		t.Errorf("a probe's artefact = %q; want the work binary named not applicable", p.Artefact)
	}
	proc, err := OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	if proc.Entry().Driver != DriverExperiment {
		t.Errorf("the registry reads the driver back as %q", proc.Entry().Driver)
	}

	now = func() time.Time { return time.Date(2026, 9, 25, 10, 11, 13, 0, time.UTC) }
	hand := mint(t, r)
	if hand.Driver != "" {
		t.Errorf("a lab minted by hand names the driver %q", hand.Driver)
	}
	if _, err := Preflight(r.Root(), hand.ID); !errors.Is(err, ErrHalted) {
		t.Errorf("a lab minted by hand with no work binary = %v; want it halted as before", err)
	}
}

// Two experiments minted at one commit within one second both get a lab: the
// second waits for an id of its own. A hand mint keeps its refusal.
func TestTwoExperimentLabsInOneSecondAreBothMinted(t *testing.T) {
	r, home := fixture(t)
	at := time.Date(2026, 9, 25, 10, 11, 12, 400_000_000, time.UTC)
	now = func() time.Time { return at }
	var paused []time.Duration
	prev := pause
	pause = func(d time.Duration) { paused = append(paused, d); at = at.Add(d) }
	t.Cleanup(func() { pause = prev })
	a, err := MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatalf("the second experiment at one commit in one second = %v; want a lab of its own", err)
	}
	if a.ID == b.ID || a.Pin != b.Pin {
		t.Fatalf("the labs are %s at %s and %s at %s; want two at one commit", a.ID, a.Pin, b.ID, b.Pin)
	}
	for _, m := range []Minted{a, b} {
		if _, err := os.Stat(filepath.Join(labDir(home, m), "snapshot", "README.md")); err != nil {
			t.Errorf("lab %s has no snapshot: %v", m.ID, err)
		}
	}
	if len(paused) != 1 || paused[0] != 600*time.Millisecond {
		t.Errorf("the second mint paused %v; want once, to the next second", paused)
	}
	if _, err := Mint(r.Root(), "by hand", ""); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("a hand mint of a taken id = %v; want the refusal it always gave", err)
	}
}
