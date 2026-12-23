package matrix

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
)

// notShown is the part of the reason a try is not reviewed that says why.
const notShown = "a reviewer is not shown"

// putIn writes files into the copy whose clone is at dir.
func putIn(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		putFile(t, dir, name, body)
	}
}

// A verdict on part of a change would stand for a review of it, so a try a
// reviewer cannot be shown whole is in no request and counts in neither what
// was read nor what had no defect found, while the task's other tries are read.
func TestATryAReviewerCannotBeShownWholeIsNotReviewed(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 1)
	c := &reviewerCell{}
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, c.dispatch, func(_ context.Context, key TrialKey, clone string) {
		switch {
		case key.Cell != "local-a":
			write(t, clone, "made.md", "made\n")
		case key.Task == "feature-a":
			write(t, clone, "app.py", "print('partial')\n")
			write(t, clone, "README.md", "read me beside it\n")
		default:
			write(t, clone, "app.py", "print('alone')\n")
		}
	})
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range []string{"feature-a", "feature-b"} {
		a := askedOf(t, r, m, rec, task)
		apart := TrialKey{Task: task, Cell: "local-a", Repeat: 1}
		if len(a.Copies) != 1 || a.Copies[0].Key.Cell != "local-b" {
			t.Errorf("the review of %s asks of %+v; want the other builder's try alone", task, a.Copies)
		}
		if len(a.Apart) != 1 || a.Apart[0].Key != apart || !strings.Contains(a.Apart[0].Reason, notShown) {
			t.Errorf("the review of %s sets apart %+v; want local-a's try, saying why", task, a.Apart)
		}
		if asked := strings.Join(a.Requests, "\n"); strings.Contains(asked, "app.py") || strings.Contains(asked, "read me beside it") {
			t.Errorf("part of the try reached a reviewer of %s:\n%s", task, asked)
		}
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, res)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range f.Builders {
		if b.Cell == "local-a" && (b.Read != 0 || b.NoDefect != 0 || len(b.Unread) != 2 ||
			slices.ContainsFunc(b.Unread, func(n TryNote) bool { return !strings.Contains(n.Reason, notShown) })) {
			t.Errorf("local-a's findings = %+v; want neither try read, each with why", b)
		}
		if b.Cell == "local-b" && b.Read != 2 {
			t.Errorf("local-b's findings = %+v; want both tries read", b)
		}
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	said := strings.Join(rep.Limitations, "\n")
	for _, task := range []string{"feature-a", "feature-b"} {
		if want := "no reviewer was asked about the copy of " + task + " on local-a (repeat 1): it changed app.py, which " + notShown; !strings.Contains(said, want) {
			t.Errorf("the report does not say %q:\n%s", want, said)
		}
	}
}

// Of a run reviewed by hand, a try a reviewer cannot be shown whole is set
// apart and the rest of its task is drawn: source files alone, or beside files
// that are shown, set a try apart, as a seeded copy of it is not scored. The
// project's records and what its ignore rules name are no part of the change.
func TestAReviewDrawnByHandSetsAPartlyShownTryApart(t *testing.T) {
	record := ".abcd/work/decisions/dcn-1-a-record.md"
	r, home, m, rec := seedLabWith(t, map[string]string{".gitignore": "__pycache__/\nnode_modules/\n"}, map[int]map[string]string{
		1: {"feature.go": "package feature // fixed\n", "notes.md": "the feature is fixed\n", "app.py": "print('partial')\n"},
		2: {"app.py": "print('alone')\n"},
		3: {"feature.go": "package feature // fixed\n", record: "a record\n",
			"__pycache__/app.pyc": "\x00compiled", "node_modules/pkg/package.json": "{\"installed\": true}\n"},
	})
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v; want the task drawn without the tries it cannot show", err)
	}
	a := askedOf(t, r, m, rec, "feature-a")
	whole := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 3}
	if len(a.Copies) != 1 || a.Copies[0].Key != whole || a.Copies[0].Truth == TruthSeeded {
		t.Fatalf("the review asks of %+v; want the third try alone, and no seeded copy", a.Copies)
	}
	var apart []int
	for _, c := range a.Apart {
		if strings.Contains(c.Reason, notShown) {
			apart = append(apart, c.Key.Repeat)
		}
	}
	slices.Sort(apart)
	if !slices.Equal(apart, []int{1, 2}) {
		t.Errorf("the draw sets apart %+v; want the first two tries, saying why", a.Apart)
	}
	if !strings.Contains(a.Requests[0], "feature.go") || strings.Contains(a.Requests[0], "installed") {
		t.Errorf("the request is not the change alone:\n%s", a.Requests[0])
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	partly := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 1}
	raw, err := proc.ReadState(seedRel(rec.RunID, "feature-a", partly))
	if err != nil {
		t.Fatal(err)
	}
	if s, err := readSeed(raw, rec.RunID, "feature-a", partly); err != nil || s.Seeded || !strings.Contains(s.Reason, notShown) {
		t.Errorf("the partly shown try's seed = %+v, %v; want it unseeded, saying why", s, err)
	}
	if _, err := os.Stat(filepath.Join(r.Root(), "app.py")); err == nil {
		t.Error("the draw wrote into the checkout")
	}
}

// What the frozen commit holds and the copy left as it was is no change,
// whatever a review could make of it: a file over its size limit, and one a
// checkout rewrote the line endings of. The same file over the limit edited,
// at its own size, is a change a reviewer cannot be shown.
func TestAFileTheCopyLeftAloneIsNoChange(t *testing.T) {
	image := "\x00" + strings.Repeat("a", maxReviewFileBytes)
	r, home, m, rec := seedLabWith(t, map[string]string{
		".gitattributes": "*.py text eol=crlf\n",
		"docs/logo.png":  image,
		"big.py":         strings.Repeat("x = 1\n", maxReviewFileBytes/6+1),
		"tool.py":        "x = 1\n",
	}, map[int]map[string]string{
		1: {"feature.go": "package feature // fixed\n", "notes.md": "the feature is fixed\n"},
		2: {"feature.go": "package feature // fixed\n", "docs/logo.png": image[:len(image)-1] + "b"},
		3: {"notes.md": "not fixed yet\n"},
	})
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	a := askedOf(t, r, m, rec, "feature-a")
	var asked []string
	for _, c := range a.Copies {
		asked = append(asked, fmt.Sprintf("%d %s", c.Key.Repeat, c.Truth))
	}
	slices.Sort(asked)
	// The first is seeded beside itself.
	want := []string{"1 " + string(TruthPassing), "1 " + string(TruthSeeded), "3 " + string(TruthFailing)}
	slices.Sort(want)
	if !slices.Equal(asked, want) {
		t.Errorf("the review asks of %v, apart %+v; want the first copy, its seeded one and the third", asked, a.Apart)
	}
	if len(a.Apart) != 1 || a.Apart[0].Key.Repeat != 2 || !strings.Contains(a.Apart[0].Reason, notShown) {
		t.Errorf("the draw sets apart %+v; want the second copy alone, which edited the file over the limit", a.Apart)
	}
}

// drawnByHand draws feature-a's review of a seeded-lab run whose first copy
// changed as edits say, over a commit holding files, and reads the report.
func drawnByHand(t *testing.T, files, edits map[string]string) (reviewAsked, string) {
	t.Helper()
	other := map[string]string{"notes.md": "not fixed yet\n"}
	r, home, m, rec := seedLabWith(t, files, map[int]map[string]string{1: edits, 2: other, 3: other})
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v; want the task drawn", err)
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	return askedOf(t, r, m, rec, "feature-a"), strings.Join(rep.Limitations, "\n")
}

// apartReason is why the first copy was set apart, "" where it was not.
func apartReason(a reviewAsked) string {
	for _, c := range a.Apart {
		if c.Key.Repeat == 1 {
			return c.Reason
		}
	}
	return ""
}

// The project's records are those under .abcd at the tree's root: a folder of
// that name further down is the builder's own code.
func TestOnlyTheRootRecordsFolderIsNoPartOfAChange(t *testing.T) {
	a, _ := drawnByHand(t, nil, map[string]string{"feature.go": "package feature // fixed\n", "pkg/.abcd/impl.py": "x = 1\n"})
	if why := apartReason(a); !strings.Contains(why, "it changed pkg/.abcd/impl.py, which "+notShown) {
		t.Errorf("the copy is set apart for %q; want the file under a nested .abcd, which no reviewer is shown", why)
	}
}

// A folder named agents or evals is one no review carries, and the reason names
// the file.
func TestAFileNoReviewCarriesIsNamed(t *testing.T) {
	a, _ := drawnByHand(t, nil, map[string]string{"feature.go": "package feature // fixed\n", "internal/agents/x.go": "package agents\n"})
	want := "it changed internal/agents/x.go, which " + notShown + ": a review carries no such file"
	if why := apartReason(a); why != want {
		t.Errorf("the copy is set apart for %q; want %q", why, want)
	}
}

// A copy that changed only the records and what the ignore rules name leaves a
// reviewer nothing to read: it is set apart, and the task is still drawn.
func TestACopyWithNothingToShowIsSetApart(t *testing.T) {
	a, _ := drawnByHand(t, map[string]string{".gitignore": "__pycache__/\n"},
		map[string]string{".abcd/work/decisions/dcn-1-a-record.md": "a record\n", "__pycache__/a.pyc": "\x00compiled"})
	if why := apartReason(a); !strings.Contains(why, "it changed nothing a reviewer is shown") {
		t.Errorf("the copy is set apart for %q; want that it changed nothing a reviewer is shown", why)
	}
}

// A copy hidden tests score runs whole, so what its reviewer was not shown for
// the ignore rules is counted and the report says it, without setting it apart.
func TestIgnoredPathsOfACopyHiddenTestsScoreAreCounted(t *testing.T) {
	a, limits := drawnByHand(t, map[string]string{".gitignore": "lib/\n"},
		map[string]string{"feature.go": "package feature // fixed\n", "notes.md": "fixed\n", "web/lib/api.go": "package lib\n"})
	if len(a.Apart) != 0 {
		t.Errorf("the review sets apart %+v; want the copy read", a.Apart)
	}
	want := "the reviewers of the copy of feature-a on host-big (repeat 1) were not shown 1 path(s) the frozen commit's ignore rules name"
	if !strings.Contains(limits, want) {
		t.Errorf("the report does not say %q:\n%s", want, limits)
	}
}

// The copy's own git settings are shown to no reviewer, so they decide nothing
// about what it changed: line endings the commit's attributes do not ask for
// are its own edit.
func TestTheCopysOwnGitSettingsHideNoChange(t *testing.T) {
	config := "[core]\n\trepositoryformatversion = 0\n\tbare = false\n\tautocrlf = true\n"
	a, _ := drawnByHand(t, map[string]string{"tool.py": "x = 1\n"},
		map[string]string{"feature.go": "package feature // fixed\n", "tool.py": "x = 1\r\n", ".git/config": config})
	if why := apartReason(a); !strings.Contains(why, "it changed tool.py, which "+notShown) {
		t.Errorf("the copy is set apart for %q; want the file it rewrote, which no reviewer is shown", why)
	}
}
