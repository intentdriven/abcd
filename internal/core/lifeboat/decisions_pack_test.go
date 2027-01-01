package lifeboat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A pack carries the decision records and the frozen decision log verbatim, and
// embark writes them back where they came from.
func TestPackAndEmbarkCarryDecisionRecords(t *testing.T) {
	source := embarkableSourceFixture(t)
	records := map[string]string{
		".abcd/work/decisions/dcn-2609150000000003-the-first.md":  "rescue/decisions/dcn-2609150000000003-the-first.md",
		".abcd/work/decisions/dcn-2609150000000004-the-second.md": "rescue/decisions/dcn-2609150000000004-the-second.md",
		".abcd/work/DECISIONS.md":                                 "rescue/decision-log/DECISIONS.md", // the frozen log
	}
	for rel := range records {
		mustWrite(t, filepath.Join(source, filepath.FromSlash(rel)), []byte("# A decision\n\nKeep "+rel+".\n"))
	}
	mustWrite(t, filepath.Join(source, ".abcd", "work", "decisions", "README.md"), []byte("# Decisions\n"))

	dest := packSource(t, source)
	target := t.TempDir()
	if _, err := EmbarkFrom(dest, target); err != nil {
		t.Fatalf("EmbarkFrom: %v", err)
	}
	for rel, packed := range records {
		want, err := os.ReadFile(filepath.Join(source, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{filepath.Join(dest, filepath.FromSlash(packed)), filepath.Join(target, filepath.FromSlash(rel))} {
			got, err := os.ReadFile(p)
			if err != nil {
				t.Errorf("%s did not travel: %v", rel, err)
			} else if string(got) != string(want) {
				t.Errorf("%s changed on the way: %q", rel, got)
			}
		}
	}
	if _, err := os.Lstat(filepath.Join(dest, "rescue", "decisions", "README.md")); err == nil {
		t.Error("the folder's README is not a record and was packed")
	}
}

// Only a decision record's name, and only the log's, lands from the two decision
// families: a lifeboat cannot steer another file into the work tier.
func TestEmbarkAdmitsOnlyDecisionNames(t *testing.T) {
	for _, rel := range []string{
		"rescue/decisions/README.md",
		"rescue/decisions/notes.txt",
		"rescue/decisions/sub/dcn-1-x.md",
		"rescue/decision-log/CONTEXT.md",
		"rescue/decision-log/sub/DECISIONS.md",
	} {
		_, target, disp, _ := resolveTarget(rel)
		if disp != dispUnmapped || target != "" {
			t.Errorf("resolveTarget(%q) = %q, disposition %v; want unmapped", rel, target, disp)
		}
	}
}

// A decisions folder listed only in part is declared, naming the folder.
func TestPlanDeclaresAPartlyListedDecisionsFolder(t *testing.T) {
	repo := t.TempDir()
	for _, n := range []string{"1-a", "2-b", "3-c"} {
		mustWrite(t, filepath.Join(repo, ".abcd", "work", "decisions", "dcn-"+n+".md"), []byte("# x\n"))
	}
	ctx, err := newSourceContext(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer ctx.Close()
	ctx.listCap = 2
	pb := newPlanBuilder()
	planDecisions(ctx, pb)
	if len(pb.files) != 2 {
		t.Fatalf("packed %d records, want the 2 listed", len(pb.files))
	}
	if len(pb.omissions) != 1 || pb.omissions[0].Path != nativeDecisionsDir {
		t.Errorf("omissions = %+v, want one naming %s", pb.omissions, nativeDecisionsDir)
	}
}

// A copy refused as a duplicate leaves the packed file's source as it was.
func TestCopyRecordKeepsThePackedSource(t *testing.T) {
	repo := t.TempDir()
	mustWrite(t, filepath.Join(repo, "a", "r.md"), []byte("first\n"))
	mustWrite(t, filepath.Join(repo, "b", "r.md"), []byte("second\n"))
	ctx, err := newSourceContext(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer ctx.Close()
	pb := newPlanBuilder()
	pb.copyRecord(ctx, "a/r.md", "docs/r.md")
	pb.copyRecord(ctx, "b/r.md", "docs/r.md")
	if len(pb.files) != 1 || pb.files[0].Source != "a/r.md" {
		t.Errorf("files = %+v, want the one copied from a/r.md", pb.files)
	}
}

// A copy that loses a marker block says so, for a match in it is named by a line
// counted without the block.
func TestCopyRecordMarksAStrippedCopy(t *testing.T) {
	repo := t.TempDir()
	mustWrite(t, filepath.Join(repo, "a", "r.md"), []byte("<!-- BEGIN ABCD -->\nx\n<!-- END ABCD -->\nafter\n"))
	ctx, err := newSourceContext(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer ctx.Close()
	pb := newPlanBuilder()
	pb.copyRecord(ctx, "a/r.md", "docs/r.md")
	if len(pb.files) != 1 || !pb.files[0].Unmarked {
		t.Fatalf("files = %+v, want one marked as stripped", pb.files)
	}
	got := (&MatchError{Total: 1, Matches: []ScanMatch{{Path: "a/r.md", Line: 1, Kind: "k", Unmarked: true}}}).Error()
	if !strings.Contains(got, "a/r.md:1 (k; the line is counted without abcd's marker block)") {
		t.Errorf("refusal = %s", got)
	}
}
