package runner

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The tests in this file are iss-2612160134060530: a failed launch says whether
// its model failed or something apart from the model ended it.

// TestAFailedLaunchSaysWhoseFailureItIs: a program missing, a launch abcd never
// started, a login or key refused, a spending cap, the provider down and a
// session ended on a path abcd named are not the model's; a limit reached, an
// answer that does not validate and every failure nothing explains are.
func TestAFailedLaunchSaysWhoseFailureItIs(t *testing.T) {
	seen := func(status string, spent bool) *HarnessSeen { return &HarnessSeen{APIStatus: status, Spent: spent} }
	for _, tc := range []struct {
		name  string
		fl    *Failure
		want  NotRun
		began bool
	}{
		{"its program is not on PATH", failAt(ErrNotOnPath, OpenCode, ReasonAbsent, "x"), NotRunUnstarted, false},
		{"its program is refused", failAt(ErrRefused, OpenCode, ReasonAbsent, "x"), NotRunUnstarted, false},
		{"its program could not start", failAt(ErrNotStarted, OpenCode, ReasonFailed, "x"), NotRunUnstarted, false},
		{"its runner is not enabled", fail(OpenCode, ReasonAbsent, "x"), NotRunUnstarted, false},
		{"abcd did not start it", &Failure{Runner: OpenCode, Reason: ReasonFailed, Unstarted: true}, NotRunUnstarted, false},
		{"its login lapsed", &Failure{Runner: Claude, Reason: ReasonLogin}, NotRunLogin, false},
		{"its login lapsed at work", &Failure{Runner: Claude, Reason: ReasonLogin, Seen: seen("401", true)}, NotRunLogin, true},
		{"its key is refused", &Failure{Reason: ReasonRefused, Seen: seen("401", false)}, NotRunLogin, false},
		{"its key is forbidden", &Failure{Reason: ReasonRefused, Seen: seen("403", false)}, NotRunLogin, false},
		{"its credit ran out at work", &Failure{Reason: ReasonRefused, Seen: seen("402", true)}, NotRunCap, true},
		{"the provider is down", &Failure{Reason: ReasonRefused, Seen: seen("503", false)}, NotRunProvider, false},
		{"the provider went down at work", &Failure{Reason: ReasonRefused, Seen: seen("503", true)}, NotRunProvider, true},
		{"the provider throttled it at work", &Failure{Reason: ReasonRefused, Seen: seen("429", true)}, NotRunProvider, true},
		{"it ended retrying the provider", &Failure{Reason: ReasonFailed, Seen: &HarnessSeen{Retrying: true, Spent: true}}, NotRunProvider, true},
		{"the provider went down at work that reported no spend", &Failure{Reason: ReasonRefused, Worked: true, Seen: seen("503", false)}, NotRunProvider, true},
		{"it ended on its receipt", &Failure{Reason: ReasonInvalid, EndedOn: "receipt"}, NotRunNamedPath, true},

		{"its time ran out", failAt(ErrKilled, OpenCode, ReasonFailed, "x"), "", false},
		{"its time ran out while the provider was retried", &Failure{Reason: ReasonFailed, cause: ErrKilled,
			Seen: &HarnessSeen{Retrying: true, Spent: true}}, "", true},
		{"it passed the output bound", fail(OpenCode, ReasonFailed, "x"), "", false},
		{"it exited non-zero", &Failure{Reason: ReasonFailed, Seen: &HarnessSeen{ExitCode: 1}}, "", false},
		{"its request was too long", &Failure{Reason: ReasonRefused, Seen: seen("400", true)}, "", true},
		{"its answer does not validate", fail(OpenCode, ReasonInvalid, "x"), "", false},
		{"its output does not parse", fail(OpenCode, ReasonUnparsable, "x"), "", false},
		{"an error names no status", &Failure{Reason: ReasonRefused, Seen: seen("", false)}, "", false},
	} {
		if got := tc.fl.NotRun(); got != tc.want {
			t.Errorf("%s: NotRun = %q, want %q", tc.name, got, tc.want)
		}
		if got := tc.fl.Began(); got != tc.began {
			t.Errorf("%s: Began = %v, want %v", tc.name, got, tc.began)
		}
	}
}

// TestALaunchAbcdNeverStartedSaysSo: whatever keeps opencode or claude from
// being started on the role is marked so by the adapter, and a run that was
// started and then failed is not.
func TestALaunchAbcdNeverStartedSaysSo(t *testing.T) {
	pinned := unfencedClaude("")
	pinned.pinned = true
	for _, tc := range []struct {
		name, mode, rules string
		run               Runner
		unstarted         bool
	}{
		{"opencode's rules cannot be read", "ok", "none", newOpenCode(""), true},
		{"the brief's folder is denied", "ok", `,{"permission":"external_directory","pattern":"*","action":"deny"}`, newOpenCode(""), true},
		{"opencode exits non-zero", "exit1", "", newOpenCode(""), false},
		{"claude is pinned", "ok", "", pinned, true},
		{"claude exits non-zero", "exit1", "", unfencedClaude(""), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, tc.mode, Claude, OpenCode)
			t.Setenv(fakeRulesEnv, tc.rules)
			_, _, err := tc.run.Run(context.Background(), f.request("ruthless-reviewer"))
			fl, ok := err.(*Failure)
			if !ok {
				t.Fatalf("the run did not fail as its runner's failure: %v", err)
			}
			if fl.Unstarted != tc.unstarted || (fl.NotRun() == NotRunUnstarted) != tc.unstarted {
				t.Fatalf("Unstarted = %v, NotRun = %q, want %v: %v", fl.Unstarted, fl.NotRun(), tc.unstarted, fl)
			}
		})
	}
}

// refusedSays is the error opencode 1.18.31 gives a call whose question was
// answered with a rejection.
const refusedSays = "The user rejected permission to use this specific tool call."

// toolEvent is opencode's tool_use event for a call that failed for why, its
// input as the model wrote it.
func toolEvent(tool, why string, input map[string]any) string {
	raw, _ := json.Marshal(map[string]any{"type": "tool_use", "sessionID": "ses_refused1",
		"part": map[string]any{"type": "tool", "tool": tool, "state": map[string]any{"status": "error", "input": input, "error": why}}})
	return string(raw)
}

const (
	stepStart  = `{"type":"step_start","sessionID":"ses_refused1","part":{"type":"step-start"}}`
	stepFinish = `{"type":"step_finish","sessionID":"ses_refused1","part":{"type":"step-finish","reason":"tool-calls","cost":0.01,"tokens":{"input":100,"output":20}}}`
)

// TestARecordedSessionThatEndedOnItsReceiptSaysSo: the session opencode
// 1.18.31 ended when it refused the write of the run's own receipt, as it
// wrote it, ended on the receipt, however many steps came before.
func TestARecordedSessionThatEndedOnItsReceiptSaysSo(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "opencode-refused-1.18.31.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	req := Request{Dir: "/work/clone", Brief: "/work/hand/brief.md", Receipt: "/work/hand/receipt.json"}
	stream := strings.NewReplacer("@DIR@", req.Dir, "@RECEIPT@", req.Receipt).Replace(string(raw))
	step := strings.Join(strings.SplitAfterN(stream, "\n", 4)[:3], "")
	for _, before := range []int{0, 40} {
		if got := openCodeEndedOn(req, []byte(strings.Repeat(step, before)+stream)); got != "receipt" {
			t.Errorf("after %d more steps the session ended on %q, want the receipt", before, got)
		}
	}
}

// TestOnlyARefusalOfAPathAbcdNamedIsTheLaunchs: a session ended on a path abcd
// named only where the harness refused the very thing abcd told the model to
// do, a read of the brief or a write of the receipt, every time it was tried.
// A folder, and whatever a shell was refused, is the model's own choice.
func TestOnlyARefusalOfAPathAbcdNamedIsTheLaunchs(t *testing.T) {
	const dir, hand = "/work/clone", "/work/hand"
	req := Request{Dir: dir, Brief: hand + "/brief.md", Receipt: hand + "/receipt.json"}
	refused := func(tool string, pairs ...string) string {
		input := map[string]any{}
		for i := 0; i < len(pairs); i += 2 {
			input[pairs[i]] = pairs[i+1]
		}
		return toolEvent(tool, refusedSays, input)
	}
	reached := func(tool, status, path string) string {
		return strings.Replace(toolEvent(tool, "it did not match", map[string]any{"filePath": path}), `"status":"error"`, `"status":"`+status+`"`, 1)
	}
	for _, tc := range []struct {
		name   string
		events []string
		want   string
	}{
		{"its brief", []string{refused("read", "filePath", req.Brief)}, "brief"},
		{"its brief, named from its folder", []string{refused("read", "filePath", "../hand/brief.md")}, "brief"},
		{"its receipt", []string{refused("edit", "filePath", req.Receipt)}, "receipt"},
		{"its brief beside a path of the model's", []string{refused("read", "filePath", "/etc/hosts"), refused("read", "filePath", req.Brief)}, "brief"},

		{"a shell started in its hand-off folder", []string{refused("bash", "command", "cat /tmp/x", "workdir", hand)}, ""},
		{"a shell started at its brief", []string{refused("bash", "command", "cat", "workdir", req.Brief, "filePath", req.Brief)}, ""},
		{"its hand-off folder", []string{refused("read", "filePath", hand+"/")}, ""},
		{"its hand-off folder, searched", []string{refused("glob", "pattern", "*", "path", hand)}, ""},
		{"its brief, searched", []string{refused("grep", "pattern", "x", "path", req.Brief)}, ""},
		{"its own folder", []string{refused("read", "filePath", dir)}, ""},
		{"a write of its brief, which it was told to read", []string{refused("write", "filePath", req.Brief)}, ""},
		{"a read of its receipt, which it was told to write", []string{refused("read", "filePath", req.Receipt)}, ""},
		{"its receipt, which it had written", []string{reached("write", "completed", req.Receipt), stepFinish, stepStart,
			refused("write", "filePath", req.Receipt)}, ""},
		{"its receipt, which an edit that failed had reached", []string{reached("edit", "error", req.Receipt), refused("edit", "filePath", req.Receipt)}, ""},
		{"its receipt, reached after the refusal in one step", []string{refused("write", "filePath", req.Receipt), reached("write", "completed", req.Receipt)}, ""},
		{"a sibling of the receipt", []string{refused("write", "filePath", hand+"/receipt.json.bak")}, ""},
		{"a file below the folder", []string{refused("read", "filePath", hand+"/docs/receipt.json")}, ""},
		{"the receipt reached through a link", []string{refused("write", "filePath", hand+"/link/../receipt.json")}, ""},
		{"a path of the model's", []string{refused("write", "filePath", "/tmp/notes")}, ""},
		{"a shell command that names the receipt", []string{refused("bash", "command", "cat /tmp/x; echo "+req.Receipt, "description", req.Receipt)}, ""},
		{"a shell in its own folder", []string{refused("bash", "command", "cp a /tmp/a", "workdir", dir)}, ""},
		{"the receipt named in what it wrote", []string{refused("write", "filePath", "/tmp/x", "content", req.Receipt)}, ""},
		{"the receipt under names like the path's", []string{refused("write", "filePath", "/tmp/x", "filepath", req.Receipt, "path", req.Receipt)}, ""},
		{"another tool", []string{refused("task", "filePath", req.Receipt)}, ""},
		{"the receipt named in its text", []string{`{"type":"text","part":{"text":"` + refusedSays + " " + req.Receipt + `"}}`}, ""},
		{"a write of the receipt that failed otherwise", []string{toolEvent("write", "no space left on device", map[string]any{"filePath": req.Receipt})}, ""},
		{"a session that went on", []string{refused("write", "filePath", req.Receipt), stepFinish, stepStart}, ""},
		{"a later step ended on the model's own path", []string{refused("write", "filePath", req.Receipt), stepFinish, stepStart,
			refused("read", "filePath", "/etc/hosts")}, ""},
	} {
		stream := stepStart + "\n" + strings.Join(tc.events, "\n") + "\n" + stepFinish + "\n"
		if got := openCodeEndedOn(req, []byte(stream)); got != tc.want {
			t.Errorf("%s: ended on %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestALinkToTheReceiptIsNotTheReceipt: a link the model made to its receipt
// is the model's own path, whatever it resolves to.
func TestALinkToTheReceiptIsNotTheReceipt(t *testing.T) {
	f := newFake(t, "ok")
	req := f.request("ruthless-reviewer")
	link := filepath.Join(f.lane, "link.json")
	if err := os.Symlink(req.Receipt, link); err != nil {
		t.Fatal(err)
	}
	stream := stepStart + "\n" + toolEvent("write", refusedSays, map[string]any{"filePath": link}) + "\n" + stepFinish + "\n"
	if got := openCodeEndedOn(req, []byte(stream)); got != "" {
		t.Errorf("a refused link to the receipt reads as %q", got)
	}
}

// TestACellKeepsWhatALaunchThatDidNotRunHadSpent: a cell's launch the provider
// ended once it had begun carries the tokens and cost its stream shows, apart
// from what a fallback receipt carries; one that had spent nothing, and one
// outside a cell, carry none.
func TestACellKeepsWhatALaunchThatDidNotRunHadSpent(t *testing.T) {
	for _, tc := range []struct {
		mode       string
		cell, used bool
	}{{"oc-503-spent", true, true}, {"oc-401", true, false}, {"oc-503-spent", false, false}} {
		f := newFake(t, tc.mode, Claude, OpenCode)
		h := newHarness(t, mustLoad(t, routed(routedMachine), ""), true)
		h.d.Cell = tc.cell
		out, err := h.d.Dispatch(context.Background(), f.request("ruthless-reviewer"))
		if err != nil {
			t.Fatal(err)
		}
		fl := out.Failure
		if fl == nil || fl.Spent != nil || (fl.Used != nil) != tc.used {
			t.Fatalf("%s, in a cell %v: failure %+v, want its spend kept apart %v", tc.mode, tc.cell, fl, tc.used)
		}
		if tc.used && (fl.Used.Cost == nil || fl.Used.Cost.Amount != 0.01 || fl.Used.Usage == nil || fl.Used.Usage.PromptTokens != 100) {
			t.Fatalf("%s: used %+v, want its step's 0.01 and 100 prompt tokens", tc.mode, fl.Used)
		}
	}
}

// TestAModelThatWorkedBeganWhateverItsStreamReportsOfItsSpend: a model that
// had said something, reasoned or called a tool had begun, in a session whose
// steps report no tokens and no cost; one the provider never answered had not.
func TestAModelThatWorkedBeganWhateverItsStreamReportsOfItsSpend(t *testing.T) {
	for mode, began := range map[string]bool{"oc-503-text": true, "oc-503-tool": true, "oc-503-reasoning": true, "oc-503": false} {
		f := newFake(t, mode, Claude, OpenCode)
		h := newHarness(t, mustLoad(t, routed(routedMachine), ""), true)
		h.d.Cell = true
		out, err := h.d.Dispatch(context.Background(), f.request("ruthless-reviewer"))
		if err != nil || out.Failure == nil {
			t.Fatalf("%s: the cell came out %v %+v", mode, err, out.Failure)
		}
		if fl := out.Failure; fl.Began() != began || fl.NotRun() != NotRunProvider || fl.Seen.Spent {
			t.Errorf("%s: Began = %v, NotRun = %q, Seen %+v; want Began %v on a provider that went down", mode, fl.Began(), fl.NotRun(), fl.Seen, began)
		}
	}
}

// TestARefusalIsTheLaunchsOnlyWhereWhatItNamedStands: the refusal of the very
// call the launch told the model to make is the launch's only while the brief
// is still the file abcd wrote and the receipt is absent or a file. Where the
// model had put something else there, what was refused is the model's making,
// and the failure is the model's.
func TestARefusalIsTheLaunchsOnlyWhereWhatItNamedStands(t *testing.T) {
	for _, tc := range []struct {
		mode string
		want NotRun
	}{
		{"refused-receipt", NotRunNamedPath},
		{"refused-brief", NotRunNamedPath},
		{"refused-receipt-linked", ""},
		{"refused-receipt-folder", ""},
		{"refused-brief-linked", ""},
		{"refused-brief-replaced", ""},
		{"refused-brief-written", ""},
		{"refused-brief-gone", ""},
		{"refused-handoff-moved", ""},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			f := newFake(t, tc.mode, OpenCode)
			c, _ := cellMachine(t)
			h := newHarness(t, c, false)
			h.d.Cell = true
			// No key, so nothing else of a cell looks at the answer's file.
			if err := routeCell(c, "implementer", OpenCode, "local/qwen"); err != nil {
				t.Fatal(err)
			}
			h.d.Validate = func(string, Request, Answer) error { return errors.New("there is no answer") }
			out, err := h.d.Dispatch(context.Background(), f.request("implementer"))
			if err != nil || out.Failure == nil || out.Failure.Reason != ReasonInvalid {
				t.Fatalf("the cell came out %v %+v", err, out.Failure)
			}
			if got := out.Failure.NotRun(); got != tc.want {
				t.Errorf("NotRun = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestACellThatEndsOnARefusedShellIsTheModelsFailure: a session whose last step
// is a shell call the model aimed at the folder its receipt sits in, refused,
// with no receipt written, is the model's failure: what a shell reaches is the
// model's choice, so it cannot be a way out of being scored.
func TestACellThatEndsOnARefusedShellIsTheModelsFailure(t *testing.T) {
	f := newFake(t, "refused-shell", OpenCode)
	c, _ := cellMachine(t)
	h := newHarness(t, c, false)
	h.d.Cell = true
	if err := routeCell(c, "implementer", OpenCode, "openrouter/vendor/model"); err != nil {
		t.Fatal(err)
	}
	h.d.Validate = func(_ string, req Request, _ Answer) error { _, err := os.Stat(req.Receipt); return err }
	out, err := h.d.Dispatch(context.Background(), f.request("implementer"))
	if err != nil || out.Failure == nil || out.Failure.Reason != ReasonInvalid || out.Failure.NotRun() != "" {
		t.Fatalf("the cell came out %v %+v; want its model's failure", err, out.Failure)
	}
}

// TestASessionThatEndedOnAPathTheModelChoseNamesIt: the path of the file call
// opencode refused as the last thing its session did is the one the failure
// names, as the model wrote it, a sibling of the receipt and a link to it
// among them; a shell call, a session that went on and one that ended on no
// refusal name none, and a path in the model's own text never counts.
func TestASessionThatEndedOnAPathTheModelChoseNamesIt(t *testing.T) {
	const hand = "/work/hand"
	refused := func(tool, key, path string) string { return toolEvent(tool, refusedSays, map[string]any{key: path}) }
	for _, tc := range []struct {
		name   string
		events []string
		want   string
	}{
		{"a sibling of the receipt", []string{refused("write", "filePath", hand+"/receipt.json.bak")}, hand + "/receipt.json.bak"},
		{"a link to the receipt", []string{refused("write", "filePath", hand+"/link.json")}, hand + "/link.json"},
		{"a path elsewhere", []string{refused("read", "filePath", "/etc/hosts")}, "/etc/hosts"},
		{"a folder searched", []string{refused("glob", "path", hand)}, hand},
		{"the first of two in a step", []string{refused("read", "filePath", "/a"), refused("read", "filePath", "/b")}, "/a"},
		{"a shell call", []string{toolEvent("bash", refusedSays, map[string]any{"command": "cat /etc/hosts", "workdir": hand})}, ""},
		{"a call that failed otherwise", []string{toolEvent("read", "no such file", map[string]any{"filePath": "/etc/hosts"})}, ""},
		{"a session that went on", []string{refused("read", "filePath", "/etc/hosts"), stepFinish, stepStart}, ""},
		{"a path in its text", []string{`{"type":"text","part":{"text":"` + refusedSays + ` /etc/hosts"}}`}, ""},
	} {
		stream := stepStart + "\n" + strings.Join(tc.events, "\n") + "\n" + stepFinish + "\n"
		if got := openCodeRefusedOn([]byte(stream)); got != tc.want {
			t.Errorf("%s: refused on %q, want %q", tc.name, got, tc.want)
		}
	}
	long := strings.Repeat("a", 2*maxRefusedOn)
	if got := openCodeRefusedOn([]byte(stepStart + "\n" + refused("read", "filePath", long) + "\n")); len(got) > maxRefusedOn+3 {
		t.Errorf("a path of %d bytes is named at %d", len(long), len(got))
	}
}

// TestAFailureNamesThePathItsModelChoseOnlyWhereAbcdNamedNone: a launch whose
// session ended on a path of the model's own carries it, and one that ended on
// the brief or receipt abcd named, or on a shell call, carries none.
func TestAFailureNamesThePathItsModelChoseOnlyWhereAbcdNamedNone(t *testing.T) {
	for _, tc := range []struct {
		mode string
		any  bool
	}{
		{"refused-receipt", false}, {"refused-brief", false}, {"refused-shell", false},
		{"refused-receipt-linked", true}, {"refused-receipt-folder", true}, {"refused-brief-linked", true},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			f := newFake(t, tc.mode, OpenCode)
			c, _ := cellMachine(t)
			h := newHarness(t, c, false)
			h.d.Cell = true
			if err := routeCell(c, "implementer", OpenCode, "local/qwen"); err != nil {
				t.Fatal(err)
			}
			h.d.Validate = func(string, Request, Answer) error { return errors.New("there is no answer") }
			out, err := h.d.Dispatch(context.Background(), f.request("implementer"))
			if err != nil || out.Failure == nil {
				t.Fatalf("the cell came out %v %+v", err, out.Failure)
			}
			if got := out.Failure.RefusedOn; (got != "") != tc.any {
				t.Errorf("RefusedOn = %q, want one named: %v", got, tc.any)
			}
		})
	}
}
