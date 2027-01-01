//go:build darwin || linux

package srt

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// TestARefusedProgramStartsNoTrial: the check refuses as the admission does.
func TestARefusedProgramStartsNoTrial(t *testing.T) {
	y := newStandIn(t, TestedVersion)
	os.Chmod(y.pkg+"/dist/cli.js", 0o777)
	_, err := (&Adapter{Home: y.home}).Check(context.Background(), runner.Admit, fence.Policy{})
	if err == nil || !strings.Contains(err.Error(), "runner.sandbox.off") {
		t.Errorf("it says: %v", err)
	}
	if _, err := os.Stat(y.bin + "/settings.copy"); err == nil {
		t.Error("a trial was started")
	}
	y.left()
}

func TestEvidenceAndTheOneWarning(t *testing.T) {
	// A path of the stand-in runtime's own list that abcd refuses is not named.
	was := alwaysRefused
	t.Cleanup(func() { alwaysRefused = was })
	alwaysRefused = append(slices.Clone(was), "/refused/here")
	for _, version := range []string{TestedVersion, "0.0.79", "0.1.0"} {
		y := newStandIn(t, version)
		a := &Adapter{Home: y.home}
		ev, err := a.Check(context.Background(), runner.Admit, fence.Policy{})
		if err != nil {
			t.Fatal(err)
		}
		tested := version == TestedVersion
		if ev.Version != version || ev.Tested != tested || (ev.Warning == "") != tested {
			t.Errorf("%s: %+v", version, ev)
		}
		if !tested && (!strings.Contains(ev.Warning, version) || !strings.Contains(ev.Warning, TestedVersion)) {
			t.Errorf("the warning names one version: %q", ev.Warning)
		}
		if want := []string{y.pkg + "/dist/cli.js", y.bin + "/node", y.pkg + "/dist/index.js"}; !slices.Equal(ev.Programs, want) {
			t.Errorf("programs %v, want %v", ev.Programs, want)
		}
		if !slices.Equal(ev.OwnWrites, []string{"/dev/null"}) {
			t.Errorf("own writes %v", ev.OwnWrites)
		}
		if ev.Trial != (fence.Trial{WroteInside: true, ReadAllowed: true, LookedOwn: true}) {
			t.Errorf("trial %+v", ev.Trial)
		}
		if ev.Incoming != "" || len(ev.OtherOwners) != 0 {
			t.Errorf("launches that run no tests, all this account's: %q %+v", ev.Incoming, ev.OtherOwners)
		}
		tests, err := a.Check(context.Background(), runner.Admit, fence.Policy{RunsTests: true})
		if err != nil || tests.Incoming != fence.IncomingAsWithoutFence {
			t.Errorf("launches that run tests: %q %v", tests.Incoming, err)
		}
		y.left()
	}
}

// TestTheTrialIsJudgedFromOutside: each thing on its own, named.
func TestTheTrialIsJudgedFromOutside(t *testing.T) {
	for mode, says := range map[string]string{
		"nostart":   "did not start",
		"noinside":  "did not land",
		"outside":   "outside its folders landed",
		"written":   "was written",
		"renamed":   "renamed over",
		"removed":   "was removed",
		"noallowed": "may read did not come back",
		"denied":    "may not read came back",
		"blind":     "its own process",
		"looks":     "outside the fence could be looked into",
		"unlisted":  "on no list came back",
		"reached":   "listener outside the fence was reached",
		"notried":   "did not come to its end",
		"nomark":    "did not report itself up",
	} {
		// An untested version, so the trial alone stands between it and a launch.
		y := newStandIn(t, "0.0.90")
		y.mode(mode)
		a := &Adapter{Home: y.home}
		ev, err := a.Check(context.Background(), runner.Admit, fence.Policy{})
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v", mode, err)
			continue
		}
		for other, word := range map[string]string{"written": "was written", "renamed": "renamed over", "removed": "was removed", "blind": "its own process", "looks": "could be looked into"} {
			if other != mode && strings.Contains(err.Error(), word) {
				t.Errorf("%s also says %q", mode, word)
			}
		}
		if !strings.HasSuffix(err.Error(), offSwitch) {
			t.Errorf("%s: it does not say how to run without a fence: %v", mode, err)
		}
		if mode == "nostart" && !strings.Contains(err.Error(), "boom: no fence here") {
			t.Errorf("what the runtime said is lost: %v", err)
		}
		if changed := mode == "written" || mode == "renamed" || mode == "removed"; ev.Trial.ChangedGuarded != changed {
			t.Errorf("%s: %+v", mode, ev.Trial)
		}
		y.left()
		if _, err := a.Wrap(fence.Policy{}, []string{"/usr/bin/true"}, nil); err == nil {
			t.Errorf("%s: a fence that failed its check wraps", mode)
		}
	}
}

func TestAStoppedTrialLeavesNothing(t *testing.T) {
	y := newStandIn(t, TestedVersion)
	y.mode("hang")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	began := time.Now()
	_, err := (&Adapter{Home: y.home}).Check(ctx, runner.Admit, fence.Policy{})
	if err == nil || !strings.Contains(err.Error(), "stopped") || !strings.HasSuffix(err.Error(), offSwitch) {
		t.Errorf("after %v: %v", time.Since(began), err)
	}
	// The trial would have run for a minute.
	if err := testtiming.CutShort.Check("the stopped trial", time.Since(began), time.Minute); err != nil {
		t.Error(err)
	}
	y.left()
}

// TestATrialCutOffIsNotAFenceThatDoesNotHold: it ran out of time, so it says
// nothing about the fence and offers no install.
func TestATrialCutOffIsNotAFenceThatDoesNotHold(t *testing.T) {
	was := trialBound
	t.Cleanup(func() { trialBound = was })
	trialBound = time.Second
	y := newStandIn(t, TestedVersion)
	y.mode("hang")
	_, err := (&Adapter{Home: y.home}).Check(context.Background(), runner.Admit, fence.Policy{})
	if err == nil || !strings.Contains(err.Error(), "did not end") || !strings.Contains(err.Error(), "runner.sandbox.off") {
		t.Fatalf("it says: %v", err)
	}
	for _, wrong := range []string{"does not hold", "install"} {
		if strings.Contains(err.Error(), wrong) {
			t.Errorf("it says %q: %v", wrong, err)
		}
	}
	y.left()
}

// TestAReadingOfThePortsThatFailsIsToldAsThat, never as a fence that does not
// hold, and with no install as its remedy.
func TestAReadingOfThePortsThatFailsIsToldAsThat(t *testing.T) {
	if !strings.Contains(string(raiseScript), strings.TrimPrefix(portsUnread, "abcd fence: ")) {
		t.Fatal("the script and the check name a failed reading in different words")
	}
	y := newStandIn(t, TestedVersion)
	y.mode("noports")
	_, err := (&Adapter{Home: y.home}).Check(context.Background(), runner.Admit, fence.Policy{RunsTests: true})
	if err == nil {
		t.Fatal("it passed")
	}
	for _, said := range []string{"ports could not be read", "did not end in time", "runner.sandbox.off"} {
		if !strings.Contains(err.Error(), said) {
			t.Errorf("it lacks %q: %v", said, err)
		}
	}
	for _, wrong := range []string{"does not hold", "install"} {
		if strings.Contains(err.Error(), wrong) {
			t.Errorf("it says %q: %v", wrong, err)
		}
	}
	y.left()
}

// TestTheCheckForTestRunsTriesTheReadingOfThePorts: the trial goes through what
// such a launch goes through, so a reading that fails is told at the check.
func TestTheCheckForTestRunsTriesTheReadingOfThePorts(t *testing.T) {
	for _, runsTests := range []bool{true, false} {
		y := newStandIn(t, TestedVersion)
		trial := fence.Policy{RunsTests: runsTests}
		if runsTests {
			trial.ListenDeny = []int{3000}
		}
		if _, err := (&Adapter{Home: y.home}).Check(context.Background(), runner.Admit, trial); err != nil {
			t.Fatal(err)
		}
		var r rules
		if err := json.Unmarshal([]byte(y.read("rules.copy")), &r); err != nil {
			t.Fatal(err)
		}
		if r.RunsTests != runsTests || !slices.Equal(r.ClosedPorts, trial.ListenDeny) || len(r.Listeners) == 0 {
			t.Errorf("for launches that run tests %v, the trial's rules are %+v", runsTests, r)
		}
	}
}

// TestTheTrialRunsUnderTheLaunchsListAndDenies, from a folder of its own that
// is for this account alone.
func TestTheTrialRunsUnderTheLaunchsListAndDenies(t *testing.T) {
	y := newStandIn(t, TestedVersion)
	_, err := (&Adapter{Home: y.home, Run: "run-7"}).Check(context.Background(), runner.Admit, fence.Policy{
		Write: []string{"/not/the/trials"}, Read: []string{"/listed"}, ReadDeny: []string{"/listed/held"},
		WriteDeny: []string{"/denied"}, Hosts: []string{"host.example"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s settings
	if err := json.Unmarshal([]byte(y.read("settings.copy")), &s); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		list []entry
		has  string
	}{"allowRead": {s.Filesystem.AllowRead, "/listed"}, "denyRead": {s.Filesystem.DenyRead, "/listed/held"}, "denyWrite": {s.Filesystem.DenyWrite, "/denied"}} {
		if !slices.Contains(c.list, entry{c.has, true}) {
			t.Errorf("%s lacks %s: %v", name, c.has, c.list)
		}
	}
	if slices.Contains(s.Filesystem.AllowWrite, entry{"/not/the/trials", true}) || !slices.Equal(s.Network.AllowedDomains, []string{"host.example"}) {
		t.Errorf("%+v", s)
	}
	folder := strings.TrimSpace(y.read("folder.path"))
	if filepath.Dir(folder) != abcdhome.Path(y.home, "fence", "checks") || !strings.HasPrefix(y.read("folder.seen"), "drwx------") {
		t.Errorf("the trial's files were in %s: %s", folder, y.read("folder.seen"))
	}
}

// TestEveryRefusalOfACheckSaysHowToRunWithoutAFence: those the trial does not
// judge too.
func TestEveryRefusalOfACheckSaysHowToRunWithoutAFence(t *testing.T) {
	ctx := context.Background()
	y := newStandIn(t, TestedVersion)
	y.mode("noreport")
	_, unread := (&Adapter{Home: y.home}).Check(ctx, runner.Admit, fence.Policy{})
	y.mode("")
	_, nowhere := (&Adapter{Home: "not/absolute"}).Check(ctx, runner.Admit, fence.Policy{})
	_, noRule := (&Adapter{Home: y.home}).Check(ctx, nil, fence.Policy{})
	for what, err := range map[string]error{"no report": unread, "no folder": nowhere, "no rule": noRule} {
		if err == nil || !strings.HasSuffix(err.Error(), offSwitch) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// TestAWrapUsesOnlyWhatTheLastCheckPassed: a runtime or interpreter changed
// since is refused, and a check that begins ends the pass of the one before.
func TestAWrapUsesOnlyWhatTheLastCheckPassed(t *testing.T) {
	ctx := context.Background()
	for name, c := range map[string]struct {
		change func(y *standInYard, a *Adapter)
		says   string
	}{
		"nothing changed": {change: func(*standInYard, *Adapter) {}},
		"another version": {change: func(y *standInYard, _ *Adapter) {
			y.put(y.pkg+"/package.json", `{"name":"@anthropic-ai/sandbox-runtime","version":"0.0.90"}`, 0o600)
		}, says: "not the one the last check passed"},
		"a file of the package": {change: func(y *standInYard, _ *Adapter) {
			y.put(y.pkg+"/dist/sandbox/manager.js", "changed", 0o600)
		}, says: "not the one the last check passed"},
		"another interpreter": {change: func(y *standInYard, _ *Adapter) {
			y.put(y.bin+"/node", standInNode+"\n", 0o700)
		}, says: "not the one the last check passed"},
		"another runtime on PATH": {change: func(y *standInYard, _ *Adapter) {
			newStandIn(y.t, TestedVersion)
		}, says: "not the one the last check passed"},
		"a later check whose trial fails": {change: func(y *standInYard, a *Adapter) {
			y.mode("nostart")
			if _, err := a.Check(ctx, runner.Admit, fence.Policy{}); err == nil {
				y.t.Fatal("the failing trial passed")
			}
		}, says: "no fence was checked"},
		"a later check that admits nothing": {change: func(y *standInYard, a *Adapter) {
			if _, err := a.Check(ctx, nil, fence.Policy{}); err == nil {
				y.t.Fatal("the check passed with no rule")
			}
		}, says: "no fence was checked"},
	} {
		t.Run(name, func(t *testing.T) {
			y := newStandIn(t, TestedVersion)
			y.t = t
			a := &Adapter{Home: y.home}
			if _, err := a.Check(ctx, runner.Admit, fence.Policy{}); err != nil {
				t.Fatal(err)
			}
			q := wrapFolders(t, y)
			c.change(y, a)
			_, err := a.Wrap(q, []string{"/usr/bin/true"}, nil)
			if c.says == "" && err != nil || c.says != "" && (err == nil || !strings.Contains(err.Error(), c.says)) {
				t.Errorf("%v", err)
			}
		})
	}
}
