package claim

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lint"
)

// TestAReleaseReservationNeverWaitsForAnOwedReview is iss-2612281624101979:
// only the sign-off of a cut waits for its docs reviews. The reservation holds
// other merges, so it is taken, renewed, admits, is taken over and is released
// from a copy whose roll has no receipt at all.
func TestAReleaseReservationNeverWaitsForAnOwedReview(t *testing.T) {
	w := newWorld(t)
	f := armedForge(t)
	owing := func(p *participant) {
		t.Helper()
		for rel, body := range map[string]string{
			lint.ReleaseWorkflowPath: "jobs:\n  verify:\n    steps:\n      - run: go run ./cmd/record-lint --release-gate x " +
				"--require-gate docs-currency-reviewer --require-gate iss35-brief-surface-crosscheck\n",
			".abcd/record-lint.json": `{"rules":{}}` + "\n",
			"CHANGELOG.md":           "## [Unreleased]\n\n## [0.16.0] - 2026-10-01\n",
		} {
			path := filepath.Join(p.dir, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		p.git("add", "-A")
		p.git("commit", "-q", "-m", "roll")
		check, err := lint.CheckReleaseReceipts(p.dir, nil)
		if err != nil || check.Pass || len(check.Problems) == 0 {
			t.Fatalf("the fixture owes no review: %+v, %v", check, err)
		}
	}
	p := w.clone("1234+octo@users.noreply.github.com", "")
	owing(p)
	next := w.clone("1234+octo@users.noreply.github.com", "")
	owing(next)

	for _, step := range []struct {
		name string
		by   *participant
		req  Request
		want Act
	}{
		{"reservation", p, Request{}, ActReserved},
		{"renewal", p, Request{}, ActRenewed},
		{"admission", p, Request{Admit: 11}, ActAdmitted},
		{"take-over", next, Request{TakeOver: true}, ActTakenOver},
		{"release", next, Request{Release: true}, ActReleased},
	} {
		step.req.Record = "rel-v0.16.0"
		res, err := step.by.do(step.req)
		if err != nil || res.Act != step.want {
			t.Fatalf("the %s with a review owed = %+v, %v; want %s", step.name, res, err, step.want)
		}
	}
	if got := f.mutations(); !slices.Contains(got, "enablePullRequestAutoMerge #11") {
		t.Fatalf("mutations = %v; want the admitted #11 re-armed", got)
	}
}
