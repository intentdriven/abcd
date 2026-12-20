package sheetread

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

func TestMain(m *testing.M) {
	cleanup, err := gittest.HideGHLogin()
	if err != nil {
		fmt.Fprintln(os.Stderr, "sheetread tests: cannot hide the machine's gh login:", err)
		os.Exit(1)
	}
	code := m.Run()
	cleanup()
	os.Exit(code)
}

// fx is a repository whose default branch lanes are merged into, with the
// account's sheet store beside it and a forge that answers from maps.
type fx struct {
	t     *testing.T
	r     *gittest.Repo
	home  string
	store *reviewsheet.Store
	forge *fakeForge
	rd    *Reader
	t0    time.Time
	seq   int
}

func newFx(t *testing.T) *fx {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Write(".gitignore", ".abcd/.work.local/\n")
	r.Write(".abcd/.work.local/.keep", "")
	r.Write("base.txt", "base\n")
	r.Commit("chore: root")
	home := t.TempDir()
	store, err := reviewsheet.Open(home, r.Root())
	if err != nil {
		t.Fatal(err)
	}
	ff := &fakeForge{t: t, prs: map[int]prFact{}, runs: map[string][]runFact{}}
	f := &fx{t: t, r: r, home: home, store: store, forge: ff, t0: time.Now().UTC().Add(time.Hour)}
	f.rd = &Reader{Home: home, Dir: r.Root(), Forge: ff.call}
	store.Reached = func(head string) bool {
		ok, err := gitutil.IsAncestor(r.Root(), head, "main")
		return err == nil && ok
	}
	return f
}

func (f *fx) head() string { return f.r.Git("rev-parse", "HEAD") }

// start cuts a lane branch from main, over an earlier one of the name.
func (f *fx) start(branch string) {
	f.r.Git("checkout", "-q", "-B", branch, "main")
}

// commit makes one commit on the current branch changing file.
func (f *fx) commit(file, msg string) string {
	f.t.Helper()
	f.seq++
	f.r.Write(file, fmt.Sprintf("%s %d\n", msg, f.seq))
	f.r.Commit(msg)
	return f.head()
}

// recordsCommit makes the loop's records commit: the admission trailer in the
// message, a record file changed.
func (f *fx) recordsCommit() string {
	f.t.Helper()
	f.seq++
	f.r.Write(".abcd/work/records.md", fmt.Sprintf("records %d\n", f.seq))
	f.r.Commit("chore: land the records\n\nAdmitted-by: build spc-2612181856357566")
	return f.head()
}

// land merges the branch into main as the forge's merge of pull request pr and
// returns the merge commit.
func (f *fx) land(pr int, branch string) string {
	f.t.Helper()
	f.r.Git("checkout", "-q", "main")
	f.r.Git("merge", "-q", "--no-ff", "-m", fmt.Sprintf("Merge pull request #%d from org/%s", pr, branch), branch)
	return f.head()
}

// mainCommit makes a commit on main.
func (f *fx) mainCommit(file, msg string) string {
	f.t.Helper()
	f.r.Git("checkout", "-q", "main")
	return f.commit(file, msg)
}

var digestSeq int

func digest() string {
	digestSeq++
	sum := sha256.Sum256([]byte(fmt.Sprintf("return %d", digestSeq)))
	return hex.EncodeToString(sum[:])
}

// reviewer is a code reviewer's entry with the verdict.
func reviewer(role reviewsheet.Role, model string, v reviewsheet.Verdict) reviewsheet.Reviewer {
	return reviewsheet.Reviewer{Role: role, Model: model, ModelStatus: reviewsheet.StatusAsked, Verdict: v, Digest: digest()}
}

func pass() []reviewsheet.Reviewer {
	return []reviewsheet.Reviewer{reviewer(reviewsheet.RoleRuthless, "claude-opus-4-8", reviewsheet.VerdictPass),
		reviewer(reviewsheet.RoleSecurity, "claude-opus-4-8", reviewsheet.VerdictPass)}
}

func fail() []reviewsheet.Reviewer {
	return []reviewsheet.Reviewer{reviewer(reviewsheet.RoleRuthless, "claude-opus-4-8", reviewsheet.VerdictFail),
		reviewer(reviewsheet.RoleSecurity, "claude-opus-4-8", reviewsheet.VerdictPass)}
}

// loopRound writes a loop round on the sheet of branch's run.
func (f *fx) loopRound(branch string, n int, head string, cause reviewsheet.Cause, full bool, revs []reviewsheet.Reviewer) {
	f.t.Helper()
	_, err := f.store.WriteRound(reviewsheet.RoundInput{Target: reviewsheet.Target{Branch: branch, Route: reviewsheet.RouteLoop, Run: "run-1"},
		Number: n, Head: head, Cause: cause, Full: full, Reviewers: revs})
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fx) handRound(branch, head string, cause reviewsheet.Cause, revs []reviewsheet.Reviewer) {
	f.t.Helper()
	_, err := f.store.WriteRound(reviewsheet.RoundInput{Target: reviewsheet.Target{Branch: branch, Route: reviewsheet.RouteHand},
		Head: head, Cause: cause, Reviewers: revs})
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fx) event(branch string, route reviewsheet.Route, in reviewsheet.EventInput) {
	f.t.Helper()
	in.Target = reviewsheet.Target{Branch: branch, Route: route}
	if route == reviewsheet.RouteLoop {
		in.Target.Run = "run-1"
	}
	if _, err := f.store.WriteEvent(in); err != nil {
		f.t.Fatal(err)
	}
}

// row is the landings row of a merge commit.
func (f *fx) row(commit string, pr int) landings.Row {
	return landings.Row{Commit: commit, PR: pr, When: time.Now().UTC(), Class: landings.ClassAutomatic}
}

func (f *fx) join(rows ...landings.Row) Joined {
	f.t.Helper()
	j, err := f.rd.Join(f.t.Context(), landings.Listing{Rows: rows})
	if err != nil {
		f.t.Fatal(err)
	}
	return j
}

// prFact is what the fake forge says of a pull request.
type prFact struct {
	branch, head, mergeCommit string
	mergedAt                  time.Time
}

// runFact is one workflow run the fake forge lists.
type runFact struct {
	id         int
	name       string
	event      string
	head       string
	branch     string
	conclusion string
	status     string
	created    time.Time
	attempt    int
}

// fakeForge answers the facts query and the runs listing from maps, and counts
// what it was asked.
type fakeForge struct {
	t    *testing.T
	mu   sync.Mutex
	prs  map[int]prFact
	runs map[string][]runFact // by branch, for the pull_request event
	mg   []runFact
	down bool
	// mgTotal, when set, is the total the merge-group listing claims, so a
	// page shorter than it reads as a truncated answer
	mgTotal int
	// failFacts, when set, makes a facts query naming that pull request fail
	failFacts int

	factCalls, runCalls, mgCalls int
}

var pullAliasRe = regexp.MustCompile(`p([0-9]+):pullRequest\(number:([0-9]+)\)`)

func (ff *fakeForge) call(args ...string) (string, error) {
	ff.mu.Lock()
	defer ff.mu.Unlock()
	if ff.down {
		return "", fmt.Errorf("the forge is down")
	}
	if len(args) >= 2 && args[1] == "graphql" {
		ff.factCalls++
		var q string
		for _, a := range args {
			if v, ok := strings.CutPrefix(a, "query="); ok {
				q = v
			}
		}
		if ff.failFacts != 0 && strings.Contains(q, fmt.Sprintf("p%d:", ff.failFacts)) {
			return "", fmt.Errorf("rate limited")
		}
		var parts []string
		for _, m := range pullAliasRe.FindAllStringSubmatch(q, -1) {
			n, _ := strconv.Atoi(m[2])
			p, ok := ff.prs[n]
			if !ok {
				parts = append(parts, fmt.Sprintf(`"p%d":null`, n))
				continue
			}
			merged, mc := `null`, `null`
			if !p.mergedAt.IsZero() {
				merged = `"` + p.mergedAt.Format(time.RFC3339Nano) + `"`
				mc = `{"oid":"` + p.mergeCommit + `"}`
			}
			parts = append(parts, fmt.Sprintf(`"p%d":{"number":%d,"headRefName":%q,"headRefOid":%q,"mergedAt":%s,"mergeCommit":%s}`,
				n, n, p.branch, p.head, merged, mc))
		}
		return `{"data":{"repository":{` + strings.Join(parts, ",") + `}}}`, nil
	}
	_, query, _ := strings.Cut(args[1], "?")
	v, _ := url.ParseQuery(query)
	var list []runFact
	if v.Get("event") == "merge_group" {
		ff.mgCalls++
		list = ff.mg
	} else {
		ff.runCalls++
		list = ff.runs[v.Get("branch")]
	}
	var js []string
	for _, r := range list {
		c := `null`
		if r.conclusion != "" {
			c = `"` + r.conclusion + `"`
		}
		status := r.status
		if status == "" {
			status = "completed"
		}
		attempt := max(r.attempt, 1)
		js = append(js, fmt.Sprintf(`{"id":%d,"name":%q,"event":%q,"head_sha":%q,"head_branch":%q,"status":%q,"conclusion":%s,"created_at":%q,"run_attempt":%d}`,
			r.id, r.name, r.event, r.head, r.branch, status, c, r.created.Format(time.RFC3339), attempt))
	}
	total := len(js)
	if v.Get("event") == "merge_group" && ff.mgTotal > 0 {
		total = ff.mgTotal
	}
	b, _ := json.Marshal(total)
	return `{"total_count":` + string(b) + `,"workflow_runs":[` + strings.Join(js, ",") + `]}`, nil
}

var runSeq int

// addRun lists a pull_request run of workflow name on head, created at +d from t0.
func (f *fx) addRun(branch, name, head, conclusion string, d time.Duration) {
	runSeq++
	f.forge.runs[branch] = append(f.forge.runs[branch], runFact{id: runSeq, name: name, event: "pull_request", head: head,
		branch: branch, conclusion: conclusion, created: f.t0.Add(d), attempt: 1})
}

// merged says the forge knows the pull request as merged as commit at +d.
func (f *fx) merged(pr int, branch, head, commit string, d time.Duration) {
	f.forge.prs[pr] = prFact{branch: branch, head: head, mergeCommit: commit, mergedAt: f.t0.Add(d)}
}
