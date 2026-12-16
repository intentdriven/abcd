package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// hostRan is what a fake host logs when abcd levels the user copy: the
// host's marketplace refreshed first, then the plugin updated
// (iss-2612131308578377 names why the refresh comes first).
const hostRan = "plugin marketplace update abcd-marketplace\nplugin update abcd@abcd-marketplace --scope user"

// refuseHost is the host every test has unless it stands one in.
func refuseHost(copies.Step, io.Reader, io.Writer) error {
	return errors.New("a test runs no host unless it stands one in")
}

// TestLevelingRunsTheHostsScopedCommand is the leveling criterion of
// itd-2611251834407931 with a fake host: for the user copy one release
// behind, abcd runs `claude plugin update abcd@abcd-marketplace --scope user`
// once, passing no yes, and a second read of the host's record shows the
// scope level.
func TestLevelingRunsTheHostsScopedCommand(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	// No hook hands this run a root, so the copy answering is this binary,
	// a build from source left out of the comparison: the root the session
	// loaded stays at the old release until a new session, and would differ.
	noAmbientPluginRoot(t)
	home := os.Getenv("HOME")
	record := filepath.Join(home, ".claude", "plugins", "installed_plugins.json")
	project := filepath.Join(filepath.Dir(user), "0.18.1")
	leveled := filepath.Join(t.TempDir(), "leveled.json")
	body := `{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + project + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + repo + `", "installPath": "` + project + `", "version": "0.18.1"}]}}`
	if err := os.WriteFile(leveled, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + log + "'\ncase \"$*\" in *--help*) exit 0 ;; esac\n/bin/cp '" + leveled + "' '" + record + "'\necho 'updated (restart required to apply)'\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	runHostStep = hostStep
	t.Cleanup(func() { runHostStep = refuseHost })
	cwd, _ := os.Getwd()
	_, steps := planLevel(cwd, "v0.18.1")
	if len(steps) != 1 || steps[0].Command() != "claude plugin update abcd@abcd-marketplace --scope user" {
		t.Fatalf("steps = %+v", steps)
	}
	var stderr bytes.Buffer
	got := applyLevel(cwd, steps, strings.NewReader(""), &stderr, false)
	args, _ := os.ReadFile(log)
	if strings.TrimSpace(string(args)) != hostRan {
		t.Fatalf("the host was run as %q, want the marketplace refreshed, then the plugin updated", args)
	}
	if strings.Contains(string(args), "-y") || strings.Contains(string(args), "accept-command") {
		t.Fatal("abcd passed the host a yes of its own")
	}
	if !strings.Contains(stderr.String(), "restart required") {
		t.Fatalf("the host's words did not reach stderr: %q", stderr.String())
	}
	if len(got.Leveled) != 1 || !got.Leveled[0].Level || got.After.Verdict != "agree" {
		t.Fatalf("after leveling: %+v verdict %q", got.Leveled, got.After.Verdict)
	}
}

// fakeHost stands a host on PATH that logs its arguments and, on an update,
// writes the record a levelled host leaves. It returns the log's path.
func fakeHost(t *testing.T, repo, user string) (bin, log string) {
	t.Helper()
	home := os.Getenv("HOME")
	record := filepath.Join(home, ".claude", "plugins", "installed_plugins.json")
	project := filepath.Join(filepath.Dir(user), "0.18.1")
	leveled := filepath.Join(t.TempDir(), "leveled.json")
	body := `{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + project + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + repo + `", "installPath": "` + project + `", "version": "0.18.1"}]}}`
	if err := os.WriteFile(leveled, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	bin = t.TempDir()
	log = filepath.Join(t.TempDir(), "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + log + "'\ncase \"$*\" in *--help*) exit 0 ;; esac\n/bin/cp '" + leveled + "' '" + record + "'\necho 'updated (restart required to apply)'\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, log
}

// runUpdateWithCopies drives a bare `abcd update` against a fake release that
// finds the binary current, with the 4 Dec layout of plugin copies (user scope
// one release behind) and a fake host on PATH. terminal says whether stdin and
// stderr pass the terminal check.
func runUpdateWithCopies(t *testing.T, terminal bool, answer string, args ...string) (stdout, stderr, hostArgs string) {
	t.Helper()
	return runUpdateWithCopiesAt(t, "0.17.1", false, terminal, answer, args...)
}

// runUpdateWithCopiesAt is runUpdateWithCopies with the user copy at
// userVersion, and with userOnly the host's record naming that copy alone.
func runUpdateWithCopiesAt(t *testing.T, userVersion string, userOnly, terminal bool, answer string, args ...string) (stdout, stderr, hostArgs string) {
	t.Helper()
	log := updateWithCopies(t, userVersion, userOnly, terminal)
	var out, errw bytes.Buffer
	if code := run(append([]string{"update"}, args...), strings.NewReader(answer), &out, &errw); code != 0 {
		t.Fatalf("exit = %d; stdout %q stderr %q", code, out.String(), errw.String())
	}
	b, _ := os.ReadFile(log)
	return out.String(), errw.String(), strings.TrimSpace(string(b))
}

// updateWithCopies is runUpdateWithCopiesAt's machine; it returns the file the
// fake host logs its arguments to.
func updateWithCopies(t *testing.T, userVersion string, userOnly, terminal bool) string {
	t.Helper()
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, userVersion, "0.18.1")
	if userOnly {
		rec := `{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + user + `", "version": "` + userVersion + `"}]}}`
		if err := os.WriteFile(filepath.Join(os.Getenv("HOME"), ".claude", "plugins", "installed_plugins.json"), []byte(rec), 0o644); err != nil {
			t.Fatal(err)
		}
	}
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
	isTTY = func(*os.File) bool { return terminal }
	t.Cleanup(func() { isTTY = prevTTY })
	runHostStep = hostStep
	t.Cleanup(func() { runHostStep = refuseHost })
	fake := &checkingUpdater{latest: "v0.18.1", settled: true, check: update.Report{
		Action: update.ActionCurrent, TargetPath: "~/.local/bin/abcd",
		OldVersion: "v0.18.1", NewVersion: "v0.18.1", Digest: strings.Repeat("cd", 32),
		Ownership: update.OwnedByManifest,
	}}
	orig := newUpdater
	newUpdater = func() updater { return fake }
	t.Cleanup(func() { newUpdater = orig })
	return log
}

// TestUpdateLevelsThePluginCopiesOnAYes is the leveling criterion end to end:
// with the binary current and the user-scope plugin one release behind, a bare
// update at a terminal asks once, naming the scope and the release, runs the
// host's scoped command on the yes, reads the record again and draws the copy
// levelled, with the project-scope copy named as a gap.
func TestUpdateLevelsThePluginCopiesOnAYes(t *testing.T) {
	stdout, stderr, host := runUpdateWithCopies(t, true, "y\n")
	if !strings.Contains(stderr, "\n  Level the plugin (user) to v0.18.1? [y/N] ") {
		t.Errorf("no question named the scope and the release:\n%s", stderr)
	}
	if host != hostRan {
		t.Errorf("the host was run as %q", host)
	}
	for _, want := range []string{"✓ Up to date: v0.18.1", "✓ Plugin, user scope: v0.18.1",
		"from v0.17.1 · start a new session to load it", "! A second plugin copy"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

// TestUpdateWithoutAYesRunsNoHost: piped and without --yes, the host is not
// run; the copy is drawn behind with the command that levels it.
func TestUpdateWithoutAYesRunsNoHost(t *testing.T) {
	stdout, _, host := runUpdateWithCopies(t, false, "")
	if host != "" {
		t.Fatalf("the host ran with no yes: %q", host)
	}
	if flat := strings.Join(strings.Fields(stdout), " "); !strings.Contains(stdout, "↑ Plugin, user scope: v0.17.1") ||
		!strings.Contains(flat, "`claude plugin marketplace update abcd-marketplace`, then `claude plugin update abcd@abcd-marketplace --scope user`") {
		t.Errorf("the copy behind and its command are not drawn:\n%s", stdout)
	}
	stdout, _, _ = runUpdateWithCopies(t, false, "", "--json")
	var doc map[string]any
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("--json: %v\n%s", err, stdout)
	}
	if _, ok := doc["copies"]; !ok || doc["action"] != string(update.ActionCurrent) {
		t.Errorf("--json lacks copies or lost the report's action: %v", doc)
	}
}

// TestUpdateCopiesKeepToTheReceiptsWidth: every line of the copies block keeps
// to update's width, but for a command quoted whole.
func TestUpdateCopiesKeepToTheReceiptsWidth(t *testing.T) {
	step := copies.Step{Scope: "user", PluginID: "abcd@abcd-marketplace", From: "v0.17.1", To: "v0.18.1",
		Argv: []string{"claude", "plugin", "update", "abcd@abcd-marketplace", "--scope", "user"}}
	var out bytes.Buffer
	renderUpdateResult(&out, false, updateResult{
		Report: update.Report{Action: update.ActionCurrent, Tag: "v0.18.1"},
		Copies: &updateCopies{Target: "v0.18.1", Steps: []copies.Step{step}, Gaps: []copies.Gap{{
			Command: "claude plugin uninstall abcd@abcd-marketplace --scope project --keep-data", Dir: "~/p"}}},
	})
	for _, l := range strings.Split(out.String(), "\n") {
		if !strings.Contains(l, "`") && textwidth.Columns(l) > updateWidth {
			t.Errorf("line runs %d columns: %q", textwidth.Columns(l), l)
		}
	}
}

// TestVersionAndCheckNameTheCopies is step 3 of spc-2612041813091955:
// `abcd --version` names the copies and abcd update when they differ, and
// `abcd update --check` draws the plugin copy behind the latest release with
// the host's command, running none.
func TestVersionAndCheckNameTheCopies(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	out := string(runCLI(t, "--version"))
	if !strings.Contains(out, "\n    v0.17.1 · plugin, user scope · answering\n    v0.18.1 · plugin, project scope\n") {
		t.Errorf("--version does not list each copy:\n%s", out)
	}
	if !strings.Contains(out, "copies:    2, the copies differ; the newest installed is v0.18.1") ||
		!strings.Contains(out, "next:      abcd update, then start a new session") {
		t.Errorf("--version does not name the copies:\n%s", out)
	}
	var doc map[string]any
	if err := json.Unmarshal(runCLI(t, "--version", "--json"), &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["copies"]; !ok {
		t.Errorf("--version --json carries no copies: %v", doc)
	}

	var calls int32
	orig := newReleaseFetcher
	newReleaseFetcher = func() vintage.ReleaseFetcher { return tagFetcher{&calls, "v0.18.1"} }
	prevVersion := core.Version
	core.Version = "v0.18.1"
	t.Cleanup(func() { newReleaseFetcher = orig; core.Version = prevVersion })
	var check struct {
		Level []struct {
			Scope   string   `json:"scope"`
			Argv    []string `json:"argv"`
			Refresh []string `json:"refresh"`
		} `json:"level"`
	}
	if err := json.Unmarshal(runCLI(t, "update", "--check", "--json"), &check); err != nil {
		t.Fatal(err)
	}
	if len(check.Level) != 1 || check.Level[0].Scope != "user" ||
		strings.Join(check.Level[0].Argv, " ") != "claude plugin update abcd@abcd-marketplace --scope user" ||
		strings.Join(check.Level[0].Refresh, " ") != "claude plugin marketplace update abcd-marketplace" {
		t.Errorf("update --check --json does not carry the plan: %+v", check.Level)
	}
	out = string(runCLI(t, "update", "--check"))
	if !strings.Contains(out, "↑ Plugin, user scope: v0.17.1") ||
		!strings.Contains(out, "claude plugin update abcd@abcd-marketplace --scope user") {
		t.Errorf("update --check does not draw the plugin copy behind:\n%s", out)
	}
}

// TestUpdateSaysWhenEveryCopyAgrees: with the one plugin copy at the release
// the binary stands at, the receipt says every copy found agrees, and asks
// nothing.
func TestUpdateSaysWhenEveryCopyAgrees(t *testing.T) {
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	stdout, stderr, host := runUpdateWithCopiesAt(t, "0.18.1", true, true, "")
	if host != "" || strings.Contains(stderr, "[y/N]") {
		t.Fatalf("copies that agree were asked about or levelled: host %q stderr %q", host, stderr)
	}
	// The fake binary on the command path names no release, so the agreement
	// is among the copies read, and says so.
	if !strings.Contains(strings.Join(strings.Fields(stdout), " "), "every copy of abcd read agrees at v0.18.1; one could not be read") {
		t.Errorf("the receipt does not say the copies agree:\n%s", stdout)
	}
}

// TestTheQuestionNamesEachCommandFirst: the levelling question is put after
// each command it would run, named whole.
func TestTheQuestionNamesEachCommandFirst(t *testing.T) {
	_, stderr, _ := runUpdateWithCopies(t, true, "n\n")
	refreshAt := strings.Index(stderr, "claude plugin marketplace update abcd-marketplace")
	cmdAt := strings.Index(stderr, "claude plugin update abcd@abcd-marketplace --scope user")
	askAt := strings.Index(stderr, "[y/N]")
	if refreshAt < 0 || cmdAt < 0 || askAt < 0 || refreshAt > cmdAt || cmdAt > askAt {
		t.Fatalf("the command is not named before the question:\n%s", stderr)
	}
}

// TestAHostOthersCanWriteIsNotRun: the host is admitted by the rule the help
// probe keeps, so one that others can write is refused and never runs.
func TestAHostOthersCanWriteIsNotRun(t *testing.T) {
	bin := t.TempDir()
	ran := filepath.Join(t.TempDir(), "ran")
	host := filepath.Join(bin, "claude")
	if err := os.WriteFile(host, []byte("#!/bin/sh\ntouch '"+ran+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(host, 0o757); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	err := hostStep(copies.Step{Scope: "user", Argv: []string{"claude", "plugin", "update", "abcd@abcd-marketplace", "--scope", "user"}},
		strings.NewReader(""), io.Discard)
	if err == nil {
		t.Fatal("a host others can write was run")
	}
	if _, serr := os.Stat(ran); serr == nil {
		t.Fatal("the refused host ran")
	}
}

// TestYesSaysItAlsoLevelsThePluginCopies: the flag's help says what a yes on
// the command line covers.
func TestYesSaysItAlsoLevelsThePluginCopies(t *testing.T) {
	cmd, _, err := NewRootCommand().Find([]string{"update"})
	if err != nil {
		t.Fatal(err)
	}
	if u := cmd.Flags().Lookup("yes").Usage; !strings.Contains(u, "plugin copy") {
		t.Fatalf("--yes help = %q, want it to name levelling the plugin copies", u)
	}
}

// TestAnOrphanedRootIsSaidSo: a root the host marked orphaned says so under
// its line.
func TestAnOrphanedRootIsSaidSo(t *testing.T) {
	var out bytes.Buffer
	renderCopies(&out, &copiesView{Inventory: copies.Inventory{Verdict: copies.Agree, Version: "v0.18.1",
		Copies: []copies.Copy{{Kind: copies.KindPluginUser, What: "plugin, user scope", Version: "v0.18.1", Release: true, Orphaned: true}}}}, false)
	if !strings.Contains(out.String(), "the host marked its folder orphaned") {
		t.Fatalf("the orphan mark is not drawn:\n%s", out.String())
	}
}

// TestUnderYesEachCommandIsNamedAsItRuns: with --yes nothing is asked, so
// each host command is printed on stderr before it runs.
func TestUnderYesEachCommandIsNamedAsItRuns(t *testing.T) {
	_, stderr, host := runUpdateWithCopies(t, false, "", "--yes")
	if host != hostRan {
		t.Fatalf("the host was run as %q", host)
	}
	refreshAt := strings.Index(stderr, "Running claude plugin marketplace update abcd-marketplace\n")
	updateAt := strings.Index(stderr, "Running claude plugin update abcd@abcd-marketplace --scope user\n")
	if refreshAt < 0 || updateAt < 0 || refreshAt > updateAt {
		t.Fatalf("the command was not named before it ran:\n%s", stderr)
	}
}

// TestAHostUnderHomeIsAdmittedFromHome: run from the account's home, a host
// installed under it (~/.local/bin/claude) is admitted; home is never a guard.
func TestAHostUnderHomeIsAdmittedFromHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	t.Chdir(home)
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	ran := filepath.Join(t.TempDir(), "ran")
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\ntouch '"+ran+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin:/bin")
	err := hostStep(copies.Step{Scope: "user", Argv: []string{"claude", "plugin", "update", "abcd@abcd-marketplace", "--scope", "user"}},
		strings.NewReader(""), io.Discard)
	if err != nil {
		t.Fatalf("a host under home was refused from home: %v", err)
	}
	if _, serr := os.Stat(ran); serr != nil {
		t.Fatal("the host did not run")
	}
}

// TestUpdateFromHomeLevelsWithAHostUnderIt is the home rule end to end: run
// from the account's home, `abcd update --yes` reads the host's help through
// the shipped probe and levels with a host installed under home.
func TestUpdateFromHomeLevelsWithAHostUnderIt(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	t.Chdir(home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	t.Setenv("ABCD_BIN_TARGET", "")
	root := filepath.Join(home, ".claude", "plugins", "cache", "abcd-marketplace", "abcd", "0.17.1")
	if err := os.MkdirAll(filepath.Join(root, ".claude-plugin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".claude-plugin", "plugin.json"), []byte(`{"name":"abcd","version":"0.17.1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := `{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + root + `", "version": "0.17.1"}]}}`
	if err := os.WriteFile(filepath.Join(home, ".claude", "plugins", "installed_plugins.json"), []byte(rec), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "abcd"), []byte("\x7fELFfake"), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "args")
	help := "Usage: claude plugin update [options] <plugin>\n\nOptions:\n  -s, --scope <scope>  Installation scope: user, project, local, managed (default: auto-detect)\n"
	script := "#!/bin/sh\ncase \"$*\" in *--help*) printf '" + strings.ReplaceAll(help, "\n", "\\n") + "'; exit 0 ;; esac\nprintf '%s\\n' \"$*\" >> '" + log + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin:/bin")
	t.Cleanup(ahoy.UseShippedHostHelpForTest())
	runHostStep = hostStep
	t.Cleanup(func() { runHostStep = refuseHost })
	prevTTY := isTTY
	isTTY = func(*os.File) bool { return false }
	t.Cleanup(func() { isTTY = prevTTY })
	fake := &checkingUpdater{latest: "v0.18.1", settled: true, check: update.Report{
		Action: update.ActionCurrent, TargetPath: "~/.local/bin/abcd",
		OldVersion: "v0.18.1", NewVersion: "v0.18.1", Digest: strings.Repeat("cd", 32),
		Ownership: update.OwnedByManifest,
	}}
	orig := newUpdater
	newUpdater = func() updater { return fake }
	t.Cleanup(func() { newUpdater = orig })
	var out, errw bytes.Buffer
	if code := run([]string{"update", "--yes"}, strings.NewReader(""), &out, &errw); code != 0 {
		t.Fatalf("exit = %d; stdout %q stderr %q", code, out.String(), errw.String())
	}
	b, _ := os.ReadFile(log)
	if strings.TrimSpace(string(b)) != hostRan {
		t.Fatalf("the host under home was not run to level; it ran %q\nstdout %s\nstderr %s", b, out.String(), errw.String())
	}
}

// TestLevelQuestionFitsEveryScopeSet: the question keeps within update's
// width with its margin, scopes named once each, for the widest set too.
func TestLevelQuestionFitsEveryScopeSet(t *testing.T) {
	all := []string{"user", "project", "local", "managed"}
	for _, tag := range []string{"v0.18.1", "v123456.123456.123456-" + strings.Repeat("r", 32)} {
		for n := 1; n <= len(all); n++ {
			scopes := append(append([]string{}, all[:n]...), all[:n]...)
			q, _ := levelQuestion(scopes, tag)
			if w := textwidth.Columns(updateMargin + q); w > updateWidth {
				t.Errorf("%d scopes, tag %q: %q is %d columns", n, tag, q, w)
			}
		}
	}
	if q, _ := levelQuestion([]string{"user", "user"}, "v0.18.1"); q != "Level the plugin (user) to v0.18.1? [y/N] " {
		t.Errorf("a scope named twice: %q", q)
	}
}

// TestAHostRunsOutsideTheWorkingFolderWithNoAccountHome: with no account
// home to run in, the host runs at the root, as runner.Exec runs a program,
// never in abcd's working folder.
func TestAHostRunsOutsideTheWorkingFolderWithNoAccountHome(t *testing.T) {
	for _, home := range []string{"", "."} {
		t.Run("home "+home, func(t *testing.T) { hostRunsAtTheRoot(t, home) })
	}
}

// hostRunsAtTheRoot runs hostStep with the account home lookup giving home
// (an error when it is "") and asserts the host ran at the root.
func hostRunsAtTheRoot(t *testing.T, home string) {
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) {
		if home == "" {
			return "", errors.New("no account")
		}
		return home, nil
	}))
	cwd := t.TempDir()
	t.Chdir(cwd)
	bin := t.TempDir()
	where := filepath.Join(t.TempDir(), "pwd")
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\npwd -P > '"+where+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin:/bin")
	if err := hostStep(copies.Step{Scope: "user", Argv: []string{"claude", "plugin", "update", "abcd@abcd-marketplace", "--scope", "user"}},
		strings.NewReader(""), io.Discard); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(where)
	real, _ := filepath.EvalSymlinks(cwd)
	if pwd := strings.TrimSpace(string(got)); pwd != "/" || pwd == real {
		t.Fatalf("the host ran in %q, want / (abcd's working folder is %q)", pwd, real)
	}
}

// TestAFailedHostRunNamesTheHomeAsTilde: an error from running the host (a
// chdir into a folder under home that is gone) reaches the receipt and
// --json with the home spelled ~, never the absolute home.
func TestAFailedHostRunNamesTheHomeAsTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	t.Chdir(t.TempDir())
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin:/bin")
	runHostStep = hostStep
	t.Cleanup(func() { runHostStep = refuseHost })
	gone := filepath.Join(home, "gone")
	step := copies.Step{Scope: "project", Dir: gone, Argv: []string{"claude", "plugin", "update", "abcd@abcd-marketplace", "--scope", "project"}}
	cwd, _ := os.Getwd()
	got := applyLevel(cwd, []copies.Step{step}, strings.NewReader(""), io.Discard, false)
	if len(got.Ran) != 1 || got.Ran[0].Err == "" {
		t.Fatalf("the failed run was not recorded: %+v", got.Ran)
	}
	msg := got.Ran[0].Err
	real, _ := filepath.EvalSymlinks(home)
	if strings.Contains(msg, home) || (real != "" && strings.Contains(msg, real)) || !strings.Contains(msg, "~/gone") {
		t.Fatalf("the host's error names the home: %q", msg)
	}
}

// TestAFailedMarketplaceRefreshRunsNoPluginUpdate: when the host cannot
// refresh its copy of abcd's marketplace, abcd says so in its own words and
// does not run the plugin update, whose own line would otherwise call the
// stale release the latest (iss-2612131308578377).
func TestAFailedMarketplaceRefreshRunsNoPluginUpdate(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	noAmbientPluginRoot(t)
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + log + "'\ncase \"$*\" in *--help*) exit 0 ;; *marketplace*) echo 'network unreachable' >&2; exit 1 ;; esac\necho 'abcd is already at the latest version (0.17.1)'\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	runHostStep = hostStep
	t.Cleanup(func() { runHostStep = refuseHost })
	_ = user
	cwd, _ := os.Getwd()
	_, steps := planLevel(cwd, "v0.18.1")
	var stderr bytes.Buffer
	got := applyLevel(cwd, steps, strings.NewReader(""), &stderr, false)
	args, _ := os.ReadFile(log)
	if strings.Contains(string(args), "plugin update abcd@") {
		t.Fatalf("the plugin update ran after the refresh failed: %q", args)
	}
	if len(got.Ran) != 1 || got.Ran[0].Ran || !strings.Contains(got.Ran[0].Err, "marketplace") {
		t.Fatalf("ran = %+v, want the step not run, naming the marketplace refresh", got.Ran)
	}
	var out bytes.Buffer
	drawUpdateCopies(&out, updateStyleFor(&out), &updateCopies{Target: "v0.18.1", Steps: steps, Applied: &got})
	flat := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{"✗ Plugin, user scope: still v0.17.1", "could not refresh", "`claude plugin marketplace update abcd-marketplace`"} {
		if !strings.Contains(flat, want) {
			t.Errorf("the receipt does not say %q:\n%s", want, out.String())
		}
	}
}
