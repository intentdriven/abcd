package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/findings"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/spf13/cobra"
)

// hook_findings_test.go — step 2 of spc-2611252115253843: a session's own
// closing text read and its stop held for the findings list, and the notice
// at its start.

const findingsBlock = "\n```abcd-findings\nuntested: the retry may loop forever\n```\n"

// findingsCheckout is a managed checkout with nothing owed, the findings
// part given room to scan under load, and no stage variable set.
func findingsCheckout(t *testing.T) string {
	t.Helper()
	root := awayCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	fakeOwed(t, &autonomy.Owed{})
	prev := stopFindingsBudget
	stopFindingsBudget = time.Minute
	t.Cleanup(func() { stopFindingsBudget = prev })
	for _, k := range []string{runner.StageWritesEnv, runner.StageHomeEnv, runner.StageRoleEnv, runner.StageBaseEnv} {
		t.Setenv(k, "")
	}
	return root
}

// sessionOpen is the open entries of session on root's list.
func sessionOpen(t *testing.T, root, session string) []findings.Entry {
	t.Helper()
	v, err := owedStore(t, root).Read()
	if err != nil {
		t.Fatal(err)
	}
	return v.SessionOwed(session, true)
}

// TestTheStopIsHeldOnceWhenTheListGains: a closing text whose block puts an
// entry holds the stop once, naming it by handle, kind and text and the act
// that clears it; the same text again, and a shorter list, are allowed with
// the person's line, or with nothing once none is owed.
func TestTheStopIsHeldOnceWhenTheListGains(t *testing.T) {
	root := findingsCheckout(t)
	out, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done."+findingsBlock))
	es := sessionOpen(t, root, "s1")
	if len(es) != 1 {
		t.Fatalf("the block put %d entries, want 1 (stderr %s)", len(es), se)
	}
	h := es[0].Handle()
	if out.Decision != "block" || !strings.Contains(out.Reason, h+" (untested, new): the retry may loop forever") ||
		!strings.Contains(out.Reason, "capture owed <handle>") || !strings.Contains(out.Reason, "name the handle on each line that answers") {
		t.Fatalf("the list gained: %s", so)
	}
	// Said again: the same entry, no hold, the person's line.
	out, so, _ = runStop(t, stopHookPayload(t, "s1", root, true, "Done."+findingsBlock))
	if out.Decision != "" || !strings.Contains(out.SystemMessage, "1 finding this session put is still on the list") {
		t.Fatalf("the same list again: %s", so)
	}
	if n := len(sessionOpen(t, root, "s1")); n != 1 {
		t.Fatalf("said again, the list holds %d", n)
	}
	// Settled, the list only shrank: nothing holds and nothing is said.
	if _, err := owedStore(t, root).Settle(context.Background(), findings.SettleRequest{Handles: []string{h}, Act: findings.ActRefuted, Reason: "ran it", Checkout: root, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, so, _ := runStop(t, stopHookPayload(t, "s1", root, false, "Done.")); so != "" {
		t.Fatalf("a list that only shrank: %s", so)
	}
}

// TestAWordsEntryHoldsOnlyWhileAwayOrInAnImplementersStage: an entry the
// words alone made stays on the list and in the count while the person is
// present, and holds the stop while they are away (joined to the away
// check's own answer) and in a drive's implementer stage; a validator's
// stage is left alone, read for nothing.
func TestAWordsEntryHoldsOnlyWhileAwayOrInAnImplementersStage(t *testing.T) {
	t.Run("present", func(t *testing.T) {
		root := findingsCheckout(t)
		out, so, _ := runStop(t, stopHookPayload(t, "w1", root, false, "The lint failure is pre-existing."))
		if out.Decision != "" || !strings.Contains(out.SystemMessage, "1 finding this session put") {
			t.Fatalf("present, a words entry: %s", so)
		}
		if es := sessionOpen(t, root, "w1"); len(es) != 1 || !es[0].Words || es[0].Kind != findings.KindLine {
			t.Fatalf("the words entry as stored: %+v", es)
		}
	})
	t.Run("away, joined", func(t *testing.T) {
		root := findingsCheckout(t)
		setAwayAt(t, root, stopTestNow, false)
		owed := autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
		fakeOwed(t, &owed)
		out, so, _ := runStop(t, stopHookPayload(t, "w2", root, false, "The lint failure is pre-existing."))
		es := sessionOpen(t, root, "w2")
		if len(es) != 1 || out.Decision != "block" || !strings.Contains(out.Reason, "feat/behind") || !strings.Contains(out.Reason, es[0].Handle()) {
			t.Fatalf("away, one answer with the away reason: %s", so)
		}
	})
	t.Run("away, a wake qualifying", func(t *testing.T) {
		root := findingsCheckout(t)
		setAwayAt(t, root, stopTestNow, false)
		out, so, _ := runStop(t, stopHookPayload(t, "w3", root, false, "Two tests still fail.", "*/10 * * * *"))
		es := sessionOpen(t, root, "w3")
		if len(es) != 1 || es[0].Kind != findings.KindCheck || out.Decision != "block" || !strings.Contains(out.Reason, es[0].Handle()) {
			t.Fatalf("away with a wake, the list holds alone: %s", so)
		}
		if st, err := autonomy.LoadSession(context.Background(), root, "w3"); err != nil || st.Blocks != 1 || st.State != autonomy.StateWorking {
			t.Errorf("the hold counted toward the away cap: %+v, %v", st, err)
		}
	})
	t.Run("an implementer's stage", func(t *testing.T) {
		root := findingsCheckout(t)
		t.Setenv(runner.StageWritesEnv, t.TempDir())
		t.Setenv(runner.StageRoleEnv, "implementer")
		asked := fakeOwed(t, &autonomy.Owed{})
		out, so, _ := runStop(t, stopHookPayload(t, "w4", root, false, "The flaky test is left for later."))
		if es := sessionOpen(t, root, "w4"); len(es) != 1 || out.Decision != "block" || !strings.Contains(out.Reason, es[0].Handle()) {
			t.Fatalf("an implementer's stage: %s", so)
		}
		if len(*asked) != 0 {
			t.Errorf("a stage's stop read the owed work")
		}
	})
	t.Run("a validator's stage", func(t *testing.T) {
		root := findingsCheckout(t)
		t.Setenv(runner.StageWritesEnv, t.TempDir())
		t.Setenv(runner.StageRoleEnv, "ruthless-reviewer")
		if _, so, se := runStop(t, stopHookPayload(t, "w5", root, false, "Done."+findingsBlock)); so != "" || se != "" {
			t.Fatalf("a validator's stage: stdout %q stderr %q", so, se)
		}
		if es := sessionOpen(t, root, "w5"); len(es) != 0 {
			t.Fatalf("a validator's stage put %+v", es)
		}
	})
}

// TestTheFifthHoldInAChainIsAllowed: at most four holds in one chain of held
// stops, and then the stop is allowed with the line.
func TestTheFifthHoldInAChainIsAllowed(t *testing.T) {
	root := findingsCheckout(t)
	for i, text := range []string{"one", "two", "three", "four", "five"} {
		out, so, _ := runStop(t, stopHookPayload(t, "c1", root, i > 0, "Done.\n```abcd-findings\nuntested: "+text+"\n```\n"))
		if held := out.Decision == "block"; held != (i < findings.MaxHoldChain) {
			t.Fatalf("stop %d of the chain: %s", i+1, so)
		}
		if i == findings.MaxHoldChain && !strings.Contains(out.SystemMessage, "held this chain of stops 4 times") {
			t.Fatalf("the fifth stop's line: %s", so)
		}
	}
	// A new chain holds again for what is new.
	if out, so, _ := runStop(t, stopHookPayload(t, "c1", root, false, "Done.\n```abcd-findings\nuntested: six\n```\n")); out.Decision != "block" {
		t.Fatalf("a new chain: %s", so)
	}
}

// TestAnAnswerInAChainIsReadForTheBlockAlone: in a chain of held stops, a
// closing text naming a handle of its session answers the hold and makes no
// entry by words.
func TestAnAnswerInAChainIsReadForTheBlockAlone(t *testing.T) {
	root := findingsCheckout(t)
	runStop(t, stopHookPayload(t, "a1", root, false, "Done."+findingsBlock))
	first := sessionOpen(t, root, "a1")
	if len(first) != 1 {
		t.Fatalf("the block put %d entries, want 1", len(first))
	}
	h := first[0].Handle()
	answer := h + ": the retry is a known bug, and the flaky test it met is pre-existing; captured below.\n" +
		"```abcd-findings\ncaptured iss-1: the retry\n```\n"
	out, so, _ := runStop(t, stopHookPayload(t, "a1", root, true, answer))
	for _, e := range sessionOpen(t, root, "a1") {
		if e.Words {
			t.Fatalf("an answer was read for words: %+v", e)
		}
	}
	// The block's claim on a record no ledger holds is a known entry, held.
	if out.Decision != "block" || !strings.Contains(out.Reason, "(known, new)") {
		t.Fatalf("the answer's block: %s", so)
	}
	// Outside a chain the same words are read.
	runStop(t, stopHookPayload(t, "a1", root, false, h+": a pre-existing fault."))
	words := 0
	for _, e := range sessionOpen(t, root, "a1") {
		if e.Words {
			words++
		}
	}
	if words != 0 {
		// A line naming a handle of the list is passed, chain or not.
		t.Fatalf("a line naming a handle of the list was listed")
	}
}

// TestAnUnreadableListOrMarkAllowsTheStopAndSaysSo.
func TestAnUnreadableListOrMarkAllowsTheStopAndSaysSo(t *testing.T) {
	t.Run("a mark that cannot be read", func(t *testing.T) {
		root := findingsCheckout(t)
		runStop(t, stopHookPayload(t, "u1", root, false, "Done."+findingsBlock))
		mark := abcdhome.Path(os.Getenv("HOME"), "findings", rootSHAOf(t, root), "held", "u1.json")
		if err := os.Chmod(mark, 0o644); err != nil {
			t.Fatal(err)
		}
		out, so, _ := runStop(t, stopHookPayload(t, "u1", root, false, "Done.\n```abcd-findings\nuntested: another\n```\n"))
		if out.Decision != "" || !strings.Contains(out.SystemMessage, "could not be read") {
			t.Fatalf("an unreadable mark: %s", so)
		}
	})
	t.Run("a mark that cannot be written", func(t *testing.T) {
		root := findingsCheckout(t)
		held := abcdhome.Path(os.Getenv("HOME"), "findings", rootSHAOf(t, root), "held")
		if err := os.MkdirAll(filepath.Dir(held), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(held, []byte("not a folder"), 0o600); err != nil {
			t.Fatal(err)
		}
		out, so, _ := runStop(t, stopHookPayload(t, "u2", root, false, "Done."+findingsBlock))
		if out.Decision != "" || !strings.Contains(out.SystemMessage, "could not be read") && !strings.Contains(out.SystemMessage, "could not be written") {
			t.Fatalf("an unwritable mark: %s", so)
		}
	})
	t.Run("a list that cannot be read", func(t *testing.T) {
		root := findingsCheckout(t)
		runStop(t, stopHookPayload(t, "u3", root, false, "Done."+findingsBlock))
		open := abcdhome.Path(os.Getenv("HOME"), "findings", rootSHAOf(t, root), "open")
		if err := os.Chmod(open, 0o777); err != nil {
			t.Fatal(err)
		}
		out, so, _ := runStop(t, stopHookPayload(t, "u3", root, false, "Done.\n```abcd-findings\nuntested: another\n```\n"))
		if out.Decision != "" || !strings.Contains(out.SystemMessage, "the findings list could not be read") {
			t.Fatalf("an unreadable list: %s", so)
		}
	})
}

// TestTheMarkIsKeptOutsideTheSessionState: an older build that rewrites the
// session's state without the mark does not drop it.
func TestTheMarkIsKeptOutsideTheSessionState(t *testing.T) {
	root := findingsCheckout(t)
	runStop(t, stopHookPayload(t, "m1", root, false, "Done."+findingsBlock))
	if err := autonomy.SaveSession(root, "m1", autonomy.SessionState{SchemaVersion: 1}); err != nil {
		t.Fatal(err)
	}
	if out, so, _ := runStop(t, stopHookPayload(t, "m1", root, false, "Done."+findingsBlock)); out.Decision != "" {
		t.Fatalf("the state rewritten, the same list held again: %s", so)
	}
}

// TestAnOwedReadThatFailsKeepsTheHold: the hold is judged before the owed
// read, and an owed read that fails goes through it.
func TestAnOwedReadThatFailsKeepsTheHold(t *testing.T) {
	root := findingsCheckout(t)
	prev := stopOwedReader
	stopOwedReader = func(context.Context, autonomy.ReadOptions) (autonomy.Owed, error) {
		return autonomy.Owed{}, errors.New("the forge said no")
	}
	t.Cleanup(func() { stopOwedReader = prev })
	out, so, se := runStop(t, stopHookPayload(t, "o1", root, false, "Done."+findingsBlock))
	if out.Decision != "block" || !strings.Contains(out.Reason, "the retry may loop forever") || !strings.Contains(se, "owed work could not be read") {
		t.Fatalf("an owed read that failed: %s\nstderr %s", so, se)
	}
}

// TestRulesOffAndAnUnmanagedCheckoutReadNothing: the kill switch, and a
// checkout abcd does not manage, read and write nothing of the list.
func TestRulesOffAndAnUnmanagedCheckoutReadNothing(t *testing.T) {
	t.Run("rules off", func(t *testing.T) {
		root := findingsCheckout(t)
		if err := os.MkdirAll(filepath.Join(root, ".abcd"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, ".abcd", "rules.json"), []byte(`{"schema_version": 1, "disabled": true, "domains": {}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, so, _ := runStop(t, stopHookPayload(t, "r1", root, false, "Done."+findingsBlock)); so != "" {
			t.Fatalf("rules off: %s", so)
		}
		if _, err := os.Stat(abcdhome.Path(os.Getenv("HOME"), "findings")); !os.IsNotExist(err) {
			t.Errorf("rules off, the list was written: %v", err)
		}
	})
	t.Run("unmanaged", func(t *testing.T) {
		awayCheckout(t)
		repo := unmanagedOwnUnpushed(t)
		if _, so, _ := runStop(t, stopHookPayload(t, "r2", repo, false, "Done."+findingsBlock)); so != "" {
			t.Fatalf("unmanaged: %s", so)
		}
		if _, err := os.Stat(abcdhome.Path(os.Getenv("HOME"), "findings")); !os.IsNotExist(err) {
			t.Errorf("unmanaged, the list was written: %v", err)
		}
	})
}

// TestNoForgeIsAskedWhilePresent: the list's hold reads the disk alone.
func TestNoForgeIsAskedWhilePresent(t *testing.T) {
	root, ghLog := ownedUnpushedCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	prev := stopFindingsBudget
	stopFindingsBudget = time.Minute
	t.Cleanup(func() { stopFindingsBudget = prev })
	out, so, _ := runStop(t, stopHookPayload(t, "g1", root, false, "Done."+findingsBlock))
	if out.Decision != "block" {
		t.Fatalf("present, the list gained: %s", so)
	}
	if calls := ghCalls(t, ghLog); calls != "" {
		t.Errorf("present, the forge was asked:\n%s", calls)
	}
}

// TestAPrivateTextReachesNoRenderOfTheStopOrTheStart: a private entry's text
// is in no hold, no line and no notice.
func TestAPrivateTextReachesNoRenderOfTheStopOrTheStart(t *testing.T) {
	root := findingsCheckout(t)
	const secret = "a-planted-private-text-never-shown"
	if _, _, err := owedStore(t, root).Put(context.Background(), findings.Entry{Kind: findings.KindPrivate, Session: "p1", Checkout: root, Text: secret, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	_, so, se := runStop(t, stopHookPayload(t, "p1", root, false, "Done."+findingsBlock))
	start, sse, _ := runSplit(t, awayStartPayload("p2", root, "startup"), "hook", "session-start")
	for _, s := range []string{so, se, start, sse} {
		if strings.Contains(s, secret) {
			t.Fatalf("the private text reached a render: %s", s)
		}
	}
}

// TestTheSessionStartNamesWhatAnEarlierSessionLeft: the count, the command,
// and each entry an earlier session left in this checkout by handle and
// kind, ten at most, within 600 bytes; never its text, never this session's
// own, another checkout's or a private one.
func TestTheSessionStartNamesWhatAnEarlierSessionLeft(t *testing.T) {
	root := findingsCheckout(t)
	s := owedStore(t, root)
	var handles []string
	for i := range 12 {
		got, _, err := s.Put(context.Background(), findings.Entry{Kind: findings.KindUntested, Session: "earlier", Checkout: root,
			Text: "left text " + string(rune('a'+i)), At: time.Now().Add(time.Duration(i) * time.Second)})
		if err != nil {
			t.Fatal(err)
		}
		handles = append(handles, got[0].Handle())
	}
	own, _, _ := s.Put(context.Background(), findings.Entry{Kind: findings.KindDoubt, Session: "now", Checkout: root, Text: "my own", At: time.Now()})
	other, _, _ := s.Put(context.Background(), findings.Entry{Kind: findings.KindDoubt, Session: "earlier", Checkout: "/elsewhere", Text: "another checkout's", At: time.Now()})
	so, _, err := runSplit(t, awayStartPayload("now", root, "startup"), "hook", "session-start")
	if err != nil {
		t.Fatal(err)
	}
	var notice string
	for _, ln := range strings.Split(so, "\n") {
		if strings.Contains(ln, "an earlier session left") {
			notice = ln
		}
	}
	if notice == "" || !strings.Contains(notice, "12 finding(s)") || !strings.Contains(notice, "and 2 more") || !strings.Contains(notice, "capture owed") || len(notice) > 600 {
		t.Fatalf("the notice (%d bytes): %q\nstdout %s", len(notice), notice, so)
	}
	for i, h := range handles {
		if named := strings.Contains(notice, h+" (untested)"); named != (i < 10) {
			t.Errorf("handle %d named %v: %q", i, named, notice)
		}
	}
	for _, bad := range []string{own[0].Handle(), other[0].Handle(), "left text", "my own"} {
		if strings.Contains(so, bad) {
			t.Errorf("the start carried %q", bad)
		}
	}
	// None left: no notice.
	empty := findingsCheckout(t)
	if so, _, _ := runSplit(t, awayStartPayload("now", empty, "startup"), "hook", "session-start"); strings.Contains(so, "earlier session left") {
		t.Errorf("a checkout with nothing left: %s", so)
	}
}

// TestAnEntryIsALanesOnlyWhereARunNamesIt: an entry put from the worktree the
// store derives for a run's lane, named by that run's state, is placed in
// that lane; the same worktree with no run naming it is unplaced.
func TestAnEntryIsALanesOnlyWhereARunNamesIt(t *testing.T) {
	root := findingsCheckout(t)
	sha := rootSHAOf(t, root)
	const run, lane = "run-0000000000000001", "lane-1"
	store := filepath.Join(os.Getenv("HOME"), filepath.FromSlash(worktree.StoreRel), sha)
	if err := os.MkdirAll(store, 0o700); err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(store, run+"-"+lane)
	gitAt(t, root, "worktree", "add", "-q", "-b", "build/"+run+"-"+lane, wt)
	wt = realPath(t, wt)
	if out, so, _ := runStop(t, stopHookPayload(t, "l1", wt, false, "Done."+findingsBlock)); out.Decision != "block" {
		t.Fatalf("from the lane's worktree: %s", so)
	}
	if es := sessionOpen(t, root, "l1"); len(es) != 1 || es[0].Place != "" {
		t.Fatalf("no run names the lane, so the entry is unplaced: %+v", es)
	}
	state := filepath.Join(root, ".abcd", ".work.local", "run", run, "state.json")
	if err := os.MkdirAll(filepath.Dir(state), 0o700); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"lanes": []map[string]string{{"id": lane}}})
	if err := os.WriteFile(state, body, 0o600); err != nil {
		t.Fatal(err)
	}
	runStop(t, stopHookPayload(t, "l2", wt, false, "Done."+findingsBlock))
	es := sessionOpen(t, root, "l2")
	if len(es) != 1 || es[0].Place != wt || es[0].Run != run || es[0].Lane != lane {
		t.Fatalf("a run names the lane: %+v", es)
	}
}

// untestedBlock is a closing text whose block puts one untested entry.
func untestedBlock(what string) string {
	return "Done.\n```abcd-findings\nuntested: " + what + "\n```\n"
}

// TestAStopOutsideAChainStartsTheCountAgain: a chain that reached the cap,
// then a stop outside any chain with nothing new, then a chain another hold
// began (the away check's): the list holds that chain's first new entry.
func TestAStopOutsideAChainStartsTheCountAgain(t *testing.T) {
	root := findingsCheckout(t)
	for i, text := range []string{"one", "two", "three", "four", "five"} {
		runStop(t, stopHookPayload(t, "r1", root, i > 0, untestedBlock(text)))
	}
	setAwayAt(t, root, stopTestNow, false)
	owed := autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
	fakeOwed(t, &owed)
	if out, so, _ := runStop(t, stopHookPayload(t, "r1", root, false, "Done.")); out.Decision != "block" {
		t.Fatalf("away with work owed, the away check's block: %s", so)
	}
	out, so, _ := runStop(t, stopHookPayload(t, "r1", root, true, untestedBlock("six")))
	var six string
	for _, e := range sessionOpen(t, root, "r1") {
		if e.Text == "six" {
			six = e.Handle()
		}
	}
	if six == "" || out.Decision != "block" || !strings.Contains(out.Reason, six) {
		t.Fatalf("the first findings hold of a chain the away check began: %s", so)
	}
}

// TestAnAnswerNamingASettledHandleMakesNoEntry: the hold's own order, the
// entry cleared first and the closing text naming it after, answers the hold:
// the answer's words put nothing and the list does not hold the stop again.
func TestAnAnswerNamingASettledHandleMakesNoEntry(t *testing.T) {
	root := findingsCheckout(t)
	setAwayAt(t, root, stopTestNow, false)
	if out, so, _ := runStop(t, stopHookPayload(t, "z1", root, false, "The flaky test is pre-existing.")); out.Decision != "block" {
		t.Fatalf("away, a words entry: %s", so)
	}
	es := sessionOpen(t, root, "z1")
	if len(es) != 1 {
		t.Fatalf("the words put %d entries, want 1", len(es))
	}
	h := es[0].Handle()
	if _, err := owedStore(t, root).Settle(context.Background(), findings.SettleRequest{Handles: []string{h}, Act: findings.ActRefuted, Reason: "ran it twenty times", Checkout: root, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	out, so, _ := runStop(t, stopHookPayload(t, "z1", root, true, h+": refuted, the flaky test passed 20 runs."))
	if left := sessionOpen(t, root, "z1"); len(left) != 0 || strings.Contains(out.Reason, "abcd findings") {
		t.Fatalf("an answer naming a settled handle: %d open, %s", len(left), so)
	}
	// Outside a chain too, a line naming it is passed.
	runStop(t, stopHookPayload(t, "z1", root, false, h+": the flaky test is known to be fine now."))
	if left := sessionOpen(t, root, "z1"); len(left) != 0 {
		t.Fatalf("a line naming a settled handle, outside a chain: %+v", left)
	}
}

// TestAWordsEntryDoesNotHoldASessionThePersonIsTalkingTo: the away record
// holds, but the person typed a prompt in this session two minutes ago, so
// it reads as present: an entry the words alone made is put and counted, and
// holds nothing.
func TestAWordsEntryDoesNotHoldASessionThePersonIsTalkingTo(t *testing.T) {
	root := findingsCheckout(t)
	setAwayAt(t, root, stopTestNow.Add(-30*time.Minute), false)
	if err := autonomy.SaveSession(root, "v1", autonomy.SessionState{SchemaVersion: autonomy.SchemaVersion, PersonPromptAt: stopTestNow.Add(-2 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	out, so, _ := runStop(t, stopHookPayload(t, "v1", root, false, "The lint failure is pre-existing."))
	if es := sessionOpen(t, root, "v1"); len(es) != 1 || !es[0].Words {
		t.Fatalf("the words entry as stored: %+v", es)
	}
	if out.Decision == "block" || !strings.Contains(out.SystemMessage, "1 finding this session put") {
		t.Fatalf("a words entry, the person talking to the session: %s", so)
	}
}

// TestTheOwedReadIsMovedOutByTheFindingsBudgetAtMost: a findings part that
// overruns its budget moves the owed read's deadline out by that budget and
// the state read's at most, so the hook stays inside the host's timeout.
func TestTheOwedReadIsMovedOutByTheFindingsBudgetAtMost(t *testing.T) {
	root := findingsCheckout(t)
	for v, d := range map[*time.Duration]time.Duration{&stopReadBudget: time.Second, &stopFindingsBudget: 10 * time.Millisecond, &stopStateBudget: 500 * time.Millisecond} {
		prev := *v
		*v = d
		t.Cleanup(func() { *v = prev })
	}
	// The findings part overruns its 10ms budget by three seconds. Capped,
	// the deadline is at most 1.51s after the hook began; uncapped, it is at
	// least 4s. The bound sits between them, 1.5s above the capped worst case
	// for a slow start of the hook under load, and 1s below the uncapped.
	const overrun = 3 * time.Second
	limit := stopReadBudget + stopFindingsBudget + stopStateBudget + 1500*time.Millisecond
	prevJudge := stopFindingsJudge
	stopFindingsJudge = func(*cobra.Command, stopFindingsInput) autonomy.FindingsHold {
		time.Sleep(overrun)
		return autonomy.FindingsHold{}
	}
	t.Cleanup(func() { stopFindingsJudge = prevJudge })
	var deadline time.Time
	prevOwed := stopOwedReader
	stopOwedReader = func(ctx context.Context, _ autonomy.ReadOptions) (autonomy.Owed, error) {
		deadline, _ = ctx.Deadline()
		return autonomy.Owed{}, nil
	}
	t.Cleanup(func() { stopOwedReader = prevOwed })
	began := time.Now()
	runStop(t, stopHookPayload(t, "d1", root, false, "Done."))
	if deadline.IsZero() {
		t.Fatal("the owed read was not asked")
	}
	if got := deadline.Sub(began); got >= limit {
		t.Errorf("the owed read's deadline is %s after the hook began; want under %s, the read's 1s and at most 510ms more with room for a slow start", got, limit)
	}
}

// TestTheOwedReadIsMovedOutByTheStateBudgetAtMost: a state read that overruns
// its budget moves the owed read's deadline out by that budget and the
// findings part's at most, so the hook stays inside the host's timeout.
func TestTheOwedReadIsMovedOutByTheStateBudgetAtMost(t *testing.T) {
	root := findingsCheckout(t)
	for v, d := range map[*time.Duration]time.Duration{&stopReadBudget: time.Second, &stopFindingsBudget: 10 * time.Millisecond, &stopStateBudget: 500 * time.Millisecond} {
		prev := *v
		*v = d
		t.Cleanup(func() { *v = prev })
	}
	// The state read takes three seconds, past its 500ms budget and its own
	// deadline. Capped, the owed read's deadline is at most 1.51s after the
	// hook began; uncapped, it is at least 4s. The bound sits between them,
	// 1.5s above the capped worst case for a slow start of the hook under
	// load, and 1s below the uncapped.
	const slow = 3 * time.Second
	limit := stopReadBudget + stopFindingsBudget + stopStateBudget + 1500*time.Millisecond
	loaded := false
	prevLoader := stopStateLoader
	stopStateLoader = func(context.Context, string, string) (autonomy.SessionState, error) {
		loaded = true
		time.Sleep(slow)
		return autonomy.SessionState{}, nil
	}
	t.Cleanup(func() { stopStateLoader = prevLoader })
	prevJudge := stopFindingsJudge
	stopFindingsJudge = func(*cobra.Command, stopFindingsInput) autonomy.FindingsHold {
		return autonomy.FindingsHold{}
	}
	t.Cleanup(func() { stopFindingsJudge = prevJudge })
	var deadline time.Time
	prevOwed := stopOwedReader
	stopOwedReader = func(ctx context.Context, _ autonomy.ReadOptions) (autonomy.Owed, error) {
		deadline, _ = ctx.Deadline()
		return autonomy.Owed{}, nil
	}
	t.Cleanup(func() { stopOwedReader = prevOwed })
	began := time.Now()
	runStop(t, stopHookPayload(t, "d1", root, false, "Done."))
	if !loaded {
		t.Fatal("the session's state was not read")
	}
	if deadline.IsZero() {
		t.Fatal("the owed read was not asked")
	}
	if got := deadline.Sub(began); got >= limit {
		t.Errorf("the owed read's deadline is %s after the hook began; want under %s, the read's 1s and at most 510ms more with room for a slow start", got, limit)
	}
}
