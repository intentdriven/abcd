package decisions

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// ruletexts_test.go: a rule text named by a path that is a symbolic link is
// judged by where the link leads; and git's answer on a named text is changed,
// unchanged or none at all.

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

const whoMay = "docs/who-may.md"

// reword changes the text at whoMay and commits it.
func reword(t *testing.T, root string) {
	t.Helper()
	put(t, root, whoMay, "The facilitator approves the act.\n")
	git(t, root, "commit", "-q", "-a", "-m", "reword")
}

// untoldRepos are checkouts where git cannot say whether a committed rewording
// of whoMay is one this branch made, each with why.
func untoldRepos() map[string]struct {
	make func(t *testing.T) string
	why  error
} {
	type repo = struct {
		make func(t *testing.T) string
		why  error
	}
	return map[string]repo{
		"no default branch": {why: ErrNoDefaultBranch, make: func(t *testing.T) string {
			root := linkRepo(t, nil)
			reword(t, root)
			git(t, root, "branch", "-q", "-m", "main", "base")
			return root
		}},
		"an unrelated history": {why: ErrNoCommonCommit, make: func(t *testing.T) string {
			root := linkRepo(t, nil)
			put(t, root, whoMay, "The facilitator approves the act.\n")
			git(t, root, "checkout", "-q", "--orphan", "lone")
			git(t, root, "add", "-A")
			git(t, root, "commit", "-q", "-m", "reword")
			return root
		}},
		"a shallow clone": {why: ErrNoCommonCommit, make: func(t *testing.T) string {
			src := linkRepo(t, nil)
			reword(t, src)
			git(t, src, "checkout", "-q", "main")
			put(t, src, "docs/later.md", "Later work.\n")
			git(t, src, "add", "-A")
			git(t, src, "commit", "-q", "-m", "later")
			root := filepath.Join(t.TempDir(), "shallow")
			git(t, src, "clone", "-q", "--depth", "1", "--no-single-branch", "file://"+filepath.ToSlash(src), root)
			git(t, root, "checkout", "-q", "work")
			return root
		}},
		"an unread comparison": {why: ErrChangeUnread, make: func(t *testing.T) string {
			root := linkRepo(t, nil)
			reword(t, root)
			tree := strings.TrimSpace(git(t, root, "rev-parse", "main^{tree}"))
			if err := os.Remove(filepath.Join(root, ".git", "objects", tree[:2], tree[2:])); err != nil {
				t.Fatal(err)
			}
			return root
		}},
	}
}

// refusal is err as a refusal about named texts, of the kind want.
func refusal(t *testing.T, err, want error) *TextRefusal {
	t.Helper()
	var r *TextRefusal
	if !errors.Is(err, want) || !errors.As(err, &r) {
		t.Fatalf("got %v, want %v", err, want)
	}
	return r
}

func toldOf(t *testing.T, r *TextRefusal, why error, untold ...string) {
	t.Helper()
	if !slices.Equal(r.Untold, untold) || !errors.Is(r.Cause, why) {
		t.Errorf("untold %q because %v, want %q because %v", r.Untold, r.Cause, untold, why)
	}
}

// Where git cannot say, a text is neither edited nor left: a held decision is
// not recorded, and another is told which of the answers it got.
func TestRuleTextThatGitCannotAnswerFor(t *testing.T) {
	for name, c := range untoldRepos() {
		t.Run(name, func(t *testing.T) {
			root := c.make(t)
			_, err := declare(root, linkIssue, HeldForFacilitator, whoMay)
			toldOf(t, refusal(t, err, ErrRuleTextHeldUntold), c.why, whoMay)

			_, err = declare(root, "", "", whoMay)
			toldOf(t, refusal(t, err, ErrRuleIssueNeeded), c.why, whoMay)
			if marked(t, root, whoMay) {
				t.Error("with an issue named: marked edited")
			}
			// What the working tree shows as changed needs no comparison.
			put(t, root, whoMay, "Anyone approves the act.\n")
			if !marked(t, root, whoMay) {
				t.Error("uncommitted: not marked edited")
			}
			_, err = declare(root, linkIssue, HeldForFacilitator, whoMay)
			refusal(t, err, ErrRuleTextHeld)
		})
	}
}

// A file git ignores has no history to compare, on a held decision and on
// another.
func TestRuleTextThatGitIgnores(t *testing.T) {
	root := linkRepo(t, nil)
	put(t, root, ".gitignore", "ign/\n*.local.md\n")
	put(t, root, "ign/x.md", "An ignored text.\n")
	put(t, root, "docs/mine.local.md", "Another.\n")
	for _, path := range []string{"ign/x.md", "docs/mine.local.md"} {
		_, err := unasked(root, HeldForFacilitator, path)
		toldOf(t, refusal(t, err, ErrRuleTextHeldUntold), ErrTextIgnored, path)
		_, err = declare(root, "", "", path)
		toldOf(t, refusal(t, err, ErrRuleIssueNeeded), ErrTextIgnored, path)
	}
	// Beside a text left as it was, each is said as what it is.
	_, err := declare(root, "", "", whoMay, "ign/x.md")
	r := refusal(t, err, ErrRuleIssueNeeded)
	toldOf(t, r, ErrTextIgnored, "ign/x.md")
	if !slices.Equal(r.Paths, []string{whoMay, "ign/x.md"}) {
		t.Errorf("paths %q", r.Paths)
	}
}

// A removed file is looked for at the branch point, so where that is not known
// the refusal says why.
func TestRuleTextRemovedWithNoBranchPointSaysWhy(t *testing.T) {
	root := linkRepo(t, nil)
	git(t, root, "rm", "-q", "docs/other.md")
	git(t, root, "commit", "-q", "-m", "remove")
	git(t, root, "branch", "-q", "-m", "main", "base")
	_, err := declare(root, linkIssue, "", "docs/other.md")
	if r := refusal(t, err, ErrRuleTextAbsent); !errors.Is(r.Cause, ErrNoDefaultBranch) {
		t.Errorf("cause %v, want %v", r.Cause, ErrNoDefaultBranch)
	}
}

// A detached head, a linked worktree and a checkout that names its default
// branch by origin/HEAD alone answer as any other: unchanged, then changed.
func TestRuleTextAnswerInOtherShapesOfCheckout(t *testing.T) {
	for name, shape := range map[string]func(t *testing.T, root string) string{
		"detached head": func(t *testing.T, root string) string {
			git(t, root, "checkout", "-q", "--detach")
			return root
		},
		"linked worktree": func(t *testing.T, root string) string {
			wt := filepath.Join(t.TempDir(), "wt")
			git(t, root, "worktree", "add", "-q", "-b", "other", wt)
			return wt
		},
		"origin/HEAD alone": func(t *testing.T, root string) string {
			git(t, root, "update-ref", "refs/remotes/origin/line", "main")
			git(t, root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/line")
			git(t, root, "branch", "-q", "-D", "main")
			return root
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := shape(t, linkRepo(t, nil))
			_, err := declare(root, "", "", whoMay)
			toldOf(t, refusal(t, err, ErrRuleIssueNeeded), nil)
			reword(t, root)
			if !marked(t, root, whoMay) {
				t.Error("not marked edited")
			}
		})
	}
}

// The mark Review writes is the one MarkedVerdict answers; a mark of another
// form answers nothing.
func TestMarkedVerdictIsTheVerbsMarkAlone(t *testing.T) {
	root := sharedTierRepo(t)
	at := time.Date(2026, 12, 20, 10, 0, 0, 0, time.FixedZone("elsewhere", 3600))
	for _, verdict := range verdicts() {
		d, err := RecordWith(root, "The facilitator may do the act, "+verdict, Meta{})
		if err != nil {
			t.Fatal(err)
		}
		made, err := Review(root, d.ID, d.Text, verdict, at)
		if err != nil {
			t.Fatal(err)
		}
		if got := made.MarkedVerdict(); got != verdict {
			t.Errorf("Review's mark: got %q, want %q", got, verdict)
		}
	}
	const by, when = "reviewed_by: \"the person\"\n", "reviewed_at: 2026-12-20T10:00:00Z\n"
	for fields, want := range map[string]string{
		by + when:                       VerdictAccepted,
		by + when + "verdict: kept\n":   VerdictKept,
		by:                              "",
		when + "verdict: kept\n":        "",
		"reviewed_by: someone\n" + when: "",
		by + "reviewed_at: 2026-02-30T10:00:00Z\n":      "",
		by + "reviewed_at: 2026-12-20T10:00:00+01:00\n": "",
		by + "reviewed_at: yesterday\n":                 "",
		by + when + "verdict: perhaps\n":                "",
	} {
		rel := RelDir + "/dcn-2612161202217130-a-ruling.md"
		d, err := Parse(rel, []byte("---\nid: dcn-2612161202217130\nslug: a-ruling\ndate: 2026-12-16\n"+fields+"---\n2026-12-16 — A ruling.\n"))
		if err != nil {
			t.Fatal(err)
		}
		if got := d.MarkedVerdict(); got != want {
			t.Errorf("%q: got %q, want %q", fields, got, want)
		}
	}
}

// A file git is told not to look at is never called left as it was, edited or
// not; with the flag off it answers as any other.
func TestRuleTextGitIsToldNotToLookAt(t *testing.T) {
	for _, flag := range []string{"assume-unchanged", "skip-worktree"} {
		t.Run(flag, func(t *testing.T) {
			root := linkRepo(t, nil)
			git(t, root, "update-index", "--"+flag, whoMay)
			for _, edited := range []bool{false, true} {
				if edited {
					put(t, root, whoMay, "Anyone approves the act.\n")
				}
				_, err := declare(root, linkIssue, HeldForFacilitator, whoMay)
				r := refusal(t, err, ErrRuleTextHeldUntold)
				if !slices.Equal(r.Untold, []string{whoMay}) || !strings.Contains(r.Cause.Error(), "not to look") {
					t.Errorf("edited %v: %q %v", edited, r.Untold, r.Cause)
				}
				_, err = declare(root, "", "", whoMay)
				refusal(t, err, ErrRuleIssueNeeded)
			}
			git(t, root, "update-index", "--no-"+flag, whoMay)
			if !marked(t, root, whoMay) {
				t.Error("with the flag off: not marked edited")
			}
		})
	}
}
