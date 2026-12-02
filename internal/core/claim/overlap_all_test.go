package claim

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestTheOverlapRefusalNamesEveryReservationAtOnce (iss-2610222359046244): a
// footprint that shares paths with several live reservations backs off once,
// naming each of them with its holder, its expiry and the paths it shares, so
// the person routes round all of them at once rather than learning of each
// only after routing round the one before. A directory the other reservation
// holds is named as one.
func TestTheOverlapRefusalNamesEveryReservationAtOnce(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	m := w.clone("77+mira@users.noreply.github.com", "")
	if _, err := p.reserve("iss-2", "a.go", "c.go"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.reserve("iss-3", "b"); err != nil {
		t.Fatal(err)
	}
	_, err := m.reserve("iss-4", "a.go", "b/y.go", "c.go")
	want := `"a.go" is in the footprint of iss-2, reserved by ` + p.keptHolderID() + ` until 2026-10-03T16:00:00Z, which also holds "c.go"; ` +
		`"b/y.go" (inside its directory "b") is also in the footprint of iss-3, reserved by ` + q.keptHolderID() + ` until 2026-10-03T16:00:00Z; ` +
		`take other work; nothing was pushed`
	if !errors.Is(err, ErrBackOff) || err.Error() != want {
		t.Fatalf("the overlap refusal = %v\nwant %q", err, want)
	}
	if tip := w.remoteTip("iss-4"); tip != "" {
		t.Fatalf("iss-4 reached origin over the overlaps: %s", tip)
	}
}

// TestASharedTrackedDirectoryIsNamedAsOne: a further path that is itself a
// directory origin's default branch tracks is said to be a directory.
func TestASharedTrackedDirectoryIsNamedAsOne(t *testing.T) {
	w := newWorld(t)
	w.declare("", "d/x.go")
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	m := w.clone("77+mira@users.noreply.github.com", "")
	if _, err := p.reserve("iss-2", "a.go"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.reserve("iss-3", "d"); err != nil {
		t.Fatal(err)
	}
	_, err := m.reserve("iss-4", "a.go", "d")
	if !errors.Is(err, ErrBackOff) || !strings.Contains(err.Error(), `; the directory "d" is also in the footprint of iss-3, reserved by `+q.keptHolderID()) {
		t.Fatalf("the overlap refusal = %v; want the shared directory named as one", err)
	}
}

// TestOneOverlapIsRefusedInTheWordsItAlwaysWas: a footprint sharing one path
// with one reservation is refused byte for byte as before the list, the
// wording the build, drain and reserve callers match on.
func TestOneOverlapIsRefusedInTheWordsItAlwaysWas(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	if _, err := q.reserve("iss-2", "b"); err != nil {
		t.Fatal(err)
	}
	_, err := p.reserve("iss-4", "b/y.go")
	want := `"b/y.go" is in the footprint of iss-2, reserved by ` + q.keptHolderID() + ` until 2026-10-03T16:00:00Z; take other work; nothing was pushed`
	if !errors.Is(err, ErrBackOff) || err.Error() != want {
		t.Fatalf("the overlap refusal = %v\nwant %q", err, want)
	}
}

// TestTheOverlapListIsBounded: the reservations and their paths come from
// origin, so the refusal names eight reservations and counts the rest, and
// names four paths of one reservation and counts the rest.
func TestTheOverlapListIsBounded(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	m := w.clone("77+mira@users.noreply.github.com", "")
	var fp []string
	for i := 1; i <= 10; i++ {
		f := fmt.Sprintf("f%d.go", i)
		if _, err := q.reserve(fmt.Sprintf("iss-%d", 100+i), f); err != nil {
			t.Fatal(err)
		}
		fp = append(fp, f)
	}
	held := []string{"g1.go", "g2.go", "g3.go", "g4.go", "g5.go", "g6.go"}
	if _, err := m.reserve("iss-99", held...); err != nil {
		t.Fatal(err)
	}
	_, err := p.reserve("iss-1", append(fp, held...)...)
	if !errors.Is(err, ErrBackOff) {
		t.Fatalf("the overlap refusal = %v; want a back-off", err)
	}
	msg := err.Error()
	for i := 101; i <= 108; i++ {
		if !strings.Contains(msg, fmt.Sprintf("footprint of iss-%d,", i)) {
			t.Errorf("the refusal leaves out iss-%d, one of the first eight: %s", i, msg)
		}
	}
	for _, id := range []string{"iss-109,", "iss-110,", "iss-99,"} {
		if strings.Contains(msg, id) {
			t.Errorf("the refusal names %s past the bound: %s", id, msg)
		}
	}
	if !strings.HasSuffix(msg, "; 3 more reservations share a path with this footprint; take other work; nothing was pushed") {
		t.Errorf("the refusal does not count the reservations past the bound: %s", msg)
	}

	// One reservation's paths past four are counted.
	w2 := newWorld(t)
	q2 := w2.clone("99+quinn@users.noreply.github.com", "")
	m2 := w2.clone("77+mira@users.noreply.github.com", "")
	p2 := w2.clone("1234+octo@users.noreply.github.com", "")
	if _, err := q2.reserve("iss-2", "a.go"); err != nil {
		t.Fatal(err)
	}
	if _, err := m2.reserve("iss-99", held...); err != nil {
		t.Fatal(err)
	}
	_, err = p2.reserve("iss-1", append([]string{"a.go"}, held...)...)
	want := `; "g1.go", "g2.go", "g3.go", "g4.go" and 2 more paths are also in the footprint of iss-99, reserved by ` + m2.keptHolderID()
	if !errors.Is(err, ErrBackOff) || !strings.Contains(err.Error(), want) {
		t.Fatalf("the overlap refusal = %v; want it to hold %q", err, want)
	}
}
