package embargo

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// verdict_kept_test.go — a refusal asks no session to overrule what somebody
// else decided, and the boilerplate of a closing text is no reason to stop it.

// wantLeftToItsGiver checks that a refusal keeps the recorded verdict with
// its author.
func wantLeftToItsGiver(t *testing.T, err error) {
	t.Helper()
	var r *RefusalError
	if !errors.As(err, &r) {
		t.Fatalf("want a refusal, got %v", err)
	}
	if !strings.Contains(r.Remedy, "whoever gave") {
		t.Errorf("the remedy does not leave the verdict to whoever gave it: %q", r.Remedy)
	}
}

func TestARefusalLeavesARecordedVerdictToWhoeverGaveIt(t *testing.T) {
	t.Run("a closing text that may not be shown", func(t *testing.T) {
		cf := newCloseFixture(t)
		if err := os.WriteFile(cf.draftPath(), []byte(cf.text+"see "+cf.issID+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := cf.close("")
		wantLeftToItsGiver(t, err)
	})
	t.Run("a close of a vulnerability", func(t *testing.T) {
		sd := seedStore(t)
		if _, err := sd.triage(TriageRequest{Target: sd.issID, Verdict: VerdictVulnerability, By: "Alice"}); err != nil {
			t.Fatal(err)
		}
		_, err := Close(CloseRequest{Home: sd.f.home, RepoRoot: sd.f.repo.Root(), Target: sd.issID})
		wantLeftToItsGiver(t, err)
	})
	t.Run("a fix of a closing verdict", func(t *testing.T) {
		cf := newCloseFixture(t)
		_, err := RecordFix(FixRequest{Home: cf.f.home, RepoRoot: cf.f.repo.Root(), Target: cf.issID, Commits: []string{"0123abc"}})
		wantLeftToItsGiver(t, err)
	})
	t.Run("a vulnerability verdict over a closing one", func(t *testing.T) {
		cf := newCloseFixture(t)
		_, err := cf.triage(TriageRequest{Target: cf.issID, Verdict: VerdictVulnerability, By: "Bob"})
		wantLeftToItsGiver(t, err)
	})
	t.Run("closed on GitHub while held a vulnerability", func(t *testing.T) {
		v := VerdictVulnerability
		if said := closedUnjudged(&v); !strings.Contains(said, "whoever gave") {
			t.Errorf("it does not leave the verdict to whoever gave it: %q", said)
		}
	})
}

// another puts a second advisory under embargo in the store, titled title.
func (sd seeded) another(t *testing.T, title string) {
	t.Helper()
	st, err := sd.s.Verify()
	if err != nil {
		t.Fatal(err)
	}
	st.Advisories = append(st.Advisories, Advisory{GHSAID: "GHSA-cccc-cccc-cccc", IssueID: "iss-2610120000000002",
		Title: title, Severity: "minor", ForgeState: "triage"})
	if err := sd.s.SaveState(st); err != nil {
		t.Fatal(err)
	}
}

func TestAbcdsOwnWordsRefuseNoClose(t *testing.T) {
	const why = "zebra crossing is the reason"
	for name, tc := range map[string]struct {
		req TriageRequest
		// fixed is a title abcd's own words carry; spanning one that runs
		// from them into what varies.
		fixed, spanning string
	}{
		"not abcds": {TriageRequest{Verdict: VerdictNotAbcds, ExistsWithout: why, CannotHelp: "quagga herds stay where they are"},
			"Changing how the repository works", "without abcd: zebra crossing"},
		"not a vulnerability": {TriageRequest{Verdict: VerdictNotAVulnerability, Reason: why},
			"not a security vulnerability", "advisory. Why: zebra crossing"},
		"public track": {TriageRequest{Verdict: VerdictPublicTrack, Reason: why},
			"moved it to the public track", "advisory. Why: zebra crossing"},
	} {
		t.Run(name, func(t *testing.T) {
			tc.req.By = "Alice"
			show := func(t *testing.T, title, added string) error {
				cf := newCloseFixtureFor(t, tc.req, true)
				cf.another(t, title)
				if added != "" {
					if err := os.WriteFile(cf.draftPath(), []byte(cf.text+added), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				_, err := cf.close("")
				return err
			}
			if err := show(t, tc.fixed, ""); err != nil {
				t.Errorf("abcd's own words refused the close: %v", err)
			}
			mustRefuse(t, show(t, tc.spanning, ""), "another advisory still under embargo")
			mustRefuse(t, show(t, "zebra crossing is the", ""), "another advisory still under embargo")
			// An edited draft is scanned in full.
			mustRefuse(t, show(t, tc.fixed, "one more line\n"), "another advisory still under embargo")
		})
	}
}
