package changelog

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// issuesLedgerDir is the issue ledger's root, repo-relative — recordid's one
// spelling, named here so issuesResolvedDir derives from it. Two literals for
// one directory is how a gate ends up scanning a tree the writer no longer
// uses; this package cannot import core/capture (capture imports this one for
// the impact enum), and the stdlib-only recordid leaf is below both.
const issuesLedgerDir = recordid.IssuesRelDir

// FindingGuardStatus is the unfixed-findings guardrail's verdict on a cut.
//
//	FindingGuardPassed — every finding the cut answers for has been answered.
//	FindingGuardFailed — any of the three lists GuardFindings fills is
//	                     non-empty: Unfixed, a consequential finding outside
//	                     the standing backlog that is still open and unwaived;
//	                     Deleted, a blocking record in open/ at the anchor
//	                     that is gone from the ledger without a resolution;
//	                     Uncommitted, an open/ record whose working-tree
//	                     state differs from HEAD, at any severity. Reason
//	                     names every entry of every list.
//
// There is deliberately no "refused" state, unlike SurfaceGuard. That guardrail
// can be unable to compare at all — no tag, no baseline in the tag's tree — and
// must not report "nothing broke" when it means "I could not tell". This one has
// no such window: it runs only after the derivation has already proved the
// anchor, and both sides of its comparison are read from git, so a read that
// fails is a repository that could not be read (an error) rather than a verdict.
type FindingGuardStatus string

// The two verdicts. The string values are what a rendered preview prints and
// what a machine-readable front door emits, so renaming a constant is safe and
// changing a value is a contract change.
const (
	FindingGuardPassed FindingGuardStatus = "passed"
	FindingGuardFailed FindingGuardStatus = "failed"
)

// blockingSeverities are the grades that hold a release: a finding the author
// themselves called consequential.
//
// The set is written out rather than derived as "at or above major" from
// issueschema.Severities, and the difference matters. That list is an enum, not
// a declared ranking; reading an order into it would mean a severity added later
// silently joins or misses this gate depending on where someone happened to
// insert it. Membership is asserted against the enum by a test, so a value that
// stops existing is a compile-and-test failure rather than a rule that quietly
// matches nothing.
var blockingSeverities = map[string]bool{
	"major":    true,
	"critical": true,
}

// Finding is one ledger record a half of the gate reports.
type Finding struct {
	// ID is the record id (iss-N), taken from the filename for the reason
	// Record.ID is.
	ID string `json:"id"`
	// Path is the record's repo-relative path, so an operator can open it.
	Path string `json:"path"`
	// Severity is the grade as the record states it, "" when the record carries
	// none. An unreadable grade BLOCKS: see gradeBlocks.
	Severity string `json:"severity"`
	// Reason is the recorded deferral reason, carried on a waived finding only.
	// It is reported rather than swallowed: a deferral nobody can see in the
	// release report is the silence this whole gate exists to refuse.
	Reason string `json:"reason,omitempty"`
	// WaiverErr is why an attempted waiver was not honoured, empty when the
	// record attempted none or when the waiver stands. A rejected waiver leaves
	// the record BLOCKING and says why, in the same fail-safe direction
	// parseShippedIn takes: a field whose job is to let a release through must
	// never do it on a value nobody could read.
	WaiverErr string `json:"waiver_err,omitempty"`
	// note says how a record the anchor already knew comes to be this cut's:
	// "raised from <grade>" or "reopened". It is empty for one first recorded
	// since the anchor, and only the refusal's prose reads it.
	note string
}

// FindingGuard is the outcome of the unfixed-findings guardrail at a release cut.
//
// Like SurfaceGuard and Derivation, a failure is modelled as a VALUE rather than
// an error: "this cut is stepping over its own findings" is a legitimate result
// a read-only preview must render, and errors are reserved for "the repository
// could not be read at all".
type FindingGuard struct {
	// BaseTag is the anchor the cycle is measured from.
	BaseTag string `json:"base_tag"`
	// Status is the verdict.
	Status FindingGuardStatus `json:"status"`
	// Unfixed is every blocking finding, in path order.
	Unfixed []Finding `json:"unfixed,omitempty"`
	// Waived is every finding that would have blocked and carries a standing
	// waiver. It is populated on a PASS, deliberately: a conscious deferral is
	// only conscious if the release report says what was deferred and why.
	Waived []Finding `json:"waived,omitempty"`
	// Deleted is every blocking record that sat in open/ at the anchor and is in
	// no status directory at HEAD — a record the cut removed from the ledger
	// instead of answering. Its Path and Severity are read at the ANCHOR, the
	// last ref that still holds the file.
	Deleted []Finding `json:"deleted,omitempty"`
	// Uncommitted is every record file under open/ whose working-tree state
	// differs from HEAD — added, modified, deleted, staged or untracked —
	// repo-relative and sorted. Both halves above read the ledger at HEAD, so a
	// finding captured or regraded and not yet committed is invisible to them;
	// the gate refuses rather than judge a ledger the cut does not carve from
	// (iss-2610050927169919).
	Uncommitted []string `json:"uncommitted,omitempty"`
	// Reason names what to fix; empty on a clean pass.
	Reason string `json:"reason,omitempty"`
}

// GuardFindings runs the unfixed-findings guardrail over the repository at root
// and writes nothing.
//
// It asks one question: of the open findings outside the STANDING BACKLOG, is any
// of them consequential and unanswered? A release that steps over a defect of
// its own making spends the credibility the release exists to build, and "it was
// already there when I started" is not available as a defence for a finding the
// cycle itself recorded, raised or reopened.
//
// WHAT IS STANDING BACKLOG is the load-bearing decision, and it is read from the
// anchor tag's tree: a record that stood in open/ there under a grade that
// already held a cut, and is not critical now where it was only major there (see
// standing). Being somewhere in the ledger at the anchor is not enough
// (iss-2612251647043819): a minor finding raised to major since, or a closed one
// reopened, has never been put to a cut. Two other ways of dating a finding were
// considered and rejected:
//
//   - The record id. Ids minted since 2026-08 are timestamp-numeric, so an id
//     looks like a capture date. But the ledger's first ~380 records carry plain
//     ordinals with no timestamp in them at all, so the rule would need a
//     fallback and the fallback would be the real rule. Worse, a timestamp is
//     the moment an id was MINTED, which is neither the moment the finding
//     entered the record nor a fact git can check: it is a string in a file the
//     gate is judging, and a gate whose verdict is decided by an editable field
//     is a gate its subject can edit.
//   - A git-log walk of when the record file appeared. This repository allows
//     squash and rebase merges, both of which rewrite when a file "appeared", so
//     the same tree yields different answers depending on how a branch happened
//     to land — the caveat shipped.go's RecordSet doc comment already states.
//
// The anchor is asked by record ID, not by path. A record's path changes when it
// is resolved or re-slugged, so a path-keyed question would report a standing
// backlog issue that merely moved as newly captured. The id is what survives the
// move. The grade at the anchor is what the record said there, so an edit since
// that does not raise it changes nothing.
//
// resolved/ and wontfix/ both clear the gate, and wontfix does so without a
// special case: the guardrail looks only at open/, so a record that reached
// either terminal folder has been answered. That is the intended reading. A
// wontfix carries a recorded reason and is exactly the conscious, cited
// non-action the rule asks for — the opposite of ignoring a finding, not a
// loophole in the gate.
//
// A DELETION is not one of those routes, and the second half of this gate is
// what says so (iss-2609091143455568). Looking only at open/ at HEAD made the
// cheapest way past the gate the one that destroys the finding: every legitimate
// route leaves a trace the next reader can follow — a resolution, a wontfix, a
// deferral with its reason — and `git rm` leaves nothing at all. So the gate also
// asks the question its sibling asks (RS001, scripts/check-issue-resolution.sh,
// which refuses a trailer satisfied by a bare delete): a blocking record present
// in open/ at the anchor and absent from the WHOLE ledger at HEAD is a deletion
// rather than a disposition, and it refuses, naming the record and the deletion.
//
// Absence from the whole ledger, not from open/, is what makes the two halves
// agree: a record that merely moved — resolved, wontfixed, or re-slugged — is
// still somewhere under the status directories, and only a record that left the
// ledger entirely is unauditable afterwards.
//
// The residual, stated because it bounds what this gate proves: a record
// captured AFTER the anchor and deleted before HEAD appears in neither tree, so
// no set-difference between two trees can see it. The alternative is a git-log
// walk of the range, which this package already refuses for deciding what a
// cycle produced (see the second of the two ways of dating a finding rejected
// above) and for the same reason
// — squash and rebase merges rewrite when a file appeared and vanished, so a
// capture-and-delete inside one squashed branch leaves no add and no delete to
// find. The sibling gate covers part of that window and not all of it: RS001
// refuses a delete that a commit CLAIMS is a resolution, and a delete claiming
// nothing is outside its question too.
//
// The deletion half has a second limit. It judges a removed record only by what
// the anchor held in open/ under a grade that held, so a record closed there and
// reopened since, or open there under a lower grade and raised since, passes
// once it is deleted, although the anchor's tree still holds it.
//
// Both halves read the ledger at HEAD, so the third half refuses a working tree
// whose open/ records differ from it (iss-2610050927169919): a finding captured
// or regraded and left uncommitted would otherwise be invisible to the gate, and
// --allow-dirty past the ingest's dirty-tree gate would let the cut step over
// it. It reads the tree through launch.DirtyTreeFiles, as the derivation's
// uncommitted-records refusal does for the terminal folders.
func GuardFindings(root string, baseTag string) (FindingGuard, error) {
	g := FindingGuard{BaseTag: baseTag, Status: FindingGuardPassed}

	open, err := openRecordFieldsAt(context.Background(), root, "HEAD", nil)
	if err != nil {
		return FindingGuard{}, err
	}
	var holding []openRecord
	ids := map[string]bool{}
	for _, r := range open {
		if gradeBlocks(scalar(r.fields["severity"].Value)) {
			holding = append(holding, r)
			ids[r.id] = true
		}
	}
	// The anchor is read only for the records whose grade holds. An empty baseTag
	// is a first release's: there is no standing backlog.
	var atAnchor map[string]string
	var known map[string]struct{}
	if baseTag != "" && len(holding) > 0 {
		if atAnchor, err = openGradesAt(context.Background(), root, baseTag, ids); err != nil {
			return FindingGuard{}, err
		}
		if known, err = ledgerIDsAt(root, baseTag); err != nil {
			return FindingGuard{}, err
		}
	}
	var deleted []Finding
	if baseTag != "" {
		if deleted, err = deletedRecords(root, baseTag); err != nil {
			return FindingGuard{}, err
		}
	}
	g.Deleted = deleted
	uncommitted, err := uncommittedOpenRecords(root)
	if err != nil {
		return FindingGuard{}, err
	}
	g.Uncommitted = uncommitted

	for _, r := range holding {
		then, wasOpen := atAnchor[r.id]
		if wasOpen && standing(then, scalar(r.fields["severity"].Value)) {
			continue
		}
		finding, blocks := judgeFields(r.id, r.path, baseTag, r.fields)
		if wasOpen {
			finding.note = "raised from " + then
		} else if _, ok := known[r.id]; ok {
			finding.note = "reopened"
		}
		switch {
		case blocks:
			g.Unfixed = append(g.Unfixed, finding)
		case finding.Reason != "":
			g.Waived = append(g.Waived, finding)
		}
	}

	var reasons []string
	if s := g.UnfixedReason(); s != "" {
		reasons = append(reasons, s)
	}
	if s := g.DeletedReason(); s != "" {
		reasons = append(reasons, s)
	}
	if s := g.UncommittedReason(); s != "" {
		reasons = append(reasons, s)
	}
	if len(reasons) > 0 {
		g.Status = FindingGuardFailed
		// Both failures in one report, each stating its own remedy. A cut that
		// steps over a finding AND removes another is one report to read, and
		// naming only the first would send the operator round the loop twice.
		g.Reason = strings.Join(reasons, "\n")
	}
	return g, nil
}

// UnfixedReason and DeletedReason are the two halves of the verdict's prose, each
// recomposed from the findings it reports. Reason carries both, which is what an
// operator reads; a caller that raises ONE of them as its own refusal needs that
// half alone, and a refusal carrying the other half's remedy sends its reader to
// perform a step that does not apply. Both return "" when their half is clean.
func (g FindingGuard) UnfixedReason() string {
	if len(g.Unfixed) == 0 {
		return ""
	}
	return unfixedReason(g.BaseTag, g.Unfixed)
}

// UncommittedReason is the third half: the open records the working tree holds
// differently from HEAD.
func (g FindingGuard) UncommittedReason() string {
	if len(g.Uncommitted) == 0 {
		return ""
	}
	return uncommittedOpenReason(g.Uncommitted)
}

// DeletedReason is UnfixedReason's twin for the removed records.
func (g FindingGuard) DeletedReason() string {
	if len(g.Deleted) == 0 {
		return ""
	}
	return deletedReason(g.BaseTag, g.Deleted)
}

// uncommittedOpenRecords lists the record files under open/ whose working-tree
// state differs from HEAD, repo-relative and sorted.
//
// It is uncommittedRecords' twin on the open side, and reads the tree through
// the same reader, launch.DirtyTreeFiles, so the findings gate, the derivation
// and the ship's dirty-tree pre-flight can never disagree about what is
// uncommitted. Every grade is refused, not only the blocking ones, and so is a
// working-tree deletion: the gate cannot judge a grade it has not read from the
// cut's commit, and judging the working tree's copy instead would let an
// uncommitted edit — a waiver added, a grade lowered — decide a verdict the
// release itself does not carry.
func uncommittedOpenRecords(root string) ([]string, error) {
	dirty, err := launch.DirtyTreeFiles(root)
	if err != nil {
		return nil, err
	}
	openPrefix := path.Join(issuesLedgerDir, "open") + "/"
	var records []string
	for _, p := range dirty {
		// A prefix, not a parent: ls-tree -r counts a record at any depth.
		if strings.HasPrefix(p, openPrefix) && recordFileRe.MatchString(path.Base(p)) {
			records = append(records, p)
		}
	}
	return records, nil
}

// uncommittedOpenReason names every uncommitted open record and the way out. As
// with the derivation's uncommittedReason there is no --allow-dirty escape: the
// gate reads the ledger at HEAD whoever allows the dirt, so a waived refusal
// would leave the change out of its verdict exactly as silently as before.
func uncommittedOpenReason(paths []string) string {
	return fmt.Sprintf("%d issue record(s) in open/ differ from HEAD (%s) — the findings gate reads the ledger "+
		"at HEAD, so it cannot judge a finding captured, regraded or removed in the working tree; commit them "+
		"(or discard them) and run again (--allow-dirty does not waive this: the gate would still read HEAD)",
		len(paths), strings.Join(paths, ", "))
}

// deletedRecords returns every blocking record that was in open/ at the anchor
// and is in NO status directory at HEAD.
//
// The grade is read at the ANCHOR, which is the only ref that still holds the
// file — and it is the honest place to read it: the question is what the ledger
// said about this finding when the cycle began. An unreadable grade blocks, for
// gradeBlocks' reason; so does a grade nobody wrote. A record graded below the
// blocking line is not reported, matching the rest of the gate: the rule has
// never been "fix every finding", and a nitpick removed from the ledger is a
// tidy-up rather than a defect stepped over.
//
// A waiver is deliberately NOT consulted. A deferral is a promise carried on the
// record, and a deleted record carries nothing: there is no file left to re-ask
// at the next anchor, which is exactly what makes deletion the one route that
// cannot be audited.
//
// Membership is keyed on the id exactly as the other half keys it — the raw
// handle the filename carries, through recordID. A zero-padded twin would key
// beside its canonical spelling rather than on top of it, and here that direction
// is a false DELETION rather than a miss, so it is worth saying why it cannot
// arise: the allocator has never written a padded ledger filename (none exists in
// this repository's history), and a tree carrying both spellings at once is a
// duplicate id that record-lint's canonicalising issue_id_unique blocker refuses
// before any cut reads it.
func deletedRecords(root string, baseTag string) ([]Finding, error) {
	openAtBase, err := openRecordsAt(root, baseTag)
	if err != nil {
		return nil, err
	}
	atHead, err := ledgerIDsAt(root, "HEAD")
	if err != nil {
		return nil, err
	}

	paths := make([]string, 0, len(openAtBase))
	for p := range openAtBase {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var out []Finding
	for _, p := range paths {
		id := openAtBase[p]
		if _, survives := atHead[id]; survives {
			continue
		}
		severity, err := recordSeverityAt(root, baseTag, p)
		if err != nil {
			return nil, err
		}
		if !gradeBlocks(severity) {
			continue
		}
		out = append(out, Finding{ID: id, Path: p, Severity: severity})
	}
	return out, nil
}

// recordSeverityAt reads one record's grade at ref.
func recordSeverityAt(root, ref, relPath string) (string, error) {
	fields, err := recordFieldsAt(root, ref, relPath)
	if err != nil {
		return "", err
	}
	return scalar(fields["severity"].Value), nil
}

// recordFieldsAt reads one record's frontmatter at ref, parsed as
// openRecordFieldsAt parses the many it reads, so the grade a deletion is judged
// on and the grade an open record is judged on are read one way. The blob is
// read as stored (RunCappedAsStored), so no
// refs/replace entry stands another record in for the one ref holds, and a
// blob past maxRecordBytes is an error, never a truncated record.
func recordFieldsAt(root, ref, relPath string) (map[string]frontmatter.Field, error) {
	blob, err := gitutil.RunCappedAsStored(root, maxRecordBytes, "cat-file", "blob", ref+":"+relPath)
	if err != nil {
		return nil, fmt.Errorf("reading %s at %s: %w", relPath, ref, err)
	}
	return frontmatter.Fields(strings.Split(blob, "\n")), nil
}

// deletedReason names every removed record and the three routes that would have
// answered it instead. It says what the ledger can no longer say — the record's
// status — because folder membership IS the status signal, and a record in no
// folder has none.
func deletedReason(baseTag string, deleted []Finding) string {
	lines := make([]string, 0, len(deleted))
	for _, f := range deleted {
		lines = append(lines, fmt.Sprintf("  - %s [%s] %s", f.ID, gradeLabel(f.Severity), f.Path))
	}
	return fmt.Sprintf("this cut removes findings from the ledger instead of answering them — each sat in "+
		"open/ at %s and is now in no status directory at all:\n%s\nrestore the record and then resolve it, "+
		"record the decision not to fix it (`abcd capture wontfix`), or defer it OUT LOUD by adding "+
		"`%s: %s` and a `%s:` to it. Deleting a record is not a disposition: every other route leaves a "+
		"trace the next reader can follow, and this one leaves nothing to audit",
		baseTag, strings.Join(lines, "\n"), deferredAfterField, baseTag, deferralReasonField)
}

// judgeFields is the gate's grade and deferral rule over one open record's
// frontmatter. It returns the finding as it will be reported either way,
// because a waived finding is reported too.
func judgeFields(id, relPath, baseTag string, fields map[string]frontmatter.Field) (Finding, bool) {
	f := Finding{ID: id, Path: relPath, Severity: scalar(fields["severity"].Value)}
	if !gradeBlocks(f.Severity) {
		return f, false
	}
	reason, waiverErr, attempted := readWaiver(fields, baseTag)
	if !attempted {
		return f, true
	}
	if waiverErr != "" {
		f.WaiverErr = waiverErr
		return f, true
	}
	f.Reason = reason
	return f, false
}

// CutHold is what GuardFindings holds the next cut for, asked of one open
// record at a time: for a writer that must leave a finding that cut stops for.
type CutHold struct {
	baseTag string
	// atAnchor is the grade of each record the anchor held in open/.
	atAnchor map[string]string
}

// NewCutHold reads the anchor of the next cut at root, the newest release tag,
// and the records it held in open/. With no release tag there are none. A tag or
// a ledger that cannot be read is an error, never an answer.
// Its git reads end when ctx ends.
func NewCutHold(ctx context.Context, root string) (CutHold, error) {
	base, tagged, err := LatestReleaseTagContext(ctx, root)
	if err != nil || !tagged {
		return CutHold{}, err
	}
	atAnchor, err := openGradesAt(ctx, root, base.Tag(), nil)
	if err != nil {
		return CutHold{}, err
	}
	return CutHold{baseTag: base.Tag(), atAnchor: atAnchor}, nil
}

// Holds reports whether the gate would stop the next cut for the open record at
// relPath, judged on content as the cut will read it once committed. The
// standing backlog is not the cut's to answer: a gate that blocked on it would
// refuse every release until the whole ledger was drained, which is how a gate
// gets disabled rather than satisfied.
func (h CutHold) Holds(relPath, content string) bool {
	id := recordID(relPath)
	fields := frontmatter.Fields(strings.Split(content, "\n"))
	if then, ok := h.atAnchor[id]; ok && standing(then, scalar(fields["severity"].Value)) {
		return false
	}
	_, blocks := judgeFields(id, relPath, h.baseTag, fields)
	return blocks
}

// standing reports whether a record open at the anchor under the grade then,
// and graded now at HEAD, is standing backlog. It is when then already held a
// cut, except that a major which has become critical is judged again: the cut
// it was carried past was asked about a lesser finding.
func standing(then, now string) bool {
	return gradeBlocks(then) && !(then == "major" && now == "critical")
}

// openGradesAt reads the grade of each record in open/ at ref, for those whose
// id want names, or for all of them when want is nil.
func openGradesAt(ctx context.Context, root, ref string, want map[string]bool) (map[string]string, error) {
	records, err := openRecordFieldsAt(ctx, root, ref, want)
	if err != nil {
		return nil, err
	}
	grades := map[string]string{}
	for _, r := range records {
		grade := scalar(r.fields["severity"].Value)
		// Two files under one id: one that holds a cut answers for both.
		if prev, seen := grades[r.id]; !seen || !gradeBlocks(prev) || (prev == "major" && gradeBlocks(grade)) {
			grades[r.id] = grade
		}
	}
	return grades, nil
}

// openRecord is one record file under open/ in a tree.
type openRecord struct {
	id, path string
	fields   map[string]frontmatter.Field
}

// maxOpenBytes bounds the one batch read of a tree's open records.
const maxOpenBytes = 256 << 20

// openRecordFieldsAt reads the frontmatter of the records in open/ at ref whose
// id want names, or of all of them when want is nil, in path order. It costs one
// listing and one batch read whatever their number, both as stored, so no
// refs/replace entry stands another record in. A record past maxRecordBytes, one
// whose content this clone does not hold, and an entry that is no blob are each
// an error, never a partial read.
func openRecordFieldsAt(ctx context.Context, root, ref string, want map[string]bool) ([]openRecord, error) {
	out, err := gitutil.RunCappedBytesAsStoredContext(ctx, root, "", maxLedgerListing,
		"ls-tree", "-r", "-z", "-l", ref, "--", path.Join(issuesLedgerDir, "open"))
	if err != nil {
		return nil, fmt.Errorf("listing records at %s: %w", ref, err)
	}
	var (
		records []openRecord
		blobs   []string
		total   int
	)
	// Each entry is "<mode> <type> <object> <size>\t<path>".
	for _, entry := range strings.Split(string(out), "\x00") {
		meta, p, listed := strings.Cut(entry, "\t")
		if !listed || !recordFileRe.MatchString(path.Base(p)) {
			continue
		}
		id := recordID(p)
		if want != nil && !want[id] {
			continue
		}
		words := strings.Fields(meta)
		if len(words) != 4 || words[1] != "blob" {
			return nil, fmt.Errorf("reading %s at %s: not a file", p, ref)
		}
		// git gives no size for an object it cannot read, and abcd's reads
		// fetch none.
		size, err := strconv.Atoi(words[3])
		if err != nil || size < 0 {
			return nil, fmt.Errorf("reading %s at %s: this clone does not hold the content of that file (object %s), "+
				"as a partial clone may not; `git cat-file -p %s` fetches that one, and `git fetch --refetch --no-filter` "+
				"every one the clone left out", p, ref, words[2], words[2])
		}
		if size > maxRecordBytes {
			// Every other reader takes the records open at HEAD, or those among
			// them, so closing this one takes it out of the read. NewCutHold
			// takes all the tag's tree holds, which the checkout cannot change.
			clears := "the cut reads only open records, so resolving or closing this one clears the refusal"
			if want == nil && ref != "HEAD" {
				clears = "every open record is read here as the release tag holds it, so nothing changed in the " +
					"checkout clears this: it lasts until a newer release tag, cut after this record was resolved, " +
					"closed or brought under the cap"
			}
			return nil, fmt.Errorf("reading %s at %s: the record is past the %d-byte cap; %s", p, ref, maxRecordBytes, clears)
		}
		// The answer's header line and newline are within 32 bytes of the name.
		total += size + len(words[2]) + 32
		if total > maxOpenBytes {
			return nil, fmt.Errorf("reading the open records at %s: past the %d-byte cap", ref, maxOpenBytes)
		}
		records = append(records, openRecord{id: id, path: p})
		blobs = append(blobs, words[2])
	}
	objects, err := gitutil.CatFileBatchContext(ctx, root, blobs, total)
	if err != nil {
		return nil, fmt.Errorf("reading the open records at %s: %w", ref, err)
	}
	for i, o := range objects {
		if o.Missing || o.Type != "blob" {
			return nil, fmt.Errorf("reading %s at %s: the repository holds no such file", records[i].path, ref)
		}
		records[i].fields = frontmatter.Fields(strings.Split(o.Content, "\n"))
	}
	sort.Slice(records, func(i, j int) bool { return records[i].path < records[j].path })
	return records, nil
}

// BlockingSeverity reports whether a named grade is one that holds a release
// (major or critical), for a writer that says so as it writes the record.
func BlockingSeverity(severity string) bool { return blockingSeverities[severity] }

// gradeBlocks reports whether a grade holds the release.
//
// An UNREADABLE grade blocks. A record whose severity is absent, misspelled or
// out of the enum has not been judged, and "not judged" must not read as "not
// serious": the whole failure mode this gate exists to close is a finding
// slipping past because nobody looked at it. The direction is safe in practice
// as well as in principle — a record that stood open at the anchor with such a
// grade is standing backlog by the same rule, so a legacy record with a
// malformed grade cannot suddenly block a release, and a new one with a
// malformed grade is a defect record-lint would refuse anyway.
func gradeBlocks(severity string) bool {
	if severity == "" {
		return true
	}
	if !knownSeverity(severity) {
		return true
	}
	return blockingSeverities[severity]
}

// knownSeverity reports whether a grade is in the ledger's enum, read from the
// one copy of that list rather than from a second one here.
func knownSeverity(severity string) bool {
	for _, known := range issueschema.Severities {
		if severity == known {
			return true
		}
	}
	return false
}

// The waiver's two frontmatter fields.
//
// deferredAfterField carries the ANCHOR TAG this cut is measured from — the last
// release, not the version being derived. Anchoring on the anchor is what makes
// a waiver single-use: it names an immutable tag that already exists (so it can
// be checked by string equality against the cut's own base, with no second
// notion of what a release is), and the moment the next release lands, the
// anchor moves and every waiver written against the old one lapses. A finding
// deferred out of one release is therefore re-asked at the next, which is the
// behaviour "consciously defer" has to have if it is not to mean "forget".
//
// Anchoring on the DERIVED version was the alternative and is worse twice over:
// the version does not exist yet when the waiver is written, and it moves when
// an unrelated record changes the bump, so every waiver in the tree would go
// stale on a change that had nothing to do with any of them.
const (
	deferredAfterField  = "deferred_after"
	deferralReasonField = "deferral_reason"
)

// readWaiver reads the deferral pair and decides whether it stands.
//
// attempted reports that the record said something about a deferral — either
// field present — which is what separates "no waiver" from "a waiver that does
// not hold". The distinction is the whole reason this returns three values: a
// half-written waiver must be reported to its author, not silently treated as
// no waiver at all and mixed in with the records nobody has looked at.
//
// Every rejection leaves the record BLOCKING and says why, exactly as
// parseShippedIn does. These fields' job is to let a release past a finding, so
// any doubt resolves toward holding the release rather than toward a defect
// shipping under a waiver nobody could read.
func readWaiver(fields map[string]frontmatter.Field, baseTag string) (reason, waiverErr string, attempted bool) {
	after := scalar(fields[deferredAfterField].Value)
	reason = scalar(fields[deferralReasonField].Value)
	if after == "" && reason == "" {
		return "", "", false
	}
	switch {
	case baseTag == "":
		return "", "a first release takes no deferral: there is no tag to defer past", true
	case after == "":
		return "", fmt.Sprintf("%s is set but %s is not, so the deferral names no release cycle "+
			"(set %s: %s)", deferralReasonField, deferredAfterField, deferredAfterField, baseTag), true
	case after != baseTag:
		return "", fmt.Sprintf("%s %q is not this cut's anchor %s — a deferral is granted for one cycle "+
			"and lapses when the next release re-anchors, so it must be renewed or the finding fixed",
			deferredAfterField, after, baseTag), true
	case reason == "":
		return "", fmt.Sprintf("%s is set but %s is empty — a deferral with no stated reason records "+
			"nothing, which is the silence this gate refuses", deferredAfterField, deferralReasonField), true
	}
	return reason, "", true
}

// unfixedReason names every blocking record and all three ways out — fix and
// resolve it, record the decision not to fix it, or defer it out loud — because
// "findings are unfixed" on its own sends an operator hunting through a
// 400-record ledger for them. Each finding gets its own line so a long list
// stays readable in a terminal.
func unfixedReason(baseTag string, unfixed []Finding) string {
	lines := make([]string, 0, len(unfixed))
	for _, f := range unfixed {
		line := fmt.Sprintf("  - %s [%s] %s", f.ID, gradeLabel(f.Severity), f.Path)
		if f.note != "" {
			line += fmt.Sprintf(" (%s since %s)", f.note, baseTag)
		}
		if f.WaiverErr != "" {
			line += "\n      ! " + f.WaiverErr
		}
		lines = append(lines, line)
	}
	// A deferral names the tag it is deferred past, so before the first
	// release there is none to offer.
	if baseTag == "" {
		return fmt.Sprintf("findings are still open and this is the first release:\n%s\n"+
			"fix each and resolve its record in this cut, or record the decision not to fix it (`abcd capture wontfix`); "+
			"a first release takes no deferral",
			strings.Join(lines, "\n"))
	}
	return fmt.Sprintf("open findings outside the standing backlog are unanswered — each was recorded, "+
		"raised to a grade that holds a cut, or reopened since %s:\n%s\nfix it and resolve the record in this cut, "+
		"record the decision not to fix it (`abcd capture wontfix`), or defer it OUT LOUD by adding `%s: %s` and "+
		"a `%s:` to the record. A grade lowered only to get under the cut answers nothing: the fault is as it was. "+
		"Pre-existing is not a defence here: where a line stops at its path, the record is new to the ledger since "+
		"%s; otherwise the words after the path say it was raised or reopened",
		baseTag, strings.Join(lines, "\n"), deferredAfterField, baseTag, deferralReasonField, baseTag)
}

// gradeLabel renders a grade for the refusal, naming the absent case rather than
// printing an empty bracket an operator would read as a rendering bug.
func gradeLabel(severity string) string {
	if severity == "" {
		return "no severity"
	}
	if !knownSeverity(severity) {
		return "unknown severity " + severity
	}
	return severity
}

// ledgerIDsAt returns every issue-record id present anywhere in the ledger at
// ref — all three status directories, because the question is whether the
// finding EXISTED, not where it sat.
func ledgerIDsAt(root string, ref string) (map[string]struct{}, error) {
	ids := map[string]struct{}{}
	paths, err := recordPathsIn(root, ref, statusPathspecs()...)
	if err != nil {
		return nil, err
	}
	for p := range paths {
		ids[recordID(p)] = struct{}{}
	}
	return ids, nil
}

// openRecordsAt returns the still-open records at ref, keyed by path so two
// records that somehow share an id cannot hide one another.
func openRecordsAt(root string, ref string) (map[string]string, error) {
	paths, err := recordPathsIn(root, ref, path.Join(issuesLedgerDir, "open"))
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(paths))
	for p := range paths {
		out[p] = recordID(p)
	}
	return out, nil
}

// statusPathspecs is the ledger's three status directories, built from
// issueschema.StatusDirs so a directory the ledger gains is scanned by this gate
// the day its constant is declared. The ledger tree also holds SIBLING families
// (readings, dispositions, admissions, surprises) that are not issue records;
// scoping to the status directories keeps them out, and the record-filename
// match is the second filter behind it.
func statusPathspecs() []string {
	out := make([]string, 0, len(issueschema.StatusDirs))
	for _, dir := range issueschema.StatusDirs {
		out = append(out, path.Join(issuesLedgerDir, dir))
	}
	return out
}

// recordPathsIn lists the record files under pathspecs at ref. It is
// recordPathsAt's shape with the pathspecs supplied by the caller, because this
// gate scans the whole ledger while the release cut scans the terminal folders.
//
// -z makes git emit raw NUL-separated paths, so a path containing a quote, a
// backslash or a newline cannot be mangled by git's default path quoting.
// The tree is read as stored (RunCappedBytesAsStoredContext), so no
// refs/replace entry or commit-graph stands another tree in for the one ref
// holds.
func recordPathsIn(root string, ref string, pathspecs ...string) (map[string]struct{}, error) {
	args := append([]string{"ls-tree", "-r", "-z", "--name-only", ref, "--"}, pathspecs...)
	out, err := gitutil.RunCappedBytesAsStoredContext(context.Background(), root, "", maxLedgerListing, args...)
	if err != nil {
		return nil, fmt.Errorf("listing records at %s: %w", ref, err)
	}
	paths := map[string]struct{}{}
	for _, p := range strings.Split(string(out), "\x00") {
		if p == "" {
			continue
		}
		if !recordFileRe.MatchString(path.Base(p)) {
			continue
		}
		paths[p] = struct{}{}
	}
	return paths, nil
}

// scalar reads a frontmatter string value the way this record family writes one.
//
// The ledger quotes its string scalars (`severity: "major"`), so a value read
// raw arrives with its quotes attached. Stripping them here rather than
// demanding an unquoted value is deliberate: the waiver fields are hand-written
// beside quoted neighbours, and a gate that refused `deferred_after: "v0.7.1"`
// for its quotes would be a trap laid for the exact operator trying to comply
// with it. frontmatter.Fields has already stripped any trailing comment and
// trimmed the value; Unquote resolves the backslash escapes a double-quoted
// scalar may carry.
func scalar(v string) string {
	trimmed := strings.TrimSpace(v)
	if len(trimmed) >= 2 {
		if q := trimmed[0]; (q == '"' || q == '\'') && trimmed[len(trimmed)-1] == q {
			return strings.TrimSpace(frontmatter.Unquote(trimmed[1 : len(trimmed)-1]))
		}
	}
	return trimmed
}
