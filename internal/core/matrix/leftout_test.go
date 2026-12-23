package matrix

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/gittest"
)

// linkTo marks a file a fixture commits as a symlink to what follows it.
const linkTo = "symlink:"

func symlink(t *testing.T, target, at string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, at); err != nil {
		t.Fatal(err)
	}
}

// installedRepo declares a check that wants what the try made, the committed
// link and none of the packages installed beside them.
func installedRepo() map[string]string {
	files := checkedFiles("/bin/sh", "scripts/check.sh")
	files["scripts/check.sh"] = "test -f made.txt && test -L docs/README.md && test ! -e node_modules && test ! -e escape && test ! -e up\n"
	files[".gitignore"] = "node_modules/\n"
	files["docs/README.md"] = linkTo + "../README.md"
	return files
}

// drawn records the task's review as drawn: a code copy is packed only then.
func drawn(t *testing.T, r *gittest.Repo, m lab.Minted, rec RunRecord) {
	t.Helper()
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	if err := proc.WriteState(reviewAskRel(rec.RunID, "feature-a", "asked.json"), []byte("{}\n")); err != nil {
		t.Fatal(err)
	}
}

// localBuilder makes the run's cheap builder a local one: a committed link fails
// the secret scan a clone bound for a provider passes first, so such a builder
// never starts.
func localBuilder(in *runInputs) {
	in.Declaration = []byte(strings.Replace(string(in.Declaration), "openrouter/vendor/model", "local/qwen", 1))
	i := slices.IndexFunc(in.Cells, func(c CellPin) bool { return c.Cell == "or-cheap" })
	rev := in.Cells[slices.IndexFunc(in.Cells, func(c CellPin) bool { return c.Source == SourceLocal })]
	in.Cells[i] = CellPin{Cell: "or-cheap", Role: RoleBuilder, Source: SourceLocal, Runner: "opencode", Model: rev.Model,
		HarnessVersion: rev.HarnessVersion, LocalPin: rev.LocalPin}
}

// What the frozen commit's ignore rules name and the commit does not hold is
// left out of the export the repository's own check runs in, so a try that
// installed packages is scored; the rules are the commit's, not the copy's, and
// a committed link that stays in the tree is carried. A link its pack cannot
// carry keeps its folder whole.
func TestATryWithInstalledPackagesIsScored(t *testing.T) {
	r, home, m, rec, _ := checkedLabWith(t, installedRepo(), localBuilder, "/bin/sh", "scripts/check.sh")
	var clone string
	tr := launchEdited(t, r, home, m, rec, orCheap(1), func(c string) {
		clone = c
		putFile(t, c, "made.txt", "made\n")
		putFile(t, c, ".gitignore", "node_modules/\nmade.txt\n")
		putFile(t, c, "node_modules/pkg/cli.js", "x\n")
		symlink(t, "../pkg/cli.js", filepath.Join(c, "node_modules", ".bin", "pkg"))
		symlink(t, "/etc/hosts", filepath.Join(c, "node_modules", ".bin", "abs"))
	})
	if !tr.Passed() {
		t.Fatalf("a try with installed packages is %s (%s); want it scored and passed", tr.Status, tr.Reason)
	}
	drawn(t, r, m, rec)
	copies, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(copies, func(c BundledCopy) bool { return c.Key == orCheap(1) })
	if i < 0 || copies[i].State != BundleKept || !strings.Contains(copies[i].Reason, "node_modules/.bin/abs") {
		t.Errorf("a try holding a link a pack cannot carry is packed as %+v; want it kept", copies)
	}
	if _, err := os.Stat(filepath.Join(clone, "node_modules", "pkg", "cli.js")); err != nil {
		t.Errorf("what the export left out is deleted: %v", err)
	}
}

// Each copy is read by the frozen commit's rules alone: a folder one try made
// under an ignored name says nothing of another try's file of that name.
func TestEachCopyIsPackedByTheRulesReadForItAlone(t *testing.T) {
	files := installedRepo()
	files[".gitignore"] = "node_modules/\nbuild/\n"
	r, home, m, rec, _ := checkedLabWith(t, files, localBuilder, "/bin/sh", "scripts/check.sh")
	for i, made := range []string{"build/out", "build"} {
		tr := launchEdited(t, r, home, m, rec, orCheap(i+1), func(c string) {
			putFile(t, c, "made.txt", "made\n")
			putFile(t, c, made, "x\n")
		})
		if !tr.Passed() {
			t.Fatalf("try %d is %s (%s); want it passed", i+1, tr.Status, tr.Reason)
		}
	}
	drawn(t, r, m, rec)
	copies, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if c := bundled(copies, orCheap(i+1)); c == nil || c.State != BundleBundled {
			t.Errorf("try %d's copy is %+v; want it packed", i+1, c)
		}
	}
}

// A pack holds what the check's export left out too, since the folder is deleted
// once packed: ignored files alone, such as a test run's cache, keep no folder.
func TestATryWithIgnoredFilesIsPackedWithThem(t *testing.T) {
	r, home, m, rec, _ := checkedLabWith(t, installedRepo(), localBuilder, "/bin/sh", "scripts/check.sh")
	var clone string
	tr := launchEdited(t, r, home, m, rec, orCheap(1), func(c string) {
		clone = c
		putFile(t, c, "made.txt", "made\n")
		putFile(t, c, "node_modules/pkg/cli.js", "x\n")
		symlink(t, "../pkg/cli.js", filepath.Join(c, "node_modules", ".bin", "pkg"))
	})
	if !tr.Passed() {
		t.Fatalf("a try with installed packages is %s (%s); want it passed", tr.Status, tr.Reason)
	}
	drawn(t, r, m, rec)
	copies, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	c := bundled(copies, orCheap(1))
	if c == nil || c.State != BundleBundled {
		t.Fatalf("the try's copy is %+v; want it packed and its folder deleted", c)
	}
	if got := bundleHolds(t, c.Bundle)["node_modules/pkg/cli.js"]; got != "x\n" {
		t.Errorf("the pack holds %q of the installed package; want all the folder held", got)
	}
	if _, err := os.Lstat(clone); !os.IsNotExist(err) {
		t.Errorf("the packed copy's folder is still there: %v", err)
	}
}

// Only the repository's own check leaves files out. A copy hidden tests score
// is exported whole or left unexamined, so a try the released lab matrix could
// not score is never counted as failed.
func TestACopyHiddenTestsScoreLeavesNothingOut(t *testing.T) {
	hr := newHiddenRun(t, func(clone string) {
		symlink(t, "/etc/hosts", filepath.Join(clone, "node_modules", ".bin", "abs"))
	})
	hr.in.Command = sh("exit 0")
	out, err := runHiddenTests(context.Background(), hr.in)
	if err != nil || out.Status != StatusUnexamined || out.Score != nil || !strings.Contains(out.Reason, "node_modules/.bin/abs") {
		t.Errorf("a hidden-test copy with a link its export cannot carry = %+v, %v; want it unexamined, naming it", out, err)
	}
}

// A link the try made and did not commit, which the export cannot carry, is
// left out and named on the trial, and the try is scored without it. A link put
// where the commit holds a file leaves the try unscored.
func TestALinkTheExportCannotCarryIsLeftOutAndNamed(t *testing.T) {
	r, home, m, rec, _ := checkedLabWith(t, installedRepo(), localBuilder, "/bin/sh", "scripts/check.sh")
	tr := launchEdited(t, r, home, m, rec, orCheap(1), func(c string) {
		putFile(t, c, "made.txt", "made\n")
		symlink(t, "/etc/hosts", filepath.Join(c, "escape"))
		// Out of the tree and past the clone store, which the compliance check
		// would exclude the copy for.
		symlink(t, strings.Repeat("../", 24)+"nowhere", filepath.Join(c, "up"))
	})
	if !tr.Passed() || !strings.Contains(tr.Reason, "escape") || !strings.Contains(tr.Reason, "up") {
		t.Errorf("a try with links out of its tree is %s (%s); want it passed without them, each named", tr.Status, tr.Reason)
	}
	held := launchEdited(t, r, home, m, rec, orCheap(2), func(c string) {
		putFile(t, c, "made.txt", "made\n")
		if err := os.Remove(filepath.Join(c, "README.md")); err != nil {
			t.Fatal(err)
		}
		symlink(t, "/etc/hosts", filepath.Join(c, "README.md"))
	})
	if held.Status != StatusUnexamined || held.Score != nil || !strings.Contains(held.Reason, "README.md") {
		t.Errorf("a committed file turned into a link out of the tree is %s (%s); want it unscored, naming it", held.Status, held.Reason)
	}
}

// rulesOf are the export rules of the commit frozen of the repository at root.
func rulesOf(t *testing.T, root, frozen string) *exportRules {
	t.Helper()
	rules, err := readExportRules(context.Background(), root, frozen)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rules.close)
	return rules
}

// declaredRun is newHiddenRun for the repository's own check, whose export
// follows the frozen commit's ignore rules.
func declaredRun(t *testing.T, change func(clone string)) hiddenRun {
	t.Helper()
	hr := newHiddenRun(t, nil)
	if change != nil {
		change(hr.clone)
	}
	hr.in.Declared, hr.in.Tests = true, nil
	return hr
}

// asMade is hr's inputs with the digest of the tree as its copy was made, read
// as a declared check's export reads it.
func (hr hiddenRun) asMade(t *testing.T) hiddenRunInputs {
	t.Helper()
	digest, why, err := copyTreeDigest(context.Background(), hr.clone, rulesOf(t, hr.src.Root(), hr.in.Frozen))
	if err != nil || why != "" {
		// A tree the export cannot carry has no digest; the run says why.
		return hr.in
	}
	in := hr.in
	in.TreeDigest = digest
	return in
}

// The export of a copy the repository's own check scores carries a link only
// where it is relative and stays inside the copy's tree at every step. One it cannot carry that the frozen commit does
// not hold is left out and named; one where the commit holds a path leaves the
// copy unexamined, with the tests unrun.
func TestADeclaredChecksExportCarriesOnlyALinkThatStaysInsideItsTree(t *testing.T) {
	hr := declaredRun(t, func(clone string) {
		symlink(t, "README.md", filepath.Join(clone, "readme-link"))
		symlink(t, "../README.md", filepath.Join(clone, "docs", "up-link"))
		symlink(t, "docs", filepath.Join(clone, "docs-link"))
		symlink(t, "docs-link/up-link", filepath.Join(clone, "chain"))
	})
	hr.in.Command = sh(`test -L readme-link && grep -q frozen readme-link && grep -q frozen docs/up-link && grep -q frozen chain`)
	if out, err := runHiddenTests(context.Background(), hr.asMade(t)); err != nil || out.Status != StatusPassed {
		t.Fatalf("a link inside the tree is not carried: %+v, %v", out, err)
	}
	for name, targets := range map[string][]string{
		"climbing":                    {"../outside"},
		"absolute":                    {"/etc/hosts"},
		"climbing later":              {"widget/../../x"},
		"climbing through a link":     {"at-root/../x", "."},
		"a loop":                      {"escape"},
		"through an absolute link":    {"at-root/hosts", "/etc"},
		"holding a backslash":         {"a\\b"},
		"climbing out of a subfolder": {"sub/../../.."},
	} {
		hr := declaredRun(t, func(clone string) {
			symlink(t, targets[0], filepath.Join(clone, "escape"))
			if len(targets) > 1 {
				symlink(t, targets[1], filepath.Join(clone, "at-root"))
			}
		})
		marker := filepath.Join(t.TempDir(), "ran")
		hr.in.Command = sh(`test ! -L escape && touch "$1"`, marker)
		out, err := runHiddenTests(context.Background(), hr.asMade(t))
		if err != nil || out.Status != StatusPassed || !strings.Contains(out.Reason, "escape") {
			t.Errorf("an uncommitted link %s: outcome %+v, %v; want it left out and named", name, out, err)
		}
	}
	for _, target := range []string{"../outside", "/etc/hosts"} {
		hr := declaredRun(t, func(clone string) {
			if err := os.Remove(filepath.Join(clone, "README.md")); err != nil {
				t.Fatal(err)
			}
			symlink(t, target, filepath.Join(clone, "README.md"))
		})
		marker := filepath.Join(t.TempDir(), "ran")
		hr.in.Command = sh(`touch "$1"`, marker)
		out, err := runHiddenTests(context.Background(), hr.asMade(t))
		if err != nil || out.Status != StatusUnexamined || out.Score != nil || !strings.Contains(out.Reason, "README.md") {
			t.Errorf("a committed file made a link to %s: outcome %+v, %v; want unexamined naming it", target, out, err)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Errorf("a committed file made a link to %s: the tests ran", target)
		}
	}
}
