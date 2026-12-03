package capture

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The drift kinds IssueDrift reports. Each names one way the promote join
// (itd-4 AC3) can stop reading the same from both ends.
const (
	// DriftOneSided: an intent names a ledger record in related_issues that does
	// not name the intent back in related_intents — or a reading item names an
	// intent that does not name it back. An ISSUE naming an intent that does not
	// name it back is not drift: an issue may be captured already related to an
	// intent it was never promoted into, and the reading item carries no such
	// loose relation, which is why the two ends are judged differently.
	DriftOneSided = "one_sided"
	// DriftDangling: either end names a record this tree does not hold.
	DriftDangling = "dangling"
	// DriftShippedUnresolved: a shipped intent names an issue that is not in
	// resolved/ — the intent delivered, and the observation it graduated from
	// still reads as unaddressed (or as declined, in wontfix/).
	DriftShippedUnresolved = "shipped_unresolved"
	// DriftRetiredField: a record still carries a retired back-link key, which no
	// reader reads; `abcd capture migrate --apply` rewrites it.
	DriftRetiredField = "retired_field"
)

// IssueDriftRequest is the input to IssueDrift. Now stamps the receipt; the
// zero value means the current time.
type IssueDriftRequest struct {
	RepoRoot   string
	IssuesRoot string
	Now        time.Time
}

// DriftFinding is one broken join. Record is the record carrying the edge the
// finding is about, Other the record that edge names; Path is Record's path,
// repo-relative.
type DriftFinding struct {
	Kind    string `json:"kind"`
	Record  string `json:"record"`
	Other   string `json:"other"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

// IssueDriftResult is the outcome of one drift walk.
type IssueDriftResult struct {
	Scanned  int            `json:"scanned"`
	Findings []DriftFinding `json:"findings"`
	// ReceiptPath is the repo-relative report this run left in the local tier.
	ReceiptPath string `json:"receipt_path"`
}

// driftReceiptRelDir is where each run's report lands: the gitignored local
// tier's logs, one directory per run (the spc-23 receipt shape).
var driftReceiptRelDir = filepath.Join(".abcd", ".work.local", "logs", "audit")

// IssueDrift walks the intent store and the issue ledger (readings included)
// and reports every place the promote join does not read the same from both
// ends: the bidirectional cross-reference check itd-4 AC3 names, in the shape
// the predecessor store's spc-23 gave it. It writes nothing to either store; it
// leaves one report under .abcd/.work.local/logs/audit/issue-drift-<ts>/, and
// the front door decides what the findings mean for its exit code.
func IssueDrift(req IssueDriftRequest) (IssueDriftResult, error) {
	repoRoot, issuesRoot, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return IssueDriftResult{}, err
	}
	records, err := migrateScan(repoRoot, issuesRoot)
	if err != nil {
		return IssueDriftResult{}, err
	}
	ledgerByID, intentByID := driftIndex(records)
	findings := []DriftFinding{}
	add := func(kind string, r *migrateRecord, other, msg string) {
		findings = append(findings, DriftFinding{Kind: kind, Record: r.id, Other: other, Path: r.rel, Message: msg})
	}
	for _, r := range records {
		if r.retired != "" {
			add(DriftRetiredField, r, r.retiredValue, fmt.Sprintf(
				"%s carries the retired `%s: %s`, which no reader reads (renamed to `%s`); %s",
				r.id, r.retired, r.retiredValue, r.key, issueschema.MigrateHint))
		}
	}
	for _, it := range records {
		if !it.intentHalf {
			continue
		}
		bucket := filepath.Base(filepath.Dir(it.abs))
		for _, src := range it.list {
			rec, ok := ledgerByID[src]
			if !ok {
				add(DriftDangling, it, src, fmt.Sprintf(
					"%s names %s in `related_issues`, and no ledger record carries that id", it.id, src))
				continue
			}
			if !containsString(rec.list, it.id) {
				add(DriftOneSided, it, src, fmt.Sprintf(
					"%s names %s in `related_issues`, but %s does not name %s in `related_intents`; the join reads from one end only (`abcd capture promote %s --intent %s` writes the missing half)",
					it.id, src, src, it.id, src, it.id))
			}
			if bucket == intent.BucketShipped {
				if status, unresolved := unresolvedLink(src, rec); unresolved {
					add(DriftShippedUnresolved, it, src, fmt.Sprintf(
						"%s is shipped, but %s, which it names in `related_issues`, is in %s/ rather than resolved/",
						it.id, src, status))
				}
			}
		}
	}
	for _, rec := range records {
		if rec.intentHalf {
			continue
		}
		for _, itd := range rec.list {
			it, ok := intentByID[itd]
			if !ok {
				add(DriftDangling, rec, itd, fmt.Sprintf(
					"%s names %s in `related_intents`, and no intent bucket holds it", rec.id, itd))
				continue
			}
			if strings.HasPrefix(rec.id, issueschema.ReadingItemFamily+"-") && !containsString(it.list, rec.id) {
				add(DriftOneSided, rec, itd, fmt.Sprintf(
					"%s names %s in `related_intents`, but %s does not name %s in `related_issues`; a reading item's forward stamp is written only by promote, so the join reads from one end only",
					rec.id, itd, itd, rec.id))
			}
		}
	}
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Path != findings[j].Path {
			return findings[i].Path < findings[j].Path
		}
		return findings[i].Kind+findings[i].Other < findings[j].Kind+findings[j].Other
	})

	res := IssueDriftResult{Scanned: len(records), Findings: findings}
	now := req.Now
	if now.IsZero() {
		now = time.Now()
	}
	rel, err := writeDriftReceipt(repoRoot, now, &res)
	if err != nil {
		return IssueDriftResult{}, err
	}
	res.ReceiptPath = rel
	return res, nil
}

// driftIndex keys a scan's records by id, the ledger's and the intent store's
// apart.
func driftIndex(records []*migrateRecord) (ledger, intents map[string]*migrateRecord) {
	ledger, intents = map[string]*migrateRecord{}, map[string]*migrateRecord{}
	for _, r := range records {
		if r.intentHalf {
			intents[r.id] = r
		} else {
			ledger[r.id] = r
		}
	}
	return ledger, intents
}

// unresolvedLink is the one reading of DriftShippedUnresolved's join: src, a
// record a shipping or shipped intent names in related_issues, is an issue that
// is not in resolved/. It returns the folder the issue sits in.
func unresolvedLink(src string, rec *migrateRecord) (status string, unresolved bool) {
	if !strings.HasPrefix(src, "iss-") {
		return "", false
	}
	status = filepath.Base(filepath.Dir(rec.abs))
	return status, status != string(StateResolved)
}

// UnresolvedLink is one issue an intent names in related_issues that is not in
// resolved/: what issue-drift would report as DriftShippedUnresolved once the
// intent reached shipped/.
type UnresolvedLink struct {
	Intent string `json:"intent"`
	Issue  string `json:"issue"`
	// Status is the ledger folder the issue sits in.
	Status string `json:"status"`
}

// String states the link and the ways out of it.
func (l UnresolvedLink) String() string {
	move := fmt.Sprintf("move the link: take %s out of %s's `related_issues` and name it on the intent that will deliver it",
		l.Issue, l.Intent)
	ways := move
	// `capture resolve` moves an open issue only, so it is no way out of a
	// declined one.
	if l.Status == string(StateOpen) {
		ways = fmt.Sprintf("resolve it if %s delivers it (`abcd capture resolve %s <note> --impact <impact> --dry-run`, then the same call without it), or %s", l.Intent, l.Issue, move)
	}
	return fmt.Sprintf("%s names %s in `related_issues`, and %s is in %s/ rather than resolved/: %s", l.Intent, l.Issue, l.Issue, l.Status, ways)
}

// UnresolvedLinks asks of the intents about to ship what issue-drift would say
// once they had: the issue each names that is not in resolved/, in the order
// the walk reads them. A close asks before anything moves, so the finding
// arrives while it is still a refusal of the close and not a gate's verdict on a
// commit. A record the store does not hold is the walk's dangling finding, and
// not this question's. It reads both stores and writes nothing, no receipt
// included.
func UnresolvedLinks(repoRoot string, intents []string) ([]UnresolvedLink, error) {
	if len(intents) == 0 {
		return nil, nil
	}
	root, issuesRoot, err := resolveRoots(repoRoot, "")
	if err != nil {
		return nil, err
	}
	records, err := migrateScan(root, issuesRoot)
	if err != nil {
		return nil, err
	}
	ledgerByID, intentByID := driftIndex(records)
	var out []UnresolvedLink
	for _, id := range intents {
		it, ok := intentByID[id]
		if !ok {
			continue
		}
		for _, src := range it.list {
			rec, ok := ledgerByID[src]
			if !ok {
				continue
			}
			if status, unresolved := unresolvedLink(src, rec); unresolved {
				out = append(out, UnresolvedLink{Intent: id, Issue: src, Status: status})
			}
		}
	}
	return out, nil
}

// writeDriftReceipt allocates this run's receipt directory and writes the
// report into it, returning its repo-relative path.
func writeDriftReceipt(repoRoot string, now time.Time, res *IssueDriftResult) (string, error) {
	// The local tier's run-log create path: every level from the checkout root
	// down is proved real before the receipt directory is created under it, so a
	// tier the checkout carries as a committed symlink is refused rather than
	// followed out of the checkout.
	dir, err := fsutil.CreateRunDir(repoRoot, filepath.ToSlash(driftReceiptRelDir),
		"issue-drift-"+now.UTC().Format("20060102T150405Z"), 0o755)
	if err != nil {
		return "", fmt.Errorf("issue drift: %w", err)
	}
	res.ReceiptPath = fsutil.RepoRel(repoRoot, filepath.Join(dir, "report.json"))
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return "", err
	}
	// Opened by a walk down from the checkout's root that follows no link at any
	// level, so a level swapped for a link after CreateRunDir's proof cannot carry
	// the write out of the checkout.
	root, err := fsutil.OpenRealDirIn(repoRoot, filepath.ToSlash(driftReceiptRelDir)+"/"+filepath.Base(dir))
	if err != nil {
		return "", fmt.Errorf("issue drift: %w", err)
	}
	defer root.Close()
	if err := fsutil.WriteFileAtomicInRoot(root, "report.json", append(data, '\n'), 0o644); err != nil {
		return "", fmt.Errorf("issue drift: %w", err)
	}
	return res.ReceiptPath, nil
}
