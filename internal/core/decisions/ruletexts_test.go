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
		if _, err := DeclareRuleTexts(root, Meta{RuleTexts: []string{path}}, false); err != nil {
			t.Errorf("%s: %v", path, err)
		}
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
