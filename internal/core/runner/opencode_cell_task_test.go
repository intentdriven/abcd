package runner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The tests in this file are iss-2612222330295177: opencode's run mode prints
// nothing of a sub-agent's session, so a model-matrix cell's run is started
// without the tool that starts one, and is not started where opencode says it
// would still have it.

// taskAllowed is a rule of the person's, read after the sealed configuration,
// that gives the agent the task tool back.
const taskAllowed = `,{"permission":"task","pattern":"*","action":"allow"}`

// TestACellsOpenCodeRunDeniesTheTaskTool: a cell's run reads a sealed
// configuration that denies the task tool under a key no rule of the person's
// is written under, beside its grant, and runs as the agent whose rules were
// asked for. A run that is no cell has neither.
func TestACellsOpenCodeRunDeniesTheTaskTool(t *testing.T) {
	f := newFake(t, "ok", Claude, OpenCode)
	h := newHarness(t, mustLoad(t, routed(routedMachine), ""), false)
	h.d.Cell = true
	out, err := h.d.Dispatch(context.Background(), f.request("ruthless-reviewer"))
	if err != nil || out.Failure != nil {
		t.Fatalf("the cell did not run: %v, %+v", err, out.Failure)
	}
	sealed := f.sealedSeen(t)
	if !strings.Contains(sealed, `"tas?":{"*":"deny"}`) || !strings.Contains(sealed, `"external_director?":{"`+f.lane+`/?":"allow"}`) {
		t.Errorf("the cell's sealed configuration does not deny the task tool beside its grant:\n%s", sealed)
	}
	if argv := f.argv(t, OpenCode); !slices.Contains(argv, "--agent=build") {
		t.Errorf("the cell runs as no agent whose rules were asked for: %v", argv)
	}

	f = newFake(t, "ok", OpenCode)
	if _, _, err := newOpenCode("").Run(context.Background(), f.request("ruthless-reviewer")); err != nil {
		t.Fatal(err)
	}
	if sealed := f.sealedSeen(t); strings.Contains(sealed, "tas?") {
		t.Errorf("a run that is no cell is denied the task tool:\n%s", sealed)
	}
	if argv := f.argv(t, OpenCode); slices.Contains(argv, "--agent=build") {
		t.Errorf("a run that is no cell names an agent: %v", argv)
	}
}

// TestACellIsNotStartedWhileItsAgentStillHasTheTaskTool: where a rule read
// after the sealed configuration gives the tool back, the copy is not started,
// which is no failure of its model, and the refusal names the tool.
func TestACellIsNotStartedWhileItsAgentStillHasTheTaskTool(t *testing.T) {
	f := newFake(t, "ok", Claude, OpenCode)
	t.Setenv(fakeAgentRulesEnv, taskAllowed)
	h := newHarness(t, mustLoad(t, routed(routedMachine), ""), false)
	h.d.Cell = true
	out, err := h.d.Dispatch(context.Background(), f.request("ruthless-reviewer"))
	if err != nil {
		t.Fatal(err)
	}
	if out.Failure == nil || out.Failure.NotRun() != NotRunUnstarted || !strings.Contains(out.Failure.Detail, "task tool") {
		t.Fatalf("the cell's outcome = %+v; want it not started, naming the task tool", out.Failure)
	}
	if f.launched(OpenCode) {
		t.Fatal("the model was started with the task tool on offer")
	}
}

// TestATaskCallIsSpendingThatCannotBeRead: a finished call of the task tool in
// a run's output means a sub-agent spent what no event reports, so a capped
// run's spending is no longer known; another tool's call says nothing of cost.
func TestATaskCallIsSpendingThatCannotBeRead(t *testing.T) {
	call := func(tool string) []byte {
		return []byte(`{"type":"tool_use","sessionID":"s","part":{"type":"tool","tool":"` + tool + `","state":{"status":"completed"}}}`)
	}
	if r, ok := openCodeSpend(call("task"), true); !ok || !r.Unread {
		t.Errorf("a task call reads as %+v, %v; want spending that cannot be read", r, ok)
	}
	if r, ok := openCodeSpend(call("task")[:110], false); !ok || !r.Unread {
		t.Errorf("a task call on a line too long to read whole reads as %+v, %v; want spending that cannot be read", r, ok)
	}
	if r, ok := openCodeSpend(call("bash"), true); ok {
		t.Errorf("a shell call says %+v of the run's cost; want nothing", r)
	}
}

// TestACellWorksAsThePersonsDefaultAgent: where the person's configuration
// names a default agent, a cell's run names that agent, whose rules opencode
// then applies to it, their denials included, and it is the agent asked which
// tools the copy would have; the task tool is refused for it as for any.
func TestACellWorksAsThePersonsDefaultAgent(t *testing.T) {
	cell := func(t *testing.T, agent, agentRules string) (fakeEnv, Outcome) {
		t.Helper()
		f := newFake(t, "ok", Claude, OpenCode)
		t.Setenv(fakeDefaultAgentEnv, agent)
		t.Setenv(fakeAgentRulesEnv, agentRules)
		h := newHarness(t, mustLoad(t, routed(routedMachine), ""), false)
		h.d.Cell = true
		out, err := h.d.Dispatch(context.Background(), f.request("ruthless-reviewer"))
		if err != nil {
			t.Fatal(err)
		}
		return f, out
	}

	f, out := cell(t, `"careful"`, "")
	if out.Failure != nil {
		t.Fatalf("the cell did not run: %+v", out.Failure)
	}
	if argv := f.argv(t, OpenCode); !slices.Contains(argv, "--agent=careful") || slices.Contains(argv, "--agent=build") {
		t.Errorf("the cell does not run as the person's default agent: %v", argv)
	}
	asked, err := os.ReadFile(filepath.Join(f.log, "rules.argv.json"))
	if err != nil || !strings.Contains(string(asked), `"agent","careful"`) {
		t.Errorf("the agent asked about is not the one the run names: %s %v", asked, err)
	}

	f, out = cell(t, `"careful"`, taskAllowed)
	if out.Failure == nil || out.Failure.NotRun() != NotRunUnstarted || !strings.Contains(out.Failure.Detail, "task tool") || f.launched(OpenCode) {
		t.Errorf("a default agent with the task tool = %+v; want the copy not started, naming the tool", out.Failure)
	}

	for _, unreadable := range []string{`7`, `"--dir=/"`} {
		f, out = cell(t, unreadable, "")
		if out.Failure == nil || out.Failure.NotRun() != NotRunUnstarted || !strings.Contains(out.Failure.Detail, "default_agent") || f.launched(OpenCode) {
			t.Errorf("a default_agent of %s = %+v; want the copy not started, naming the setting", unreadable, out.Failure)
		}
	}
}
