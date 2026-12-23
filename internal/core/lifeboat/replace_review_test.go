package lifeboat

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// gitIn runs one git command in repo under the identity packFixture commits as.
func gitIn(t *testing.T, repo string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = repo
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// reportOf is a pack's report in both forms a person or a program reads.
func reportOf(t *testing.T, res PackResult) (text, data string) {
	t.Helper()
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	return res.Render(), string(b)
}

// TestPackNamesAFolderAnEarlierPackMovedAside: a pack stopped while replacing a
// lifeboat leaves it under another name. The next pack refuses while nothing
// stands at the destination, and every pack names what it finds beside it.
func TestPackNamesAFolderAnEarlierPackMovedAside(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	aside := dest + ".abcd-prev-.abcd-lifeboat-staging-1"
	if err := os.Rename(dest, aside); err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(aside)

	// By role, never by the destination's own name: a refusal withholds what
	// the caller typed, so a name built on it would not arrive.
	_, err := Pack(repo, dest, okScan)
	want := "the folder beside <dest> whose name ends in .abcd-prev-.abcd-lifeboat-staging-1; to put it back, rename it to <dest>"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want a refusal saying %q, got: %v", want, err)
	}
	if _, serr := os.Stat(dest); !os.IsNotExist(serr) {
		t.Errorf("the refused pack wrote the destination: %v", serr)
	}

	res, err := PackReplacing(repo, dest, okScan)
	if err != nil {
		t.Fatalf("PackReplacing: %v", err)
	}
	text, data := reportOf(t, res)
	if !strings.Contains(text, name) || !strings.Contains(data, name) {
		t.Errorf("the report does not name %s:\n%s\n%s", name, text, data)
	}

	// With a lifeboat at the destination again it goes on, and still says so.
	res, err = Pack(repo, dest, okScan)
	if err != nil {
		t.Fatalf("Pack beside the folder moved aside: %v", err)
	}
	if text, data := reportOf(t, res); !strings.Contains(text, name) || !strings.Contains(data, name) {
		t.Errorf("the report does not name %s:\n%s\n%s", name, text, data)
	}
	if _, serr := os.Stat(filepath.Join(aside, ProvenanceName)); serr != nil {
		t.Errorf("the folder moved aside was touched: %v", serr)
	}
}

// TestPackAsksBeforeReplacingAnotherRepositorysLifeboat: what this source cannot
// make again is as lost as later work.
func TestPackAsksBeforeReplacingAnotherRepositorysLifeboat(t *testing.T) {
	other := packFixture(t)
	putFile(t, other, ".abcd/development/decisions/adrs/0007-theirs.md", "# 7. Theirs\n\n## Context\n\nTheirs.\n")
	gitIn(t, other, "add", "-A")
	gitIn(t, other, "commit", "-q", "--amend", "-m", "another root")
	dest, _ := packInto(t, other, okScan)
	before := dirState(t, dest)

	repo := packFixture(t)
	_, err := Pack(repo, dest, okScan)
	if err == nil || !strings.Contains(err.Error(), "docs/adrs/0007-theirs.md") {
		t.Fatalf("want a refusal naming the other repository's record, got: %v", err)
	}
	if why := "its source root commit differs (another repository, or a shallow clone of this one)"; !strings.Contains(err.Error(), why) {
		t.Errorf("the refusal does not say %q: %v", why, err)
	}
	if !sameState(before, dirState(t, dest)) {
		t.Error("the refused pack changed the lifeboat")
	}
	res, err := PackReplacing(repo, dest, okScan)
	if err != nil {
		t.Fatalf("PackReplacing: %v", err)
	}
	if !slices.Contains(res.Removed, "docs/adrs/0007-theirs.md") {
		t.Errorf("removed = %v, want the other repository's record in it", res.Removed)
	}
}

// TestPackReportsAsRemovedOnlyWhatItDeleted: a file rewritten after the read and
// a folder that refuses its removal stay, and the report does not list them.
func TestPackReportsAsRemovedOnlyWhatItDeleted(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	putFile(t, dest, "notes.txt", "mine\n")
	putFile(t, dest, "gone.txt", "mine\n")
	putFile(t, dest, "shut/held.txt", "mine\n")
	putFile(t, dest, "shut-and-more.txt", "mine\n")

	var aside string
	afterAsideJudged = func(dir string) {
		aside = dir
		putFile(t, dir, "notes.txt", "rewritten after the read\n")
		if err := os.Chmod(filepath.Join(dir, "shut"), 0o500); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		afterAsideJudged = nil
		if aside != "" {
			_ = os.Chmod(filepath.Join(aside, "shut"), 0o755)
		}
	})

	res, err := PackReplacing(repo, dest, okScan)
	if err != nil {
		t.Fatalf("PackReplacing: %v", err)
	}
	want := []string{"gone.txt", "shut-and-more.txt"}
	if os.Getuid() == 0 {
		want = []string{"gone.txt", "shut-and-more.txt", "shut/"}
	}
	if !slices.Equal(res.Removed, want) {
		t.Errorf("removed = %v, want %v", res.Removed, want)
	}
	if res.KeptAside == "" {
		t.Error("the report does not say the old folder is kept")
	}
	if len(res.LeftAside) != 0 {
		t.Errorf("left aside = %v, want the folder this pack kept named once, as kept", res.LeftAside)
	}
}

// plainSource is a source with no git history, in a folder of the given name.
func plainSource(t *testing.T, name, record string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	putFile(t, dir, "README.md", "# "+name+"\n\nA project with a record.\n")
	putFile(t, dir, ".abcd/development/decisions/adrs/"+record, "# 1. "+name+"\n\n## Context\n\nWe decided.\n")
	return dir
}

// TestPackTellsTwoFoldersWithoutGitApart: neither has a root commit, so their
// names are what says the lifeboat is another's.
func TestPackTellsTwoFoldersWithoutGitApart(t *testing.T) {
	dest, _ := packInto(t, plainSource(t, "theirs", "0007-theirs.md"), okScan)
	before := dirState(t, dest)

	mine := plainSource(t, "mine", "0001-mine.md")
	_, err := Pack(mine, dest, okScan)
	if err == nil || !strings.Contains(err.Error(), "docs/adrs/0007-theirs.md") {
		t.Fatalf("want a refusal naming the other folder's record, got: %v", err)
	}
	if !sameState(before, dirState(t, dest)) {
		t.Error("the refused pack changed the lifeboat")
	}
}

// TestPackGoesOnBesideAParentItCannotList: a folder that may be written and not
// listed took a pack before, and still does.
func TestPackGoesOnBesideAParentItCannotList(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root lists every folder")
	}
	repo := packFixture(t)
	parent := filepath.Join(t.TempDir(), "drop")
	if err := os.Mkdir(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })
	t.Setenv("HOME", t.TempDir())

	dest := filepath.Join(parent, "lifeboat")
	for _, pass := range []string{"first", "second"} {
		res, err := Pack(repo, dest, okScan)
		if err != nil {
			t.Fatalf("the %s pack: %v", pass, err)
		}
		if text, data := reportOf(t, res); !strings.Contains(text, "could not be listed") || !strings.Contains(data, "left_aside_unseen") {
			t.Errorf("the %s report does not say the folder could not be listed:\n%s\n%s", pass, text, data)
		}
	}
}

// TestPackNamesAFolderMovedAsideWhileItPlanned: the list is read again after
// the swap.
func TestPackNamesAFolderMovedAsideWhileItPlanned(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	beforeSwap = func() { putFile(t, dest+".abcd-prev-late", "x", "x\n") }
	t.Cleanup(func() { beforeSwap = nil })

	res, err := Pack(repo, dest, okScan)
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	if text, data := reportOf(t, res); !strings.Contains(text, ".abcd-prev-late") || !strings.Contains(data, ".abcd-prev-late") {
		t.Errorf("the report does not name the folder moved aside late:\n%s\n%s", text, data)
	}
}

// TestPackPassesOverAFileNamedLikeAFolderMovedAside: only a folder is one.
func TestPackPassesOverAFileNamedLikeAFolderMovedAside(t *testing.T) {
	repo := packFixture(t)
	t.Setenv("HOME", t.TempDir())
	dest := filepath.Join(t.TempDir(), "boat")
	if err := os.WriteFile(dest+".abcd-prev-notes.txt", []byte("notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Pack(repo, dest, okScan)
	if err != nil {
		t.Fatalf("Pack beside a file: %v", err)
	}
	if len(res.LeftAside) != 0 {
		t.Errorf("left aside = %v, want none", res.LeftAside)
	}
}

// TestPackSaysWhereTheOldFolderIsWhenItCannotPutItBack: by role and ending,
// for the same reason as the refusal above.
func TestPackSaysWhereTheOldFolderIsWhenItCannotPutItBack(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	afterAsideJudged = func(string) { putFile(t, dest, "in-the-way.txt", "x\n") }
	t.Cleanup(func() { afterAsideJudged = nil })

	_, err := Pack(repo, dest, okScan)
	want := "is kept beside it, its name ending in .abcd-prev-"
	if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "rename it to <dest> once nothing stands there") {
		t.Fatalf("want a refusal saying %q and to rename it to <dest> once nothing stands there, got: %v", want, err)
	}
}
