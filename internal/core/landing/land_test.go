package landing

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/ghcontract"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// queueRuleset gates the default branch through a merge queue behind a
// pull-request rule requiring one approving review, as .abcd/work/rulesets/
// holds it.
const queueRuleset = `{"conditions":{"ref_name":{"exclude":[],"include":["~DEFAULT_BRANCH"]}},` +
	`"enforcement":"active","name":"main protection","rules":[{"type":"deletion"},` +
	`{"parameters":{"required_approving_review_count":1},"type":"pull_request"},` +
	`{"parameters":{"merge_method":"MERGE"},"type":"merge_queue"}],"target":"branch"}` + "\n"

// unreviewedQueueRuleset gates the default branch through a merge queue with
// no rule requiring a person's approval (abcd's own ruleset's shape).
const unreviewedQueueRuleset = `{"conditions":{"ref_name":{"exclude":[],"include":["~DEFAULT_BRANCH"]}},` +
	`"enforcement":"active","name":"main protection","rules":[{"type":"deletion"},` +
	`{"parameters":{"merge_method":"MERGE"},"type":"merge_queue"}],"target":"branch"}` + "\n"

// noQueueRuleset gates the default branch with no merge queue.
const noQueueRuleset = `{"conditions":{"ref_name":{"exclude":[],"include":["~DEFAULT_BRANCH"]}},` +
	`"enforcement":"active","name":"main protection","rules":[{"type":"deletion"}],"target":"branch"}` + "\n"

// fakeForge answers the forge client's calls from its fields and records
// every call. It never reaches a network.
type fakeForge struct {
	repoURL string
	// nwo is the forge's owner/name for the repository; "" is o/r.
	nwo string
	// sshURL is the forge's ssh URL for the repository; "" is
	// git@example.com:o/r.git.
	sshURL string
	// def is the forge's default branch; "" is main.
	def string
	// head replaces @HEAD@ in a view, so a view reports the pull request's
	// head on the forge.
	head string
	prs  string
	// prsSeq, when set, answers the open listing one a call, the last
	// repeated, in place of prs; prsErrAt fails the open listing with this
	// ordinal (1 is the first), 0 none, with listErr where it is set.
	prsSeq   []string
	prsErrAt int
	listErr  error
	opens    int
	// merged answers the listing of the branch's merged pull requests; ""
	// is none. mergedErr fails that listing alone.
	merged    string
	mergedErr error
	views     []string
	// checks are whole answers to the checks query, one a call, the last
	// repeated, each @HEAD@ replaced; none is a pull request the forge holds
	// itself, which land arms as it did before it looked (checksAnswered).
	checks []string
	// answer, when set, is the whole answer to the state query, its @HEAD@
	// replaced as a view's is.
	answer string
	// answers are whole answers to the state query, one a call, the last
	// repeated, each @HEAD@ replaced as a view's is; they come before views.
	// One beginning "!" fails the query with the rest as its message.
	answers []string
	calls   [][]string
	// onRepoView runs when the repository is viewed, before the answer;
	// repoViewErr fails that view alone.
	onRepoView  func()
	repoViewErr error
	// failArm fails the arm call with this ordinal (1 is the first), 0 none,
	// with armErr where it is set.
	failArm int
	armErr  error
	arms    int
	// err fails every call.
	err error
	// author is the pull request's author ("" is author-a); roles answer
	// each account's permission read with a role_name (a missing account is
	// the forge's 404; "!"+text fails the read with text); reviews is the
	// pull request's reviews ("" is one approval of @HEAD@ by maintainer-b,
	// a maintainer other than the author), its @HEAD@ replaced.
	author  string
	roles   map[string]string
	reviews string
	// armed is the nodes of the one page the forge answers the listing of
	// the open pull requests into the default branch with
	// (claim.ArmedPullRequestsQuery); "" is none. armedErr fails that
	// listing alone.
	armed    string
	armedErr error
	// armings are the nodes the forge answers ArmingsQuery with, one a call,
	// the last repeated; none is no arming. armingsErr fails that read, and
	// armingsAnswer replaces its whole answer.
	armings       []string
	armingsErr    error
	armingsAnswer string
	// armingsErrAt fails the arming read with this ordinal (1 is the first).
	armingsErrAt int
	armingReads  int
	// failDisarm fails `pr merge --disable-auto`, and disarmErr fails it
	// with that error; dequeueErr fails the dequeue, and dequeueAnswer
	// replaces its answer.
	failDisarm    bool
	disarmErr     error
	failDisarmOf  string
	dequeueErr    error
	dequeueAnswer string
	// pullErr fails the read of the pull request's author, reviewsErr the read
	// of its reviews.
	pullErr    error
	reviewsErr error
	// viewer is the account the forge client runs as, as ViewerQuery
	// answers it ("" is the pull request's author, so the pull request is
	// the account's own); viewerErr fails that read.
	viewer    string
	viewerErr error
	// viewerAnswer, when set, is the whole answer to ViewerQuery.
	viewerAnswer string
	// depends answers the dependency check's read of pull request N
	// (dependsQuery) with depends[N], a whole answer; a number it lacks is
	// answered open into main, created at dependsCreated, with an empty body;
	// one beginning "!" fails the read with the rest as its message.
	// dependsErr fails every such read.
	depends    map[int]string
	dependsErr error
	// model, when set, answers the state query and takes the withdrawal's
	// calls (forgeModel), before answer, answers and views.
	model *forgeModel
}

// forgeModel is the forge's state of the pull request land reads, for the
// tests of the withdrawal. Which shapes come from where:
//   - from a recorded forge answer (testdata/pr-state-1018-queued.json): a
//     pull request the forge queued from an arming shows autoMergeRequest
//     null while it is queued, so with rule on, entering the queue clears
//     the arming;
//   - from the forge's documented mutation: the dequeue (dequeuePullRequest,
//     by node id) takes a queued pull request out of the queue;
//   - a guess, unconfirmed: with rule on, `gh pr merge --disable-auto` on a
//     queued pull request fails, and its message here is made up;
//   - a guess, unconfirmed against a live forge: a queue entry the forge
//     makes from this account's arming names this account as its enqueuer
//     (queuer the arming's login). The recorded answer has no enqueuer, since
//     its query did not ask for one;
//   - a guess, unconfirmed: with rule off, this account's arming can stand
//     beside a queue entry, and `gh pr merge --disable-auto` there turns the
//     arming off and leaves the entry in the queue.
//
// A test resting on a guess says "model guess" in a comment where it uses it.
type forgeModel struct {
	// armedBy and queuedBy are the logins the arming and the queue entry are
	// by: "" is none, and "?" one the forge does not name.
	armedBy, queuedBy string
	// rule is the forge's rule above, switched on.
	rule bool
	// queueAfter, when above 0, has the forge queue the pull request from its
	// arming, by queuer, once that many state reads are answered.
	queueAfter int
	queuer     string
	// handAfter, when above 0, has the arming change hands to handTo once
	// that many state reads are answered.
	handAfter int
	handTo    string
	// failReadAt fails the state read with this ordinal (1 is the first).
	failReadAt int
	// failDisarms fails the first that many disarms.
	failDisarms int
	// stuck answers the disarm and the dequeue and changes nothing.
	stuck bool
	reads int
}

// answer is the state query's answer for the model's state.
func (m *forgeModel) answer() (string, error) {
	m.reads++
	if m.reads == m.failReadAt {
		return "", errors.New("fake forge: the state read failed")
	}
	actor := func(login string) string {
		if login == "?" {
			return "null"
		}
		return `{"login":"` + login + `"}`
	}
	arm, entry := "null", "null"
	if m.armedBy != "" {
		arm = `{"mergeMethod":"MERGE","enabledAt":"2026-11-10T08:30:00Z","enabledBy":` + actor(m.armedBy) + `}`
	}
	if m.queuedBy != "" {
		entry = `{"state":"QUEUED","position":1,"enqueuer":` + actor(m.queuedBy) + `}`
	}
	a := fmt.Sprintf(`{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":{"id":"PR_7","state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","isInMergeQueue":%t,"mergeQueueEntry":%s,"autoMergeRequest":%s,"headRefOid":"@HEAD@"}}}}`,
		m.queuedBy != "", entry, arm)
	if m.reads == m.queueAfter {
		m.queuedBy = m.queuer
		if m.rule {
			m.armedBy = ""
		}
	}
	if m.reads == m.handAfter {
		m.armedBy = m.handTo
	}
	return a, nil
}

// disarm is `gh pr merge --disable-auto` on the model.
func (m *forgeModel) disarm() error {
	switch {
	case m.failDisarms > 0:
		m.failDisarms--
		return errors.New("fake forge: the disarm failed")
	case m.rule && m.queuedBy != "":
		return errors.New("fake forge: the pull request is in the merge queue")
	case !m.stuck:
		m.armedBy = ""
	}
	return nil
}

// dequeue is the dequeue mutation on the model.
func (m *forgeModel) dequeue() {
	if !m.stuck {
		m.queuedBy = ""
	}
}

// dependsCreated is the creation time the fake forge gives a pull request
// the dependency check reads, when a test sets none.
const dependsCreated = "2026-11-10T08:00:00Z"

// dependsAnswered answers dependsQuery on owner/name, as the forge does. It
// refuses any other arguments, and a query the pinned schema does not have.
func (f *fakeForge) dependsAnswered(args []string) (string, error) {
	owner, name, _ := strings.Cut(f.owner(), "/")
	var n int
	if _, err := fmt.Sscanf(args[len(args)-1], "n=%d", &n); err != nil || !slices.Equal(args, dependsArgs(owner, name, n)) {
		return "", fmt.Errorf("fake forge: unexpected dependency read %v", args)
	}
	if err := ghcontract.CheckGraphQL(dependsQuery); err != nil {
		return "", err
	}
	if f.dependsErr != nil {
		return "", f.dependsErr
	}
	if a, ok := f.depends[n]; ok {
		if msg, failed := strings.CutPrefix(a, "!"); failed {
			return "", errors.New(msg)
		}
		return a, nil
	}
	return dependsPRAnswer(n, "OPEN", false, "main", dependsCreated, ""), nil
}

// dependsPRAnswer is the forge's answer to dependsQuery for one pull request.
func dependsPRAnswer(n int, state string, queued bool, base, created, body string) string {
	b, _ := json.Marshal(body)
	return fmt.Sprintf(`{"data":{"repository":{"pullRequest":{"number":%d,"state":%q,"isInMergeQueue":%t,"baseRefName":%q,"createdAt":%q,"body":%s}}}}`,
		n, state, queued, base, created, b)
}

// armedListing answers the listing of the open pull requests into main on
// owner/name, as the forge does: one page, its nodes as given. It refuses any
// other arguments, and a query the pinned schema does not have.
func (f *fakeForge) armedListing(args []string) (string, error) {
	owner, name, _ := strings.Cut(f.owner(), "/")
	def := f.def
	if def == "" {
		def = "main"
	}
	want := []string{"api", "graphql", "-f", "query=" + claim.ArmedPullRequestsQuery, "-f", "o=" + owner, "-f", "r=" + name, "-f", "b=" + def}
	if !slices.Equal(args, want) {
		return "", fmt.Errorf("fake forge: unexpected listing %v", args)
	}
	if err := ghcontract.CheckGraphQL(claim.ArmedPullRequestsQuery); err != nil {
		return "", err
	}
	if f.armedErr != nil {
		return "", f.armedErr
	}
	nodes := f.armed
	if nodes == "" {
		nodes = "[]"
	}
	return `{"data":{"repository":{"pullRequests":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":` + nodes + `}}}}`, nil
}

// viewerAnswered answers ViewerQuery with the account the forge client runs
// as, through the one pinned query.
func (f *fakeForge) viewerAnswered(args []string) (string, error) {
	if !slices.Equal(args, viewerArgs()) {
		return "", fmt.Errorf("fake forge: unexpected viewer query %v", args)
	}
	if err := ghcontract.CheckGraphQL(ViewerQuery); err != nil {
		return "", err
	}
	if f.viewerErr != nil {
		return "", f.viewerErr
	}
	if f.viewerAnswer != "" {
		return f.viewerAnswer, nil
	}
	login := f.viewer
	if login == "" {
		login = f.author
	}
	if login == "" {
		login = "author-a"
	}
	return `{"data":{"viewer":{"login":"` + login + `"}}}`, nil
}

// defaultRoles are the permissions the fake forge reports when a test sets
// none: the author can write, and the reviewer maintains.
var defaultRoles = map[string]string{"author-a": `{"permission":"write","role_name":"write","user":{"login":"author-a"}}`,
	"maintainer-b": `{"permission":"write","role_name":"maintain","user":{"login":"maintainer-b"}}`}

// approvedBy is a reviews answer: one APPROVED review of commit by login.
func approvedBy(login, commit string) string {
	return `[{"id":1,"user":{"login":"` + login + `"},"state":"APPROVED","commit_id":"` + commit + `","submitted_at":"2026-10-29T10:00:00Z"}]`
}

// rest answers the forge's REST reads the merge gate makes, as the forge
// does: a GET only (no method, no field), of a resource ghcontract pins.
func (f *fakeForge) rest(args []string) (string, error) {
	if len(args) != 2 {
		return "", fmt.Errorf("fake forge: the merge gate reads with a plain GET, not %v", args)
	}
	prefix := "repos/" + f.owner() + "/"
	path, ok := strings.CutPrefix(args[1], prefix)
	if !ok {
		return "", fmt.Errorf("fake forge: unexpected repository in %v", args)
	}
	switch {
	case strings.HasPrefix(path, "collaborators/") && strings.HasSuffix(path, "/permission"):
		login := strings.TrimSuffix(strings.TrimPrefix(path, "collaborators/"), "/permission")
		roles := f.roles
		if roles == nil {
			roles = defaultRoles
		}
		a, ok := roles[login]
		switch {
		case !ok:
			return "", errors.New("gh: Not Found (HTTP 404)")
		case strings.HasPrefix(a, "!"):
			return "", errors.New(a[1:])
		}
		return a, nil
	case path == "pulls/7/reviews?per_page=100":
		if f.reviewsErr != nil {
			return "", f.reviewsErr
		}
		if f.reviews == "" {
			return approvedBy("maintainer-b", f.head), nil
		}
		return strings.ReplaceAll(f.reviews, "@HEAD@", f.head), nil
	case path == "pulls/7":
		if f.pullErr != nil {
			return "", f.pullErr
		}
		author := f.author
		if author == "" {
			author = "author-a"
		}
		return `{"user":{"login":"` + author + `"},"head":{"sha":"` + f.head + `","ref":"feat/x"}}`, nil
	}
	return "", fmt.Errorf("fake forge: unexpected call %v", args)
}

func (f *fakeForge) run(_ string, args ...string) (string, error) {
	f.calls = append(f.calls, args)
	if f.err != nil {
		return "", f.err
	}
	// The real forge client refuses a --json field it does not have, and so
	// does this one, from gh's own lists.
	if err := ghcontract.Check(args); err != nil {
		return "", err
	}
	// The merge gate's REST reads (facilitator.go).
	if len(args) > 1 && args[0] == "api" && args[1] != "graphql" {
		return f.rest(args)
	}
	switch strings.Join(args[:min(2, len(args))], " ") {
	case "repo view":
		if f.onRepoView != nil {
			f.onRepoView()
		}
		if f.repoViewErr != nil {
			return "", f.repoViewErr
		}
		ssh, def := f.sshURL, f.def
		if ssh == "" {
			ssh = "git@example.com:o/r.git"
		}
		if def == "" {
			def = "main"
		}
		return `{"nameWithOwner":"` + f.owner() + `","url":"` + f.repoURL + `","sshUrl":"` + ssh + `","defaultBranchRef":{"name":"` + def + `"}}`, nil
	case "pr list":
		if slices.Contains(args, "--state=merged") {
			if f.mergedErr != nil {
				return "", f.mergedErr
			}
			if f.merged == "" {
				return "[]", nil
			}
			return f.merged, nil
		}
		if f.opens++; f.opens == f.prsErrAt {
			if f.listErr != nil {
				return "", f.listErr
			}
			return "", errors.New("fake forge: the listing failed")
		}
		if len(f.prsSeq) > 0 {
			a := f.prsSeq[0]
			if len(f.prsSeq) > 1 {
				f.prsSeq = f.prsSeq[1:]
			}
			return a, nil
		}
		if f.prs == "" {
			return "[]", nil
		}
		return f.prs, nil
	case "api graphql":
		if isChecksQuery(args) {
			return f.checksAnswered(args)
		}
		if slices.Contains(args, "query="+ViewerQuery) {
			return f.viewerAnswered(args)
		}
		if slices.Contains(args, "query="+claim.ArmedPullRequestsQuery) {
			return f.armedListing(args)
		}
		if slices.Contains(args, "query="+ArmingsQuery) {
			return f.armingsAnswered(args)
		}
		if slices.Contains(args, "query="+dependsQuery) {
			return f.dependsAnswered(args)
		}
		if slices.Contains(args, "query="+claim.DequeueMutation) {
			if f.dequeueErr != nil {
				return "", f.dequeueErr
			}
			if f.model != nil {
				f.model.dequeue()
			}
			if f.dequeueAnswer != "" {
				return f.dequeueAnswer, nil
			}
			return `{"data":{"dequeuePullRequest":{"clientMutationId":null}}}`, nil
		}
		// The pull request's state is asked of the repository the forge
		// resolved (o/r), through the one pinned query.
		n, ok := strings.CutPrefix(args[len(args)-1], "n=")
		owner, name, _ := strings.Cut(f.owner(), "/")
		if !ok || !slices.Equal(args, prStateArgs(owner, name, n)) {
			return "", fmt.Errorf("fake forge: unexpected query %v", args)
		}
		// The real forge refuses a field its schema lacks, and so does this
		// one, from the schema as ghcontract pins it.
		if err := ghcontract.CheckGraphQL(PRStateQuery); err != nil {
			return "", err
		}
		if f.model != nil {
			a, err := f.model.answer()
			return strings.ReplaceAll(a, "@HEAD@", f.head), err
		}
		if f.answer != "" {
			return strings.ReplaceAll(f.answer, "@HEAD@", f.head), nil
		}
		if len(f.answers) > 0 {
			a := f.answers[0]
			if len(f.answers) > 1 {
				f.answers = f.answers[1:]
			}
			if msg, failed := strings.CutPrefix(a, "!"); failed {
				return "", errors.New(msg)
			}
			return strings.ReplaceAll(a, "@HEAD@", f.head), nil
		}
		if len(f.views) == 0 {
			return "", errors.New("fake forge: no view left")
		}
		v := f.views[0]
		if len(f.views) > 1 {
			f.views = f.views[1:]
		}
		return `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":` + strings.ReplaceAll(v, "@HEAD@", f.head) + `}}}`, nil
	case "pr merge":
		if slices.Contains(args, "--disable-auto") && f.model != nil {
			return "", f.model.disarm()
		}
		if slices.Contains(args, "--disable-auto") && f.disarmErr != nil {
			return "", f.disarmErr
		}
		if slices.Contains(args, "--disable-auto") && (f.failDisarm || (f.failDisarmOf != "" && slices.Contains(args, f.failDisarmOf))) {
			return "", errors.New("fake forge: the disarm failed")
		}
		if slices.Contains(args, "--auto") {
			if f.arms++; f.arms == f.failArm {
				if f.armErr != nil {
					return "", f.armErr
				}
				return "", errors.New("fake forge: the arm failed")
			}
		}
		return "", nil
	}
	return "", fmt.Errorf("fake forge: unexpected call %v", args)
}

// armingsAnswered answers ArmingsQuery on a branch of owner/name, and refuses
// any other arguments and a query the pinned schema does not have.
func (f *fakeForge) armingsAnswered(args []string) (string, error) {
	owner, name, _ := strings.Cut(f.owner(), "/")
	want := []string{"api", "graphql", "-f", "query=" + ArmingsQuery, "-f", "o=" + owner, "-f", "r=" + name}
	if len(args) != len(want)+2 || !slices.Equal(args[:len(want)], want) || args[len(want)] != "-f" || !strings.HasPrefix(args[len(want)+1], "b=") {
		return "", fmt.Errorf("fake forge: unexpected arming read %v", args)
	}
	if err := ghcontract.CheckGraphQL(ArmingsQuery); err != nil {
		return "", err
	}
	if f.armingReads++; f.armingReads == f.armingsErrAt {
		return "", errors.New("fake forge: the arming read failed")
	}
	if f.armingsErr != nil {
		return "", f.armingsErr
	}
	if f.armingsAnswer != "" {
		return f.armingsAnswer, nil
	}
	nodes := "[]"
	if len(f.armings) > 0 {
		nodes = f.armings[0]
		if len(f.armings) > 1 {
			f.armings = f.armings[1:]
		}
	}
	return `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequests":{"nodes":` + nodes + `}}}}`, nil
}

// owner is the forge's owner/name for the repository.
func (f *fakeForge) owner() string {
	if f.nwo == "" {
		return "o/r"
	}
	return f.nwo
}

// called reports whether a call began with prefix.
func (f *fakeForge) called(prefix ...string) int {
	n := 0
	for _, c := range f.calls {
		if len(c) >= len(prefix) && slices.Equal(c[:len(prefix)], prefix) {
			n++
		}
	}
	return n
}

// fixture is a repository whose default branch is on a local bare origin,
// with the branch feat/x one commit ahead of it and checked out.
type fixture struct {
	t        *testing.T
	repo     *gittest.Repo
	bare     string
	forge    *fakeForge
	gitCalls [][]string
	gates    []string
	// gate is what the injected gate does; mint (the default) mints a
	// receipt for the checkout's head.
	gate func(dir string) error
	home string
	// beforeGit runs before each networked git call the landing makes.
	beforeGit func(args []string)
	// slept are the pauses the landing asked for, none of them taken.
	slept []time.Duration
}

func newFixture(t *testing.T, ruleset string) *fixture {
	t.Helper()
	return newFixtureFiles(t, ruleset, nil)
}

// newFixtureFiles is newFixture with files committed on the default branch
// beside the ruleset (its .abcd/config.json, say).
func newFixtureFiles(t *testing.T, ruleset string, files map[string]string) *fixture {
	t.Helper()
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", ".abcd/.work.local/\n")
	repo.Write("Makefile", "preflight:\n\t@true\n")
	if ruleset != "" {
		repo.Write(".abcd/work/rulesets/main-protection.json", ruleset)
	}
	for name, body := range files {
		repo.Write(name, body)
	}
	repo.Commit("the base")
	bare := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, bare)
	repo.Git("remote", "add", "origin", bare)
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
	repo.Git("checkout", "-q", "-b", "feat/x")
	repo.Write("feature.txt", "the change\n")
	repo.Commit("the change")
	f := &fixture{t: t, repo: repo, bare: bare, forge: &fakeForge{repoURL: bare}, home: t.TempDir()}
	f.gate = f.mint
	return f
}

// head is the checkout's HEAD.
func (f *fixture) head() string { return f.repo.Git("rev-parse", "HEAD") }

// mint writes the preflight receipt for dir's HEAD, as `make preflight` does.
func (f *fixture) mint(dir string) error {
	head, err := gitutil.Run(dir, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	p := filepath.Join(dir, filepath.FromSlash(ReceiptsRelDir), head)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, nil, 0o644)
}

func (f *fixture) options() Options {
	return Options{
		Roots: layered.Roots{Repo: f.repo.Root(), Home: f.home},
		Forge: f.forge.run,
		Git: func(dir string, args ...string) (string, error) {
			f.gitCalls = append(f.gitCalls, args)
			if f.beforeGit != nil {
				f.beforeGit(args)
			}
			return gitutil.Net(dir, args...)
		},
		Gate: func(dir string) error {
			f.gates = append(f.gates, dir)
			return f.gate(dir)
		},
		Sleep: func(d time.Duration) { f.slept = append(f.slept, d) },
	}
}

func (f *fixture) land(o Options) (Result, error) {
	f.t.Helper()
	if f.forge.head == "" {
		f.forge.head = f.head()
	}
	return Land(f.repo.Root(), o)
}

// pushes are the push calls the landing made.
func (f *fixture) pushes() [][]string {
	var out [][]string
	for _, c := range f.gitCalls {
		if len(c) > 0 && c[0] == "push" {
			out = append(out, c)
		}
	}
	return out
}

// onOrigin is the branch's tip on the bare origin, "" when it has none.
func (f *fixture) onOrigin(branch string) string {
	out, err := gitutil.Run(f.bare, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	if err != nil {
		return ""
	}
	return out
}

func (f *fixture) prFor(sha string) string {
	return `[{"number":7,"url":"https://example.com/o/r/pull/7","isCrossRepository":false,"headRefOid":"` + sha + `","baseRefName":"main"}]`
}

// step is the result's step named name.
func step(t *testing.T, res Result, name string) Step {
	t.Helper()
	for _, s := range res.Steps {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no %s step in %+v", name, res.Steps)
	return Step{}
}

func wantRefusal(t *testing.T, err error, says string) {
	t.Helper()
	var r *Refusal
	if !errors.As(err, &r) {
		t.Fatalf("err = %v, want a refusal", err)
	}
	if !strings.Contains(r.Error(), says) {
		t.Fatalf("refusal %q does not say %q", r.Error(), says)
	}
}

func TestLandRefusesTheDefaultBranch(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("checkout", "-q", "main")
	_, err := f.land(f.options())
	wantRefusal(t, err, "default branch")
	if len(f.pushes()) != 0 || len(f.gates) != 0 {
		t.Fatalf("pushed %v, gated %v: want neither", f.pushes(), f.gates)
	}
}

// TestLandRefusesABranchNamedLikeAbcdsFolder: a branch named abcd cannot
// stand on origin beside abcd's own folder of branches (dcn-2612021307051685),
// so land refuses it before pushing or gating anything.
func TestLandRefusesABranchNamedLikeAbcdsFolder(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("checkout", "-q", "-b", "abcd")
	_, err := f.land(f.options())
	wantRefusal(t, err, "abcd/ folder")
	if len(f.pushes()) != 0 || len(f.gates) != 0 {
		t.Fatalf("pushed %v, gated %v: want neither", f.pushes(), f.gates)
	}
}

// TestLandRefusesABranchBelowTheSpotcheckStore: a branch below the
// spot-check's store, abcd/spotcheck/x, would stop origin taking the store's
// own branch, so land refuses it before pushing or gating anything.
func TestLandRefusesABranchBelowTheSpotcheckStore(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("checkout", "-q", "-b", "abcd/spotcheck/x")
	_, err := f.land(f.options())
	wantRefusal(t, err, "abcd/ folder")
	if len(f.pushes()) != 0 || len(f.gates) != 0 {
		t.Fatalf("pushed %v, gated %v: want neither", f.pushes(), f.gates)
	}
}

func TestLandRefusesADetachedHead(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("checkout", "-q", "--detach")
	_, err := f.land(f.options())
	wantRefusal(t, err, "detached")
	if len(f.pushes()) != 0 {
		t.Fatalf("pushed %v", f.pushes())
	}
}

func TestLandRefusesADirtyTree(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Write("stray.txt", "uncommitted\n")
	_, err := f.land(f.options())
	wantRefusal(t, err, "uncommitted")
	if len(f.pushes()) != 0 || len(f.gates) != 0 {
		t.Fatalf("pushed %v, gated %v: want neither", f.pushes(), f.gates)
	}
}

func TestABranchCheckedOutNowhereIsRefused(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("branch", "feat/y")
	o := f.options()
	o.Branch = "feat/y"
	_, err := f.land(o)
	wantRefusal(t, err, "not checked out")
}

// The gate runs in the named branch's own checkout, not where land is run.
func TestTheGateRunsInTheNamedBranchsCheckout(t *testing.T) {
	f := newFixture(t, "")
	wt := filepath.Join(t.TempDir(), "wt")
	f.repo.Git("worktree", "add", "-q", "-b", "feat/y", wt, "feat/x")
	f.forge.prs = "[]"
	o := f.options()
	o.Branch = "feat/y"
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.gates) != 1 || fsRealPath(f.gates[0]) != fsRealPath(wt) {
		t.Fatalf("gated in %v, want %s", f.gates, wt)
	}
	if res.Branch != "feat/y" || f.onOrigin("feat/y") == "" {
		t.Fatalf("result %+v; origin holds %q", res, f.onOrigin("feat/y"))
	}
}

func fsRealPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

func TestAReceiptForHeadSkipsTheGate(t *testing.T) {
	f := newFixture(t, "")
	if err := f.mint(f.repo.Root()); err != nil {
		t.Fatal(err)
	}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if len(f.gates) != 0 {
		t.Fatalf("the gate ran in %v, want it skipped", f.gates)
	}
	if s := step(t, res, "gate"); s.Status != StatusSkipped {
		t.Fatalf("gate step %+v, want skipped", s)
	}
}

func TestNoPushWithoutAReceiptAfterTheGate(t *testing.T) {
	f := newFixture(t, "")
	f.gate = func(string) error { return nil } // passes, mints nothing
	_, err := f.land(f.options())
	wantRefusal(t, err, "receipt")
	if len(f.gates) != 1 || len(f.pushes()) != 0 || f.onOrigin("feat/x") != "" {
		t.Fatalf("gated %v, pushed %v: want one gate and no push", f.gates, f.pushes())
	}
}

func TestAFailingGateRefusesAndPushesNothing(t *testing.T) {
	f := newFixture(t, "")
	f.gate = func(string) error { return errors.New("make: *** [preflight] Error 1") }
	_, err := f.land(f.options())
	wantRefusal(t, err, "preflight")
	if len(f.pushes()) != 0 {
		t.Fatalf("pushed %v", f.pushes())
	}
}

func TestAHeadThatMovesDuringTheGateIsRefused(t *testing.T) {
	f := newFixture(t, "")
	f.gate = func(dir string) error {
		f.repo.Write("late.txt", "a late commit\n")
		f.repo.Commit("a late commit")
		return f.mint(dir)
	}
	_, err := f.land(f.options())
	wantRefusal(t, err, "moved")
	if len(f.pushes()) != 0 {
		t.Fatalf("pushed %v", f.pushes())
	}
}

func TestThePushIsPlainAndReachesOrigin(t *testing.T) {
	f := newFixture(t, "")
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	pushes := f.pushes()
	want := []string{"push", "--porcelain", "origin", f.head() + ":refs/heads/feat/x"}
	if len(pushes) != 1 || !slices.Equal(pushes[0], want) {
		t.Fatalf("pushes %v, want exactly %v", pushes, want)
	}
	for _, a := range pushes[0] {
		if a == "--force" || a == "-f" || a == "--no-verify" || strings.HasPrefix(a, "--force") || strings.HasPrefix(a, "+") {
			t.Fatalf("push argument %q forces or skips a hook", a)
		}
	}
	if got := f.onOrigin("feat/x"); got != f.head() {
		t.Fatalf("origin holds feat/x at %q, want %s", got, f.head())
	}
	if s := step(t, res, "push"); s.Status != StatusDone {
		t.Fatalf("push step %+v", s)
	}
}

func TestPushOffPrintsTheCommandAndPushesNothing(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Write(".abcd/config.json", `{"land":{"push":false}}`)
	f.repo.Commit("push off")
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if len(f.pushes()) != 0 || f.onOrigin("feat/x") != "" {
		t.Fatalf("pushed %v", f.pushes())
	}
	s := step(t, res, "push")
	if s.Status != StatusOff || s.Command != "git push origin refs/heads/feat/x:refs/heads/feat/x" || !strings.Contains(s.Note, "repo layer") {
		t.Fatalf("push step %+v, want off naming the repo layer with the command", s)
	}
}

func TestAnOriginThatIsNotTheForgesRepositoryIsRefused(t *testing.T) {
	f := newFixture(t, "")
	f.forge.repoURL = "https://example.com/someone-else/r"
	_, err := f.land(f.options())
	wantRefusal(t, err, "origin")
	if len(f.pushes()) != 0 || len(f.gates) != 0 {
		t.Fatalf("pushed %v, gated %v: the origin is checked before the gate", f.pushes(), f.gates)
	}
}

func TestNoPullRequestPrintsTheCreateCommand(t *testing.T) {
	f := newFixture(t, queueRuleset)
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	s := step(t, res, "enqueue")
	if s.Status != StatusStopped || !strings.HasPrefix(s.Command, "gh pr create --base main --head feat/x --title ") {
		t.Fatalf("enqueue step %+v, want stopped with the create command", s)
	}
	if f.forge.called("pr", "create") != 0 || f.forge.called("pr", "merge") != 0 {
		t.Fatalf("forge calls %v: land opens and arms nothing", f.forge.calls)
	}
}

func TestACrossRepositoryPullRequestIsRefused(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.forge.prs = strings.Replace(f.prFor(f.head()), `"isCrossRepository":false`, `"isCrossRepository":true`, 1)
	_, err := f.land(f.options())
	wantRefusal(t, err, "another repository")
	if f.forge.called("pr", "merge") != 0 {
		t.Fatalf("armed: %v", f.forge.calls)
	}
}

func TestAPullRequestAtAnotherHeadIsNotArmed(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.forge.prs = f.prFor(strings.Repeat("a", 40))
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if s := step(t, res, "enqueue"); s.Status != StatusStopped || f.forge.called("pr", "merge") != 0 {
		t.Fatalf("enqueue step %+v, calls %v: want stopped and unarmed", s, f.forge.calls)
	}
	if s := step(t, res, "enqueue").Note; !strings.Contains(s, "pull it") || !strings.Contains(s, "wait for the forge") {
		t.Fatalf("enqueue note %q: want both remedies, pulling a newer forge head and waiting for an older one", s)
	}
}

const (
	viewBlocked = `{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"BLOCKED","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":null,"headRefOid":"@HEAD@"}`
	viewQueued  = `{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","isInMergeQueue":true,"autoMergeRequest":{"mergeMethod":"MERGE"},"headRefOid":"@HEAD@"}`
	viewCleanUn = `{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":{"mergeMethod":"MERGE"},"headRefOid":"@HEAD@"}`
	viewDirty   = `{"state":"OPEN","mergeable":"CONFLICTING","mergeStateStatus":"DIRTY","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":null,"headRefOid":"@HEAD@"}`
	// viewArmedByOther is a pull request someone else armed (squash), CLEAN
	// and outside the queue.
	viewArmedByOther = `{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":{"mergeMethod":"SQUASH"},"headRefOid":"@HEAD@"}`
)

func TestAQueueBehindApprovalIsArmedAndConfirmed(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewQueued}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if f.forge.called("pr", "merge", "7", "--auto", "--merge", "--match-head-commit="+f.head()) != 1 || f.forge.called("pr", "merge", "7", "--disable-auto") != 0 {
		t.Fatalf("forge calls %v, want one arm pinned to the head and no toggle", f.forge.calls)
	}
	s := step(t, res, "enqueue")
	if s.Status != StatusDone || !strings.Contains(s.Note, "in the merge queue") {
		t.Fatalf("enqueue step %+v, want armed and confirmed queued", s)
	}
}

func TestAnArmedPullRequestStillOutOfTheQueueSaysWhatHoldsIt(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewArmed}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if f.forge.called("pr", "merge", "7", "--disable-auto") != 0 {
		t.Fatalf("toggled a pull request that is not CLEAN: %v", f.forge.calls)
	}
	if s := step(t, res, "enqueue"); !strings.Contains(s.Note, "BLOCKED") {
		t.Fatalf("enqueue step %+v, want what holds it named", s)
	}
}

func TestAConflictingPullRequestIsRefusedUnarmed(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewDirty}
	_, err := f.land(f.options())
	wantRefusal(t, err, "conflict")
	if f.forge.called("pr", "merge") != 0 {
		t.Fatalf("armed: %v", f.forge.calls)
	}
}

// With no merge queue gating the default branch, an armed merge is the
// forge's auto-merge (a merge commit), and the landing does not wait for or
// toggle a queue entry.
func TestNoQueueArmsAutoMerge(t *testing.T) {
	f := newFixture(t, noQueueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewArmed}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	s := step(t, res, "enqueue")
	if f.forge.called("pr", "merge", "7", "--auto", "--merge", "--match-head-commit="+f.head()) != 1 || s.Status != StatusDone ||
		!strings.Contains(s.Note, "no merge queue gates main") || strings.Contains(s.Note, "merge queue yet") ||
		!strings.Contains(s.Note, "the forge merges it once its required checks pass") {
		t.Fatalf("enqueue step %+v, calls %v: want auto-merge armed with no queue to wait on", s, f.forge.calls)
	}
}

// Where the forge refuses auto-merge (a repository that leaves it off) and no
// queue gates the default branch, the landing says so and arms nothing.
func TestNoQueueAndAutoMergeRefusedIsSaid(t *testing.T) {
	f := newFixture(t, noQueueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked}
	f.forge.failArm = 1
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if s := step(t, res, "enqueue"); s.Status != StatusLeft || !strings.Contains(s.Note, "refused to arm its auto-merge") {
		t.Fatalf("enqueue step %+v: want the forge's refusal said", s)
	}
}

// The forge client's own text in a refusal is cleaned and bounded where land
// reads it (forge), on the listing of the branch's pull requests and on the
// arming: no control character, no URL credential, at most
// maxForgeErrorText bytes.
func TestTheForgeClientsTextIsCleanedAndBounded(t *testing.T) {
	raw := errors.New("gh: \x1b[2Jboom https://user:s3cret@example.invalid/x " + strings.Repeat("y", 600))
	check := func(t *testing.T, err error) {
		t.Helper()
		var r *Refusal
		if !errors.As(err, &r) {
			t.Fatalf("err = %v, want a refusal", err)
		}
		if !strings.HasPrefix(r.Reason, "gh: ?[2Jboom https://") || strings.ContainsAny(r.Reason, "\x1b") ||
			strings.Contains(r.Reason, "s3cret") || len(r.Reason) > maxForgeErrorText {
			t.Fatalf("reason %d bytes: %q", len(r.Reason), r.Reason)
		}
	}
	t.Run("the listing", func(t *testing.T) {
		f := newFixture(t, queueRuleset)
		f.forge.prs = f.prFor(f.head())
		f.forge.prsErrAt = 1
		f.forge.listErr = raw
		_, err := f.land(f.options())
		check(t, err)
	})
	t.Run("the arming", func(t *testing.T) {
		f := newFixture(t, queueRuleset)
		f.forge.prs = f.prFor(f.head())
		f.forge.views = []string{viewBlocked}
		f.forge.failArm = 1
		f.forge.armErr = raw
		_, err := f.land(f.options())
		check(t, err)
		if f.forge.called("pr", "merge", "7", "--auto") != 1 {
			t.Fatalf("calls %v: want the one arming that failed", f.forge.calls)
		}
	})
}

// Ruling AM1 is retired: a ruleset's approval rule no longer decides the
// arming. A queue no rule guards arms once the forge holds a counted approval
// (the fake's default), and one whose rule asks for an approval waits, in
// human mode, while none counts.
func TestTheRulesetsApprovalRuleNoLongerDecides(t *testing.T) {
	f := newFixture(t, unreviewedQueueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewQueued}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if s := step(t, res, "enqueue"); f.forge.called("pr", "merge", "7", "--auto", "--merge") != 1 || s.Status != StatusDone {
		t.Fatalf("enqueue step %+v, calls %v: an approved head arms though no rule asks for approval", s, f.forge.calls)
	}

	g := newFixture(t, queueRuleset)
	g.forge.prs = g.prFor(g.head())
	g.forge.reviews = "[]"
	res, err = g.land(g.options())
	if err != nil {
		t.Fatal(err)
	}
	if s := step(t, res, "enqueue"); g.forge.called("pr", "merge") != 0 || s.Status != StatusLeft || !strings.Contains(s.Note, "technical facilitator's approval") {
		t.Fatalf("enqueue step %+v, calls %v: a rule asking for approval arms nothing while none counts", s, g.forge.calls)
	}
}

// The rule is read at the merge base with the default branch: a ruleset the
// branch itself adds cannot choose its own merge's method.
func TestARulesetOnTheBranchTipDoesNotDecideTheMerge(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Write(".abcd/work/rulesets/main-protection.json", strings.Replace(queueRuleset, `"MERGE"`, `"SQUASH"`, 1))
	f.repo.Commit("a ruleset the branch adds")
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewArmed}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if s := step(t, res, "enqueue"); f.forge.called("pr", "merge", "7", "--auto", "--squash") != 0 || f.forge.called("pr", "merge", "7", "--auto", "--merge") != 1 ||
		!strings.Contains(s.Note, "no merge queue gates") {
		t.Fatalf("enqueue step %+v, calls %v: want the base's rule (no queue), not the branch's squash queue", s, f.forge.calls)
	}
}

func TestEnqueueOffArmsNothing(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewQueued}
	o := f.options()
	o.NoEnqueue = true
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	s := step(t, res, "enqueue")
	if f.forge.called("pr", "merge") != 0 || s.Status != StatusOff || !strings.Contains(s.Note, "--no-enqueue") {
		t.Fatalf("enqueue step %+v, calls %v", s, f.forge.calls)
	}
	if f.onOrigin("feat/x") != f.head() {
		t.Fatal("the push should still run with only enqueue off")
	}
}

func TestARepositoryWithNoPreflightTargetGetsNoPush(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Remove("Makefile")
	f.repo.Commit("no preflight")
	o := f.options()
	o.Gate = nil // the default gate, which looks for the target before running anything
	_, err := f.land(o)
	wantRefusal(t, err, "no preflight")
	if len(f.pushes()) != 0 {
		t.Fatalf("pushed %v", f.pushes())
	}
}

// M1: the push sends the commit the gate checked, not whatever the branch
// names when the push runs, even when the branch moves after a skipped gate.
func TestThePushSendsTheGatedCommitWhenTheBranchMovesAfterTheGate(t *testing.T) {
	f := newFixture(t, "")
	gated := f.head()
	if err := f.mint(f.repo.Root()); err != nil {
		t.Fatal(err)
	}
	f.beforeGit = func(args []string) {
		if args[0] == "push" {
			f.repo.Write("late.txt", "a late commit\n")
			f.repo.Commit("a late commit")
			f.beforeGit = nil
		}
	}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if got := f.onOrigin("feat/x"); got != gated {
		t.Fatalf("origin holds feat/x at %q, want the gated %s", got, gated)
	}
	if s := step(t, res, "push"); res.Head != gated || res.Pushed != gated || !strings.Contains(s.Note, short(gated)) {
		t.Fatalf("result head %s pushed %s, push step %+v: want the gated %s reported", res.Head, res.Pushed, s, gated)
	}
}

// M1: a branch that moves while the origin is checked still pushes only the
// commit the receipt names.
func TestThePushSendsTheGatedCommitWhenTheBranchMovesDuringTheOriginCheck(t *testing.T) {
	f := newFixture(t, "")
	gated := f.head()
	if err := f.mint(f.repo.Root()); err != nil {
		t.Fatal(err)
	}
	f.forge.onRepoView = func() {
		f.repo.Write("late.txt", "a late commit\n")
		f.repo.Commit("a late commit")
		f.forge.onRepoView = nil
	}
	res, err := f.land(f.options())
	if err != nil {
		var r *Refusal
		if !errors.As(err, &r) {
			t.Fatal(err)
		}
	}
	if got := f.onOrigin("feat/x"); got != "" && got != gated {
		t.Fatalf("origin holds feat/x at %q, which no gate checked (gated %s)", got, gated)
	}
	if res.Pushed != "" && res.Pushed != f.onOrigin("feat/x") {
		t.Fatalf("reported pushed %s, origin holds %q", res.Pushed, f.onOrigin("feat/x"))
	}
}

// M2: a re-run once the branch has merged reports it landed, and pushes,
// gates and queues nothing, so the deleted branch is not recreated.
func TestARerunAfterTheMergeReportsLanded(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.repo.Git("push", "-q", "origin", "feat/x:main")
	f.forge.prs = f.prFor(f.head())
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if len(f.pushes()) != 0 || len(f.gates) != 0 || f.onOrigin("feat/x") != "" {
		t.Fatalf("pushed %v, gated %v, origin feat/x %q: want nothing after the merge", f.pushes(), f.gates, f.onOrigin("feat/x"))
	}
	if f.forge.called("pr") != 0 {
		t.Fatalf("forge calls %v: want no pull request asked for or armed", f.forge.calls)
	}
	if !res.Landed || len(res.Steps) != 1 || res.Steps[0].Status != StatusLanded {
		t.Fatalf("result %+v, want one landed step", res)
	}
}

// M3: the forge's own default branch decides, not the checkout's possibly
// stale origin/HEAD.
func TestAForgeDefaultThatDiffersFromTheLocalOneIsRefused(t *testing.T) {
	f := newFixture(t, "")
	f.forge.def = "develop"
	_, err := f.land(f.options())
	wantRefusal(t, err, "develop")
	if len(f.pushes()) != 0 || len(f.gates) != 0 {
		t.Fatalf("pushed %v, gated %v: want neither", f.pushes(), f.gates)
	}
}

// M3, the reproduction: the forge's default was renamed to develop after the
// clone, and land is run on develop.
func TestTheForgesDefaultBranchIsNeverPushed(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("checkout", "-q", "-b", "develop")
	f.forge.def = "develop"
	_, err := f.land(f.options())
	wantRefusal(t, err, "default branch")
	if len(f.pushes()) != 0 || len(f.gates) != 0 || f.onOrigin("develop") != "" {
		t.Fatalf("pushed %v, gated %v: want neither", f.pushes(), f.gates)
	}
}

// M3: a forge that cannot be asked gets no push and no gate.
func TestAForgeThatCannotBeAskedGetsNoPush(t *testing.T) {
	f := newFixture(t, "")
	f.forge.err = errors.New("gh: could not resolve host")
	_, err := f.land(f.options())
	wantRefusal(t, err, "nothing was gated or pushed")
	if len(f.pushes()) != 0 || len(f.gates) != 0 {
		t.Fatalf("pushed %v, gated %v: want neither", f.pushes(), f.gates)
	}
}

// m1: an arming pinned to the head, re-checked in the confirming view.
func TestAHeadThatMovesOnTheForgeAfterArmingIsRefused(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.forge.prs = f.prFor(f.head())
	moved := `{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"BLOCKED","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":{"mergeMethod":"MERGE"},"headRefOid":"` + strings.Repeat("b", 40) + `"}`
	f.forge.views = []string{viewBlocked, moved}
	_, err := f.land(f.options())
	wantRefusal(t, err, "--disable-auto")
}

// m2: a fork's pull request from a branch of the same name does not block
// the branch's own.
func TestAForksPullRequestDoesNotBlockTheBranchsOwn(t *testing.T) {
	f := newFixture(t, queueRuleset)
	fork := `{"number":8,"url":"https://example.com/o/r/pull/8","isCrossRepository":true,"headRefOid":"` + strings.Repeat("c", 40) + `","baseRefName":"main"}`
	f.forge.prs = "[" + fork + "," + strings.TrimPrefix(f.prFor(f.head()), "[")
	f.forge.views = []string{viewBlocked, viewQueued}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if res.PR != 7 || f.forge.called("pr", "merge", "7", "--auto") != 1 || f.forge.called("pr", "merge", "8") != 0 {
		t.Fatalf("result %+v, calls %v: want #7 armed and the fork's left alone", res, f.forge.calls)
	}
	if f.forge.called("pr", "list", "--head=feat/x", "--state=open", "--json=number,url,isCrossRepository,headRefOid,baseRefName", "--limit=20") != 1 {
		t.Fatalf("calls %v: want the listing raised to 20", f.forge.calls)
	}
}

// m3: every fetch and push URL of origin must be the forge's repository.
func TestEveryOriginURLMustBeTheForgesRepository(t *testing.T) {
	for _, add := range [][]string{
		{"remote", "set-url", "--add", "origin", "https://example.com/someone-else/r"},
		{"remote", "set-url", "--add", "--push", "origin", "https://example.com/someone-else/r"},
	} {
		f := newFixture(t, "")
		if add[3] == "--push" {
			f.repo.Git("remote", "set-url", "--add", "--push", "origin", f.bare)
		}
		f.repo.Git(add...)
		_, err := f.land(f.options())
		wantRefusal(t, err, "someone-else")
		if len(f.pushes()) != 0 {
			t.Fatalf("%v: pushed %v", add, f.pushes())
		}
	}
}

// m5: an off in the landed branch's own checkout counts, even when land is
// run from another checkout.
func TestTheBranchsOwnCheckoutCanTurnAnActOff(t *testing.T) {
	f := newFixture(t, "")
	wt := filepath.Join(t.TempDir(), "wt")
	f.repo.Git("worktree", "add", "-q", "-b", "feat/y", wt, "feat/x")
	if err := os.MkdirAll(filepath.Join(wt, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, ".abcd", "config.json"), []byte(`{"land":{"push":false}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	f.repo.Git("-C", wt, "add", "-A")
	f.repo.Git("-C", wt, "commit", "-q", "-m", "push off on feat/y")
	o := f.options()
	o.Branch = "feat/y"
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Push.On || f.onOrigin("feat/y") != "" {
		t.Fatalf("push %+v, origin feat/y %q: want the branch checkout's off honoured", res.Push, f.onOrigin("feat/y"))
	}
}

// m6: an arming someone else made is left as it is, reported, and its queue
// state confirmed; land neither re-arms nor toggles it.
func TestAnArmingSomeoneElseMadeIsLeftAlone(t *testing.T) {
	f := newFixture(t, queueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewArmedByOther}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if f.forge.called("pr", "merge") != 0 {
		t.Fatalf("forge calls %v: want the other arming untouched", f.forge.calls)
	}
	if s := step(t, res, "enqueue"); !strings.Contains(s.Note, "already armed") || !strings.Contains(s.Note, "CLEAN") {
		t.Fatalf("enqueue step %+v, want the arming reported and its queue state named", s)
	}
}

// m11: a push git refused names git's own per-ref rejection.
func TestARefusedPushNamesTheRejection(t *testing.T) {
	f := newFixture(t, "")
	diverged := f.repo.Git("commit-tree", "-p", "main", "-m", "diverged", "main^{tree}")
	f.repo.Git("push", "-q", "origin", diverged+":refs/heads/feat/x")
	_, err := f.land(f.options())
	wantRefusal(t, err, "[rejected]")
}

// m12: an ssh host alias is refused, saying so plainly.
func TestAnSSHHostAliasIsRefusedNamingIt(t *testing.T) {
	f := newFixture(t, "")
	f.forge.repoURL = "https://example.com/o/r"
	f.repo.Git("remote", "set-url", "origin", "git@example-work:o/r.git")
	_, err := f.land(f.options())
	wantRefusal(t, err, "example-work")
	wantRefusal(t, err, "alias")
	wantRefusal(t, err, "insteadOf")
}

// m15: the merge rule is read at origin's default branch as fetched, so a
// ruleset the default branch gained after the branch was cut counts.
func TestTheMergeRuleIsReadAtTheFetchedDefaultBranch(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("checkout", "-q", "main")
	f.repo.Write(".abcd/work/rulesets/main-protection.json", queueRuleset)
	f.repo.Commit("the default branch gains a ruleset")
	f.repo.Git("push", "-q", "origin", "main")
	f.repo.Git("checkout", "-q", "feat/x")
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewQueued}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if s := step(t, res, "enqueue"); f.forge.called("pr", "merge", "7", "--auto", "--merge") != 1 || s.Status != StatusDone {
		t.Fatalf("enqueue step %+v, calls %v: want the fetched default branch's rule to arm it", s, f.forge.calls)
	}
}

// m10: with both acts off the preflight never runs.
func TestBothActsOffRunsNoGate(t *testing.T) {
	f := newFixture(t, "")
	o := f.options()
	o.NoPush, o.NoEnqueue = true, true
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.gates) != 0 || len(f.forge.calls) != 0 {
		t.Fatalf("gated %v, forge calls %v: want neither with both acts off", f.gates, f.forge.calls)
	}
	if s := step(t, res, "gate"); s.Status != StatusSkipped {
		t.Fatalf("gate step %+v, want skipped", s)
	}
	// Nothing asked the forge or origin, so no default branch is claimed.
	if res.Default != "" {
		t.Fatalf("default %q with both acts off: want none claimed, since neither the forge nor origin was asked", res.Default)
	}
}

// M1: a branch whose upstream is origin's default branch (as `git worktree
// add -b B <path> origin/main` sets it), under push.default=upstream, is
// pushed to its own name only: land names the destination ref itself and
// never reads @{u} or the configured upstream.
func TestABranchTrackingTheDefaultBranchPushesOnlyToItsOwnName(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("config", "branch.feat/x.remote", "origin")
	f.repo.Git("config", "branch.feat/x.merge", "refs/heads/main")
	f.repo.Git("config", "push.default", "upstream")
	mainBefore := f.onOrigin("main")
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	if got := f.onOrigin("main"); got != mainBefore {
		t.Fatalf("origin's main moved from %s to %s", mainBefore, got)
	}
	if got := f.onOrigin("feat/x"); got != f.head() || res.Pushed != f.head() {
		t.Fatalf("origin feat/x %q, pushed %q: want the gated %s", got, res.Pushed, f.head())
	}
	for _, p := range f.pushes() {
		if p[len(p)-1] != f.head()+":refs/heads/feat/x" {
			t.Fatalf("push %v names a destination other than refs/heads/feat/x", p)
		}
	}
}

// TestLandMovesNoHeadAndWritesNoTrailer (itd-2610301850454860, decision 5): abcd
// adds nothing to a person's branch. The gate, the push and the arming all name
// the head the person made, so the branch's tip is the same before and after
// Land, and no commit on it carries an `Admitted-by:` line.
func TestLandMovesNoHeadAndWritesNoTrailer(t *testing.T) {
	f := newFixture(t, queueRuleset)
	before := f.head()
	f.forge.prs = f.prFor(before)
	f.forge.views = []string{viewBlocked, viewQueued}
	if _, err := f.land(f.options()); err != nil {
		t.Fatal(err)
	}
	if after := f.head(); after != before {
		t.Fatalf("Land moved the branch from %s to %s", before, after)
	}
	if got := f.repo.Git("rev-parse", "refs/heads/feat/x"); got != before {
		t.Fatalf("the branch is at %s, not the head the person made, %s", got, before)
	}
	if got := f.onOrigin("feat/x"); got != before {
		t.Fatalf("origin holds %s, not the head the person made, %s", got, before)
	}
	msgs := f.repo.Git("log", "--format=%B", "origin/main.."+before)
	if strings.Contains(strings.ToLower(msgs), "admitted-by") {
		t.Fatalf("a commit on the person's branch carries an Admitted-by: line:\n%s", msgs)
	}
}
