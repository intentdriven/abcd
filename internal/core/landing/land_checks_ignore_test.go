package landing

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// --ignore-checks is the person's act for one run: it arms over what the
// checks say and names each check it passed over.

func TestIgnoreChecksArmsAndNamesEachPassedOver(t *testing.T) {
	failing := checksOf{merge: "UNSTABLE", nodes: []string{
		passedRun("unit"),
		checkRunNode("lint", "COMPLETED", "FAILURE", "ci", 101, 10, false),
		checkRunNode("deploy", "QUEUED", "", "ci", 102, 10, false),
	}}
	f := checksFixture(t, noQueueRuleset, failing)
	o := f.options()
	o.IgnoreChecks = true
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	s := step(t, res, "enqueue")
	if f.forge.called("pr", "merge", "7", "--auto") != 1 || s.Status != StatusDone {
		t.Fatalf("enqueue step %+v, calls %v: want the merge armed", s, f.forge.calls)
	}
	wantSays(t, s.Note, "--ignore-checks passed over", "lint (failure)", "deploy (queued)")
	if want := []string{"lint (failure)", "deploy (queued)"}; !slices.Equal(res.PassedOver, want) {
		t.Fatalf("passed over %q, want %q", res.PassedOver, want)
	}
}

// Over a list that cannot be read, or one too young, what is passed over is
// said too.
func TestIgnoreChecksSaysWhatItCouldNotRead(t *testing.T) {
	for name, c := range map[string]struct {
		answer string
		says   string
	}{
		"a refused read": {"!Resource not accessible", "checks that cannot be read"},
		"a young list":   {checksOf{updated: "2026-10-15T11:59:00Z"}.answer(), "the wait for checks that may still appear"},
		"not computed":   {checksOf{merge: "UNKNOWN"}.answer(), "a merge state the forge has not computed"},
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset)
			f.forge.checks = []string{c.answer}
			o := f.options()
			o.IgnoreChecks = true
			o.Sleep = func(d time.Duration) { t.Errorf("--ignore-checks waited %s", d) }
			s, armed := enqueueOf(t, f, o)
			if !armed {
				t.Fatalf("enqueue step %+v: want the merge armed", s)
			}
			wantSays(t, s.Note, "--ignore-checks passed over", c.says)
		})
	}
}

func TestIgnoreChecksDoesNotArmAnotherHead(t *testing.T) {
	other := strings.Repeat("b", 40)
	f := checksFixture(t, noQueueRuleset, checksOf{head: other})
	o := f.options()
	o.IgnoreChecks = true
	_, err := f.land(o)
	wantRefusal(t, err, "bbbbbbbbb")
	if f.forge.called("pr", "merge") != 0 {
		t.Fatalf("calls %v: want nothing armed", f.forge.calls)
	}
}

// Over a list that has passed nothing is passed over, and nothing says so.
func TestIgnoreChecksPassesNothingOverAPassedList(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{nodes: []string{passedRun("unit")}})
	o := f.options()
	o.IgnoreChecks = true
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	if s := step(t, res, "enqueue"); strings.Contains(s.Note, "passed over") || len(res.PassedOver) != 0 {
		t.Fatalf("enqueue step %+v, passed over %q: want none", s, res.PassedOver)
	}
}

// The reading is a function of its own: a caller that counts from a clock of
// its own reads no time of the forge's, and may name the repository by gh's
// placeholders.
func TestAReadingCountsFromTheCallersClockAlone(t *testing.T) {
	var asked []string
	forge := func(args ...string) (string, error) {
		asked = args
		return strings.ReplaceAll(checksOf{updated: "2026-10-15T11:59:59Z", nodes: []string{passedRun("unit")}}.answer(), "@HEAD@", "abc"), nil
	}
	start := time.Date(2026, 10, 15, 11, 0, 0, 0, time.UTC)
	for since, want := range map[time.Duration]ChecksState{0: ReadEarly, ChecksSettle - time.Second: ReadEarly, ChecksSettle: ReadPassed} {
		r := readChecks(forge, ChecksAsk{Repo: "{owner}/{repo}", PR: "7", Head: "abc", Since: start, Now: start.Add(since)})
		if r.State != want {
			t.Errorf("%s after the start the reading is %q (%s), want %q", since, r.State, r.Why, want)
		}
	}
	for _, field := range []string{"o={owner}", "r={repo}"} {
		if i := slices.Index(asked, field); i < 1 || asked[i-1] != "-F" {
			t.Errorf("args %q: want %s in a typed field, which gh fills in", asked, field)
		}
	}
}
