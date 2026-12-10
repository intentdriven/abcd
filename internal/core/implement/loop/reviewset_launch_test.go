package loop

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// launchRoots writes a machine configuration under a home of its own and
// returns the roots that read it, with a repository that sets nothing.
func launchRoots(t *testing.T, machine string) layered.Roots {
	t.Helper()
	r := layered.Roots{Repo: t.TempDir(), Home: t.TempDir()}
	path := abcdhome.Path(r.Home, "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(machine), 0o600); err != nil {
		t.Fatal(err)
	}
	return r
}

// walledFor is r's runner configuration walled for a drive, holding the
// routes r's class map resolves, as the drive's start hands them over.
func walledFor(t *testing.T, r layered.Roots) *runner.Config {
	t.Helper()
	cfg, err := runner.Load(r)
	if err != nil {
		t.Fatal(err)
	}
	routes, err := ClassRoutes(r)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Walled(runner.Profile{}).WithClassRoutes(routes)
}

// TestTheBundledReviewSetLaunchesOnASubscriptionOnlyMachine
// (iss-2611080057001367): a drive walls every role onto the claude harness, and
// on a machine that enables it and configures no provider, every reviewer of
// the bundled review set can be launched, so the drive's start lets it through.
func TestTheBundledReviewSetLaunchesOnASubscriptionOnlyMachine(t *testing.T) {
	r := launchRoots(t, `{"runner":{"claude":{}}}`)
	if err := CheckReviewersLaunch(Options{Roots: &r, Runners: walledFor(t, r)}, r.Repo); err != nil {
		t.Fatalf("a subscription machine cannot launch the bundled review set: %v", err)
	}
}

// TestAReviewSetNoRouteCanLaunchIsRefusedAtTheStart: a reviewer model this
// machine's routes cannot launch is refused before anything is written,
// naming the role, the model and the configuration to set.
func TestAReviewSetNoRouteCanLaunchIsRefusedAtTheStart(t *testing.T) {
	for name, tc := range map[string]struct {
		machine       string
		want, without []string
	}{
		"denylisted": {`{"oracle":{"denylist":["anthropic/*"]},"runner":{"claude":{}}}`,
			[]string{"oracle.denylist", "models.classes"}, []string{"oracle.api.anthropic"}},
		"off its list": {`{"oracle":{"api":{"anthropic":{"base_url":"https://api.example.invalid/v1","models":["claude-haiku-4-5"]}}},"runner":{"claude":{}}}`,
			[]string{"oracle.api.anthropic"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			r := launchRoots(t, tc.machine)
			err := CheckReviewersLaunch(Options{Roots: &r, Runners: walledFor(t, r)}, r.Repo)
			ref := mustRefusal(t, err)
			if ref.Stage != StageReview {
				t.Fatalf("want the review stage's refusal: %+v", ref)
			}
			for _, w := range append(tc.want, RoleRuthless, BundledClasses[ClassResearch], "nothing was written") {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("the refusal %q does not name %q", err, w)
				}
			}
			// A walled drive runs every role on the harness, so a runner route
			// would change nothing there.
			for _, w := range append(tc.without, "roles."+RoleRuthless+".runner") {
				if strings.Contains(err.Error(), w) {
					t.Errorf("the refusal %q names %q, which does not apply", err, w)
				}
			}
		})
	}
}

// TestTheMachinesClassMapBoundsWhatADriveTakesByName: ClassRoutes is the class
// map this machine resolves, its own classes over the bundled ones, and a
// drive's walled launch takes those routes by name and no others: the
// machine's route for a class runs with no provider block, and the bundled
// route it replaced is no longer one it takes.
func TestTheMachinesClassMapBoundsWhatADriveTakesByName(t *testing.T) {
	const override = "anthropic/claude-opus-6"
	r := launchRoots(t, `{"models":{"classes":{"research":"`+override+`"}},"runner":{"claude":{}}}`)
	routes, err := ClassRoutes(r)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(routes, override) || slices.Contains(routes, BundledClasses[ClassResearch]) ||
		!slices.Contains(routes, BundledClasses[ClassDefault]) {
		t.Fatalf("class routes = %q, want the machine's research class over the bundled one, and the bundled rest", routes)
	}
	cfg := walledFor(t, r)
	if err := CheckReviewersLaunch(Options{Roots: &r, Runners: cfg}, r.Repo); err != nil {
		t.Fatalf("the machine's class map cannot launch: %v", err)
	}
	if err := cfg.CanLaunch(RoleRuthless, BundledClasses[ClassResearch], false); err == nil {
		t.Fatal("the bundled route the machine replaced is still taken by name")
	}
}

// TestARunStartedAfterTheClassMapChangedLaunchesItsReviewers: inside a drive,
// each run's start reads the class map again, and the routes it read join the
// walled configuration's, so a lane started after the machine's map changed
// launches its reviewer at the new route; a route no map read in the process
// names stays refused.
func TestARunStartedAfterTheClassMapChangedLaunchesItsReviewers(t *testing.T) {
	const changed = "anthropic/claude-opus-6"
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	machineConfig(t, `{"runner":{"claude":{}}}`)
	roots, _ := layered.RootsFor(repo.Root())
	cfg := walledFor(t, roots)
	if err := cfg.CanLaunch(RoleRuthless, changed, false); err == nil {
		t.Fatal("a route no map has named yet is taken by name")
	}
	machineConfig(t, `{"models":{"classes":{"research":"`+changed+`"}},"runner":{"claude":{}}}`)
	if _, err := Start(repo.Root(), "itd-10", Options{Runners: cfg, ClassMapRead: cfg.AddClassRoutes}); err != nil {
		t.Fatal(err)
	}
	if err := cfg.CanLaunch(RoleRuthless, changed, false); err != nil {
		t.Fatalf("the run's reviewer at the map's new route cannot launch: %v", err)
	}
	if err := cfg.CanLaunch(RoleRuthless, "anthropic/claude-gone-1", false); err == nil {
		t.Fatal("a route no map read in the process names is taken by name")
	}
}

// TestADriveRunWhoseReviewerCannotLaunchIsRefusedAtItsStart: a drive admits its
// review set at its start, and each run reads the class map again, so a map edited
// mid-drive to a reviewer model the drive's runners cannot launch is refused as that
// run starts, in the review stage's words, before it reserves or writes anything; a
// map edited to one they can launch starts the run.
func TestADriveRunWhoseReviewerCannotLaunchIsRefusedAtItsStart(t *testing.T) {
	const unlaunchable, launchable = "othervendor/model-1", "anthropic/claude-opus-6"
	noQuota := func(context.Context, string) (runner.Quota, bool, error) { return runner.Quota{}, false, nil }
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	machineConfig(t, `{"runner":{"claude":{}}}`)
	roots, _ := layered.RootsFor(repo.Root())
	cfg := walledFor(t, roots)
	if err := CheckReviewersLaunch(Options{Roots: &roots, Runners: cfg}, repo.Root()); err != nil {
		t.Fatalf("premise: the drive's start admits its review set: %v", err)
	}
	machineConfig(t, `{"models":{"classes":{"research":"`+unlaunchable+`"}},"runner":{"claude":{}}}`)
	o := Options{Runners: cfg, ClassMapRead: cfg.AddClassRoutes, Profile: "drive", Quota: noQuota}
	_, err := Start(repo.Root(), "itd-10", o)
	ref := mustRefusal(t, err)
	if ref.Stage != StageReview || !strings.Contains(err.Error(), unlaunchable) || !strings.Contains(err.Error(), RoleRuthless) {
		t.Fatalf("want the review stage's refusal naming the role and the model: %v", err)
	}
	listed, err := ListRuns(repo.Root(), "", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Runs) != 0 {
		t.Fatalf("a run refused at its start wrote a run: %+v", listed.Runs)
	}
	machineConfig(t, `{"models":{"classes":{"research":"`+launchable+`"}},"runner":{"claude":{}}}`)
	if _, err := Start(repo.Root(), "itd-10", o); err != nil {
		t.Fatalf("a run whose reviewers launch is refused: %v", err)
	}
}

// TestADriveRunOnAnotherReviewSetSaysSo: an edit of the class map or the effort under a
// running drive stops nothing (dcn-2612100004130262), so a run that starts on a review
// set other than the one the drive's question showed says how, old -> new, in its
// record and its result (dcn-2612100207502352), a weaker review included.
func TestADriveRunOnAnotherReviewSetSaysSo(t *testing.T) {
	const changed = "anthropic/claude-opus-6"
	noQuota := func(context.Context, string) (runner.Quota, bool, error) { return runner.Quota{}, false, nil }
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	machineConfig(t, `{"runner":{"claude":{}}}`)
	roots, _ := layered.RootsFor(repo.Root())
	cfg := walledFor(t, roots)
	o := Options{Runners: cfg, ClassMapRead: cfg.AddClassRoutes, Profile: "drive", Quota: noQuota, noReserve: true}
	if _, err := ReviewSetFor(o, repo.Root()); err != nil {
		t.Fatal(err)
	}
	machineConfig(t, `{"models":{"classes":{"research":"`+changed+`"},"effort":{"research":"low"}},"runner":{"claude":{}}}`)
	start, err := Start(repo.Root(), "itd-10", o)
	if err != nil {
		t.Fatal(err)
	}
	want := "class research " + BundledClasses[ClassResearch] + " at " + BundledEffort + " -> " + changed + " at low"
	said := strings.Join(start.Diagnostics, "\n")
	if !strings.Contains(said, "differs from the one the drive's question showed") || !strings.Contains(said, want) {
		t.Fatalf("the run does not say its review set changed (%q): %q", want, start.Diagnostics)
	}
	st, err := ReadState(repo.Root(), start.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(st.Record, func(e Entry) bool { return e.Stage == StageReview && strings.Contains(e.Note, want) }) {
		t.Fatalf("the run's record does not say its review set changed: %+v", st.Record)
	}
}

// TestAReexecutedDriveComparesWithTheSetItsQuestionShowed: a drive that re-executes
// itself after an update asks no question, and its new process holds new runners. The
// set the old process held is carried across (CarriedReviewSet, ReadCarriedReviewSet,
// HoldCarriedReviewSet), so an edit made before the move is said by the first run
// after it, rather than taken in as the set the question showed (iss-2612092119094959).
func TestAReexecutedDriveComparesWithTheSetItsQuestionShowed(t *testing.T) {
	const weaker = "anthropic/claude-haiku-5"
	noQuota := func(context.Context, string) (runner.Quota, bool, error) { return runner.Quota{}, false, nil }
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	machineConfig(t, `{"runner":{"claude":{}}}`)
	roots, _ := layered.RootsFor(repo.Root())
	before := Options{Runners: walledFor(t, roots), Profile: "drive"}
	if _, err := ReviewSetFor(before, repo.Root()); err != nil {
		t.Fatal(err)
	}
	carried := CarriedReviewSet(before)
	if carried == "" {
		t.Fatal("the drive holds no review set to carry across its move")
	}
	machineConfig(t, `{"models":{"classes":{"research":"`+weaker+`"},"effort":{"research":"low"}},"runner":{"claude":{}}}`)

	cfg := walledFor(t, roots)
	after := Options{Runners: cfg, ClassMapRead: cfg.AddClassRoutes, Profile: "drive", Quota: noQuota, noReserve: true}
	rs, err := ReadCarriedReviewSet(carried)
	if err != nil {
		t.Fatalf("a set a drive carried is refused: %v", err)
	}
	HoldCarriedReviewSet(after, rs)
	start, err := Start(repo.Root(), "itd-10", after)
	if err != nil {
		t.Fatal(err)
	}
	want := "class research " + BundledClasses[ClassResearch] + " at " + BundledEffort + " -> " + weaker + " at low"
	if said := strings.Join(start.Diagnostics, "\n"); !strings.Contains(said, "differs from the one the drive's question showed") || !strings.Contains(said, want) {
		t.Fatalf("the first run after the move does not say the set changed before it (%q): %q", want, start.Diagnostics)
	}
}

// TestACarriedReviewSetIsOneADriveWrote: what a drive carries it reads back, and
// anything else is refused whole: no set, another shape, a field it never writes, a
// value past the bound, trailing text, and a set no resolver writes.
func TestACarriedReviewSetIsOneADriveWrote(t *testing.T) {
	r := launchRoots(t, `{"runner":{"claude":{}}}`)
	o := Options{Roots: &r, Runners: walledFor(t, r), Profile: "drive"}
	rs, err := ReviewSetFor(o, r.Repo)
	if err != nil {
		t.Fatal(err)
	}
	carried := CarriedReviewSet(o)
	back, err := ReadCarriedReviewSet(carried)
	if err != nil || back.String() != rs.String() {
		t.Fatalf("the carried set does not read back: %v\n%s\n%s", err, back.String(), rs.String())
	}
	if CarriedReviewSet(Options{Roots: &r, Runners: walledFor(t, r)}) != "" {
		t.Fatal("a run that is no drive's carries a set")
	}
	stray := strings.Replace(carried, `"roles"`, `"stray":1,"roles"`, 1)
	weak := strings.Replace(carried, `"value":`, `"value":9`, 1)
	for name, value := range map[string]string{
		"empty": "", "not json": "review", "an array": "[]", "a field it never writes": stray,
		"trailing text": carried + " {}", "past the bound": carried + strings.Repeat(" ", maxCarriedReviewSet),
		"a ceiling no resolver writes": weak, "no roles": `{"roles":[],"judge":null,"max_reviewers":{"value":1}}`,
	} {
		if _, err := ReadCarriedReviewSet(value); err == nil {
			t.Errorf("%s: a value no drive wrote is read as a carried set", name)
		}
	}
}
