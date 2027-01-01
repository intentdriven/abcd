package intent

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/dryrun"
)

// audit_owed.go — what an after-merge fidelity audit that fails or comes back
// undecided leaves behind (ruling DQ1c, 2026-09-30, the product thinker):
//
//	"(a) STAYS SHIPPED, FLAGGED: the intent stays in shipped/, its changelog
//	entry stands, and a 'check still owed' flag names the unmet/undecided
//	criteria until it is fixed and re-checked."
//
// The owed check is carried by ONE issue the ledger captures automatically,
// naming the intent and the remaining criteria, with a real remedy: "fix, then
// re-run the audit" when a criterion is NOT_MET, "re-run the audit" when the
// verdict was only undecided (INCONCLUSIVE). A later audit of the same receipt
// that judges no criterion NOT_MET or INCONCLUSIVE clears the flag with a dated
// Audit Notes line and resolves that issue. Nothing un-ships: the intent never
// leaves shipped/ (lifecycle.go's "never un-ship" and itd-50 stand).
//
// The ledger's package imports this one, so the filer is a seam it registers
// from init (SetAuditLedger), as it registers its lock (SetLedgerLock). The
// ledger's lock comes before this store's in the one lock order, so the ingest
// calls the seam with the intent store's lock RELEASED: it judges the verdict
// and composes and checks the whole block under the lock, files or resolves,
// and then writes the record under the ledger lock and this store's, once the
// ledger confirms that the issue a flag will name carries the check still, or
// that none is open for a pass, judging the record afresh (IngestVerdictBytes). A write refused or failed after the ledger moved puts
// the ledger back (the seam's undo), so a verdict that is not recorded has
// moved nothing.

// OwedCriterion is one criterion an audit judged NOT_MET or INCONCLUSIVE.
type OwedCriterion struct {
	ID      string `json:"criterion_id"`
	Verdict string `json:"verdict"`
}

// AuditOwed is the check an after-merge audit leaves owed on a shipped intent.
type AuditOwed struct {
	RepoRoot   string
	IntentID   string
	IntentPath string // repo-relative, slash-separated
	ReceiptID  string
	Criteria   []OwedCriterion
	// Failed is true when a criterion is NOT_MET, false when every owed one is
	// INCONCLUSIVE.
	Failed bool
}

// Remedy is the flag's remedy: fix, then re-run, for a failed audit; only the
// re-run for an undecided one.
func (o AuditOwed) Remedy() string {
	if o.Failed {
		return "fix, then re-run the audit"
	}
	return "re-run the audit"
}

// AuditFiling is the ledger's answer to an owed check: the issue carrying it,
// and whether that issue was already open (linked) rather than filed now.
type AuditFiling struct {
	IssueID string
	Linked  bool
	// Redacted counts the spans replaced in an issue filed now.
	Redacted int
	// Undo puts back every record the filing wrote or moved; nil when it
	// changed nothing. A filer that fails part of the way sets it too.
	Undo func() error
}

// AuditCarriers is the ledger's answer to a practice run: Link, the open issue
// the filer would link ("" where it would file one), and Decline, the open
// carriers of the same check it would decline as that issue's duplicates.
type AuditCarriers struct {
	Link    string
	Decline []string
}

// AuditCleared asks the ledger to resolve the open issues carrying the owed
// check of a receipt a passing audit judged: IssueID, the one the flag names
// (empty when the receipt carries no flag), and every other open carrier.
type AuditCleared struct {
	RepoRoot  string
	IntentID  string
	ReceiptID string
	IssueID   string
}

var (
	auditOwedFiler func(context.Context, AuditOwed) (AuditFiling, error)
	// auditOwedClearer resolves the cleared check's carriers and returns how
	// to put them back, nil when it moved none, on an error too.
	auditOwedClearer func(AuditCleared) (func() error, error)
	// auditOwedClearPlan is the clearer's read-only half, for a practice run:
	// the writes its moves would make.
	auditOwedClearPlan func(AuditCleared) ([]dryrun.Write, error)
	// auditOwedCarriers is the filer's read-only half, for a practice run:
	// what the filer would link and decline among the open issues already
	// carrying an owed check.
	auditOwedCarriers func(context.Context, AuditOwed) (AuditCarriers, error)
	// auditNow dates the clearance line; a test pins it.
	auditNow = time.Now
)

// SetAuditLedger registers the ledger's filer and resolver for owed audit
// checks, for the package that owns the ledger to call once, from init. In a
// binary that links no ledger both stay nil: the flag is still written, and
// says that no issue carries it.
func SetAuditLedger(file func(context.Context, AuditOwed) (AuditFiling, error), clear func(AuditCleared) (func() error, error)) {
	auditOwedFiler, auditOwedClearer = file, clear
}

// SetAuditClearPlan registers the ledger's read-only account of the moves a
// passing re-audit makes, which PlanVerdictIngest reports as writes.
func SetAuditClearPlan(plan func(AuditCleared) ([]dryrun.Write, error)) {
	auditOwedClearPlan = plan
}

// SetAuditCarrierLookup registers the ledger's read-only lookup of the open
// issues carrying an owed check, which PlanVerdictIngest asks in place of the
// filer: a re-ingest the filer would link to an open carrier is planned with
// that carrier's id, so a noop is planned as a noop. Where the filer would
// file, and unset, the plan reports the id the ledger would mint
// (dryrun.MintedID).
func SetAuditCarrierLookup(lookup func(context.Context, AuditOwed) (AuditCarriers, error)) {
	auditOwedCarriers = lookup
}

// What an undo keeps because another ingest's recorded verdict rests on it:
// not a failure to put the ledger back, and said in the refusal.
var (
	ErrAuditFlagNames   = errors.New("except an issue another run's flag names")
	ErrAuditFlagCleared = errors.New("except an issue whose flag another run cleared")
)

// auditKept reports whether an undo's answer only says what it kept.
func auditKept(err error) bool {
	return errors.Is(err, ErrAuditFlagNames) || errors.Is(err, ErrAuditFlagCleared)
}

// AuditFlagNames reports whether any intent record has a flag line naming
// issueID, for the ledger before it withdraws a record. A line shaped as a flag
// anywhere in a record counts, which only keeps a record. It takes no lock.
func AuditFlagNames(repoRoot, issueID string) (bool, error) {
	corpus, err := Load(repoRoot)
	if err != nil {
		return false, err
	}
	for _, it := range corpus.Intents {
		data, err := readRepoFile(filepath.Join(repoRoot, it.Path), it.Path)
		if err != nil {
			return false, err
		}
		for _, ln := range strings.Split(string(data), "\n") {
			if m := owedFlagRe.FindStringSubmatch(strings.TrimRight(ln, "\r")); m != nil && m[2] == issueID {
				return true, nil
			}
		}
	}
	return false, nil
}

// owedCriteria is every criterion of v judged NOT_MET or INCONCLUSIVE, in the
// verdict's order, and whether any is NOT_MET.
func owedCriteria(v verdict) ([]OwedCriterion, bool) {
	var out []OwedCriterion
	failed := false
	for _, c := range v.Criteria {
		switch c.Verdict {
		case "NOT_MET":
			failed = true
		case "INCONCLUSIVE":
		default:
			continue
		}
		out = append(out, OwedCriterion{ID: c.CriterionID, Verdict: c.Verdict})
	}
	return out, failed
}

// owedFlagRe reads a flag line back: the receipt, and the issue carrying it.
var owedFlagRe = regexp.MustCompile(`^Audit owed \(receipt (rcp-[0-9a-f]+)\): .*\. Carried by (iss-[0-9]+)\.$`)

// owedFlagLine renders the flag. Criterion ids are shape-validated and the
// verdicts are the closed enum, so nothing here is free text.
func owedFlagLine(o AuditOwed, issueID string) string {
	parts := make([]string, 0, len(o.Criteria))
	for _, c := range o.Criteria {
		parts = append(parts, c.ID+" "+c.Verdict)
	}
	carried := "No issue carries it: no ledger is linked to file one."
	if issueID != "" {
		carried = "Carried by " + issueID + "."
	}
	return fmt.Sprintf("Audit owed (receipt %s): %s. Remedy: %s. %s",
		o.ReceiptID, strings.Join(parts, " · "), o.Remedy(), carried)
}

// clearedLine is the dated Audit Notes line a passing re-audit leaves where the
// flag was.
func clearedLine(rcp, issueID string, now time.Time) string {
	return fmt.Sprintf("Audit owed flag cleared %s (receipt %s): a re-run of the audit judged no criterion NOT_MET or INCONCLUSIVE, and %s is resolved.",
		now.UTC().Format("2006-01-02"), rcp, issueID)
}

// flaggedIssue returns the issue the review block for rcp names on its flag
// line, if the block carries one.
func flaggedIssue(content, rcp string) (string, bool) {
	lines, b, ok := reviewBlockFor(content, rcp)
	if !ok {
		return "", false
	}
	for _, ln := range lines[b.start:b.end] {
		if m := owedFlagRe.FindStringSubmatch(strings.TrimRight(ln, "\r")); m != nil && m[1] == rcp {
			return m[2], true
		}
	}
	return "", false
}

// hasOwedFlag reports whether the review block for rcp carries a flag line,
// with or without an issue.
func hasOwedFlag(content, rcp string) bool {
	lines, b, ok := reviewBlockFor(content, rcp)
	if !ok {
		return false
	}
	prefix := "Audit owed (receipt " + rcp + "): "
	for _, ln := range lines[b.start:b.end] {
		if strings.HasPrefix(ln, prefix) {
			return true
		}
	}
	return false
}

// auditLedgerOutcome is what the ledger answered between the two holds of the
// intent store's lock, handed to the write, and how to put the ledger back if
// the write is refused.
type auditLedgerOutcome struct {
	issue   string
	linked  bool
	cleared string
	undo    func() error
	// redacted counts the spans replaced in an issue filed for the check.
	redacted int
}

// refuseAfterLedger puts back what the ledger moved for a verdict that is not
// being recorded and returns cause, followed by tail. Where the ledger cannot
// all be put back, the refusal says so instead, and drops the words that would
// say nothing was written.
func refuseAfterLedger(undo func() error, cause error, tail string) error {
	if undo != nil {
		if err := undo(); auditKept(err) {
			return fmt.Errorf("%w; the issue ledger was put back as it was, %w", cause, err)
		} else if err != nil {
			said := strings.NewReplacer(" (nothing written)", "", "; nothing written", "").Replace(cause.Error())
			return fmt.Errorf("intent: the verdict was not recorded, and the issue ledger moved for it could not all be put back: %w; "+
				"read the records under .abcd/work/issues before committing, then ingest the verdict again. The refusal: %s", err, said)
		}
	}
	return fmt.Errorf("%w%s", cause, tail)
}
