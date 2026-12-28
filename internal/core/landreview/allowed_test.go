package landreview

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/testsecret"
)

// What a caller's list lets leave (spc-2612281014127771 step 6).

// allButB allows every changed file but b.txt, and adds the files below docs.
func allButB() *Allowed {
	return &Allowed{
		Changed: func(path string) bool { return path != "b.txt" },
		Added:   func(path string) bool { return strings.HasPrefix(path, "docs/") },
	}
}

func everything() *Allowed {
	return &Allowed{CommitMessages: true, Changed: func(string) bool { return true }}
}

// A changed file the list does not cover refuses the change as a cause in it,
// naming the file, and a rule that keeps it at home still comes first.
func TestAChangedFileTheListDoesNotCoverIsACauseInTheChange(t *testing.T) {
	root, base, head := changeRepo(t, nil, map[string]string{"b.txt": "two\n", "c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Allowed = allButB()
	r := refusalOf(t, g)
	if kindOf(r) != kindChange || !strings.Contains(r.Msg, `"b.txt"`) || !strings.Contains(r.Msg, "leaves out") ||
		strings.Contains(r.Msg, "c.txt") {
		t.Fatalf("refusal (%s) = %s", kindOf(r), r.Msg)
	}
	privateNames(t, root)
	writeFiles(t, root, map[string]string{"c.txt": "for zorbelfex\n"})
	gitAt(t, root, "add", "-A")
	gitAt(t, root, "commit", "-q", "-m", "more")
	g.Head = gitAt(t, root, "rev-parse", "HEAD")
	if r := refusalOf(t, g); kindOf(r) != kindHome {
		t.Fatalf("refusal (%s) = %s", kindOf(r), r.Msg)
	}
}

// Commit messages and parts the caller left out are not sent, and are named in
// a section of the material.
func TestWhatIsLeftOutIsNamed(t *testing.T) {
	root, base, head := changeRepo(t, nil, map[string]string{"c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Context = nil
	g.Allowed = everything()
	g.Allowed.CommitMessages = false
	g.LeftOut = []string{"the lane's brief"}
	sc, err := Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"LEFT OUT BY ABCD", "the lane's brief\n", "the commit messages\n", "+three"} {
		if !strings.Contains(sc.res.clean, want) {
			t.Errorf("the material lacks %q:\n%s", want, sc.res.clean)
		}
	}
	if strings.Contains(sc.res.clean, "COMMIT MESSAGES") {
		t.Errorf("the commit messages were sent:\n%s", sc.res.clean)
	}
}

// An added file's secret is masked, and one that would take the request over
// its limit is left out and named, the changed file going whole.
func TestAnAddedFileIsMaskedAndFitsTheLimitOrIsLeftOut(t *testing.T) {
	hex := testsecret.SyntheticHex(2612281401, 64)
	root, base, head := changeRepo(t, map[string]string{
		"docs/a.md": "I used sk-or-v1-" + hex + " once.\n",
		"docs/b.md": strings.Repeat("a long line of the standing text\n", 200),
	}, map[string]string{"c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Allowed = everything()
	g.Allowed.Added = allButB().Added
	g.Limit = 4000
	sc, err := Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	clean := sc.res.clean
	if strings.Contains(clean, hex) || !strings.Contains(clean, "UNCHANGED FILE docs/a.md") || sc.Redacted() < 1 {
		t.Errorf("the added file is not sent masked (%d masked):\n%s", sc.Redacted(), clean)
	}
	if strings.Contains(clean, "a long line of the standing text") || !strings.Contains(clean, "docs/b.md (") ||
		!strings.Contains(clean, "+three") {
		t.Errorf("the large file is not left out and named:\n%s", clean)
	}
	if n := sc.Bytes(); n > g.Limit {
		t.Errorf("the request is %s bytes, over its limit", strconv.Itoa(n))
	}
}
