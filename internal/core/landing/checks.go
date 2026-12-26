package landing

// checks.go holds land's reading of a pull request's checks, made ahead of an
// arming (iss-2612231314447367, dcn-2612250053234426). readChecks puts its
// question to the forge about one commit, the one an arming would pin, and
// returns a verdict with its reasons; only a reading whose Arms is true lets
// the caller go on. It stays outside the merge gate (DecideMerge) on purpose:
// the gate withdraws armings too, and folded in there, a running check would
// take one off. readChecks stays unexported for as long as land is all that
// calls it.

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// ChecksQuery is the one GraphQL read behind a reading. From the pull request it
// takes the head, the merge state, the review decision, the times it was opened
// and last changed, and what the base branch insists on. It takes the head's
// check runs and statuses, each marked with the workflow behind it and with
// whether this pull request requires it. It also takes the check suites of the
// commit to be armed: a workflow whose later job has not started leaves its
// suite open although every listed check is green. internal/ghcontract pins each
// field.
const ChecksQuery = `query($o:String!,$r:String!,$n:Int!,$h:GitObjectID!){repository(owner:$o,name:$r){pullRequest(number:$n){headRefOid mergeStateStatus reviewDecision createdAt updatedAt baseRef{refUpdateRule{requiredStatusCheckContexts} rules(first:50){nodes{type parameters{... on RequiredStatusChecksParameters{requiredStatusChecks{context}}}}}} statusCheckRollup{contexts(first:100){pageInfo{hasNextPage} nodes{... on CheckRun{name status conclusion databaseId isRequired(pullRequestNumber:$n) checkSuite{databaseId workflowRun{event workflow{id name}}}} ... on StatusContext{context state isRequired(pullRequestNumber:$n)}}}}} object(oid:$h){... on Commit{checkSuites(first:100){pageInfo{hasNextPage} nodes{status conclusion databaseId app{name} workflowRun{event workflow{id name}} checkRuns(first:1){totalCount}}}}}}}`

// checksArgs are the forge client's arguments for ChecksQuery on pull request
// n of the repository owner/name and the commit head. The owner and the name
// go as raw strings, but for gh's own placeholders, which it fills in only in
// a typed field (-F).
func checksArgs(owner, name, n, head string) []string {
	repo := "-f"
	if owner == "{owner}" {
		repo = "-F"
	}
	return []string{"api", "graphql", "-f", "query=" + ChecksQuery, repo, "o=" + owner, repo, "r=" + name, "-F", "n=" + n, "-f", "h=" + head}
}

// ChecksSettle is how long after a head is pushed, or its pull request last
// changes, a list of checks is not yet trusted to be whole.
const ChecksSettle = 3 * time.Minute

// ChecksState is what a reading of the checks found.
type ChecksState string

const (
	// ReadPassed: every check listed has passed, ChecksSettle after Since.
	ReadPassed ChecksState = "passed"
	// ReadNone: no check is listed, ChecksSettle after Since.
	ReadNone ChecksState = "none"
	// ReadHeld: a required check already keeps the pull request back on
	// the forge, which therefore will not merge over any of them.
	ReadHeld ChecksState = "held"
	// ReadEarly: what is listed says nothing against the merge, but not
	// for long enough (SettlesAt): a check may still appear.
	ReadEarly ChecksState = "early"
	// ReadRunning: something is still in progress or queued (Waiting).
	ReadRunning ChecksState = "running"
	// ReadFailed: a check failed (Failed), ChecksSettle after Since.
	ReadFailed ChecksState = "failed"
	// ReadUnreadable: the checks cannot be read (Why).
	ReadUnreadable ChecksState = "unreadable"
	// ReadUncomputed: the forge has not computed the merge state; ask again.
	ReadUncomputed ChecksState = "uncomputed"
	// ReadOtherHead: the forge described a different commit (Head).
	ReadOtherHead ChecksState = "other-head"
	// ReadConflict: the forge reports that the pull request conflicts with
	// its base (the merge state DIRTY).
	ReadConflict ChecksState = "conflict"
)

// ChecksAsk names the pull request and the head a reading is about.
type ChecksAsk struct {
	// Repo is "owner/name", or gh's "{owner}/{repo}" for the checkout's own.
	Repo string
	// PR is the pull request's number and Head the commit that is to be armed.
	PR, Head string
	// Since is when the head was pushed, as far as the caller knows; zero is
	// not known. With ForgeTimes, the later of it and the pull request's
	// creation and last change counts.
	Since      time.Time
	ForgeTimes bool
	// Now is the caller's clock.
	Now time.Time
}

// ChecksReading is one reading. Every name in it is the forge's, sanitised and
// bounded, with the forge's word for its state.
type ChecksReading struct {
	State ChecksState
	// Failed are the checks that failed, Waiting those that run or have not
	// begun, and NotBegun says one of Waiting has not begun.
	Failed, Waiting []string
	NotBegun        bool
	// FailedOptional are those of Failed that the forge lists as checks this
	// pull request does not require. A workflow with no check run is in
	// neither: nothing says whether it holds a required one.
	FailedOptional []string
	// FailedLetThrough names required checks whose failure no longer keeps
	// the pull request back, a later run of that name having satisfied the
	// forge.
	FailedLetThrough []string
	// Listed counts the checks the forge lists for the head.
	Listed int
	// SettlesAt is when the list counts as whole.
	SettlesAt time.Time
	// Head is the commit the forge described.
	Head string
	// Why says why the checks cannot be read, and Need what reading them
	// takes, "" where no right is missing.
	Why, Need string
	// Cut marks a list the forge sent only part of; another run of land
	// does not by itself complete it. OnceClean marks the case where
	// another run can still arm, after the forge reports the pull request
	// clean: only the checks were cut, not the suites, and the part read
	// holds a required check.
	Cut, OnceClean bool
	// Err is the forge client's own failure, where the read failed on it.
	Err error
}

// Arms reports whether the reading allows the merge to be armed.
func (r ChecksReading) Arms() bool {
	return r.State == ReadPassed || r.State == ReadNone || r.State == ReadHeld
}

// checksNeed is what a refused read of the checks takes.
const checksNeed = "where the forge refused the read, the account gh signs in with needs read access to checks and commit statuses (gh auth status names it)"

// checkKind is what one check's state comes to.
type checkKind int

const (
	checkPassed checkKind = iota
	checkRunning
	checkNotBegun
	// checkPending is a commit status that is pending, which does not say
	// whether it has begun.
	checkPending
	checkFailed
)

// checkLine is one check as read: its name and the forge's word for its
// state, sanitised and bounded, and what that comes to.
type checkLine struct {
	name, word string
	kind       checkKind
	required   bool
}

// label is the check as a report names it.
func (l checkLine) label() string { return l.name + " (" + l.word + ")" }

// checkText is a name the forge gives, sanitised to hold to one line and
// bounded, or otherwise.
func checkText(name, otherwise string) string {
	name = strings.TrimSpace(termsafe.SanitizeLine(name))
	if r := []rune(name); len(r) > maxCheckName {
		name = string(r[:maxCheckName])
	}
	if name == "" {
		return otherwise
	}
	return name
}

// checkWord is a state or a conclusion the forge gives, as a report says it.
func checkWord(word string) string {
	return checkText(strings.ToLower(strings.ReplaceAll(word, "_", " ")), "no state")
}

// readCheck reads one entry of a head's list: a check run by its status and
// conclusion, or a commit status by its state.
func readCheck(c checkContext) checkLine {
	l := checkLine{required: c.IsRequired}
	name, word := c.Name, c.Status
	switch {
	case c.Context != "" || c.State != "":
		name, word = c.Context, c.State
		switch c.State {
		case "SUCCESS":
			l.kind = checkPassed
		case "PENDING":
			l.kind = checkPending
		case "EXPECTED":
			l.kind = checkNotBegun
		default:
			l.kind = checkFailed
		}
	case c.Status == "IN_PROGRESS":
		l.kind = checkRunning
	case c.Status != "COMPLETED":
		l.kind = checkNotBegun
	default:
		word = c.Conclusion
		if word == "" {
			word = "no conclusion"
		}
		l.kind = checkFailed
		if passingConclusions[c.Conclusion] {
			l.kind = checkPassed
		}
	}
	l.name, l.word = checkText(name, "an unnamed check"), checkWord(word)
	return l
}

// workflowRef is a workflow run as the forge gives the one behind a suite: the
// event that started it and its workflow.
type workflowRef struct {
	Event    string `json:"event"`
	Workflow *struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"workflow"`
}

// id is the workflow's id, "" where no workflow stands behind.
func (w *workflowRef) id() string {
	if w == nil || w.Workflow == nil {
		return ""
	}
	return w.Workflow.ID
}

// runKey is what a run shares with one that took its place: the workflow, the
// event that started it and, for a check run, its name.
type runKey struct{ workflow, event, name string }

// key is the runKey of a run of this workflow named name. ok is false where no
// workflow stands behind or the forge names no event, and then no run is taken
// to have been replaced.
func (w *workflowRef) key(name string) (k runKey, ok bool) {
	if w.id() == "" || w.Event == "" {
		return runKey{}, false
	}
	return runKey{w.id(), w.Event, name}, true
}

// checkSuite is one of a head's check suites.
type checkSuite struct {
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	DatabaseID int64  `json:"databaseId"`
	App        *struct {
		Name string `json:"name"`
	} `json:"app"`
	WorkflowRun *workflowRef `json:"workflowRun"`
	CheckRuns   *struct {
		TotalCount int `json:"totalCount"`
	} `json:"checkRuns"`
}

// pageMore is a connection's page: whether the forge holds more than it sent.
type pageMore struct {
	HasNextPage bool `json:"hasNextPage"`
}

// baseBranch is what ChecksQuery reads of the base branch: the checks its
// branch protection and its rulesets require.
type baseBranch struct {
	RefUpdateRule *struct {
		RequiredStatusCheckContexts []string `json:"requiredStatusCheckContexts"`
	} `json:"refUpdateRule"`
	Rules *struct {
		Nodes []*struct {
			Type       string `json:"type"`
			Parameters *struct {
				RequiredStatusChecks []*struct {
					Context string `json:"context"`
				} `json:"requiredStatusChecks"`
			} `json:"parameters"`
		} `json:"nodes"`
	} `json:"rules"`
}

// requiredChecks are the names of the checks the base branch requires, as the
// forge spells them, by its branch protection and its rulesets together (the
// two lists can differ). A base with no branch protection has no
// refUpdateRule. What the answer does not give names no check.
func (b *baseBranch) requiredChecks() (names []string) {
	if b == nil {
		return nil
	}
	if p := b.RefUpdateRule; p != nil {
		names = append(names, p.RequiredStatusCheckContexts...)
	}
	if b.Rules == nil {
		return names
	}
	for _, rule := range b.Rules.Nodes {
		if rule == nil || rule.Type != "REQUIRED_STATUS_CHECKS" || rule.Parameters == nil {
			continue
		}
		for _, c := range rule.Parameters.RequiredStatusChecks {
			if c != nil {
				names = append(names, c.Context)
			}
		}
	}
	return names
}

// checksAnswer is the forge's answer to ChecksQuery.
type checksAnswer struct {
	Data struct {
		Repository *struct {
			PullRequest *struct {
				HeadRefOid        string      `json:"headRefOid"`
				MergeStateStatus  string      `json:"mergeStateStatus"`
				ReviewDecision    string      `json:"reviewDecision"`
				CreatedAt         string      `json:"createdAt"`
				UpdatedAt         string      `json:"updatedAt"`
				BaseRef           *baseBranch `json:"baseRef"`
				StatusCheckRollup *struct {
					Contexts *struct {
						PageInfo *pageMore      `json:"pageInfo"`
						Nodes    []checkContext `json:"nodes"`
					} `json:"contexts"`
				} `json:"statusCheckRollup"`
			} `json:"pullRequest"`
			Object *struct {
				CheckSuites *struct {
					PageInfo *pageMore     `json:"pageInfo"`
					Nodes    []*checkSuite `json:"nodes"`
				} `json:"checkSuites"`
			} `json:"object"`
		} `json:"repository"`
	} `json:"data"`
	Errors []json.RawMessage `json:"errors"`
}

// readChecks asks the forge about ask's head and judges the answer. Where the
// answer cannot be read whole, the reading says so and does not arm.
func readChecks(forge ForgeCall, ask ChecksAsk) ChecksReading {
	unreadable := func(why, need string) ChecksReading {
		return ChecksReading{State: ReadUnreadable, Why: why, Need: need}
	}
	owner, name, ok := splitRepo(ask.Repo)
	if ask.Repo == "{owner}/{repo}" {
		owner, name, ok = "{owner}", "{repo}", true
	}
	if !ok {
		return unreadable("the repository is not named as owner/name", "")
	}
	out, err := forge(checksArgs(owner, name, ask.PR, ask.Head)...)
	if err != nil {
		r := unreadable(forgeWhy(err), checksNeed)
		r.Err = err
		return r
	}
	var a checksAnswer
	switch {
	case json.Unmarshal([]byte(out), &a) != nil:
		return unreadable("the forge's answer does not parse", "")
	case len(a.Errors) > 0:
		return unreadable("the forge answered with errors: "+forgeErrorText(a.Errors), checksNeed)
	case a.Data.Repository == nil || a.Data.Repository.PullRequest == nil:
		return unreadable("the forge reports no pull request #"+ask.PR, "")
	}
	pr := a.Data.Repository.PullRequest
	if pr.HeadRefOid != "" && pr.HeadRefOid != ask.Head {
		return ChecksReading{State: ReadOtherHead, Head: checkText(pr.HeadRefOid, "")}
	}
	missing := func(field string) ChecksReading { return unreadable("the forge's answer gives no "+field, "") }
	switch {
	case pr.HeadRefOid == "":
		return missing("headRefOid")
	case pr.MergeStateStatus == "":
		return missing("mergeStateStatus")
	}
	since := ask.Since
	if ask.ForgeTimes {
		for _, f := range []struct{ field, at string }{{"createdAt", pr.CreatedAt}, {"updatedAt", pr.UpdatedAt}} {
			t, err := time.Parse(time.RFC3339, f.at)
			if err != nil {
				return missing(f.field + " that is a time")
			}
			if t.After(since) {
				since = t
			}
		}
	}

	var contexts []checkContext
	moreChecks := false
	if ru := pr.StatusCheckRollup; ru != nil {
		if ru.Contexts == nil || ru.Contexts.PageInfo == nil {
			return missing("list of checks")
		}
		contexts, moreChecks = ru.Contexts.Nodes, ru.Contexts.PageInfo.HasNextPage
	}
	obj := a.Data.Repository.Object
	if obj == nil || obj.CheckSuites == nil || obj.CheckSuites.PageInfo == nil {
		return missing("check suites for the head")
	}
	suites := obj.CheckSuites.Nodes
	for _, s := range suites {
		if s == nil || s.Status == "" || s.CheckRuns == nil {
			return missing("status or check run count for a check suite")
		}
	}

	r := ChecksReading{Head: ask.Head, SettlesAt: since.Add(ChecksSettle)}
	required, requiredUnpassed := false, false
	add := func(l checkLine) {
		r.Listed++
		switch l.kind {
		case checkFailed:
			r.Failed = append(r.Failed, l.label())
		case checkPending:
			r.Waiting = append(r.Waiting, l.name+" ("+l.word+", a plain status, which does not say whether it has begun)")
		case checkRunning:
			r.Waiting = append(r.Waiting, l.label())
		case checkNotBegun:
			r.Waiting = append(r.Waiting, l.label())
			r.NotBegun = true
		}
	}
	// Only a later success replaces a failed or cancelled run, and it must
	// come from the same workflow and event under the same check name, in a
	// suite created afterwards. Events differ in what they test (a push run
	// the branch by itself, a pull-request run the merged result), so a
	// success under one proves nothing about the other. A skipped or neutral
	// run tested nothing. Jobs inside one suite can share a name, so a
	// sibling replaces nothing either.
	newest := map[runKey]checkContext{}
	for _, c := range contexts {
		if c.CheckSuite == nil {
			continue
		}
		if k, ok := c.CheckSuite.WorkflowRun.key(c.Name); ok && c.DatabaseID > newest[k].DatabaseID {
			newest[k] = c
		}
	}
	// The newest run of each name that ended in a way the forge lets through,
	// which a skipped or neutral run does too. A required check that run is
	// newer than is no longer what holds the pull request, whatever the
	// run's event. Whether it was replaced is judged apart, and more
	// strictly, so it is still named.
	letThrough := map[string]int64{}
	for _, c := range contexts {
		if c.Name != "" && passingConclusions[c.Conclusion] {
			letThrough[c.Name] = max(letThrough[c.Name], c.DatabaseID)
		}
	}
	replaced := false
	named := map[int64]bool{} // suites with a run already named as waiting
	listed := map[string]bool{}
	for _, c := range contexts {
		l := readCheck(c)
		required = required || l.required
		listed[cmp.Or(c.Context, c.Name)] = true
		if c.CheckSuite != nil {
			if k, ok := c.CheckSuite.WorkflowRun.key(c.Name); ok && l.kind == checkFailed {
				if n := newest[k]; n.Conclusion == "SUCCESS" && n.CheckSuite.DatabaseID > c.CheckSuite.DatabaseID {
					replaced = true
					continue
				}
			}
			if l.kind == checkRunning || l.kind == checkNotBegun {
				named[c.CheckSuite.DatabaseID] = true
			}
		}
		requiredUnpassed = requiredUnpassed || (l.required && l.kind != checkPassed && letThrough[c.Name] <= c.DatabaseID)
		add(l)
		switch {
		case l.kind != checkFailed:
		case !l.required:
			r.FailedOptional = append(r.FailedOptional, l.label())
		case letThrough[c.Name] > c.DatabaseID:
			r.FailedLetThrough = append(r.FailedLetThrough, l.label())
		}
	}

	newestSuite := map[runKey]*checkSuite{}
	for _, s := range suites {
		if k, ok := s.WorkflowRun.key(""); ok && (newestSuite[k] == nil || s.DatabaseID > newestSuite[k].DatabaseID) {
			newestSuite[k] = s
		}
	}
	for _, s := range suites {
		// Some apps open a suite on each pull request and then run nothing
		// in it. A suite is counted only if it has a workflow or at least
		// one run.
		wf := s.WorkflowRun.id()
		if wf == "" && s.CheckRuns.TotalCount == 0 {
			continue
		}
		title := ""
		if wf != "" {
			title = s.WorkflowRun.Workflow.Name
		} else if s.App != nil {
			title = s.App.Name
		}
		l := checkLine{name: checkText(title, "a check suite")}
		switch {
		case s.Status != "COMPLETED":
			if named[s.DatabaseID] {
				continue
			}
			l.word, l.kind = checkWord(s.Status), checkNotBegun
			if s.Status == "IN_PROGRESS" {
				l.kind = checkRunning
			}
		case wf != "" && s.CheckRuns.TotalCount == 0 && !passingConclusions[s.Conclusion]:
			// Ended with no check run to list: a workflow that could not
			// start, or one waiting for a person's approval. A newer suite
			// of the same workflow and event that ended SUCCESS took its
			// place.
			if k, ok := s.WorkflowRun.key(""); ok {
				if n := newestSuite[k]; n.DatabaseID > s.DatabaseID && n.Conclusion == "SUCCESS" {
					replaced = true
					continue
				}
			}
			l.word, l.kind = checkWord(s.Conclusion), checkFailed
		default:
			continue
		}
		add(l)
	}

	// A required check that already keeps the pull request back makes arming
	// safe, since the forge will not merge until it passes. An outstanding
	// review must not be counted as that: the approval by itself would then
	// let the merge go ahead over a failed check.
	reviewMissing := pr.ReviewDecision == "REVIEW_REQUIRED" || pr.ReviewDecision == "CHANGES_REQUESTED"
	mergeable := slices.Contains([]string{"CLEAN", "UNSTABLE", "HAS_HOOKS"}, pr.MergeStateStatus)
	settled := !ask.Now.Before(r.SettlesAt)
	cutSuites := obj.CheckSuites.PageInfo.HasNextPage
	held := requiredUnpassed && !mergeable
	// So does a required check that has yet to appear on the head. From a
	// partial list nobody can tell which ones are absent.
	unlisted := !moreChecks && slices.ContainsFunc(pr.BaseRef.requiredChecks(), func(name string) bool { return name != "" && !listed[name] })
	// BLOCKED alone proves nothing about checks: conversations left open and
	// other matters produce it too. BEHIND counts here as well, since the
	// forge can report it while a required check is still to appear.
	if pr.MergeStateStatus == "BLOCKED" || pr.MergeStateStatus == "BEHIND" {
		held = held || unlisted
	}
	switch {
	case pr.MergeStateStatus == "DIRTY":
		r.State = ReadConflict
	case pr.MergeStateStatus == "UNKNOWN":
		r.State = ReadUncomputed
	case !reviewMissing && held:
		r.State = ReadHeld
	case len(r.Failed) > 0 && settled:
		r.State = ReadFailed
	// Beyond the first 100 a failed check can hide: BLOCKED and BEHIND say
	// nothing of it.
	case moreChecks && !(required && (pr.MergeStateStatus == "CLEAN" || pr.MergeStateStatus == "HAS_HOOKS")):
		r.State, r.Cut, r.Why = ReadUnreadable, true, "the forge has checks past the first 100, and land relies on such a partial list only if it includes a required check while the merge state reads CLEAN or HAS_HOOKS"
		r.OnceClean = required && !cutSuites
	case cutSuites:
		r.State, r.Cut, r.Why = ReadUnreadable, true, "the forge lists more check suites than the first 100"
	case len(r.Waiting) > 0:
		r.State = ReadRunning
	// The forge goes on reporting UNSTABLE for a run that was
	// replaced, so that explains it.
	case pr.MergeStateStatus == "UNSTABLE" && len(r.Failed) == 0 && !replaced:
		r.State, r.Why, r.Need = ReadUnreadable, "the forge reports the merge state UNSTABLE and lists no check that explains it",
			"an account that may not read checks is shown none (gh auth status names the one gh signs in with)"
	case !settled:
		r.State = ReadEarly
	case r.Listed == 0:
		r.State = ReadNone
	default:
		r.State = ReadPassed
	}
	return r
}

// namedChecks joins checks for a report, at most maxHeldChecks of them named.
func namedChecks(checks []string) string {
	shown := checks[:min(len(checks), maxHeldChecks)]
	text := strings.Join(shown, ", ")
	if more := len(checks) - len(shown); more > 0 {
		text += fmt.Sprintf(", and %d more", more)
	}
	return text
}

// notArmed says why land armed nothing on a reading that does not arm, and
// what to do next.
func (r ChecksReading) notArmed() string {
	const (
		again = "run abcd land again"
		// Agents are the usual readers, so wherever the flag is mentioned
		// the text also says it is the person's.
		person = "overriding this is for the person alone, with abcd land --ignore-checks"
	)
	switch r.State {
	case ReadFailed:
		text := "nothing was armed, since a check failed: " + namedChecks(r.Failed)
		if len(r.Waiting) > 0 {
			text += "; still running or not begun: " + namedChecks(r.Waiting)
		}
		return text + "; repair what failed, or take it off pull requests, then " + again + "; " + person
	case ReadRunning:
		text := "nothing was armed, since these checks are not finished: " + namedChecks(r.Waiting)
		if len(r.Failed) > 0 {
			text += "; failed so far: " + namedChecks(r.Failed)
		}
		if r.NotBegun {
			text += "; for one that has not begun, look for its runner or approve its run"
		}
		return text + "; " + again + " once they have finished"
	case ReadEarly:
		found := "no check is listed on this head yet"
		switch {
		case len(r.Failed) > 0:
			found = "a check failed (" + namedChecks(r.Failed) + "), and a newer run may still replace it"
		case r.Listed > 0:
			found = "every listed check has passed"
		}
		return fmt.Sprintf("nothing was armed: %s, and the push or the pull request's last change is less than %d minutes old, so checks may still appear; %s after %s",
			found, int(ChecksSettle/time.Minute), again, ceilMinute(r.SettlesAt).UTC().Format("15:04 UTC"))
	case ReadUncomputed:
		return "nothing was armed: the forge has not computed the merge state yet; " + again
	}
	text := "nothing was armed: the checks cannot be read: " + r.Why
	if r.Need != "" {
		text += "; " + r.Need
	}
	if r.Cut {
		if r.OnceClean {
			text += "; after the forge reports the pull request clean, run abcd land once more"
		}
		return text + "; " + person
	}
	return text + "; " + again
}

// passedOver is what arming on a reading that does not arm passes over: each
// check by name, and where the list is not to be trusted, why.
func (r ChecksReading) passedOver() []string {
	over := append(slices.Clone(r.Failed), r.Waiting...)
	switch r.State {
	case ReadEarly:
		over = append(over, "the wait for checks that may still appear")
	case ReadUncomputed:
		over = append(over, "a merge state the forge has not computed")
	case ReadUnreadable:
		over = append(over, "checks that cannot be read: "+r.Why)
	}
	return over
}

// checksBeforeArming is land's look at the checks before it makes an arming.
// arm says to go on, with note to add to the step's reason; otherwise the step
// is added, its note reason and why nothing was armed. pushedAt is when this
// run's push moved the branch, zero when it moved nothing. --ignore-checks
// arms whatever the reading says of the checks, naming what it passed over,
// but never a head the forge does not report, nor a pull request it shows in
// conflict.
func checksBeforeArming(res *Result, o Options, dir, nameWithOwner, n, reason string, pushedAt time.Time) (arm bool, note string, err error) {
	ask := func(args ...string) (string, error) { return o.Forge(dir, args...) }
	var r ChecksReading
	var waited time.Duration
	for {
		r = readChecks(ask, ChecksAsk{Repo: nameWithOwner, PR: n, Head: res.Head, Since: pushedAt, ForgeTimes: true, Now: now()})
		if r.State != ReadUncomputed || o.IgnoreChecks || waited >= headWaitCap {
			break
		}
		o.Sleep(headWaitInterval)
		waited += headWaitInterval
	}
	switch {
	case errors.Is(r.Err, ErrNoForgeClient):
		return false, "", noForgeClient()
	case r.State == ReadOtherHead:
		return false, "", refuse(fmt.Sprintf("pull request #%s's head on the forge is %s, not %s, the head land gated, so nothing is armed", n, short(r.Head), short(res.Head)),
			"bring the branch to the commit you mean to merge, or wait for the forge to see the push, then run abcd land again")
	case r.State == ReadConflict:
		return false, "", conflictRefusal(res, n)
	case r.State == ReadNone:
		note = "; land saw no check on this head"
	case r.State == ReadHeld:
		if len(r.FailedOptional) > 0 {
			note = "; failed, but not required: " + namedChecks(r.FailedOptional)
		}
		if len(r.FailedLetThrough) > 0 {
			note += "; failed, though a later run satisfied the forge: " + namedChecks(r.FailedLetThrough)
		}
	case r.Arms():
	case o.IgnoreChecks:
		res.PassedOver = r.passedOver()
		note = "; --ignore-checks passed over: " + strings.Join(res.PassedOver, ", ")
	default:
		res.add("enqueue", StatusStopped, reason+"; "+r.notArmed(), "")
		return false, "", nil
	}
	// The asking again took time: a stop set meanwhile still holds.
	if waited > 0 {
		if err := stopHold(res, o); err != nil {
			return false, "", err
		}
	}
	return true, note, nil
}
