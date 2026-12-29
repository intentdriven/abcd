package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// The auto-facilitator rule at the hook and the verb (iss-2611241109321287):
// every fixture here commits facilitator.mode on its default branch, and
// nothing stands in for the read.

const autoRuleName = "(auto-facilitator)"

// autoCheckout is a managed checkout whose default branch commits
// facilitator.mode as value.
func autoCheckout(t *testing.T, value string) string {
	t.Helper()
	return modeCheckout(t, `{"facilitator": {"mode": "`+value+`"}}`)
}

// modeCheckout is a managed checkout whose default branch commits config, ""
// for no config of the mode at all, with budgets a loaded runner can meet.
func modeCheckout(t *testing.T, config string) string {
	t.Helper()
	root := mergingCheckout(t, config)
	ownHookBudgets(t, 30*time.Second)
	old := questionFacilitatorBudget
	questionFacilitatorBudget = 30 * time.Second
	t.Cleanup(func() { questionFacilitatorBudget = old })
	return root
}

// asked is the well-built question under header, with lines added before the
// question itself.
func asked(header string, lines ...string) hostQuestion {
	q := wellBuilt()
	q.Header = header
	if len(lines) > 0 {
		i := strings.LastIndex(q.Question, "\n")
		q.Question = q.Question[:i] + "\n" + strings.Join(lines, "\n") + "\n" + q.Question[i:]
	}
	return q
}

// draftOf is qs as a draft the verb reads.
func draftOf(t *testing.T, qs ...hostQuestion) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"questions": qs})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// verbSays runs the verb on qs and returns its JSON, decoded loosely, and its
// exit.
func verbSays(t *testing.T, qs ...hostQuestion) (map[string]any, int) {
	t.Helper()
	stdout, stderr, code := runGuard(draftOf(t, qs...), "guard", "question", "-", "--json")
	var res map[string]any
	if err := json.Unmarshal([]byte(stdout), &res); err != nil {
		t.Fatalf("the verb's output is not its JSON (exit %d): %v\nstdout %q\nstderr %q", code, err, stdout, stderr)
	}
	return res, code
}

// verbAgrees asserts the verb gives the hook's outcome on qs and says whether
// the rule applied.
func verbAgrees(t *testing.T, outcome question.Outcome, applied bool, qs ...hostQuestion) {
	t.Helper()
	res, _ := verbSays(t, qs...)
	if res["hook"] != string(outcome) || res["auto_facilitator"] != applied {
		t.Errorf("the verb says hook %v, auto_facilitator %v; want %q, %v", res["hook"], res["auto_facilitator"], outcome, applied)
	}
}

// autoRefusal runs the hook on qs, asserts the rule's refusal, and returns the
// reason.
func autoRefusal(t *testing.T, root string, qs ...hostQuestion) string {
	t.Helper()
	reason := hookDenyOf(t, askPayload(t, root, qs...))
	for _, want := range []string{autoRuleName, "on auto", "`abcd decide`"} {
		if !strings.Contains(reason, want) {
			t.Errorf("the refusal misses %q:\n%s", want, reason)
		}
	}
	return reason
}

// admits runs the hook on qs and asserts a silent admission.
func admits(t *testing.T, root string, qs ...hostQuestion) {
	t.Helper()
	stdout, stderr, code := runGuard(askPayload(t, root, qs...), "guard", "hook")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("want a silent admission; code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

// TestGuardQuestionAutoFacilitatorRefusesATechTab: on a committed auto the
// hook turns a Tech tab away without asking for another draft of it, and lets
// the same tab through once it has its line.
func TestGuardQuestionAutoFacilitatorRefusesATechTab(t *testing.T) {
	root := autoCheckout(t, "auto")
	reason := autoRefusal(t, root, asked("Tech Q1"))
	if !strings.Contains(reason, "Do not redraft tab 1") {
		t.Errorf("the refusal does not say not to redraft the tab:\n%s", reason)
	}
	for _, avoid := range []string{"fix each and ask again", questionPointerLine} {
		if strings.Contains(reason, avoid) {
			t.Errorf("the refusal sends the agent to redraft (%q):\n%s", avoid, reason)
		}
	}
	for _, want := range []string{"`Only you: <class>, <reason>`", "embargo-approve", "decision-review", "asked-for", "critical"} {
		if !strings.Contains(reason, want) {
			t.Errorf("the refusal misses %q:\n%s", want, reason)
		}
	}
	verbAgrees(t, question.OutcomeRefuse, true, asked("Tech Q1"))
	stdout, _, code := runGuard(draftOf(t, asked("Tech Q1")), "guard", "question", "-")
	if code != 1 || !strings.Contains(stdout, "auto-facilitator rule: applied") || strings.Contains(stdout, questionPointerLine) {
		t.Errorf("the verb's text: exit %d\n%s", code, stdout)
	}

	valid := asked("Tech Q1", "Only you: money, it spends your own")
	verbAgrees(t, question.OutcomeAdmit, true, valid)
	admits(t, root, valid)
	if got, err := mode.ReadAt(root); err != nil || got != mode.Facilitator {
		t.Errorf("mode after the admitted question = %q (%v)", got, err)
	}
}

// TestGuardQuestionAutoFacilitatorRefusesABadLine: each way of writing the
// line wrongly is still a refusal at the hook.
func TestGuardQuestionAutoFacilitatorRefusesABadLine(t *testing.T) {
	root := autoCheckout(t, "auto")
	for name, lines := range map[string][]string{
		"unknown class":       {"Only you: design, it is a big one"},
		"no reason":           {"Only you: money"},
		"two lines":           {"Only you: money, it spends your own", "Only you: publish, the release goes out"},
		"other naming nobody": {"Only you: other-reserved, this one feels big"},
	} {
		t.Run(name, func(t *testing.T) {
			autoRefusal(t, root, asked("Tech Q1", lines...))
			verbAgrees(t, question.OutcomeRefuse, true, asked("Tech Q1", lines...))
		})
	}
}

// TestGuardQuestionAutoFacilitatorLeavesOthers: a human mode admits a Tech
// question; under auto a Setup chip, a Product chip and another tool's
// question run as before.
func TestGuardQuestionAutoFacilitatorLeavesOthers(t *testing.T) {
	for _, tc := range []struct {
		name, mode, header string
		outcome            question.Outcome
	}{
		{"human", "human", "Tech Q1", question.OutcomeAdmit},
		{"setup", "auto", "Setup Q1/4", question.OutcomeAdmit},
		{"product", "auto", "Product Q1", question.OutcomeAdmit},
		{"another tool's", "auto", "Pick a theme", question.OutcomeAdmitUnchecked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := autoCheckout(t, tc.mode)
			verbAgrees(t, tc.outcome, false, asked(tc.header))
			admits(t, root, asked(tc.header))
		})
	}
}

// TestGuardQuestionAutoFacilitatorRefusesOneTabOfFour: the refusal names the
// one Tech tab and counts one part.
func TestGuardQuestionAutoFacilitatorRefusesOneTabOfFour(t *testing.T) {
	root := autoCheckout(t, "auto")
	qs := []hostQuestion{asked("Product Q1"), asked("Setup Q2"), asked("Tech Q3"),
		asked("Tech Q4", "Only you: money, it spends your own")}
	reason := autoRefusal(t, root, qs...)
	if !strings.Contains(reason, "): 1 part(s)") || !strings.Contains(reason, "tab 3, question text "+autoRuleName) {
		t.Errorf("want the one part, on tab 3:\n%s", reason)
	}
	verbAgrees(t, question.OutcomeRefuse, true, qs...)
}

// TestGuardQuestionAutoFacilitatorNumberHeader: a number header is judged
// where the mode names the facilitator, and not where it names the product
// thinker or nobody.
func TestGuardQuestionAutoFacilitatorNumberHeader(t *testing.T) {
	for _, tc := range []struct {
		from    mode.State
		refused bool
	}{{mode.Facilitator, true}, {mode.ProductThinker, false}, {mode.Managed, false}} {
		t.Run(string(tc.from), func(t *testing.T) {
			root := autoCheckout(t, "auto")
			setMode(t, root, tc.from)
			if tc.refused {
				verbAgrees(t, question.OutcomeRefuse, true, asked("Q1"))
				autoRefusal(t, root, asked("Q1"))
				return
			}
			verbAgrees(t, question.OutcomeAdmit, false, asked("Q1"))
			admits(t, root, asked("Q1"))
		})
	}
}

// TestGuardQuestionAutoFacilitatorModeUnread: a committed mode that is neither
// human nor auto cannot be read, so it is human: the question runs on the loud
// status, naming the rule, and the verb's result is partial.
func TestGuardQuestionAutoFacilitatorModeUnread(t *testing.T) {
	root := autoCheckout(t, "sideways")
	res, exit := verbSays(t, asked("Tech Q1"))
	unread, _ := json.Marshal(res["unread"])
	if exit != 2 || res["hook"] != string(question.OutcomeUnchecked) || res["partial"] != true || res["auto_facilitator"] != false ||
		!strings.Contains(string(unread), `"store":"facilitator"`) || !strings.Contains(string(unread), `"rules":["auto-facilitator"]`) {
		t.Errorf("the verb: exit %d, %v", exit, res)
	}
	stdout, stderr, code := runGuard(askPayload(t, root, asked("Tech Q1")), "guard", "hook")
	if code != 1 || stdout != "" {
		t.Fatalf("want exit 1 and nothing on stdout; code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if lines := strings.Split(strings.TrimRight(stderr, "\n"), "\n"); len(lines) != 1 ||
		!strings.Contains(lines[0], "facilitator.mode could not be read") || !strings.Contains(lines[0], "auto-facilitator rule was not applied") {
		t.Errorf("want the one line naming the mode and the rule; stderr = %q", stderr)
	}
	if strings.Contains(stderr, root) {
		t.Errorf("the line leaks the checkout's path: %q", stderr)
	}
	if !markedOpen(t, root) {
		t.Error("the admitted question was not marked open")
	}
	// A question the rule would not have judged says nothing of the mode.
	admits(t, root, asked("Product Q1"))
}

// TestGuardQuestionAutoFacilitatorRootUnfindable: where git will not name the
// root of a tree that looks managed, the mode was not read, and a Tech
// question says so.
func TestGuardQuestionAutoFacilitatorRootUnfindable(t *testing.T) {
	root := autoCheckout(t, "auto")
	fakeGit(t, `case "$*" in *rev-parse*) echo 'fatal: refused' >&2; exit 128;; esac
exec "$REAL_GIT" "$@"`)
	stdout, stderr, code := runGuard(askPayload(t, root, asked("Tech Q1")), "guard", "hook")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "auto-facilitator rule was not applied") {
		t.Errorf("want the loud admission; code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	verbAgrees(t, question.OutcomeUnchecked, false, asked("Tech Q1"))
}

// TestGuardQuestionAutoFacilitatorAway: while the person is away the away
// refusal comes first, unchanged.
func TestGuardQuestionAutoFacilitatorAway(t *testing.T) {
	root := autoCheckout(t, "auto")
	gitAt(t, root, "config", "--local", "user.name", "Alice")
	setAwayHere(t)
	reason := hookDenyOf(t, askPayload(t, root, asked("Tech Q1")))
	if !strings.Contains(reason, "the person is away") || strings.Contains(reason, "auto-facilitator") || strings.Contains(reason, "asking rules") {
		t.Errorf("want the away reason alone:\n%s", reason)
	}
	verbAgrees(t, question.OutcomeRefuseAway, false, asked("Tech Q1"))
}

// TestGuardQuestionAutoFacilitatorVerbWritesNothing: reading the mode leaves
// the checkout and the home as they were.
func TestGuardQuestionAutoFacilitatorVerbWritesNothing(t *testing.T) {
	root := autoCheckout(t, "auto")
	home := os.Getenv("HOME")
	before, beforeHome := treeHashes(t, root), treeHashes(t, home)
	verbAgrees(t, question.OutcomeRefuse, true, asked("Tech Q1"))
	for _, c := range []struct{ was, now map[string]string }{
		{before, treeHashes(t, root)}, {beforeHome, treeHashes(t, home)},
	} {
		for p, h := range c.now {
			if b, ok := c.was[p]; !ok || b != h {
				t.Errorf("the verb wrote %s", p)
			}
		}
	}
}

// writeMachineMode lays facilitator.mode in the computer's own file under the
// fixture's HOME.
func writeMachineMode(t *testing.T, value string) {
	t.Helper()
	dir := abcdhome.Path(os.Getenv("HOME"))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"facilitator": {"mode": "`+value+`"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
}

// verbText is the verb's text on qs.
func verbText(t *testing.T, qs ...hostQuestion) string {
	t.Helper()
	stdout, _, _ := runGuard(draftOf(t, qs...), "guard", "question", "-")
	return stdout
}

// loud runs the hook on a question that is admitted with the one line saying
// the auto-facilitator rule was not applied, and returns it.
func loud(t *testing.T, root string, q hostQuestion) string {
	t.Helper()
	stdout, stderr, code := runGuard(askPayload(t, root, q), "guard", "hook")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "facilitator.mode could not be read") ||
		!strings.Contains(stderr, "auto-facilitator rule was not applied") {
		t.Fatalf("want the loud admission; code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	return stderr
}

// TestGuardQuestionAutoFacilitatorNamesTheTabsToDecide: beside a tab the rule
// accepts or leaves alone, the refusal parts what is decided from what is
// still asked, and so keeps sending the next draft to the check.
func TestGuardQuestionAutoFacilitatorNamesTheTabsToDecide(t *testing.T) {
	for name, beside := range map[string]hostQuestion{
		"a Tech tab with a line": asked("Tech Q2", "Only you: money, it spends your own"),
		"a Setup tab":            asked("Setup Q2"),
		"a Product tab":          asked("Product Q2"),
	} {
		t.Run(name, func(t *testing.T) {
			root := autoCheckout(t, "auto")
			qs := []hostQuestion{asked("Tech Q1"), beside}
			for who, text := range map[string]string{"the hook": autoRefusal(t, root, qs...), "the verb": verbText(t, qs...)} {
				for _, want := range []string{"Do not redraft tab 1 ", "ask the remaining tabs again without tab 1", strings.TrimSpace(questionPointerLine)} {
					if !strings.Contains(text, want) {
						t.Errorf("%s misses %q:\n%s", who, want, text)
					}
				}
				if strings.Contains(text, "redraft tab 2") || strings.Contains(text, "without tab 2") {
					t.Errorf("%s says to decide a tab the rule accepted:\n%s", who, text)
				}
			}
			res, _ := verbSays(t, qs...)
			if got, _ := json.Marshal(res["decide_tabs"]); string(got) != "[1]" {
				t.Errorf("decide_tabs = %s, want [1]", got)
			}
		})
	}
}

// TestGuardQuestionAutoFacilitatorAWrongLineIsCorrected: a tab whose line is
// wrong is to be corrected, not decided, and keeps the pointer to the check;
// the classes are glossed, delete above all.
func TestGuardQuestionAutoFacilitatorAWrongLineIsCorrected(t *testing.T) {
	root := autoCheckout(t, "auto")
	wrong := asked("Tech Q1", "Only you: design, it is a big one")
	reason := autoRefusal(t, root, wrong)
	for who, text := range map[string]string{"the hook": reason, "the verb": verbText(t, wrong)} {
		for _, want := range []string{"Correct the `Only you:` line on tab 1", "delete (a destructive act: deleting what the session did not create",
			"overwriting uncommitted work", "a force push", "discarding a peer's work", strings.TrimSpace(questionPointerLine)} {
			if !strings.Contains(text, want) {
				t.Errorf("%s misses %q:\n%s", who, want, text)
			}
		}
	}
	if head, _, _ := strings.Cut(reason, "\n"); strings.Contains(head, "decide it") {
		t.Errorf("the head line says to decide a tab whose line is to be corrected: %s", head)
	}
	both := []hostQuestion{asked("Tech Q1"), asked("Tech Q2", "Only you: money")}
	mixed := autoRefusal(t, root, both...)
	for _, want := range []string{"Do not redraft tab 1 ", "Correct the `Only you:` line on tab 2", "ask the remaining tabs again without tab 1"} {
		if !strings.Contains(mixed, want) {
			t.Errorf("the mixed refusal misses %q:\n%s", want, mixed)
		}
	}
	// Two tabs with no line are decided, and there is nothing to ask again.
	none := autoRefusal(t, root, asked("Tech Q1"), asked("Tech Q2"))
	if !strings.Contains(none, "Do not redraft tabs 1 and 2 ") || strings.Contains(none, "remaining tabs") || strings.Contains(none, strings.TrimSpace(questionPointerLine)) {
		t.Errorf("want the two tabs to decide and nothing to ask again:\n%s", none)
	}
}

// TestGuardQuestionAutoFacilitatorSaysWhoseSettingItIs: both front doors name
// the setting's source and how fresh the reading of it is.
func TestGuardQuestionAutoFacilitatorSaysWhoseSettingItIs(t *testing.T) {
	root := autoCheckout(t, "auto")
	q := asked("Tech Q1")
	res, _ := verbSays(t, q)
	says, _ := res["facilitator_mode_says"].(string)
	if says != "the project enforces auto" {
		t.Errorf("facilitator_mode_says = %q", says)
	}
	for who, text := range map[string]string{"the hook": autoRefusal(t, root, q), "the verb": verbText(t, q)} {
		if !strings.Contains(text, "the project enforces auto") {
			t.Errorf("%s does not say whose setting it is:\n%s", who, text)
		}
	}
}

// TestGuardQuestionAutoFacilitatorNamesTheRefItRead: both front doors name the
// ref the mode was read at, and say a remote branch is only as new as the last
// fetch.
func TestGuardQuestionAutoFacilitatorNamesTheRefItRead(t *testing.T) {
	for _, tc := range []struct {
		ref, says string
	}{
		{"main", "read at main"},
		{"origin/main", "read at origin/main, as last fetched"},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			root := autoCheckout(t, "auto")
			if strings.HasPrefix(tc.ref, "origin/") {
				mergingGit(t, root, "update-ref", "refs/remotes/origin/main", "HEAD")
				mergingGit(t, root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
			}
			q := asked("Tech Q1")
			res, _ := verbSays(t, q)
			if res["facilitator_mode_ref"] != tc.ref {
				t.Errorf("facilitator_mode_ref = %v", res["facilitator_mode_ref"])
			}
			for who, text := range map[string]string{"the hook": autoRefusal(t, root, q), "the verb": verbText(t, q)} {
				if !strings.Contains(text, tc.says) {
					t.Errorf("%s misses %q:\n%s", who, tc.says, text)
				}
			}
		})
	}
	autoCheckout(t, "human")
	if text := verbText(t, asked("Tech Q1")); !strings.Contains(text, "not applied: facilitator.mode is not auto (read at main)") {
		t.Errorf("the verb does not name the ref of a mode that is not auto:\n%s", text)
	}
}

// TestGuardQuestionAutoFacilitatorSaysToSetTheModeBack: where every tab is to
// be decided no question reaches the facilitator to reset the waiting-on mode,
// so both front doors say to set it back; not while a tab is still to be asked,
// and not where the mode waits on nobody.
func TestGuardQuestionAutoFacilitatorSaysToSetTheModeBack(t *testing.T) {
	const back = "set the waiting-on mode back with `abcd mode managed`"
	for _, tc := range []struct {
		name string
		from mode.State
		tabs []hostQuestion
		want bool
	}{
		{"every tab is decided", mode.Facilitator, []hostQuestion{asked("Q1")}, true},
		{"a tab is still to be asked", mode.Facilitator, []hostQuestion{asked("Q1"), asked("Setup Q2")}, false},
		{"the mode waits on nobody", mode.Managed, []hostQuestion{asked("Tech Q1")}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := autoCheckout(t, "auto")
			setMode(t, root, tc.from)
			verb := verbText(t, tc.tabs...)
			for who, text := range map[string]string{"the verb": verb, "the hook": autoRefusal(t, root, tc.tabs...)} {
				if got := strings.Contains(text, back); got != tc.want {
					t.Errorf("%s says to set the mode back: %v, want %v\n%s", who, got, tc.want, text)
				}
			}
		})
	}
}

// TestGuardQuestionAutoFacilitatorCriticalPasses: a matter marked critical,
// with the harm named, is asked.
func TestGuardQuestionAutoFacilitatorCriticalPasses(t *testing.T) {
	root := autoCheckout(t, "auto")
	q := asked("Tech Q1", "Only you: critical, the harm is lost work")
	verbAgrees(t, question.OutcomeAdmit, true, q)
	admits(t, root, q)
}

// TestGuardQuestionAutoFacilitatorMachineFileAlone: a project that sets no
// mode leaves it to the computer's file, and auto there refuses.
func TestGuardQuestionAutoFacilitatorMachineFileAlone(t *testing.T) {
	root := modeCheckout(t, "")
	writeMachineMode(t, "auto")
	reason := autoRefusal(t, root, asked("Tech Q1"))
	if !strings.Contains(reason, "this computer's file sets auto") {
		t.Errorf("the refusal does not say the computer's file set it:\n%s", reason)
	}
	verbAgrees(t, question.OutcomeRefuse, true, asked("Tech Q1"))
}

// TestGuardQuestionAutoFacilitatorUnmanaged: a checkout abcd does not manage
// is not held to the person's own auto.
func TestGuardQuestionAutoFacilitatorUnmanaged(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	root := t.TempDir()
	gitInitAt(t, root)
	root = realPath(t, root)
	mergingGit(t, root, "commit", "--allow-empty", "-m", "root")
	t.Chdir(root)
	ownHookBudgets(t, 30*time.Second)
	writeMachineMode(t, "auto")
	admits(t, root, asked("Tech Q1"))
	verbAgrees(t, question.OutcomeAdmit, false, asked("Tech Q1"))
}

// TestGuardQuestionAutoFacilitatorDriveStage: on a drive's stage the mode is
// not read, as no other reader of it is.
func TestGuardQuestionAutoFacilitatorDriveStage(t *testing.T) {
	root := autoCheckout(t, "auto")
	t.Setenv(runner.StageWritesEnv, t.TempDir())
	admits(t, root, asked("Tech Q1"))
	verbAgrees(t, question.OutcomeAdmit, false, asked("Tech Q1"))
}

// TestGuardQuestionAutoFacilitatorSpentBudget: a read that runs out of time
// says so rather than passing as human.
func TestGuardQuestionAutoFacilitatorSpentBudget(t *testing.T) {
	root := autoCheckout(t, "auto")
	questionFacilitatorBudget = time.Nanosecond
	if line := loud(t, root, asked("Tech Q1")); !strings.Contains(line, "did not answer in time") {
		t.Errorf("the line does not say the time ran out: %q", line)
	}
}

// TestGuardQuestionAutoFacilitatorGitFailure: a git that fails is not a
// repository with no default branch, so it is said.
func TestGuardQuestionAutoFacilitatorGitFailure(t *testing.T) {
	root := autoCheckout(t, "auto")
	fakeGit(t, `case "$*" in *"^{commit}"*) echo 'fatal: broken' >&2; exit 128;; esac
exec "$REAL_GIT" "$@"`)
	loud(t, root, asked("Tech Q1"))
	verbAgrees(t, question.OutcomeUnchecked, false, asked("Tech Q1"))
}

// TestGuardQuestionAutoFacilitatorNoDefaultBranch: a repository with no
// default branch has no committed mode to read, so the tab is admitted, the
// check is whole, and the verb says why no rule applied.
func TestGuardQuestionAutoFacilitatorNoDefaultBranch(t *testing.T) {
	root := modeCheckout(t, "")
	mergingGit(t, root, "branch", "-m", "feature")
	admits(t, root, asked("Tech Q1"))
	res, code := verbSays(t, asked("Tech Q1"))
	if note, _ := res["facilitator_mode_note"].(string); code != 0 || res["partial"] != false || !strings.Contains(note, "no default branch") {
		t.Errorf("exit %d, partial %v, facilitator_mode_note %q", code, res["partial"], note)
	}
	if text := verbText(t, asked("Tech Q1")); !strings.Contains(text, "auto-facilitator rule: not applied: the repository has no default branch") {
		t.Errorf("the verb does not say why the rule was not applied:\n%s", text)
	}
}

// TestGuardQuestionAutoFacilitatorRefusedHome: a home that is not the
// account's own is settled by the resolver itself, so it is no unread mode:
// the computer's file is not read, and nothing is said.
func TestGuardQuestionAutoFacilitatorRefusedHome(t *testing.T) {
	root := modeCheckout(t, "")
	writeMachineMode(t, "auto")
	other := t.TempDir()
	old := landing.AccountHome
	landing.AccountHome = func() (string, error) { return other, nil }
	t.Cleanup(func() { landing.AccountHome = old })
	admits(t, root, asked("Tech Q1"))
	verbAgrees(t, question.OutcomeAdmit, false, asked("Tech Q1"))
	if res, code := verbSays(t, asked("Tech Q1")); code != 0 || res["partial"] != false {
		t.Errorf("exit %d, partial %v, want a whole check", code, res["partial"])
	}
}

// TestGuardQuestionAutoFacilitatorManagedUnanswered: a git that cannot say
// whether a linked worktree is managed is not an unmanaged checkout.
func TestGuardQuestionAutoFacilitatorManagedUnanswered(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	main := t.TempDir()
	gitInitAt(t, main)
	main = realPath(t, main)
	mergingGit(t, main, "commit", "--allow-empty", "-m", "root")
	if err := os.Mkdir(filepath.Join(main, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(realPath(t, t.TempDir()), "linked")
	mergingGit(t, main, "worktree", "add", "-q", "-b", "other", linked)
	if ok, err := questionManaged(context.Background(), linked); !ok || err != nil {
		t.Fatalf("the linked worktree of a managed checkout: %v, %v", ok, err)
	}
	fakeGit(t, `case "$*" in *--git-common-dir*) echo 'fatal: broken' >&2; exit 128;; esac
exec "$REAL_GIT" "$@"`)
	if ok, err := questionManaged(context.Background(), linked); ok || err == nil {
		t.Errorf("an unanswered question read as %v, %v; want unmanaged with the failure", ok, err)
	}
	if ok, err := questionManaged(context.Background(), t.TempDir()); ok || err != nil {
		t.Errorf("a folder with no checkout: %v, %v", ok, err)
	}
}

// TestGuardQuestionAutoFacilitatorReadOnlyWhenNeeded: a call with nothing for
// the rule to judge costs no read of the committed config.
func TestGuardQuestionAutoFacilitatorReadOnlyWhenNeeded(t *testing.T) {
	root := autoCheckout(t, "auto")
	log := filepath.Join(t.TempDir(), "git.log")
	fakeGit(t, `printf '%s\n' "$*" >>'`+log+`'
exec "$REAL_GIT" "$@"`)
	reads := func() int {
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for line := range strings.Lines(string(b)) {
			if strings.Contains(line, "ls-tree") && strings.Contains(line, ".abcd/config.json") {
				n++
			}
		}
		return n
	}
	admits(t, root, asked("Product Q1"))
	admits(t, root, asked("Setup Q1/4"))
	if n := reads(); n != 0 {
		t.Errorf("a call with no tab the rule could judge read the mode %d time(s)", n)
	}
	autoRefusal(t, root, asked("Tech Q1"))
	if reads() == 0 {
		t.Error("a Tech tab did not read the committed mode, so this test sees no read at all")
	}
}

// TestAutoFacilitatorPageAndHelpSayTheCheckSeesFormOnly: the check cannot
// tell whether a class or a reason is true, and both places that describe it
// say so.
func TestAutoFacilitatorPageAndHelpSayTheCheckSeesFormOnly(t *testing.T) {
	cmd, _, err := NewRootCommand().Find([]string{"guard", "question"})
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join("..", "..", "..", "commands", "guard.md"))
	if err != nil {
		t.Fatal(err)
	}
	for what, text := range map[string]string{"the help": cmd.Long, "commands/guard.md": string(page)} {
		folded := strings.Join(strings.Fields(text), " ")
		for _, want := range []string{"sees the line's form only", "a false class breaks the rule"} {
			if !strings.Contains(folded, want) {
				t.Errorf("%s does not say %q", what, want)
			}
		}
	}
}
