package launch

// The semantic-receipts row of the release preview (iss-2608231226342272).
//
// `release.yml` arms `receipt_gate` fail-closed against the release content
// commit, and refuses unless every required gate has a PROMOTE receipt naming
// it. The preview used to omit that gate entirely, so it answered cleanly —
// bundle sized, scan clean, smoke ok — while the one gate that would actually
// refuse went unmentioned. An absent row reads as "no such gate", which is the
// one thing it is not: the gate is fully implemented and armed at release time.
// That is worse than the two `not_implemented` rows in the same list, which at
// least announce that they did not run.
//
// The row also says whether the sign-off of the cut may be asked
// (iss-2612281624101979): a review that runs after the cut was approved costs
// a round of corrections each time, so the sign-off waits for the receipts.
//
// It judges no receipt itself. The front door runs the check `abcd launch
// receipts` runs, which reads the required gates from the committed release
// workflow, and hands its answer in: a second list of gates, or a second
// reading of a receipt, would be a drifting copy of a security decision.

import "strings"

// ReceiptPreflight is the receipt check's answer, taken by the caller. A nil
// pointer means it was not taken, and the gate says so rather than reporting an
// absence it never looked for.
type ReceiptPreflight struct {
	// Unreadable, when non-empty, means the check could not be run. A broken
	// measurement is a distinct state from a refusal, because reporting the
	// first as the second is a false statement about a real requirement.
	Unreadable string
	// Commit is the content commit the receipts must name, as the check derives
	// it: the roll at HEAD while no receipt names one yet.
	Commit string
	// Required names the reviews the release workflow requires a receipt of, in
	// its order; empty where it requires none.
	Required []string
	// Owed names each required review whose receipt the check refuses.
	Owed []string
	// Pass is the check's own verdict: the release job's gate admits this state.
	Pass bool
	// Tagged is the version the newest CHANGELOG.md release heading names where
	// a release tag already names it too: nothing here is a roll still to be
	// cut, so there is nothing to sign off.
	Tagged string
}

// receiptGate renders the semantic-receipts row. Its status is always
// "host-run": the reviews spawn LLM agents, so neither CI nor this preview can
// run them. The detail says the sign-off may be asked only where the check
// passed on a version that is not yet tagged, and says it waits otherwise.
func receiptGate(p *ReceiptPreflight) GateSummary {
	const name = "semantic-receipts"
	row := func(detail string) GateSummary {
		return GateSummary{Name: name, Status: "host-run",
			Detail: detail + " (see .abcd/development/release-gate/README.md)"}
	}
	if p == nil {
		return row("not measured, so the sign-off waits; release.yml requires PROMOTE receipts naming the release-content commit")
	}
	if p.Unreadable != "" {
		return row("cannot read the recorded receipts, so the sign-off waits: " + p.Unreadable)
	}
	// The check can refuse before it derives a commit, on an unloadable
	// record-lint config.
	at := p.Commit
	switch {
	case at == "":
		at = "this checkout"
	case len(at) > 7:
		at = at[:7]
	}
	required := strings.Join(p.Required, ", ")
	switch {
	case p.Tagged != "" && len(p.Required) > 0:
		return row("v" + p.Tagged + " is already tagged, so no cut is rolled: the sign-off waits for the roll and, naming it, the receipts of " + required)
	case len(p.Owed) > 0:
		return row("the sign-off waits: owed for " + at + ": " + strings.Join(p.Owed, ", ") + "; `abcd launch receipts` says why")
	case !p.Pass:
		return row("the sign-off waits: `abcd launch receipts` refuses " + at + " and says why")
	case len(p.Required) == 0:
		return row("release.yml requires no semantic receipt, so the sign-off waits for none")
	}
	return row("the sign-off may be asked: the receipts of " + required + " name " + at + " with a passing result")
}
