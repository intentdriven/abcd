package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landing"
)

// The `abcd land` front door (iss-2610150524235929, iss-2610150524246898): it
// reaches the core, says which layer turned an act off, exits 2 on a refusal,
// and its --json carries the steps. The core's steps are proved in
// internal/core/landing; these tests prove the verb drives it.

// landWorld is a checkout on the branch feat/x with a bare origin under a temp
// HOME, its seams set so no forge client, network or preflight runs.
func landWorld(t *testing.T) (dir, origin string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	origin = filepath.Join(home, "origin.git")
	initBare(t, origin)
	dir = filepath.Join(home, "work")
	gitInitAt(t, dir)
	for _, kv := range [][2]string{{"user.name", "Pat Example"}, {"user.email", "pat@example.com"}, {"commit.gpgsign", "false"}} {
		gitCmd(t, dir, "config", kv[0], kv[1])
	}
	writeRel(t, dir, ".gitignore", ".abcd/.work.local/\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "base")
	gitCmd(t, dir, "remote", "add", "origin", origin)
	gitCmd(t, dir, "push", "-q", "origin", "main")
	gitCmd(t, dir, "fetch", "-q", "origin")
	gitCmd(t, dir, "checkout", "-q", "-b", "feat/x")
	writeRel(t, dir, "change.txt", "a change\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "change")

	prev := landSeams
	t.Cleanup(func() { landSeams = prev })
	landSeams = landing.Options{
		Forge: func(string, ...string) (string, error) { return "", errors.New("no forge in this test") },
		Gate: func(d string) error {
			head := strings.TrimSpace(gitCmd(t, d, "rev-parse", "HEAD"))
			p := filepath.Join(d, filepath.FromSlash(landing.ReceiptsRelDir), head)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			return os.WriteFile(p, nil, 0o644)
		},
	}
	return dir, origin
}

// With both acts off the verb runs no gate and says, for each act, the layer
// that turned it off; the push step prints the command.
func TestLandWithBothActsOffGatesAndNamesTheFlags(t *testing.T) {
	dir, origin := landWorld(t)
	code, stdout, stderr := reserveRun(t, dir, "land", "--no-push", "--no-enqueue")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"feat/x", "gate", "land.push is off (flag layer, --no-push)", "land.enqueue is off (flag layer, --no-enqueue)",
		"run: git push origin refs/heads/feat/x:refs/heads/feat/x"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
	if tip := gitCmd(t, origin, "for-each-ref", "refs/heads/feat/x"); tip != "" {
		t.Fatalf("origin holds feat/x (%s); nothing should be pushed", tip)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(landing.ReceiptsRelDir))); err == nil {
		t.Fatal("the gate ran with both acts off")
	}
}

func TestLandJSONCarriesTheSteps(t *testing.T) {
	dir, _ := landWorld(t)
	code, stdout, stderr := reserveRun(t, dir, "land", "--no-push", "--no-enqueue", "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var doc struct {
		Branch string `json:"branch"`
		Push   struct {
			On    bool   `json:"on"`
			Layer string `json:"layer"`
		} `json:"push"`
		Steps []struct {
			Name, Status, Command string
		} `json:"steps"`
	}
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("stdout is not one JSON document: %v\n%s", err, stdout)
	}
	if doc.Branch != "feat/x" || doc.Push.On || doc.Push.Layer != "flag" || len(doc.Steps) != 3 {
		t.Fatalf("doc %+v", doc)
	}
	if strings.Contains(stdout, os.Getenv("HOME")) {
		t.Fatalf("the JSON carries the home path:\n%s", stdout)
	}
}

// The default branch is the one the forge and origin agree on, never the
// checkout's own origin/HEAD (iss-2610161831078335), so the refusal follows
// their answers.
func TestLandOnTheDefaultBranchExitsTwoAndPushesNothing(t *testing.T) {
	dir, origin := landWorld(t)
	landSeams.Forge = func(_ string, args ...string) (string, error) {
		if len(args) >= 2 && args[0] == "repo" && args[1] == "view" {
			return `{"nameWithOwner":"o/r","url":"` + origin + `","sshUrl":"git@example.com:o/r.git","defaultBranchRef":{"name":"main"}}`, nil
		}
		return "", errors.New("no forge in this test")
	}
	before := strings.TrimSpace(gitCmd(t, origin, "rev-parse", "main"))
	gitCmd(t, dir, "checkout", "-q", "main")
	code, _, stderr := reserveRun(t, dir, "land")
	if code != 2 || !strings.Contains(stderr, "default branch") || strings.Contains(stderr, "set-head") {
		t.Fatalf("exit %d, stderr %q: want 2 naming the default branch, with no set-head hint", code, stderr)
	}
	if after := strings.TrimSpace(gitCmd(t, origin, "rev-parse", "main")); after != before {
		t.Fatalf("origin main moved from %s to %s: want nothing pushed", before, after)
	}
}

// A forge that cannot be asked refuses before anything runs.
func TestLandRefusesWhenTheForgeCannotBeAsked(t *testing.T) {
	dir, _ := landWorld(t)
	code, _, stderr := reserveRun(t, dir, "land", "--no-enqueue")
	if code != 2 || !strings.Contains(stderr, "no forge in this test") || strings.Contains(stderr, "before it") {
		t.Fatalf("exit %d, stderr %q: want the forge's refusal before any step", code, stderr)
	}
}

// A refusal after a step names what was done before it: here a pre-push hook
// refuses the push the gate allowed.
func TestLandRefusalNamesTheStepsBeforeIt(t *testing.T) {
	dir, origin := landWorld(t)
	landSeams.Forge = func(_ string, args ...string) (string, error) {
		if len(args) > 1 && args[0] == "repo" && args[1] == "view" {
			return `{"nameWithOwner":"o/r","url":"` + origin + `","sshUrl":"","defaultBranchRef":{"name":"main"}}`, nil
		}
		if slices.Contains(args, "--state=merged") {
			return "[]", nil // no pull request merged at the head
		}
		if slices.Contains(args, "query="+landing.ArmingsQuery) {
			return `{"data":{"repository":{"pullRequests":{"nodes":[]}}}}`, nil // nothing armed
		}
		return "", errors.New("no other forge call in this test")
	}
	writeRel(t, dir, ".git/hooks/pre-push", "#!/bin/sh\necho the hook refuses >&2\nexit 1\n")
	if err := os.Chmod(filepath.Join(dir, ".git", "hooks", "pre-push"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := reserveRun(t, dir, "land", "--no-enqueue")
	if code != 2 || !strings.Contains(stderr, "the hook refuses") || !strings.Contains(stderr, "before it, gate:") {
		t.Fatalf("exit %d, stderr %q: want the hook's refusal after the gate", code, stderr)
	}
}

func TestLandTakesAtMostOneBranch(t *testing.T) {
	dir, _ := landWorld(t)
	code, _, stderr := reserveRun(t, dir, "land", "a", "b")
	if code != 2 || !strings.Contains(stderr, "at most one branch") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}

// writeReturn lays one review return naming head and stating verdict.
func writeReturn(t *testing.T, path, head, verdict string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("Reviewed head: "+head[:9]+"\n\n# return\n\n### Verdict\n\nHead: "+head+"\n"+verdict+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestLandRecordsAReviewReceiptAndLandsNothing is spc-2610161609350616 step 3
// at the front door: --record-review takes the review pair's returns, writes
// the receipt for the branch's head when both pass the stop rule, and pushes,
// gates and arms nothing.
func TestLandRecordsAReviewReceiptAndLandsNothing(t *testing.T) {
	dir, origin := landWorld(t)
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	a, b := filepath.Join(t.TempDir(), "ruthless.md"), filepath.Join(t.TempDir(), "security.md")
	writeReturn(t, a, head, "SHIP")
	writeReturn(t, b, head, "APPROVE")
	code, stdout, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b, "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var got struct {
		Commit  string `json:"commit"`
		Receipt string `json:"receipt"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	if got.Commit != head || !strings.HasSuffix(got.Receipt, landing.ReviewReceiptsRelDir+"/"+head) {
		t.Fatalf("--json = %+v; want the receipt for %s", got, head)
	}
	if fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(landing.ReviewReceiptsRelDir), head)); err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("no receipt file for %s: %v", head, err)
	}
	if strings.Contains(gitCmd(t, origin, "branch", "--list", "feat/x"), "feat/x") {
		t.Fatal("recording a review pushed the branch")
	}
}

// A return that does not pass is refused with exit 2, naming it, and no
// receipt is written; --record-review with a landing flag is refused too.
func TestLandRefusesAReviewThatDoesNotPass(t *testing.T) {
	dir, _ := landWorld(t)
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	a, b := filepath.Join(t.TempDir(), "ruthless.md"), filepath.Join(t.TempDir(), "security.md")
	writeReturn(t, a, head, "SHIP")
	writeReturn(t, b, head, "BLOCK")
	code, _, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b)
	// The refusal names the return by its place on the command line: the
	// error boundary withholds the path's own words (#1173).
	if code != 2 || !strings.Contains(stderr, "argument 5") || !strings.Contains(stderr, "BLOCK") || strings.Contains(stderr, "security.md") {
		t.Fatalf("exit %d, stderr %q: want 2 naming argument 5 and its BLOCK", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(landing.ReviewReceiptsRelDir), head)); err == nil {
		t.Fatal("a refused review left a receipt")
	}
	writeReturn(t, b, head, "APPROVE")
	if code, _, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b, "--no-push"); code != 2 || !strings.Contains(stderr, "--no-push") {
		t.Fatalf("exit %d, stderr %q: want --record-review with --no-push refused", code, stderr)
	}
}

// A delta review at the front door: --rests-on makes --record-review a delta
// resting on the base head's full pair, over a path the closed list covers, and
// outside the list it is refused with exit 2.
func TestLandRecordsADeltaReviewRestingOnAFullPair(t *testing.T) {
	dir, origin := landWorld(t)
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}

	writeRel(t, dir, "docs/how-to/change.md", "a change\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "the change")
	base := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	tmp := t.TempDir()
	a, b := filepath.Join(tmp, "ruthless.md"), filepath.Join(tmp, "security.md")
	writeReturn(t, a, base, "SHIP")
	writeReturn(t, b, base, "APPROVE")
	if code, _, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b); code != 0 {
		t.Fatalf("the full pair: exit %d, stderr %q", code, stderr)
	}
	writeRel(t, dir, "docs/how-to/change.md", "a change, fixed\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a one-line fix")
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	delta := func(path, verdict string) {
		t.Helper()
		body := "Reviewed delta: " + base + ".." + head + "\n\n" + filepath.Base(path) + " found nothing.\n\n### Verdict\n\nHead: " + head + "\n" + verdict + "\n"
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// A return that states no delta is refused, and so is a pair naming no base.
	writeReturn(t, a, head, "SHIP")
	writeReturn(t, b, head, "APPROVE")
	if code, _, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b, "--rests-on", base); code != 2 || !strings.Contains(stderr, "Reviewed delta") {
		t.Fatalf("exit %d, stderr %q: want 2 naming the missing line", code, stderr)
	}
	if code, _, stderr := reserveRun(t, dir, "land", "--rests-on", base); code != 2 || !strings.Contains(stderr, "--record-review") {
		t.Fatalf("exit %d, stderr %q: want --rests-on alone refused", code, stderr)
	}

	delta(a, "SHIP")
	delta(b, "APPROVE")
	code, stdout, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b, "--rests-on", base, "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var got struct {
		Commit  string `json:"commit"`
		Receipt string `json:"receipt"`
		RestsOn string `json:"rests_on"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	if got.Commit != head || got.RestsOn != base || !strings.HasSuffix(got.Receipt, landing.ReviewReceiptsRelDir+"/"+head) {
		t.Fatalf("--json = %+v; want the delta's receipt for %s resting on %s", got, head, base)
	}
	if strings.Contains(gitCmd(t, origin, "branch", "--list", "feat/x"), "feat/x") {
		t.Fatal("recording a delta pushed the branch")
	}

	writeRel(t, dir, "scripts/x.sh", "#!/bin/sh\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a path off the list")
	head = strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	delta(a, "SHIP")
	delta(b, "APPROVE")
	if code, _, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b, "--rests-on", base); code != 2 || !strings.Contains(stderr, "outside what a delta review covers") {
		t.Fatalf("exit %d, stderr %q: want 2 naming the path off the list", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(landing.ReviewReceiptsRelDir), head)); err == nil {
		t.Fatal("a refused delta left a receipt")
	}
}

// The command page and the brief state the bound in figures, so a change to the
// constants has to change them too.
func TestLandDocsStateTheDeltaBound(t *testing.T) {
	want := fmt.Sprintf("%d lines", landing.MaxDeltaLines)
	files := fmt.Sprintf("%d files", landing.MaxDeltaFiles)
	for _, rel := range []string{"commands/land.md", ".abcd/development/brief/04-surfaces/38-land.md"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		// Collapsed, since a figure and its noun can fall either side of a line.
		text := strings.Join(strings.Fields(string(data)), " ")
		if !strings.Contains(text, want) || !strings.Contains(text, files) {
			t.Errorf("%s does not state the delta bound (%s, %s)", rel, want, files)
		}
	}
}

// TestLandApproveRecordsTheFacilitatorsApproval is spc-2610161609350616 step
// 4's approval act at the front door: --approve records the technical
// facilitator's approval of the branch's head and lands nothing, and is
// refused beside a landing flag.
func TestLandApproveRecordsTheFacilitatorsApproval(t *testing.T) {
	dir, origin := landWorld(t)
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	if code, _, stderr := reserveRun(t, dir, "land", "--approve", "--no-enqueue"); code != 2 || !strings.Contains(stderr, "--approve lands nothing") {
		t.Fatalf("exit %d, stderr %q: want --approve with --no-enqueue refused", code, stderr)
	}
	code, stdout, stderr := reserveRun(t, dir, "land", "--approve", "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var got struct {
		Commit   string `json:"commit"`
		Approval string `json:"approval"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	if got.Commit != head || !strings.HasSuffix(got.Approval, landing.ApprovalsRelDir+"/"+head) {
		t.Fatalf("--json = %+v; want the approval of %s", got, head)
	}
	if fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(landing.ApprovalsRelDir), head)); err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("no approval file for %s: %v", head, err)
	}
	if strings.Contains(gitCmd(t, origin, "branch", "--list", "feat/x"), "feat/x") {
		t.Fatal("recording an approval pushed the branch")
	}
}

// TestLandRefusesToRecordInADriveLanesWorktree: --record-review and --approve
// run inside a drive lane's worktree are refused with exit 2, saying the merge
// gate never counts a record there and where to run it instead, and nothing is
// written.
func TestLandRefusesToRecordInADriveLanesWorktree(t *testing.T) {
	dir, _ := landWorld(t)
	lane := filepath.Join(filepath.Dir(dir), "run-0000000000000001-lane-1")
	gitCmd(t, dir, "worktree", "add", "-q", "--detach", lane, "HEAD")
	for _, root := range []string{dir, lane} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	head := strings.TrimSpace(gitCmd(t, lane, "rev-parse", "HEAD"))
	a, b := filepath.Join(t.TempDir(), "ruthless.md"), filepath.Join(t.TempDir(), "security.md")
	writeReturn(t, a, head, "SHIP")
	writeReturn(t, b, head, "APPROVE")
	for name, args := range map[string][]string{
		"--record-review": {"land", "--record-review", a, "--record-review", b},
		"--approve":       {"land", "--approve"},
	} {
		code, _, stderr := reserveRun(t, lane, args...)
		flat := strings.Join(strings.Fields(stderr), " ")
		if code != 2 || !strings.Contains(flat, "never counts a review receipt or a recorded approval in a drive lane's worktree") ||
			!strings.Contains(flat, "main checkout or your own worktree") || !strings.Contains(flat, "nothing was written") {
			t.Fatalf("%s in a lane's worktree: exit %d, stderr %q; want 2, saying the gate never counts it there and where to run it", name, code, stderr)
		}
	}
	for _, rel := range []string{landing.ReviewReceiptsRelDir, landing.ApprovalsRelDir} {
		if _, err := os.Stat(filepath.Join(lane, filepath.FromSlash(rel), head)); !os.IsNotExist(err) {
			t.Fatalf("%s/%s was written in the lane's worktree: %v", rel, head, err)
		}
	}
	// The same pair recorded in the main checkout is written.
	if code, _, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b); code != 0 {
		t.Fatalf("--record-review in the main checkout: exit %d, stderr %q", code, stderr)
	}
}

// land --help says what a return recorded with --record-review opens its verdict
// with, each word a validator writes and the name, with an example line, and that a
// delta's return holds no Reviewed head line.
func TestLandHelpStatesTheVerdictLine(t *testing.T) {
	code, stdout, stderr := reserveRun(t, t.TempDir(), "explain", "land")
	if code != 0 {
		t.Fatalf("land --help: exit %d: %s", code, stderr)
	}
	flat := strings.Join(strings.Fields(stdout), " ")
	for _, want := range []string{
		"### Verdict",
		"opens with the verdict (SHIP, APPROVE, FIX FIRST, BLOCK or NEEDS-INPUT)",
		"**SHIP** <full name>",
		"with no Reviewed head: line",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("land --help does not say %q:\n%s", want, flat)
		}
	}
	if strings.Contains(flat, "no line stating a head") {
		t.Errorf("land --help says no line of a delta's return states a head, and its verdict names one:\n%s", flat)
	}
}
