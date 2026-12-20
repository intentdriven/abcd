package landings

// sheetreads.go is the reader's door for the two forge reads the review fact
// sheet's reader needs (itd-2612181318193433, spc-2612181856357566 step 5): the
// facts of a pull request (its branch, its head, when and as which commit it
// merged) and the CI runs of a pull request's branch. They are the third and
// fourth reads this package makes of the forge besides the rows' answers, and
// brief invariant 7 names them. The sheet's reader asks them through here and
// nowhere else, so the package keeps one door to the forge.
//
// Both answers are read as the forge's text is read elsewhere in this package:
// every string is bounded and masked for a terminal, every shape is checked,
// and an answer that does not read whole is not read in part: the caller is
// told it is unread, never given a short list that would read as none. The
// local tier keeps what cannot change: a merged pull request's facts, and the
// runs of a branch a caller says are settled (CIQuery.Keep).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// factsSelection is what the facts query reads of a pull request. Every field
// is pinned in internal/ghcontract (graphql-fields.txt).
const factsSelection = `number headRefName headRefOid mergedAt mergeCommit{oid}`

// maxBranchBytes bounds a branch name the forge gives.
const maxBranchBytes = 255

// PullRequest is what the forge says of one pull request: the branch it was
// opened from, the head that branch had, and, once it merged, when and as which
// commit of the default branch.
type PullRequest struct {
	Number      int       `json:"number"`
	Branch      string    `json:"branch"`
	Head        string    `json:"head,omitempty"`
	MergedAt    time.Time `json:"merged_at,omitzero"`
	MergeCommit string    `json:"merge_commit,omitempty"`
}

// PullRequests is ReadPullRequests' answer: the facts by number, why each
// number with none was not read, a reason that holds for every number the
// forge could not be asked about, and why an answer was not kept.
type PullRequests struct {
	Got      map[int]PullRequest
	Unread   map[int]string
	Why      string
	CacheWhy string
}

func factsQuery(nums []int) string {
	var b strings.Builder
	b.WriteString(`query($o:String!,$r:String!){repository(owner:$o,name:$r){`)
	for _, n := range nums {
		fmt.Fprintf(&b, "p%d:pullRequest(number:%d){%s} ", n, n, factsSelection)
	}
	b.WriteString("}}")
	return b.String()
}

func factsArgs(nums []int) []string {
	return []string{"api", "graphql", "-F", "o={owner}", "-F", "r={repo}", "-f", "query=" + factsQuery(nums)}
}

type factsNode struct {
	Number      int       `json:"number"`
	HeadRefName string    `json:"headRefName"`
	HeadRefOid  string    `json:"headRefOid"`
	MergedAt    *string   `json:"mergedAt"`
	MergeCommit *forgeOid `json:"mergeCommit"`
}

// plainText says whether s is bounded text with no control character.
func plainText(s string, limit int) bool {
	return s != "" && len(s) <= limit && strings.IndexFunc(s, unicode.IsControl) < 0
}

// read judges one answered node for pull request n.
func (f factsNode) read(n int) (PullRequest, string) {
	pr := PullRequest{Number: n}
	switch {
	case f.Number != n:
		return pr, fmt.Sprintf("the forge's answer for pull request #%d names another", n)
	case !plainText(f.HeadRefName, maxBranchBytes):
		return pr, fmt.Sprintf("the forge's answer for pull request #%d names a branch that is not plain text", n)
	case f.HeadRefOid != "" && !gitutil.IsFullSHA(f.HeadRefOid):
		return pr, fmt.Sprintf("the forge's answer for pull request #%d names a head by no full object name", n)
	}
	pr.Branch, pr.Head = f.HeadRefName, f.HeadRefOid
	if f.MergedAt != nil {
		t, err := time.Parse(time.RFC3339, *f.MergedAt)
		if err != nil {
			return pr, fmt.Sprintf("the forge's answer for pull request #%d carries a merge time that does not read", n)
		}
		pr.MergedAt = t.UTC()
	}
	if f.MergeCommit != nil && f.MergeCommit.Oid != "" {
		if !gitutil.IsFullSHA(f.MergeCommit.Oid) {
			return pr, fmt.Sprintf("the forge's answer for pull request #%d names its merge commit by no full object name", n)
		}
		pr.MergeCommit = f.MergeCommit.Oid
	}
	if !pr.MergedAt.IsZero() != (pr.MergeCommit != "") {
		return pr, fmt.Sprintf("the forge's answer for pull request #%d names a merge time or a merge commit without the other", n)
	}
	return pr, ""
}

func factsCacheRel(n int) string { return CacheRelDir + "/facts-" + strconv.Itoa(n) + ".json" }

// maxFactsCacheBytes bounds one facts cache file.
const maxFactsCacheBytes = 16 << 10

// ReadPullRequests reads the facts of the pull requests nums name, from the
// local tier's cache where it holds a merged one and from the forge for the
// rest, MaxBatch to a document and each asked once. A pull request the forge
// could not be asked about, or answered null for, is in Unread with the
// reason, never guessed. It writes only the forge cache in repoRoot's local
// tier, and only for a pull request that has merged.
func ReadPullRequests(ctx context.Context, repoRoot string, forge landing.ForgeCall, nums []int) PullRequests {
	out := PullRequests{Got: map[int]PullRequest{}, Unread: map[int]string{}}
	want := slices.Clone(nums)
	slices.Sort(want)
	want = slices.Compact(want)
	if len(want) == 0 {
		return out
	}
	if forge == nil {
		forge = func(args ...string) (string, error) { return landing.GHAnswerContext(ctx, repoRoot, args...) }
	}
	root, rootErr := os.OpenRoot(repoRoot)
	if rootErr == nil {
		defer root.Close()
	}
	var ask []int
	var read []string
	for _, n := range want {
		if root == nil {
			ask = append(ask, n)
			continue
		}
		rel := factsCacheRel(n)
		raw, err := fsutil.ReadGuardedInRoot(root, rel, maxFactsCacheBytes)
		if err != nil {
			ask = append(ask, n)
			continue
		}
		read = append(read, rel)
		var e PullRequest
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.DisallowUnknownFields()
		if dec.Decode(&e) != nil || jsonstrict.NoTrailing(dec) != nil || e.Number != n || e.MergeCommit == "" ||
			!gitutil.IsFullSHA(e.MergeCommit) || !plainText(e.Branch, maxBranchBytes) || e.MergedAt.IsZero() {
			ask = append(ask, n)
			continue
		}
		out.Got[n] = e
	}
	if len(read) > 0 {
		if err := localtier.UntrackedEach(ctx, repoRoot, read...); err != nil {
			// A cache git tracks counts for nothing, and is not written over.
			out.CacheWhy = "the forge cache is neither read nor written: " + whyText(err)
			out.Got = map[int]PullRequest{}
			ask = want
		}
	}
	keep := false
	if len(ask) > 0 && out.CacheWhy == "" {
		var why string
		keep, why = cacheWritable(ctx, root, rootErr, repoRoot)
		out.CacheWhy = why
	}
	for i := 0; i < len(ask); i += MaxBatch {
		batch := ask[i:min(i+MaxBatch, len(ask))]
		if out.Why != "" {
			for _, n := range batch {
				out.Unread[n] = out.Why
			}
			continue
		}
		out.askFacts(forge, batch, root, keep)
	}
	return out
}

// askFacts asks the forge about one batch of pull requests.
func (o *PullRequests) askFacts(forge landing.ForgeCall, batch []int, root *os.Root, keep bool) {
	unread := func(why string) {
		for _, n := range batch {
			o.Unread[n] = why
		}
	}
	text, err := forge(factsArgs(batch)...)
	var a batchAnswer
	decoded := json.Unmarshal([]byte(text), &a) == nil && a.Data != nil && a.Data.Repository != nil
	switch {
	case errors.Is(err, landing.ErrNoForgeClient):
		o.Why = "the forge could not be asked about pull requests: " + whyText(err)
		unread(o.Why)
		return
	case err != nil && (!decoded || stopsAsking(err.Error())):
		o.Why = "the forge could not be asked about pull requests: " + whyText(err)
		unread(o.Why)
		return
	case !decoded:
		unread("the forge's answer about pull requests does not parse")
		return
	}
	errored := map[string]bool{}
	for _, e := range a.Errors {
		if alias, ok := pathAlias(e.Path); ok {
			errored[alias] = true
		}
	}
	for _, n := range batch {
		alias := "p" + strconv.Itoa(n)
		raw, ok := a.Data.Repository[alias]
		switch {
		case errored[alias]:
			o.Unread[n] = fmt.Sprintf("the forge's answer for pull request #%d carries an error", n)
			continue
		case !ok || string(raw) == "null":
			o.Unread[n] = notPRWhy(n)
			continue
		}
		var node factsNode
		if json.Unmarshal(raw, &node) != nil {
			o.Unread[n] = fmt.Sprintf("the forge's answer for pull request #%d does not parse", n)
			continue
		}
		pr, why := node.read(n)
		if why != "" {
			o.Unread[n] = why
			continue
		}
		o.Got[n] = pr
		if keep && pr.MergeCommit != "" {
			if data, err := json.Marshal(pr); err == nil && root.MkdirAll(CacheRelDir, 0o700) == nil {
				if err := fsutil.WriteRebuildableInRoot(root, factsCacheRel(n), append(data, '\n'), 0o600); err != nil && o.CacheWhy == "" {
					o.CacheWhy = "the forge's answers cannot be kept: " + whyText(err)
				}
			}
		}
	}
}

// CIRun is one workflow run of a pull request's branch, as the forge lists
// the latest attempt of it.
type CIRun struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Event      string    `json:"event"`
	Head       string    `json:"head"`
	Branch     string    `json:"branch"`
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion,omitempty"`
	Created    time.Time `json:"created"`
	Attempt    int       `json:"attempt"`
}

// The events CIQuery names.
const (
	EventPullRequest = "pull_request"
	EventMergeGroup  = "merge_group"
)

// CIQuery is one read of CI runs: of the runs of Event, and for a pull request
// the runs of its Branch. Key, a full object name (the pull request's merge
// commit), names the cache entry; "" keeps nothing. Keep is asked of the runs
// as read, and only where it says they are settled (a failed run nothing has
// cured yet is not) are they kept, since a re-run changes a run the forge
// lists.
type CIQuery struct {
	Branch string
	Event  string
	Key    string
	Keep   func([]CIRun) bool
}

// CIRuns is ReadCIRuns' answer. A non-empty Why says the runs were not read
// whole, and then Runs is empty: a caller never reads a short list as none.
type CIRuns struct {
	Runs     []CIRun
	Why      string
	CacheWhy string
}

// maxRunsPage is the page of runs one read asks for: the forge's maximum.
const maxRunsPage = 100

func ciArgs(q CIQuery) []string {
	v := url.Values{"event": {q.Event}, "per_page": {strconv.Itoa(maxRunsPage)}}
	if q.Branch != "" {
		v.Set("branch", q.Branch)
	}
	return []string{"api", "repos/{owner}/{repo}/actions/runs?" + v.Encode()}
}

type ciAnswer struct {
	Total int `json:"total_count"`
	Runs  []struct {
		ID         int64   `json:"id"`
		Name       string  `json:"name"`
		Event      string  `json:"event"`
		HeadSHA    string  `json:"head_sha"`
		HeadBranch string  `json:"head_branch"`
		Status     string  `json:"status"`
		Conclusion *string `json:"conclusion"`
		CreatedAt  string  `json:"created_at"`
		RunAttempt int     `json:"run_attempt"`
	} `json:"workflow_runs"`
}

func (a ciAnswer) runs() ([]CIRun, string) {
	if a.Total > len(a.Runs) {
		return nil, fmt.Sprintf("the forge lists %d runs and one page holds %d, so the runs are not read whole", a.Total, len(a.Runs))
	}
	out := make([]CIRun, 0, len(a.Runs))
	for _, r := range a.Runs {
		t, err := time.Parse(time.RFC3339, r.CreatedAt)
		if r.ID <= 0 || err != nil || !gitutil.IsFullSHA(r.HeadSHA) || !plainText(r.Name, 200) || !plainText(r.Event, 40) ||
			!plainText(r.Status, 40) || r.RunAttempt < 0 || len(r.HeadBranch) > maxBranchBytes ||
			strings.IndexFunc(r.HeadBranch, unicode.IsControl) >= 0 {
			return nil, "the forge's list of runs holds one that does not read"
		}
		c := CIRun{ID: r.ID, Name: termsafe.Sanitize(r.Name), Event: r.Event, Head: r.HeadSHA, Branch: r.HeadBranch,
			Status: r.Status, Created: t.UTC(), Attempt: max(r.RunAttempt, 1)}
		if r.Conclusion != nil {
			if !plainText(*r.Conclusion, 40) {
				return nil, "the forge's list of runs holds one that does not read"
			}
			c.Conclusion = *r.Conclusion
		}
		out = append(out, c)
	}
	return out, ""
}

type ciCacheEntry struct {
	Key  string  `json:"key"`
	Runs []CIRun `json:"runs"`
}

func ciCacheRel(key, event string) string {
	return CacheRelDir + "/runs-" + key + "-" + event + ".json"
}

// maxCICacheBytes bounds one CI cache file.
const maxCICacheBytes = 1 << 20

// ReadCIRuns reads the runs q asks for: from the local tier's cache where it
// keeps them under q.Key, otherwise from the forge, one page. Runs the forge
// lists past that page are not read whole, and an unreadable answer says so in
// Why; neither is ever an empty list.
func ReadCIRuns(ctx context.Context, repoRoot string, forge landing.ForgeCall, q CIQuery) CIRuns {
	var out CIRuns
	if q.Event != EventPullRequest && q.Event != EventMergeGroup {
		out.Why = "a read of runs names the pull_request or merge_group event"
		return out
	}
	if q.Key != "" && !gitutil.IsFullSHA(q.Key) {
		out.Why = "a read of runs keeps its answer under a full object name or none"
		return out
	}
	if forge == nil {
		forge = func(args ...string) (string, error) { return landing.GHAnswerContext(ctx, repoRoot, args...) }
	}
	var root *os.Root
	var rootErr error
	if q.Key != "" {
		if root, rootErr = os.OpenRoot(repoRoot); rootErr == nil {
			defer root.Close()
			rel := ciCacheRel(q.Key, q.Event)
			if raw, err := fsutil.ReadGuardedInRoot(root, rel, maxCICacheBytes); err == nil {
				if err := localtier.UntrackedEach(ctx, repoRoot, rel); err != nil {
					out.CacheWhy = "the forge cache is neither read nor written: " + whyText(err)
				} else {
					var e ciCacheEntry
					dec := json.NewDecoder(strings.NewReader(string(raw)))
					dec.DisallowUnknownFields()
					if dec.Decode(&e) == nil && jsonstrict.NoTrailing(dec) == nil && e.Key == q.Key {
						out.Runs = e.Runs
						return out
					}
				}
			}
		}
	}
	text, err := forge(ciArgs(q)...)
	if err != nil {
		out.Why = "the forge could not be asked for the runs: " + whyText(err)
		return out
	}
	var a ciAnswer
	if json.Unmarshal([]byte(text), &a) != nil {
		out.Why = "the forge's list of runs does not parse"
		return out
	}
	runs, why := a.runs()
	if why != "" {
		out.Why = why
		return out
	}
	out.Runs = runs
	if q.Key != "" && q.Keep != nil && out.CacheWhy == "" && q.Keep(runs) {
		if ok, why := cacheWritable(ctx, root, rootErr, repoRoot); ok {
			if data, err := json.Marshal(ciCacheEntry{Key: q.Key, Runs: runs}); err == nil && root.MkdirAll(CacheRelDir, 0o700) == nil {
				if err := fsutil.WriteRebuildableInRoot(root, ciCacheRel(q.Key, q.Event), append(data, '\n'), 0o600); err != nil {
					out.CacheWhy = "the forge's answers cannot be kept: " + whyText(err)
				}
			}
		} else {
			out.CacheWhy = why
		}
	}
	return out
}
