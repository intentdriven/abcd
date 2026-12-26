package decisions

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// ruletexts_test.go: a rule text named by a path that is a symbolic link is
// judged by where the link leads.

const linkIssue = "iss-2612111025302103"

// put writes body at rel under root, making its folders.
func put(t *testing.T, root, rel, body string) {
	t.Helper()
	abs := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// link makes rel a link holding target, replacing what stands there.
func link(t *testing.T, root, rel, target string) {
	t.Helper()
	abs := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.Remove(abs); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.FromSlash(target), abs); err != nil {
		t.Fatal(err)
	}
}

// linkRepo is a checkout on a branch off main, which holds two texts, the
// links to them that links names (path to target), and an open issue listing
// each of those links and texts.
func linkRepo(t *testing.T, links map[string]string) string {
	t.Helper()
	root := sharedTierRepo(t)
	put(t, root, "docs/who-may.md", "The person approves the act.\n")
	put(t, root, "docs/other.md", "Another page.\n")
	// Where a folder link can be pointed instead, and a folder below one.
	for _, rel := range []string{"manual/who-may.md", "manual/deep/who-may.md", "books/deep/who-may.md"} {
		put(t, root, rel, "Anyone approves the act.\n")
	}
	list := "docs/who-may.md docs/other.md"
	for rel, target := range links {
		link(t, root, rel, target)
		list += " " + rel
	}
	put(t, root, ".abcd/work/issues/open/"+linkIssue+"-reword.md", "---\nid: \""+linkIssue+"\"\n---\n\nReword "+list+" now.\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "texts")
	git(t, root, "checkout", "-q", "-b", "work")
	return root
}

func declare(root, issue, held string, texts ...string) (Meta, error) {
	return DeclareRuleTexts(root, Meta{RuleTexts: texts, RuleIssue: issue, HeldFor: held}, true)
}

// unasked declares path where no declaration is asked for, so only the path and
// a hold are judged.
func unasked(root, held, path string) (Meta, error) {
	return DeclareRuleTexts(root, Meta{RuleTexts: []string{path}, HeldFor: held}, false)
}

func refusedAs(t *testing.T, root, path string, want error) {
	t.Helper()
	if _, err := declare(root, linkIssue, "", path); !errors.Is(err, want) {
		t.Errorf("%s: got %v, want %v", path, err, want)
	}
}

// marked declares path with the open issue and reports the edited mark.
func marked(t *testing.T, root, path string) bool {
	t.Helper()
	m, err := declare(root, linkIssue, "", path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return m.RuleTextsEdited
}

func TestRuleTextLinkToAFolderIsAFolder(t *testing.T) {
	root := linkRepo(t, map[string]string{"alias.md": "docs", "docs/up.md": ".."})
	refusedAs(t, root, "alias.md", ErrRuleTextFolder)
	refusedAs(t, root, "docs/up.md", ErrRuleTextFolder)
}

func TestRuleTextLinkOutOfTheCheckoutIsOutside(t *testing.T) {
	root := linkRepo(t, nil)
	outside := t.TempDir()
	put(t, outside, "notes.md", "Elsewhere.\n")
	link(t, root, "out.md", filepath.Join(outside, "notes.md"))
	link(t, root, "outfolder.md", outside)
	link(t, root, "git.md", ".git/config")
	link(t, root, "twice.md", "out.md")
	// Out of the checkout and back in again.
	link(t, outside, "back.md", filepath.Join(root, "docs", "who-may.md"))
	link(t, root, "round.md", filepath.Join(outside, "back.md"))
	for _, path := range []string{"out.md", "outfolder.md", "git.md", "twice.md", "round.md"} {
		refusedAs(t, root, path, ErrRuleTextOutside)
	}
}

func TestRuleTextLinkToAFileInsideIsAccepted(t *testing.T) {
	root := linkRepo(t, map[string]string{"alias.md": "docs/who-may.md", "docs/twice.md": "../alias.md"})
	link(t, root, "absolute.md", filepath.Join(root, "docs", "who-may.md"))
	for _, path := range []string{"alias.md", "docs/twice.md", "absolute.md"} {
		if _, err := unasked(root, "", path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	// Folder links: an absolute one, ones spelled through a link at or above
	// the checkout, and a ".." taken where the link before it leads.
	above := t.TempDir()
	link(t, above, "checkout", root)
	link(t, above, "parent", filepath.Dir(root))
	link(t, root, "absfolder", filepath.Join(root, "docs"))
	link(t, root, "viaroot", filepath.Join(above, "checkout", "docs"))
	link(t, root, "viaparent", filepath.Join(above, "parent", filepath.Base(root), "docs"))
	link(t, root, "deep", "manual/deep")
	link(t, root, "up.md", "deep/../who-may.md")
	for _, path := range []string{"absfolder/who-may.md", "viaroot/who-may.md", "viaparent/who-may.md", "up.md"} {
		if _, err := unasked(root, "", path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	if _, err := unasked(filepath.Join(above, "checkout"), "", "absfolder/who-may.md"); err != nil {
		t.Errorf("from a linked checkout: %v", err)
	}
}

// A folder link that leaves the checkout or passes git's folder is refused as
// a link at the name is, though it comes back.
func TestRuleTextFolderLinkThatComesBackIsOutside(t *testing.T) {
	root := linkRepo(t, nil)
	outside := t.TempDir()
	link(t, outside, "docs", filepath.Join(root, "docs"))
	link(t, root, "round", filepath.Join(outside, "docs"))
	link(t, root, ".git/back", "../docs")
	link(t, root, "viagit", ".git/back")
	link(t, root, "dotdot", ".git/../docs")
	link(t, root, "dot.md", ".git/../docs/who-may.md")
	link(t, root, "alias.md", "round/who-may.md")
	for _, path := range []string{"round/who-may.md", "viagit/who-may.md", "dotdot/who-may.md", "dot.md", "alias.md"} {
		refusedAs(t, root, path, ErrRuleTextOutside)
	}
}

func TestRuleTextLinkThatLeadsNowhereIsAbsent(t *testing.T) {
	root := linkRepo(t, map[string]string{
		"gone.md":   "docs/never.md",
		"self.md":   "self.md",
		"first.md":  "second.md",
		"second.md": "first.md",
		"under.md":  "docs/who-may.md/x",
	})
	for _, path := range []string{"gone.md", "self.md", "first.md", "under.md"} {
		refusedAs(t, root, path, ErrRuleTextAbsent)
	}
}

// A link the branch removes is no text: the file it led to is named instead. A
// removed file is a text still, and a removed folder is a folder.
func TestRuleTextLinkOfTheBranchPointOnly(t *testing.T) {
	root := linkRepo(t, map[string]string{"alias.md": "docs/who-may.md"})
	git(t, root, "rm", "-q", "alias.md")
	refusedAs(t, root, "alias.md", ErrRuleTextRemovedLink)
	git(t, root, "rm", "-q", "docs/other.md")
	if !marked(t, root, "docs/other.md") {
		t.Error("a removed file is not marked edited")
	}
	git(t, root, "rm", "-q", "docs/who-may.md")
	refusedAs(t, root, "docs", ErrRuleTextFolder)
}

// The edited mark is for the words at the end of the link: a change to them
// counts, a change to the link alone does not.
func TestRuleTextLinkIsEditedWhenItsFileIs(t *testing.T) {
	links := map[string]string{"alias.md": "docs/who-may.md"}

	root := linkRepo(t, links)
	if marked(t, root, "alias.md") {
		t.Error("an untouched link is marked edited")
	}
	put(t, root, "docs/who-may.md", "The facilitator approves the act.\n")
	if !marked(t, root, "alias.md") {
		t.Error("uncommitted target: not marked edited")
	}
	git(t, root, "commit", "-q", "-a", "-m", "reword")
	if !marked(t, root, "alias.md") {
		t.Error("committed target: not marked edited")
	}

	root = linkRepo(t, links)
	link(t, root, "alias.md", "docs/other.md")
	if marked(t, root, "alias.md") {
		t.Error("uncommitted retarget: marked edited")
	}
	if _, err := declare(root, "", "", "alias.md"); !errors.Is(err, ErrRuleIssueNeeded) {
		t.Errorf("retarget with no issue: %v", err)
	}
	git(t, root, "commit", "-q", "-a", "-m", "retarget")
	if marked(t, root, "alias.md") {
		t.Error("committed retarget: marked edited")
	}
}

// A file under a linked folder is judged by the file it is.
func TestRuleTextUnderALinkedFolderIsEditedWhenItsFileIs(t *testing.T) {
	root := linkRepo(t, map[string]string{"pages": "docs"})
	put(t, root, "docs/who-may.md", "The facilitator approves the act.\n")
	if !marked(t, root, "pages/who-may.md") {
		t.Error("not marked edited")
	}
}

// A held decision is refused when anything read at the named path changed: the
// file, the name, or a link between them.
func TestRuleTextLinkOfAHeldDecision(t *testing.T) {
	links := map[string]string{"alias.md": "middle.md", "middle.md": "docs/who-may.md"}
	for name, change := range map[string]func(root string){
		"untouched": nil,
		"file": func(root string) {
			put(t, root, "docs/who-may.md", "The facilitator approves the act.\n")
		},
		"named link":  func(root string) { link(t, root, "alias.md", "docs/other.md") },
		"middle link": func(root string) { link(t, root, "middle.md", "docs/other.md") },
	} {
		t.Run(name, func(t *testing.T) {
			root := linkRepo(t, links)
			if change != nil {
				change(root)
			}
			_, err := declare(root, linkIssue, HeldForFacilitator, "alias.md")
			switch {
			case change == nil && err != nil:
				t.Errorf("got %v", err)
			case change != nil && !errors.Is(err, ErrRuleTextHeld):
				t.Errorf("got %v, want %v", err, ErrRuleTextHeld)
			}
		})
	}
}

// A link among the folders is on the way too: pointing it elsewhere changes
// what is read at the name, which a held decision may not do.
func TestRuleTextFolderLinkOfAHeldDecision(t *testing.T) {
	for _, c := range []struct {
		name, path, retarget string
		commit               bool
		links                map[string]string
	}{
		{name: "untouched", path: "pages/who-may.md",
			links: map[string]string{"pages": "docs"}},
		{name: "above the file", path: "pages/who-may.md", retarget: "pages",
			links: map[string]string{"pages": "docs"}},
		{name: "committed", path: "pages/who-may.md", retarget: "pages", commit: true,
			links: map[string]string{"pages": "docs"}},
		{name: "further up", path: "shelf/deep/who-may.md", retarget: "shelf",
			links: map[string]string{"shelf": "books"}},
		{name: "later in a chain", path: "alias.md", retarget: "pages",
			links: map[string]string{"alias.md": "pages/who-may.md", "pages": "docs"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := linkRepo(t, c.links)
			if c.retarget != "" {
				link(t, root, c.retarget, "manual")
			}
			if c.commit {
				git(t, root, "commit", "-q", "-a", "-m", "retarget")
			}
			_, err := unasked(root, HeldForFacilitator, c.path)
			switch {
			case c.retarget == "" && err != nil:
				t.Errorf("got %v", err)
			case c.retarget != "" && !errors.Is(err, ErrRuleTextHeld):
				t.Errorf("got %v, want %v", err, ErrRuleTextHeld)
			}
		})
	}
}

// Pointing a folder link elsewhere rewords nothing: the file read must differ.
func TestRuleTextUnderARetargetedFolderLinkIsNotEdited(t *testing.T) {
	root := linkRepo(t, map[string]string{"pages": "docs"})
	link(t, root, "pages", "manual")
	edited := func() bool {
		m, err := unasked(root, "", "pages/who-may.md")
		if err != nil {
			t.Fatal(err)
		}
		return m.RuleTextsEdited
	}
	if edited() {
		t.Error("retargeted folder link: marked edited")
	}
	if _, err := declare(root, "", "", "pages/who-may.md"); !errors.Is(err, ErrRuleIssueNeeded) {
		t.Errorf("retarget with no issue: %v", err)
	}
	put(t, root, "manual/who-may.md", "The facilitator approves the act.\n")
	if !edited() {
		t.Error("changed file: not marked edited")
	}
}

// takes skips the test unless the file system finds what is at held under asked
// too, as one that folds letter case or Unicode form does.
func takes(t *testing.T, root, held, asked string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(asked))); err != nil {
		t.Skipf("the file system tells %+q from %+q", asked, held)
	}
}

// absentHeldOrNot wants each path refused as naming no file, on a held decision
// and on another.
func absentHeldOrNot(t *testing.T, root string, paths ...string) {
	t.Helper()
	for _, path := range paths {
		for _, held := range []string{"", HeldForFacilitator} {
			if _, err := unasked(root, held, path); !errors.Is(err, ErrRuleTextAbsent) {
				t.Errorf("%+q (held %q): got %v, want %v", path, held, err, ErrRuleTextAbsent)
			}
		}
	}
}

// Needs a file system that folds letter case. git compares names byte for byte,
// so a path or a link's target spelled otherwise would show no change.
func TestRuleTextNameInAnotherLetterCaseIsAbsent(t *testing.T) {
	root := linkRepo(t, map[string]string{
		"alias.md": "docs/who-may.md",
		"pages":    "docs",
		"shout.md": "docs/WHO-MAY.md",
		"loud.md":  "Docs/who-may.md",
		"over.md":  "PAGES/who-may.md",
	})
	takes(t, root, "docs/who-may.md", "docs/WHO-MAY.md")
	put(t, root, "docs/who-may.md", "The facilitator approves the act.\n")
	put(t, root, "notes/fresh.md", "A new text.\n")
	absentHeldOrNot(t, root, "docs/WHO-MAY.md", "Docs/who-may.md", "ALIAS.md", "PAGES/who-may.md",
		"pages/WHO-MAY.md", "shout.md", "loud.md", "over.md", "Notes/fresh.md", "notes/Fresh.md")
}

// Needs a file system that folds letter case. A rename in case alone, made
// outside git, leaves git's name the one the index holds.
func TestRuleTextNameIsTheIndexsAfterACaseRenameOnDisk(t *testing.T) {
	for _, c := range []struct{ name, from, to, asked string }{
		{"file", "docs/who-may.md", "docs/Who-May.md", "docs/Who-May.md"},
		{"folder", "docs", "Docs", "Docs/who-may.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := linkRepo(t, nil)
			takes(t, root, "docs/who-may.md", "docs/WHO-MAY.md")
			if err := os.Rename(filepath.Join(root, c.from), filepath.Join(root, c.to)); err != nil {
				t.Fatal(err)
			}
			absentHeldOrNot(t, root, c.asked)
			if _, err := unasked(root, "", "docs/who-may.md"); err != nil {
				t.Errorf("git's own spelling: %v", err)
			}
			put(t, root, "docs/who-may.md", "The facilitator approves the act.\n")
			if _, err := unasked(root, HeldForFacilitator, "docs/who-may.md"); !errors.Is(err, ErrRuleTextHeld) {
				t.Errorf("held over a changed text: %v", err)
			}
		})
	}
}

// Needs a file system that takes either Unicode form of an accented name, and
// git's composed names (core.precomposeunicode).
func TestRuleTextNameInAnotherUnicodeFormIsAbsent(t *testing.T) {
	const composed, decomposed = "docs/\u00e9.md", "docs/e\u0301.md"
	root := linkRepo(t, nil)
	put(t, root, composed, "The person approves the act.\n")
	takes(t, root, composed, decomposed)
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "accented")
	absentHeldOrNot(t, root, decomposed)
	if _, err := unasked(root, HeldForFacilitator, composed); !errors.Is(err, ErrRuleTextHeld) {
		t.Errorf("composed: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "docs", "\u00c9.md")); err == nil {
		absentHeldOrNot(t, root, "docs/\u00c9.md")
	}

	// A new file written decomposed is named as git names it.
	put(t, root, "notes/e\u0301.md", "A new text.\n")
	if _, err := unasked(root, "", "notes/\u00e9.md"); err != nil {
		t.Errorf("a new file, composed: %v", err)
	}
	absentHeldOrNot(t, root, "notes/e\u0301.md")

	git(t, root, "rm", "-q", composed)
	absentHeldOrNot(t, root, decomposed)
}

// A file git does not track is named as any other; one inside another
// repository is none of this one's.
func TestRuleTextThatGitDoesNotTrack(t *testing.T) {
	root := linkRepo(t, nil)
	put(t, root, ".gitignore", "ign/\n")
	put(t, root, "notes/deep/fresh.md", "A new text.\n")
	put(t, root, "ign/x.md", "An ignored text.\n")
	put(t, root, "nest/inner.md", "Another repository's.\n")
	git(t, filepath.Join(root, "nest"), "init", "-q")
	for _, path := range []string{"notes/deep/fresh.md", "ign/x.md"} {
		if _, err := unasked(root, "", path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	if _, err := unasked(root, HeldForFacilitator, "notes/deep/fresh.md"); !errors.Is(err, ErrRuleTextHeld) {
		t.Errorf("held over a new text: %v", err)
	}
	refusedAs(t, root, "nest/inner.md", ErrRuleTextAbsent)
}

// Needs a file system that tells letter case apart: two names that differ in it
// are two files there.
func TestRuleTextNamesThatDifferInCaseAreTwoFiles(t *testing.T) {
	root := linkRepo(t, nil)
	if _, err := os.Lstat(filepath.Join(root, "docs", "WHO-MAY.md")); err == nil {
		t.Skip("the file system folds letter case")
	}
	put(t, root, "docs/Who-May.md", "A new text.\n")
	if _, err := unasked(root, "", "docs/Who-May.md"); err != nil {
		t.Error(err)
	}
}
