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

	_, err := Pack(repo, dest, okScan)
	if err == nil || !strings.Contains(err.Error(), name) {
		t.Fatalf("want a refusal naming %s, got: %v", name, err)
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
}
