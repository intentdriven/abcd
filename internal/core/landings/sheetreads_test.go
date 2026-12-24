package landings

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/ghcontract"
)

const sha1 = "1111111111111111111111111111111111111111"
const sha2 = "2222222222222222222222222222222222222222"

// TestTheFactsQueryIsPinnedAndTheRunFieldsAreNamed holds the new reads to the
// forge's pinned fields: the GraphQL document against the schema, and every
// REST field the runs reader decodes, derived from the decode struct itself.
func TestTheFactsQueryIsPinnedAndTheRunFieldsAreNamed(t *testing.T) {
	if err := ghcontract.CheckGraphQL(factsQuery([]int{1, 22})); err != nil {
		t.Fatalf("factsQuery: %v", err)
	}
	// Every field the runs reader decodes, walked from ciAnswer's json tags
	// (a slice or struct field gives parent.child paths), is pinned in
	// rest-fields.txt.
	var walk func(prefix string, ty reflect.Type)
	walk = func(prefix string, ty reflect.Type) {
		for i := range ty.NumField() {
			name := prefix + strings.Split(ty.Field(i).Tag.Get("json"), ",")[0]
			if !ghcontract.RESTField("workflow-runs", name) {
				t.Errorf("workflow-runs.%s is decoded but not pinned in rest-fields.txt", name)
			}
			ft := ty.Field(i).Type
			for ft.Kind() == reflect.Pointer || ft.Kind() == reflect.Slice {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				walk(name+".", ft)
			}
		}
	}
	walk("", reflect.TypeOf(ciAnswer{}))
}

func factsAnswer(nodes map[int]string) string {
	var parts []string
	for n, node := range nodes {
		parts = append(parts, fmt.Sprintf(`"p%d":%s`, n, node))
	}
	return `{"data":{"repository":{` + strings.Join(parts, ",") + `}}}`
}

func tierRepo(t *testing.T) string {
	t.Helper()
	return newFx(t, "auto").r.Root()
}

func TestReadPullRequestsReadsFactsAndKeepsOnlyMergedOnes(t *testing.T) {
	root := tierRepo(t)
	calls := 0
	forge := func(args ...string) (string, error) {
		calls++
		return factsAnswer(map[int]string{
			7: `{"number":7,"headRefName":"build/run-x-lane-1","headRefOid":"` + sha1 + `","mergedAt":"2026-12-19T10:00:00Z","mergeCommit":{"oid":"` + sha2 + `"}}`,
			8: `{"number":8,"headRefName":"open-branch","headRefOid":"` + sha1 + `","mergedAt":null,"mergeCommit":null}`,
			9: `null`,
		}), nil
	}
	got := ReadPullRequests(context.Background(), root, forge, []int{9, 7, 8, 7})
	if calls != 1 {
		t.Fatalf("the forge was asked %d times, want once for the three numbers", calls)
	}
	pr := got.Got[7]
	if pr.Branch != "build/run-x-lane-1" || pr.MergeCommit != sha2 || pr.MergedAt.IsZero() || pr.Head != sha1 {
		t.Fatalf("pull request 7 read as %+v", pr)
	}
	if got.Got[8].Branch != "open-branch" || !got.Got[8].MergedAt.IsZero() {
		t.Fatalf("pull request 8 read as %+v", got.Got[8])
	}
	if got.Unread[9] == "" || got.Got[9].Number != 0 {
		t.Fatalf("a null node must read unread, got %+v %v", got.Got[9], got.Unread)
	}
	// the merged one is kept; the open one and the null are asked again
	if _, err := os.Stat(filepath.Join(root, factsCacheRel(7))); err != nil {
		t.Fatalf("the merged pull request's facts are not kept: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, factsCacheRel(8))); err == nil {
		t.Fatal("an unmerged pull request's facts were kept")
	}
	again := 0
	ReadPullRequests(context.Background(), root, func(args ...string) (string, error) {
		again++
		if strings.Contains(strings.Join(args, " "), "p7:") {
			t.Error("a kept pull request was asked again")
		}
		return factsAnswer(map[int]string{8: `null`}), nil
	}, []int{7, 8})
	if again != 1 {
		t.Fatalf("the second read asked %d times, want 1 (for #8 only)", again)
	}
}

func TestReadPullRequestsNeverGuessesWhenTheForgeCannotBeAsked(t *testing.T) {
	root := tierRepo(t)
	got := ReadPullRequests(context.Background(), root, func(args ...string) (string, error) {
		return "", landing.ErrNoForgeClient
	}, []int{1, 2})
	if len(got.Got) != 0 || got.Unread[1] == "" || got.Unread[2] == "" || got.Why == "" {
		t.Fatalf("a missing client read as %+v", got)
	}
	bad := ReadPullRequests(context.Background(), root, func(args ...string) (string, error) {
		return factsAnswer(map[int]string{3: `{"number":3,"headRefName":"a\u0007b","headRefOid":"` + sha1 + `"}`}), nil
	}, []int{3})
	if len(bad.Got) != 0 || bad.Unread[3] == "" {
		t.Fatalf("a branch holding a control character read as %+v", bad)
	}
}

func runsAnswer(total int, runs ...string) string {
	return fmt.Sprintf(`{"total_count":%d,"workflow_runs":[%s]}`, total, strings.Join(runs, ","))
}

func runJSON(id int, name, head, conclusion string, attempt int) string {
	c := `null`
	if conclusion != "" {
		c = `"` + conclusion + `"`
	}
	return fmt.Sprintf(`{"id":%d,"name":%q,"event":"pull_request","head_sha":%q,"head_branch":"b","status":"completed","conclusion":%s,"created_at":"2026-12-19T10:00:00Z","run_attempt":%d}`,
		id, name, head, c, attempt)
}

func TestReadCIRunsReadsOnePageWholeAndNeverShortOfIt(t *testing.T) {
	root := tierRepo(t)
	var asked []string
	forge := func(args ...string) (string, error) {
		asked = append(asked, strings.Join(args, " "))
		return runsAnswer(2, runJSON(1, "ci", sha1, "failure", 1), runJSON(2, "ci", sha2, "success", 2)), nil
	}
	got := ReadCIRuns(context.Background(), root, forge, CIQuery{Branch: "build/x y", Event: EventPullRequest})
	if got.Why != "" || len(got.Runs) != 2 || got.Runs[0].Conclusion != "failure" || got.Runs[1].Attempt != 2 {
		t.Fatalf("read %+v", got)
	}
	if !strings.Contains(asked[0], "branch=build%2Fx+y") || !strings.Contains(asked[0], "event=pull_request") ||
		!strings.Contains(asked[0], "{owner}/{repo}") {
		t.Fatalf("asked %q", asked[0])
	}
	short := ReadCIRuns(context.Background(), root, func(args ...string) (string, error) {
		return runsAnswer(150, runJSON(1, "ci", sha1, "success", 1)), nil
	}, CIQuery{Branch: "b", Event: EventPullRequest})
	if short.Why == "" || len(short.Runs) != 0 {
		t.Fatalf("a page short of the total read as %+v", short)
	}
	failed := ReadCIRuns(context.Background(), root, func(args ...string) (string, error) {
		return "", errors.New("exit status 1")
	}, CIQuery{Branch: "b", Event: EventPullRequest})
	if failed.Why == "" || len(failed.Runs) != 0 {
		t.Fatalf("a failed read read as %+v", failed)
	}
	if got := ReadCIRuns(context.Background(), root, forge, CIQuery{Event: "push"}); got.Why == "" {
		t.Fatal("an event outside the two the reader names was read")
	}
}

func TestReadCIRunsKeepsOnlyWhatTheCallerSaysIsSettled(t *testing.T) {
	root := tierRepo(t)
	calls := 0
	forge := func(args ...string) (string, error) {
		calls++
		return runsAnswer(1, runJSON(1, "ci", sha1, "failure", 1)), nil
	}
	q := CIQuery{Branch: "b", Event: EventPullRequest, Key: sha2, Keep: func([]CIRun) bool { return false }}
	ReadCIRuns(context.Background(), root, forge, q)
	ReadCIRuns(context.Background(), root, forge, q)
	if calls != 2 {
		t.Fatalf("an unsettled failed run was kept: %d calls, want 2", calls)
	}
	q.Keep = func(r []CIRun) bool { return len(r) == 1 }
	ReadCIRuns(context.Background(), root, forge, q)
	got := ReadCIRuns(context.Background(), root, forge, q)
	if calls != 3 || len(got.Runs) != 1 || got.Runs[0].Head != sha1 {
		t.Fatalf("a settled read was not kept: %d calls, %+v", calls, got)
	}
}
