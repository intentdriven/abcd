package changelog

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// SurfaceGuardStatus is the guardrail's verdict on a cut. Four states, kept
// apart because a caller that conflated them would ship the wrong release:
//
//	SurfaceGuardPassed  — the cut may proceed.
//	SurfaceGuardFailed  — the surface narrowed and nothing in the cut declares
//	                      it; Reason names every changed surface.
//	SurfaceGuardRefused — the guardrail could not compare at all; Reason says
//	                      what to do about it.
//	SurfaceGuardNotArmed — the repository keeps no command snapshot, so there
//	                      was never anything to compare; the cut may proceed
//	                      and Reason says what was not checked.
//
// A refusal is NOT a pass. Failing to distinguish them is the whole risk of the
// first cut, which is the one with no baseline to compare against.
type SurfaceGuardStatus string

// The three verdicts. The string values are what a rendered preview prints and
// what a machine-readable front door emits, so renaming a constant is safe and
// changing a value is a contract change.
const (
	SurfaceGuardPassed  SurfaceGuardStatus = "passed"
	SurfaceGuardFailed  SurfaceGuardStatus = "failed"
	SurfaceGuardRefused SurfaceGuardStatus = "refused"
	// SurfaceGuardNotArmed is spelt as a launch gate that did not run is.
	SurfaceGuardNotArmed SurfaceGuardStatus = "not_armed"
)

// notArmedReason is the one line a report carries where the guard is not armed.
const notArmedReason = "no command snapshot is kept here, so a change to a command surface was not checked; " +
	"the impact each record declares decides the version"

// Allows reports whether the verdict lets the cut proceed.
func (s SurfaceGuardStatus) Allows() bool {
	return s == SurfaceGuardPassed || s == SurfaceGuardNotArmed
}

// SurfaceGuard is the outcome of the surface-break guardrail at a release cut.
//
// Like Derivation, a refusal is modelled as a VALUE rather than an error: "this
// cut cannot be guarded" is a legitimate result a read-only preview must render,
// and errors are reserved for "the repository could not be read at all".
type SurfaceGuard struct {
	// BaseTag is the release tag the baseline snapshot was read from, empty
	// when no tag resolved.
	BaseTag string `json:"base_tag"`
	// Status is the verdict.
	Status SurfaceGuardStatus `json:"status"`
	// Breaks is every structural narrowing found, in canonical order. It is
	// populated on a PASS too when a break was declared: the release notes have
	// to describe what broke, so a declared break is reported, not discarded.
	Breaks []surface.Break `json:"breaks,omitempty"`
	// BreakingDeclared reports whether the cut ADDS a record whose impact is
	// breaking — the author's declaration that this release narrows the surface
	// on purpose. See RecordSet.DeclaresBreak for why the removed side does not
	// count.
	BreakingDeclared bool `json:"breaking_declared"`
	// Reason names what to fix, or what was not checked where the guard is not
	// armed; empty on a clean pass.
	Reason string `json:"reason,omitempty"`
	// NewCommands is every command path the current surface holds that the
	// anchor's snapshot does not, sorted: the verbs the last release lacked.
	// It is a report, never a reason to refuse, and the composer reads it so a
	// fix to one of them is worded as what it does rather than as a fix
	// (iss-2610172148157726).
	NewCommands []string `json:"new_commands,omitempty"`
}

// GuardSurface runs the release surface guardrail over the repository at root
// and writes nothing (spc-10 AC 4, plan outcome 5).
//
// The comparison is the BASELINE AS OF THE LAST RELEASE TAG against the current
// surface the caller hands in. Reading the baseline out of the tag is the single
// load-bearing decision in this function, and the obvious "simplification" is
// what would destroy it: the committed snapshot is kept byte-equal to the live
// command tree by a drift test, so comparing the committed FILE against the
// current tree would compare a file with itself, never report a break, and leave
// a green light where a guardrail was meant to be.
//
// current is passed in rather than built here because building it means walking
// the live cobra command tree, and internal/core must not know cobra. The front
// door (internal/surface/cli) owns the walk; this owns the judgement.
//
// The cut's own records answer "was this break declared?". Both the record set
// and the impact ordering are phase 1's (ShippedSince and RecordSet.DeclaresBreak),
// so the guardrail and the version derivation can never disagree about what
// shipped or about what breaking means. A break passes when — and only when — the
// cut ADDS a record whose impact is breaking; a superseded record leaving the
// terminal folder declares nothing about this release.
//
// It is not armed where the repository keeps no snapshot at all: HEAD's tree
// carries none and no release tag's ever did (iss-2611060809192132). Only
// abcd's own tree writes one, so in any other repository there is nothing to
// compare and never was.
//
// Otherwise it refuses, rather than passing, in three fail-closed cases:
//
//   - No release tag, with a snapshot at HEAD. There is no immutable anchor to
//     read a baseline from.
//   - The tag's tree carries no snapshot, and HEAD's or an earlier release's
//     does: one was removed, or never released. A repository that had the guard
//     keeps it, whatever a later release lost. The refusal text names the
//     clean-cutover manual roll, which is what puts a baseline into a tag.
//   - current disagrees with the snapshot committed at HEAD. See
//     currentMatchesHead: the caller walks a compiled-in command tree, and a
//     binary older than the tree being released reproduces the LAST release's
//     surface, which would diff the baseline against itself.
//
// A snapshot that is present at the tag but cannot be decoded is an ERROR, not a
// refusal: a corrupt baseline read as "no surface" would make every command in
// the release look like surface that never existed.
func GuardSurface(root string, current surface.Snapshot) (SurfaceGuard, error) {
	var g SurfaceGuard

	base, hasTag, err := LatestReleaseTag(root)
	if err != nil {
		return SurfaceGuard{}, err
	}
	if !hasTag {
		kept, err := keepsSnapshot(root)
		if err != nil {
			return SurfaceGuard{}, err
		}
		if !kept {
			return notArmedGuard(g), nil
		}
		advice, err := noTagAdvice(root)
		if err != nil {
			return SurfaceGuard{}, err
		}
		return refuseGuard(g, "no release tag found — the surface baseline is read from the last release tag, "+
			"and without one no break can be detected; the tagged commit must hold "+surface.SnapshotPath+": "+advice), nil
	}
	g.BaseTag = base.Tag()

	baseline, hasBaseline, err := surfaceSnapshotAt(root, g.BaseTag)
	if err != nil {
		return SurfaceGuard{}, err
	}
	if !hasBaseline {
		kept, err := keepsSnapshot(root)
		if err != nil {
			return SurfaceGuard{}, err
		}
		if !kept {
			return notArmedGuard(g), nil
		}
		return refuseGuard(g, noBaselineReason(g.BaseTag)), nil
	}

	matches, reason, err := currentMatchesHead(root, current)
	if err != nil {
		return SurfaceGuard{}, err
	}
	if !matches {
		return refuseGuard(g, reason), nil
	}

	g.NewCommands = newCommands(baseline, current)

	records, err := ShippedSince(root, g.BaseTag)
	if err != nil {
		return SurfaceGuard{}, err
	}
	g.BreakingDeclared = records.DeclaresBreak()
	g.Breaks = surface.Diff(baseline, current)

	if len(g.Breaks) == 0 || g.BreakingDeclared {
		g.Status = SurfaceGuardPassed
		return g, nil
	}
	g.Status = SurfaceGuardFailed
	g.Reason = failureReason(g.BaseTag, g.Breaks)
	return g, nil
}

// failureReason names every changed surface, because "a break was detected"
// sends the operator hunting through a 500-line snapshot for it. Each break is
// listed on its own line so a long list stays readable in a terminal, and the
// remedy states both ways out: declare it, or restore the surface.
func failureReason(baseTag string, breaks []surface.Break) string {
	lines := make([]string, 0, len(breaks))
	for _, b := range breaks {
		lines = append(lines, "  - "+b.String())
	}
	return fmt.Sprintf("the public surface narrowed since %s and no record in the cut declares it:\n%s\n"+
		"either ship a record with `impact: breaking` in this cut, or restore the surface", baseTag, strings.Join(lines, "\n"))
}

// currentMatchesHead checks the caller's current surface against the snapshot
// committed at HEAD, and is what closes the stale-binary hole.
//
// current is walked from a COMPILED-IN command tree: the front door reflects over
// the cobra tree of the process that is running. An installed release binary
// therefore reports the surface of the release it was built from, not of the tree
// being released — so a command deleted since that build is missing from the
// baseline's counterpart as well, the diff comes back empty, and a real break
// ships labelled additive. Nothing else in the guardrail can see this: every
// other input (the baseline, the records) is read from git and would look
// perfectly consistent.
//
// HEAD's committed snapshot is the tree's own statement of its surface, kept
// honest by the drift test, so equality with it is exactly the proof that the
// walking binary IS the tree being released. A mismatch is a refusal rather than
// a failure: nothing has been shown about compatibility, only that the guardrail
// cannot trust its own input.
//
// HEAD is read rather than the working tree for the reason ShippedSince reads it:
// a release is cut from a commit, and a dirty or half-staged tree must not be
// able to change what a release gate concludes.
func currentMatchesHead(root string, current surface.Snapshot) (bool, string, error) {
	head, found, err := surfaceSnapshotAt(root, "HEAD")
	if err != nil {
		return false, "", err
	}
	if !found {
		return false, fmt.Sprintf("no surface snapshot committed at HEAD — %s is absent from the tree being "+
			"released, so the surface this binary reports cannot be checked against it (%s)",
			surface.SnapshotPath, regenerateRemedy), nil
	}

	wantBytes, err := surface.Encode(head)
	if err != nil {
		return false, "", err
	}
	gotBytes, err := surface.Encode(current)
	if err != nil {
		return false, "", err
	}
	if !bytes.Equal(wantBytes, gotBytes) {
		reason := fmt.Sprintf("the surface this binary reports does not match %s at HEAD, so the guardrail "+
			"would compare the wrong tree and cannot answer whether the release breaks anything. Either the "+
			"binary predates the tree being released — rebuild it from this tree — or the snapshot is stale (%s).",
			surface.SnapshotPath, regenerateRemedy)
		// A regroup changes no invocation, so nothing but this comparison sees
		// it; naming each moved verb is what makes the refusal actionable
		// (itd-146 criterion 4).
		if moved := surface.PlacementChanges(head, current); len(moved) > 0 {
			reason += "\nhelp placement differs from HEAD's snapshot:\n  - " + strings.Join(moved, "\n  - ")
		}
		// A reworded sentence is the same case: Diff never reads it
		// (itd-2609212113220149), so this comparison is what names it.
		if reworded := surface.SentenceChanges(head, current); len(reworded) > 0 {
			reason += "\nsentence differs from HEAD's snapshot:\n  - " + strings.Join(reworded, "\n  - ")
		}
		return false, reason, nil
	}
	return true, "", nil
}

// regenerateRemedy names the generator once, so both halves of the stale-surface
// refusal tell the operator the same thing to run.
const regenerateRemedy = "regenerate and commit it with `go generate ./internal/surface/cli`"

// noBaselineReason is the fail-closed refusal for a tag with no snapshot in its
// tree. It says what the state IS and what ends it, because this is not a
// transient error an operator can retry away: it holds for every cut until a
// release ships that carries the baseline, and an operator who reads it as a bug
// will go looking for one that is not there.
func noBaselineReason(baseTag string) string {
	return fmt.Sprintf("no surface baseline in %s — %s is absent from that release's tree, so a break cannot be "+
		"detected and the cut refuses rather than passing unguarded. The baseline was seeded after %s, so every cut "+
		"refuses until a release is cut that CONTAINS it; the clean-cutover manual roll is what puts it into a tag.",
		baseTag, surface.SnapshotPath, baseTag)
}

// refuseGuard stamps a refusal, clearing anything that could read as a verdict
// on the surface. Whatever was resolved before the refusal (the anchor tag) is
// kept, because it is what the operator needs to act on the message.
func refuseGuard(g SurfaceGuard, reason string) SurfaceGuard {
	g.Status = SurfaceGuardRefused
	g.Reason = reason
	g.Breaks = nil
	g.BreakingDeclared = false
	return g
}

// notArmedGuard stamps the not-armed verdict.
func notArmedGuard(g SurfaceGuard) SurfaceGuard {
	g.Status = SurfaceGuardNotArmed
	g.Reason = notArmedReason
	return g
}

// keepsSnapshot reports whether the repository keeps a command snapshot: HEAD's
// tree carries one, or some release tag's does. The tags are what a branch
// cannot edit, so no change to a branch answers false for a repository that
// released one.
func keepsSnapshot(root string) (bool, error) {
	refs := []string{"HEAD"}
	tags, err := launch.GitExistingTags(root)
	if err != nil {
		return false, err
	}
	for _, tag := range tags {
		refs = append(refs, tag.Tag())
	}
	for _, ref := range refs {
		kept, err := snapshotPresentAt(root, ref)
		if err != nil || kept {
			return kept, err
		}
	}
	return false, nil
}

// snapshotPresentAt probes ref's tree for the surface snapshot with ls-tree,
// read as stored, so a missing path is told apart from a ref git cannot read.
func snapshotPresentAt(root, ref string) (bool, error) {
	listed, err := gitutil.RunCappedAsStored(root, maxSnapshotListing, "ls-tree", "-z", "--name-only", ref, "--", surface.SnapshotPath)
	if err != nil {
		return false, fmt.Errorf("looking for %s at %s: %w", surface.SnapshotPath, ref, err)
	}
	return strings.Trim(listed, "\x00") != "", nil
}

// maxSnapshotBytes caps the guarded blob read, in the same order and for the
// same reason as maxRecordBytes: the snapshot is a few hundred lines of JSON, so
// a blob that is not one must not stream unbounded input into a release gate.
const maxSnapshotBytes = 4 << 20

// maxSnapshotListing bounds the listing that probes for the snapshot: one
// path's entry, so anything near it is not that listing.
const maxSnapshotListing = 64 << 10

// surfaceSnapshotAt reads the committed surface snapshot out of ref's tree.
//
// Presence is probed with ls-tree rather than inferred from `cat-file` failing,
// because that command fails identically for "the path is not in this tree" and
// for "this ref does not exist" — and collapsing those would turn an unreadable
// repository into a silent "no baseline" refusal. A missing path returns
// found=false with no error, which the caller turns into the fail-closed
// refusal; anything git could not answer at all is returned as an error.
//
// Both reads are made as stored (RunCappedAsStored), so no refs/replace entry
// or commit-graph stands another tree or snapshot in for the one ref holds,
// and a blob past maxSnapshotBytes is an error, never a truncated snapshot.
func surfaceSnapshotAt(root string, ref string) (surface.Snapshot, bool, error) {
	present, err := snapshotPresentAt(root, ref)
	if err != nil || !present {
		return surface.Snapshot{}, false, err
	}

	blob, err := gitutil.RunCappedAsStored(root, maxSnapshotBytes, "cat-file", "blob", ref+":"+surface.SnapshotPath)
	if err != nil {
		return surface.Snapshot{}, false, fmt.Errorf("reading %s at %s: %w", surface.SnapshotPath, ref, err)
	}
	snap, err := surface.Decode([]byte(blob))
	if err != nil {
		return surface.Snapshot{}, false, fmt.Errorf("decoding %s at %s: %w", surface.SnapshotPath, ref, err)
	}
	return snap, true, nil
}

// newCommands is every command path in current that baseline does not hold,
// sorted.
func newCommands(baseline, current surface.Snapshot) []string {
	had := make(map[string]bool, len(baseline.Commands))
	for _, c := range baseline.Commands {
		had[c.Path] = true
	}
	var out []string
	for _, c := range current.Commands {
		if !had[c.Path] {
			out = append(out, c.Path)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// RefusalCodeGuardStatus is the refusal-code guard's verdict on a cut.
type RefusalCodeGuardStatus string

// The two verdicts. The string values are what a machine-readable front door
// emits.
const (
	RefusalCodeGuardPassed RefusalCodeGuardStatus = "passed"
	RefusalCodeGuardFailed RefusalCodeGuardStatus = "failed"
)

// RefusalCodeGuard is the outcome of the refusal-code guard at a release cut
// (adr-2610301638558260, spc-2610301431108175 step 1).
type RefusalCodeGuard struct {
	// BaseTag is the release tag whose ledger was read.
	BaseTag string `json:"base_tag"`
	// Status is the verdict.
	Status RefusalCodeGuardStatus `json:"status"`
	// Missing is every code the tag's ledger lists that HEAD's does not,
	// sorted: a code renamed or removed since the release that carried it.
	Missing []refusal.Code `json:"missing,omitempty"`
	// Revived is every code the tag's ledger lists as retired that HEAD's
	// lists as live, sorted: a retired name handed to a refusal again.
	Revived []refusal.Code `json:"revived,omitempty"`
	// Reason names what to fix; empty on a pass.
	Reason string `json:"reason,omitempty"`
}

// GuardRefusalCodes compares the ledger of refusal codes at baseTag with the
// one committed at HEAD and writes nothing. Once a release has carried a code,
// the code stays: it is never renamed or removed, and a code retired stays
// retired, so the name is never handed to a different refusal. A cut that
// breaks either refuses, naming every code.
//
// The ledger is read out of the tag for the reason GuardSurface reads the
// snapshot out of it: the committed ledger is held equal to the registry by a
// drift test, so comparing it with the registry would compare a file with
// itself. HEAD is read rather than the working tree, as ShippedSince reads it,
// so a dirty tree cannot change what the gate concludes.
//
// A tag whose tree carries no ledger passes: that release carried no codes, so
// there is no code to keep, and the rule binds from the first tag whose ledger
// lists them (adr-2610301638558260, consequences). A ledger present at the tag
// that cannot be read is an error, never an empty list.
func GuardRefusalCodes(root, baseTag string) (RefusalCodeGuard, error) {
	g := RefusalCodeGuard{BaseTag: baseTag, Status: RefusalCodeGuardPassed}
	// Before a first release no code has been carried.
	if baseTag == "" {
		return g, nil
	}
	atTag, found, err := refusalLedgerAt(root, baseTag)
	if err != nil {
		return RefusalCodeGuard{}, err
	}
	if !found {
		return g, nil
	}
	atHead, _, err := refusalLedgerAt(root, "HEAD")
	if err != nil {
		return RefusalCodeGuard{}, err
	}
	live := make(map[refusal.Code]bool, len(atHead.Codes))
	for _, c := range atHead.Codes {
		live[c.Code] = c.Retired == ""
	}
	for _, c := range atTag.Codes {
		isLive, present := live[c.Code]
		switch {
		case !present:
			g.Missing = append(g.Missing, c.Code)
		case c.Retired != "" && isLive:
			g.Revived = append(g.Revived, c.Code)
		}
	}
	slices.Sort(g.Missing)
	slices.Sort(g.Revived)
	var reasons []string
	if len(g.Missing) > 0 {
		reasons = append(reasons, fmt.Sprintf("refusal codes %s carried are missing from %s at HEAD: %s; "+
			"a published code is never renamed or removed, so restore it in internal/core/refusal "+
			"(mark it retired if its refusal is gone) and run `make refusal-codes-sync`",
			baseTag, refusal.LedgerPath, joinCodes(g.Missing)))
	}
	if len(g.Revived) > 0 {
		reasons = append(reasons, fmt.Sprintf("refusal codes %s carried as retired are live again at HEAD: %s; "+
			"a retired code is never handed to a refusal again, so give the refusal a new code",
			baseTag, joinCodes(g.Revived)))
	}
	if len(reasons) > 0 {
		g.Status = RefusalCodeGuardFailed
		g.Reason = strings.Join(reasons, "\n")
	}
	return g, nil
}

func joinCodes(codes []refusal.Code) string {
	out := make([]string, len(codes))
	for i, c := range codes {
		out[i] = string(c)
	}
	return strings.Join(out, ", ")
}

// refusalLedgerAt reads the committed ledger of refusal codes out of ref's
// tree, probing for it first, as surfaceSnapshotAt does, so a missing path is
// told apart from a ref git cannot read.
func refusalLedgerAt(root, ref string) (refusal.Ledger, bool, error) {
	listed, err := gitutil.RunCappedAsStored(root, maxSnapshotListing, "ls-tree", "-z", "--name-only", ref, "--", refusal.LedgerPath)
	if err != nil {
		return refusal.Ledger{}, false, fmt.Errorf("looking for %s at %s: %w", refusal.LedgerPath, ref, err)
	}
	if strings.Trim(listed, "\x00") == "" {
		return refusal.Ledger{}, false, nil
	}
	blob, err := gitutil.RunCappedAsStored(root, maxSnapshotBytes, "cat-file", "blob", ref+":"+refusal.LedgerPath)
	if err != nil {
		return refusal.Ledger{}, false, fmt.Errorf("reading %s at %s: %w", refusal.LedgerPath, ref, err)
	}
	l, err := refusal.DecodeLedger([]byte(blob))
	if err != nil {
		return refusal.Ledger{}, false, fmt.Errorf("decoding %s at %s: %w", refusal.LedgerPath, ref, err)
	}
	return l, true, nil
}
