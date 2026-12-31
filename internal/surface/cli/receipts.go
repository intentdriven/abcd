package cli

// receiptPreflight takes the semantic-receipts answer for the release preview
// (iss-2608231226342272), the same way citationPreflight measures the citation
// baseline: the front door takes the measurement and hands it to
// internal/core/launch as data, because the core does not reach back out to the
// lint engine that imports it.

import (
	"slices"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// receiptPreflight runs the check `launch receipts` runs, so the preview's row
// and that verb cannot disagree about a repository state, and no receipt is
// judged a second way (iss-2612281624101979).
func receiptPreflight(repoRoot string) *launch.ReceiptPreflight {
	if head, err := gitutil.Run(repoRoot, "rev-parse", "HEAD"); err != nil || head == "" {
		return &launch.ReceiptPreflight{Unreadable: "cannot resolve HEAD"}
	}
	check, err := lint.CheckReleaseReceipts(repoRoot, func(commit string) ([]string, error) {
		return release.CutOutputsAt(repoRoot, commit)
	})
	if err != nil {
		return &launch.ReceiptPreflight{Unreadable: scrubPaths(err)}
	}
	p := &launch.ReceiptPreflight{Commit: check.Commit, Required: check.Gate.Gates, Pass: check.Pass}
	for _, gate := range check.Gate.Gates {
		if slices.ContainsFunc(check.Problems, func(problem lint.ReceiptProblem) bool { return problem.Gate == gate }) {
			p.Owed = append(p.Owed, gate)
		}
	}
	// A version already tagged is no roll, whatever its receipts say. Where the
	// version cannot be read, the check above has already refused.
	if check.Released != "" {
		if version, tagged, err := lint.VersionTagged(repoRoot, check.Released); err == nil && tagged {
			p.Tagged = version
		}
	}
	return p
}
