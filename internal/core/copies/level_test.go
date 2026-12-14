package copies

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// help21336 is the installed host's `claude plugin update --help` as the
// receipt of 4 Dec 2026 records it (host 2.1.336), cut to what is read.
const help21336 = `Usage: claude plugin update [options] <plugin>

Update a plugin to the latest version (restart required to apply)

Options:
  --accept-command <sha256>  Accept the marketplace-declared command
  -h, --help                 Display help for command
  --json                     Print one machine-readable result line on stdout
  -s, --scope <scope>        Installation scope: user, project, local, managed
                             (default: auto-detect)
  -y, --yes                  Accept the displayed marketplace-declared command
`

func TestParseHelpFindsTheScopedCommand(t *testing.T) {
	if h := ParseHelp(help21336); !h.Found || !h.Scoped {
		t.Fatalf("ParseHelp(2.1.336) = %+v, want found and scoped", h)
	}
	unscoped := strings.ReplaceAll(help21336, "  -s, --scope <scope>        Installation scope: user, project, local, managed\n", "")
	if h := ParseHelp(unscoped); !h.Found || h.Scoped {
		t.Fatalf("ParseHelp(no scope) = %+v, want found and not scoped", h)
	}
	if h := ParseHelp("error: unknown command 'plugin'"); h.Found || h.Scoped {
		t.Fatalf("ParseHelp(no command) = %+v", h)
	}
}

func TestLevelPlansTheHostCommandForEachScopeThatDiffers(t *testing.T) {
	f := newFixture(t)
	user, _ := f.split4Dec()
	src := f.sources()
	src.AnswerRoot = user
	inv := Read(src)

	steps := Level(inv, "v0.18.1", HostHelp{Found: true, Scoped: true})
	if len(steps) != 1 {
		t.Fatalf("steps = %+v, want one for the user scope", steps)
	}
	s := steps[0]
	want := []string{"claude", "plugin", "update", "abcd@abcd-marketplace", "--scope", "user"}
	if !slices.Equal(s.Argv, want) || s.From != "v0.17.1" || s.To != "v0.18.1" || s.Dir != "" {
		t.Fatalf("step = %+v, want %v from v0.17.1 to v0.18.1", s, want)
	}
	if slices.Contains(s.Argv, "-y") || slices.Contains(s.Argv, "--yes") || slices.Contains(s.Argv, "--accept-command") {
		t.Fatal("abcd passes the host no yes of its own")
	}

	// A newer release taken by abcd update moves both scopes.
	steps = Level(inv, "v0.19.0", HostHelp{Found: true, Scoped: true})
	if len(steps) != 2 {
		t.Fatalf("steps = %+v, want both scopes", steps)
	}
	var project Step
	for _, s := range steps {
		if s.Scope == "project" {
			project = s
		}
	}
	if project.Dir != f.project || !slices.Contains(project.Argv, "project") {
		t.Fatalf("project step = %+v, want it run in the project folder", project)
	}
}

func TestLevelWithNoScopedCommandSaysTheStepInWords(t *testing.T) {
	f := newFixture(t)
	f.split4Dec()
	inv := Read(f.sources())
	for _, help := range []HostHelp{{}, {Found: true}} {
		steps := Level(inv, "", help)
		if len(steps) != 1 || steps[0].Argv != nil || steps[0].Command() != "" || !strings.Contains(steps[0].Words, "user scope") {
			t.Fatalf("help %+v: steps = %+v, want one step in words and no command", help, steps)
		}
		u, _ := find(inv, KindPluginUser)
		if got := copyStep(u, help); strings.Contains(got, "claude plugin") || !strings.Contains(got, "user scope") {
			t.Fatalf("help %+v: list step = %q, want words", help, got)
		}
	}
	u, _ := find(inv, KindPluginUser)
	if got := copyStep(u, HostHelp{Found: true, Scoped: true}); got != "claude plugin marketplace update abcd-marketplace, then claude plugin update abcd@abcd-marketplace --scope user" {
		t.Fatalf("list step = %q", got)
	}
}

func TestVerifyReadsEachScopeAgain(t *testing.T) {
	f := newFixture(t)
	user, project := f.split4Dec()
	inv := Read(f.sources())
	steps := Level(inv, "", HostHelp{Found: true, Scoped: true})

	// The host has not moved the user copy yet.
	got := verify(steps, Read(f.sources()))
	if len(got) != 1 || got[0].Level || got[0].Version != "v0.17.1" {
		t.Fatalf("verify before = %+v", got)
	}
	// The host moved it: the record now names the 0.18.1 root at user scope.
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + project + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + project + `", "version": "0.18.1"}]}}`)
	after := Read(f.sources())
	got = verify(steps, after)
	if len(got) != 1 || !got[0].Level || got[0].Version != "v0.18.1" {
		t.Fatalf("verify after = %+v", got)
	}
	if after.Verdict != Agree {
		t.Fatalf("after: verdict %q, want agree", after.Verdict)
	}
	_ = user
}

func TestAProjectCopyIsAGapWhoseRemovalIsPrintedNotRun(t *testing.T) {
	f := newFixture(t)
	f.split4Dec()
	inv := Read(f.sources())
	gaps := Gaps(inv)
	if len(gaps) != 1 {
		t.Fatalf("gaps = %+v, want the project copy", gaps)
	}
	if gaps[0].Command != "claude plugin uninstall abcd@abcd-marketplace --scope project --keep-data" {
		t.Fatalf("gap command = %q", gaps[0].Command)
	}
	// Only a project copy is a gap.
	r := f.root("0.18.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `"}]}}`)
	if g := Gaps(Read(f.sources())); len(g) != 0 {
		t.Fatalf("gaps = %+v, want none with the user copy alone", g)
	}
	if _, err := os.Stat(filepath.Join(f.config, "plugins", "installed_plugins.json")); err != nil {
		t.Fatal(err)
	}
}

// TestApplyRunsEachCommandAndReadsTheRecordAgain: the leveling runs each
// planned host command once, in its folder, skips a step said in words, and
// reports each scope as a second read of the host's record shows it.
func TestApplyRunsEachCommandAndReadsTheRecordAgain(t *testing.T) {
	f := newFixture(t)
	_, project := f.split4Dec()
	src := f.sources()
	inv := Read(src)
	steps := Level(inv, "v0.19.0", HostHelp{Found: true, Scoped: true})
	steps = append(steps, Step{Scope: "managed", PluginID: "abcd@abcd-marketplace", To: "v0.19.0", Words: "in words"})
	var ran []string
	run := func(s Step) error {
		// The marketplace refresh that runs first is held to its order by
		// TestApplyRefreshesOnceThenUpdates.
		if strings.Contains(s.Command(), "marketplace update") {
			return nil
		}
		ran = append(ran, s.Scope+"@"+s.Dir)
		if s.Scope == "user" {
			// The host moves the user copy to the project's root.
			f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + project + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + project + `", "version": "0.18.1"}]}}`)
		}
		return nil
	}
	res := Apply(steps, run, func() Inventory { return Read(src) })
	if len(ran) != 2 || ran[0] != "user@" || ran[1] != "project@"+f.project {
		t.Fatalf("ran = %v, want the user step then the project step in its folder", ran)
	}
	if len(res.Ran) != 3 || res.Ran[2].Ran || res.Ran[2].Words == "" {
		t.Fatalf("results = %+v, want the step in words not run", res.Ran)
	}
	if res.After.Verdict != Agree || res.Leveled[0].Version != "v0.18.1" || res.Leveled[0].Level {
		t.Fatalf("after = %+v leveled %+v: the host took 0.18.1, not the target 0.19.0", res.After.Verdict, res.Leveled)
	}
}

// TestLevelLeavesACopyAtOrPastTheTarget: an update that took an older release
// on purpose plans no step for a plugin copy already newer, since the host's
// update moves a copy forward and never back.
func TestLevelLeavesACopyAtOrPastTheTarget(t *testing.T) {
	f := newFixture(t)
	f.split4Dec()
	inv := Read(f.sources())
	if steps := Level(inv, "v0.17.1", HostHelp{Found: true, Scoped: true}); len(steps) != 0 {
		t.Fatalf("steps = %+v, want none: the user copy is at v0.17.1 and the project copy past it", steps)
	}
}

// TestADeclaredProjectCopyIsNoGapAndStillLevelled is dcn-2612071544547822:
// a project copy whose project's committed settings enable it is declared,
// gets no removal, and abcd update still plans its host command. Settings
// that do not enable it, or none committed, leave it a gap.
func TestADeclaredProjectCopyIsNoGapAndStillLevelled(t *testing.T) {
	f := newFixture(t)
	user, project := f.root("0.18.2"), f.root("0.18.1")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + user + `"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + project + `"}]}}`)
	src := f.sources()
	var asked []string
	committed := `{"enabledPlugins": {"abcd@abcd-marketplace": true}}`
	src.Committed = func(p, rel string) []byte {
		asked = append(asked, rel)
		if p != f.project || rel != ".claude/settings.json" {
			return nil
		}
		return []byte(committed)
	}
	inv := Read(src)
	if p, _ := find(inv, KindPluginProject); !p.Declared {
		t.Fatalf("project copy = %+v, want declared", p)
	}
	if g := Gaps(inv); len(g) != 0 {
		t.Fatalf("gaps = %+v, want none for a declared copy", g)
	}
	steps := Level(inv, "", HostHelp{Found: true, Scoped: true})
	if len(steps) != 1 || steps[0].Command() != "claude plugin update abcd@abcd-marketplace --scope project" {
		t.Fatalf("steps = %+v, want the project copy levelled", steps)
	}
	if strings.Join(asked, ",") != ".claude/settings.json" {
		t.Fatalf("asked %q, want the project settings once", asked)
	}

	for _, body := range []string{`{"enabledPlugins": {"abcd@abcd-marketplace": false}}`, `{"enabledPlugins": {"abcd@other": true}}`, `not json`, ``} {
		committed = body
		if g := Gaps(Read(src)); len(g) != 1 {
			t.Errorf("committed %q: gaps = %+v, want the project copy", body, g)
		}
	}
	src.Committed = nil
	if g := Gaps(Read(src)); len(g) != 1 {
		t.Errorf("no committed source: gaps = %+v, want the project copy", g)
	}
}

// TestLevelRefreshesAbcdsMarketplaceFirst: a step from abcd's marketplace
// carries the host's marketplace update, so the host's plugin update reads
// a fresh copy of the catalogue (iss-2612131308578377); a step said in words
// carries none.
func TestLevelRefreshesAbcdsMarketplaceFirst(t *testing.T) {
	f := newFixture(t)
	f.split4Dec()
	inv := Read(f.sources())
	steps := Level(inv, "v0.19.0", HostHelp{Found: true, Scoped: true})
	if len(steps) == 0 {
		t.Fatal("no steps")
	}
	for _, s := range steps {
		if s.RefreshCommand() != "claude plugin marketplace update abcd-marketplace" {
			t.Errorf("step %s refresh = %q", s.Scope, s.RefreshCommand())
		}
	}
	for _, s := range Level(inv, "v0.19.0", HostHelp{}) {
		if len(s.Refresh) != 0 {
			t.Errorf("a step said in words carries a refresh: %+v", s)
		}
	}
}

// TestApplyRefreshesOnceThenUpdates: the refresh runs once, before the first
// plugin update, and when it fails no plugin update runs and each step says
// why in abcd's words.
func TestApplyRefreshesOnceThenUpdates(t *testing.T) {
	f := newFixture(t)
	f.split4Dec()
	src := f.sources()
	inv := Read(src)
	steps := Level(inv, "v0.19.0", HostHelp{Found: true, Scoped: true})
	if len(steps) != 2 {
		t.Fatalf("steps = %+v, want both scopes", steps)
	}
	var ran []string
	res := Apply(steps, func(s Step) error { ran = append(ran, s.Command()); return nil }, func() Inventory { return Read(src) })
	want := []string{"claude plugin marketplace update abcd-marketplace", steps[0].Command(), steps[1].Command()}
	if !slices.Equal(ran, want) {
		t.Fatalf("ran = %q, want %q", ran, want)
	}
	if !res.Ran[0].Ran || !res.Ran[1].Ran {
		t.Fatalf("results = %+v", res.Ran)
	}

	ran = nil
	res = Apply(steps, func(s Step) error {
		ran = append(ran, s.Command())
		if strings.Contains(s.Command(), "marketplace update") {
			return errors.New("network unreachable")
		}
		return nil
	}, func() Inventory { return Read(src) })
	if len(ran) != 1 {
		t.Fatalf("ran = %q, want the refresh alone", ran)
	}
	for _, r := range res.Ran {
		if r.Ran || !strings.Contains(r.Err, "could not refresh") || !strings.Contains(r.Err, "network unreachable") {
			t.Errorf("result = %+v, want not run, saying the refresh failed", r)
		}
	}
}
