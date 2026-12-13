package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/core/vintage"
)

// iss-2612131157019899: abcd update offers a release only once the host plugin
// catalogue abcd publishes to names it. Until then it installs nothing, says
// the release is out but its catalogue is not, names what it waits on, and
// exits 0, as an up-to-date run does.

// shippedCatalogueHold is the shipping catalogue check, kept by TestMain before
// it stands in one that holds nothing, so the wiring stays asserted.
var shippedCatalogueHold func(string, bool) *update.Hold

func TestCatalogueHoldIsWiredToTheCore(t *testing.T) {
	if reflect.ValueOf(shippedCatalogueHold).Pointer() != reflect.ValueOf(update.CatalogueHold).Pointer() {
		t.Error("abcd update does not read the catalogue through update.CatalogueHold")
	}
}

// heldBehind is the hold iss-2612131157019899 met: v0.19.0 out, its catalogue
// still naming v0.18.3.
func heldBehind() *update.Hold {
	return &update.Hold{
		Shape:   update.HoldCatalogueBehind,
		Source:  "https://github.com/intentdriven/abcd/raw/HEAD/.claude-plugin/marketplace.json",
		Names:   "v0.18.3",
		Summary: "v0.19.0 is out, but its plugin catalogue is not yet",
		Detail:  "the abcd entry in .claude-plugin/marketplace.json on the default branch still names v0.18.3",
		Wait:    "once .claude-plugin/marketplace.json names v0.19.0",
	}
}

func heldUnreadable() *update.Hold {
	return &update.Hold{
		Shape:   update.HoldCatalogueUnreadable,
		Summary: "v0.19.0 is out, but its plugin catalogue could not be read",
		Detail:  "reading .claude-plugin/marketplace.json on the default branch: not found",
		Wait:    "once the catalogue can be read",
	}
}

func heldMismatch() *update.Hold {
	return &update.Hold{
		Shape:   update.HoldCatalogueMismatch,
		Summary: "v0.19.0 is out, but its plugin catalogue does not match it",
		Detail:  "the abcd entry names v0.19.0's archive with sha256 22, where the release's checksums.txt names 11",
		Wait:    "once .claude-plugin/marketplace.json names v0.19.0's checksum",
	}
}

// standCatalogue stands hold in for the catalogue check, recording each call.
func standCatalogue(t *testing.T, hold *update.Hold) *[]string {
	t.Helper()
	var calls []string
	orig := catalogueHold
	catalogueHold = func(tag string, named bool) *update.Hold {
		if named {
			tag += " named"
		}
		calls = append(calls, tag)
		return hold
	}
	t.Cleanup(func() { catalogueHold = orig })
	return &calls
}

// runUpdateArgs drives `abcd update args...` at a terminal over fake.
func runUpdateArgs(t *testing.T, fake *checkingUpdater, answer string, args ...string) (string, string, int) {
	t.Helper()
	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "abcd"), []byte("\x7fELFfake"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	t.Setenv("ABCD_BIN_TARGET", "")
	t.Setenv("PATH", binDir)
	prevTTY := isTTY
	isTTY = func(*os.File) bool { return true }
	t.Cleanup(func() { isTTY = prevTTY })
	orig := newUpdater
	newUpdater = func() updater { return fake }
	t.Cleanup(func() { newUpdater = orig })
	var stdout, stderr bytes.Buffer
	code := run(append([]string{"update"}, args...), strings.NewReader(answer), &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

// behindFake is an installed v0.18.3 that v0.19.0 would replace.
func behindFake() *checkingUpdater {
	return &checkingUpdater{latest: "v0.19.0", check: update.Report{
		TargetPath: "~/.local/bin/abcd",
		OldVersion: "v0.18.3",
		Ownership:  update.OwnedByManifest,
	}}
}

// TestUpdateOfferedWhenTheCatalogueNamesTheRelease: a catalogue naming the
// release holds nothing, and the update is offered as before.
func TestUpdateOfferedWhenTheCatalogueNamesTheRelease(t *testing.T) {
	calls := standCatalogue(t, nil)
	fake := behindFake()
	_, stderr, code := runUpdateArgs(t, fake, "n\n")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(stderr, "Update v0.18.3 to v0.19.0? [y/N]") {
		t.Errorf("the update was not offered:\n%s", stderr)
	}
	if strings.Join(*calls, ",") != "v0.19.0" {
		t.Errorf("catalogue checks = %v, want one for v0.19.0", *calls)
	}
}

// TestUpdateHeldWhileTheCatalogueLags: each hold installs nothing, asks
// nothing, exits 0, and says what it waits on and the way on.
func TestUpdateHeldWhileTheCatalogueLags(t *testing.T) {
	for name, tc := range map[string]struct {
		hold *update.Hold
		says []string
	}{
		"behind":     {heldBehind(), []string{"still names v0.18.3", "once .claude-plugin/marketplace.json names v0.19.0, run `abcd update`"}},
		"unreadable": {heldUnreadable(), []string{"could not be read", "once the catalogue can be read, run `abcd update`", "to go back meanwhile, name it"}},
		"mismatch":   {heldMismatch(), []string{"does not match it", "names v0.19.0's checksum, run `abcd update`"}},
	} {
		t.Run(name, func(t *testing.T) {
			standCatalogue(t, tc.hold)
			fake := behindFake()
			stdout, stderr, code := runUpdateArgs(t, fake, "y\n")
			if code != 0 {
				t.Fatalf("exit = %d, want 0; stdout %q stderr %q", code, stdout, stderr)
			}
			if fake.applied {
				t.Error("a held update was applied")
			}
			if strings.Contains(stderr, "[y/N]") {
				t.Errorf("a held update was offered:\n%s", stderr)
			}
			flat := strings.Join(strings.Fields(stdout), " ")
			for _, want := range append([]string{"Held: " + tc.hold.Summary, "nothing was installed;"}, tc.says...) {
				if !strings.Contains(flat, want) {
					t.Errorf("stdout does not say %q:\n%s", want, stdout)
				}
			}
		})
	}
}

// TestUpdateNamedReleaseFollowsTheSameRule: a release named on the command
// line is held the same way, and the core is told it was named.
func TestUpdateNamedReleaseFollowsTheSameRule(t *testing.T) {
	calls := standCatalogue(t, heldBehind())
	fake := behindFake()
	stdout, _, code := runUpdateArgs(t, fake, "", "v0.19.0", "--yes")
	if code != 0 || fake.applied {
		t.Fatalf("exit = %d, applied = %v; want a held 0 that installs nothing:\n%s", code, fake.applied, stdout)
	}
	if strings.Join(*calls, ",") != "v0.19.0 named" {
		t.Errorf("catalogue checks = %v, want one for the named v0.19.0", *calls)
	}
}

// TestUpdateHeldJSON: --json carries action held and the hold, exit 0.
func TestUpdateHeldJSON(t *testing.T) {
	standCatalogue(t, heldBehind())
	stdout, _, code := runUpdateArgs(t, behindFake(), "", "--json", "--yes")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, stdout)
	}
	var got struct {
		Action string       `json:"action"`
		Hold   *update.Hold `json:"hold"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v:\n%s", err, stdout)
	}
	if got.Action != string(update.ActionHeld) || got.Hold == nil || got.Hold.Names != "v0.18.3" {
		t.Errorf("--json = %+v, want action held naming v0.18.3", got)
	}
}

// TestUpdateCheckReportsTheHold: --check reports the same held state, in text
// and --json, and points nowhere a swap would happen.
func TestUpdateCheckReportsTheHold(t *testing.T) {
	var fetches int32
	origFetcher := newReleaseFetcher
	newReleaseFetcher = func() vintage.ReleaseFetcher { return tagFetcher{&fetches, "v0.19.0"} }
	origVersion := core.Version
	core.Version = "v0.18.3"
	origResolve := resolveUpdateTarget
	resolveUpdateTarget = func() ahoy.UpdateTarget {
		return ahoy.UpdateTarget{Path: "/x/abcd", ResolvedPath: "/x/abcd", Kind: ahoy.UpdateTargetFile}
	}
	t.Cleanup(func() {
		newReleaseFetcher = origFetcher
		core.Version = origVersion
		resolveUpdateTarget = origResolve
	})
	calls := standCatalogue(t, heldBehind())

	out := string(runCLI(t, "update", "--check"))
	flat := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"Held: v0.19.0 is out, but its plugin catalogue is not yet", "still names v0.18.3", "once .claude-plugin/marketplace.json names v0.19.0, run `abcd update`"} {
		if !strings.Contains(flat, want) {
			t.Errorf("--check does not say %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Update available") {
		t.Errorf("--check offered a held update:\n%s", out)
	}
	if strings.Contains(out, "nothing was installed") {
		t.Errorf("--check, which installs nothing by its nature, says nothing was installed:\n%s", out)
	}

	var got struct {
		Check struct {
			Verdict  string       `json:"verdict"`
			NextStep string       `json:"next_step"`
			Hold     *update.Hold `json:"hold"`
		} `json:"check"`
	}
	if err := json.Unmarshal(runCLI(t, "update", "--check", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	if got.Check.Hold == nil || got.Check.Hold.Shape != update.HoldCatalogueBehind || !strings.Contains(got.Check.Verdict, "held") {
		t.Errorf("--check --json = %+v, want the hold", got.Check)
	}
	if got.Check.NextStep != "" {
		t.Errorf("a held check named a next step that takes the update: %q", got.Check.NextStep)
	}
	if strings.Join(*calls, ",") != "v0.19.0,v0.19.0" {
		t.Errorf("catalogue checks = %v, want one per check", *calls)
	}
}

// TestUpdateCheckHoldNamesTheInstallsNextStep: the way on is the next step
// for this install's shape, as the check names it when nothing holds.
func TestUpdateCheckHoldNamesTheInstallsNextStep(t *testing.T) {
	var fetches int32
	origFetcher := newReleaseFetcher
	newReleaseFetcher = func() vintage.ReleaseFetcher { return tagFetcher{&fetches, "v0.19.0"} }
	origVersion := core.Version
	core.Version = "v0.18.3"
	origResolve := resolveUpdateTarget
	resolveUpdateTarget = func() ahoy.UpdateTarget {
		return ahoy.UpdateTarget{Path: "/x/abcd", Kind: ahoy.UpdateTargetPluginRoot}
	}
	t.Cleanup(func() {
		newReleaseFetcher = origFetcher
		core.Version = origVersion
		resolveUpdateTarget = origResolve
	})
	standCatalogue(t, heldBehind())
	flat := strings.Join(strings.Fields(string(runCLI(t, "update", "--check"))), " ")
	if !strings.Contains(flat, "names v0.19.0, take a plugin update in the host") {
		t.Errorf("a plugin-root install is not pointed at the host's plugin update:\n%s", flat)
	}
}

// TestUpdateNamedOlderReleaseReadsNoCatalogue: a release older than the one
// installed is a way back, which the host's plugin update never takes, so no
// catalogue is read for it and an unreadable one cannot block it.
func TestUpdateNamedOlderReleaseReadsNoCatalogue(t *testing.T) {
	calls := standCatalogue(t, heldUnreadable())
	fake := behindFake()
	stdout, _, code := runUpdateArgs(t, fake, "", "v0.18.0", "--yes")
	if code != 0 || !fake.applied {
		t.Fatalf("exit = %d, applied = %v; want the older release installed:\n%s", code, fake.applied, stdout)
	}
	if len(*calls) != 0 {
		t.Errorf("catalogue checks = %v, want none for a way back", *calls)
	}
}

// TestUpdateCurrentBinaryHoldsTheLevelling is the settled half of
// iss-2612131157019899: a binary already at the release (a drive's own
// update, install.sh or ahoy install put it there) with a plugin copy behind
// and a catalogue that does not name the release runs no host command, asks
// nothing, and draws the hold where the retry line was.
func TestUpdateCurrentBinaryHoldsTheLevelling(t *testing.T) {
	h := heldBehind()
	h.Summary = "v0.18.1 is out, but its plugin catalogue is not yet"
	h.Wait = "once .claude-plugin/marketplace.json names v0.18.1"
	h.Names = "v0.18.0"
	calls := standCatalogue(t, h)
	stdout, stderr, host := runUpdateWithCopies(t, true, "y\n")
	if host != "" {
		t.Fatalf("the host ran against a lagging catalogue: %q", host)
	}
	if strings.Contains(stderr, "Level the plugin") {
		t.Errorf("levelling was offered against a lagging catalogue:\n%s", stderr)
	}
	flat := strings.Join(strings.Fields(stdout), " ")
	for _, want := range []string{"Up to date: v0.18.1", "Held: v0.18.1 is out, but its plugin catalogue is not yet",
		"no plugin copy was levelled;", "names v0.18.1, run `abcd update`"} {
		if !strings.Contains(flat, want) {
			t.Errorf("stdout does not say %q:\n%s", want, stdout)
		}
	}
	for _, not := range []string{"the host's update left it there", "to try again"} {
		if strings.Contains(stdout, not) {
			t.Errorf("stdout still says %q:\n%s", not, stdout)
		}
	}
	if strings.Join(*calls, ",") != "v0.18.1" {
		t.Errorf("catalogue checks = %v, want one for v0.18.1", *calls)
	}

	// Copies already at the release run no host command, so no catalogue
	// is read.
	*calls = nil
	runUpdateWithCopiesAt(t, "0.18.1", true, true, "")
	if len(*calls) != 0 {
		t.Errorf("catalogue checks = %v with nothing to level, want none", *calls)
	}
}

// TestUpdateCurrentBinaryHoldsAStepInWords: where the host's help shows no
// scoped plugin update, a copy's step is said in words that send the person
// to the host's update; a lagging catalogue holds that step as it holds a
// command, rather than send them to an update that leaves the copy there.
func TestUpdateCurrentBinaryHoldsAStepInWords(t *testing.T) {
	t.Cleanup(ahoy.SetHostHelpForTest(noScopedHelp))
	h := heldBehind()
	h.Summary = "v0.18.1 is out, but its plugin catalogue is not yet"
	h.Wait = "once .claude-plugin/marketplace.json names v0.18.1"
	h.Names = "v0.18.0"
	calls := standCatalogue(t, h)
	stdout, _, host := runUpdateWithCopies(t, false, "")
	if host != "" {
		t.Fatalf("the host ran against a lagging catalogue: %q", host)
	}
	flat := strings.Join(strings.Fields(stdout), " ")
	for _, want := range []string{"Held: v0.18.1 is out, but its plugin catalogue is not yet",
		"waits for its plugin catalogue to name v0.18.1"} {
		if !strings.Contains(flat, want) {
			t.Errorf("stdout does not say %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(flat, hostManager) {
		t.Errorf("stdout sends the person to the host's update under a lagging catalogue:\n%s", stdout)
	}
	if strings.Join(*calls, ",") != "v0.18.1" {
		t.Errorf("catalogue checks = %v, want one for v0.18.1", *calls)
	}
}

// TestUpdateCheckCurrentBinaryHoldsTheLevelling: --check draws the same hold
// over the plugin copies, and --json offers no levelling plan.
func TestUpdateCheckCurrentBinaryHoldsTheLevelling(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	var fetches int32
	orig := newReleaseFetcher
	newReleaseFetcher = func() vintage.ReleaseFetcher { return tagFetcher{&fetches, "v0.18.1"} }
	prevVersion := core.Version
	core.Version = "v0.18.1"
	t.Cleanup(func() { newReleaseFetcher = orig; core.Version = prevVersion })
	h := heldBehind()
	h.Summary = "v0.18.1 is out, but its plugin catalogue is not yet"
	h.Wait = "once .claude-plugin/marketplace.json names v0.18.1"
	h.Names = "v0.18.0"
	standCatalogue(t, h)

	var check struct {
		Level []json.RawMessage `json:"level"`
		Check struct {
			Hold *update.Hold `json:"hold"`
		} `json:"check"`
	}
	if err := json.Unmarshal(runCLI(t, "update", "--check", "--json"), &check); err != nil {
		t.Fatal(err)
	}
	if len(check.Level) != 0 || check.Check.Hold == nil {
		t.Errorf("--check --json = level %d, hold %+v; want no plan and the hold", len(check.Level), check.Check.Hold)
	}
	flat := strings.Join(strings.Fields(string(runCLI(t, "update", "--check"))), " ")
	if !strings.Contains(flat, "Held: v0.18.1 is out") || strings.Contains(flat, "to take v0.18.1, run") {
		t.Errorf("--check does not hold the levelling:\n%s", flat)
	}
}

// TestUpdateCheckCurrentBinaryUnderAnAheadCatalogue: a current binary whose
// catalogue names a newer release than the latest (one withdrawn after the
// catalogue moved) draws under --check what abcd update draws, each copy
// staying where it is, and no hold whose wait would never end.
func TestUpdateCheckCurrentBinaryUnderAnAheadCatalogue(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	var fetches int32
	orig := newReleaseFetcher
	newReleaseFetcher = func() vintage.ReleaseFetcher { return tagFetcher{&fetches, "v0.18.1"} }
	prevVersion := core.Version
	core.Version = "v0.18.1"
	t.Cleanup(func() { newReleaseFetcher = orig; core.Version = prevVersion })
	h := heldBehind()
	h.Names = "v0.18.2"
	standCatalogue(t, h)

	var check struct {
		Level []copies.Step `json:"level"`
		Check struct {
			Hold *update.Hold `json:"hold"`
		} `json:"check"`
	}
	if err := json.Unmarshal(runCLI(t, "update", "--check", "--json"), &check); err != nil {
		t.Fatal(err)
	}
	if check.Check.Hold != nil || len(check.Level) == 0 {
		t.Fatalf("--check --json = level %+v, hold %+v; want the copies in words and no hold", check.Level, check.Check.Hold)
	}
	for _, s := range check.Level {
		if len(s.Argv) > 0 || !strings.HasPrefix(s.Words, cannotTake) {
			t.Errorf("--check --json step = %+v; want words that it stays, no argv", s)
		}
	}
	flat := strings.Join(strings.Fields(string(runCLI(t, "update", "--check"))), " ")
	if want := cannotTake + "to v0.18.1; the plugin stays at v0.17.1"; !strings.Contains(flat, want) {
		t.Errorf("--check does not say %q:\n%s", want, flat)
	}
	for _, not := range []string{"Held:", "waits for its plugin catalogue", "to take v0.18.1, run"} {
		if strings.Contains(flat, not) {
			t.Errorf("--check says %q under an ahead catalogue:\n%s", not, flat)
		}
	}
}

// runUpdateOverCopies drives `abcd update args...` over fake, with the plugin
// copies of the 4 Dec layout (user scope at userVersion, project scope at
// v0.18.1) and a fake host on PATH whose every run is logged.
func runUpdateOverCopies(t *testing.T, userVersion string, fake *checkingUpdater, args ...string) (stdout, hostArgs string) {
	t.Helper()
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, userVersion, "0.18.1")
	home := os.Getenv("HOME")
	binDir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "abcd"), []byte("\x7fELFfake"), 0o755); err != nil {
		t.Fatal(err)
	}
	host, log := fakeHost(t, repo, user)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	t.Setenv("ABCD_BIN_TARGET", "")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+host)
	prevTTY := isTTY
	isTTY = func(*os.File) bool { return false }
	t.Cleanup(func() { isTTY = prevTTY })
	runHostStep = hostStep
	t.Cleanup(func() { runHostStep = refuseHost })
	orig := newUpdater
	newUpdater = func() updater { return fake }
	t.Cleanup(func() { newUpdater = orig })
	var out, errw bytes.Buffer
	if code := run(append([]string{"update"}, args...), strings.NewReader(""), &out, &errw); code != 0 {
		t.Fatalf("exit = %d; stdout %q stderr %q", code, out.String(), errw.String())
	}
	b, _ := os.ReadFile(log)
	return out.String(), strings.TrimSpace(string(b))
}

// cannotTake is the words drawn for a plugin copy the host cannot take to an
// older named release.
const cannotTake = "the host's plugin update installs only the release the catalogue names, so it cannot take the plugin "

// noScopedHelp is the host's help where it shows no scoped plugin update:
// the host is not on PATH, is not admitted, fails, or is older. Each copy's
// step is then planned in words alone, with no host command.
var noScopedHelp = copies.HostHelp{}

// hostManager is the start of the words that send the person to update a
// copy with the host's plugin manager.
const hostManager = "with the host's plugin manager"

// TestUpdateWayBackPlansNoHostStep: on a way back the host's plugin update
// would install the release the catalogue names, newer than the binary, so
// no host step is planned: no catalogue is read, no refresh or plugin update
// runs, and each copy is drawn in words (dcn-2612131417099703), whether the
// host's help offered a command or the step was in words alone.
func TestUpdateWayBackPlansNoHostStep(t *testing.T) {
	for _, tc := range []struct {
		name, user, words string
		help              copies.HostHelp
	}{
		{"scoped help", "0.17.1", "to v0.18.0; the plugin stays at v0.17.1", copies.HostHelp{Found: true, Scoped: true}},
		{"no scoped help", "0.17.1", "to v0.18.0; the plugin stays at v0.17.1", noScopedHelp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(ahoy.SetHostHelpForTest(tc.help))
			calls := standCatalogue(t, nil)
			fake := &checkingUpdater{latest: "v0.18.1", check: update.Report{
				TargetPath: "~/.local/bin/abcd",
				OldVersion: "v0.18.1",
				Ownership:  update.OwnedByManifest,
			}}
			stdout, host := runUpdateOverCopies(t, tc.user, fake, "v0.18.0", "--yes")
			if !fake.applied {
				t.Fatalf("the way back was not installed:\n%s", stdout)
			}
			if host != "" {
				t.Fatalf("the host ran on a way back: %q", host)
			}
			flat := strings.Join(strings.Fields(stdout), " ")
			if want := cannotTake + tc.words; !strings.Contains(flat, want) {
				t.Errorf("stdout does not say %q:\n%s", want, stdout)
			}
			for _, not := range []string{"Held:", "to take v0.18.0, run", "to try again", hostManager} {
				if strings.Contains(flat, not) {
					t.Errorf("stdout says %q on a way back:\n%s", not, stdout)
				}
			}
			if len(*calls) != 0 {
				t.Errorf("catalogue checks = %v, want none on a way back", *calls)
			}
		})
	}
}

// aheadCatalogue stands in for a catalogue that names v0.18.1, ahead of a
// named v0.18.0, as the real check answers: nil for a named read, and a
// behind hold naming v0.18.1 for an unnamed one.
func aheadCatalogue(t *testing.T) {
	orig := catalogueHold
	catalogueHold = func(tag string, named bool) *update.Hold {
		if named {
			return nil
		}
		h := heldBehind()
		h.Names = "v0.18.1"
		return h
	}
	t.Cleanup(func() { catalogueHold = orig })
}

// TestUpdateNamedReleaseBelowTheCataloguePlansNoHostStep: a named release
// the catalogue is ahead of, whether the binary already stands at it or is
// swapped to it, plans no host step for the plugin copies either, and a step
// the host's help left in words alone is said the same way.
func TestUpdateNamedReleaseBelowTheCataloguePlansNoHostStep(t *testing.T) {
	current := func() *checkingUpdater {
		return &checkingUpdater{settled: true, check: update.Report{
			Action:     update.ActionCurrent,
			TargetPath: "~/.local/bin/abcd",
			OldVersion: "v0.18.0",
			NewVersion: "v0.18.0",
			Digest:     strings.Repeat("cd", 32),
			Ownership:  update.OwnedByManifest,
		}}
	}
	swapped := func() *checkingUpdater {
		return &checkingUpdater{check: update.Report{
			TargetPath: "~/.local/bin/abcd",
			OldVersion: "v0.17.0",
			Ownership:  update.OwnedByManifest,
		}}
	}
	scoped := copies.HostHelp{Found: true, Scoped: true}
	for _, tc := range []struct {
		name    string
		fake    *checkingUpdater
		applied bool
		help    copies.HostHelp
	}{
		{"current", current(), false, scoped},
		{"swapped", swapped(), true, scoped},
		{"current no scoped help", current(), false, noScopedHelp},
		{"swapped no scoped help", swapped(), true, noScopedHelp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(ahoy.SetHostHelpForTest(tc.help))
			aheadCatalogue(t)
			stdout, host := runUpdateOverCopies(t, "0.17.1", tc.fake, "v0.18.0", "--yes")
			if tc.fake.applied != tc.applied {
				t.Fatalf("applied = %v, want %v:\n%s", tc.fake.applied, tc.applied, stdout)
			}
			if host != "" {
				t.Fatalf("the host ran for a release the catalogue is ahead of: %q", host)
			}
			flat := strings.Join(strings.Fields(stdout), " ")
			if want := cannotTake + "to v0.18.0; the plugin stays at v0.17.1"; !strings.Contains(flat, want) {
				t.Errorf("stdout does not say %q:\n%s", want, stdout)
			}
			for _, not := range []string{"Held:", hostManager} {
				if strings.Contains(flat, not) {
					t.Errorf("stdout says %q under an ahead catalogue:\n%s", not, stdout)
				}
			}
		})
	}
}

// TestUpdateCheckDevBuildHoldsTheLevelling: a dev build's check offers no
// levelling plan the catalogue holds, since abcd update would hold it.
func TestUpdateCheckDevBuildHoldsTheLevelling(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	var fetches int32
	orig := newReleaseFetcher
	newReleaseFetcher = func() vintage.ReleaseFetcher { return tagFetcher{&fetches, "v0.18.1"} }
	prevVersion := core.Version
	core.Version = "dev"
	t.Cleanup(func() { newReleaseFetcher = orig; core.Version = prevVersion })
	h := heldBehind()
	h.Summary = "v0.18.1 is out, but its plugin catalogue is not yet"
	standCatalogue(t, h)
	var check struct {
		Level []json.RawMessage `json:"level"`
		Check struct {
			Hold *update.Hold `json:"hold"`
		} `json:"check"`
	}
	if err := json.Unmarshal(runCLI(t, "update", "--check", "--json"), &check); err != nil {
		t.Fatal(err)
	}
	if len(check.Level) != 0 || check.Check.Hold == nil {
		t.Errorf("dev build --check --json = level %d, hold %+v; want no plan and the hold", len(check.Level), check.Check.Hold)
	}
}
