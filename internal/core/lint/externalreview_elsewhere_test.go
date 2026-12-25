package lint_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/actionsexpr"
)

const externalReviewWorkflow = ".github/workflows/external-review.yml"

// TestExternalReviewStandsAsideWhereTheCommitIsJudged runs the committed script
// for an outside author's pull request that lacks its two approvals. It passes,
// saying so, only where the head commit is judged elsewhere: a merge-queue entry
// holds it, or it also heads an invited author's open pull request from a branch
// of this repository, one that is no draft and goes into the default branch.
// Anything else, or a list that cannot be read, fails.
func TestExternalReviewStandsAsideWhereTheCommitIsJudged(t *testing.T) {
	const other = "0123456789012345678901234567890123456789"
	queued := gitRef{"refs/heads/gh-readonly-queue/main/pr-4-" + other, headSHA}
	mine := func(number int, author string) openPull {
		return openPull{number: number, sha: headSHA, repo: "example/repo", author: author, atType: "User"}
	}
	elsewhere := openPull{number: 11, sha: other, repo: "example/repo", author: "alice", atType: "User"}

	cases := []struct {
		name   string
		forge  forge
		fail   []string
		passes bool
		say    string
	}{
		{name: "a merge-queue ref tips the head commit",
			forge: forge{refs: [][]gitRef{{queued}}}, passes: true, say: "held by a merge-queue entry"},
		{name: "the merge-queue ref is on the second page",
			forge: forge{refs: [][]gitRef{{{"refs/heads/gh-readonly-queue/main/pr-3-" + other, other}}, {queued}}}, passes: true, say: "held by a merge-queue entry"},
		{name: "an invited author's open pull request from a branch here has the same head",
			forge: forge{pulls: [][]openPull{{elsewhere, mine(12, "carol")}}}, passes: true, say: "#12"},
		{name: "that pull request is on the second page",
			forge: forge{pulls: [][]openPull{{elsewhere}, {mine(12, "alice")}}}, passes: true, say: "#12"},
		{name: "it follows rows that do not count",
			forge: forge{pulls: [][]openPull{{
				{number: 9, sha: headSHA, author: "alice", atType: "User"},
				mine(10, "stranger"),
				{number: 11, sha: headSHA, repo: "example/repo", author: "alice", atType: "User", draft: true},
				mine(13, "carol"),
				mine(14, "alice"),
			}}}, passes: true, say: "#13"},

		{name: "nothing else holds the head commit",
			forge: forge{refs: [][]gitRef{{{"refs/heads/gh-readonly-queue/main/pr-3-" + other, other}}}, pulls: [][]openPull{{elsewhere}}}},
		{name: "a branch outside the queue's prefix tips the head commit",
			forge: forge{refs: [][]gitRef{{{"refs/heads/trial", headSHA}, {"refs/tags/gh-readonly-queue/x", headSHA}}}}},
		{name: "the invited author's pull request comes from a fork",
			forge: forge{pulls: [][]openPull{{{number: 12, sha: headSHA, repo: "alice/repo", author: "alice", atType: "User"}}}}},
		{name: "the invited author's pull request is a draft",
			forge: forge{pulls: [][]openPull{{{number: 12, sha: headSHA, repo: "example/repo", author: "alice", atType: "User", draft: true}}}}},
		{name: "the invited author's pull request goes into another branch",
			forge: forge{pulls: [][]openPull{{{number: 12, sha: headSHA, repo: "example/repo", author: "alice", atType: "User", base: "release"}}}}},
		{name: "the other pull request's head repository was deleted",
			forge: forge{pulls: [][]openPull{{{number: 12, sha: headSHA, author: "alice", atType: "User"}}}}},
		{name: "the other pull request's user was deleted",
			forge: forge{pulls: [][]openPull{{{number: 12, sha: headSHA, repo: "example/repo"}}}}, say: "could not read the repository role"},
		{name: "the other pull request's author is not invited",
			forge: forge{pulls: [][]openPull{{mine(12, "stranger")}}}},
		{name: "the other pull request's author is a bot",
			forge: forge{pulls: [][]openPull{{{number: 12, sha: headSHA, repo: "example/repo", author: "alice", atType: "Bot"}}}}},
		{name: "the only listed pull request is this one",
			forge: forge{pulls: [][]openPull{{mine(7, "alice")}}}},
		{name: "the event names no head commit",
			forge: forge{noHead: true}},
		{name: "the merge queue's refs cannot be read",
			forge: forge{failRefs: true, pulls: [][]openPull{{mine(12, "alice")}}}, say: "could not read the merge queue's refs"},
		{name: "the open pull requests cannot be read",
			forge: forge{failPulls: true}, say: "could not read the open pull requests"},
		{name: "the other author's role cannot be read",
			forge: forge{pulls: [][]openPull{{mine(12, "carol")}}}, fail: []string{"carol"}, say: "could not read the repository role of 'carol'"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, code := runExternalReviewOn(t, [][]review{{}}, collaborators, c.fail, c.forge, "outsider")
			if c.passes {
				if code != 0 {
					t.Fatalf("the check failed (exit %d):\n%s", code, out)
				}
				if !strings.Contains(out, "::notice") {
					t.Errorf("the check passed without a notice:\n%s", out)
				}
			} else if code == 0 {
				t.Errorf("the check passed with no approvals:\n%s", out)
			}
			if !strings.Contains(out, c.say) {
				t.Errorf("the output does not say %q:\n%s", c.say, out)
			}
		})
	}

	// The lists are read only where the check is about to fail.
	unreadable := forge{failRefs: true, failPulls: true}
	t.Run("two approvals need neither list", func(t *testing.T) {
		out, code := runExternalReviewOn(t, [][]review{{
			{"alice", "APPROVED", "2026-01-01T00:00:00Z"}, {"bob", "APPROVED", "2026-01-01T01:00:00Z"},
		}}, collaborators, nil, unreadable, "outsider")
		if code != 0 {
			t.Errorf("two approvals did not pass:\n%s", out)
		}
	})
	t.Run("an invited author needs neither list", func(t *testing.T) {
		out, code := runExternalReviewOn(t, [][]review{{}}, collaborators, nil, unreadable, "bob")
		if code != 0 {
			t.Errorf("an invited author did not pass:\n%s", out)
		}
	})

	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, externalReviewWorkflow)
	step := findStep(t, workflow, externalReviewWorkflow, "external-review:")
	for key, want := range map[string]string{
		"PR_HEAD_SHA":    "${{ github.event.pull_request.head.sha }}",
		"DEFAULT_BRANCH": "${{ github.event.repository.default_branch }}",
	} {
		if got := step.env[key]; got != want {
			t.Errorf("%s hands the step %s %q, want %q", externalReviewWorkflow, key, got, want)
		}
	}
	// The job carries no condition of its own.
	job, ok := workflowJobBlock(workflow, "external-review")
	if !ok {
		t.Fatalf("%s has no external-review job", externalReviewWorkflow)
	}
	for _, line := range strings.Split(job, "\n") {
		if strings.HasPrefix(line, "    if:") {
			t.Errorf("%s conditions the whole job: %s", externalReviewWorkflow, strings.TrimSpace(line))
		}
	}
}

// TestExternalReviewPassesAMergeQueueRun: on a merge_group event, which carries
// no pull request, the committed script passes and asks the forge nothing.
func TestExternalReviewPassesAMergeQueueRun(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	step := findStep(t, readRepoFile(t, root, externalReviewWorkflow), externalReviewWorkflow, "external-review:")
	bin := t.TempDir()
	fakeTool(t, bin, "gh", "exit 99\n")
	out, code := runScript(t, stepScript(t, step), t.TempDir(), bin, map[string]string{
		"GH_TOKEN": "fake", "EVENT_NAME": "merge_group", "REPO": "example/repo", "DEFAULT_BRANCH": "main",
		"PR_NUMBER": "", "PR_AUTHOR": "", "PR_AUTHOR_TYPE": "", "PR_HEAD_SHA": "",
	})
	if code != 0 {
		t.Errorf("a merge-queue run failed (exit %d):\n%s", code, out)
	}
}

// TestExternalReviewRunsHaveAGroupEach: no two runs of one pull request share a
// concurrency group.
func TestExternalReviewRunsHaveAGroupEach(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	blocks, err := concurrencyBlocks(readRepoFile(t, root, externalReviewWorkflow))
	if err != nil {
		t.Fatalf("%s: %v", externalReviewWorkflow, err)
	}
	if len(blocks) != 1 {
		t.Fatalf("%s holds %d concurrency blocks, want one", externalReviewWorkflow, len(blocks))
	}
	for _, event := range []string{"pull_request_target", "pull_request_review"} {
		group := func(run string) string {
			v, err := actionsexpr.EvalValue(blocks[0].group, contextFor(map[string]any{
				"github.event_name":                  event,
				"github.run_id":                      run,
				"github.event.pull_request.number":   float64(620),
				"github.event.pull_request.head.sha": headSHA,
			}))
			if err != nil {
				t.Fatalf("evaluating the group of a %s run: %v", event, err)
			}
			return actionsexpr.Stringify(v)
		}
		if first, second := group("101"), group("102"); first == second {
			t.Errorf("two %s runs of one pull request share the concurrency group %q", event, first)
		}
	}
}
