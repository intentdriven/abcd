package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/dogfood"
	"github.com/intentdriven/abcd/internal/core/vintage"
)

// hook_session_title_test.go — the version the session title carries, through
// the real prompt hook: the title's read of the copies is the shipped one, and
// a plugin root is set as it is whenever the host runs a hook.

// realTitleFixture is newNameFixture with the title's version read as the hook
// really makes it.
func realTitleFixture(t *testing.T) *nameFixture {
	t.Helper()
	real := sessionTitleSuffix
	f := newNameFixture(t)
	sessionTitleSuffix = real
	// A test of what the title says, not of the check's limit: a loaded
	// machine must not decide it.
	budget := sessionRetitleBudget
	sessionRetitleBudget = time.Minute
	t.Cleanup(func() { sessionRetitleBudget = budget })
	return f
}

// setHookPluginRoot sets root as the plugin root the hook is handed.
func setHookPluginRoot(t *testing.T, root string) {
	t.Helper()
	t.Setenv("CLAUDE_PLUGIN_ROOT", root)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
}

// firstTitle starts session sid and returns the title its first prompt sets.
func firstTitle(t *testing.T, f *nameFixture, sid string) string {
	t.Helper()
	f.launch(1000)
	runSessionStart(startJSON(t, sid, f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	out, _ := runHook(t, promptJSON(t, sid, f.cwd, "paint a landscape", ""), "hook", "prompt-router")
	return decodeTitled(t, out).HookSpecificOutput.SessionTitle
}

// dogfoodRootSHA is the store key of the listed checkout.
func dogfoodRootSHA(t *testing.T, home, checkout string) string {
	t.Helper()
	plan := dogfood.Resolve(home, checkout)
	if plan.Checkout == nil {
		t.Fatalf("Resolve = %+v", plan)
	}
	return plan.Checkout.RootSHA
}

// plantDogfoodBuild puts a ready build of commit in the store and returns its
// binary.
func plantDogfoodBuild(t *testing.T, home, rootSHA, commit string) string {
	t.Helper()
	store := abcdhome.Path(home, "dogfood", rootSHA)
	dir := filepath.Join(store, commit)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{abcdhome.Path(home, "dogfood"), store} {
		if err := os.Chmod(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(dir, dogfood.BinaryName)
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin
}

// recordDogfoodTip records tip as the verified tip of the listed remote's main,
// checked just now.
func recordDogfoodTip(t *testing.T, home, rootSHA, tip string) {
	t.Helper()
	rec := fmt.Sprintf(`{"commit":%q,"url":%q,"branch":"main","tracking":%q,"checked":%q}`,
		tip, dogfoodForgeURL, tip, time.Now().UTC().Format(time.RFC3339Nano))
	p := filepath.Join(abcdhome.Path(home, "dogfood", rootSHA), dogfood.TipNameForTest(dogfoodForgeURL, "main"))
	if err := os.WriteFile(p, []byte(rec), 0o600); err != nil {
		t.Fatal(err)
	}
}

// runUnstamped makes the running binary bin, a build with no version and no
// revision of its own, as a dogfood build is.
func runUnstamped(t *testing.T, bin string) {
	t.Helper()
	t.Cleanup(ahoy.SetExecutableForTest(bin))
	t.Cleanup(ahoy.SetCurrentVintageForTest(func() vintage.Current { return vintage.Current{} }))
}

// TestTheTitleNamesTheRunningDogfoodBuildsOwnCommit: the title names the build
// that is running by its own place in the store, whether or not it is still the
// recorded tip and wherever the prompt is made from.
func TestTheTitleNamesTheRunningDogfoodBuildsOwnCommit(t *testing.T) {
	older := strings.Repeat("a1", 20)
	for _, tc := range []struct {
		name string
		lay  func(t *testing.T, f *nameFixture, home, root, tip string) (running, commit string)
	}{
		{"another build is recorded as the tip", func(t *testing.T, _ *nameFixture, home, root, tip string) (string, string) {
			plantDogfoodBuild(t, home, root, tip)
			recordDogfoodTip(t, home, root, tip)
			return plantDogfoodBuild(t, home, root, older), older
		}},
		{"the prompt is in a folder the list does not cover", func(t *testing.T, f *nameFixture, home, root, tip string) (string, string) {
			f.cwd = t.TempDir()
			bin := plantDogfoodBuild(t, home, root, tip)
			recordDogfoodTip(t, home, root, tip)
			return bin, tip
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := realTitleFixture(t)
			home, checkout, _ := dogfoodCLIFixture(t, listedWithRemote)
			f.home, f.cwd = home, checkout
			root := dogfoodRootSHA(t, home, checkout)
			tip := strings.TrimSpace(gitOut(t, checkout, "rev-parse", "origin/main"))
			bin, commit := tc.lay(t, f, home, root, tip)
			setHookPluginRoot(t, copiesFixture(t, checkout, "0.19.2", "0.19.2"))
			runUnstamped(t, bin)
			want := "Alice (dev " + commit[:12] + ")"
			// The repository is named where the prompt is made from one.
			if f.cwd == checkout {
				want = filepath.Base(checkout) + ": " + want
			}
			if got := firstTitle(t, f, "s1"); got != want {
				t.Fatalf("the first prompt set %q, want %q", got, want)
			}
		})
	}
}

// TestTheTitlesReadAsksNothingOfTheDogfoodList: with the checkout listed and a
// ready build recorded as its tip, another binary's title read holds no dogfood
// build, while the read of every copy still names it.
func TestTheTitlesReadAsksNothingOfTheDogfoodList(t *testing.T) {
	home, checkout, _ := dogfoodCLIFixture(t, listedWithRemote)
	root := dogfoodRootSHA(t, home, checkout)
	tip := strings.TrimSpace(gitOut(t, checkout, "rev-parse", "origin/main"))
	plantDogfoodBuild(t, home, root, tip)
	recordDogfoodTip(t, home, root, tip)
	setHookPluginRoot(t, copiesFixture(t, checkout, "0.19.2", "0.19.2"))

	holds := func(inv copies.Inventory) bool {
		return slices.ContainsFunc(inv.Copies, func(c copies.Copy) bool { return c.Kind == copies.KindDogfoodBuild })
	}
	if !holds(ahoy.Copies(checkout)) {
		t.Fatal("the read of every copy names no dogfood build, so this test asks nothing")
	}
	if inv := titleCopies(context.Background(), checkout); holds(inv) {
		t.Fatalf("the title's read holds the listed checkout's build: %+v", inv.Copies)
	}
}

// TestTheTitleSaysDevWhenTheDogfoodBuildAnswersTheHook is
// iss-2612230851160720: the person's dogfood build answers the hook, the host
// still hands it the installed plugin's root, and the title names the build
// and its commit, not the plugin's release.
func TestTheTitleSaysDevWhenTheDogfoodBuildAnswersTheHook(t *testing.T) {
	f := realTitleFixture(t)
	home, checkout, _ := dogfoodCLIFixture(t, listedWithRemote)
	f.home, f.cwd = home, checkout

	// A ready build of the checkout's reviewed tip, planted in the store.
	root := dogfoodRootSHA(t, home, checkout)
	tip := strings.TrimSpace(gitOut(t, checkout, "rev-parse", "origin/main"))
	bin := plantDogfoodBuild(t, home, root, tip)
	recordDogfoodTip(t, home, root, tip)

	setHookPluginRoot(t, copiesFixture(t, checkout, "0.19.2", "0.19.2"))
	// The dogfood build is the binary running: built with -buildvcs=false, it
	// carries no version and no revision of its own.
	t.Cleanup(ahoy.SetExecutableForTest(bin))
	t.Cleanup(ahoy.SetCurrentVintageForTest(func() vintage.Current { return vintage.Current{} }))

	if got, want := firstTitle(t, f, "s1"), filepath.Base(checkout)+": Alice (dev "+tip[:12]+")"; got != want {
		t.Fatalf("the first prompt set %q, want %q", got, want)
	}
}

// runRelease makes the running binary root's own, stamped version.
func runRelease(t *testing.T, root, version string) {
	t.Helper()
	bin := filepath.Join(root, "abcd")
	if err := os.WriteFile(bin, []byte("the root's binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	prev := core.Version
	core.Version = version
	t.Cleanup(func() { core.Version = prev })
	t.Cleanup(ahoy.SetExecutableForTest(bin))
}

// TestTheTitleNamesTheBinarysReleaseWhereTheManifestIsBehind is
// iss-2612230851171675: the plugin root's manifest is a release behind the
// binary it holds, another copy stands at that release, and the session is
// titled with the release it runs and not called outdated.
func TestTheTitleNamesTheBinarysReleaseWhereTheManifestIsBehind(t *testing.T) {
	f := realTitleFixture(t)
	root := copiesFixture(t, f.cwd, "0.19.0", "0.19.2")
	setHookPluginRoot(t, root)
	runRelease(t, root, "v0.19.2")
	if got := firstTitle(t, f, "s1"); got != "Alice (v0.19.2)" {
		t.Fatalf("the first prompt set %q, want Alice (v0.19.2)", got)
	}
}
