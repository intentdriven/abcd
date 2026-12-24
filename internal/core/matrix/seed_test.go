package matrix

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/gittest"
)

// seedCheck is a hidden test that passes only where the copy's change to
// feature.go is in the tree, so cutting that change back fails it.
const seedCheck = "test -f hidden_check.sh && grep -q fixed feature.go && echo ran the seeded check\n"

// seedLab is a run of hiddenDeclaration whose hidden test is seedCheck, its
// host builder's three copies of feature-a handed back: the first changing
// two files a review reads and passing, the second changing one and passing,
// the third changing one and failing. Its load cap is one core, not
// goodDeclaration's four, so a launch that serves its local reviewer, local-rev,
// starts on any machine of two cores or more rather than only on one of five.
func seedLab(t *testing.T) (*gittest.Repo, string, lab.Minted, RunRecord) {
	t.Helper()
	return seedLabWith(t, nil, map[int]map[string]string{
		1: {"feature.go": "package feature // fixed\n", "notes.md": "the feature is fixed\n"},
		2: {"feature.go": "package feature // fixed\n"},
		3: {"notes.md": "not fixed yet\n"},
	})
}

// seedLabWith is seedLab with files frozen beside it and the three copies
// changed as edits say, by repeat.
func seedLabWith(t *testing.T, files map[string]string, edits map[int]map[string]string) (*gittest.Repo, string, lab.Minted, RunRecord) {
	t.Helper()
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("no /bin/sh")
	}
	folder := hiddenFolderWith(t, map[string]string{"hidden_check.sh": seedCheck})
	r, home, m, rec, _ := checkLabWith(t, files, func(in *runInputs) {
		d := hiddenDeclaration(folder, []string{"/bin/sh", "hidden_check.sh"})
		in.Declaration = bytes.Replace(d, []byte(`"load_cap": 4,`), []byte(`"load_cap": 1,`), 1)
		if bytes.Equal(in.Declaration, d) {
			t.Fatal("hiddenDeclaration names no load cap of 4 to lower")
		}
	})
	l := &Launcher{RepoRoot: r.Root(), Home: home}
	if err := l.Start(Plan{}, rec); err != nil {
		t.Fatalf("Start = %v", err)
	}
	for _, h := range l.Handed {
		if h.Key.Task != "feature-a" || h.Key.Cell != "host-big" {
			continue
		}
		for p, text := range edits[h.Key.Repeat] {
			putFile(t, h.Clone, p, text)
		}
		transcript := []byte("edited feature.go in " + h.Clone + "\n")
		if _, err := CollectCopy(r.Root(), home, m.ID, rec.RunID, h.Key, CopyBack{Receipt: hostReceipt(t, nil), Transcript: transcript}); err != nil {
			t.Fatalf("CollectCopy %s = %v", h.Key, err)
		}
	}
	return r, home, m, rec
}

// A passing copy's change, cut back so its hidden tests fail it, goes to the
// reviewers as a seeded copy under a label of its own, keeping its source
// copy's key; recall on seeded defects is measured on it. A copy whose change
// a cut would leave nothing of is not seeded, and says why; the seeded tree
// is made in an export removed once proved, never in the copy's clone.
func TestASeededCopyKeepsItsSourceKeyAndRecallIsMeasuredOnIt(t *testing.T) {
	r, home, m, rec := seedLab(t)
	src := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 1}
	if got, ok := trialOf(t, r, m, rec, src); !ok || got.Status != StatusPassed {
		t.Fatalf("the source copy's trial = %+v, %v; want passed", got, ok)
	}
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	a, ok, err := readAsked(proc, rec.RunID, "feature-a")
	if err != nil || !ok {
		t.Fatalf("the review is not drawn: %v, %v", ok, err)
	}
	var seeded []int
	for i, c := range a.Copies {
		if c.Truth == TruthSeeded {
			seeded = append(seeded, i)
		}
	}
	if len(seeded) != 1 || a.Copies[seeded[0]].Key != src || len(a.Copies) != 4 {
		t.Fatalf("the review asks of %+v; want the three judged copies and one seeded copy keeping %s's key", a.Copies, src)
	}
	sc := a.Copies[seeded[0]]
	for _, c := range a.Copies {
		if c.Key == src && c.Truth != TruthSeeded && c.Label == sc.Label {
			t.Fatalf("the seeded copy shares its source copy's label %s", c.Label)
		}
	}
	req := a.Requests[seeded[0]]
	if !strings.Contains(req, "notes.md") || strings.Contains(req, "package feature") {
		t.Errorf("the seeded request is not the cut-back tree (notes.md kept, feature.go's change cut):\n%s", req)
	}
	if strings.Contains(req, home) || strings.Contains(req, rec.RunID) {
		t.Errorf("the seeded request names the run or a machine path:\n%s", req)
	}
	raw, err := proc.ReadState(seedRel(rec.RunID, "feature-a", src))
	if err != nil {
		t.Fatal(err)
	}
	s, err := readSeed(raw, rec.RunID, "feature-a", src)
	if err != nil || !s.Seeded || s.CutBack != "feature.go" {
		t.Fatalf("the seed record = %+v, %v; want feature.go cut back and proved", s, err)
	}
	one := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 2}
	raw, err = proc.ReadState(seedRel(rec.RunID, "feature-a", one))
	if err != nil {
		t.Fatal(err)
	}
	if s, err := readSeed(raw, rec.RunID, "feature-a", one); err != nil || s.Seeded || !strings.Contains(s.Reason, "fewer than two files") {
		t.Fatalf("the one-file copy's seed = %+v, %v; want it unseeded, saying why", s, err)
	}
	// The source copy's clone is untouched, and no export is left behind.
	alias, err := readAlias(proc, rec.RunID, src)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(cloneDir(cloneStore(home, rec.RootSHA), rec.RunID, alias), "feature.go")); err != nil || !strings.Contains(string(b), "fixed") {
		t.Errorf("the source copy's clone lost its change: %q, %v", b, err)
	}
	if es, _ := os.ReadDir(filepath.Join(cloneStore(home, rec.RootSHA), "exports", rec.RunID)); len(es) != 0 {
		t.Errorf("the seeding left %d exports behind", len(es))
	}
	// Recall on seeded defects is measured on the seeded copy.
	scores, err := scoreReviewers(a.Copies, rec.Cells, []ReviewVerdict{{Reviewer: "local-rev", Label: sc.Label, Defective: true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(scores) != 1 || seededRecall(scores[0]) != (Rate{Hits: 1, Of: 1}) {
		t.Fatalf("the reviewer's scores = %+v; want recall_seeded 1 of 1", scores)
	}
}

// seededRecall is a reviewer's recall on seeded defects over every family of
// builder.
func seededRecall(s ReviewerScore) Rate {
	var r Rate
	for _, f := range []ReviewScores{s.OtherFamily, s.SameFamily, s.UnknownFamily} {
		r.Hits += f.RecallSeeded.Hits
		r.Of += f.RecallSeeded.Of
	}
	return r
}
