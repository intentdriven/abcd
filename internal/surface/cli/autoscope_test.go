package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/gittest"
)

// What the technical facilitator's auto covers (iss-2612111730242945,
// dcn-2612111730178396), at the front doors.

// originCheckout is a managed checkout whose origin is a local bare
// repository holding .abcd/config.json as body on main, pushed and fetched,
// with origin/HEAD naming main: the reading the merge gate takes
// (landing.ReadFetchedDefault) asks this origin, never the network.
func originCheckout(t *testing.T, body string) string {
	t.Helper()
	root := managedCheckout(t)
	writeSettings(t, root, body)
	mergingGit(t, root, "add", ".abcd/config.json")
	mergingGit(t, root, "commit", "-q", "-m", "settings")
	bare := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, bare)
	mergingGit(t, root, "remote", "add", "origin", bare)
	mergingGit(t, root, "push", "-q", "origin", "main")
	mergingGit(t, root, "fetch", "-q", "origin")
	mergingGit(t, root, "remote", "set-head", "origin", "main")
	return root
}

func writeSettings(t *testing.T, root, body string) {
	t.Helper()
	cfg := filepath.Join(root, ".abcd", "config.json")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// moveOriginRefToAuto commits facilitator.mode auto locally, points
// refs/remotes/origin/main at that commit by hand, as an agent could with
// git update-ref, and puts the branch back where origin holds it. It checks
// the fixture bites: the reading from this checkout's last fetch now says
// auto.
func moveOriginRefToAuto(t *testing.T, root, body string) {
	t.Helper()
	tip := strings.TrimSpace(gitOut(t, root, "rev-parse", "HEAD"))
	writeSettings(t, root, body)
	mergingGit(t, root, "commit", "-q", "-am", "auto, locally")
	mergingGit(t, root, "update-ref", "refs/remotes/origin/main", "HEAD")
	mergingGit(t, root, "reset", "-q", "--hard", tip)
	if f, err := landing.AutoForSessions(context.Background(), root); err != nil || f.Mode != landing.ModeAuto {
		t.Fatalf("the moved ref does not read as auto from the last fetch (%+v, %v), so the test proves nothing", f, err)
	}
}

const (
	autoSettings  = `{"facilitator": {"mode": "auto"}, "outbound": {"forge": false, "hook": true}}`
	humanSettings = `{"facilitator": {"mode": "human"}, "outbound": {"forge": false, "hook": true}}`
	movedSettings = `{"facilitator": {"mode": "auto"}, "outbound": {"forge": false, "hook": true}, "x": 1}`
)

// TestGuardSettingsLetsAnAgentCommitOnlyAStricterChange: under auto, as
// origin's default branch holds it, a change in which every change is
// stricter exits 0; one that loosens anything exits 3 naming it; a staged
// change is judged over the working tree's; off auto any change exits 3; no
// change exits 0.
func TestGuardSettingsLetsAnAgentCommitOnlyAStricterChange(t *testing.T) {
	const stricter = `{"facilitator": {"mode": "%s"}, "outbound": {"forge": true, "hook": true}}`
	const looser = `{"facilitator": {"mode": "%s"}, "outbound": {"forge": false, "hook": false}}`
	for _, c := range []struct {
		name, origin, staged, working string
		code                          int
		want                          string
	}{
		{"no change", autoSettings, "", autoSettings, 0, "no change"},
		{"stricter on auto", autoSettings, "", fmt.Sprintf(stricter, "auto"), 0, "an agent may commit it"},
		{"looser on auto", autoSettings, "", fmt.Sprintf(looser, "auto"), 3, "outbound.hook"},
		{"looser staged, stricter in the working tree", autoSettings, fmt.Sprintf(looser, "auto"), fmt.Sprintf(stricter, "auto"), 3, "(staged)"},
		{"stricter off auto", humanSettings, "", fmt.Sprintf(stricter, "human"), 3, "it is the person's"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := originCheckout(t, c.origin)
			if c.staged != "" {
				writeSettings(t, root, c.staged)
				mergingGit(t, root, "add", ".abcd/config.json")
			}
			writeSettings(t, root, c.working)
			so, se, err := runSplit(t, "", "guard", "settings")
			if got := exitCode(err); (c.code == 0 && err != nil) || (c.code != 0 && got != c.code) {
				t.Fatalf("exit %d (%v), want %d\n%s%s", got, err, c.code, so, se)
			}
			if !strings.Contains(so, c.want) {
				t.Errorf("the report does not say %q:\n%s", c.want, so)
			}
		})
	}
}

// TestGuardSettingsJudgesAgainstWhereTheBranchLeftTheDefault: a branch cut
// before origin's default branch changed its settings, its own copy left
// alone, has no change to judge: the base is the merge-base, not the tip.
func TestGuardSettingsJudgesAgainstWhereTheBranchLeftTheDefault(t *testing.T) {
	root := originCheckout(t, autoSettings)
	mergingGit(t, root, "branch", "feat")
	writeSettings(t, root, `{"facilitator": {"mode": "auto"}, "outbound": {"forge": true, "hook": true}}`)
	mergingGit(t, root, "commit", "-q", "-am", "forge on")
	mergingGit(t, root, "push", "-q", "origin", "main")
	mergingGit(t, root, "checkout", "-q", "feat")
	so, se, err := runSplit(t, "", "guard", "settings")
	if err != nil || !strings.Contains(so, "no change") {
		t.Errorf("an untouched branch behind the default reads a change: %v\n%s%s", err, so, se)
	}
}

// TestALocallyMovedOriginRefGrantsNothing (dcn-2612111730178396's fix
// round): facilitator.mode is read for a grant as the merge gate reads it,
// from origin's default branch just fetched, so a remote-tracking ref this
// checkout moved to a commit saying auto grants neither a settings change nor
// a triage verdict as the technical facilitator's.
func TestALocallyMovedOriginRefGrantsNothing(t *testing.T) {
	root := originCheckout(t, humanSettings)
	moveOriginRefToAuto(t, root, movedSettings)
	writeSettings(t, root, `{"facilitator": {"mode": "human"}, "outbound": {"forge": true, "hook": true}}`)
	so, se, err := runSplit(t, "", "guard", "settings")
	if exitCode(err) != 3 || !strings.Contains(so, "not on auto") {
		t.Errorf("guard settings: exit %d (%v), want 3 off auto\n%s%s", exitCode(err), err, so, se)
	}
	writeSettings(t, root, humanSettings)

	moveOriginRefToAuto(t, root, movedSettings)
	for _, by := range []string{"technical-facilitator", "technical facilitator", "Technical_Facilitator"} {
		var stdout, stderr bytes.Buffer
		code := run([]string{"embargo", "triage", surfaceGHSA, "vulnerability", "--by", by, "--dry-run"}, strings.NewReader(""), &stdout, &stderr)
		if code != 3 || !strings.Contains(stderr.String(), "not on auto") {
			t.Errorf("embargo triage --by %q: exit %d, want 3 off auto\n%s%s", by, code, stdout.String(), stderr.String())
		}
	}
}

// TestOriginOnAutoGrantsTheTriageName: with origin's default branch on
// auto, the technical facilitator's name passes the mode check, so the
// triage goes on to the store (here, none yet: exit 2 naming intake).
func TestOriginOnAutoGrantsTheTriageName(t *testing.T) {
	originCheckout(t, autoSettings)
	var stdout, stderr bytes.Buffer
	code := run([]string{"embargo", "triage", surfaceGHSA, "vulnerability", "--by", "technical-facilitator", "--dry-run"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 || strings.Contains(stderr.String(), "not on auto") || !strings.Contains(stderr.String(), "abcd embargo intake") {
		t.Errorf("exit %d, want 2 naming intake past the mode check\n%s%s", code, stdout.String(), stderr.String())
	}
}

// TestTheWaitingLineNamesALimitLoweredForTheRun: a count a run lowered is
// named as such on the waiting line, with the command that puts the person's
// value back.
func TestTheWaitingLineNamesALimitLoweredForTheRun(t *testing.T) {
	got := waitConditions(implement.WaitResult{Still: []string{implement.WaitOnPreflight}, Preflights: []int{4242},
		Slots: 1, SlotsSource: implement.SlotsRun})
	if want := "1 at once (lowered for this run; abcd implement load limit load.preflights --reset)"; !strings.Contains(got, want) {
		t.Errorf("the waiting line does not say %q:\n%s", want, got)
	}
	got = waitConditions(implement.WaitResult{Still: []string{implement.WaitOnWaiter}, Gate: implement.GateNarrow, Waiters: []int{4242},
		NarrowRuns: 2, NarrowSource: implement.SlotsRun})
	if want := "limit of 2 (lowered for this run; abcd implement load limit load.narrow_runs --reset)"; !strings.Contains(got, want) {
		t.Errorf("the narrow waiting line does not say %q:\n%s", want, got)
	}
}

// TestImplementLoadLimitRefusesPastThePersonsValue: the verb moves a limit
// the safer way, exits 2 past the person's value or on a choice, and never
// touches the person's config.json.
func TestImplementLoadLimitRefusesPastThePersonsValue(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ABCD_LOAD_PREFLIGHTS", "")
	t.Setenv("ABCD_LOAD_RACE_RUNS", "")
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	const person = `{"load": {"preflights": 3}}`
	if err := os.WriteFile(abcdhome.Path(home, "config.json"), []byte(person), 0o600); err != nil {
		t.Fatal(err)
	}
	if so, se, err := runSplit(t, "", "implement", "load", "limit", "load.preflights", "2"); err != nil || !strings.Contains(so, "the gate reads 2") {
		t.Fatalf("a safer move: %v\n%s%s", err, so, se)
	}
	for _, args := range [][]string{{"load.preflights", "4"}, {"facilitator.mode", "auto"}} {
		_, se, err := runSplit(t, "", append([]string{"implement", "load", "limit"}, args...)...)
		if exitCode(err) != 2 {
			t.Errorf("%v: exit %d (%v), want 2\n%s", args, exitCode(err), err, se)
		}
	}
	if so, _, err := runSplit(t, "", "implement", "load", "limit"); err != nil || !strings.Contains(so, "load.preflights: yours 3, run 2, the gate reads 2") {
		t.Errorf("the listing: %v\n%s", err, so)
	}
	if got, _ := os.ReadFile(abcdhome.Path(home, "config.json")); string(got) != person {
		t.Errorf("the person's config.json changed: %s", got)
	}
}

// TestImplementLoadLimitResetClearsARunStateThatDoesNotParse
// (iss-2612130557348586): the listing and a move refuse a run state that does
// not parse, exit 1, naming the reset that clears it; the reset replaces the
// whole file and says so, in the text and as replaced_unparsed in --json. A
// reset over a file that parses says neither. It goes through Run, which
// withholds the arguments typed, so the command the refusal names is read as
// the person reads it.
func TestImplementLoadLimitResetClearsARunStateThatDoesNotParse(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ABCD_LOAD_PREFLIGHTS", "")
	t.Setenv("ABCD_LOAD_RACE_RUNS", "")
	if err := os.MkdirAll(abcdhome.Path(home, "run"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, "config.json"), []byte(`{"load": {"preflights": 3}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	garble := func() {
		t.Helper()
		if err := os.WriteFile(abcdhome.Path(home, "run", "limits.json"), []byte(`{"limits": `), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	limit := func(args ...string) (string, string, int) {
		t.Helper()
		var so, se bytes.Buffer
		code := Run(append([]string{"implement", "load", "limit"}, args...), &so, &se)
		return so.String(), se.String(), code
	}
	const said = "did not parse, so the whole file was replaced: every run value in it is gone"

	garble()
	for _, c := range []struct {
		args []string
		hint string
	}{
		{nil, "`abcd implement load limit load.preflights --reset`"},
		{[]string{"load.preflights", "2"}, "`abcd implement load limit <key> --reset`"},
	} {
		if so, se, code := limit(c.args...); code != 1 || !strings.Contains(se, c.hint) {
			t.Errorf("%v: exit %d, want 1 naming %s\n%s%s", c.args, code, c.hint, so, se)
		}
	}
	if so, se, code := limit("load.preflights", "--reset"); code != 0 || !strings.Contains(so, said) || !strings.Contains(so, "the gate reads 3 (yours: 3)") {
		t.Errorf("the reset: exit %d, want it to say %q\n%s%s", code, said, so, se)
	}
	if so, se, code := limit("load.preflights", "--reset"); code != 0 || strings.Contains(so, "replaced") {
		t.Errorf("a reset over a file that parses: exit %d\n%s%s", code, so, se)
	}

	for _, want := range []bool{true, false} {
		if want {
			garble()
		}
		so, se, code := limit("load.preflights", "--reset", "--json")
		if code != 0 {
			t.Fatalf("the reset with --json: exit %d\n%s%s", code, so, se)
		}
		var doc map[string]any
		if err := json.Unmarshal([]byte(so), &doc); err != nil {
			t.Fatalf("%v\n%s", err, so)
		}
		if got, _ := doc["replaced_unparsed"].(bool); got != want || doc["reset"] != true {
			t.Errorf("replaced_unparsed = %v, reset = %v; want %v and true\n%s", doc["replaced_unparsed"], doc["reset"], want, so)
		}
	}
}

// TestGuardSettingsReadsHistoryAsStoredAndWhole (the 9a90f2f review round):
// a replace ref an agent wrote for the base's settings blob does not stand in
// for it, so a loosening still reads as one; a staged file past the cap is
// refused rather than judged by its first 256 KiB; and when the staged file
// and the working tree's differ, both are judged and the less strict is
// reported.
func TestGuardSettingsReadsHistoryAsStoredAndWhole(t *testing.T) {
	const looser = `{"facilitator": {"mode": "auto"}, "outbound": {"forge": false, "hook": false}}`
	const stricter = `{"facilitator": {"mode": "auto"}, "outbound": {"forge": true, "hook": true}}`
	t.Run("a replace ref", func(t *testing.T) {
		root := originCheckout(t, autoSettings)
		old := strings.TrimSpace(gitOut(t, root, "rev-parse", "HEAD:.abcd/config.json"))
		writeSettings(t, root, looser)
		blob := strings.TrimSpace(gitOut(t, root, "hash-object", "-w", ".abcd/config.json"))
		mergingGit(t, root, "replace", old, blob)
		so, se, err := runSplit(t, "", "guard", "settings")
		if exitCode(err) != 3 || !strings.Contains(so, "outbound.hook") {
			t.Errorf("a loosening behind a replace ref: exit %d (%v), want 3 naming outbound.hook\n%s%s", exitCode(err), err, so, se)
		}
	})
	t.Run("a staged file past the cap", func(t *testing.T) {
		root := originCheckout(t, autoSettings)
		writeSettings(t, root, stricter+strings.Repeat(" ", maxSettingsBytes)+`{"outbound": {"hook": false}}`)
		mergingGit(t, root, "add", ".abcd/config.json")
		writeSettings(t, root, stricter)
		so, se, err := runSplit(t, "", "guard", "settings")
		if exitCode(err) != 3 || !strings.Contains(se+fmt.Sprint(err), "exceeded") {
			t.Errorf("a staged file past the cap: exit %d (%v), want 3 saying the cap was exceeded\n%s%s", exitCode(err), err, so, se)
		}
	})
	t.Run("a stricter stage over a looser working tree", func(t *testing.T) {
		root := originCheckout(t, autoSettings)
		writeSettings(t, root, stricter)
		mergingGit(t, root, "add", ".abcd/config.json")
		writeSettings(t, root, looser)
		so, se, err := runSplit(t, "", "guard", "settings")
		if exitCode(err) != 3 || !strings.Contains(so, "(working tree)") || !strings.Contains(so, "outbound.hook") {
			t.Errorf("exit %d (%v), want 3 reporting the working tree's loosening\n%s%s", exitCode(err), err, so, se)
		}
	})
}

// TestGuardSettingsSaysWhyThereIsNoBase: an unborn HEAD and a branch with no
// history in common with origin's default branch each get their own reason.
func TestGuardSettingsSaysWhyThereIsNoBase(t *testing.T) {
	root := originCheckout(t, autoSettings)
	mergingGit(t, root, "checkout", "-q", "--orphan", "fresh")
	_, se, err := runSplit(t, "", "guard", "settings")
	if exitCode(err) != 3 || !strings.Contains(se+fmt.Sprint(err), "no commit yet") {
		t.Errorf("an unborn HEAD: exit %d (%v), want 3 saying HEAD names no commit yet\n%s", exitCode(err), err, se)
	}
	mergingGit(t, root, "commit", "-q", "-m", "unrelated")
	_, se, err = runSplit(t, "", "guard", "settings")
	if exitCode(err) != 3 || !strings.Contains(se+fmt.Sprint(err), "shares no commit") {
		t.Errorf("unrelated history: exit %d (%v), want 3 saying it shares no commit\n%s", exitCode(err), err, se)
	}
}

// TestGuardSettingsRefusesAShallowCheckout (the 4a4a186 review round): a
// .git/shallow naming a commit cuts history there and moves the merge-base,
// so a change in a shallow checkout is the person's.
func TestGuardSettingsRefusesAShallowCheckout(t *testing.T) {
	root := originCheckout(t, autoSettings)
	head := strings.TrimSpace(gitOut(t, root, "rev-parse", "HEAD"))
	if err := os.WriteFile(filepath.Join(root, ".git", "shallow"), []byte(head+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	so, se, err := runSplit(t, "", "guard", "settings")
	if exitCode(err) != 3 || !strings.Contains(se+fmt.Sprint(err), "shallow") {
		t.Errorf("a shallow checkout: exit %d (%v), want 3 saying it is shallow\n%s%s", exitCode(err), err, so, se)
	}
}

// TestGuardSettingsJudgesTheCopyTheBranchCommitted: a looser copy committed
// on the branch, the working file then put back to the base's, is still
// judged, as HEAD's copy, and its loosening reported.
func TestGuardSettingsJudgesTheCopyTheBranchCommitted(t *testing.T) {
	root := originCheckout(t, autoSettings)
	writeSettings(t, root, `{"facilitator": {"mode": "auto"}, "outbound": {"forge": false, "hook": false}}`)
	mergingGit(t, root, "commit", "-q", "-am", "hook off")
	writeSettings(t, root, autoSettings)
	so, se, err := runSplit(t, "", "guard", "settings")
	if exitCode(err) != 3 || !strings.Contains(so, "(HEAD)") || !strings.Contains(so, "outbound.hook") {
		t.Errorf("a committed loosening: exit %d (%v), want 3 reporting HEAD's outbound.hook\n%s%s", exitCode(err), err, so, se)
	}
}
