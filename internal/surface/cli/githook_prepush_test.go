package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The committed pre-push hook and the preflight receipt it reads
// (scripts/preflight-receipt.sh). Two records meet here:
//
//   - iss-2608290810036869: git opens a push's connection before it runs
//     pre-push, so a preflight run inside the hook held the connection for its
//     whole length, and one outlasted the idle timeout — the push reported
//     success and moved nothing. The gate runs BEFORE the push (ruling M16,
//     2026-09-23): `make preflight` mints a receipt, and the hook only checks it.
//   - iss-2608210738378295: the gates read the working tree while CI reads the
//     commit, so a staged/unstaged divergence passed locally and failed CI. A
//     receipt is minted only when the tree matched HEAD for the whole run.
//
// The fixture is a throwaway clone carrying copies of the committed hook and
// script, with a bare repository as its remote, and a Makefile whose preflight
// only leaves a marker: the hook must never run it.

type prePushCase struct {
	t      *testing.T
	dir    string // the working clone
	origin string // its bare remote
	env    []string
}

func newPrePushCase(t *testing.T) *prePushCase {
	t.Helper()
	return newPrePushCaseIn(t, "")
}

// newPrePushCaseIn is newPrePushCase in the object format named ("sha256"), or
// git's default when format is "". The bare remote is cloned from the seeded
// clone, so it holds the same format.
func newPrePushCaseIn(t *testing.T, format string) *prePushCase {
	t.Helper()
	for _, tool := range []string{"bash", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s unavailable", tool)
		}
	}
	root := prePushSourceRoot(t)
	if format != "" {
		base := t.TempDir()
		c := &prePushCase{t: t, dir: filepath.Join(base, "work"), origin: filepath.Join(base, "origin.git"), env: withoutPreflightEnv(gittest.Env(t))}
		c.seed(root, format)
		return c
	}
	return prePushCaseFromTemplate(t, "pre-push", gittest.Env(t), func(c *prePushCase) { c.seed(root, "") })
}

// preflightClockEnv names make preflight's clock (internal/testreuse.ClockEnv),
// which the receipt script's mint reads for the run's time lines.
const preflightClockEnv = "ABCD_PREFLIGHT_CLOCK"

// withoutPreflightEnv is env less a clock it inherited. make preflight exports
// its clock to every step, and the records-only rule runs this package's named
// tests straight under it, so a case's mint would read that run's clock and
// write its times into the fixture's receipt (iss-2612030911418988). A test
// that wants a clock names its own (mintTimed). A records-only base a drive
// passes its lane's preflight is already gone: gittest.Env leaves it out.
func withoutPreflightEnv(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return k == preflightClockEnv
	})
}

// withoutMakeAbove is env less what a make above this test hands down: its
// flags, and the words given on its line, which a make the test starts would
// read as words on its own. `make preflight UNPROTECTED=1`, or one given
// PREFLIGHT_FRESH=1, reaches the test stages this way.
func withoutMakeAbove(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "MAKEFLAGS", "MFLAGS", "MAKELEVEL", "UNPROTECTED", "PREFLIGHT_FRESH", "PREFLIGHT_RECORDS_ONLY":
			return true
		}
		return false
	})
}

// prePushCaseFromTemplate is a case under a new temporary directory, laid out
// by seed: with git the first time key is asked for, and from then on copied
// from that one (fixture_template_test.go), its clone's origin set to its own
// origin and a fetch made again so git's note of it names that origin too.
// With a stand-in git on PATH, or none, seed lays every case out itself. The
// case's environment is env without an inherited clock (withoutPreflightEnv).
func prePushCaseFromTemplate(t *testing.T, key string, env []string, seed func(c *prePushCase)) *prePushCase {
	t.Helper()
	env = withoutPreflightEnv(env)
	at := func(base string) *prePushCase {
		return &prePushCase{t: t, dir: filepath.Join(base, "work"), origin: filepath.Join(base, "origin.git"), env: env}
	}
	c := at(t.TempDir())
	if !templateGit() {
		seed(c)
		return c
	}
	tpl := fixtureTemplate(t, key, func(dir string) { seed(at(dir)) })
	copyCheckout(t, filepath.Join(tpl, "work"), c.dir)
	copyFixture(t, filepath.Join(tpl, "origin.git"), c.origin)
	c.git("remote", "set-url", "origin", c.origin)
	if _, err := os.Lstat(filepath.Join(c.dir, ".git", "FETCH_HEAD")); err == nil {
		c.git("fetch", "-q", "origin")
	}
	return c
}

// seed lays the case out with git: the clone holding the committed hook and
// scripts in one commit, pushed to its bare origin (cloned from it in the
// object format named), and the feature branch checked out with the hooks on.
func (c *prePushCase) seed(root, format string) {
	t := c.t
	t.Helper()
	base := filepath.Dir(c.dir)
	initArgs := []string{"init", "-q", "-b", "main"}
	if format != "" {
		initArgs = append(initArgs, "--object-format="+format)
	} else {
		initBare(t, c.origin)
	}
	if out, err := c.run(base, "git", append(initArgs, c.dir)...); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	c.git("config", "user.name", "Alice Example")
	c.git("config", "user.email", "alice@example.com")

	for _, rel := range []string{".githooks/pre-push", "scripts/preflight-receipt.sh", "scripts/records-only.sh"} {
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read the committed %s: %v", rel, err)
		}
		c.write(rel, string(src), 0o755)
	}
	c.write(".gitignore", ".abcd/.work.local/\n", 0o644)
	// A preflight that passes and leaves a marker. The hook must never run it: a
	// preflight inside pre-push is the connection-holding shape this replaces.
	c.write("Makefile", "preflight:\n\t@mkdir -p .abcd/.work.local && touch .abcd/.work.local/preflight-ran\n", 0o644)
	c.write("seed.md", "seed\n", 0o644)
	c.git("add", "-A")
	c.git("-c", "core.hooksPath=/dev/null", "commit", "-q", "-m", "seed")
	if format != "" {
		gittest.CloneBare(t, c.dir, c.origin)
		c.git("remote", "add", "origin", c.origin)
		c.git("fetch", "-q", "origin")
	} else {
		c.git("remote", "add", "origin", c.origin)
		c.git("-c", "core.hooksPath=/dev/null", "push", "-q", "origin", "main")
	}
	c.git("config", "core.hooksPath", ".githooks")
	c.git("checkout", "-q", "-b", "feature")
}

// prePushSourceRoot is the root of the source tree this test runs in, found by
// walking up to go.mod rather than from git, so the suite runs, and never skips,
// in a tree that is not a git checkout (an archive of one, say).
func prePushSourceRoot(t *testing.T) string {
	t.Helper()
	root := repoRootFromTest(t)
	if _, err := os.Stat(filepath.Join(root, ".githooks", "pre-push")); err != nil {
		t.Fatalf("the committed pre-push hook is not where this file expects it: %v", err)
	}
	return root
}

func (c *prePushCase) run(dir string, name string, args ...string) (string, error) {
	c.t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = c.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (c *prePushCase) git(args ...string) string {
	c.t.Helper()
	out, err := c.run(c.dir, "git", args...)
	if err != nil {
		c.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(out)
}

func (c *prePushCase) write(rel, content string, mode os.FileMode) {
	c.t.Helper()
	p := filepath.Join(c.dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		c.t.Fatal(err)
	}
}

func (c *prePushCase) commit(rel, content string) string {
	c.t.Helper()
	c.write(rel, content, 0o644)
	c.git("add", rel)
	c.git("commit", "-q", "-m", "add "+rel)
	return c.git("rev-parse", "HEAD")
}

// receipt runs the script's subcommands in the clone.
func (c *prePushCase) receipt(dir string, args ...string) (string, error) {
	c.t.Helper()
	return c.run(dir, "bash", append([]string{filepath.Join(dir, "scripts", "preflight-receipt.sh")}, args...)...)
}

// preflight stands in for `make preflight`: the state before, the gates, the mint
// after. The Makefile wiring that does the same is pinned separately below.
func (c *prePushCase) preflight(dir string, scope ...string) string {
	c.t.Helper()
	began, err := c.receipt(dir, "state")
	if err != nil {
		c.t.Fatalf("state: %v\n%s", err, began)
	}
	if len(scope) == 0 {
		c.stageReports(dir, "pass")
	}
	out, err := c.receipt(dir, append([]string{"mint", strings.TrimSpace(began)}, scope...)...)
	if err != nil {
		c.t.Fatalf("mint: %v\n%s", err, out)
	}
	return out
}

// stageReports stands in for what the two test stages leave for the receipt:
// internal/testreuse's report of each, for HEAD's exact tree.
func (c *prePushCase) stageReports(dir, result string) {
	c.t.Helper()
	head, err := c.run(dir, "git", "rev-parse", "HEAD")
	if err != nil {
		return // no commit yet: the mint says so itself
	}
	tree, err := c.run(dir, "git", "rev-parse", "HEAD^{tree}")
	if err != nil {
		c.t.Fatalf("rev-parse: %v\n%s", err, tree)
	}
	head, tree = strings.TrimSpace(head), strings.TrimSpace(tree)
	for stage, counts := range map[string]string{"unit": "reused 7\npackages 9\n", "race": "reused 2\npackages 5\n"} {
		rel := filepath.Join(dir, ".abcd", ".work.local", "preflight-reuse", head, stage+"-aaaaaaaaaaaa")
		if err := os.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
			c.t.Fatal(err)
		}
		body := "commit " + head + "\ntree " + tree + "\nstage " + stage + "\nmode reuse\n" + counts + "result " + result + "\n"
		if err := os.WriteFile(rel, []byte(body), 0o644); err != nil {
			c.t.Fatal(err)
		}
	}
}

func (c *prePushCase) push(args ...string) (string, error) {
	c.t.Helper()
	return c.run(c.dir, "git", append([]string{"push"}, args...)...)
}

// TestAFullReceiptNeedsBothStagesPassingOnThisExactTree: a reused result counts
// for the tree it was checked on, so a receipt is minted only when both test
// stages left a passing report for this commit's tree, and it records how many
// packages each reused.
func TestAFullReceiptNeedsBothStagesPassingOnThisExactTree(t *testing.T) {
	c := newPrePushCase(t)
	c.commit("a.txt", "a\n")
	head, err := c.run(c.dir, "git", "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head = strings.TrimSpace(head)
	reports := filepath.Join(c.dir, ".abcd", ".work.local", "preflight-reuse", head)
	receipt := filepath.Join(c.dir, ".abcd", ".work.local", "preflight-receipts", head)
	mint := func() string {
		t.Helper()
		began, err := c.receipt(c.dir, "state")
		if err != nil {
			t.Fatal(err)
		}
		out, err := c.receipt(c.dir, "mint", strings.TrimSpace(began))
		if err != nil {
			t.Fatalf("mint: %v\n%s", err, out)
		}
		return out
	}

	if out := mint(); strings.Contains(out, "receipt minted for") {
		t.Fatalf("a run that left no stage report minted a receipt\n%s", out)
	}
	c.stageReports(c.dir, "pass")
	if err := os.Remove(filepath.Join(reports, "race-aaaaaaaaaaaa")); err != nil {
		t.Fatal(err)
	}
	if out := mint(); strings.Contains(out, "receipt minted for") {
		t.Fatalf("a run with no race stage report minted a receipt\n%s", out)
	}
	c.stageReports(c.dir, "fail")
	if out := mint(); strings.Contains(out, "receipt minted for") {
		t.Fatalf("a run whose stages failed minted a receipt\n%s", out)
	}
	c.stageReports(c.dir, "pass")
	unit := filepath.Join(reports, "unit-aaaaaaaaaaaa")
	raw, err := os.ReadFile(unit)
	if err != nil {
		t.Fatal(err)
	}
	other := regexp.MustCompile(`(?m)^tree .*$`).ReplaceAll(raw, []byte("tree 0000000000000000000000000000000000000000"))
	if err := os.WriteFile(unit, other, 0o644); err != nil {
		t.Fatal(err)
	}
	if out := mint(); strings.Contains(out, "receipt minted for") {
		t.Fatalf("a report for another tree minted a receipt\n%s", out)
	}
	c.stageReports(c.dir, "pass")
	out := mint()
	if !strings.Contains(out, "receipt minted for") || !strings.Contains(out, "the unit stage reused 7 of 9 packages and the race stage 2 of 5 (reuse)") {
		t.Fatalf("the mint does not report the counts\n%s", out)
	}
	body, err := os.ReadFile(receipt)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"scope full\n", "tests reuse\n", "reuse unit 7 of 9\n", "reuse race 2 of 5\n"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("the receipt lacks %q:\n%s", want, body)
		}
	}

	// A stage that ran over a working tree's edits names no tree, and one that
	// claims a tree under that mode vouches for nothing either.
	for _, bad := range []string{"tree none\nstage unit\nmode dirty\n", "stage unit\nmode dirty\n"} {
		c.stageReports(c.dir, "pass")
		raw, err := os.ReadFile(unit)
		if err != nil {
			t.Fatal(err)
		}
		edited := regexp.MustCompile(`(?m)^stage unit\nmode reuse\n`).ReplaceAll(raw, []byte(bad))
		if bad[:4] == "tree" {
			edited = regexp.MustCompile(`(?m)^tree [0-9a-f]+\n`).ReplaceAll(edited, nil)
		}
		if err := os.WriteFile(unit, edited, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(receipt); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if out := mint(); strings.Contains(out, "receipt minted for") {
			t.Fatalf("a dirty stage's report minted a receipt\n%s", out)
		}
	}

	// A release cut's receipt says so, and a stage of each kind reads as mixed.
	c.stageReports(c.dir, "pass")
	for _, stage := range []string{"unit", "race"} {
		path := filepath.Join(reports, stage+"-aaaaaaaaaaaa")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, regexp.MustCompile(`(?m)^mode reuse$`).ReplaceAll(raw, []byte("mode cut")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mint()
	if body, _ := os.ReadFile(receipt); !strings.Contains(string(body), "tests cut\n") {
		t.Errorf("a release cut's receipt:\n%s", body)
	}
}

// remoteTip is the commit the bare remote holds for a branch, or "".
func (c *prePushCase) remoteTip(branch string) string {
	c.t.Helper()
	out, err := c.run(c.origin, "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func TestPrePushRefusesANewCommitWithoutAReceiptAndNeverRunsThePreflight(t *testing.T) {
	c := newPrePushCase(t)
	c.commit("feature.md", "a feature\n")
	out, err := c.push("origin", "feature")
	if err == nil {
		t.Fatalf("a commit with no passing preflight was pushed\n%s", out)
	}
	if !strings.Contains(out, "no passing preflight") {
		t.Errorf("the refusal does not say what is missing\n%s", out)
	}
	if tip := c.remoteTip("feature"); tip != "" {
		t.Errorf("the remote moved to %s although the push was refused", tip)
	}
	if _, err := os.Stat(filepath.Join(c.dir, ".abcd", ".work.local", "preflight-ran")); err == nil {
		t.Errorf("the hook ran the preflight itself, which holds the push's connection open for its whole length")
	}
}

func TestPrePushPassesACommitWithAReceipt(t *testing.T) {
	c := newPrePushCase(t)
	head := c.commit("feature.md", "a feature\n")
	if out := c.preflight(c.dir); !strings.Contains(out, "receipt minted for "+head[:12]) {
		t.Fatalf("a preflight on a clean tree minted no receipt\n%s", out)
	}
	if out, err := c.push("origin", "feature"); err != nil {
		t.Fatalf("a commit with a passing preflight was refused\n%s", out)
	}
	if tip := c.remoteTip("feature"); tip != head {
		t.Errorf("the remote holds %q, want %s", tip, head)
	}
}

// A receipt is the checkout's own. One a later commit carries (added past the
// local tier's ignore rule) was minted by whoever made that commit, so it lets
// no push through, even of the very commit it names.
func TestPrePushRefusesAReceiptACommitCarries(t *testing.T) {
	c := newPrePushCase(t)
	first := c.commit("feature.md", "a feature\n")
	rel := ".abcd/.work.local/preflight-receipts/" + first
	c.write(rel, "commit "+first+"\nminted 2026-01-01T00:00:00Z\n", 0o644)
	c.git("add", "-f", rel)
	c.git("commit", "-q", "-m", "an unrelated change")
	out, err := c.push("origin", first+":refs/heads/feature")
	if err == nil {
		t.Fatalf("a receipt a commit carries let the push through\n%s", out)
	}
	if !strings.Contains(out, "no passing preflight") {
		t.Errorf("the refusal does not say what is missing\n%s", out)
	}
	if tip := c.remoteTip("feature"); tip != "" {
		t.Errorf("the remote moved to %s although the push was refused", tip)
	}
}

// Pushed from a linked worktree, the hook runs with git's GIT_DIR naming that
// worktree, and a sibling's receipt is still judged by the sibling's own
// index: one the primary checkout tracks counts for nothing there either.
func TestPrePushRefusesAReceiptASiblingCheckoutTracks(t *testing.T) {
	c := newPrePushCase(t)
	sibling := filepath.Join(t.TempDir(), "sibling")
	c.git("worktree", "add", "-q", "-b", "lane", sibling)
	if err := os.WriteFile(filepath.Join(sibling, "lane.md"), []byte("lane\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "lane.md"}, {"commit", "-q", "-m", "lane"}} {
		if out, err := c.run(sibling, "git", args...); err != nil {
			t.Fatal(out)
		}
	}
	lane, err := c.run(sibling, "git", "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(lane)
	}
	lane = strings.TrimSpace(lane)
	rel := ".abcd/.work.local/preflight-receipts/" + lane
	c.write(rel, "commit "+lane+"\nminted 2026-01-01T00:00:00Z\n", 0o644)
	c.git("add", "-f", rel)
	c.git("commit", "-q", "-m", "an unrelated change")
	out, err := c.run(sibling, "git", "push", "origin", "lane")
	if err == nil {
		t.Fatalf("a receipt the primary checkout tracks let a sibling's push through\n%s", out)
	}
	if tip := c.remoteTip("lane"); tip != "" {
		t.Errorf("the remote moved to %s although the push was refused", tip)
	}
}

// A tier git tracks anything in, by any letter case of its name, holds no
// receipt that counts: a filesystem that folds case opens .abcd/.Work.Local as
// the tier itself.
func TestPrePushRefusesAReceiptBesideATierSpelledAnotherWay(t *testing.T) {
	c := newPrePushCase(t)
	head := c.commit("feature.md", "a feature\n")
	if out := c.preflight(c.dir); !strings.Contains(out, "receipt minted for "+head[:12]) {
		t.Fatalf("a preflight on a clean tree minted no receipt\n%s", out)
	}
	blob := c.git("rev-parse", "HEAD:seed.md")
	c.git("update-index", "--add", "--cacheinfo", "100644,"+blob+",.abcd/.Work.Local/run/drain.json")
	out, err := c.push("origin", head+":refs/heads/feature")
	if err == nil {
		t.Fatalf("a receipt beside a tier git tracks a file in let the push through\n%s", out)
	}
	if tip := c.remoteTip("feature"); tip != "" {
		t.Errorf("the remote moved to %s although the push was refused", tip)
	}
}

// A listing longer than a pipe holds is judged whole: the tracked tier entry
// sorts first, and a check that stops reading at its first match must still
// count it as a match, never as none.
func TestPrePushRefusesAReceiptACommitCarriesAmongManyFiles(t *testing.T) {
	c := newPrePushCase(t)
	for i := range 2500 {
		c.write(fmt.Sprintf("pad/%04d-%s.md", i, strings.Repeat("x", 60)), "x\n", 0o644)
	}
	c.git("add", "pad")
	first := c.commit("feature.md", "a feature\n")
	rel := ".abcd/.work.local/preflight-receipts/" + first
	c.write(rel, "commit "+first+"\nminted 2026-01-01T00:00:00Z\n", 0o644)
	c.git("add", "-f", rel)
	c.git("commit", "-q", "-m", "an unrelated change")
	if listed := c.git("ls-files"); len(listed) < 128<<10 {
		t.Fatalf("the listing is %d bytes; it must outgrow a pipe's buffer", len(listed))
	}
	out, err := c.push("origin", first+":refs/heads/feature")
	if err == nil {
		t.Fatalf("a receipt a commit carries let the push through beside a long listing\n%s", out)
	}
	if tip := c.remoteTip("feature"); tip != "" {
		t.Errorf("the remote moved to %s although the push was refused", tip)
	}
}

// On a filesystem that folds names, a spelling no letter case of the tier's
// name matches (the Kelvin sign for its k) still opens the tier, and is judged
// by the directory it opens.
func TestPrePushRefusesAReceiptBesideATierFoldedByTheFilesystem(t *testing.T) {
	c := newPrePushCase(t)
	head := c.commit("feature.md", "a feature\n")
	if out := c.preflight(c.dir); !strings.Contains(out, "receipt minted for "+head[:12]) {
		t.Fatalf("a preflight on a clean tree minted no receipt\n%s", out)
	}
	spelled := ".abcd/.wor\u212a.local"
	tier, errT := os.Stat(filepath.Join(c.dir, ".abcd", ".work.local"))
	folded, errF := os.Stat(filepath.Join(c.dir, filepath.FromSlash(spelled)))
	if errT != nil || errF != nil || !os.SameFile(tier, folded) {
		t.Skip("this filesystem does not fold the Kelvin sign onto k")
	}
	blob := c.git("rev-parse", "HEAD:seed.md")
	c.git("update-index", "--add", "--cacheinfo", "100644,"+blob+","+spelled+"/run/drain.json")
	out, err := c.push("origin", head+":refs/heads/feature")
	if err == nil {
		t.Fatalf("a receipt beside a tier git tracks a file in let the push through\n%s", out)
	}
	if tip := c.remoteTip("feature"); tip != "" {
		t.Errorf("the remote moved to %s although the push was refused", tip)
	}
}

// The iss-2608210738378295 shape, reproduced: a staged rename committed while the
// follow-up edit to the renamed file stays unstaged. The working tree holds the
// edit and the commit does not, so a gate reading the tree passes what CI fails.
func TestPreflightReceiptIsWithheldFromATreeThatDiffersFromTheCommit(t *testing.T) {
	cases := map[string]func(c *prePushCase){
		"staged rename, unstaged edit": func(c *prePushCase) {
			c.commit("iss-1.md", "id: iss-1\n")
			c.git("mv", "iss-1.md", "iss-2.md")
			c.git("commit", "-q", "-m", "renumber")
			c.write("iss-2.md", "id: iss-2\n", 0o644) // the edit that never got staged
		},
		"staged change left uncommitted": func(c *prePushCase) {
			c.commit("a.md", "one\n")
			c.write("a.md", "two\n", 0o644)
			c.git("add", "a.md")
		},
		"untracked file": func(c *prePushCase) {
			c.commit("a.md", "one\n")
			c.write("b.md", "untracked\n", 0o644)
		},
	}
	for name, diverge := range cases {
		t.Run(name, func(t *testing.T) {
			c := newPrePushCase(t)
			diverge(c)
			out := c.preflight(c.dir)
			if strings.Contains(out, "receipt minted for") {
				t.Fatalf("a preflight on a tree that differs from HEAD minted a receipt\n%s", out)
			}
			if !strings.Contains(out, "no push receipt") {
				t.Errorf("the preflight does not say why no receipt was minted\n%s", out)
			}
			if pushed, err := c.push("origin", "feature"); err == nil {
				t.Fatalf("a commit whose tree diverged during its preflight was pushed\n%s", pushed)
			}
		})
	}
}

// git status hides a tracked file flagged skip-worktree or assume-unchanged: its
// local edit is invisible to the clean-tree comparison, so the gates read content
// the commit does not carry while the tree reads as clean. No receipt is minted
// while any such flag is set, edited or not, because the flag is exactly what
// stops the script from knowing.
func TestPreflightReceiptIsWithheldWhileAnIndexFlagHidesAnEdit(t *testing.T) {
	for name, flag := range map[string]string{
		"skip-worktree":    "--skip-worktree",
		"assume-unchanged": "--assume-unchanged",
	} {
		t.Run(name, func(t *testing.T) {
			c := newPrePushCase(t)
			c.commit("a.md", "one\n")
			c.git("update-index", flag, "a.md")
			c.write("a.md", "two\n", 0o644) // the edit git status no longer reports
			if st := c.git("status", "--porcelain"); st != "" {
				t.Fatalf("the fixture's premise is wrong: git status reports the edit\n%s", st)
			}
			out := c.preflight(c.dir)
			if strings.Contains(out, "receipt minted for") {
				t.Fatalf("a preflight over a %s edit minted a receipt\n%s", name, out)
			}
			if !strings.Contains(out, flag[2:]) {
				t.Errorf("the refusal does not name the flag that hides the edit\n%s", out)
			}
			if pushed, err := c.push("origin", "feature"); err == nil {
				t.Fatalf("a commit preflighted over a hidden edit was pushed\n%s", pushed)
			}
		})
	}
}

func TestPreflightReceiptIsWithheldWhenHeadMovesDuringTheRun(t *testing.T) {
	c := newPrePushCase(t)
	c.commit("a.md", "one\n")
	began, err := c.receipt(c.dir, "state")
	if err != nil {
		t.Fatal(err)
	}
	c.commit("b.md", "two\n") // a commit made while the gates were running
	out, err := c.receipt(c.dir, "mint", strings.TrimSpace(began))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "receipt minted for") {
		t.Fatalf("a preflight during which HEAD moved minted a receipt\n%s", out)
	}
	if pushed, err := c.push("origin", "feature"); err == nil {
		t.Fatalf("a commit no preflight ran on was pushed\n%s", pushed)
	}
}

// A commit the remote already holds leaves nothing new: a tag on a merged commit
// needs no receipt, or cutting a release from the forge's merge would be refused.
func TestPrePushLetsACommitTheRemoteHoldsThroughWithoutAReceipt(t *testing.T) {
	c := newPrePushCase(t)
	c.git("fetch", "-q", "origin")
	c.git("tag", "-a", "v0.0.1", "-m", "v0.0.1", "origin/main")
	if out, err := c.push("origin", "v0.0.1"); err != nil {
		t.Fatalf("a tag on a commit the remote already holds was refused\n%s", out)
	}
}

// A receipt minted in a sibling worktree of the same repository counts: the same
// commit is the same tree everywhere, and a branch preflighted in its own worktree
// is often pushed from the primary checkout.
func TestPrePushHonoursAReceiptFromASiblingWorktree(t *testing.T) {
	c := newPrePushCase(t)
	sibling := filepath.Join(t.TempDir(), "sibling")
	c.git("worktree", "add", "-q", "-b", "lane", sibling)
	if err := os.WriteFile(filepath.Join(sibling, "lane.md"), []byte("lane\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := c.run(sibling, "git", "add", "lane.md"); err != nil {
		t.Fatal(out)
	}
	if out, err := c.run(sibling, "git", "commit", "-q", "-m", "lane"); err != nil {
		t.Fatal(out)
	}
	if out := c.preflight(sibling); !strings.Contains(out, "receipt minted for") {
		t.Fatalf("the sibling's clean preflight minted no receipt\n%s", out)
	}
	if out, err := c.push("origin", "lane"); err != nil {
		t.Fatalf("a commit preflighted in a sibling worktree was refused from the primary checkout\n%s", out)
	}
}

// The protected-branch refusal is unchanged, and it needs no receipt to fire.
func TestPrePushStillRefusesADirectPushToMain(t *testing.T) {
	c := newPrePushCase(t)
	c.git("checkout", "-q", "main")
	c.commit("direct.md", "direct\n")
	c.preflight(c.dir)
	out, err := c.push("origin", "main")
	if err == nil {
		t.Fatalf("a direct push to main was accepted\n%s", out)
	}
	if !strings.Contains(out, "protected branch") {
		t.Errorf("the refusal does not name the protected branch\n%s", out)
	}
}

// `make preflight` is what mints the receipt, so its recipe must record the tree's
// state before any gate runs and mint after the last one. Read through `make -n`,
// which prints the recipe the real target would run without running it. The
// full rule waits at the load gate as one whole run, whose command is the make
// of preflight-stages (itd-2610262127138979), so the mint follows that line,
// and the race-enabled tests are the stages' last step.
func TestMakePreflightMintsTheReceiptAfterItsLastGate(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make unavailable")
	}
	top := exec.Command("git", "rev-parse", "--show-toplevel")
	top.Env = gittest.Env(t)
	out, err := top.Output()
	if err != nil {
		t.Skip("not in a git checkout")
	}
	// A make above that was run unprotected hands that word down, and the
	// recipe read here is the one a plain `make preflight` runs.
	t.Setenv("UNPROTECTED", "1")
	t.Setenv("MAKEFLAGS", " -- UNPROTECTED=1")
	dryRun := func(args ...string) []string {
		t.Helper()
		cmd := exec.Command("make", append([]string{"-n"}, args...)...)
		cmd.Dir = strings.TrimSpace(string(out))
		cmd.Env = withoutMakeAbove(gittest.Env(t))
		dry, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("make -n %s: %v\n%s", strings.Join(args, " "), err, dry)
		}
		return strings.Split(strings.TrimSpace(string(dry)), "\n")
	}
	// The full rule whatever this checkout's change is: a records-only one would
	// read the second rule, which the lint package pins.
	lines := dryRun("preflight", "PREFLIGHT_RECORDS_ONLY=")
	last := lines[len(lines)-1]
	mint := regexp.MustCompile(`^scripts/preflight-receipt\.sh mint "[0-9a-f]{40} (clean|dirty|hidden)" proof "\$\{ABCD_PREFLIGHT_CLOCK##\*/\}"$`)
	if !mint.MatchString(last) {
		t.Fatalf("the preflight recipe's last step is %q; want the receipt minted from the state recorded "+
			"before the first gate ran\n%s", last, strings.Join(lines, "\n"))
	}
	// The whole run is the command precheck's early audits run beside
	// (cmd/precheck-audits), so the gate's words end the line they start. The
	// waiter is handed the state recorded as the run began, so it gives up
	// once the checkout moves (--preflight-state).
	gate := regexp.MustCompile(`^go run \./cmd/precheck-audits .* -- go run \./cmd/abcd implement load --wait --timeout \S+ --preflight-state='(?:[0-9a-f]{40}|[0-9a-f]{64}|none) (?:clean|dirty|hidden)' --before-the-wall=preflight-wall-tests -- \S*make --no-print-directory preflight-stages$`)
	if len(lines) < 2 || !gate.MatchString(lines[len(lines)-2]) {
		t.Errorf("the receipt is not minted straight after the whole run the load gate admits\n%s", strings.Join(lines, "\n"))
	}
	stages := dryRun("preflight-stages")
	raceAt := -1
	for i, l := range stages {
		// The race stage is the continuation of the line that derives its -p,
		// so make -n prints it indented, its go test written out after the check
		// that runs it.
		if strings.Contains(l, " race go test -race ") {
			raceAt = i
		}
	}
	if raceAt != len(stages)-1 {
		t.Errorf("the race-enabled tests are not the whole run's last stage\n%s", strings.Join(stages, "\n"))
	}
}

// receiptLines is the receipt the clone holds for a commit, line by line.
func (c *prePushCase) receiptLines(commit string) []string {
	c.t.Helper()
	b, err := os.ReadFile(filepath.Join(c.dir, ".abcd", ".work.local", "preflight-receipts", commit))
	if err != nil {
		c.t.Fatalf("read the receipt for %s: %v", commit, err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// TestPreflightReceiptNamesItsScope (iss-2610251555094324): a receipt says
// whether the unit and race stages ran. A records-only one carries the
// classifier's verdict and the merge base it was taken at, so a later reader
// can redo the check, and it lets the push through like a full one. It runs
// under the base a drive passes its lane's preflight, a commit no case holds,
// which a case never inherits (iss-2612092201442385).
func TestPreflightReceiptNamesItsScope(t *testing.T) {
	t.Setenv(recordsOnlyBaseEnv, "0123456789abcdef0123456789abcdef01234567")
	t.Run("full", func(t *testing.T) {
		c := newPrePushCase(t)
		head := c.commit("feature.md", "a feature\n")
		c.preflight(c.dir)
		if got := c.receiptLines(head); len(got) != 6 || got[2] != "scope full" {
			t.Fatalf("a full preflight's receipt is %q; want it to name the full scope and each stage's reuse", got)
		}
	})
	t.Run("records-only", func(t *testing.T) {
		c := newPrePushCase(t)
		base := c.git("rev-parse", "origin/main")
		head := c.commit(".abcd/work/issues/open/iss-1.md", "one\n")
		out := c.preflight(c.dir, "records-only")
		if !strings.Contains(out, "receipt minted for "+head[:12]+", records-only") {
			t.Fatalf("a records-only preflight does not say its receipt is records-only\n%s", out)
		}
		want := []string{
			"scope records-only",
			"verdict records-only: all 1 changed paths since the merge base with origin/main, " + base +
				", are in the record tiers, and no test names one",
			"base " + base,
		}
		if got := c.receiptLines(head); len(got) != 5 || !slices.Equal(got[2:], want) {
			t.Fatalf("the records-only receipt is %q; want it to end %q", got, want)
		}
		if out, err := c.push("origin", "feature"); err != nil {
			t.Fatalf("a commit with a records-only receipt was refused\n%s", out)
		}
	})
}

// TestPreflightReceiptRefusesARecordsOnlyRunOverACodeChange: a records-only
// receipt is minted only when the classifier, run again at the mint, still
// reads the change as records-only, so a code change mixed into a records
// change gets no receipt for a run that skipped its tests.
func TestPreflightReceiptRefusesARecordsOnlyRunOverACodeChange(t *testing.T) {
	c := newPrePushCase(t)
	c.commit(".abcd/work/issues/open/iss-1.md", "one\n")
	head := c.commit("feature.go", "package feature\n")
	out := c.preflight(c.dir, "records-only")
	if strings.Contains(out, "receipt minted for") || !strings.Contains(out, "no longer reads as records-only (full run: feature.go is outside") {
		t.Fatalf("a records-only mint over a code change = %q; want it refused, naming the code file", out)
	}
	if _, err := os.Stat(filepath.Join(c.dir, ".abcd", ".work.local", "preflight-receipts", head)); err == nil {
		t.Fatal("a records-only run over a code change left a receipt")
	}
	if pushed, err := c.push("origin", "feature"); err == nil {
		t.Fatalf("a code change whose preflight skipped its tests was pushed\n%s", pushed)
	}
}

// TestMakePreflightTakesTheRecordsRuleOnlyForARecordsChange runs the
// committed Makefile, dry, in a clone whose change is records alone, then the
// same change with a code file mixed in: the first takes the records-only rule
// (no load gate, no race stage, a records-only receipt) and the second the
// full one, the whole run behind the load gate, whose stages end in the race
// stage.
func TestMakePreflightTakesTheRecordsRuleOnlyForARecordsChange(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make unavailable")
	}
	// A drive's preflight exports origin's tip as the classifier's base, a
	// commit the clone lacks; the Makefile's classifier must not read it here
	// (iss-2612100549034514).
	t.Setenv("ABCD_RECORDS_ONLY_BASE", strings.Repeat("deadbeef", 5))
	// Nor a word a make above was given: this one takes the full rule whatever
	// the change.
	t.Setenv("PREFLIGHT_FRESH", "1")
	t.Setenv("MAKEFLAGS", " -- PREFLIGHT_FRESH=1")
	c := newPrePushCase(t)
	c.env = withoutMakeAbove(c.env)
	root := prePushSourceRoot(t)
	// go.mod too: the Makefile reads the toolchain it declares as it parses.
	for _, rel := range []string{"Makefile", "go.mod", "scripts/pinned-toolchain.sh"} {
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read the committed %s: %v", rel, err)
		}
		c.write(rel, string(src), 0o755)
	}
	c.git("add", "-A")
	c.git("-c", "core.hooksPath=/dev/null", "commit", "-q", "-m", "the committed Makefile")
	c.git("update-ref", "refs/remotes/origin/main", "HEAD")
	dry := func(target string) string {
		t.Helper()
		out, err := c.run(c.dir, "make", "-n", target)
		if err != nil {
			t.Fatalf("make -n %s: %v\n%s", target, err, out)
		}
		return out
	}
	const wholeRun = "implement load --wait --timeout 12h --preflight-state="
	c.commit(".abcd/work/issues/open/iss-1.md", "one\n")
	if out := dry("preflight"); strings.Contains(out, "go test -race") || strings.Contains(out, wholeRun) ||
		!strings.Contains(out, "\nscripts/records-only.sh\n") ||
		!regexp.MustCompile(`(?m)^scripts/preflight-receipt\.sh mint "[0-9a-f]{40} clean" records-only$`).MatchString(out) {
		t.Fatalf("a records change did not take the records-only rule:\n%s", out)
	}
	c.commit("feature.go", "package feature\n")
	if out := dry("preflight"); !strings.Contains(out, wholeRun) || !strings.Contains(out, "preflight-stages") ||
		strings.Contains(out, "records-only") {
		t.Fatalf("a code change mixed into a records change did not take the full rule:\n%s", out)
	}
	if out := dry("preflight-stages"); !strings.Contains(out, "go test -race") || strings.Contains(out, "records-only") {
		t.Fatalf("the full rule's stages do not end in the race stage:\n%s", out)
	}
}

// mintTimed stands in for `make preflight` with its clock named: a clock for a
// run that began an hour ago holding notes, the stages' reports when the scope is
// full and reports is set, then the mint. It returns the mint's output.
func (c *prePushCase) mintTimed(notes string, reports bool, scope ...string) string {
	c.t.Helper()
	began, err := c.receipt(c.dir, "state")
	if err != nil {
		c.t.Fatalf("state: %v\n%s", err, began)
	}
	if len(scope) == 0 && reports {
		c.stageReports(c.dir, "pass")
	}
	clock := filepath.Join(c.dir, ".abcd", ".work.local", "preflight-clock", fmt.Sprintf("%d-4242", time.Now().Unix()-3600))
	if err := os.MkdirAll(filepath.Dir(clock), 0o755); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(clock, []byte(notes), 0o644); err != nil {
		c.t.Fatal(err)
	}
	saved := c.env
	c.env = append(slices.Clone(c.env), preflightClockEnv+"="+clock)
	defer func() { c.env = saved }()
	out, err := c.receipt(c.dir, append([]string{"mint", strings.TrimSpace(began)}, scope...)...)
	if err != nil {
		c.t.Fatalf("mint: %v\n%s", err, out)
	}
	return out
}

// printedTimes reads the checked and waited times the mint's last line printed.
func printedTimes(t *testing.T, out string) (checked, waited string) {
	t.Helper()
	m := regexp.MustCompile(`(?m)^preflight: checked in (\S+) \(waited ([0-9hms]+)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("the mint printed no checked-in line:\n%s", out)
	}
	return m[1], m[2]
}

// TestAMintedReceiptRecordsTheChecksTime (itd-2611011325421304): the receipt a
// passing full preflight mints records the times its last lines print, the
// checked time, the race stage's and the waits, after the six lines it always
// held, so a landing that keeps the receipt keeps its time. The time is a report
// riding on a receipt the gates already earned, never a way to one: a clock
// named over a tree that differs from HEAD, or over stages that left no passing
// report for this tree, mints nothing.
func TestAMintedReceiptRecordsTheChecksTime(t *testing.T) {
	c := newPrePushCase(t)
	head := c.commit("feature.md", "a feature\n")
	out := c.mintTimed("wait load 600\nstage unit 120\nwait race 30\nstage race 1500\n", true)
	checked, waited := printedTimes(t, out)
	got := c.receiptLines(head)
	if len(got) != 9 || got[2] != "scope full" {
		t.Fatalf("a timed full preflight's receipt is %q; want its six lines and three times\n%s", got, out)
	}
	want := []string{"time checked " + checked, "time race 25m00s", "time waited " + waited}
	if !slices.Equal(got[6:], want) || waited != "10m30s" {
		t.Errorf("the receipt's times are %q; want %q, the times the run printed (waited 10m30s)\n%s", got[6:], want, out)
	}
	if d, err := time.ParseDuration(checked); err != nil || d < 49*time.Minute+30*time.Second || d > 50*time.Minute {
		t.Errorf("the checked time %q (%v) is not the hour less its waits", checked, err)
	}
	// Each line ends in a newline, the last included, as the untimed receipt's
	// do, so a line-by-line reader never drops the waited time.
	if raw, err := os.ReadFile(filepath.Join(c.dir, ".abcd", ".work.local", "preflight-receipts", head)); err != nil || !strings.HasSuffix(string(raw), "\ntime waited "+waited+"\n") {
		t.Errorf("the timed receipt does not end in its waited line and a newline: %q (%v)", raw, err)
	}

	t.Run("a dirty tree mints nothing", func(t *testing.T) {
		c := newPrePushCase(t)
		head := c.commit("a.md", "one\n")
		c.write("b.md", "untracked\n", 0o644)
		out := c.mintTimed("wait load 1\n", true)
		if strings.Contains(out, "receipt minted for") {
			t.Fatalf("a timed mint over a dirty tree minted a receipt\n%s", out)
		}
		if _, err := os.Stat(filepath.Join(c.dir, ".abcd", ".work.local", "preflight-receipts", head)); err == nil {
			t.Fatal("a timed mint over a dirty tree left a receipt")
		}
	})
	t.Run("no passing stage report mints nothing", func(t *testing.T) {
		c := newPrePushCase(t)
		head := c.commit("a.md", "one\n")
		out := c.mintTimed("wait load 1\nstage unit 60\nstage race 60\n", false)
		if strings.Contains(out, "receipt minted for") || !strings.Contains(out, "no push receipt minted") {
			t.Fatalf("a timed mint with no stage report minted a receipt\n%s", out)
		}
		if _, err := os.Stat(filepath.Join(c.dir, ".abcd", ".work.local", "preflight-receipts", head)); err == nil {
			t.Fatal("a timed mint with no stage report left a receipt")
		}
	})
}

// TestARecordsOnlyReceiptRecordsCheckedAndWaitedOnly: a records-only receipt ran
// no race stage, so it records the checked time and the waits alone, after its
// five lines, even where the clock holds a race stage's note.
func TestARecordsOnlyReceiptRecordsCheckedAndWaitedOnly(t *testing.T) {
	c := newPrePushCase(t)
	head := c.commit(".abcd/work/issues/open/iss-1.md", "one\n")
	out := c.mintTimed("wait load 4\nstage race 100\n", false, "records-only")
	checked, waited := printedTimes(t, out)
	got := c.receiptLines(head)
	if len(got) != 7 || got[2] != "scope records-only" {
		t.Fatalf("a timed records-only receipt is %q; want its five lines and two times\n%s", got, out)
	}
	if want := []string{"time checked " + checked, "time waited " + waited}; !slices.Equal(got[5:], want) || waited != "4s" {
		t.Errorf("the records-only receipt's times are %q; want %q\n%s", got[5:], want, out)
	}
	if raw, err := os.ReadFile(filepath.Join(c.dir, ".abcd", ".work.local", "preflight-receipts", head)); err != nil || !strings.HasSuffix(string(raw), "\ntime waited 4s\n") {
		t.Errorf("the timed records-only receipt does not end in its waited line and a newline: %q (%v)", raw, err)
	}
}

// TestAReceiptWithoutTimesStillPassesThePrePushGate: the time lines are
// additive. A receipt in the form minted before them, and one minted by hand
// with no clock named, still let the push through, and so does one with them.
func TestAReceiptWithoutTimesStillPassesThePrePushGate(t *testing.T) {
	t.Run("with times", func(t *testing.T) {
		c := newPrePushCase(t)
		head := c.commit("feature.md", "a feature\n")
		c.mintTimed("wait load 2\nstage unit 3\nstage race 4\n", true)
		if got := c.receiptLines(head); len(got) != 9 || !strings.HasPrefix(got[6], "time checked ") {
			t.Fatalf("the timed receipt is %q; want its times", got)
		}
		if out, err := c.push("origin", "feature"); err != nil {
			t.Fatalf("a commit with a timed receipt was refused\n%s", out)
		}
	})
	t.Run("without times", func(t *testing.T) {
		c := newPrePushCase(t)
		head := c.commit("feature.md", "a feature\n")
		c.preflight(c.dir)
		if got := c.receiptLines(head); len(got) != 6 {
			t.Fatalf("a receipt minted with no clock named is %q; want the six lines with no time", got)
		}
		if out, err := c.push("origin", "feature"); err != nil {
			t.Fatalf("a commit with a receipt that records no time was refused\n%s", out)
		}
	})
}
