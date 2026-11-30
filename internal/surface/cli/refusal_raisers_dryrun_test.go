package cli

import (
	"path/filepath"
	"testing"
)

// refusal_raisers_dryrun_test.go — the probes for the preview gate's code
// (TestRaisedByIsWhatTheVerbsRaise, iss-2611281623098395): each gated verb,
// run for real with no dry run before it, refuses with dry-run/required.

var _ = registerRaiserProbes("dry-run", dryRunRaiserProbes)

// dryRunRaiserProbes builds a checkout holding an open issue, a planned
// intent with its open spec and a staged transcript, and returns the real
// runs of the gated verbs no dry run preceded.
func dryRunRaiserProbes(t *testing.T) []raiserProbe {
	repo, rootSHA := sessionEndRepo(t)
	t.Chdir(repo)
	staged := stageRaw(t, repo, rootSHA, "sess-probe", "raw bytes\n")
	open := captureIssueForProbe(t, "the parser drops the last line of a file", "major")
	writeRepoFile(t, repo, cliPlanned+"/itd-10-alpha.md",
		"---\nid: itd-10\nslug: alpha\nspec_id: spc-1\nkind: standalone\nimpact: fix\n---\n# alpha\n\n## Acceptance Criteria\n\n- ok\n")
	writeRepoFile(t, repo, cliSpecsOpen+"/spc-1-alpha.md",
		"---\nid: spc-1\nslug: alpha\nintent: itd-10\n---\n# alpha\n")
	return []raiserProbe{
		probe("dry-run/required", "capture", "resolve", open, "fixed by the parser change", "--impact", "fix"),
		probe("dry-run/required", "capture", "wontfix", open, "the parser is being replaced"),
		probe("dry-run/required", "spec", "close", "spc-1"),
		probe("dry-run/required", "history", "discard", filepath.Base(staged), "--yes"),
		probe("dry-run/required", "capture", "migrate", "--apply"),
		probe("dry-run/required", "ahoy", "worktree", "prune"),
		probe("dry-run/required", "sweep", "--apply"),
	}
}
