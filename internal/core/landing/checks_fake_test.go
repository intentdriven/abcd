package landing

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/ghcontract"
)

// The fake forge's side of the checks query, and builders for its answers.

// isChecksQuery reports whether args ask the checks query.
func isChecksQuery(args []string) bool { return slices.Contains(args, "query="+ChecksQuery) }

// checksAnswered answers the checks query from f.checks. It refuses any other
// arguments, and a query the pinned schema does not have.
func (f *fakeForge) checksAnswered(args []string) (string, error) {
	owner, name, _ := strings.Cut(f.owner(), "/")
	want := checksArgs(owner, name, "7", f.head)
	if !slices.Equal(args, want) {
		return "", fmt.Errorf("fake forge: unexpected checks read %v, want %v", args, want)
	}
	if err := ghcontract.CheckGraphQL(ChecksQuery); err != nil {
		return "", err
	}
	// With nothing set, the answer shows a required check still to report,
	// which keeps the pull request back.
	a := checksOf{merge: "BLOCKED", requires: []string{"check"}}.answer()
	if len(f.checks) > 0 {
		a = f.checks[0]
		if len(f.checks) > 1 {
			f.checks = f.checks[1:]
		}
	}
	if msg, failed := strings.CutPrefix(a, "!"); failed {
		return "", errors.New(msg)
	}
	return strings.ReplaceAll(a, "@HEAD@", f.head), nil
}

// checksOf is one answer to the checks query. The zero value of a field is
// the ordinary one: a head of @HEAD@, no review decision, a pull request
// opened and last changed hours before the tests' clock, no check, and a base
// branch that requires none.
type checksOf struct {
	head, merge, review string
	created, updated    string
	nodes, suites       []string
	more, moreSuites    bool
	// requires are the checks the base branch's rulesets require and
	// protects those its branch protection does; rulesCut says the rulesets'
	// rules were cut, and noBase that the answer gives no base branch.
	requires, protects []string
	rulesCut, noBase   bool
}

// base is the answer's base branch.
func (c checksOf) base() any {
	if c.noBase {
		return nil
	}
	protection := any(nil)
	if len(c.protects) > 0 {
		protection = map[string]any{"requiredStatusCheckContexts": c.protects}
	}
	rules := []any{map[string]any{"type": "NON_FAST_FORWARD", "parameters": nil}, map[string]any{"type": "MERGE_QUEUE", "parameters": map[string]any{}}}
	if len(c.requires) > 0 {
		var checks []any
		for _, name := range c.requires {
			checks = append(checks, map[string]any{"context": name})
		}
		rules = append(rules, map[string]any{"type": "REQUIRED_STATUS_CHECKS", "parameters": map[string]any{"requiredStatusChecks": checks}})
	}
	return map[string]any{"refUpdateRule": protection,
		"rules": map[string]any{"pageInfo": map[string]any{"hasNextPage": c.rulesCut}, "nodes": rules}}
}

func (c checksOf) answer() string {
	or := func(v, d string) string {
		if v == "" {
			return d
		}
		return v
	}
	review := any(nil)
	if c.review != "" {
		review = c.review
	}
	list := func(nodes []string) []json.RawMessage {
		out := []json.RawMessage{}
		for _, n := range nodes {
			out = append(out, json.RawMessage(n))
		}
		return out
	}
	rollup := any(nil)
	if len(c.nodes) > 0 || c.more {
		rollup = map[string]any{"contexts": map[string]any{"pageInfo": map[string]any{"hasNextPage": c.more}, "nodes": list(c.nodes)}}
	}
	head := or(c.head, "@HEAD@")
	out, err := json.Marshal(map[string]any{"data": map[string]any{"repository": map[string]any{
		"pullRequest": map[string]any{
			"headRefOid": head, "mergeStateStatus": or(c.merge, "CLEAN"), "reviewDecision": review,
			"createdAt": or(c.created, "2026-10-15T09:00:00Z"), "updatedAt": or(c.updated, "2026-10-15T09:00:00Z"),
			"statusCheckRollup": rollup, "baseRef": c.base(),
		},
		"object": map[string]any{"oid": "@HEAD@", "checkSuites": map[string]any{
			"pageInfo": map[string]any{"hasNextPage": c.moreSuites}, "nodes": list(c.suites)}},
	}}})
	if err != nil {
		panic(err)
	}
	return string(out)
}

// checkRunNode is a check run of the workflow named (none when ""), in the
// suite with id suite; id is the run's own, newer runs numbering higher.
func checkRunNode(name, status, conclusion, workflow string, id, suite int, required bool) string {
	run := "null"
	if workflow != "" {
		run = fmt.Sprintf(`{"event":"pull_request","workflow":{"id":"W_%s","name":%q}}`, workflow, workflow)
	}
	concl := "null"
	if conclusion != "" {
		concl = fmt.Sprintf("%q", conclusion)
	}
	quoted, err := json.Marshal(name)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf(`{"name":%s,"status":%q,"conclusion":%s,"databaseId":%d,"isRequired":%t,"checkSuite":{"databaseId":%d,"workflowRun":%s}}`,
		quoted, status, concl, id, required, suite, run)
}

// passedRun is a finished, passing check run of workflow ci.
func passedRun(name string) string {
	return checkRunNode(name, "COMPLETED", "SUCCESS", "ci", 100, 10, false)
}

// statusNode is a commit status.
func statusNode(context, state string) string {
	return fmt.Sprintf(`{"context":%q,"state":%q,"isRequired":false}`, context, state)
}

// suiteNode is a check suite: of the workflow named, or of an app with no
// workflow when "", holding runs check runs.
func suiteNode(workflow, status, conclusion string, id, runs int) string {
	run := "null"
	if workflow != "" {
		run = fmt.Sprintf(`{"event":"pull_request","workflow":{"id":"W_%s","name":%q}}`, workflow, workflow)
	}
	concl := "null"
	if conclusion != "" {
		concl = fmt.Sprintf("%q", conclusion)
	}
	return fmt.Sprintf(`{"status":%q,"conclusion":%s,"databaseId":%d,"app":{"name":"Some App"},"workflowRun":%s,"checkRuns":{"totalCount":%d}}`,
		status, concl, id, run, runs)
}

// onEvent is a check run or a suite of a workflow run that event started.
func onEvent(node, event string) string {
	return strings.Replace(node, `"event":"pull_request"`, fmt.Sprintf(`"event":%q`, event), 1)
}
