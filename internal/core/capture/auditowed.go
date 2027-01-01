package capture

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/record/match"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// auditowed.go is the ledger half of ruling DQ1c (2026-09-30, the product
// thinker): an after-merge fidelity audit that fails or comes back undecided
// leaves the intent shipped and flagged, and ONE issue captured here carries
// the owed check. A later audit of the same receipt links to that issue while
// it is open rather than filing a double, and a passing re-audit resolves it.
// A failed audit links only to an issue of a grade the release gate stops for
// (changelog.GuardFindings): over a lower one it files a new major and
// declines the lower as its duplicate. The intent store calls both through the
// seam registered below (intent.SetAuditLedger), with its own lock released,
// since this ledger's lock comes first in the one lock order.

func init() {
	intent.SetAuditLedger(fileAuditOwed, clearAuditOwed)
	intent.SetAuditCarrierLookup(lookupAuditOwed)
	intent.SetAuditClearPlan(planClearAuditOwed)
}

// lookupAuditOwed is fileAuditOwed's read-only half, for the ingest's practice
// run: the open issue the filer would link, or none where it would file, and
// the open carriers it would decline as duplicates. It files nothing and takes
// no lock, so it writes nothing.
func lookupAuditOwed(ctx context.Context, o intent.AuditOwed) (intent.AuditCarriers, error) {
	open, err := openOwedCarriers(o.RepoRoot, o.IntentID, o.ReceiptID)
	if err != nil {
		return intent.AuditCarriers{}, err
	}
	return chooseCarrier(ctx, o, open)
}

// chooseCarrier splits the open carriers of o's owed check, ordered as
// openOwedCarriers orders them, into the one to link and those to decline. The
// first is linked, except that a failed check is linked only to one the release
// gate would stop the next cut for (changelog.CutHold): graded major or
// critical, outside the standing backlog, and not deferred. Where none is,
// all are declined and the filer files a new one, since a failed re-run is new
// evidence for this cut. A carrier deferred past a release this clone holds no
// tag for is refused (liveDeferralAnchor): the newest local tag may then not be
// the newest release, so what holds cannot be judged.
func chooseCarrier(ctx context.Context, o intent.AuditOwed, open []Issue) (intent.AuditCarriers, error) {
	keep := 0
	if o.Failed && len(open) > 0 {
		cut, err := changelog.NewCutHold(ctx, o.RepoRoot)
		if err != nil {
			return intent.AuditCarriers{}, fmt.Errorf("the newest release tag's ledger could not be read, so no open issue can be linked as holding the next release: %w", err)
		}
		anchor, err := liveDeferralAnchor(ctx, o.RepoRoot, open)
		if err != nil {
			return intent.AuditCarriers{}, err
		}
		if missing := missingTag(anchor, open); missing != "" {
			return intent.AuditCarriers{}, fmt.Errorf("an open issue carrying this check is deferred past %s, a release tag this clone does not hold, "+
				"so what holds the next release cannot be judged here; run git fetch --tags", missing)
		}
		for ; keep < len(open); keep++ {
			content, _, err := readWithChecksum(filepath.Join(o.RepoRoot, filepath.FromSlash(open[keep].Path)))
			if err != nil {
				return intent.AuditCarriers{}, err
			}
			if cut.Holds(open[keep].Path, content) {
				break
			}
		}
	}
	var c intent.AuditCarriers
	for i, iss := range open {
		if i == keep {
			c.Link = iss.ID
		} else {
			c.Decline = append(c.Decline, iss.ID)
		}
	}
	return c, nil
}

// missingTag is the tag an open carrier is deferred past that the checkout
// lacks, "" when it holds them all.
func missingTag(a deferralAnchor, open []Issue) string {
	if !a.unknown {
		return termsafe.Sanitize(a.stale)
	}
	for _, iss := range open {
		if iss.deferredAfter != "" {
			return termsafe.Sanitize(iss.deferredAfter)
		}
	}
	return ""
}

// Severity and category of an owed audit check. A criterion judged NOT_MET is
// a shipped behaviour that does not do what its intent promised: a bug, and
// major, since the changelog already announces it. A criterion judged only
// INCONCLUSIVE is a record that claims shipped with a check that could not
// confirm it: an inconsistency between the record and its evidence, and
// minor, since nothing is known to be wrong yet. The record names the audited
// intent in related_intents, so a drain hands it back as promoted whatever
// its severity: the owed check is the intent's, paid through its audit.
const (
	auditFailedSeverity    = "major"
	auditFailedCategory    = "bug"
	auditUndecidedSeverity = "minor"
	auditUndecidedCategory = "inconsistency"
)

// fileAuditOwed returns the open issue already carrying o's receipt, or files
// one through Capture, the one canonical filer. The open-issue scan and the
// filing are ONE step under the ledger lock, so two ingests of one failed
// audit racing each other file one issue and the second links to it: with the
// scan outside the lock, both saw no carrier and both filed.
//
// More than one open carrier (a race before the lock held the scan, an ingest
// whose intent write failed after its filing, or the minor of an undecided
// audit beside the major its failed re-run files) is collapsed: one is linked
// (chooseCarrier), and every other
// is declined as its duplicate through the ledger's own duplicate closure
// (wontfix with a duplicates link), after the lock is released since that verb
// takes it.
func fileAuditOwed(ctx context.Context, o intent.AuditOwed) (intent.AuditFiling, error) {
	rr, ir, err := resolveRoots(o.RepoRoot, "")
	if err != nil {
		return intent.AuditFiling{}, err
	}
	var (
		filing intent.AuditFiling
		extras []string
		done   = &auditUndo{repoRoot: o.RepoRoot}
	)
	err = withLedgerLock(rr, ir, func() error {
		open, err := openOwedCarriers(o.RepoRoot, o.IntentID, o.ReceiptID)
		if err != nil {
			return err
		}
		c, err := chooseCarrier(ctx, o, open)
		if err != nil {
			return err
		}
		extras = c.Decline
		if c.Link != "" {
			filing = intent.AuditFiling{IssueID: c.Link, Linked: true}
			return nil
		}
		req := auditOwedRequest(o, slices.DeleteFunc(slices.Clone(open), func(iss Issue) bool { return !slices.Contains(c.Decline, iss.ID) }))
		// The carriers about to be declined are not doubles for the match to
		// link: it would write the reverse of the duplicates link they get.
		req.MatchExcept = c.Decline
		res, err := captureHeld(req)
		if err != nil {
			return err
		}
		filing = intent.AuditFiling{IssueID: res.ID, Redacted: res.Redacted}
		done.filed, done.filedID = res.Path, res.ID
		return nil
	})
	if err != nil {
		return intent.AuditFiling{}, err
	}
	if err := done.closeShown(extras, ledgerMove{
		plan: func(id string) (TransitionResult, dryrun.Plan, error) {
			return PlanWontfix(declineRequest(o, id, filing.IssueID))
		},
		act: func(id string) (TransitionResult, error) { return Wontfix(declineRequest(o, id, filing.IssueID)) },
	}); err != nil {
		return intent.AuditFiling{Undo: done.undo()}, err
	}
	filing.Undo = done.undo()
	return filing, nil
}

// auditOwedRequest is the capture request filing o's owed check in place of
// replaced, the open carriers it declines: the new record names them, and keeps
// the highest grade among them.
func auditOwedRequest(o intent.AuditOwed, replaced []Issue) CaptureRequest {
	sev, cat := auditUndecidedSeverity, auditUndecidedCategory
	if o.Failed {
		sev, cat = auditFailedSeverity, auditFailedCategory
	}
	crit := owedList(o)
	text := auditOwedText(o, crit)
	if len(replaced) > 0 {
		ids := make([]string, 0, len(replaced))
		for _, iss := range replaced {
			ids = append(ids, iss.ID)
			if severityRank[iss.Severity] > severityRank[Severity(sev)] {
				sev = string(iss.Severity)
			}
		}
		text = strings.TrimRight(text, "\n") + "\n\nIt replaces " + strings.Join(ids, ", ") + ", declined as its duplicate.\n"
	}
	return CaptureRequest{
		RepoRoot:       o.RepoRoot,
		Text:           text,
		Severity:       Severity(sev),
		Category:       Category(cat),
		Source:         "agent-finding",
		FoundDuring:    "abcd intent audit ingest, the after-merge fidelity audit of " + o.IntentID + " (receipt " + o.ReceiptID + ")",
		FoundAt:        o.IntentPath,
		RelatedIntents: []string{o.IntentID},
		Remedy:         auditOwedRemedy(o, crit),
		// The filing-time match compares the owed check's own words, so a
		// record another filer holds for the same shortfall is linked.
		Match:     auditMatchConfig(o.RepoRoot),
		MatchText: auditOwedTitle(o, crit),
	}
}

// clearAuditOwed resolves every open issue carrying the owed check of a
// receipt a passing audit judged: the one the flag names, when the receipt
// carries a flag, and any other carrier of the same receipt a race or a failed
// intent write left open, flag or no flag, so none outlives the check it
// carries. One List of the open ledger finds them. An issue no longer open
// (resolved or declined by hand, or by a concurrent re-run) is left as it
// stands.
func clearAuditOwed(c intent.AuditCleared) (func() error, error) {
	carriers, err := clearedCarriers(c)
	if err != nil {
		return nil, err
	}
	done := &auditUndo{repoRoot: c.RepoRoot, flagged: c.IssueID}
	if err := done.closeShown(carriers, ledgerMove{
		plan: func(id string) (TransitionResult, dryrun.Plan, error) { return PlanResolve(clearRequest(c, id)) },
		act:  func(id string) (TransitionResult, error) { return Resolve(clearRequest(c, id)) },
	}); err != nil {
		return done.undo(), err
	}
	return done.undo(), nil
}

// planClearAuditOwed is clearAuditOwed's read-only half, for the ingest's
// practice run: the writes each resolution would make.
func planClearAuditOwed(c intent.AuditCleared) ([]dryrun.Write, error) {
	carriers, err := clearedCarriers(c)
	if err != nil {
		return nil, err
	}
	var writes []dryrun.Write
	for _, id := range carriers {
		_, plan, err := PlanResolve(clearRequest(c, id))
		if errors.Is(err, ErrTransitionConflict) {
			continue
		}
		if err != nil {
			return nil, err
		}
		writes = append(writes, plan.Writes...)
	}
	return writes, nil
}

// clearedCarriers lists the issues a passing audit resolves.
func clearedCarriers(c intent.AuditCleared) ([]string, error) {
	open, err := openOwedCarriers(c.RepoRoot, c.IntentID, c.ReceiptID)
	if err != nil {
		return nil, err
	}
	var carriers []string
	for _, iss := range open {
		carriers = append(carriers, iss.ID)
	}
	if c.IssueID != "" && !contains(carriers, c.IssueID) {
		flagged, err := isOpenIssue(c.RepoRoot, c.IssueID)
		if err != nil {
			return nil, err
		}
		if flagged {
			carriers = append([]string{c.IssueID}, carriers...)
		}
	}
	return carriers, nil
}

// clearRequest is the resolution of one carrier of c's cleared check.
func clearRequest(c intent.AuditCleared, id string) ResolveRequest {
	return ResolveRequest{
		RepoRoot: c.RepoRoot,
		ID:       id,
		Resolution: fmt.Sprintf("A re-run of the fidelity audit of %s (receipt %s) judged no criterion NOT_MET or INCONCLUSIVE, "+
			"so the check this record carried is met and the intent's audit-owed flag is cleared.", c.IntentID, c.ReceiptID),
		Impact:   "fix",
		ByIntent: c.IntentID,
		Grounds: "pursued: the passing re-audit is the check this record carried; " +
			"a later audit of the same receipt judging a criterion NOT_MET or INCONCLUSIVE would show it wrong",
	}
}

// isOpenIssue reports whether id is in the open ledger.
func isOpenIssue(repoRoot, id string) (bool, error) {
	list, err := List(ListRequest{RepoRoot: repoRoot, State: StateOpen})
	if err != nil {
		return false, err
	}
	for _, iss := range list.Issues {
		if iss.ID == id {
			return true, nil
		}
	}
	return false, nil
}

// openOwedCarriers lists the open issues carrying the owed check of the
// intent's receipt, the most severe first and the oldest first within a grade.
// It takes no lock: fileAuditOwed calls it under the ledger lock it holds.
func openOwedCarriers(repoRoot, intentID, rcp string) ([]Issue, error) {
	list, err := List(ListRequest{RepoRoot: repoRoot, State: StateOpen})
	if err != nil {
		return nil, err
	}
	var out []Issue
	for _, iss := range list.Issues {
		if carriesOwedAudit(iss, intentID, rcp) {
			out = append(out, iss)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if a, b := severityRank[out[i].Severity], severityRank[out[j].Severity]; a != b {
			return a > b
		}
		return olderIssID(out[i].ID, out[j].ID)
	})
	return out, nil
}

// olderIssID orders two iss ids by age: a longer number is a later mint (the
// timestamp-numeric ids are longer than every ordinal), and ids of one length
// order by their digits.
func olderIssID(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

// declineRequest closes an extra carrier of o's owed check as a duplicate of
// keep.
func declineRequest(o intent.AuditOwed, id, keep string) WontfixRequest {
	return WontfixRequest{
		RepoRoot: o.RepoRoot,
		ID:       id,
		Reason: fmt.Sprintf("A duplicate of %s, which carries the same owed check of the fidelity audit of %s (receipt %s): "+
			"one issue carries an owed audit check, and the flag names %s.", keep, o.IntentID, o.ReceiptID, keep),
		Duplicates: []string{keep},
	}
}

// carriesOwedAudit reports whether iss is the record carrying the owed check of
// the intent's receipt: it relates to the intent and names the receipt.
func carriesOwedAudit(iss Issue, intentID, rcp string) bool {
	return contains(iss.RelatedIntents, intentID) && strings.Contains(iss.Body, "(receipt "+rcp+")")
}

func owedList(o intent.AuditOwed) string {
	parts := make([]string, 0, len(o.Criteria))
	for _, c := range o.Criteria {
		parts = append(parts, c.ID+" "+c.Verdict)
	}
	return strings.Join(parts, ", ")
}

func auditOwedTitle(o intent.AuditOwed, crit string) string {
	if o.Failed {
		return fmt.Sprintf("The after-merge fidelity audit of %s judged a criterion unmet, so its check is still owed: %s", o.IntentID, crit)
	}
	return fmt.Sprintf("The after-merge fidelity audit of %s could not decide a criterion, so its check is still owed: %s", o.IntentID, crit)
}

// auditOwedText is the filed record's body: the title line the slug is derived
// from, then the receipt, the flag and the way the record closes.
func auditOwedText(o intent.AuditOwed, crit string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", auditOwedTitle(o, crit))
	fmt.Fprintf(&b, "The audit of %s (receipt %s) judged %s. The intent stays in shipped/ and its changelog entry stands; "+
		"its Audit Notes carry an audit-owed flag naming these criteria until a re-run of the audit passes (ruling DQ1c, 2026-09-30).\n\n",
		o.IntentID, o.ReceiptID, crit)
	fmt.Fprintf(&b, "Remedy: %s. `abcd intent audit %s` rewrites the review request for the re-run, and "+
		"`abcd intent audit ingest --verdict-json <path>` ingests its verdict: one with no criterion NOT_MET or INCONCLUSIVE "+
		"clears the flag and resolves this record.\n", o.Remedy(), o.IntentID)
	return b.String()
}

// auditOwedRemedy is the record's remedy: real work, not the automatic filers'
// placeholder, since the flag says what must be done.
func auditOwedRemedy(o intent.AuditOwed, crit string) string {
	if o.Failed {
		return fmt.Sprintf("fix, then re-run the audit: make %s of %s hold in the delivered code, then re-emit the request with `abcd intent audit %s` "+
			"and ingest the re-run's verdict; a verdict with no criterion NOT_MET or INCONCLUSIVE clears the flag and resolves this record",
			crit, o.IntentID, o.IntentID)
	}
	return fmt.Sprintf("re-run the audit: re-emit the request with `abcd intent audit %s`, give the auditor the evidence %s lacked, "+
		"and ingest the re-run's verdict; a verdict with no criterion NOT_MET or INCONCLUSIVE clears the flag and resolves this record",
		o.IntentID, crit)
}

// auditMatchConfig is the filing-time match's configuration, read as the
// capture verb reads it. A configuration the reader refuses files the record
// unmatched rather than refusing the filing, as every filer does.
func auditMatchConfig(repoRoot string) *match.Config {
	roots, _ := layered.RootsFor(repoRoot)
	cfg, err := match.LoadConfig(roots)
	if err != nil {
		return nil
	}
	return &cfg
}
