package lifeboat

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestPackReplacingNamesWhatItRemoved: asked to replace, the pack goes on and
// names what it removed, including what arrived between the first look and the
// swap.
func TestPackReplacingNamesWhatItRemoved(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	putFile(t, dest, "notes.txt", "mine\n")
	putFile(t, dest, "drafts/a.md", "mine\n")
	beside := siblings(t, dest)

	beforeSwap = func() { putFile(t, dest, "review/late.json", "{}\n") }
	t.Cleanup(func() { beforeSwap = nil })

	res, err := PackReplacing(repo, dest, okScan)
	if err != nil {
		t.Fatalf("PackReplacing: %v", err)
	}
	if want := []string{"drafts/", "notes.txt", "review/"}; !slices.Equal(res.Removed, want) {
		t.Errorf("removed = %v, want %v", res.Removed, want)
	}
	for _, rel := range []string{"notes.txt", "drafts", "review"} {
		if _, serr := os.Stat(filepath.Join(dest, rel)); !os.IsNotExist(serr) {
			t.Errorf("%s is still in the lifeboat: %v", rel, serr)
		}
	}
	if res.KeptAside != "" {
		t.Errorf("kept aside = %q, want nothing", res.KeptAside)
	}
	if got := siblings(t, dest); !slices.Equal(got, beside) {
		t.Errorf("the pack left %v beside the lifeboat, want %v", got, beside)
	}
}

// TestPackKeepsWhatArrivesInTheFolderMovedAside: a file that lands in the old
// lifeboat after it was read, and a file rewritten there, are not deleted: the
// folder stays and the report names it.
func TestPackKeepsWhatArrivesInTheFolderMovedAside(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)

	var aside string
	afterAsideJudged = func(dir string) {
		aside = dir
		putFile(t, dir, "review/late.json", "late\n")
		putFile(t, dir, "coverage.md", "rewritten after the read\n")
	}
	t.Cleanup(func() { afterAsideJudged = nil })

	res, err := Pack(repo, dest, okScan)
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	if res.KeptAside == "" || !strings.Contains(res.Render(), "old folder is kept") {
		t.Errorf("the report does not say the old folder is kept: %+v", res)
	}
	for rel, want := range map[string]string{"review/late.json": "late\n", "coverage.md": "rewritten after the read\n"} {
		got, rerr := os.ReadFile(filepath.Join(aside, filepath.FromSlash(rel)))
		if rerr != nil || string(got) != want {
			t.Errorf("%s was lost: %q %v", rel, got, rerr)
		}
	}
	if _, serr := os.Stat(filepath.Join(aside, ProvenanceName)); !os.IsNotExist(serr) {
		t.Errorf("what had been read was not removed: %v", serr)
	}
	if _, serr := os.Stat(filepath.Join(dest, ProvenanceName)); serr != nil {
		t.Errorf("no new lifeboat: %v", serr)
	}
}

// TestPackRefusesWhatItCannotRead: a folder whose contents cannot be listed is
// not replaced, asked or not.
func TestPackRefusesWhatItCannotRead(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every folder")
	}
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	shut := filepath.Join(dest, "shut")
	putFile(t, dest, "shut/notes.txt", "mine\n")
	if err := os.Chmod(shut, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(shut, 0o755) })

	for name, call := range map[string]func() error{
		"Pack":          func() error { _, err := Pack(repo, dest, okScan); return err },
		"PackReplacing": func() error { _, err := PackReplacing(repo, dest, okScan); return err },
	} {
		err := call()
		var later *LaterWorkError
		if err == nil || errors.As(err, &later) {
			t.Errorf("%s: want a refusal that it cannot tell, got %v", name, err)
		}
	}
	if err := os.Chmod(shut, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(shut, "notes.txt")); err != nil {
		t.Errorf("the file is gone: %v", err)
	}
}
