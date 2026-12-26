package autonomy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// ForgeDeadline bounds the away check's one pull-request listing
// (adr-2610181003541997): past it the check judges from disk alone.
const ForgeDeadline = 10 * time.Second

// prListLimit is how many open pull requests the listing asks for.
const prListLimit = 200

// prListFields are the fields the listing reads, each among those
// internal/ghcontract pins for `gh pr list --json`.
var prListFields = []string{
	"number", "headRefName", "headRefOid", "baseRefName", "author", "body",
	"mergeStateStatus", "reviewDecision", "statusCheckRollup", "isCrossRepository",
	"isDraft", "autoMergeRequest",
}

// Forge runs the forge client (`gh`) with args from dir, bound to ctx, and
// returns its stdout: landing.GHContext, or a test's fake.
type Forge func(ctx context.Context, dir string, args ...string) (string, error)

// pullRequest is one open pull request as the listing reads it.
type pullRequest struct {
	Number            int    `json:"number"`
	HeadRefName       string `json:"headRefName"`
	HeadRefOid        string `json:"headRefOid"`
	BaseRefName       string `json:"baseRefName"`
	Body              string `json:"body"`
	MergeStateStatus  string `json:"mergeStateStatus"`
	ReviewDecision    string `json:"reviewDecision"`
	IsCrossRepository bool   `json:"isCrossRepository"`
	Author            struct {
		Login string `json:"login"`
	} `json:"author"`
	StatusCheckRollup []checkEntry `json:"statusCheckRollup"`
	IsDraft           bool         `json:"isDraft"`
	// AutoMergeRequest is null until auto-merge is armed, and cleared again
	// as the pull request enters the merge queue.
	AutoMergeRequest json.RawMessage `json:"autoMergeRequest"`
}

// armed reports whether the listing shows auto-merge armed on p.
func (p pullRequest) armed() bool { return rawSet(p.AutoMergeRequest) }

// rawSet reports whether a JSON value is present and not null.
func rawSet(v json.RawMessage) bool {
	t := strings.TrimSpace(string(v))
	return t != "" && t != "null"
}

// checkEntry is one entry of a check rollup: a check run (status and
// conclusion, named by its workflow and name) or a commit status (state,
// named by its context). StartedAt is when the run began and CompletedAt when
// it finished, each the zero instant until it happens; for a commit status
// the forge client prints its creation time as StartedAt and no completion.
type checkEntry struct {
	Name         string `json:"name"`
	WorkflowName string `json:"workflowName"`
	Context      string `json:"context"`
	Status       string `json:"status"`
	Conclusion   string `json:"conclusion"`
	State        string `json:"state"`
	StartedAt    string `json:"startedAt"`
	CompletedAt  string `json:"completedAt"`
}

// checkKey is the check an entry is one run of: the workflow and name of a
// check run, or the context of a commit status. ok is false for an entry
// that names no check, which is never taken for another's run.
func (c checkEntry) checkKey() (key string, ok bool) {
	if c.Context != "" {
		return "status\x00" + c.Context, true
	}
	if c.Name != "" {
		return "run\x00" + c.WorkflowName + "\x00" + c.Name, true
	}
	return "", false
}

// instant reads one of the forge's times; ok is false for an absent,
// unreadable or zero one, which is a moment that has not happened.
func instant(v string) (at time.Time, ok bool) {
	at, err := time.Parse(time.RFC3339, v)
	if err != nil || at.IsZero() {
		return time.Time{}, false
	}
	return at, true
}

// started is when the run began; started is false for a run not started yet.
func (c checkEntry) started() (at time.Time, started bool) { return instant(c.StartedAt) }

// finished is when the run ended; finished is false for one still going or
// one whose end the forge did not say. A commit status is one moment, so it
// ends as it starts: the forge's rollup lists only a context's latest status,
// and a status newer than another replaces it.
func (c checkEntry) finished() (at time.Time, finished bool) {
	if c.Context != "" {
		return c.started()
	}
	return instant(c.CompletedAt)
}

// ordered is the instant a run is placed at among its check's runs: when it
// started, or, for a finished check run the forge gave no start (one
// cancelled while queued), when it finished. ok is false for a run with
// neither, which can be set aside by nothing and sets nothing aside.
func (c checkEntry) ordered() (at time.Time, ok bool) {
	if at, ok := c.started(); ok {
		return at, true
	}
	if c.Context != "" {
		return time.Time{}, false
	}
	return instant(c.CompletedAt)
}

// waiting reports a check run the forge has queued and not yet started: a
// status other than COMPLETED, no start and no conclusion. It is read as a
// rerun that will follow every finished run sharing its workflow and name, so
// it sets those aside; a same-named run that is in fact another queued leg,
// not a rerun, is read that way too. An entry with no status at all says
// nothing about being queued and is not waiting.
func (c checkEntry) waiting() bool {
	if c.Context != "" || c.Status == "" {
		return false
	}
	if _, started := c.started(); started {
		return false
	}
	return c.Conclusion == "" && !strings.EqualFold(c.Status, "COMPLETED")
}

// newestRuns is the rollup with every superseded run left out
// (iss-2611270325497482). The rollup keeps each run of a check, so a failure
// that was rerun and passed sits beside its success; the forge's merge gate
// judges a check by its newest run, and so does this. A run is superseded
// only when it had finished by the time another run of the same check
// started, or when another is waiting to start. Runs whose windows overlap
// are concurrent, not a run and its rerun (matrix legs sharing a display
// name, or one workflow run for push and for pull_request), and are all
// judged; so are runs that cannot be ordered (two at one instant, one whose
// end is unknown, a finished one with no time at all).
func newestRuns(rollup []checkEntry) []checkEntry {
	kept := make([]checkEntry, 0, len(rollup))
	for i, c := range rollup {
		if !superseded(rollup, i) {
			kept = append(kept, c)
		}
	}
	return kept
}

// superseded reports whether rollup[i] has finished and another run of its
// check is waiting to start, or started after rollup[i] was placed and no
// earlier than it finished.
func superseded(rollup []checkEntry, i int) bool {
	c := rollup[i]
	key, ok := c.checkKey()
	if !ok {
		return false
	}
	at, placed := c.ordered()
	end, finished := c.finished()
	if !placed || !finished {
		return false
	}
	for j, n := range rollup {
		if j == i {
			continue
		}
		if k, ok := n.checkKey(); !ok || k != key {
			continue
		}
		if n.waiting() {
			return true
		}
		if next, ok := n.ordered(); ok && next.After(at) && !next.Before(end) {
			return true
		}
	}
	return false
}

// checksState is what a pull request's checks say as a whole.
type checksState int

const (
	checksNone checksState = iota
	checksPassing
	checksPending
	checksFailing
)

// checks reads the rollup by each check's newest run: failing when any such
// run failed, else pending when any has not finished, else passing when there
// is any entry at all.
func (p pullRequest) checks() checksState {
	if len(p.StatusCheckRollup) == 0 {
		return checksNone
	}
	pending := false
	for _, c := range newestRuns(p.StatusCheckRollup) {
		switch strings.ToUpper(c.Conclusion) {
		case "FAILURE", "CANCELLED", "TIMED_OUT", "ACTION_REQUIRED", "STARTUP_FAILURE":
			return checksFailing
		}
		switch strings.ToUpper(c.State) {
		case "FAILURE", "ERROR":
			return checksFailing
		case "PENDING", "EXPECTED":
			pending = true
		}
		if c.Status != "" && !strings.EqualFold(c.Status, "COMPLETED") {
			pending = true
		}
	}
	if pending {
		return checksPending
	}
	return checksPassing
}

// listing is a check's one listing of the open pull requests, or why they
// were not read.
type listing struct {
	read   bool
	unread string
	prs    []pullRequest
	// mine is whether every listed pull request is the person's (a listing
	// by `--author @me`, made when the person's forge name is not known).
	mine bool
	// truncated is a listing that returned exactly prListLimit pull
	// requests, so more may be open than it shows: a pull request it does
	// not show is unknown, never absent.
	truncated bool
}

// listOpen makes the listing under deadline: every open pull request when the
// person's forge name is known, so another person's can be told apart, else
// only theirs (`--author @me`).
func listOpen(ctx context.Context, forge Forge, dir, person string, deadline time.Duration) listing {
	ctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	args := []string{"pr", "list", "--state", "open", "--limit", strconv.Itoa(prListLimit), "--json", strings.Join(prListFields, ",")}
	mine := person == ""
	if mine {
		args = append(args, "--author", "@me")
	}
	out, err := forge(ctx, dir, args...)
	if why := forgeFailure(ctx, err, deadline); why != "" {
		return listing{unread: why}
	}
	var prs []pullRequest
	if err := json.Unmarshal([]byte(out), &prs); err != nil {
		return listing{unread: "the forge's listing of the pull requests does not parse"}
	}
	return listing{read: true, prs: prs, mine: mine, truncated: len(prs) >= prListLimit}
}

// byHead is the open pull request whose head is branch in this repository
// (a fork's pull request whose branch shares the name is not it), preferring
// the person's own.
func (l listing) byHead(branch, person string) (pullRequest, bool) {
	var found pullRequest
	ok := false
	for _, p := range l.prs {
		if p.IsCrossRepository || p.HeadRefName != branch {
			continue
		}
		if l.authoredBy(p, person) {
			return p, true
		}
		if !ok {
			found, ok = p, true
		}
	}
	return found, ok
}

// authoredBy reports whether p is the person's.
func (l listing) authoredBy(p pullRequest, person string) bool {
	return l.mine || strings.EqualFold(p.Author.Login, person)
}

// RulesetDeadline bounds each forge read that decides whether a merge queue
// keeps a behind pull request current (iss-2610311339274372): the default
// branch's live rules, and its armed or queued pull requests. Both run inside
// the stop check's own budget, after the listing.
const RulesetDeadline = 3 * time.Second

// maxRulesListed is the page of effective rules the rules read asks for, the
// forge's maximum: a full page with no merge queue on it cannot say there is
// none past it.
const maxRulesListed = 100

// rulesBranchRe is a default branch name that can stand in a forge API path
// as it is.
var rulesBranchRe = regexp.MustCompile(`^[A-Za-z0-9._-]+(?:/[A-Za-z0-9._-]+)*$`)

// queueRule is what the forge's live rules for the default branch say of a
// merge queue: queue when they declare one, and unread naming why they were
// not read whole ("" when they were read and declare none).
type queueRule struct {
	queue  bool
	unread string
}

// readQueueRule reads the default branch's effective rules from the forge
// under deadline (`GET /repos/{owner}/{repo}/rules/branches/{branch}`, the
// rules of every active ruleset that targets it; the forge client fills the
// owner and name from the repository it lists the pull requests of) and
// reports whether one is a merge queue. Never the in-tree mirror under
// .abcd/work/rulesets/, which can lag the forge: the live rules are what the
// queue runs by. Anything short of a whole answer reads as no queue, with why.
func readQueueRule(ctx context.Context, forge Forge, dir, branch string, deadline time.Duration) queueRule {
	if !rulesBranchRe.MatchString(branch) || strings.Contains(branch, "..") {
		return queueRule{unread: "the default branch's name cannot stand in a forge request"}
	}
	ctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	out, err := forge(ctx, dir, "api", "repos/{owner}/{repo}/rules/branches/"+branch+"?per_page="+strconv.Itoa(maxRulesListed))
	if why := forgeFailure(ctx, err, deadline); why != "" {
		return queueRule{unread: why}
	}
	var rules []struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal([]byte(out), &rules); err != nil {
		return queueRule{unread: "the forge's answer does not parse as a list of rules"}
	}
	for _, r := range rules {
		if r.Type == "merge_queue" {
			return queueRule{queue: true}
		}
	}
	if len(rules) >= maxRulesListed {
		return queueRule{unread: fmt.Sprintf("the forge listed %d rules, its page, and no merge queue among them", len(rules))}
	}
	return queueRule{}
}

// armedSet is the open pull requests into the default branch that are armed
// or queued, by number, as the forge's GraphQL listing reads them; complete
// when the listing showed them all, and why it was not read otherwise. Each
// one's head commit and branch are kept for land's stacked check
// (stackedOnArmed), its head "" when the listing named none land could read.
type armedSet struct {
	armed    map[int]bool
	heads    map[int]string
	names    map[int]string
	inQueue  map[int]bool
	order    []int
	complete bool
	unread   string
}

// readArmedInto lists, under deadline, one page of the open pull requests
// into base with whether each is armed or queued: the release hold's own
// query (claim.ArmedPullRequestsQuery), its owner and name filled by the
// forge client as the listing's are. The listing's autoMergeRequest is
// cleared as a pull request enters the queue, so it alone cannot tell a
// queued one from one nobody armed.
func readArmedInto(ctx context.Context, forge Forge, dir, base string, deadline time.Duration) armedSet {
	ctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	out, err := forge(ctx, dir, "api", "graphql", "-f", "query="+claim.ArmedPullRequestsQuery,
		"-F", "o={owner}", "-F", "r={repo}", "-f", "b="+base)
	if why := forgeFailure(ctx, err, deadline); why != "" {
		return armedSet{unread: why}
	}
	var page struct {
		Data struct {
			Repository *struct {
				PullRequests struct {
					PageInfo struct {
						HasNextPage bool `json:"hasNextPage"`
					} `json:"pageInfo"`
					Nodes []struct {
						Number           int             `json:"number"`
						HeadRefOid       string          `json:"headRefOid"`
						HeadRefName      string          `json:"headRefName"`
						IsInMergeQueue   bool            `json:"isInMergeQueue"`
						AutoMergeRequest json.RawMessage `json:"autoMergeRequest"`
					} `json:"nodes"`
				} `json:"pullRequests"`
			} `json:"repository"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}
	if json.Unmarshal([]byte(out), &page) != nil || len(page.Errors) > 0 || page.Data.Repository == nil {
		return armedSet{unread: "the forge's answer does not read as the pull requests into " + shownName(base)}
	}
	s := armedSet{armed: map[int]bool{}, heads: map[int]string{}, names: map[int]string{}, inQueue: map[int]bool{},
		complete: !page.Data.Repository.PullRequests.PageInfo.HasNextPage}
	for _, n := range page.Data.Repository.PullRequests.Nodes {
		if !n.IsInMergeQueue && !rawSet(n.AutoMergeRequest) {
			continue
		}
		if !s.armed[n.Number] {
			s.order = append(s.order, n.Number)
		}
		s.armed[n.Number] = true
		s.inQueue[n.Number] = n.IsInMergeQueue
		if gitutil.IsFullSHA(n.HeadRefOid) {
			s.heads[n.Number] = n.HeadRefOid
		}
		s.names[n.Number] = n.HeadRefName
	}
	return s
}

// readDefaultHead reads the default branch's head commit from the forge
// under deadline (`GET /repos/{owner}/{repo}/git/ref/heads/{branch}`), for
// the stacked check to judge a share against the default branch as it stands
// rather than as last fetched. Anything short of one commit is why it was not
// read.
func readDefaultHead(ctx context.Context, forge Forge, dir, branch string, deadline time.Duration) (string, string) {
	if forge == nil {
		return "", "no forge client"
	}
	if !rulesBranchRe.MatchString(branch) || strings.Contains(branch, "..") {
		return "", "the default branch's name cannot stand in a forge request"
	}
	ctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	out, err := forge(ctx, dir, "api", "repos/{owner}/{repo}/git/ref/heads/"+branch)
	if why := forgeFailure(ctx, err, deadline); why != "" {
		return "", why
	}
	var ref struct {
		Object struct {
			Type string `json:"type"`
			SHA  string `json:"sha"`
		} `json:"object"`
	}
	if json.Unmarshal([]byte(out), &ref) != nil || ref.Object.Type != "commit" || !gitutil.IsFullSHA(ref.Object.SHA) {
		return "", "the forge's answer does not read as one commit"
	}
	return ref.Object.SHA, ""
}

// forgeFailure is why a forge read under deadline failed, "" when it did not.
func forgeFailure(ctx context.Context, err error, deadline time.Duration) string {
	switch {
	case err == nil:
		return ""
	case ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded):
		return fmt.Sprintf("the forge did not answer within %s", deadline)
	case errors.Is(err, landing.ErrNoForgeClient):
		return "the forge client `gh` is not installed"
	}
	return termsafe.CleanProseLine(gitutil.ScrubURLCredentials(fsutil.RedactHome(err.Error())), 200)
}

// NewForgeListing is the heartbeat's forge listing from one read of the open
// pull requests (landing.ReadOpenPullRequests) that the forge answered at at:
// every open pull request by number, and the merge queue's entries in the
// queue's order (by position, an entry with none after those with one, then
// by number), each cut to its bound (MaxListedPullRequests keeping the
// queued, the person's own and the newest; MaxListedQueueEntries keeping the
// front of the queue), which makes the listing partial. A read that failed is a listing not answered, its reason a
// fixed phrase chosen here from err, never err's own words, so nothing the
// forge client said is kept. Titles are cut and sanitised as the listing is
// kept (WriteHeartbeat).
func NewForgeListing(at time.Time, prs []landing.OpenPullRequest, complete bool, err error) ForgeListing {
	l := ForgeListing{MergeQueue: []QueueEntry{}, PullRequests: []OpenPullRequest{}}
	if err != nil {
		switch {
		case errors.Is(err, landing.ErrNoForgeClient):
			l.Unread = "the forge client `gh` is not installed"
		case errors.Is(err, landing.ErrOpenPullRequestsUnparsed):
			l.Unread = landing.ErrOpenPullRequestsUnparsed.Error()
		default:
			l.Unread = landing.ErrOpenPullRequestsUnread.Error()
		}
		return l
	}
	l.Answered, l.AnsweredAt, l.Partial = true, at.UTC().Truncate(time.Second), !complete
	if len(prs) > MaxListedPullRequests {
		prs = keptPullRequests(prs)
		l.Partial = true
	}
	for _, p := range prs {
		inQueue := p.QueueState != ""
		l.PullRequests = append(l.PullRequests, OpenPullRequest{Number: p.Number, Title: p.Title, Branch: p.Branch,
			Checks: p.Checks, Draft: p.Draft, Mine: p.Mine, Fork: p.Fork, InQueue: inQueue})
		if inQueue {
			l.MergeQueue = append(l.MergeQueue, QueueEntry{Number: p.Number, Position: p.QueuePosition,
				State: p.QueueState, Checks: p.QueueChecks, Title: p.Title, Mine: p.Mine})
		}
	}
	slices.SortStableFunc(l.MergeQueue, func(a, b QueueEntry) int {
		switch {
		case (a.Position > 0) != (b.Position > 0):
			if a.Position > 0 {
				return -1
			}
			return 1
		case a.Position != b.Position:
			return a.Position - b.Position
		}
		return a.Number - b.Number
	})
	if len(l.MergeQueue) > MaxListedQueueEntries {
		l.MergeQueue, l.Partial = l.MergeQueue[:MaxListedQueueEntries], true
	}
	return l
}

// keptPullRequests is the MaxListedPullRequests of prs the listing keeps when
// the forge listed more: those in the merge queue first, then the person's
// own, then the newest, back by number.
func keptPullRequests(prs []landing.OpenPullRequest) []landing.OpenPullRequest {
	rank := func(p landing.OpenPullRequest) int {
		switch {
		case p.QueueState != "":
			return 0
		case p.Mine:
			return 1
		}
		return 2
	}
	kept := slices.Clone(prs)
	slices.SortStableFunc(kept, func(a, b landing.OpenPullRequest) int {
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra - rb
		}
		return b.Number - a.Number
	})
	kept = kept[:MaxListedPullRequests]
	slices.SortFunc(kept, func(a, b landing.OpenPullRequest) int { return a.Number - b.Number })
	return kept
}
