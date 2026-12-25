package sheetread

// classify.go classes the failures that came after review (D4): a full check
// or a CI job that failed on a head a full round passed, or on a records commit
// or a delta-reviewed head above one, is a confirmed escape of that round when
// the fix that cured it changed a file in the round's own range, and
// unattributed in every other case the rule names. A later issue on a line the
// change touched, or a revert of the landing, is a possible escape. Only
// confirmed escapes enter a rate.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
)

// Class is what a later check's failure is.
type Class string

const (
	ClassConfirmed    Class = "confirmed"
	ClassUnattributed Class = "unattributed"
	ClassPossible     Class = "possible"
)

// The kinds of check.
const (
	KindFullCheck  = "full-check"
	KindCI         = "ci"
	KindMergeGroup = "merge-group"
	KindRevert     = "revert"
	KindIssue      = "issue"
)

// Check is one later failure, classed, with the one reason it is classed so.
type Check struct {
	Kind string
	// Name is the check that failed: a workflow's name, the make target a full
	// check's log names, or "unknown" where the log is gone; an issue's id.
	Name  string
	Head  string
	Class Class
	Why   string
	// Round is the label of the round the failure is charged to.
	Round string
	// Cure is the head that cured the failure.
	Cure string
	// Base is the default-branch commit a pull-request CI run is taken to have
	// been merged with: derived, never reported by the forge.
	Base string
	// Level is how an issue's location was followed to the change: "line" or
	// "file".
	Level string
}

// The reasons a failure reads unattributed, in one place.
const (
	whyCap          = "the lane landed at its fix-round cap"
	whyNoCure       = "nothing has cured it"
	whyRerun        = "a re-run cured it"
	whyElsewhere    = "the fix that cured it touched no file of the charged round's own range"
	whyDescend      = "the curing head does not descend from the failing head"
	whyCureMerged   = "the cure merged the default branch into the lane"
	whyNotInLane    = "the curing head is not one of the lane's own commits"
	whyBaseUnknown  = "the run's base needs a merge time that is not known"
	whyBaseNotIn    = "the run's base is not in the reviewed head's history"
	whyMergeGroup   = "a merge-group run"
	whyNoFullRound  = "no full round passed this head or one below it"
	whyUnreviewed   = "the failing head sits above commits no review read"
	whyHeadNotLane  = "the failing head is not one of the lane's own commits"
	whyChargedGone  = "the charged round's head is no longer in the object store"
	whyChargedElsew = "the charged round's head is not one of the lane's own commits"
)

func failed(conclusion string) bool {
	switch conclusion {
	case "failure", "timed_out", "startup_failure":
		return true
	}
	return false
}

// settled says whether a branch's runs can no longer change in a way the
// reader reads: none is still going, and every failed run has a later run of
// its workflow that passed. A failed run nothing has cured yet is not kept.
func settled(runs []landings.CIRun) bool {
	for _, f := range runs {
		if f.Status != "completed" {
			return false
		}
		if failed(f.Conclusion) && !slices.ContainsFunc(runs, func(g landings.CIRun) bool {
			return g.Name == f.Name && g.Conclusion == "success" && g.Created.After(f.Created)
		}) {
			return false
		}
	}
	return true
}

// ciReads holds what one Join reads once and shares between lanes.
type ciReads struct {
	r       *Reader
	facts   landings.PullRequests
	notices []string

	mg      []landings.CIRun
	mgTried bool
	mgRead  bool
	mgWhy   string

	issues      []Issue
	issuesTried bool
	issuesRead  bool
}

func (c *ciReads) notice(s string) {
	if !slices.Contains(c.notices, s) {
		c.notices = append(c.notices, s)
	}
}

// mergeGroup reads the repository's merge-group runs once. A read that did not
// come back whole is unread, with its reason: it never reads as no failures.
func (c *ciReads) mergeGroup(ctx context.Context) ([]landings.CIRun, string) {
	if !c.mgTried {
		c.mgTried = true
		got := landings.ReadCIRuns(ctx, c.r.Dir, c.r.Forge, landings.CIQuery{Event: landings.EventMergeGroup})
		c.mg, c.mgRead = got.Runs, got.Why == ""
		if !c.mgRead {
			c.mgWhy = clean(got.Why)
			c.notice("the merge-group runs could not be read whole, so their failures are unread: " + c.mgWhy)
		}
	}
	return c.mg, c.mgWhy
}

func (c *ciReads) issueList(ctx context.Context) ([]Issue, bool) {
	if !c.issuesTried {
		c.issuesTried = true
		if c.r.Issues != nil {
			is, err := c.r.Issues(ctx)
			if err != nil {
				c.notice("the issue ledger could not be read, so later issues are not read for possible escapes: " + clean(err.Error()))
			} else {
				c.issues, c.issuesRead = is, true
			}
		}
	}
	return c.issues, c.issuesRead
}

// judge is the reading of one joined lane.
type judge struct {
	r   *Reader
	ctx context.Context
	ld  *Landed
	sh  *Sheet
	ln  *lane
	ci  *ciReads

	ranges map[string]map[string]bool
	win    *baseWindow
}

// analyse reads one joined landing: its builder, its rounds and its later
// failures. A landing outside the join keeps the sheet's counts and no checks.
func (r *Reader) analyse(ctx context.Context, ld *Landed, ci *ciReads) {
	sh := ld.Sheet
	ld.Builder = reviewsheet.Builder{Model: reviewsheet.ModelUnknown, Status: reviewsheet.StatusUnknown}
	for _, ev := range sh.Events {
		switch ev.Name {
		case reviewsheet.EventBuilder:
			ld.Builder = ev.Builder
		case reviewsheet.EventCapLanded:
			ld.CapLanded = true
			if ld.Builder.Model == reviewsheet.ModelUnknown && ev.Builder.Model != "" {
				ld.Builder = ev.Builder
			}
		case reviewsheet.EventTierMove:
			ld.TierMove = true
		}
	}
	ld.FullCheck = "read"
	if sh.Route == reviewsheet.RouteHand {
		ld.FullCheck = "unread"
	}
	ld.Rounds = Rounds{Count: len(sh.Rounds), LowerBound: sh.Route == reviewsheet.RouteHand}
	for _, rd := range sh.Rounds {
		if rd.Full && rd.Passed() {
			ld.FullRounds++
		}
	}
	if ld.Join != JoinMerge {
		ld.Rounds.Known, ld.Rounds.Why = false, "the landing is outside the join, so the lane's last head is not read"
		ld.CIWhy = ld.Why
		return
	}
	parents, err := r.parentsOf(ctx, ld.Row.Commit)
	if err != nil || len(parents) != 2 {
		ld.Rounds.Why, ld.CIWhy = "the merge's parents could not be read", "the merge's parents could not be read"
		return
	}
	ln, err := r.readLane(ctx, parents[0], parents[1])
	if err != nil {
		why := "the lane's commits could not be read: " + clean(err.Error())
		ld.Rounds.Why, ld.CIWhy = why, why
		return
	}
	j := &judge{r: r, ctx: ctx, ld: ld, sh: sh, ln: ln, ci: ci, ranges: map[string]map[string]bool{}}
	ld.Rounds = j.rounds()

	if ld.Row.Reverted != nil {
		ld.Checks = append(ld.Checks, Check{Kind: KindRevert, Name: "revert", Class: ClassPossible,
			Why: "a later commit on the default branch reverts the landing, which no review could be said to have missed"})
	}
	j.possibleIssues(parents)
	j.ciChecks(parents)
	for _, ev := range sh.Events {
		if ev.Name == reviewsheet.EventFullCheckFailed {
			ld.Checks = append(ld.Checks, j.fullCheck(ev))
		}
	}
	// the rounds that cured a failed CI run read so (set while classing), and
	// the fix-round count follows what the sheet shows
	ld.Rounds.Fix = 0
	for _, rd := range sh.Rounds {
		if rd.CauseShown == reviewsheet.CauseFix {
			ld.Rounds.Fix++
		}
	}
}

// rounds says how many rounds the lane had and whether the sheet knows it.
func (j *judge) rounds() Rounds {
	rs := Rounds{Count: len(j.sh.Rounds), LowerBound: j.sh.Route == reviewsheet.RouteHand, Known: true}
	for _, rd := range j.sh.Rounds {
		if rd.CauseShown == reviewsheet.CauseFix {
			rs.Fix++
		}
	}
	unknown := func(why string) Rounds { rs.Known, rs.Why, rs.Fix = false, why, 0; return rs }
	if j.sh.Unreadable > 0 {
		return unknown("a stored file of the sheet could not be read")
	}
	if j.sh.Route == reviewsheet.RouteLoop {
		seen := map[int]bool{}
		top := 0
		for _, rd := range j.sh.Rounds {
			if !rd.Hand() {
				seen[rd.Number] = true
				top = max(top, rd.Number)
			}
		}
		for n := 1; n <= top; n++ {
			if !seen[n] {
				return unknown(fmt.Sprintf("the loop's round %d has no record: its numbers have a gap", n))
			}
		}
	}
	// the last head reviewed before the records commit has a round, or the
	// rounds are unknown
	for i := len(j.ln.Commits) - 1; i >= 0; i-- {
		c := j.ln.Commits[i]
		if c.Records || j.hasCause(c.SHA, reviewsheet.CauseRecords) {
			continue
		}
		if !slices.ContainsFunc(j.sh.Rounds, func(rd *Round) bool { return rd.Head == c.SHA }) {
			return unknown("the landed head before the records commit has no round on the sheet")
		}
		break
	}
	return rs
}

func (j *judge) hasCause(head string, causes ...reviewsheet.Cause) bool {
	return slices.ContainsFunc(j.sh.Rounds, func(rd *Round) bool { return rd.Head == head && slices.Contains(causes, rd.Cause) })
}

// charge finds the round a failure on head h is charged to: a full round that
// passed h, or, for a records commit or a delta-reviewed head above one, the
// last full round that passed before it. "" for the reason when it is found.
func (j *judge) charge(h string) (*Round, string) {
	if !j.ln.in(h) {
		return nil, whyHeadNotLane
	}
	var at *Round
	for _, rd := range j.sh.Rounds {
		if rd.Head == h && rd.Full && rd.Passed() {
			at = rd
		}
	}
	if at == nil {
		below := j.ln.reach(h)
		bestIdx := -1
		for _, rd := range j.sh.Rounds {
			if !rd.Full || !rd.Passed() || rd.Head == h || !below[rd.Head] {
				continue
			}
			if i := j.ln.index[rd.Head]; i > bestIdx {
				at, bestIdx = rd, i
			}
		}
		if at == nil {
			for _, rd := range j.sh.Rounds {
				if rd.Full && rd.Passed() && !j.ln.in(rd.Head) {
					if !j.r.has(j.ctx, rd.Head) {
						return nil, whyChargedGone
					}
					return nil, whyChargedElsew
				}
			}
			return nil, whyNoFullRound
		}
		for _, c := range j.ln.between(at.Head, h) {
			if !c.Records && !j.hasCause(c.SHA, reviewsheet.CauseRecords, reviewsheet.CauseDelta) {
				return nil, whyUnreviewed
			}
		}
	}
	if !j.r.has(j.ctx, at.Head) {
		return nil, whyChargedGone
	}
	return at, ""
}

// rangeFiles is the files the lane's own commits changed up to the head a
// round read: what a merge of the default branch brought in is left out.
func (j *judge) rangeFiles(head string) (map[string]bool, error) {
	if s, ok := j.ranges[head]; ok {
		return s, nil
	}
	s, err := j.r.fileSet(j.ctx, j.ln, j.ln.between("", head))
	if err != nil {
		return nil, err
	}
	j.ranges[head] = s
	return s, nil
}

// touched says whether the lane's commits between the failing and the curing
// head changed a file in the charged round's own range.
func (j *judge) touched(charged *Round, failing, cure string) (bool, error) {
	rng, err := j.rangeFiles(charged.Head)
	if err != nil {
		return false, err
	}
	fix, err := j.r.fileSet(j.ctx, j.ln, j.ln.between(failing, cure))
	if err != nil {
		return false, err
	}
	for f := range fix {
		if rng[f] {
			return true, nil
		}
	}
	return false, nil
}

// verdict finishes a check whose round, cure and base are settled: confirmed
// when the cure touched the charged round's range.
func (j *judge) verdict(ck Check, charged *Round, cure string) Check {
	ok, err := j.touched(charged, ck.Head, cure)
	switch {
	case err != nil:
		ck.Class, ck.Why = ClassUnattributed, "the files the cure changed could not be read: "+clean(err.Error())
	case ok:
		ck.Class, ck.Why = ClassConfirmed, "the fix that cured it touched a file in the charged round's own range"
	default:
		ck.Class, ck.Why = ClassUnattributed, whyElsewhere
	}
	return ck
}

// markCIFix gives the round that cured a failed CI run the cause fix of a
// failed CI run, over the cause stored at its close.
func (j *judge) markCIFix(failing, cure string) {
	in := j.ln.between(failing, cure)
	for _, rd := range j.sh.Rounds {
		if rd.Head == cure {
			rd.CauseShown = reviewsheet.CauseCIFix
			return
		}
	}
	for _, rd := range j.sh.Rounds {
		if slices.ContainsFunc(in, func(c laneCommit) bool { return c.SHA == rd.Head }) {
			rd.CauseShown = reviewsheet.CauseCIFix
			return
		}
	}
}

// ciChecks reads the lane's pull-request CI runs and classes each failure.
func (j *judge) ciChecks(parents []string) {
	ld := j.ld
	if ld.Branch == "" {
		ld.CIWhy = "the pull request's branch is not known, so its runs are not asked for"
		return
	}
	got := landings.ReadCIRuns(j.ctx, j.r.Dir, j.r.Forge, landings.CIQuery{Branch: ld.Branch, Event: landings.EventPullRequest,
		Key: ld.Row.Commit, Keep: settled})
	if got.Why != "" {
		ld.CIWhy = got.Why
		return
	}
	ld.CIRead = true
	var runs []landings.CIRun
	for _, run := range got.Runs {
		if run.Event == landings.EventPullRequest && run.Branch == ld.Branch && j.ln.in(run.Head) {
			runs = append(runs, run)
		}
	}
	slices.SortFunc(runs, func(a, b landings.CIRun) int { return a.Created.Compare(b.Created) })
	for _, f := range runs {
		if failed(f.Conclusion) {
			ld.Checks = append(ld.Checks, j.classifyCI(f, runs, parents))
		}
	}
	mg, mgWhy := j.ci.mergeGroup(j.ctx)
	if ld.Row.PR != 0 && mgWhy != "" {
		ld.MergeGroupWhy = mgWhy
	}
	if mgWhy == "" && ld.Row.PR != 0 {
		tag := "/pr-" + strconv.Itoa(ld.Row.PR) + "-"
		for _, run := range mg {
			if failed(run.Conclusion) && strings.Contains(run.Branch, tag) {
				ld.Checks = append(ld.Checks, Check{Kind: KindMergeGroup, Name: run.Name, Head: run.Head,
					Class: ClassUnattributed, Why: whyMergeGroup})
			}
		}
	}
}

func (j *judge) classifyCI(f landings.CIRun, runs []landings.CIRun, parents []string) Check {
	ck := Check{Kind: KindCI, Name: f.Name, Head: f.Head, Class: ClassUnattributed}
	if j.ld.CapLanded {
		ck.Why = whyCap
		return ck
	}
	charged, why := j.charge(f.Head)
	if charged == nil {
		ck.Why = why
		return ck
	}
	ck.Round = charged.Label
	var cure *landings.CIRun
	for i := range runs {
		g := &runs[i]
		if g.Name == f.Name && g.Conclusion == "success" && g.Created.After(f.Created) {
			cure = g
			break
		}
	}
	if cure == nil {
		ck.Why = whyNoCure
		return ck
	}
	if cure.Head == f.Head {
		ck.Why = whyRerun
		return ck
	}
	ck.Cure = cure.Head
	if !j.ln.in(cure.Head) {
		ck.Why = whyNotInLane
		return ck
	}
	if !j.ln.descends(cure.Head, f.Head) {
		ck.Why = whyDescend
		return ck
	}
	j.markCIFix(f.Head, cure.Head)
	if slices.ContainsFunc(j.ln.between(f.Head, cure.Head), laneCommit.merge) {
		ck.Why = whyCureMerged
		return ck
	}
	base, why := j.base(f, runs, parents)
	ck.Base = base
	if why != "" {
		ck.Why = why
		return ck
	}
	return j.verdict(ck, charged, cure.Head)
}

// fullCheck classes the full check's failure the loop recorded: the head it
// failed on and the log it left, read for the check that failed.
func (j *judge) fullCheck(ev Event) Check {
	ck := Check{Kind: KindFullCheck, Name: checkName(ev.logRaw), Head: ev.Head, Class: ClassUnattributed}
	if j.ld.CapLanded {
		ck.Why = whyCap
		return ck
	}
	charged, why := j.charge(ev.Head)
	if charged == nil {
		ck.Why = why
		return ck
	}
	ck.Round = charged.Label
	cure := ""
	for _, rd := range j.sh.Rounds {
		if rd.At.Before(ev.At) || rd.Cause != reviewsheet.CauseFullCheckFix || rd.Head == ev.Head || !j.ln.in(rd.Head) ||
			!j.ln.descends(rd.Head, ev.Head) {
			continue
		}
		cure = rd.Head
		break
	}
	if cure == "" && j.ln.Second != ev.Head && j.ln.descends(j.ln.Second, ev.Head) {
		cure = j.ln.Second
	}
	if cure == "" {
		ck.Why = "no fix commit followed it: a re-run cured it, or nothing has"
		return ck
	}
	ck.Cure = cure
	return j.verdict(ck, charged, cure)
}

var makeErrRe = regexp.MustCompile(`make(?:\[[0-9]+\])?: \*\*\* \[(?:[^\]:]*:[0-9]+: )?([A-Za-z0-9_.-]{1,64})\] Error [0-9]+`)

// maxLogRead is the last of a preflight's log the reader looks at.
const maxLogRead = 512 << 10

// checkName reads which check a failed full check's log names: the make
// target of its last "Error" line. A log recorded relative to the checkout the
// loop ran in, one that is gone, or one that names nothing reads "unknown":
// the path is resolved only where the sheet kept it whole, and never guessed.
func checkName(path string) string {
	const unknown = "unknown"
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path || filepath.Base(path) != "preflight.log" {
		return unknown
	}
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return unknown
	}
	f, err := os.Open(path)
	if err != nil {
		return unknown
	}
	defer f.Close()
	off := max(fi.Size()-maxLogRead, 0)
	buf := make([]byte, min(fi.Size(), maxLogRead))
	n, err := f.ReadAt(buf, off)
	if n == 0 || (err != nil && n < len(buf)) {
		return unknown
	}
	all := makeErrRe.FindAllSubmatch(buf[:n], -1)
	// the sub-make a preflight runs its gates in ends the log with its own
	// wrappers; the check is the last target that is not one of them
	for i := len(all) - 1; i >= 0; i-- {
		if t := string(all[i][1]); t != "preflight" && t != "preflight-stages" && t != "preflight-records" {
			return clean(t)
		}
	}
	return unknown
}

// winCommit is one first-parent commit of the default branch the lane did not
// have, newest first.
type winCommit struct {
	SHA     string
	Arrival time.Time
	Known   bool
	When    time.Time
}

// baseWindow is the default branch's first-parent commits between the lane's
// first reviewed head and its last CI run, each with the time it arrived: the
// forge's merge time for its pull request, never the commit's own date.
type baseWindow struct {
	commits []winCommit
	why     string
}

func (j *judge) window(runs []landings.CIRun) *baseWindow {
	if j.win != nil {
		return j.win
	}
	w := &baseWindow{}
	j.win = w
	first := j.ln.First
	f0 := j.ln.Second
	if len(j.ln.Commits) > 0 {
		f0 = j.ln.Commits[0].SHA
	}
	for _, rd := range j.sh.Rounds {
		if j.ln.in(rd.Head) {
			f0 = rd.Head
			break
		}
	}
	var last time.Time
	for _, run := range runs {
		if run.Created.After(last) {
			last = run.Created
		}
	}
	out, err := j.r.git(j.ctx, maxFilesOut, "", "log", "--first-parent", "--format=%H%x1f%ct%x1f%s", first, "^"+f0, "--")
	if err != nil {
		w.why = "the default branch's history over the lane could not be read"
		return w
	}
	var nums []int
	type rec struct {
		sha  string
		when time.Time
		pr   int
	}
	var recs []rec
	for line := range strings.SplitSeq(out, "\n") {
		f := strings.SplitN(line, "\x1f", 3)
		if len(f) != 3 {
			continue
		}
		sec, _ := strconv.ParseInt(f[1], 10, 64)
		when := time.Unix(sec, 0).UTC()
		if when.After(last) {
			// arrival is never before the commit's own date, so a commit dated
			// after the last run arrived after every run
			continue
		}
		n := prFromSubject(f[2])
		recs = append(recs, rec{sha: f[0], when: when, pr: n})
		if n != 0 {
			nums = append(nums, n)
		}
	}
	facts := landings.PullRequests{Got: map[int]landings.PullRequest{}}
	if len(nums) > 0 {
		facts = landings.ReadPullRequests(j.ctx, j.r.Dir, j.r.Forge, nums)
		if facts.Why != "" || len(facts.Unread) > 0 {
			j.ci.notice("the pull-request facts over a lane's base window were not read whole, so some failures read unattributed for want of a merge time")
		}
	}
	for _, rc := range recs {
		wc := winCommit{SHA: rc.sha, When: rc.when}
		if pr, ok := facts.Got[rc.pr]; ok && rc.pr != 0 && pr.MergeCommit == rc.sha && !pr.MergedAt.IsZero() {
			wc.Arrival, wc.Known = pr.MergedAt, true
		}
		w.commits = append(w.commits, wc)
	}
	return w
}

// base derives the run's base: the last first-parent commit of the default
// branch whose arrival preceded the run's creation. It is confirmed-eligible
// only when that commit is in the failing head's history, and a base that
// needs an arrival not known (a direct push, an answer not read) is unknown.
func (j *judge) base(f landings.CIRun, runs []landings.CIRun, parents []string) (string, string) {
	w := j.window(runs)
	if w.why != "" {
		return "", w.why
	}
	for _, c := range w.commits {
		if !c.Known {
			return "", whyBaseUnknown
		}
		if c.Arrival.Before(f.Created) {
			if j.r.isAncestor(j.ctx, c.SHA, f.Head) {
				return c.SHA, ""
			}
			return c.SHA, whyBaseNotIn
		}
	}
	// every commit the lane did not have arrived after the run: the base is
	// below them, in the history of the lane's first reviewed head
	return "", ""
}

// possibleIssues reads the issues captured after the change merged whose
// location names a file the change touched, and which were not filed from the
// change's own review: each a possible escape, followed to the line where the
// change's diff covers it and shown as file-level where it does not.
func (j *judge) possibleIssues(parents []string) {
	issues, ok := j.ci.issueList(j.ctx)
	j.ld.IssuesRead = ok
	if !ok || len(issues) == 0 {
		return
	}
	files, err := j.r.changedFiles(j.ctx, parents[0], parents[1])
	if err != nil {
		return
	}
	for _, is := range issues {
		if is.FromReview || !is.Captured.After(j.ld.Row.When) {
			continue
		}
		file, line := splitFoundAt(is.FoundAt)
		if file == "" || !files[file] {
			continue
		}
		level := "file"
		if line > 0 {
			if rs, err := j.r.diffLines(j.ctx, parents[0], parents[1], file); err == nil {
				for _, r := range rs {
					if line >= r[0] && line <= r[1] {
						level = "line"
					}
				}
			}
		}
		j.ld.Checks = append(j.ld.Checks, Check{Kind: KindIssue, Name: clean(is.ID), Class: ClassPossible, Level: level,
			Why: "an issue captured after the change merged names " + level + " " + clean(is.FoundAt)})
	}
}

// splitFoundAt reads a found_at value: a path, or a path and a line.
func splitFoundAt(v string) (string, int) {
	path, line, has := strings.Cut(strings.TrimSpace(v), ":")
	if !has {
		return path, 0
	}
	n, err := strconv.Atoi(strings.SplitN(line, "-", 2)[0])
	if err != nil || n < 1 {
		return path, 0
	}
	return path, n
}
