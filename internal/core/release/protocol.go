package release

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/lint"
)

// CommitPlace is the one sentence the release's texts use to say where a
// commit is made: abcd refuses an agent a commit in a repository's main
// checkout (itd-148), and never judges a person's own terminal.
const CommitPlace = "An agent makes the roll and every other commit of the release in the release's own " +
	"worktree, never in a repository's main checkout (`abcd ahoy worktree add <name>` makes one and " +
	"prints its path); a person at their own terminal may commit where they are."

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
// one it does. What it says happens after the merge is read from the workflows
// the repository has (changelog.ReadAfterMerge).
func ReceiptsProtocolFor(root string) (ReceiptsProtocol, error) {
	gate, err := lint.ReadReleaseGate(root)
	if err != nil {
		return ReceiptsProtocol{}, err
	}
	p := ReceiptsProtocol{Workflow: gate.Workflow, Armed: gate.Armed, RequiredGates: gate.Gates}
	after := changelog.ReadAfterMerge(root, "")

	roll := "Ingest the composed changelog (`abcd launch ship --changelog-json <file>`) and commit the " +
		"result on a release branch. " + CommitPlace + " That commit is the content commit: the commit the " +
		"reviewers read and every receipt names. The release itself publishes from the tagged merge, not " +
		"from this commit."
	switch {
	case !gate.Present:
		p.Steps = []string{
			roll,
			"No `" + gate.Workflow + "` exists, so no receipt gate is armed and no receipt is required.",
			afterMergeStep(after),
		}
	case !gate.Armed:
		none := "`" + gate.Workflow + "` requires no semantic gate, so no receipt is required"
		if after.AutoRelease && !after.OtherHost {
			none += ": the deterministic gates alone admit the release."
		} else {
			none += "."
		}
		p.Steps = []string{roll, none, afterMergeStep(after)}
	default:
		p.Steps = []string{
			"Review before the roll. Run each semantic gate `" + gate.Workflow + "` requires against the commit " +
				"the release branch will roll from: " + strings.Join(gate.Gates, ", ") + ". The review that reads " +
				"the changelog reads the composed payload itself: its `entries` and `press_release` are the prose " +
				"the roll writes word for word. The practice run (`abcd launch ship --changelog-json <file> " +
				"--dry-run`) checks the payload against the cut and writes nothing. Commit each fix a review " +
				"asks for before the roll, and make a prose fix in the payload, so the roll happens once and " +
				"leaves no revert in the history. " + CommitPlace,
			"Keep each reviewer's return as a file, in the shape `abcd explain launch receipts write --input " +
				"return-json` prints: the pinned judge model, the tier, and each finding the review raised with " +
				"its disposition. No receipt is written by hand.",
			"Ingest the reviewed changelog (`abcd launch ship --changelog-json <file>`) and commit the result " +
				"on the release branch, in the release's own worktree. That commit is the content commit: the " +
				"commit every receipt names. The release itself publishes from the tagged merge, not from this " +
				"commit.",
			"Write the receipts for the content commit: `abcd launch receipts write --return-json " +
				"<gate>=<file>`, once per gate, with `--read <sha>` naming the commit the reviewers read and " +
				"`--fix <sha>` each commit after it whose changes they read again (`--fix <gate>=<sha>` when " +
				"only that gate's reviewer did), the roll included once the " +
				"changelog review has read what it wrote; `--dry-run` shows the receipts first. It writes each " +
				"receipt at `.abcd/work/reviews/<content-sha>/<gate>.json`, computes the manifest hash, the " +
				"policy and carriedFrom itself, refuses a commit after the read one that changes what a gate " +
				"reads and that no `--fix` names, and keeps a receipt only once the release gate admits it.",
			"Commit the receipts on top, in the release's own worktree: the release branch is the roll, then " +
				"the receipts naming it. A fix " +
				"after this changes what the gates read past the commit the receipts name, and `abcd launch " +
				"receipts` refuses it, naming the paths, until the receipts are carried to the fix with " +
				"`abcd launch receipts --carry <sha>` and the sha they name; only a gate whose reads the fix " +
				"changed is reviewed again, its receipt written for the fix, and the receipts committed on top " +
				"then name the fix.",
			"Disposition every finding a receipt records as fixed, invalid or deferred. Capture each deferred " +
				"finding as its own open issue record (`abcd capture`), name it in the finding's `record` field, " +
				"and commit each capture in the release's own worktree: before the roll, beside the fixes, or, " +
				"for a finding made after the roll, after the receipts, so the merged tree holds it. No gate " +
				"reads a capture, so committing one never stops a receipt being carried.",
			"Run `abcd launch receipts` on the release branch. It runs the release job's receipt gate locally " +
				"and names each missing or non-PROMOTE receipt, and each gate whose reads changed between the " +
				"commit its receipt names and HEAD; merge only when it exits 0.",
			// The sign-off comes last (iss-2612281624101979): a review that
			// runs after it costs a round of corrections each time.
			"Only then ask the person who approves the cut for their sign-off: once `abcd launch receipts` " +
				"exits 0 on the head to be merged, and not before, so that no review runs after their yes. A " +
				"later commit that changes what a review reads makes that review owed again. Where the " +
				"repository's own rules hold their standing permission to release it while the technical " +
				"facilitator is on auto, and the mode is auto, both as origin's default branch has them now " +
				"(step 2a of `/abcd:launch` gives the check), take the step yourself on the same exit 0 and " +
				"tell them when the release is out, or that it slipped.",
		}
		// Where auto-release.yml tags the merge with nothing to do first, the
		// merge needs no further word.
		if !after.AutoRelease || after.MergeFirst || after.OtherHost {
			p.Steps = append(p.Steps, afterMergeStep(after))
		}
	}
	return p, nil
}

// afterMergeStep says what tags the merged version in this repository, and what
// the person does for it (iss-2612232243292255). It promises nothing of a
// release workflow the repository keeps as its own.
func afterMergeStep(a changelog.AfterMerge) string {
	const merge = "Open the release pull request and merge it once its checks are green"
	// Only what rests on auto-release.yml depends on the host.
	if a.OtherHost && a.AutoRelease {
		here := a
		here.OtherHost = false
		return "`origin` is not on github.com. Where GitHub's workflows do not run there, merge the release pull " +
			"request, tag the merged commit with the new version (`v<version>`, the one this cut derives) and push " +
			"the tag. Where they do, this holds. " + afterMergeStep(here)
	}
	switch {
	case a.AutoRelease && !a.MergeFirst:
		return merge + "; the auto-release workflow tags the merged commit and publishes the release."
	case a.AutoRelease:
		return "`auto-release.yml` is not on the default branch as last fetched, or that cannot be read. A version " +
			"merged together with the workflow is not released, so merge the workflow first, on its own. " + merge +
			"; the auto-release workflow then tags the merged commit and publishes the release."
	case a.OwnWorkflow == "auto-release.yml":
		return merge + ". `auto-release.yml` here " + a.NotAbcds + ": where it does not tag the merged commit with " +
			"the new version (`v<version>`, the one this cut derives), tag that commit and push the tag."
	case a.OwnWorkflow != "":
		return merge + ". There is no `auto-release.yml`, so nothing tags the merge for you: tag the merged commit " +
			"with the new version (`v<version>`, the one this cut derives), the way this project does, and push the " +
			"tag. What `" + a.OwnWorkflow + "` then does is this project's own."
	default:
		step := "No release workflow is here (`release.yml`, `release.yaml` or `auto-release.yml`), so nothing abcd " +
			"wrote tags or publishes the cut. `abcd launch scaffold` writes the workflows. Merge them first, on their " +
			"own: a version merged together with `auto-release.yml` is not released."
		if a.OtherHost {
			step += " `origin` is not on github.com: where GitHub's workflows do not run there, tag the merged commit " +
				"and push the tag."
		}
		return step
	}
}
