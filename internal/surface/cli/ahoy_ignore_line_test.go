package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
)

// TestAnApprovalAskedOnALineShowsNoControlCharacter: an approval's text can
// carry the repository's own names, so the line it is asked on is made safe.
func TestAnApprovalAskedOnALineShowsNoControlCharacter(t *testing.T) {
	var w bytes.Buffer
	p := &stdinPrompter{r: ask.NewLines(strings.NewReader("n\n")), w: &w, cwd: t.TempDir()}
	p.Confirm("A file named a\x1b[2Jb.\nMake the change?")
	if strings.ContainsRune(w.String(), '\x1b') {
		t.Errorf("a control character is shown: %q", w.String())
	}
}

// TestTheDetailLinesShowNoControlCharacter: the lines --details lists are made
// safe for the terminal.
func TestTheDetailLinesShowNoControlCharacter(t *testing.T) {
	var w bytes.Buffer
	writeDetail(&w, "changed", []string{"a\x1b[2Jb", "plain"})
	if got := w.String(); strings.ContainsRune(got, '\x1b') || !strings.Contains(got, "  changed: plain\n") {
		t.Errorf("the detail lines are %q", got)
	}
}

// TestTheIgnoreLineQuestionOnALineListsTheFiles: asked on a line, where there
// is no ? to type, the question about the /.abcd/ line follows every file a yes
// uncovers.
func TestTheIgnoreLineQuestionOnALineListsTheFiles(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", "# BEGIN ABCD\n/.abcd/\n/memory/\n# END ABCD\n")
	repo.Write(".abcd/config.json", `{"repo": {"visibility": "private"}}`+"\n")
	names := []string{"one", "two", "three", "four", "five"}
	for _, name := range names {
		repo.Write(".abcd/development/"+name+".md", "x\n")
	}
	var w bytes.Buffer
	p := &stdinPrompter{r: ask.NewLines(strings.NewReader("n\n")), w: &w, cwd: repo.Root()}
	p.Confirm("A yes uncovers files.\nReplace the line /.abcd/, so git stops ignoring abcd's records?")
	for _, name := range names {
		if !strings.Contains(w.String(), "  - .abcd/development/"+name+".md\n") {
			t.Errorf("the list lacks %s:\n%s", name, w.String())
		}
	}
}
