package loop

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/ghcontract"
	"github.com/intentdriven/abcd/internal/gittest"
)

// queueRuleset is a ruleset mirror that gates the default branch through a
// merge queue merging with method, behind a pull-request rule requiring one
// approving review, as .abcd/work/rulesets/ holds it.
func queueRuleset(method string) string {
	return `{"bypass_actors":[],"conditions":{"ref_name":{"exclude":[],"include":["~DEFAULT_BRANCH"]}},` +
		`"enforcement":"active","name":"main protection","rules":[{"type":"deletion"},` +
		`{"parameters":{"required_approving_review_count":1},"type":"pull_request"},` +
		`{"parameters":{"merge_method":"` + method + `","grouping_strategy":"ALLGREEN"},"type":"merge_queue"}],"target":"branch"}` + "\n"
}

// unreviewedQueueRuleset gates the default branch through a merge queue with
// no rule requiring a person's approval.
func unreviewedQueueRuleset(method string) string {
	return `{"bypass_actors":[],"conditions":{"ref_name":{"exclude":[],"include":["~DEFAULT_BRANCH"]}},` +
		`"enforcement":"active","name":"main protection","rules":[{"type":"deletion"},` +
		`{"parameters":{"merge_method":"` + method + `","grouping_strategy":"ALLGREEN"},"type":"merge_queue"}],"target":"branch"}` + "\n"
}

// noQueueRuleset gates the default branch with no merge queue.
const noQueueRuleset = `{"bypass_actors":[],"conditions":{"ref_name":{"exclude":[],"include":["~DEFAULT_BRANCH"]}},` +
	`"enforcement":"active","name":"main protection","rules":[{"type":"deletion"},{"type":"non_fast_forward"}],"target":"branch"}` + "\n"

// stubGH is a forge client that records every call in gh.log beside it and
// answers from files there: pr.json (the open pull requests), adopt.json (a
// pull request as `implement adopt` views it), view.json (an adopted pull
// request a drain views by its number), body.md (the
// body the forge holds), state (the pull request's state), mergeable.json (its
// mergeability; MERGEABLE when absent), footer (a line the
// "harness" appends to a body at creation), refuse-disarm (present, the forge
// refuses to withdraw an armed merge), refuse-rearm (present, the forge
// refuses every arming, `pr merge --auto`), refuse-list (present, the forge's
// listing of pull requests fails). It never reaches a network, and it
// refuses a --json field the real forge client refuses (ghcontract).
//
// It answers the merge gate's REST reads as the forge does, a GET only: the
// pull request's author (author-a, or the account in author), each account's
// permission (role-<login> holds the answer; author-a writes and every
// maintainer-<n> maintains, and any other account is the forge's 404), and
// the reviews (reviews.json; with approved present, an approval of each head
// the bare origin holds, each by a maintainer of its own, since every lane's
// pull request is #7 here; else none).
//
// It answers the merge-queue watch (queue.go): the queue state query from
// queue.json (else the pull request armed and in the queue), the enqueue
// call by leaving enqueued beside it (refuse-enqueue present, the forge
// refuses it), the merge queue's runs from runs.json and a commit's check
// runs from checkruns.json (else none of either). The runs are listed only
// through a --jq filter after the path (iss-2611201352116252), which it
// records in runs.jq and does not apply: runs.json holds the listing as the
// filter leaves it. A plain GET of the runs is an unexpected call.
var stubGH = "#!/bin/sh\n" + ghcontract.Shell() + stubGHBody

// stubGHBody is stubGH after the field check's definition.
const stubGHBody = `d="$(cd "$(dirname "$0")" && pwd)"
printf '%s\n' "$*" >> "$d/gh.log"
ghcontract_check "$@"
body_from() {
  while [ $# -gt 0 ]; do
    case "$1" in
      --body-file) shift; cat "$1" > "$d/body.md" ;;
      --body-file=*) cat "${1#--body-file=}" > "$d/body.md" ;;
    esac
    shift
  done
}
case "$1 $2" in
  "pr list")
    if [ -f "$d/refuse-list" ]; then echo "stub gh: the forge could not list" >&2; exit 1; fi
    if [ -f "$d/pr.json" ]; then cat "$d/pr.json"; else echo '[]'; fi ;;
  "pr create")
    body_from "$@"
    if [ -f "$d/footer" ]; then cat "$d/footer" >> "$d/body.md"; fi
    echo '[{"number":7,"url":"https://example.com/o/r/pull/7"}]' > "$d/pr.json"
    echo "https://example.com/o/r/pull/7" ;;
  "pr view")
    case "$*" in
      *isCrossRepository*) cat "$d/adopt.json" ;;
      *autoMergeRequest*) if [ -f "$d/view.json" ]; then cat "$d/view.json"; else echo "stub gh: no such pull request" >&2; exit 1; fi ;;
      *mergeable*) if [ -f "$d/mergeable.json" ]; then cat "$d/mergeable.json"; else echo '{"mergeable":"MERGEABLE","mergeStateStatus":"CLEAN"}'; fi ;;
      *state*) if [ -f "$d/state" ]; then cat "$d/state"; else echo OPEN; fi ;;
      *) cat "$d/body.md" ;;
    esac ;;
  "pr edit") body_from "$@" ;;
  "pr merge")
    case "$*" in
      *--disable-auto*) if [ -f "$d/refuse-disarm" ]; then echo "stub gh: the forge refused" >&2; exit 1; fi ;;
      *--auto*) if [ -f "$d/refuse-rearm" ]; then echo "stub gh: the forge refused the arming" >&2; exit 1; fi ;;
    esac ;;
  "pr close") : ;;
  "api graphql")
    case "$*" in
      *headRefName*)
        if [ -f "$d/refuse-armings" ]; then echo "stub gh: the forge could not list the armings" >&2; exit 1; fi
        if [ -f "$d/armings.json" ]; then cat "$d/armings.json"
        else echo '{"data":{"viewer":{"login":"author-a"},"repository":{"pullRequests":{"pageInfo":{"hasNextPage":false},"nodes":[]}}}}'; fi ;;
      *dequeuePullRequest*)
        if [ -f "$d/refuse-dequeue" ]; then echo "stub gh: the forge could not dequeue the pull request" >&2; exit 1; fi
        echo '{"data":{"dequeuePullRequest":{"clientMutationId":null}}}' ;;
      *enqueuePullRequest*)
        if [ -f "$d/refuse-enqueue" ]; then echo "stub gh: GraphQL: the forge could not enqueue the pull request" >&2; exit 1; fi
        : > "$d/enqueued"
        echo '{"data":{"enqueuePullRequest":{"clientMutationId":null}}}' ;;
      *QUEUE_EVENT*)
        if [ -f "$d/queue.json" ]; then cat "$d/queue.json"
        else echo '{"data":{"repository":{"pullRequest":{"id":"PR_stub7","state":"OPEN","headRefOid":"","isInMergeQueue":true,"mergeQueueEntry":{"state":"QUEUED","position":1},"autoMergeRequest":{"mergeMethod":"MERGE","enabledAt":"2026-01-01T00:00:00Z"},"mergeStateStatus":"CLEAN","timelineItems":{"nodes":[]}}}}}'; fi ;;
      *) echo "stub gh: unexpected call: $*" >&2; exit 1 ;;
    esac ;;
  "api "*)
    if [ $# -eq 4 ] && [ "$2" = "repos/{owner}/{repo}/actions/runs?event=merge_group&per_page=100" ] && [ "$3" = "--jq" ]; then
      printf '%s' "$4" > "$d/runs.jq"
      if [ -f "$d/runs.json" ]; then cat "$d/runs.json"; else echo '{"workflow_runs":[]}'; fi
      exit 0
    fi
    if [ $# -ne 2 ]; then echo "stub gh: the merge gate reads with a plain GET" >&2; exit 1; fi
    case "$2" in
      "repos/{owner}/{repo}/pulls/7")
        author=author-a; [ -f "$d/author" ] && author="$(cat "$d/author")"
        printf '{"user":{"login":"%s"}}\n' "$author" ;;
      "repos/{owner}/{repo}/pulls/7/reviews?per_page=100")
        if [ -f "$d/reviews.json" ]; then cat "$d/reviews.json"
        elif [ -f "$d/approved" ]; then
          git ls-remote origin 'refs/heads/*' | awk 'BEGIN { printf "[" } { printf "%s{\"user\":{\"login\":\"maintainer-%d\"},\"state\":\"APPROVED\",\"commit_id\":\"%s\"}", (NR > 1 ? "," : ""), NR, $1 } END { print "]" }'
        else echo '[]'; fi ;;
      "repos/{owner}/{repo}/collaborators/"*/permission)
        login="${2#repos/\{owner\}/\{repo\}/collaborators/}"; login="${login%/permission}"
        if [ -f "$d/role-$login" ]; then cat "$d/role-$login"
        else case "$login" in
          author-a) echo '{"permission":"write","role_name":"write"}' ;;
          maintainer-*) echo '{"permission":"write","role_name":"maintain"}' ;;
          *) echo "gh: Not Found (HTTP 404)" >&2; exit 1 ;;
        esac; fi ;;
      "repos/{owner}/{repo}/commits/"*"/check-runs?per_page=100")
        if [ -f "$d/checkruns.json" ]; then cat "$d/checkruns.json"; else echo '{"check_runs":[]}'; fi ;;
      *) echo "stub gh: unexpected call: $*" >&2; exit 1 ;;
    esac ;;
  *) echo "stub gh: unexpected call: $*" >&2; exit 1 ;;
esac
`

// installStubGH writes the stub forge client into gh. Where a ruleset given
// asks for an approving review, the forge holds one of the head by a
// maintainer other than the author (approved), as a person gave it.
func installStubGH(t *testing.T, gh string, rulesets ...string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(gh, "gh"), []byte(stubGH), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, r := range rulesets {
		if approvingReview.MatchString(r) {
			if err := os.WriteFile(filepath.Join(gh, "approved"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
}

// approvingReview is a pull-request rule asking for one approving review or
// more.
var approvingReview = regexp.MustCompile(`"required_approving_review_count":\s*[1-9]`)

// landFixture is a repository whose default branch is on a local bare
// remote, with a stub forge client first on PATH, an open capture the lane
// will fix, and the ruleset mirror given.
type landFixture struct {
	repo   *gittest.Repo
	bare   string
	gh     string
	issue  string
	runID  string
	stages Stages
	// model is the model the lane's receipt reports.
	model string
	// world is where the fixture stands.
	world *fixtureWorld
	// also is issues the lane's receipt declares fixed beside its own.
	also []string
	// note is the receipt's resolution note; "" is the usual one.
	note string
}

func newLandFixture(t *testing.T, ruleset string) *landFixture {
	t.Helper()
	files := map[string]string{}
	if ruleset != "" {
		files[".abcd/work/rulesets/main-protection.json"] = ruleset
	}
	return newLandFixtureWith(t, files)
}

// newLandFixtureWith is newLandFixture with the files given (the ruleset
// mirror, a CODEOWNERS file) committed at the lane's base.
func newLandFixtureWith(t *testing.T, files map[string]string) *landFixture {
	t.Helper()
	return newLandFixtureThen(t, files, "", nil)
}

// newLandFixtureThen is newLandFixtureWith with then run on the repository
// once the lane's issue is captured, given the issue record's file name, and
// before the base commit; key names what then does.
func newLandFixtureThen(t *testing.T, files map[string]string, key string, then func(*gittest.Repo, string)) *landFixture {
	t.Helper()
	type built struct{ issue, runID string }
	v, w := builtOnce(t, worldKey("newLandFixtureWith", sortedFiles(files), key), func(w *fixtureWorld) built {
		repo := loopRepo(t, readyIntent("impact: additive\n", settledQuestions), specWithSteps(""))
		asPatInEnv(t)
		repo.Write("AGENTS.md", agentsMarked)
		for name, body := range files {
			repo.Write(name, body)
		}
		c, err := capture.Capture(capture.CaptureRequest{RepoRoot: repo.Root(), Text: "The widget refuses a blank name.",
			Severity: "minor", Category: "ux", Source: "agent-observation", FoundDuring: "a landing test",
			Remedy: "accept a blank name as absent"})
		if err != nil {
			t.Fatalf("capturing the issue the lane fixes: %v", err)
		}
		if then != nil {
			then(repo, filepath.Base(c.Path))
		}
		repo.Commit("the record")

		gittest.InitBare(t, w.bare)
		repo.Git("remote", "add", "origin", w.bare)
		repo.Git("push", "-q", "origin", "main")
		repo.Git("fetch", "-q", "origin")

		var rulesets []string
		for _, body := range files {
			rulesets = append(rulesets, body)
		}
		installStubGH(t, w.gh, rulesets...)
		w.putGHFirst(t)

		// The fixture's run holds no reservation: a test that wants one takes it
		// (reserveRun), at the time it chooses.
		start, err := Start(repo.Root(), "itd-10", Options{noReserve: true})
		if err != nil {
			t.Fatal(err)
		}
		return built{issue: c.ID, runID: start.RunID}
	})
	asPatInEnv(t)
	w.putGHFirst(t)
	return &landFixture{repo: w.repo, bare: w.bare, gh: w.gh, issue: v.issue, runID: v.runID, stages: DefaultStages(),
		model: "claude-mythos-5", world: w}
}

// walked is walk, from newLandFixture, once a process per fixture and model;
// walkedOnce says when a test can use it.
func (f *landFixture) walked(t *testing.T, name string, walk func(t *testing.T) Lane) Lane {
	t.Helper()
	walkedOnce(t, f.world, worldKey(name, f.model), func() struct{} {
		walk(t)
		return struct{}{}
	})
	return currentLane(t, f.repo, f.runID)
}

// validatedOnce is validated on a fixture nothing has touched but its model.
func (f *landFixture) validatedOnce(t *testing.T) Lane {
	t.Helper()
	return f.walked(t, "validated", f.validated)
}

// toArmOnce is toArm on a fixture nothing has touched but its model.
func (f *landFixture) toArmOnce(t *testing.T) Lane {
	t.Helper()
	return f.walked(t, "toArm", f.toArm)
}

// landedToArmedOnce is landedToArmed on a fixture nothing has touched but its
// model.
func (f *landFixture) landedToArmedOnce(t *testing.T) Lane {
	t.Helper()
	return f.walked(t, "landedToArmed", f.landedToArmed)
}

// validated drives the run's lane through its implement stage, with a receipt
// that declares the capture fixed by the lane's commit, and a passing round.
func (f *landFixture) validated(t *testing.T) Lane {
	t.Helper()
	repo, id := f.repo, f.runID
	stepTo(t, repo, id, f.stages, StageImplement)
	res, err := advance(repo.Root(), id, f.stages, Options{})
	if err != nil || res.Awaiting == nil {
		t.Fatalf("the implement stage awaits an implementer: %+v %v", res, err)
	}
	l := currentLane(t, repo, id)
	dir := filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), id, l.ID)
	sha := laneCommit(t, repo, l, "one.txt")
	rc := goodReceipt(t, id, l, dir, sha)
	var resolves []map[string]string
	note := f.note
	if note == "" {
		note = "a blank name reads as absent"
	}
	for _, issue := range append([]string{f.issue}, f.also...) {
		resolves = append(resolves, map[string]string{"issue": issue, "commit": sha, "note": note,
			"impact": "fix", "grounds": "pursued: a blank name is accepted; shown wrong if the widget still refuses one"})
	}
	path := writeReceipt(t, dir, map[string]any{
		"schema_version": rc.SchemaVersion, "run_id": rc.RunID, "lane": rc.Lane, "branch": rc.Branch,
		"commits": rc.Commits, "definition_of_done": rc.DefinitionOfDone, "report": rc.Report, "model": f.model,
		"resolves": resolves,
	})
	if _, err := Receipt(repo.Root(), id, path, f.stages, Options{}); err != nil {
		t.Fatalf("a receipt declaring a fixed capture verifies: %v", err)
	}
	passRound(t, repo, id, f.stages, RoleRuthless, RoleSecurity, RoleAuditor)
	return stepTo(t, repo, id, f.stages, StageLand)
}

// step advances the run once and fails the test on an error.
func (f *landFixture) step(t *testing.T) StepResult {
	t.Helper()
	res, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	if err != nil {
		t.Fatalf("landing step: %v", err)
	}
	return res
}

// ghLog is every call the stub forge client received, one per line.
func (f *landFixture) ghLog(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.gh, "gh.log"))
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// remoteBranch is the bare remote's tip of branch, or "" when it has none.
func (f *landFixture) remoteBranch(t *testing.T, branch string) string {
	t.Helper()
	out := f.repo.Git("ls-remote", "origin", "refs/heads/"+branch)
	if out == "" {
		return ""
	}
	return strings.Fields(out)[0]
}

// preflighted mints the preflight receipt for sha in the lane's worktree, as
// `make preflight` does on a clean tree.
func preflighted(t *testing.T, l Lane, sha string) {
	t.Helper()
	dir := filepath.Join(l.Worktree, ".abcd", ".work.local", "preflight-receipts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, sha), []byte("commit "+sha+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// merged merges the lane's pushed head into the remote's default branch, as
// the merge queue does, and tells the stub forge the pull request merged.
func (f *landFixture) merged(t *testing.T, head string) {
	t.Helper()
	f.repo.Git("push", "-q", "origin", head+":refs/heads/main")
	if err := os.WriteFile(filepath.Join(f.gh, "state"), []byte("MERGED\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestTheLandingClosesTheSpecResolvesTheCapturesAndArmsTheMerge is criterion
// 6: after the validators pass, the loop closes the spec (shipping the intent,
// with the audit the closing lane took ingested) and resolves the capture the
// lane fixed with its commit, both committed on the lane's branch with their
// trailers; it requires the preflight receipt before it pushes, opens the pull
// request through the forge client with a body built from the records, arms
// the merge by the ruleset's method, waits for the merge, and cleans the lane
// up only once its commit is on the default branch.
func TestTheLandingClosesTheSpecResolvesTheCapturesAndArmsTheMerge(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.validatedOnce(t)
	implHead := l.HeadSHA

	// The records: spec close and capture resolve, committed on the lane.
	for range 2 {
		if res := f.step(t); res.PerformedStage != "" || res.Stage != StageLand {
			t.Fatalf("a landing step leaves the lane at land until it is done: %+v", res)
		}
	}
	l = currentLane(t, f.repo, f.runID)
	if l.HeadSHA == implHead {
		t.Fatalf("the landing's records are committed on the lane: head still %s", implHead)
	}
	msg := f.repo.Git("-C", l.Worktree, "log", "-1", "--format=%B", l.HeadSHA)
	for _, want := range []string{"Delivers: itd-10", "Resolves: " + f.issue, "Assisted-by: Claude:claude-mythos-5"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("the records commit carries %q:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, "Assisted-by: None") {
		t.Fatalf("the records commit carries model prose and never claims no assistance:\n%s", msg)
	}
	files := f.repo.Git("-C", l.Worktree, "ls-tree", "-r", "--name-only", l.HeadSHA)
	for _, want := range []string{".abcd/development/specs/closed/spc-1-alpha.md", ".abcd/development/intents/shipped/itd-10-alpha.md"} {
		if !strings.Contains(files, want) {
			t.Fatalf("the spec is closed and the intent shipped in the landing change (%s missing):\n%s", want, files)
		}
	}
	if !strings.Contains(files, ".abcd/work/issues/resolved/"+f.issue) {
		t.Fatalf("the capture the lane fixed is resolved in the landing change:\n%s", files)
	}
	resolved := f.repo.Git("-C", l.Worktree, "show", l.HeadSHA+":"+issuePath(t, files, f.issue))
	if !strings.Contains(resolved, implHead[:12]) && !strings.Contains(resolved, implHead) {
		t.Fatalf("the capture is resolved with the lane's commit %s:\n%s", implHead, resolved)
	}
	shipped := f.repo.Git("-C", l.Worktree, "show", l.HeadSHA+":.abcd/development/intents/shipped/itd-10-alpha.md")
	if strings.Contains(shipped, "abcd-review: OWED") || !strings.Contains(shipped, "INGESTED") {
		t.Fatalf("the audit the closing lane took is ingested at the close, not owed again:\n%s", shipped)
	}

	// No preflight receipt: the lane waits for its full check (ruling DR6d-2),
	// nothing pushed.
	_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	r := mustRefusal(t, err)
	if r.Stage != string(StageLand) || !r.Contention || !strings.Contains(r.Reason, "preflight receipt") || !strings.Contains(r.Remedy, "preflight") {
		t.Fatalf("a landing without the preflight receipt waits for it, naming it: %+v", r)
	}
	if got := f.remoteBranch(t, l.Branch); got != "" {
		t.Fatalf("nothing is pushed without the receipt, but the remote has %s", got)
	}

	preflighted(t, l, l.HeadSHA)
	f.step(t)
	if got := f.remoteBranch(t, l.Branch); got != l.HeadSHA {
		t.Fatalf("the lane's head is pushed once the receipt exists: remote %q, head %s", got, l.HeadSHA)
	}

	// The pull request, its body from the records through the outbound policy.
	f.step(t)
	log := f.ghLog(t)
	if !strings.Contains(log, "pr create") || !strings.Contains(log, "--base main") || !strings.Contains(log, "--head "+l.Branch) {
		t.Fatalf("the pull request is opened through the forge client against the default branch:\n%s", log)
	}
	body, err := os.ReadFile(filepath.Join(f.gh, "body.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"itd-10", "spc-1", "Resolves: " + f.issue, "Delivers: itd-10", "ruthless-reviewer SHIP"} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("the body is built from the records (%q missing):\n%s", want, body)
		}
	}
	if !strings.HasSuffix(string(body), "\n"+composedAssistedBy()+"\nAssisted-by: Claude:claude-mythos-5\n") {
		t.Fatalf("the body ends with the abcd label and the receipt's model:\n%s", body)
	}
	if l = currentLane(t, f.repo, f.runID); l.PR != 7 {
		t.Fatalf("the state records the pull request: %+v", l)
	}

	// Armed by the ruleset's method.
	f.step(t)
	if log := f.ghLog(t); !strings.Contains(log, "pr merge 7 --auto --merge --match-head-commit="+l.HeadSHA) {
		t.Fatalf("the merge is armed by the ruleset's merge-queue method, pinned to the pushed head %s:\n%s", l.HeadSHA, log)
	}

	// Not merged yet: the loop waits, and cleans nothing up.
	_, err = advance(f.repo.Root(), f.runID, f.stages, Options{})
	if r := mustRefusal(t, err); !r.Contention || !strings.Contains(r.Reason, "not on") {
		t.Fatalf("an unmerged lane waits for its merge: %+v", r)
	}
	if _, err := os.Stat(l.Worktree); err != nil {
		t.Fatalf("the lane is not cleaned up before its commit is on the default branch: %v", err)
	}

	f.merged(t, l.HeadSHA)
	res := f.step(t)
	if res.PerformedStage != StageLand || !res.Complete {
		t.Fatalf("once merged, the landing completes and the run with it: %+v", res)
	}
	if _, err := os.Stat(l.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lane's worktree is removed after the ancestor check: %v", err)
	}
	if out := f.repo.Git("branch", "--list", l.Branch); out != "" {
		t.Fatalf("the lane's branch is removed after the ancestor check: %q", out)
	}
}

// TestTheLandingSaysWhatItReplacedInAResolution: a resolution the landing
// writes with words replaced is counted in the run's record, and the records
// commit says nothing of it.
func TestTheLandingSaysWhatItReplacedInAResolution(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	f.note = "a blank name reads as absent, as the notes under /Users/testperson/widget say" // abcd-lint:allow
	f.validated(t)
	var said []string
	for range 2 {
		said = append(said, f.step(t).stepNote)
	}
	l := currentLane(t, f.repo, f.runID)
	all := strings.Join(said, "\n")
	if !strings.Contains(all, "resolving "+f.issue+" (1 span(s) redacted before writing") {
		t.Errorf("the run's record does not count what was replaced:\n%s", all)
	}
	if msg := f.repo.Git("-C", l.Worktree, "log", "-1", "--format=%B", l.HeadSHA); strings.Contains(msg, "redacted") {
		t.Errorf("the records commit names the count:\n%s", msg)
	}
}

// TestALaterCallStillCountsWhatAResolutionReplaced: the count reaches the
// run's record when the call that wrote the resolution saved no state, whether
// git then refused the commit or the call died after making it.
func TestALaterCallStillCountsWhatAResolutionReplaced(t *testing.T) {
	for name, lose := range map[string]func(t *testing.T, f *landFixture, l Lane){
		"the commit is refused": func(t *testing.T, f *landFixture, l Lane) {
			// A folder where git writes the message makes the commit fail.
			msg := filepath.Join(strings.TrimSpace(f.repo.Git("-C", l.Worktree, "rev-parse", "--absolute-git-dir")), "COMMIT_EDITMSG")
			beforeLandingStage = func(string) {
				_ = os.Remove(msg)
				if err := os.Mkdir(msg, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
			beforeLandingStage = nil
			if err == nil || !strings.Contains(err.Error(), "could not commit") {
				t.Fatalf("the commit was not refused: %v", err)
			}
			if err := os.Remove(msg); err != nil {
				t.Fatal(err)
			}
		},
		"the call dies after the commit": func(t *testing.T, f *landFixture, _ Lane) {
			state := filepath.Join(f.repo.Root(), filepath.FromSlash(runRel(f.runID)), "state.json")
			before, err := os.ReadFile(state)
			if err != nil {
				t.Fatal(err)
			}
			f.step(t)
			if err := os.WriteFile(state, before, 0o600); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newLandFixture(t, queueRuleset("MERGE"))
			f.note = "a blank name reads as absent, as the notes under /Users/testperson/widget say" // abcd-lint:allow
			f.validated(t)
			f.step(t)
			t.Cleanup(func() { beforeLandingStage = nil })
			lose(t, f, currentLane(t, f.repo, f.runID))
			said := f.step(t).stepNote
			if !strings.Contains(said, "resolving "+f.issue+" (1 span(s) redacted before writing") {
				t.Errorf("the run's record does not count what was replaced: %s", said)
			}
		})
	}
}

// issuePath finds the resolved record of issue in a tree listing.
func issuePath(t *testing.T, files, issue string) string {
	t.Helper()
	for _, f := range strings.Split(files, "\n") {
		if strings.HasPrefix(f, ".abcd/work/issues/resolved/"+issue) {
			return f
		}
	}
	t.Fatalf("no resolved record for %s", issue)
	return ""
}

// landedToArmed takes a validated lane through its records, push, pull request
// and arming, and returns it.
func (f *landFixture) landedToArmed(t *testing.T) Lane {
	t.Helper()
	f.validated(t)
	f.step(t)
	f.step(t)
	l := currentLane(t, f.repo, f.runID)
	preflighted(t, l, l.HeadSHA)
	f.step(t)
	f.step(t)
	f.step(t)
	return currentLane(t, f.repo, f.runID)
}

// TestNothingIsPushedAfterArming is criterion 6's last clause: once the merge
// is armed, a commit added to the lane's branch is never pushed, and the
// cleanup's ancestor check is made against what was pushed.
func TestNothingIsPushedAfterArming(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.landedToArmedOnce(t)
	pushed := f.remoteBranch(t, l.Branch)
	if pushed != l.HeadSHA {
		t.Fatalf("the lane was pushed before arming: remote %q, head %s", pushed, l.HeadSHA)
	}
	late := laneCommit(t, f.repo, l, "late.txt")
	preflighted(t, l, late)
	for range 3 {
		_, _ = advance(f.repo.Root(), f.runID, f.stages, Options{})
	}
	if got := f.remoteBranch(t, l.Branch); got != pushed {
		t.Fatalf("nothing is pushed after arming: the remote moved from %s to %s", pushed, got)
	}
	if n := strings.Count(f.ghLog(t), "pr merge"); n != 1 {
		t.Fatalf("the merge is armed once: %d arm calls\n%s", n, f.ghLog(t))
	}
}

// TestAPullRequestBodyThatArrivesDirtyIsReReadAndStripped is the outbound
// policy on the landing: the body the loop composes passes through the scrub,
// and after creating the pull request the loop re-reads what the forge holds
// and strips a footer the harness appended outside the loop's own text.
func TestAPullRequestBodyThatArrivesDirtyIsReReadAndStripped(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	// Built at runtime, and linking a host outside the reserved documentation
	// domains (a footer linking one reads as documentation): the committed file
	// carries no footer shape.
	footer := "Generated " + "with [a tool](https://" + "tool" + ".dev)\n"
	if err := os.WriteFile(filepath.Join(f.gh, "footer"), []byte(footer), 0o644); err != nil {
		t.Fatal(err)
	}
	f.landedToArmed(t)
	log := f.ghLog(t)
	if !strings.Contains(log, "pr edit 7") {
		t.Fatalf("a body that arrived carrying a footer is edited:\n%s", log)
	}
	body, err := os.ReadFile(filepath.Join(f.gh, "body.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "Generated "+"with") {
		t.Fatalf("the footer is stripped from the body the forge holds:\n%s", body)
	}
	if !strings.Contains(string(body), "Delivers: itd-10") {
		t.Fatalf("the strip keeps the body's own text:\n%s", body)
	}
}

// TestWithoutAMergeQueueTheMergeIsAutoMerge: where the ruleset gates no merge
// through a queue (decision 3 as the merge gate amends it), a pull request no
// approval counts for is left open and nothing is armed, and an approved one
// is armed as the forge's auto-merge (a merge commit).
func TestWithoutAMergeQueueTheMergeIsAutoMerge(t *testing.T) {
	f := newLandFixture(t, noQueueRuleset)
	l := f.landedToArmedOnce(t)
	if strings.Contains(f.ghLog(t), "pr merge") {
		t.Fatalf("no merge is armed with no approval of the head:\n%s", f.ghLog(t))
	}
	if l.Landing == nil || !strings.Contains(l.Landing.Merge, "left open") {
		t.Fatalf("the state says the pull request is left open: %+v", l.Landing)
	}

	g := newLandFixture(t, noQueueRuleset)
	g.approve(t)
	l = g.landedToArmed(t)
	if !strings.Contains(g.ghLog(t), "pr merge 7 --auto --merge --match-head-commit="+l.Landing.Pushed) || !l.Landing.Armed ||
		!strings.Contains(l.Landing.Merge, "no merge queue gates") {
		t.Fatalf("an approved head with no queue is armed as auto-merge: %+v\n%s", l.Landing, g.ghLog(t))
	}
}

// TestAClosedPullRequestIsRefusedAndNothingIsCleanedUp: a pull request closed
// without merging is refused loudly, and the lane's worktree and branch stay.
func TestAClosedPullRequestIsRefusedAndNothingIsCleanedUp(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.landedToArmedOnce(t)
	if err := os.WriteFile(filepath.Join(f.gh, "state"), []byte("CLOSED\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	if r := mustRefusal(t, err); r.Contention || !strings.Contains(r.Reason, "closed") {
		t.Fatalf("a pull request closed without merging is refused, not waited on: %+v", r)
	}
	if _, err := os.Stat(l.Worktree); err != nil {
		t.Fatalf("nothing is cleaned up: %v", err)
	}
}

// TestAKilledLandingResumesAtTheStepThatDidNotComplete is criterion 7 on the
// landing: a process killed after a landing step's effect and before its state
// write repeats the step on the next call, finding what it made rather than
// making it twice — one records commit, one pull request.
func TestAKilledLandingResumesAtTheStepThatDidNotComplete(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	killed := map[int]bool{}
	calls := 0
	stages := DefaultStages()
	for i := range stages {
		if stages[i].Name == StageLand {
			body := stages[i].Run
			stages[i].Run = func(c Context, lane *Lane) (Outcome, error) {
				calls++
				out, err := body(c, lane)
				// Kill the second call (the records commit) and the fifth (the
				// pull request) after their effect, before the state write.
				if err == nil && (calls == 2 || calls == 5) && !killed[calls] {
					killed[calls] = true
					return Outcome{}, errors.New("killed")
				}
				return out, err
			}
		}
	}
	f.validated(t)
	f.stages = stages
	f.step(t)
	if _, err := advance(f.repo.Root(), f.runID, stages, Options{}); err == nil {
		t.Fatal("the kill surfaces")
	}
	f.step(t)
	l := currentLane(t, f.repo, f.runID)
	commits := f.repo.Git("rev-list", "--count", l.BaseSHA+".."+l.HeadSHA)
	if commits != "2" {
		t.Fatalf("a killed records step is found, not made twice: %s commits past the base", commits)
	}
	preflighted(t, l, l.HeadSHA)
	f.step(t)
	if _, err := advance(f.repo.Root(), f.runID, stages, Options{}); err == nil {
		t.Fatal("the kill surfaces")
	}
	f.step(t)
	if n := strings.Count(f.ghLog(t), "pr create"); n != 1 {
		t.Fatalf("a killed pull-request step finds the pull request it opened: %d creates\n%s", n, f.ghLog(t))
	}
	if l = currentLane(t, f.repo, f.runID); l.PR != 7 {
		t.Fatalf("the resumed step records the pull request it found: %+v", l)
	}
}

// TestADrivesLandingKeepsItsReport (itd-2611011325421304): a lane the loop
// lands keeps the preflight receipt it pushed on as the landing's report, in
// the same store `abcd land` keeps it in, so the reuse measure counts the
// drive's landings beside a person's.
func TestADrivesLandingKeepsItsReport(t *testing.T) {
	home := t.TempDir()
	was := landingReportHome
	landingReportHome = func() string { return home }
	t.Cleanup(func() { landingReportHome = was })
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.landedToArmed(t)
	if got := f.remoteBranch(t, l.Branch); got != l.HeadSHA {
		t.Fatalf("the lane was not pushed: remote %q, head %s", got, l.HeadSHA)
	}
	root := f.repo.Git("rev-list", "--max-parents=0", "HEAD")
	got, err := os.ReadFile(filepath.Join(landing.ReportsDir(home, root), l.HeadSHA))
	if err != nil || string(got) != "commit "+l.HeadSHA+"\n" {
		t.Fatalf("the drive's landing kept the report %q (%v), want the receipt it pushed on", got, err)
	}
}
