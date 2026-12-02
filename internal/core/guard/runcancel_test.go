package guard

import (
	"slices"
	"strings"
	"testing"
)

// iss-2612022221042267: an agent cancelled a release run's job inside its
// measured duration. The guard reads no network and no line says whose run it
// is or how long its jobs have run, so every cancel of a workflow run is
// refused, the CLI's and the API's, and the refusal says how to measure the
// job and that the cancel is the person's.
func TestARunCancelIsRefused(t *testing.T) {
	r := Defaults()
	for _, tc := range []struct{ line, id string }{
		{`gh run cancel 12345`, "gh-run-cancel"},
		{`gh -R owner/repo run cancel 12345`, "gh-run-cancel"},
		{`gh run cancel "$RUN_ID" --repo owner/repo`, "gh-run-cancel"},
		{`env -S 'gh run cancel 12345'`, "gh-run-cancel"},
		{`gh api -X POST repos/owner/repo/actions/runs/12345/cancel`, "gh-api-run-cancel"},
		{`gh api --method=POST repos/{owner}/{repo}/actions/runs/12345/force-cancel`, "gh-api-run-cancel"},
		{`gh api -XPOST https://api.github.com/repos/owner/repo/actions/runs/12345/cancel`, "gh-api-run-cancel"},
		{`gh api -X POST "repos/$REPO/actions/runs/$ID/cancel"`, "gh-api-run-cancel"},
		{`gh api -X POST "$RUN_URL/cancel"`, "gh-api-run-cancel"},
		{`gh api -X POST "$ENDPOINT"`, "gh-api-run-cancel-unread"},
		{`gh api -X "$M" "repos/$REPO/actions/runs/$ID"`, "gh-api-run-cancel-unread"},
		// A field makes gh send a POST, so a path the line does not end is a
		// cancel it may be.
		{`gh api $(echo repos/owner/repo/actions/runs/12345/cancel) -f reason=stuck`, "gh-api-run-cancel-unread-field"},
		{`gh api "repos/$REPO/actions/runs/$ID" --input body.json`, "gh-api-run-cancel-unread-field"},
		// An owner or repository the line does not fix, beside one named like
		// a route, is still a repository's runs.
		{`gh api repos/$O/pages/actions/runs/1/cancel -X POST`, "gh-api-run-cancel"},
		{`gh api -X POST "repos/issues/$R/actions/runs/1/force-cancel"`, "gh-api-run-cancel"},
		{`gh api -X POST "repos/$O/releases/actions/runs/$ID"`, "gh-api-run-cancel-unread"},
	} {
		d, err := r.Check(tc.line)
		if err != nil {
			t.Fatalf("%s: %v", tc.line, err)
		}
		if d.Verdict != VerdictBlock || !slices.Contains(d.Matches, tc.id) {
			t.Errorf("%s: want a block as %s, got %s %v", tc.line, tc.id, d.Verdict, d.Matches)
			continue
		}
		for _, want := range []string{"gh run view <id> --json jobs", "median and maximum", "timeout-minutes", "leave the cancel to them"} {
			if !strings.Contains(d.Successor, want) {
				t.Errorf("%s: the successor lacks %q: %s", tc.line, want, d.Successor)
			}
		}
	}
	for _, line := range []string{
		`gh run view 12345 --json jobs`,
		`gh run list --workflow release.yml --status success`,
		`gh run rerun 12345 --failed`,
		`gh api repos/owner/repo/actions/runs/12345/jobs`,
		`gh api "repos/$REPO/actions/runs/$ID"`,
		`gh api "$ENDPOINT"`,
		`gh api -X POST "repos/$REPO/pulls/$N/cancel"`,
		`gh api -X POST "repos/owner/repo/pulls/$N/cancel"`,
		`gh api -X POST "repos/$O/$R/pulls/$N"`,
		`gh api -X POST repos/owner/repo/actions/runs/12345/rerun`,
	} {
		d, err := r.Check(line)
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		if d.Verdict != VerdictAllow {
			t.Errorf("%s: want it allowed, got %s %v", line, d.Verdict, d.Matches)
		}
	}
}
