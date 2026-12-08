package scaffold

// abcdSemanticGates is the required host-run detector list abcd-cli's release
// gate arms (see .abcd/development/release-gate/README.md). It is the reference
// semantic-gate set the self-scaffold parity rendering reproduces.
var abcdSemanticGates = []string{"docs-currency-reviewer", "iss35-brief-surface-crosscheck"}

// abcdExtraGates are the deterministic verify steps abcd-cli runs after its
// merge-queue step, in place of the generic Go leg (gofmt/build/vet/test/race),
// which the queue's check (ubuntu-latest) job already ran on the released
// commit beside its smoke job, both of which that step requires
// (iss-2612031238180751). They render
// into both the verify job and the runbook's numbered gate list from this one
// source, so the gate_lockstep invariant (runbook list == workflow steps)
// holds by construction.
//
// The docs lint runs with --release-gate here, and only here: a citation past
// its staleness threshold blocks a release, while ci.yml's commit-time lint
// keeps it a warning (spc-17; iss-2609091801085579).
var abcdExtraGates = []Gate{
	{Name: "Record-lint (design-record drift gate)", Run: "go run ./cmd/record-lint"},
	{Name: "Docs-lint (docs-currency gate)", Run: "go run ./cmd/abcd lint docs --release-gate"},
	{Name: "Reviews-charter discipline (RD001-RD004)", Run: "bash scripts/check-reviews.sh"},
}

// AbcdSubstitutions is abcd-cli's own fact set: the fixed inputs that regenerate
// its live release.yml / auto-release.yml byte-for-byte (self-scaffold parity,
// spc-14 decision b). It is deliberately hard-coded, not derived — it is the
// reference rendering the parity test pins, and deriving it would let the pin
// track the derivation rather than the proven workflow.
func AbcdSubstitutions() Substitutions {
	return Substitutions{
		DefaultBranch:   "main",
		Abcd:            true,
		ReleaseWorkflow: "release.yml",
		GoModule:        true,
		ExtraGates:      abcdExtraGates,
		SemanticGates:   abcdSemanticGates,
	}
}

// bareExtraGates are the deterministic verify steps a managed repo inherits
// beyond the generic Go leg: the reviews-charter shape (RD001) the scaffold
// writes beside the runbook, so a release's sha-keyed receipt directories are
// held exempt by the same file that holds the dated reviews to their shape.
var bareExtraGates = []Gate{
	{Name: "Reviews-charter shape (RD001)", Run: "bash " + CheckReviewsPath},
}

// BareSubstitutions is the degraded fact set a managed repo with no semantic
// detectors receives: the deterministic Go gates and the reviews-charter shape,
// a generic build, and no host-run semantic gate (spc-14 clean degradation).
// CIChecks is the caller's to set from DeriveCIChecks. DefaultBranch is the repo's
// own fact, derived by the caller; the Go toolchain is not a substitution at all,
// because the rendered workflows read it out of the adopter's go.mod.
func BareSubstitutions(defaultBranch string) Substitutions {
	return Substitutions{
		DefaultBranch:   defaultBranch,
		Abcd:            false,
		ReleaseWorkflow: "release.yml",
		GoModule:        true,
		ExtraGates:      bareExtraGates,
		SemanticGates:   nil,
	}
}
