package landreview

import (
	"context"
	"fmt"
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
	writeFiles(t, root, map[string]string{"c.txt": "for zorbelfex\n"})
	gitAt(t, root, "add", "-A")
	gitAt(t, root, "commit", "-q", "-m", "more")
	g.Head = gitAt(t, root, "rev-parse", "HEAD")
	// The list is this checkout's own, never committed.
	privateNames(t, root)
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

// An added file is held to the size a touched file is printed at, a shrunken
// one among them.
func TestAnAddedFileIsHeldToThePrintedSize(t *testing.T) {
	shrunk(t)
	root, base, head := changeRepo(t, map[string]string{"docs/long.md": strings.Repeat("standing text\n", printLimit/14+1)},
		map[string]string{"c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Allowed = allButB()
	sc, err := Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("docs/long.md (over %d KB)", printLimit/1024); !strings.Contains(sc.res.clean, want) {
		t.Errorf("the material lacks %q", want)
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
	if strings.Contains(clean, hex) || !strings.Contains(clean, "FILE NOT TOUCHED IN THIS RANGE: docs/a.md") || sc.Redacted() < 1 {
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

// screened is the material of g's screening, which must not be refused.
func screened(t *testing.T, g Given) *Screened {
	t.Helper()
	sc, err := Screen(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

// Names of added files left out that do not fit beside the change give way to a
// count, and the change still goes whole.
func TestNamesOfAddedFilesGiveWayToACount(t *testing.T) {
	standing := map[string]string{}
	for i := range maxNamed {
		standing[fmt.Sprintf("docs/%s-%02d.md", strings.Repeat("long-name", 12), i)] = strings.Repeat("standing text\n", 300)
	}
	root, base, head := changeRepo(t, standing, map[string]string{"c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Allowed = everything()
	g.Limit = screened(t, g).Bytes() + 600
	g.Allowed.Added = allButB().Added
	sc := screened(t, g)
	clean := sc.res.clean
	if !strings.Contains(clean, "20 files the list of parts names are left out") || strings.Contains(clean, "long-name") ||
		!strings.Contains(clean, "+three") || sc.Bytes() > g.Limit {
		t.Errorf("%d bytes of %d:\n%s", sc.Bytes(), g.Limit, clean)
	}
}

// A change that fits only where nothing is said of the listed files left out is
// held, and the reason says that. A path: entry that names only what the change
// touches leaves nothing out, so it takes no room.
func TestAChangeWithNoRoomToSayWhatIsLeftOutIsHeldAsSuch(t *testing.T) {
	root, base, head := changeRepo(t, map[string]string{"docs/large.txt": strings.Repeat("standing text\n", 300)},
		map[string]string{"c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Allowed = everything()
	whole := screened(t, g).Bytes()

	g.Limit = whole
	g.Allowed.Added = func(path string) bool { return path == "c.txt" }
	if sc := screened(t, g); sc.Bytes() != whole || len(sc.InPart()) != 0 {
		t.Errorf("a list that adds nothing took room: %d bytes of %d", sc.Bytes(), whole)
	}

	g.Limit = whole + 10
	g.Allowed.Added = allButB().Added
	r := refusalOf(t, g)
	if kindOf(r) != kindChange || !strings.Contains(r.Msg, "leaves no room") || strings.Contains(r.Msg, "masked") {
		t.Fatalf("refusal (%s) = %s", kindOf(r), r.Msg)
	}
}

// A list's files are read up to a number, and the rest are named by count.
func TestOnlySoManyAddedFilesAreRead(t *testing.T) {
	standing := map[string]string{}
	for i := range maxAddedReads + 3 {
		standing[fmt.Sprintf("docs/%04d.md", i)] = "x\n"
	}
	root, base, head := changeRepo(t, standing, map[string]string{"c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Allowed = everything()
	g.Allowed.Added = allButB().Added
	clean := screened(t, g).res.clean
	last := fmt.Sprintf("docs/%04d.md", maxAddedReads-1)
	for _, want := range []string{"3 further files the list of parts names, not read", "RANGE: " + last} {
		if !strings.Contains(clean, want) {
			t.Errorf("the material lacks %q", want)
		}
	}
	if past := fmt.Sprintf("docs/%04d.md", maxAddedReads); strings.Contains(clean, past) {
		t.Errorf("%s was read", past)
	}
}

// A listing too large to read adds no file and says so.
func TestAListingTooLargeAddsNoFile(t *testing.T) {
	old := maxAddedListing
	t.Cleanup(func() { maxAddedListing = old })
	maxAddedListing = 10
	root, base, head := changeRepo(t, map[string]string{"docs/a.md": "standing words\n"}, map[string]string{"c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Allowed = everything()
	g.Allowed.Added = allButB().Added
	clean := screened(t, g).res.clean
	if !strings.Contains(clean, "listing of files is too large to read") || strings.Contains(clean, "standing words") ||
		!strings.Contains(clean, "+three") {
		t.Errorf("material:\n%s", clean)
	}
}

// Room for the line that the listing is too large is kept too: a change that
// leaves none for it is held for that, not as one the masking grew.
func TestAChangeWithNoRoomToSayTheListingIsTooLargeIsHeldAsSuch(t *testing.T) {
	old := maxAddedListing
	t.Cleanup(func() { maxAddedListing = old })
	maxAddedListing = 10
	root, base, head := changeRepo(t, map[string]string{"docs/a.md": "standing words\n"}, map[string]string{"c.txt": "three\n"})
	g := givenOf(t, root, base, head)
	g.Allowed = everything()
	g.Limit = screened(t, g).Bytes() + 10
	g.Allowed.Added = allButB().Added
	r := refusalOf(t, g)
	if kindOf(r) != kindChange || !strings.Contains(r.Msg, "leaves no room") || strings.Contains(r.Msg, "masked") {
		t.Fatalf("refusal (%s) = %s", kindOf(r), r.Msg)
	}
}

// An added file that keeps the change at home is named as one the list adds,
// not as one the change holds.
func TestAnAddedFileThatKeepsAChangeHomeIsNamedAsSuch(t *testing.T) {
	for name, tc := range map[string]struct{ file, text, want string }{
		"a private name": {"docs/names.md", "for zorbelfex\n", "line 1 of docs/names.md, a file the list of parts adds"},
		"a private name in its name": {"docs/zorbelfex.md", "plain\n",
			"the name of a file the list of parts adds"},
		"a private key": {"docs/key.txt", keyWhole + "\n",
			`private key at line 1 of "docs/key.txt", a file the list of parts adds`},
	} {
		t.Run(name, func(t *testing.T) {
			root, base, head := changeRepo(t, map[string]string{tc.file: tc.text}, map[string]string{"c.txt": "three\n"})
			privateNames(t, root)
			g := givenOf(t, root, base, head)
			g.Allowed = everything()
			g.Allowed.Added = allButB().Added
			r := refusalOf(t, g)
			if kindOf(r) != kindHome || !strings.Contains(r.Msg, tc.want) || strings.Contains(r.Msg, "the change holds") ||
				strings.Contains(r.Msg, "zorbelfex") && tc.file == "docs/zorbelfex.md" {
				t.Fatalf("refusal (%s) = %s", kindOf(r), r.Msg)
			}
		})
	}
}
