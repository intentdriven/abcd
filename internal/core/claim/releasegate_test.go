package claim

import (
	"testing"
	"time"
)

// The load gate's read of the releases being cut: the reservations as last
// fetched, each saying whether it is the reader's account's own.

// TestTheGateReadsAReleaseAsItsOwnByAccountNotByCopy: the cutting account
// reads the release as its own from every checkout of its, another person's
// checkout does not, and a lapsed, released or tagged release is not read.
func TestTheGateReadsAReleaseAsItsOwnByAccountNotByCopy(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	if _, err := p.do(Request{Record: "rel-v0.16.0", Lease: time.Hour}); err != nil {
		t.Fatal(err)
	}
	fetch := func(c *participant) {
		t.Helper()
		if _, err := Fetch(c.dir, c.opts()); err != nil {
			t.Fatal(err)
		}
	}
	read := func(c *participant, at time.Time) []GateRelease {
		t.Helper()
		got, err := ReleasesAtGate(c.dir, at, c.opts())
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := read(q, t0); len(got) != 0 {
		t.Fatalf("a checkout that has not fetched reads %v; the gate uses no network", got)
	}
	fetch(q)
	got := read(q, t0)
	want := GateRelease{Release: "v0.16.0", Holder: p.keptHolderID() + " (claimed)", Until: t0.Add(time.Hour)}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("another person reads %+v; want %+v", got, want)
	}
	if got := read(p, t0); len(got) != 1 || !got[0].Own {
		t.Fatalf("the cutting copy reads %+v; want its own", got)
	}
	if got := read(q, t0.Add(2*time.Hour)); len(got) != 0 {
		t.Fatalf("a lapsed reservation reads %v", got)
	}
	if _, err := p.do(Request{Record: "rel-v0.16.0", Release: true}); err != nil {
		t.Fatal(err)
	}
	fetch(q)
	if got := read(q, t0); len(got) != 0 {
		t.Fatalf("a released reservation reads %v", got)
	}
	if _, err := p.do(Request{Record: "rel-v0.16.0", Lease: time.Hour}); err != nil {
		t.Fatal(err)
	}
	fetch(q)
	w.tagOrigin("v0.16.0")
	fetch(q)
	if got := read(q, t0); len(got) != 0 {
		t.Fatalf("a tagged release reads %v", got)
	}
}
