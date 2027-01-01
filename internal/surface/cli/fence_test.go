package cli

// fence_test.go is spc-2610161751056096 step 8 at the front doors: a run that
// asks for the fence is refused before anything is created, a run that switched
// it off says so once, and behind the standing refusals the check, its warning
// and the offer to install the runtime.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/term"
)

const fenceNotFencedLine = "not fenced: runner.sandbox.off is true in "

// passedFence stands in for a fence whose check passed, where no launch of the
// test reaches it.
type passedFence struct{ fence.Fence }

// fenceMachine routes role to the claude runner with the switch at off, ""
// leaving the switch unset.
func fenceMachine(role, off string) string {
	return `{"roles":{"` + role + `":{"runner":"claude"}},` + fenceRunners(off)[1:]
}

// fenceRunners is the claude runner with the switch at off and no role routed.
func fenceRunners(off string) string {
	sandbox := ""
	if off != "" {
		sandbox = `,"sandbox":{"off":` + off + `}`
	}
	return `{"runner":{"claude":{}` + sandbox + `}}`
}

// fenceSeams holds the front doors to a system and records what the check, the
// install offer and the install were asked.
type fenceSeams struct {
	checks, installs int
}

func seamFence(t *testing.T, goos string) *fenceSeams {
	t.Helper()
	s := &fenceSeams{}
	wasOS, wasNotYet, wasCheck, wasMissing, wasInstall := fenceGOOS, fenceNotYet, fenceCheck, fenceRuntimeMissing, fenceInstall
	wasGoOld := fenceGoOld
	t.Cleanup(func() {
		fenceGOOS, fenceNotYet, fenceCheck, fenceRuntimeMissing, fenceInstall = wasOS, wasNotYet, wasCheck, wasMissing, wasInstall
		fenceGoOld = wasGoOld
	})
	fenceGOOS = goos
	fenceGoOld = func(context.Context, string) bool { return false }
	fenceCheck = func(context.Context, *runner.Config, string, bool) (fence.Fence, fence.Evidence, error) {
		s.checks++
		return nil, fence.Evidence{}, errors.New("fence: the fence does not hold here: a write outside landed")
	}
	fenceRuntimeMissing = func(string) bool { return false }
	fenceInstall = func(context.Context, *cobra.Command, string) error {
		s.installs++
		return nil
	}
	return s
}

// standIns puts recorders for the programs a run could start first on PATH and
// returns what was started.
func standIns(t *testing.T) func() string {
	t.Helper()
	bin, log := t.TempDir(), filepath.Join(t.TempDir(), "started")
	for _, name := range []string{"claude", "opencode", "srt", "node", "npm"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\necho "+name+" >> '"+log+"'\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	closePATH(t, bin)
	return func() string {
		raw, _ := os.ReadFile(log)
		return strings.TrimSpace(string(raw))
	}
}

// fenceFront is one front door: its fixture, and a run of its command that
// returns what it exited with and printed.
type fenceFront struct {
	name, role string
	// set lays the fixture and returns the folder to hold unchanged and the
	// run.
	set func(t *testing.T, off string) (root string, run func() (int, string))
	// exits0 is a run that ends well where nothing is fenced; the others end as
	// their stand-in harness, which fails, has them end.
	exits0 bool
}

func runText(args ...string) func() (int, string) {
	return func() (int, string) {
		var out, errb strings.Builder
		code := Run(args, &out, &errb)
		return code, out.String() + errb.String()
	}
}

func fenceFronts() []fenceFront {
	build := func(args ...string) func(*testing.T, string) (string, func() (int, string)) {
		return func(t *testing.T, off string) (string, func() (int, string)) {
			repo := buildRepo(t)
			writeMachineConfig(t, fenceMachine("implementer", off))
			return repo.Root(), runText(args...)
		}
	}
	step := func(route bool) func(*testing.T, string) (string, func() (int, string)) {
		return func(t *testing.T, off string) (string, func() (int, string)) {
			repo := buildRepo(t)
			mustImplement(t, "build", "itd-10", "--json")
			writeMachineConfig(t, fenceMachine("implementer", off))
			if route {
				return repo.Root(), runText("implement", "step", "--route", "implementer=runner:claude")
			}
			return repo.Root(), runText("implement", "step")
		}
	}
	interviewFront := func(role string, repo func(*testing.T) string, file func(*testing.T) string, args ...string) func(*testing.T, string) (string, func() (int, string)) {
		return func(t *testing.T, off string) (string, func() (int, string)) {
			routeMachine(t, role)
			writeMachineConfig(t, fenceMachine(role, off))
			root := repo(t)
			answers := file(t)
			return root, func() (int, string) {
				stderr, err := interviewRun(t, false, term.Mono, append(args, "--answers", answers)...)
				if err != nil {
					return exitCodeOf(err), stderr + err.Error()
				}
				return 0, stderr
			}
		}
	}
	return []fenceFront{
		{name: "build", role: "implementer", set: build("build", "itd-10"), exits0: true},
		{name: "build next", role: "implementer", set: build("build", "next"), exits0: true},
		{name: "implement step", role: "implementer", set: step(false)},
		{name: "implement step --route", role: "implementer", set: step(true)},
		{name: "drain", role: "drain-judge", set: func(t *testing.T, off string) (string, func() (int, string)) {
			w := newDriveWorld(t)
			if err := os.MkdirAll(filepath.Join(w.repo, ".abcd", ".work.local"), 0o755); err != nil {
				t.Fatal(err)
			}
			captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
			w.machineConfig(t, fenceMachine("drain-judge", off))
			return w.repo, runText("drain")
		}},
		{name: "drain --drive", role: "implementer", exits0: true, set: func(t *testing.T, off string) (string, func() (int, string)) {
			w := newDriveWorld(t)
			w.passWalls(t)
			driveWalls.login = func(context.Context, runner.Profile) error {
				t.Error("the login was asked before the fence was judged")
				return nil
			}
			if off != "false" {
				driveWalls.login = nil
			}
			w.machineConfig(t, fenceRunners(off))
			run := runText("drain", "--drive", "--yes")
			return w.repo, func() (int, string) {
				code, text := run()
				if off != "false" && w.terminalCalls != 1 {
					t.Errorf("the drive's loop ran %d times, want once:\n%s", w.terminalCalls, text)
				}
				return code, text
			}
		}},
		{name: "intent interview", role: "planning-interviewer", set: interviewFront("planning-interviewer", func(t *testing.T) string {
			r := planningRepo(t)
			t.Chdir(r.Root())
			return r.Root()
		}, planningAnswersFile, "intent", "interview", "itd-5")},
		{name: "reflect interview", role: "reflection-composer", set: interviewFront("reflection-composer", func(t *testing.T) string {
			return retroRepo(t).Root()
		}, func(t *testing.T) string { return retroAnswersFile(t, "Q1", "Q2") }, "reflect", "interview", "v0.2.0", "--proceed")},
	}
}

// Until a launch is wrapped, a run that asks for the fence starts nothing and
// creates nothing, on either system, whatever a check would answer, and no
// install is offered.
func TestARunThatAsksForTheFenceIsRefusedBeforeAnythingIsCreated(t *testing.T) {
	for goos, reason := range map[string]string{
		"darwin": "does not yet start an agent inside the fence",
		"linux":  "abcd has no Linux fence yet",
	} {
		for _, front := range fenceFronts() {
			t.Run(goos+"/"+front.name, func(t *testing.T) {
				s := seamFence(t, goos)
				fenceRuntimeMissing = func(string) bool { return true }
				seamCaller(t, caller{terminal: true, look: hostLook{state: noHostSession}})
				root, run := front.set(t, "false")
				started := standIns(t)
				before := listTree(t, filepath.Join(root, ".abcd"))
				code, text := run()
				if code != 2 {
					t.Fatalf("exit %d, want 2:\n%s", code, text)
				}
				for _, want := range []string{reason, "set runner.sandbox.off to true in " + abcdhome.Display("config.json")} {
					if !strings.Contains(text, want) {
						t.Errorf("the refusal does not say %q:\n%s", want, text)
					}
				}
				if strings.Contains(text, "npm") || strings.Contains(text, "Start?") {
					t.Errorf("an install was offered, or a question put:\n%s", text)
				}
				if after := listTree(t, filepath.Join(root, ".abcd")); after != before {
					t.Errorf("the refusal wrote into the repository:\n--- before\n%s--- after\n%s", before, after)
				}
				if got := started(); got != "" || s.checks != 0 || s.installs != 0 {
					t.Errorf("started %q, %d checks, %d installs; want nothing", got, s.checks, s.installs)
				}
			})
		}
	}
}

// With the switch true each command says once that its launches are not fenced
// and where that was set; with it unset nothing is checked and nothing said.
// Either way the run goes ahead, on either system.
func TestARunWithTheFenceSwitchedOffSaysSoOnce(t *testing.T) {
	for _, goos := range []string{"darwin", "linux"} {
		for _, off := range []string{"true", ""} {
			for _, front := range fenceFronts() {
				t.Run(goos+"/"+off+"/"+front.name, func(t *testing.T) {
					s := seamFence(t, goos)
					t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return os.Getenv("HOME"), nil }))
					root, run := front.set(t, off)
					started := standIns(t)
					before := listTree(t, filepath.Join(root, ".abcd"))
					code, text := run()
					want := 0
					if off == "true" {
						want = 1
					}
					if got := strings.Count(text, fenceNotFencedLine+abcdhome.Display("config.json")); got != want {
						t.Errorf("said %d times, want %d:\n%s", got, want, text)
					}
					if strings.Contains(text, "does not yet start") || strings.Contains(text, "no Linux fence") || s.checks != 0 {
						t.Errorf("nothing is checked or refused:\n%s", text)
					}
					if front.exits0 && code != 0 {
						t.Errorf("exit %d, want 0:\n%s", code, text)
					}
					if started() == "" && listTree(t, filepath.Join(root, ".abcd")) == before && front.name != "drain --drive" {
						t.Errorf("exit %d: nothing was started or written, so the run did not go ahead:\n%s", code, text)
					}
				})
			}
		}
	}
}

// A run whose roles stay on the host checks nothing and says nothing, whatever
// the switch says.
func TestARunThatStaysOnTheHostChecksNoFence(t *testing.T) {
	s := seamFence(t, "darwin")
	buildRepo(t)
	writeMachineConfig(t, fenceMachine("planning-interviewer", "false"))
	text := mustImplement(t, "build", "itd-10")
	text += mustImplement(t, "implement", "step")
	if strings.Contains(text, "fence") || s.checks != 0 {
		t.Errorf("%d checks:\n%s", s.checks, text)
	}
}

// A run that only plans a draft hands no role to a runner, so a machine that
// asks for the fence is refused neither its build, its resume nor its step; a
// planned intent given the same flag is built, and still is refused.
func TestARunThatOnlyPlansADraftIsNotJudged(t *testing.T) {
	s := seamFence(t, "darwin")
	repo := buildRepo(t)
	repo.Write(".abcd/development/intents/drafts/itd-11-beta.md", autoPlanDraft)
	repo.Commit("draft")
	writeMachineConfig(t, `{"roles":{"implementer":{"runner":"claude"},"ruthless-reviewer":{"runner":"claude"}},`+
		`"runner":{"claude":{},"sandbox":{"off":false}}}`)
	started := standIns(t)
	for _, args := range [][]string{
		{"build", "itd-11", "--auto-plan"}, {"build", "itd-11"}, {"implement", "step"},
	} {
		code, out, errOut := implementCLI(t, args...)
		if code != 0 || strings.Contains(out+errOut, "sandbox") {
			t.Fatalf("abcd %s: exit %d, want a run nothing judged:\n%s%s", strings.Join(args, " "), code, out, errOut)
		}
	}
	if s.checks != 0 || started() != "" {
		t.Errorf("%d checks, started %q; want nothing", s.checks, started())
	}
	code, _, errOut := implementCLI(t, "build", "itd-10", "--auto-plan")
	if code != 2 || !strings.Contains(errOut, "does not yet start an agent inside the fence") {
		t.Errorf("a planned intent is built, so it is judged: exit %d\n%s", code, errOut)
	}
}

// caller stands the judge of who is typing in.
func seamCaller(t *testing.T, c caller) {
	t.Helper()
	was := readCaller
	t.Cleanup(func() { readCaller = was })
	readCaller = func() caller { return c }
}

// Behind the standing refusals: a failed check refuses, a warning is said once,
// and where the runtime is missing the person at a terminal with no host
// session is asked, and it is installed only on a typed yes.
func TestTheCheckAndTheInstallOfferBehindTheStandingRefusals(t *testing.T) {
	person := caller{terminal: true, look: hostLook{state: noHostSession}}
	const install = "npm install -g @anthropic-ai/sandbox-runtime@"
	ask := func(t *testing.T, who caller, answer string, o fenceAsk) (*fenceSeams, *runner.Config, *fenceRefusal, string) {
		t.Helper()
		s := seamFence(t, "darwin")
		fenceNotYet = func(string) string { return "" }
		seamCaller(t, who)
		routeMachine(t, "implementer")
		writeMachineConfig(t, fenceMachine("implementer", "false"))
		cfg, err := runner.Load(layered.Roots{Home: os.Getenv("HOME")})
		if err != nil {
			t.Fatal(err)
		}
		missing := true
		fenceRuntimeMissing = func(string) bool { return missing }
		fenceCheck = func(context.Context, *runner.Config, string, bool) (fence.Fence, fence.Evidence, error) {
			s.checks++
			if missing {
				return nil, fence.Evidence{}, errors.New("fence: srt is not on PATH")
			}
			return passedFence{}, fence.Evidence{Version: "0.0.99", Warning: "version 0.0.99 is not the tested one"}, nil
		}
		fenceInstall = func(context.Context, *cobra.Command, string) error {
			s.installs++
			missing = false
			return nil
		}
		cmd := &cobra.Command{}
		var errb strings.Builder
		cmd.SetIn(strings.NewReader(answer))
		cmd.SetOut(&errb)
		cmd.SetErr(&errb)
		cmd.SetContext(context.Background())
		got, ref := fenceRun(cmd, cfg, o)
		return s, got, ref, errb.String()
	}
	where := fenceAsk{prefix: "abcd build", repo: t.TempDir()}

	s, cfg, ref, said := ask(t, person, "yes\n", where)
	if ref != nil || s.installs != 1 || s.checks != 2 {
		t.Fatalf("a typed yes installs and checks again: %d installs, %d checks, %+v\n%s", s.installs, s.checks, ref, said)
	}
	closePATH(t, t.TempDir())
	var fl *runner.Failure
	if err := runner.CheckLogin(context.Background(), cfg.FenceProfile(runner.Profile{})); errors.As(err, &fl) && fl.Reason == runner.ReasonFenced {
		t.Errorf("the configuration does not carry the check's evidence: %v", err)
	}
	if strings.Count(said, "version 0.0.99 is not the tested one") != 1 || !strings.Contains(said, install) {
		t.Errorf("the question names the command, and the version is warned of once:\n%s", said)
	}

	for name, c := range map[string]struct {
		who    caller
		answer string
		ask    fenceAsk
		asked  bool
	}{
		"a typed no":                  {person, "n\n", where, true},
		"nothing typed":               {person, "", where, true},
		"a host session":              {caller{terminal: true, look: hostLook{state: hostSessionFound}}, "yes\n", where, false},
		"a look that did not finish":  {caller{terminal: true, look: hostLook{state: hostSessionUnknown}}, "yes\n", where, false},
		"no terminal":                 {caller{}, "yes\n", where, false},
		"a run that offers no answer": {person, "yes\n", fenceAsk{prefix: "abcd drain --drive", repo: where.repo, noOffer: true}, false},
	} {
		s, _, ref, said := ask(t, c.who, c.answer, c.ask)
		if ref == nil || s.installs != 0 {
			t.Errorf("%s: %d installs, refusal %+v; want none installed and a refusal", name, s.installs, ref)
			continue
		}
		if got := strings.Contains(said, "Install it now?"); got != c.asked {
			t.Errorf("%s: asked %v, want %v:\n%s", name, got, c.asked, said)
		}
		if text := ref.reason + " " + ref.remedy; !strings.Contains(text, install) || !strings.Contains(text, "srt is not on PATH") ||
			!strings.Contains(text, "runner.sandbox.off to true") {
			t.Errorf("%s: the refusal does not name what failed, the install and the switch:\n%s", name, text)
		}
	}

	// A check that fails with the runtime there offers nothing.
	s = seamFence(t, "darwin")
	fenceNotYet = func(string) string { return "" }
	seamCaller(t, person)
	buildRepo(t)
	writeMachineConfig(t, fenceMachine("implementer", "false"))
	started := standIns(t)
	code, out, errOut := implementCLI(t, "build", "itd-10")
	if code != 2 || s.checks != 1 || s.installs != 0 || strings.Contains(out+errOut, "Install it now?") ||
		!strings.Contains(out+errOut, "a write outside landed") || started() != "" {
		t.Errorf("exit %d, %d checks:\n%s%s", code, s.checks, out, errOut)
	}
}

// The check itself hands the runtime to the runner's own rule, and a machine
// without it is refused, naming the switch. A system with no read list is
// refused before the runtime is looked for.
func TestTheFenceCheckRefusesAMachineWithoutTheRuntime(t *testing.T) {
	home := t.TempDir()
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	cfg, err := runner.Load(layered.Roots{Home: home})
	if err != nil {
		t.Fatal(err)
	}
	closePATH(t, t.TempDir())
	_, _, err = fenceCheck(context.Background(), cfg, t.TempDir(), false)
	if runtime.GOOS != "darwin" {
		if err == nil || !strings.Contains(err.Error(), "no list of the folders a launch may read") {
			t.Errorf("err = %v, want the system refused", err)
		}
	} else if !errors.Is(err, runner.ErrNotOnPath) || !strings.Contains(err.Error(), "runner.sandbox.off") {
		t.Errorf("err = %v, want the runtime missing and the switch named", err)
	}
	if !fenceRuntimeMissing(t.TempDir()) {
		t.Error("the runtime is not on PATH, and the offer would not be made")
	}
}

// A drive answered in advance installs nothing, whoever typed it, and its
// refusal names the install. Behind the standing refusals.
func TestADriveWithYesInstallsNoRuntime(t *testing.T) {
	s := seamFence(t, "darwin")
	fenceNotYet = func(string) string { return "" }
	fenceRuntimeMissing = func(string) bool { return true }
	seamCaller(t, caller{terminal: true, look: hostLook{state: noHostSession}})
	w := newDriveWorld(t)
	w.passWalls(t)
	w.machineConfig(t, `{"runner":{"claude":{},"sandbox":{"off":false}}}`)
	code, text := runText("drain", "--drive", "--yes")()
	if code != 2 || s.installs != 0 || s.checks != 1 {
		t.Fatalf("exit %d, %d installs, %d checks; want exit 2, none installed, one check:\n%s", code, s.installs, s.checks, text)
	}
	if strings.Contains(text, "Install it now?") || !strings.Contains(text, "npm install -g @anthropic-ai/sandbox-runtime@") {
		t.Errorf("the refusal asks, or does not name the install:\n%s", text)
	}
}

// A drive's login that the launch point refused for the fence ends the start,
// before the question.
func TestADriveEndsBeforeItsQuestionOnALoginTheFenceRefused(t *testing.T) {
	was := driveWalls
	t.Cleanup(func() { driveWalls = was })
	driveWalls.login = runner.CheckLogin
	err := driveLoginBefore(context.Background(), runner.Profile{})
	if exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "fence") {
		t.Fatalf("err = %v, want the start refused", err)
	}
}

// A drive that started itself again is refused by the fence as the machine's
// setting, not the release's failure: nothing is tried again and the kept copy
// stays where it is.
func TestAResumedDriveTheFenceRefusesPutsNoOlderAbcdBack(t *testing.T) {
	seamFence(t, "darwin")
	w := goBackWorld(t)
	w.machineConfig(t, `{"runner":{"claude":{},"sandbox":{"off":false}}}`)
	code, text := runText(resumeArgs()...)()
	if code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, text)
	}
	w.restoredNothing(t, "new-bytes")
	if _, err := os.Lstat(filepath.Join(filepath.Dir(w.target), ".abcd.previous")); err != nil {
		t.Errorf("the kept copy was moved: %v", err)
	}
	if len(w.startWaits) != 0 || w.terminalCalls != 0 {
		t.Errorf("%d waits to try again, %d runs:\n%s", len(w.startWaits), w.terminalCalls, text)
	}
	for _, want := range []string{"set runner.sandbox.off to true", "no older abcd is put back"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, text)
		}
	}
}

// A drive that started itself again says for itself that its agents are not
// fenced.
func TestAResumedDriveSaysAnewThatItIsNotFenced(t *testing.T) {
	seamFence(t, "darwin")
	w := goBackWorld(t)
	w.passWalls(t)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return w.home, nil }))
	w.machineConfig(t, `{"runner":{"claude":{},"sandbox":{"off":true}}}`)
	code, text := runText(resumeArgs()...)()
	if code != 0 || w.terminalCalls != 1 {
		t.Fatalf("exit %d, %d runs:\n%s", code, w.terminalCalls, text)
	}
	if got := strings.Count(text, fenceNotFencedLine); got != 1 {
		t.Errorf("said %d times, want once:\n%s", got, text)
	}
}

// A step judges the fence on the configuration it drives on: a file that does
// not load is refused first, ahead of anything else the step would look at, and
// nothing is written.
func TestAStepWhoseRunnerFileDoesNotLoadWritesNothing(t *testing.T) {
	repo := buildRepo(t)
	mustImplement(t, "build", "itd-10", "--json")
	writeMachineConfig(t, `{"runner":{"claude":{},"sandbox":{"off":}}}`)
	before := listTree(t, filepath.Join(repo.Root(), ".abcd"))
	for _, args := range [][]string{{"implement", "step"}, {"implement", "step", "--ask-again", "none"}} {
		code, out, errOut := implementCLI(t, args...)
		if code != 2 || !strings.Contains(out+errOut, "correct the runner configuration") {
			t.Errorf("abcd %s: exit %d, want the file refused:\n%s%s", strings.Join(args, " "), code, out, errOut)
		}
	}
	if after := listTree(t, filepath.Join(repo.Root(), ".abcd")); after != before {
		t.Errorf("the refusal wrote into the repository:\n--- before\n%s--- after\n%s", before, after)
	}
}

// A restart says why the machine's file was not read, as a plain step does.
func TestARestartSaysWhyTheMachineFileWasNotRead(t *testing.T) {
	repo := buildRepo(t)
	mustImplement(t, "build", "itd-10", "--json")
	home := filepath.Join(repo.Root(), "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	_, notes := layered.RootsFor(repo.Root())
	if len(notes) == 0 {
		t.Fatal("a HOME inside the working tree has no note to say")
	}
	for _, args := range [][]string{{"implement", "step", "--restart", "none"}, {"implement", "step"}} {
		_, out, errOut := implementCLI(t, args...)
		if got := strings.Count(out+errOut, noteLine(notes[0])); got != 1 {
			t.Errorf("abcd %s: the note is said %d times, want once:\n%s%s", strings.Join(args, " "), got, out, errOut)
		}
	}
}

// The system's own answers: macOS and Linux have a standing refusal, each in
// its own words.
func TestTheStandingRefusalNamesTheSystem(t *testing.T) {
	if fenceNotYet("darwin") == fenceNotYet("linux") || fenceNotYet("linux") == "" || fenceNotYet("freebsd") == "" {
		t.Errorf("darwin %q, linux %q, freebsd %q", fenceNotYet("darwin"), fenceNotYet("linux"), fenceNotYet("freebsd"))
	}
}

// A run that reads the fence's word for agents the loop does not start says the
// notes of that read even where the configuration then does not load.
func TestTheFenceNoticeSaysItsNotesWhereTheConfigurationDoesNotLoad(t *testing.T) {
	repo := buildRepo(t)
	home := filepath.Join(repo.Root(), "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	file := filepath.Join(repo.Root(), ".abcd", "config.json")
	if err := os.WriteFile(file, []byte(`{"runner":{"sandbox":{"off":true}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, notes := layered.RootsFor(repo.Root())
	if len(notes) == 0 {
		t.Fatal("a HOME inside the working tree has no note to say")
	}
	// A run whose screens have said the notes says none of them again.
	for noted, want := range map[bool]int{false: 1, true: 0} {
		var said strings.Builder
		cmd := &cobra.Command{}
		cmd.SetErr(&said)
		if _, ok := fenceNotice(cmd, "abcd experiment", repo.Root(), noted); ok {
			t.Fatal("the configuration loaded, so this row shows nothing")
		}
		if got := strings.Count(said.String(), noteLine(notes[0])); got != want {
			t.Errorf("noted %v: the note is said %d times, want %d:\n%s", noted, got, want, &said)
		}
	}
}

// A drive that started itself again and finds the machine's file does not load
// ends there: a fault in a setting is not the release's failure, so no start is
// tried again and the kept copy stays where it is.
func TestAResumedDriveWhoseMachineFileDoesNotLoadPutsNoOlderAbcdBack(t *testing.T) {
	seamFence(t, "darwin")
	w := goBackWorld(t)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return w.home, nil }))
	w.machineConfig(t, `{"runner":{"claude":{},"sandbox":{"off":"yes"}}}`)
	code, text := runText(resumeArgs()...)()
	if code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, text)
	}
	w.restoredNothing(t, "new-bytes")
	if _, err := os.Lstat(filepath.Join(filepath.Dir(w.target), ".abcd.previous")); err != nil {
		t.Errorf("the kept copy was moved: %v", err)
	}
	if len(w.startWaits) != 0 || w.terminalCalls != 0 {
		t.Errorf("%d waits to try again, %d runs:\n%s", len(w.startWaits), w.terminalCalls, text)
	}
	for _, want := range []string{"runner.sandbox.off takes true or false", "no older abcd is put back"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, text)
		}
	}
}
