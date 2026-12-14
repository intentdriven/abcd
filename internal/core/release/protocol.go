package release

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/lint"
)

// ReceiptsProtocol is the receipts protocol the emit step ends with (itd-93
// AC8, iss-327): what the operator does between the cut and the merge so the
// release job's receipt gate admits the release. The steps are composed here,
// from the release workflow's own required-gate list; the front door numbers
// and renders them.
//
// It exists because the protocol used to live only in the runbook, and a first
// release is exactly when nobody has read the runbook: a one-commit release
// branch reached a tag and failed there, the most expensive place to learn it.
type ReceiptsProtocol struct {
	// Workflow is the release workflow the gate list was read from.
	Workflow string `json:"workflow"`
	// Armed reports that the workflow runs a receipt gate at all.
	Armed bool `json:"armed"`
	// RequiredGates are the semantic gates the release job requires, in the
	// workflow's order. Empty when the workflow arms none.
	RequiredGates []string `json:"required_gates"`
	// Steps are the checklist, in order, unnumbered.
	Steps []string `json:"steps"`
}

// ReceiptsProtocolFor composes the receipts protocol for the repository at
// root, reading which semantic gates to run from its committed release
// workflow — the same list the release job and `abcd launch receipts` read, so
// the checklist can never ask for a gate the release does not require, or omit
// one it does.
func ReceiptsProtocolFor(root string) (ReceiptsProtocol, error) {
	gate, err := lint.ReadReleaseGate(root)
	if err != nil {
		return ReceiptsProtocol{}, err
	}
	p := ReceiptsProtocol{Workflow: gate.Workflow, Armed: gate.Armed, RequiredGates: gate.Gates}

	roll := "Ingest the composed changelog (`abcd launch ship --changelog-json <file>`) and commit the " +
		"result on a release branch. That commit is the content commit: the commit the reviewers read and " +
		"every receipt names. The release itself publishes from the tagged merge, not from this commit."
	switch {
	case !gate.Present:
		p.Steps = []string{
			roll,
			"No `" + gate.Workflow + "` exists, so no receipt gate is armed and no receipt is required. " +
				"`abcd launch scaffold` writes the release workflows; until then nothing tags or publishes the cut.",
		}
	case !gate.Armed:
		p.Steps = []string{
			roll,
			"`" + gate.Workflow + "` requires no semantic gate, so no receipt is required: the deterministic " +
				"gates alone admit the release.",
			"Open the release pull request and merge it once its checks are green; the auto-release workflow " +
				"tags the merged commit and `" + gate.Workflow + "` publishes it.",
		}
	default:
		p.Steps = []string{
			"Review before the roll. Run each semantic gate `" + gate.Workflow + "` requires against the commit " +
				"the release branch will roll from: " + strings.Join(gate.Gates, ", ") + ". The review that reads " +
				"the changelog reads the composed payload itself: its `entries` and `press_release` are the prose " +
				"the roll writes word for word. The practice run (`abcd launch ship --changelog-json <file> " +
				"--dry-run`) checks the payload against the cut and writes nothing. Commit each fix a review " +
				"asks for before the roll, and make a prose fix in the payload, so the roll happens once and " +
				"leaves no revert in the history.",
			"Keep each reviewer's return as a file, in the shape `abcd explain launch receipts write --input " +
				"return-json` prints: the pinned judge model, the tier, and each finding the review raised with " +
				"its disposition. No receipt is written by hand.",
			"Ingest the reviewed changelog (`abcd launch ship --changelog-json <file>`) and commit the result " +
				"on the release branch. That commit is the content commit: the commit every receipt names. The " +
				"release itself publishes from the tagged merge, not from this commit.",
			"Write the receipts for the content commit: `abcd launch receipts write --return-json " +
				"<gate>=<file>`, once per gate, with `--read <sha>` naming the commit the reviewers read and " +
				"`--fix <sha>` each commit after it whose changes they read again (`--fix <gate>=<sha>` when " +
				"only that gate's reviewer did), the roll included once the " +
				"changelog review has read what it wrote; `--dry-run` shows the receipts first. It writes each " +
				"receipt at `.abcd/work/reviews/<content-sha>/<gate>.json`, computes the manifest hash, the " +
				"policy and carriedFrom itself, refuses a commit after the read one that changes what a gate " +
				"reads and that no `--fix` names, and keeps a receipt only once the release gate admits it.",
			"Commit the receipts on top: the release branch is the roll, then the receipts naming it. A fix " +
				"after this changes what the gates read past the commit the receipts name, and `abcd launch " +
				"receipts` refuses it, naming the paths, until the receipts are carried to the fix with " +
				"`abcd launch receipts --carry <sha>` and the sha they name; only a gate whose reads the fix " +
				"changed is reviewed again, its receipt written for the fix, and the receipts committed on top " +
				"then name the fix.",
			"Disposition every finding a receipt records as fixed, invalid or deferred. Capture each deferred " +
				"finding as its own open issue record (`abcd capture`), name it in the finding's `record` field, " +
				"and commit each capture before the roll, beside the fixes, or, for a finding made after the " +
				"roll, after the receipts, so the merged tree holds it. No gate reads a capture, so committing " +
				"one never stops a receipt being carried.",
			"Run `abcd launch receipts` on the release branch. It runs the release job's receipt gate locally " +
				"and names each missing or non-PROMOTE receipt, and each gate whose reads changed between the " +
				"commit its receipt names and HEAD; merge only when it exits 0.",
		}
	}
	return p, nil
}
