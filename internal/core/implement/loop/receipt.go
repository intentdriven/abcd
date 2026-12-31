package loop

// receipt.go is the lane's receipt (spec piece 7; criterion 4). The implement
// stage hands the lane to a fresh implementer and awaits the receipt the brief
// told it to write; the verifier reads that receipt and refuses it, naming
// everything missing, unless every commit it names is on the lane's branch past
// its base, the definition of done's output exists with a zero exit, and the
// report exists. The lane advances only on a receipt that verifies.
//
// The receipt is the implementer's word, so it is read as untrusted input: the
// guarded reader inside the checkout's os.Root (no symlinked leaf, no
// non-regular file, a size cap), a strict decode (an unknown field, a second
// document or trailing bytes refuse it), and every path it names held to the
// lane's own directory. A strict-JSON package shared across the stores is
// owed; this decode is the same discipline inline.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// ReceiptSchemaVersion is the receipt's shape.
const ReceiptSchemaVersion = 1

// RoleImplementer is the agent the implement stage hands a lane to.
const RoleImplementer = "implementer"

// maxReceiptBytes caps a receipt read; maxReceiptCommits caps the commits one
// names.
const (
	maxReceiptBytes   = 64 * 1024
	maxReceiptCommits = 200
)

// LaneReceipt is the file an implementer writes when its lane is built.
type LaneReceipt struct {
	SchemaVersion int    `json:"schema_version"`
	RunID         string `json:"run_id"`
	Lane          string `json:"lane"`
	Branch        string `json:"branch"`
	// Commits are the full object names of the commits the implementer made on
	// the lane's branch.
	Commits []string `json:"commits"`
	// DefinitionOfDone is the repository's definition of done as the
	// implementer ran it.
	DefinitionOfDone *DoDRun `json:"definition_of_done"`
	// Report is the implementer's report, a path inside the lane's directory.
	Report string `json:"report"`
	// Model is the model the implementer's harness reported, as reported: the
	// binary cannot verify it.
	Model string `json:"model,omitempty"`
	// Resolves are the captures the lane fixed, each with the commit of the
	// lane that fixed it and the judgements a resolution records; the landing
	// resolves each with `capture resolve` (spec piece 9).
	Resolves []Resolution `json:"resolves,omitempty"`
	// HandBack stops the lane: the implementer found a decision inside the
	// work and hands it back rather than deciding it (itd-82 scope 5, the
	// `handback:` of decision 10 on the parent). The loop reads it before the
	// validators, discards the lane's work and ends the lane with it. A run
	// with members takes none: it hands back each issue in HandBacks.
	HandBack *LaneHandBack `json:"handback,omitempty"`
	// HandBacks are the issues of a run with members the implementer hands
	// back alone, each with its kind, reason and home as a lane's hand-back
	// carries them (itd-2611201450052326, spc-2611201455051897 step 2): the
	// loop hands that issue back to a person and lands the others. Every
	// receipt of a run with members names each issue the run still holds once,
	// in Resolves or here; a run without members takes none.
	HandBacks []IssueHandBack `json:"handbacks,omitempty"`
}

// IssueHandBack is one issue of a run with members handed back alone in a
// receipt's `handbacks`: the issue, then the kind, reason and home a lane's
// own hand-back carries (LaneHandBack), each checked as handBackGaps checks
// that one.
type IssueHandBack struct {
	Issue  string `json:"issue"`
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
	Home   string `json:"home,omitempty"`
}

// laneHandBack is hb as a lane's own hand-back.
func (hb IssueHandBack) laneHandBack() LaneHandBack {
	return LaneHandBack{Kind: hb.Kind, Reason: hb.Reason, Home: hb.Home}
}

// taken is hb as the run records it, at now: its reason and home sanitized
// as a lane's hand-back's are (takeHandBack).
func (hb IssueHandBack) taken(now time.Time) HandBack {
	return HandBack{At: now, Kind: hb.Kind, Reason: termsafe.Sanitize(strings.TrimSpace(hb.Reason)),
		Home: termsafe.Sanitize(strings.TrimSpace(hb.Home))}
}

// issueHandedBack is one issue a verified receipt of a run with members handed
// back alone, as the verifier hands it to the step that records it
// (Context.handedBack): the issue and its hand-back.
type issueHandedBack struct {
	issue string
	hb    HandBack
}

// LaneHandBack is a lane's own hand-back: the kind of decision it found, the
// reason in a sentence, and, for the kinds routed to a home, where the
// decision belongs.
type LaneHandBack struct {
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
	Home   string `json:"home,omitempty"`
}

// The kinds a lane hands an issue back as (itd-82: a reviewer's design
// finding, a second package, a user-visible change the remedy did not name,
// and a rule about trust or safety).
const (
	HandBackUserVisible   = "user-visible"
	HandBackTrustRule     = "trust-rule"
	HandBackDesignFinding = "design-finding"
	HandBackSecondPackage = "second-package"
)

// laneHandBackKinds are the kinds, what each means, and whether it names a
// home, in the order the brief lists them.
var laneHandBackKinds = []struct {
	kind, means string
	home        bool
}{
	{HandBackUserVisible, "the fix changes what a user sees, which the remedy did not name; the issue is handed back to a person, with your reason written onto the open issue as its handed_back: field, and no intent or issue is minted", false},
	{HandBackTrustRule, "the fix turns on a rule about trust or safety; the issue is flagged as needing a decision record, with your reason as the question, which is also written onto the open issue as its decision_needed: field", false},
	{HandBackDesignFinding, "a reviewer's finding, or your own, is a design decision; the issue is flagged with the home you name", true},
	{HandBackSecondPackage, "the fix reaches a second package the remedy did not name; the issue is flagged with the home you name", true},
}

// intentHandBackKinds are the kinds an intent's lane is offered, each a kind of
// laneHandBackKinds said for a spec step, in the order the brief lists them.
// The other two are about an issue's remedy: a change a user sees, or a second
// package, is what an intent's step may ask for, and no reason to hand it back.
var intentHandBackKinds = []struct{ kind, means string }{
	{HandBackDesignFinding, "the record contradicts itself, the code, a decision in force or a rule the conventions state; `home` names the record that has to change"},
	{HandBackTrustRule, "the step as written breaks a rule about trust or safety that the conventions or a decision state"},
}

// homeKinds are the kinds that name a home.
func homeKinds() []string {
	var out []string
	for _, k := range laneHandBackKinds {
		if k.home {
			out = append(out, "`"+k.kind+"`")
		}
	}
	return out
}

// intentHomeKinds are the kinds an intent's lane is offered that name a home.
func intentHomeKinds() []string {
	home := homeKinds()
	var out []string
	for _, k := range intentHandBackKinds {
		if q := "`" + k.kind + "`"; slices.Contains(home, q) {
			out = append(out, q)
		}
	}
	return out
}

// handBackGaps names what a lane's hand-back is missing: a kind the loop
// routes, a reason, a home where the kind needs one, each within its cap, and a
// home the kind does not need within the same cap. The
// values are the implementer's, so a refused one is described, never quoted.
func handBackGaps(hb LaneHandBack, resolves int) []string {
	var gaps []string
	i := slices.IndexFunc(laneHandBackKinds, func(k struct {
		kind, means string
		home        bool
	}) bool {
		return k.kind == hb.Kind
	})
	if i < 0 {
		var kinds []string
		for _, k := range laneHandBackKinds {
			kinds = append(kinds, k.kind)
		}
		gaps = append(gaps, "handback.kind, one of "+strings.Join(kinds, ", ")+" (it names "+termsafe.DescribeRefused(hb.Kind)+")")
	}
	if strings.TrimSpace(hb.Reason) == "" || len(hb.Reason) > maxResolutionText {
		gaps = append(gaps, fmt.Sprintf("handback.reason, present and within %d bytes", maxResolutionText))
	}
	switch {
	case i >= 0 && laneHandBackKinds[i].home && (strings.TrimSpace(hb.Home) == "" || len(hb.Home) > maxResolutionText):
		gaps = append(gaps, fmt.Sprintf("handback.home for kind %s, present and within %d bytes", hb.Kind, maxResolutionText))
	case len(hb.Home) > maxResolutionText:
		gaps = append(gaps, fmt.Sprintf("handback.home, within %d bytes where it is given", maxResolutionText))
	}
	if resolves > 0 {
		gaps = append(gaps, "no resolves beside a handback (a lane handed back fixes nothing)")
	}
	return gaps
}

// Resolution is one capture a lane fixed: the issue, the lane's commit that
// fixed it, and what `abcd capture resolve` records — the note, the product
// impact and the grounds. The loop checks the shape and that the commit is one
// the receipt names; the capture store judges the rest when the landing
// resolves it.
type Resolution struct {
	Issue   string `json:"issue"`
	Commit  string `json:"commit"`
	Note    string `json:"note"`
	Impact  string `json:"impact"`
	Grounds string `json:"grounds"`
}

// maxResolves caps the captures one receipt declares fixed, and
// maxResolutionText each text a declaration carries.
const (
	maxResolves       = 50
	maxResolutionText = 4096
)

// issueIDRe is the shape of an issue id the loop reads: the key a run is built
// from, a drain lane's issue, a state file's key, and an id a receipt may
// declare fixed. No leading zero: a padded spelling names the same record as
// the canonical one (recordid.SameID) but not the same string, so admitted it
// would become a run's identity and slip every dedupe that compares by `==`.
var issueIDRe = regexp.MustCompile(`^iss-[1-9][0-9]{0,19}$`)

// resolutionGaps names what is wrong with the captures a receipt declares
// fixed: a malformed id, an issue named twice, a commit the receipt does not
// name, an impact outside the changelog's enum, or a note or grounds missing
// or over its cap. The values are the implementer's, a host payload, so a
// refused one is described, never quoted.
func resolutionGaps(rs []Resolution, commits []string) []string {
	if len(rs) > maxResolves {
		return []string{fmt.Sprintf("a list of fixed captures within %d (it names %d)", maxResolves, len(rs))}
	}
	var gaps []string
	seen := map[string]bool{}
	for i, r := range rs {
		at := fmt.Sprintf("resolves[%d]", i)
		switch {
		case !issueIDRe.MatchString(r.Issue):
			gaps = append(gaps, at+": an issue id (it names "+termsafe.DescribeRefused(r.Issue)+")")
			continue
		case seen[r.Issue]:
			gaps = append(gaps, at+": "+r.Issue+" once (it is named twice)")
			continue
		}
		seen[r.Issue] = true
		if !slices.Contains(commits, r.Commit) {
			gaps = append(gaps, at+": the commit that fixed "+r.Issue+", one of the receipt's commits (it names "+termsafe.DescribeRefused(r.Commit)+")")
		}
		if _, err := changelog.ParseImpact(r.Impact); err != nil {
			gaps = append(gaps, at+": "+r.Issue+"'s impact, one of additive, breaking, fix or internal")
		}
		for what, v := range map[string]string{"note": r.Note, "grounds": r.Grounds} {
			switch {
			case strings.TrimSpace(v) == "" || len(v) > maxResolutionText:
				gaps = append(gaps, fmt.Sprintf("%s: %s's %s, present and within %d bytes", at, r.Issue, what, maxResolutionText))
			case !proseWritten(v):
				// Stored on the lane and echoed on the --json streams
				// (iss-2610121532247004).
				gaps = append(gaps, fmt.Sprintf("%s: %s's %s, without a control, bidi or zero-width character but a line break or a tab", at, r.Issue, what))
			}
		}
	}
	slices.Sort(gaps)
	return gaps
}

// incidentalGaps judges each capture a receipt resolves that is no issue of
// the run: a lane resolves the captures it fixed (commands/implement.md), its
// own issue and any other it fixed on the way, but only an issue open at the
// lane's head and not one another holder reserves, which is that holder's to
// resolve. A run with members names each of its issues alone
// (bundleReceiptGaps), so only a run without members is judged here. The
// reservations are read as last fetched, with no network act; a checkout with
// no remote named origin has none.
func incidentalGaps(c Context, lane Lane, rs []Resolution) []string {
	if c.State.hasMembers() {
		return nil
	}
	var incidental []string
	for _, r := range rs {
		if issueIDRe.MatchString(r.Issue) && !c.State.covers(r.Issue) && !slices.Contains(incidental, r.Issue) {
			incidental = append(incidental, r.Issue)
		}
	}
	if len(incidental) == 0 {
		return nil
	}
	var gaps []string
	for _, id := range incidental {
		if !openIn(lane.Worktree, id) {
			gaps = append(gaps, id+", an open issue at the lane's head, or no resolution of it (a lane resolves only an open capture it fixed)")
		}
	}
	for _, id := range incidental {
		if held := incidentalHeld(c.RepoRoot, id, c.Now); held != "" {
			gaps = append(gaps, id+", which another holder reserves, out of resolves ("+held+"): it is that holder's to resolve")
		}
	}
	return gaps
}

// incidentalHeld is how the reservations as last fetched name another copy's
// hold on id, "" when nothing holds it but this copy or there is no origin;
// reservations that cannot be read are named as that, since the hold they
// may carry is unknown.
func incidentalHeld(repoRoot, id string, now time.Time) string {
	has, err := claim.HasOrigin(repoRoot)
	if err == nil && !has {
		return ""
	}
	snap, err := claim.View(repoRoot, now)
	if err == nil {
		return termsafe.Sanitize(snap.HeldBy(id, now))
	}
	return "the reservations could not be read: " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))
}

// openIn reports whether id's record is in the open ledger of the checkout at
// wt.
func openIn(wt, id string) bool {
	m, _ := filepath.Glob(filepath.Join(wt, ".abcd", "work", "issues", "open", id+"-*.md"))
	return len(m) > 0
}

// recordReceipt records a verified implementer's receipt on the lane: the
// receipt and its runner's reported model, and the captures it declared fixed,
// a later receipt's declaration of an issue replacing an earlier one's. An
// issue the receipt hands back alone loses the resolution an earlier receipt
// declared for it, so the landing writes no `Resolves:` for it.
func recordReceipt(lane *Lane, receiptRel string, rc LaneReceipt) {
	lane.Receipts = append(lane.Receipts, ReceiptRecord{Role: RoleImplementer, Receipt: receiptRel, Model: rc.Model})
	if len(rc.HandBacks) > 0 {
		lane.Resolves = slices.DeleteFunc(slices.Clone(lane.Resolves), func(r Resolution) bool {
			return slices.ContainsFunc(rc.HandBacks, func(hb IssueHandBack) bool { return hb.Issue == r.Issue })
		})
		if len(lane.Resolves) == 0 {
			lane.Resolves = nil
		}
	}
	for _, r := range rc.Resolves {
		i := slices.IndexFunc(lane.Resolves, func(o Resolution) bool { return o.Issue == r.Issue })
		if i >= 0 {
			lane.Resolves[i] = r
			continue
		}
		lane.Resolves = append(lane.Resolves, r)
	}
}

// resolvesIssue reports whether the lane's receipts, this one or a verified
// earlier one, declare the lane's issue fixed.
func resolvesIssue(lane Lane, rc LaneReceipt, issue string) bool {
	match := func(r Resolution) bool { return r.Issue == issue }
	return slices.ContainsFunc(rc.Resolves, match) || slices.ContainsFunc(lane.Resolves, match)
}

// bundleReceiptGaps names what is wrong with a receipt's account of the
// run's issues (spc-2611201455051897 step 2). A run without members takes no
// `handbacks`. In a run with members the receipt names each issue the run
// still holds exactly once, in `resolves` or in `handbacks`, so a fix round's
// receipt names each resolution's commit afresh; it names no other issue,
// neither one outside the run nor one handed back in an earlier round; it
// carries no top-level `handback`; each hand-back holds as a lane's
// (handBackGaps); and an issue it hands back whose resolution commit from an
// earlier round is still reachable from the lane's branch is refused naming
// that commit, so its change is off the branch before the lane goes on, unless
// the receipt hands back every issue the run still holds, which ends the lane
// and discards its branch. Past the landing's records commit no issue an
// earlier receipt named a fix for is handed back alone, whether or not that
// commit is still on the branch: the records commit stands on a fix of it and
// has filed it as resolved, so the refusal names the two receipts that pass
// instead, the fix on top of the branch or every issue handed back
// (dcn-2612231146398095). A sync's receipt
// (sync) names no resolution, so an issue it leaves out stands on the
// resolution an earlier receipt declared. The values named are the
// implementer's, so a refused one is described, never quoted.
func bundleReceiptGaps(repoRoot string, st State, lane Lane, rc LaneReceipt, sync bool) []string {
	if !st.hasMembers() {
		if len(rc.HandBacks) > 0 {
			return []string{"no handbacks in a run without members (hand the lane back with handback)"}
		}
		return nil
	}
	var gaps []string
	if rc.HandBack != nil {
		gaps = append(gaps, "no handback in a run with members (hand back each issue alone in handbacks)")
	}
	if len(rc.HandBacks) > maxResolves {
		return append(gaps, fmt.Sprintf("a list of issues handed back within %d (it names %d)", maxResolves, len(rc.HandBacks)))
	}
	resolved, handed := map[string]int{}, map[string]int{}
	var named []string
	for _, r := range rc.Resolves {
		if issueIDRe.MatchString(r.Issue) {
			if resolved[r.Issue]+handed[r.Issue] == 0 {
				named = append(named, r.Issue)
			}
			resolved[r.Issue]++
		}
	}
	for i, hb := range rc.HandBacks {
		at := fmt.Sprintf("handbacks[%d]", i)
		if !issueIDRe.MatchString(hb.Issue) {
			gaps = append(gaps, at+": an issue id (it names "+termsafe.DescribeRefused(hb.Issue)+")")
			continue
		}
		if handed[hb.Issue] > 0 {
			gaps = append(gaps, at+": "+hb.Issue+" once (it is named twice)")
		}
		for _, g := range handBackGaps(hb.laneHandBack(), 0) {
			gaps = append(gaps, at+": "+hb.Issue+"'s "+strings.TrimPrefix(g, "handback."))
		}
		if resolved[hb.Issue]+handed[hb.Issue] == 0 {
			named = append(named, hb.Issue)
		}
		handed[hb.Issue]++
	}
	for _, id := range named {
		switch {
		case st.covers(id):
		case recordid.SameID(id, st.Key) || st.member(id) >= 0:
			gaps = append(gaps, id+" in neither resolves nor handbacks: it was handed back alone in an earlier round, and is a person's")
		default:
			gaps = append(gaps, id+" in neither resolves nor handbacks: it is not an issue of the run (its lead and members), and a run with members resolves only its own")
		}
	}
	for _, id := range st.Issues() {
		inR, inH := resolved[id] > 0, handed[id] > 0
		switch {
		case inR && inH:
			gaps = append(gaps, id+" in resolves or in handbacks, not both")
		case !inR && !inH && !(sync && slices.ContainsFunc(lane.Resolves, func(r Resolution) bool { return r.Issue == id })):
			gaps = append(gaps, id+", an issue of the run, in resolves or in handbacks (every receipt names each issue the run holds once)")
		}
	}
	// A lane handed back whole is discarded with its branch, so nothing has to
	// leave the branch first.
	whole := everyIssueHandedBack(st, rc)
	for _, hb := range rc.HandBacks {
		if whole {
			break
		}
		i := slices.IndexFunc(lane.Resolves, func(r Resolution) bool { return r.Issue == hb.Issue })
		if i < 0 {
			continue
		}
		// Asked before the branch is read: after a fix on top, the commit a
		// receipt last named can be taken off the branch while the fix the
		// records commit filed stays on it.
		if lane.pastRecords() {
			gaps = append(gaps, fmt.Sprintf("%[1]s's fix: the landing has already recorded %[1]s as resolved, so it is not handed back alone; either fix it on top of %[2]s and name it in resolves, or hand back every issue the run still holds (%[3]s)",
				hb.Issue, lane.Branch, andList(st.Issues())))
			continue
		}
		c := lane.Resolves[i].Commit
		if !gitutil.IsFullSHA(c) {
			continue
		}
		if on, err := gitutil.IsAncestorAsStored(repoRoot, c, "refs/heads/"+lane.Branch); err == nil && on {
			gaps = append(gaps, fmt.Sprintf("%s's change off the lane's branch: it is handed back, and %s, the commit an earlier receipt named as its fix, is still reachable from %s (take it out of the branch, then name the commits that remain)",
				hb.Issue, shortSHA(c), lane.Branch))
		}
	}
	slices.Sort(gaps)
	return slices.Compact(gaps)
}

// everyIssueHandedBack reports whether a receipt of a run with members hands
// back every issue the run still holds.
func everyIssueHandedBack(st State, rc LaneReceipt) bool {
	if !st.hasMembers() || len(rc.HandBacks) == 0 {
		return false
	}
	for _, id := range st.Issues() {
		if !slices.ContainsFunc(rc.HandBacks, func(hb IssueHandBack) bool { return hb.Issue == id }) {
			return false
		}
	}
	return true
}

// handsLaneBack reports whether a receipt hands the whole lane back: with
// handback, or, in a run with members, by handing back every issue it holds.
func handsLaneBack(st State, rc LaneReceipt) bool {
	if rc.HandBack != nil {
		return !st.hasMembers()
	}
	return everyIssueHandedBack(st, rc)
}

// handedBackIssues hands each issue rc hands back alone to the step that
// records it (Context.handedBack), at now.
func handedBackIssues(c Context, rc LaneReceipt) {
	if c.handedBack == nil {
		return
	}
	for _, hb := range rc.HandBacks {
		*c.handedBack = append(*c.handedBack, issueHandedBack{issue: hb.Issue, hb: hb.taken(c.Now)})
	}
}

// takeHandBack verifies a receipt carrying a hand-back and, when it holds,
// discards the lane's work, its commits saved first, and marks the lane handed
// back with the kind, the reason and the discarded head; the caller ends the
// lane on it. A hand-back needs its report, as every receipt does, and no
// definition of done: the work it would judge is discarded.
func takeHandBack(c Context, lane *Lane, receiptRel string, rc LaneReceipt, root, dir *os.Root, missing []string) error {
	missing = append(missing, handBackGaps(*rc.HandBack, len(rc.Resolves))...)
	if gap := laneFileGap(c.RepoRoot, dir, rc.Report, "the report"); gap != "" {
		missing = append(missing, gap)
	}
	if len(missing) > 0 {
		return refuse("receipt", "", lane.ID, receiptRel+" is missing "+strings.Join(missing, "; "),
			"correct the receipt so it carries what is missing, then hand it back to `abcd implement receipt "+receiptRel+"`")
	}
	tip, err := discardLane(c, root, *lane, receiptRel)
	if err != nil {
		return err
	}
	lane.Receipts = append(lane.Receipts, ReceiptRecord{Role: RoleImplementer, Receipt: receiptRel, Model: rc.Model})
	lane.HandBack = &HandBack{
		Kind:      rc.HandBack.Kind,
		Reason:    termsafe.Sanitize(strings.TrimSpace(rc.HandBack.Reason)),
		Home:      termsafe.Sanitize(strings.TrimSpace(rc.HandBack.Home)),
		Discarded: tip,
	}
	return nil
}

// takeBundleHandBack is takeHandBack for a receipt of a run with members that
// hands back every issue the run still holds in `handbacks`
// (spc-2611201455051897 step 2): the lane is handed back as a lane's own
// hand-back hands it back, its work discarded, carrying the first issue's
// hand-back in the run's order, and each issue is handed to the step that
// records it alone, so each is released once, by its own kind, and the
// lane's hand-back releases nothing more (releaseOnHandBack).
func takeBundleHandBack(c Context, lane *Lane, receiptRel string, rc LaneReceipt, root, dir *os.Root, missing []string) error {
	if gap := laneFileGap(c.RepoRoot, dir, rc.Report, "the report"); gap != "" {
		missing = append(missing, gap)
	}
	if len(missing) > 0 {
		return refuse("receipt", "", lane.ID, receiptRel+" is missing "+strings.Join(missing, "; "),
			"correct the receipt so it carries what is missing, then hand it back to `abcd implement receipt "+receiptRel+"`")
	}
	tip, err := discardLane(c, root, *lane, receiptRel)
	if err != nil {
		return err
	}
	lane.Receipts = append(lane.Receipts, ReceiptRecord{Role: RoleImplementer, Receipt: receiptRel, Model: rc.Model})
	first := rc.HandBacks[0]
	for _, id := range c.State.Issues() {
		if i := slices.IndexFunc(rc.HandBacks, func(hb IssueHandBack) bool { return hb.Issue == id }); i >= 0 {
			first = rc.HandBacks[i]
			break
		}
	}
	hb := first.taken(c.Now)
	hb.At, hb.Discarded = time.Time{}, tip
	lane.HandBack = &hb
	lane.Resolves = nil
	handedBackIssues(c, rc)
	return nil
}

// handBackSaved is what a hand-back's discard kept of the lane's work, for the
// hand-in to report (Context.saved): the bundle of its commits, and what the
// record line says of it and of a passed head the discard did not keep.
type handBackSaved struct {
	bundle, said string
	// kept is why the lane's worktree and branch were kept, "" when they were
	// removed.
	kept string
	// went is the dry run of a removed worktree, which the hand-in's failure
	// names where the run's state is not saved after it.
	went removalRow
}

// discardLane discards a handed-back lane's work. The lane's commits are saved
// to a bundle in the run's directory first (saveBundle, through root, the
// checkout's handle), as a person's discard saves them (discardHeld); then the
// worktree the loop made at the lane's path on the lane's branch is removed
// (removeLaneTree), and the branch is deleted at the tip that was saved, which
// is returned so the record names what was discarded. A worktree git will not
// remove although nothing in it is uncommitted is kept with its branch
// (cleanRefusal): the hand-back is taken, "" is returned and no bundle is
// left. What can be refused with nothing removed is refused first: a branch
// outside the loop's prefix or checked out elsewhere, a worktree git lists on
// another branch, since the loop discards only what it made, and a worktree
// with anything uncommitted, which may be a person's own
// (dcn-2612231532416359); then a save that fails. Files git ignores go with
// the worktree, so the removal stands on the drive's own dry run of it
// (landremoval.go): drawn before the commits are saved and again just before
// git is asked, a worktree that differs is kept with its branch, and what the
// dry run listed is named where one is removed. Already discarded, it returns
// "" and names the bundle an earlier hand-in saved. What the hand-in is to
// report goes to c.saved.
func discardLane(c Context, root *os.Root, lane Lane, receiptRel string) (string, error) {
	if !strings.HasPrefix(lane.Branch, BranchPrefix) {
		return "", refuse("receipt", "", lane.ID, "the lane's branch is not one the loop made, so its work is not the loop's to discard",
			"restore the run's state file")
	}
	if err := branchCheckedOutElsewhere(c, lane, "receipt", "hand the receipt back again"); err != nil {
		return "", err
	}
	var worktrees []string
	if lane.Worktree != "" {
		if err := loopWorktree(c, lane, "receipt"); err != nil {
			return "", err
		}
		wts, err := gitutil.ListWorktrees(c.RepoRoot, gitutil.MaxWorktreeListing)
		if err != nil {
			return "", fmt.Errorf("listing the repository's worktrees: %w", err)
		}
		want := fsutil.RealExistingPath(lane.Worktree)
		for _, wt := range wts {
			if fsutil.RealExistingPath(wt.Path) != want {
				continue
			}
			if wt.Branch != "refs/heads/"+lane.Branch {
				return "", refuse("receipt", "", lane.ID, "git lists a worktree at the lane's path on another branch, and the loop discards only what it made",
					"remove it yourself, then hand the receipt back again")
			}
			worktrees = append(worktrees, wt.Path)
		}
	}
	again := "run `abcd implement receipt " + receiptRel + "` again"
	// A status can run a content filter the repository configures, so the
	// configuration is checked first, as before every git step of the loop. A
	// worktree that is gone is no change for this lane (laneWorktrees), so the
	// retry after a cut-off passes, and has no status to read.
	gone := laneWorktreeGone(c.RepoRoot, c.State.RunID, lane)
	if len(worktrees) > 0 {
		if err := configTripwireIn(c.RepoRoot, root, c.State.RunID, lane.ID); err != nil {
			return "", err
		}
	}
	if len(worktrees) > 0 && !gone {
		left, err := statusPaths(lane.Worktree)
		if err != nil {
			return "", unreadStatusRefusal(lane, err, again)
		}
		if len(left) > 0 {
			return "", uncommittedRefusal(lane, left, again)
		}
	}
	ctx := context.Background()
	shown := map[string]removalRow{}
	if !gone {
		for _, path := range worktrees {
			shown[path] = showRemoval(ctx, c.RepoRoot, path)
			afterRemovalShown(ctx, path)
		}
	}
	clearLeftBundle(root, c.RepoRoot, c.State.RunID, lane)
	bundle, n, tip, err := saveBundle(root, c.RepoRoot, c.State.RunID, lane)
	if err != nil {
		return "", refuse("receipt", "", lane.ID, "the lane's commits could not be saved before its branch is deleted: "+gitSaid(err),
			"settle what git reports, then "+again+"; this hand-in removed nothing")
	}
	kept, went := "", removalRow{}
	// The hand-back is taken where its worktree is kept, so no step tries the
	// removal again: the record names the lane's discard.
	discard := discardCommand(c.State.RunID, lane.ID)
	for _, path := range worktrees {
		if gone && !laneWorktreeGone(c.RepoRoot, c.State.RunID, lane) {
			unsaveBundle(c, root, lane, bundle, tip)
			return "", refuse("receipt", "", lane.ID, "the lane's worktree was not there when the run's configuration was to be checked and stands there now, so it was not read and is not removed",
				"hand the receipt in again: "+again+"; this hand-in removed nothing")
		}
		was, drawn := shown[path]
		if drawn {
			now := showRemoval(ctx, c.RepoRoot, path)
			if changed := now.changedSince(was); changed != "" {
				// What arrived uncommitted since the first read refuses the
				// hand-in, as it would have there (dcn-2612231532416359).
				left, err := statusPaths(path)
				if err != nil {
					unsaveBundle(c, root, lane, bundle, tip)
					return "", unreadStatusRefusal(lane, err, again)
				}
				if len(left) > 0 {
					unsaveBundle(c, root, lane, bundle, tip)
					return "", uncommittedRefusal(lane, left, again)
				}
				kept = keptRemoval(changed) + "; "
				if was.TooLarge || now.TooLarge {
					kept += tooLargeDiscard(discard)
				} else {
					kept += keptDiscard(discard)
				}
				continue
			}
		}
		partly, err := removeLaneTree(c.RepoRoot, path, was)
		if err == nil {
			went = was
		}
		var clean *cleanRefusal
		if errors.As(err, &clean) {
			kept = clean.Error() + "; " + cleanRemedy(path) + "; then, as the last step, run `" + discard + "`, " + discardSaves
			continue
		}
		if err != nil {
			unsaveBundle(c, root, lane, bundle, tip)
			r := refuse("receipt", "", lane.ID, "git could not discard the lane's worktree: "+gitSaid(err)+partly,
				"settle what git reports, then "+again)
			if partly != "" {
				r.Wrote = wrotePartGone
			}
			return "", r
		}
	}
	// A kept worktree has the branch checked out, so the branch stays with it
	// and holds what it held: nothing is discarded, and this call's bundle goes.
	if kept != "" {
		saved := handBackSaved{kept: kept}
		if saved.bundle = unsaveBundle(c, root, lane, bundle, tip); saved.bundle != "" {
			saved.said = bundleNote(saved.bundle, n, lane.Branch)
		}
		saved.said = joinNext(saved.said, "kept its worktree and branch "+lane.Branch+": "+kept)
		if c.saved != nil {
			*c.saved = saved
		}
		return "", nil
	}
	if tip != "" {
		if _, err := gitutil.Run(c.RepoRoot, "update-ref", "-d", "refs/heads/"+lane.Branch, tip); err != nil {
			unsaveBundle(c, root, lane, bundle, tip)
			return "", errAfterRemoval(refuse("receipt", "", lane.ID, "git could not delete the lane's branch at "+shortSHA(tip)+": "+gitSaid(err),
				"settle what git reports, then "+again), went)
		}
	}
	saved := handBackSaved{bundle: bundle}
	switch {
	case bundle != "":
		saved.said = bundleNote(bundle, n, lane.Branch)
	case tip == "":
		if saved.bundle = earlierBundle(root, c.State.RunID, lane); saved.bundle != "" {
			saved.said = "an earlier hand-in saved commits of this lane to " + saved.bundle
		}
	}
	// The bundle holds the discarded tip's history alone, so a branch moved off
	// the head the reviewers passed takes that head with no copy.
	if head := passedHead(lane); gitutil.IsFullSHA(head) {
		if tip == "" {
			saved.said = joinNext(saved.said, "the reviewers passed "+shortSHA(head)+", and with no branch left it is not known whether it was saved")
		} else if on, err := gitutil.IsAncestorAsStored(c.RepoRoot, head, tip); err == nil && !on {
			saved.said = joinNext(saved.said, "the reviewers passed "+shortSHA(head)+", which is not on the branch discarded at "+shortSHA(tip)+", so this discard saved no copy of it")
		}
	}
	saved.went = went
	if listed := went.listed(); listed != "" {
		saved.said = joinNext(saved.said, listed)
	}
	if c.saved != nil {
		*c.saved = saved
	}
	return tip, nil
}

// unreadStatusRefusal refuses a hand-back where git cannot say whether the
// lane's worktree holds anything uncommitted; again is the command that hands
// it in once more.
func unreadStatusRefusal(lane Lane, err error, again string) error {
	return refuse("receipt", "", lane.ID, "git could not say whether the lane's worktree holds anything uncommitted: "+gitSaid(err),
		"settle what git reports, then "+again+"; this hand-in removed nothing")
}

// uncommittedRefusal refuses a hand-back whose lane's worktree holds left,
// which is not committed; again is the command that hands it in once more.
func uncommittedRefusal(lane Lane, left []string, again string) error {
	return refuse("receipt", "", lane.ID, "the lane's worktree holds what is not committed, so it is not discarded: "+uncommittedNamed(left),
		"commit what is worth keeping on "+lane.Branch+", where the hand-back saves it, remove the rest, then "+again+"; this hand-in removed nothing")
}

// maxUncommittedNamed bounds the uncommitted paths a refusal names.
const maxUncommittedNamed = 5

// uncommittedNamed names the first of paths, each quoted and masked since a
// file's name is the lane's text, and how many more there are.
func uncommittedNamed(paths []string) string {
	named := make([]string, 0, maxUncommittedNamed)
	for _, p := range paths[:min(len(paths), maxUncommittedNamed)] {
		named = append(named, fmt.Sprintf("%q", bounded(p, maxNamedShown)))
	}
	said := strings.Join(named, ", ")
	if more := len(paths) - len(named); more > 0 {
		said += fmt.Sprintf(" and %d more", more)
	}
	return said
}

// earlierBundle is the bundle an earlier hand-in saved before it deleted the
// lane's branch, where the run's state was not saved after it: the one file in
// the run's directory that is a bundle of the lane (laneBundleTip), "" where
// there is none, or more than one. No head is read from its name alone.
func earlierBundle(root *os.Root, runID string, lane Lane) string {
	if !ValidLaneID(lane.ID) || lane.Branch == "" {
		return ""
	}
	dir, err := root.OpenRoot(runRel(runID))
	if err != nil {
		return ""
	}
	defer dir.Close()
	named, err := fs.Glob(dir.FS(), lane.ID+"-"+strings.Repeat("[0-9a-f]", 12)+".bundle")
	if err != nil {
		return ""
	}
	found := slices.DeleteFunc(named, func(file string) bool {
		return laneBundleTip(dir, file, lane.ID, "refs/heads/"+lane.Branch) == ""
	})
	if len(found) != 1 {
		return ""
	}
	return runRel(runID) + "/" + found[0]
}

// passedHead is the head the reviewers last passed on the lane, that of the
// latest round whose every validator returned a pass; "" where none did.
func passedHead(l Lane) string {
	for _, r := range slices.Backward(l.Validation) {
		if len(r.Validators) > 0 && !slices.ContainsFunc(r.Validators, func(v ValidatorRun) bool { return !v.Pass }) {
			return r.HeadSHA
		}
	}
	return ""
}

// DoDRun is one run of the definition of done.
type DoDRun struct {
	Command  string `json:"command"`
	ExitCode *int   `json:"exit_code"`
	// Output is the run's whole output, a path inside the lane's directory.
	Output string `json:"output"`
}

// implementStage is the implement stage's body: it hands the lane to a fresh
// implementer with the lane's brief and awaits its receipt. It makes nothing,
// so running it twice is running it once.
func implementStage(c Context, lane *Lane) (Outcome, error) {
	if lane.Brief == "" || lane.Worktree == "" {
		return Outcome{}, refuse(string(StageImplement), "", lane.ID, "the lane has no brief or no worktree to hand an implementer",
			"the worktree and brief stages make them; restore the run's state file")
	}
	if err := loopWorktree(c, *lane, string(StageImplement)); err != nil {
		return Outcome{}, err
	}
	rel, err := laneFile(c.State.RunID, lane.ID, StageImplement, ReceiptFileName)
	if err != nil {
		return Outcome{}, err
	}
	return Outcome{Await: &Await{Role: RoleImplementer, Brief: lane.Brief, Receipt: rel}}, nil
}

// verifyReceipt is the implement stage's receipt verifier. It reads the receipt
// strictly, then checks everything the receipt must carry and refuses naming
// every gap at once, so one corrected receipt answers the refusal. A receipt
// that verifies moves the lane's head to its branch's tip.
func verifyReceipt(c Context, lane *Lane, receiptRel string) error {
	dirRel, err := laneRel(c.State.RunID, lane.ID, "receipt")
	if err != nil {
		return err
	}
	return verifyLaneReceipt(c, lane, receiptRel, dirRel+"/"+ReceiptFileName)
}

// verifyLaneReceipt verifies an implementer's receipt the loop awaits at want:
// the implement stage's, or the one a fresh implementer writes after a
// validation round (validate.go). The paths it names are read inside the lane's
// directory either way.
func verifyLaneReceipt(c Context, lane *Lane, receiptRel, want string) error {
	dirRel, err := laneRel(c.State.RunID, lane.ID, "receipt")
	if err != nil {
		return err
	}
	if receiptRel != want {
		return refuse("receipt", "", lane.ID, "the lane's receipt is "+want+", not "+receiptRel,
			"restore the run's state file")
	}
	root, err := os.OpenRoot(c.RepoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	// A step's own read hands its bytes in, so what it judged is what is verified.
	data := c.standingReceipt
	if data == nil {
		if data, err = receiptBytes(root, receiptRel, lane.ID); err != nil {
			return err
		}
	}
	rc, err := decodeReceipt(c.RepoRoot, data, receiptRel, lane.ID)
	if err != nil {
		return err
	}
	modelFromRoute(c, &rc)

	var missing []string
	// foreign is a receipt that is not this lane's to judge: another schema, run,
	// lane or branch. Every other gap is in the work it reports.
	foreign := rc.SchemaVersion != ReceiptSchemaVersion || rc.RunID != c.State.RunID || rc.Lane != lane.ID || rc.Branch != lane.Branch
	if rc.SchemaVersion != ReceiptSchemaVersion {
		missing = append(missing, fmt.Sprintf("schema_version %d (this abcd reads %d)", rc.SchemaVersion, ReceiptSchemaVersion))
	}
	// The receipt is the implementer's, a host payload: a value it names that
	// is not the lane's own is described, never quoted (iss-2609290300462829).
	if rc.RunID != c.State.RunID || rc.Lane != lane.ID {
		missing = append(missing, fmt.Sprintf("the run and lane (it names %s and %s, not %s %s)",
			termsafe.DescribeRefused(rc.RunID), termsafe.DescribeRefused(rc.Lane), c.State.RunID, lane.ID))
	}
	if rc.Branch != lane.Branch {
		missing = append(missing, fmt.Sprintf("the lane's branch (it names %s, not %s)", termsafe.DescribeRefused(rc.Branch), lane.Branch))
	}
	// The model is stored on the lane and echoed on the --json streams, so it
	// is one plain line (iss-2610121532247004).
	if !plainWritten(rc.Model) {
		missing = append(missing, "a model without a control, bidi or zero-width character (it names "+termsafe.DescribeRefused(rc.Model)+")")
	}
	// Both keep what a landing files, and a receipt that hands the whole lane
	// back lands nothing. Asked of one, they would refuse for good the second
	// hand-in of a hand-back whose save failed after the discard, over the
	// branch it discarded.
	if !handsLaneBack(c.State, rc) {
		if err := pickKept(c.RepoRoot, lane, receiptRel); err != nil {
			return err
		}
		if err := recordsKept(c.RepoRoot, lane, receiptRel); err != nil {
			return err
		}
	}
	dir, err := root.OpenRoot(dirRel)
	if err != nil {
		return fmt.Errorf("opening the lane's directory %s: %w", dirRel, err)
	}
	defer dir.Close()
	sync := lane.pendingSync() != nil && receiptRel == lane.pendingSync().Receipt
	members := bundleReceiptGaps(c.RepoRoot, c.State, *lane, rc, sync)
	if rc.HandBack != nil && !c.State.hasMembers() {
		return takeHandBack(c, lane, receiptRel, rc, root, dir, append(missing, members...))
	}
	if everyIssueHandedBack(c.State, rc) && rc.HandBack == nil {
		return takeBundleHandBack(c, lane, receiptRel, rc, root, dir, append(missing, members...))
	}
	missing = append(missing, members...)
	missing = append(missing, commitGaps(c.RepoRoot, lane, rc.Commits)...)
	missing = append(missing, resolutionGaps(rc.Resolves, rc.Commits)...)
	missing = append(missing, incidentalGaps(c, *lane, rc.Resolves)...)
	// The landing's Assisted-by: trailer names the model, so a receipt that
	// reports none is refused here, where the implementer can still add it,
	// rather than at the landing (iss-2611012309408370).
	if strings.TrimSpace(rc.Model) == "" {
		missing = append(missing, "the model your harness runs (\"model\"), which the landing's Assisted-by: trailer names")
	}
	if iss := c.State.Issue(); iss != "" && !c.State.hasMembers() && !resolvesIssue(*lane, rc, iss) {
		missing = append(missing, "a resolution of "+iss+", the lane's issue, in resolves (the landing resolves it with the commit named there)")
	}

	switch dod := rc.DefinitionOfDone; {
	case dod == nil:
		missing = append(missing, "the definition of done's output (no definition_of_done)")
	default:
		if strings.TrimSpace(dod.Command) == "" {
			missing = append(missing, "the definition of done's command")
		}
		if dod.ExitCode == nil {
			missing = append(missing, "the definition of done's exit code")
		} else if *dod.ExitCode != 0 {
			missing = append(missing, fmt.Sprintf("a passing definition of done (it exited %d)", *dod.ExitCode))
		}
		if gap := laneFileGap(c.RepoRoot, dir, dod.Output, "the definition of done's output"); gap != "" {
			missing = append(missing, gap)
		}
	}
	if gap := laneFileGap(c.RepoRoot, dir, rc.Report, "the report"); gap != "" {
		missing = append(missing, gap)
	}
	// The loop widens the issue's hold to what the lane's branch changes beyond
	// it (widen.go), from this process, which a drive's wall leaves the
	// credential for origin, and only then judges the branch against it: a
	// receipt is refused on the hold only when that widening could not be made.
	// It is made last, so a receipt refused on anything else pushes nothing.
	if len(missing) == 0 {
		held, err := moveWidenedOff(c, *lane, rc)
		if err != nil {
			return err
		}
		missing = append(missing, receiptHoldGaps(held, *lane)...)
	}
	if len(missing) > 0 {
		rf := refuse("receipt", "", lane.ID, receiptRel+" is missing "+strings.Join(missing, "; "),
			"correct the receipt (or finish the lane) so it carries what is missing, then hand it back to `abcd implement receipt "+receiptRel+"`")
		rf.work = !foreign
		rf.judged = answerDigest(data)
		rf.named = []laneNamed{{what: "the report", rel: rc.Report, assigned: ReportFileName}}
		if rc.DefinitionOfDone != nil {
			rf.named = append(rf.named, laneNamed{what: "the definition of done's output", rel: rc.DefinitionOfDone.Output, assigned: DoDFileName})
		}
		return rf
	}

	head, err := gitutil.Run(c.RepoRoot, "rev-parse", "--verify", "--quiet", "refs/heads/"+lane.Branch+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(head) {
		return fmt.Errorf("resolving the lane branch %s: %v", lane.Branch, err)
	}
	lane.HeadSHA = head
	recordReceipt(lane, receiptRel, rc)
	handedBackIssues(c, rc)
	return nil
}

// moveWidenedOff moves the paths the run widened onto the hold of each issue
// rc hands back alone onto the hold of the first issue the run still holds
// once they are handed back (widenOnto), before any of them is released, so
// the pinning tests a fix adds stay held (spc-2611201455051897 step 2). It
// returns c with the run read as it stands once they are handed back, the
// moves' lines in its record, for the widening of the lane's changes that
// follows (receiptHoldGaps), which then widens that issue's hold; the
// moves' lines go to c.widened. A run without members, or a receipt that
// hands nothing back, is c as it is. A move that cannot be made refuses the
// receipt, releasing nothing, and is no gap in the work.
func moveWidenedOff(c Context, lane Lane, rc LaneReceipt) (Context, error) {
	if !c.State.hasMembers() || len(rc.HandBacks) == 0 {
		return c, nil
	}
	after := c.State
	after.Bundle = slices.Clone(after.Bundle)
	after.Record = slices.Clone(after.Record)
	for _, hb := range rc.HandBacks {
		taken := hb.taken(c.Now)
		if m := after.member(hb.Issue); m >= 0 {
			after.Bundle[m].HandBack = &taken
		} else if recordid.SameID(hb.Issue, after.Key) {
			after.LeadHandBack = &taken
		}
	}
	to := widenKey(after)
	for _, hb := range rc.HandBacks {
		if len(widenedPathsFor(c.State, hb.Issue)) == 0 || recordid.SameID(to, hb.Issue) {
			continue
		}
		lines, err := widenOnto(c, lane, hb.Issue, to)
		if err != nil {
			reason := err.Error()
			if rf, ok := AsRefusal(err); ok {
				reason = rf.Reason
			}
			return c, refuse("receipt", "", lane.ID,
				fmt.Sprintf("%s is handed back, and the paths the lane widened onto its hold could not be moved onto %s's first: %s; nothing was released", hb.Issue, to, reason),
				"settle what it names, then hand the receipt back again")
		}
		after.Record = append(after.Record, lines...)
		if c.widened != nil {
			*c.widened = append(*c.widened, lines...)
		}
	}
	out := c
	out.State = after
	return out, nil
}

// maxNotedModel bounds a receipt's model the record quotes; a longer one is
// described.
const maxNotedModel = 128

// modelFromRoute gives a receipt that names no model the model the runner
// that launched its agent reported running (iss-2611022247103872): the agent
// a runner starts may write its receipt without one, and the lane would
// otherwise pause on the refusal until a person edited the file. Only a model
// the runner itself reported is taken, never the one it asked for (itd-166),
// and only one plain and nameable, so the landing's Assisted-by: trailer can
// name it. A model the receipt names is the implementer's word and is never
// replaced: a runner's report that differs is named beside it in the record,
// as the landing keeps the receipt's over the route's (rereadModels). The
// file is not rewritten; the lane's receipt record carries the model taken,
// and its route the runner's report.
func modelFromRoute(c Context, rc *LaneReceipt) {
	r := c.Route
	if r == nil || r.Model == "" || !plainWritten(r.Model) || !nameable(r.Model) {
		return
	}
	var note string
	switch {
	case strings.TrimSpace(rc.Model) == "":
		rc.Model = r.Model
		note = fmt.Sprintf("the receipt names no model, so it is recorded with %s, the model the %s runner reported running", r.Model, r.Ran)
	case rc.Model != r.Model && plainWritten(rc.Model):
		named := termsafe.DescribeRefused(rc.Model)
		if len(rc.Model) <= maxNotedModel && nameable(rc.Model) {
			named = rc.Model
		}
		note = fmt.Sprintf("the receipt names model %s and the %s runner reported %s; the receipt's is kept", named, r.Ran, r.Model)
	}
	if note != "" && c.modelNote != nil {
		*c.modelNote = note
	}
}

// readReceipt reads a receipt through the guarded reader and decodes it
// strictly: one JSON document, no key repeated, no field the schema does not
// name. The decoder's message names an undeclared or repeated key by the
// receipt's own spelling, the one value the implementer needs to find the
// fault, so it is redacted through the canonical scanner for repoRoot rather
// than quoted raw (iss-2609290300462829).
func readReceipt(repoRoot string, root *os.Root, rel, laneID string) (LaneReceipt, error) {
	data, err := receiptBytes(root, rel, laneID)
	if err != nil {
		return LaneReceipt{}, err
	}
	return decodeReceipt(repoRoot, data, rel, laneID)
}

// receiptBytes reads a receipt's bytes at rel inside root, refusing in the
// receipt's own words a file that is not there or cannot be read as one.
func receiptBytes(root *os.Root, rel, laneID string) ([]byte, error) {
	data, err := localtier.ReadInRoot(root, rel, maxReceiptBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, refuse("receipt", "", laneID, "no receipt at "+rel,
			"the implementer writes it there when its lane is built; hand it back once it exists")
	}
	if rf := tierRefusal("receipt", laneID, err); rf != nil {
		return nil, rf
	}
	if err != nil {
		return nil, refuse("receipt", "", laneID, fmt.Sprintf("%s cannot be read as a receipt: %v", rel, err),
			fmt.Sprintf("write the receipt as a regular file of at most %d bytes", maxReceiptBytes))
	}
	return data, nil
}

// decodeReceipt decodes a receipt's bytes, read from rel.
func decodeReceipt(repoRoot string, data []byte, rel, laneID string) (LaneReceipt, error) {
	var rc LaneReceipt
	// One strict decode, the one every trust-boundary reader shares: a repeated
	// key is refused rather than read last-wins, so "exit_code":1,"exit_code":0
	// cannot pass a failing definition of done (iss-2609262123574454).
	if err := jsonstrict.Decode(data, &rc); err != nil {
		if errors.Is(err, jsonstrict.ErrTrailing) {
			return rc, refuse("receipt", "", laneID, rel+" carries more than one JSON document",
				"write the receipt as one JSON object and nothing after it")
		}
		return rc, refuse("receipt", "", laneID, fmt.Sprintf("%s does not parse as a receipt: %s", rel, scanner.RedactRefusal(repoRoot, err.Error())),
			"write exactly the fields the brief names, each once; a verdict is the loop's to record, never the lane's")
	}
	return rc, nil
}

// pickKept refuses a receipt over a lane branch that no longer carries the
// pick's record-only commit (itd-2609211116005482, decision 6): the pick's
// reason reaches the default branch with the work only while that commit stays
// the branch's first past its base, and a rebase or an amend of it drops the
// reason silently. The branch is read as stored. A lane without a pick commit
// has nothing to keep.
func pickKept(repoRoot string, lane *Lane, receiptRel string) error {
	if !gitutil.IsFullSHA(lane.PickSHA) {
		return nil
	}
	kept, err := gitutil.IsAncestorAsStored(repoRoot, lane.PickSHA, "refs/heads/"+lane.Branch)
	if err != nil {
		return fmt.Errorf("placing the pick's commit %s on %s: %v", shortSHA(lane.PickSHA), lane.Branch, err)
	}
	if kept {
		return nil
	}
	return refuse("receipt", "", lane.ID,
		fmt.Sprintf("%s no longer carries the pick's record-only commit %s, its first commit past the base: a rebase or an amend dropped it, and with it the pick's reason, which reaches the default branch only with the work",
			lane.Branch, shortSHA(lane.PickSHA)),
		fmt.Sprintf("in the lane's worktree, rebuild %s as %s followed by the implementer's own commits (e.g. `git reset --hard %s`, then cherry-pick them onto it), name those commits in the receipt, then hand it back to `abcd implement receipt %s`",
			lane.Branch, lane.PickSHA, lane.PickSHA, receiptRel))
}

// recordsKept refuses a receipt over a lane branch that no longer carries the
// landing's records commit, once one is made: a fix past it (a preflight's
// fix round, and every round after it) goes on top, and a rewrite that drops
// it drops the records the landing files. The branch is read as stored, as
// pickKept reads it.
func recordsKept(repoRoot string, lane *Lane, receiptRel string) error {
	if !lane.pastRecords() {
		return nil
	}
	rec := lane.Landing.Records
	kept, err := gitutil.IsAncestorAsStored(repoRoot, rec, "refs/heads/"+lane.Branch)
	if err != nil {
		return fmt.Errorf("placing the records commit %s on %s: %v", shortSHA(rec), lane.Branch, err)
	}
	if kept {
		return nil
	}
	return refuse("receipt", "", lane.ID,
		fmt.Sprintf("%s no longer carries the landing's records commit %s: a rewrite, rebase, reset or amend dropped it, and with it the records the landing files", lane.Branch, shortSHA(rec)),
		fmt.Sprintf("in the lane's worktree, rebuild %s as %s followed by the fix's own commits (e.g. `git reset --hard %s`, then cherry-pick them onto it), name those commits in the receipt, then hand it back to `abcd implement receipt %s`",
			lane.Branch, rec, rec, receiptRel))
}

// commitGaps names what is wrong with the commits a receipt names: none named,
// a malformed name, or a commit that is not on the lane's branch past its base.
// Each commit is placed by the history as stored (gitutil.IsAncestorAsStored).
func commitGaps(repoRoot string, lane *Lane, commits []string) []string {
	if len(commits) == 0 {
		return []string{"commits on the lane's branch (it names none)"}
	}
	if len(commits) > maxReceiptCommits {
		return []string{fmt.Sprintf("a commit list within %d (it names %d)", maxReceiptCommits, len(commits))}
	}
	if !gitutil.IsFullSHA(lane.BaseSHA) {
		return []string{"a base to judge the commits against (the lane's state names none)"}
	}
	branch := "refs/heads/" + lane.Branch
	var off []string
	for _, sha := range commits {
		if !gitutil.IsFullSHA(sha) {
			off = append(off, termsafe.DescribeRefused(sha)+" (not a full object name)")
			continue
		}
		onBranch, err := gitutil.IsAncestorAsStored(repoRoot, sha, branch)
		if err != nil {
			off = append(off, shortSHA(sha)+" (no such commit)")
			continue
		}
		inBase, err := gitutil.IsAncestorAsStored(repoRoot, sha, lane.BaseSHA)
		if err != nil {
			off = append(off, shortSHA(sha)+" (git could not place it)")
			continue
		}
		// The pick's record-only commit (itd-2609211116005482) sits on the
		// branch past its base, and is not the implementer's work.
		var inPick bool
		if !inBase && gitutil.IsFullSHA(lane.PickSHA) {
			if inPick, err = gitutil.IsAncestorAsStored(repoRoot, sha, lane.PickSHA); err != nil {
				off = append(off, shortSHA(sha)+" (git could not place it)")
				continue
			}
		}
		switch {
		case !onBranch:
			off = append(off, shortSHA(sha)+" (not on "+lane.Branch+")")
		case inBase:
			off = append(off, shortSHA(sha)+" (already on the default branch at the lane's base)")
		case inPick:
			off = append(off, shortSHA(sha)+" (the pick's record-only commit, not the implementer's work)")
		}
	}
	if len(off) == 0 {
		return nil
	}
	return []string{"commits on the lane's branch past its base: " + strings.Join(off, ", ")}
}

// laneFileGap names a file a receipt must point at inside the lane's
// directory, when the receipt names none, names a path that could leave the
// directory, or names one that is not a non-empty regular file there.
//
// The path is the receipt's, a host payload. One that could leave the directory
// is described; one inside it is what the implementer needs to find, so it is
// named redacted through the canonical scanner for repoRoot, and a read error
// is reported by its cause alone, since its text repeats the path
// (iss-2609290300462829).
func laneFileGap(repoRoot string, dir *os.Root, rel, what string) string {
	switch {
	case rel == "":
		return what + " (none named)"
	case !fsutil.ValidRelPath(rel) || filepath.IsAbs(rel):
		return fmt.Sprintf("%s (%s is not a path inside the lane's directory)", what, termsafe.DescribeRefused(rel))
	}
	fi, err := localtier.LstatInRoot(dir, rel)
	if err == nil && fi.Mode().IsRegular() && fi.Size() > 0 {
		return ""
	}
	named := scanner.RedactRefusal(repoRoot, rel)
	var tracked *localtier.Refused
	switch {
	case errors.As(err, &tracked):
		return fmt.Sprintf("%s (%s)", what, tracked.Reason())
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Sprintf("%s (%s does not exist)", what, named)
	case err != nil:
		cause := err
		var pe *fs.PathError
		if errors.As(err, &pe) {
			cause = pe.Err
		}
		return fmt.Sprintf("%s (%s cannot be read: %v)", what, named, cause)
	case !fi.Mode().IsRegular():
		return fmt.Sprintf("%s (%s is not a regular file)", what, named)
	default:
		return fmt.Sprintf("%s (%s is empty)", what, named)
	}
}
