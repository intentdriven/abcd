package ahoy

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestALineCoversAsGitReadsIt: whether the lines of a .gitignore still ignore
// what one line did is judged as git judges it: a later ! line cannot bring a
// file back from a folder that is itself ignored, can from one whose contents
// alone are, and a pattern anchored at the root says nothing of deeper ones.
func TestALineCoversAsGitReadsIt(t *testing.T) {
	cases := []struct {
		line    string
		lines   []string
		covered bool
	}{
		{"/.abcd/", []string{"/.abcd/", "!.env.example"}, true},
		{"/.abcd/", []string{"/.abcd/*"}, true},
		{"/.abcd/", []string{"/.abcd/*", "!/.abcd/work/"}, false},
		{"/.abcd/", []string{"/.abcd/*", "!.env.example"}, false},
		{"/.abcd/", []string{"/.abcd/*", "!/docs/x"}, true},
		{"/.abcd/", []string{"/.abcd/", "!/.abcd/"}, false},
		{"/.abcd/", []string{"/.abcd/", "!*/"}, false},
		{"/.abcd/", []string{"!/.abcd/work/", "/.abcd/*"}, true},
		{"notes/", []string{"notes/", "!notes/keep/"}, true},
		{"notes/", []string{"/notes/"}, false},
		{"/notes/", []string{"notes/"}, true},
		{"notes", []string{"notes/"}, false},
		{"*.log", []string{"*.log", "!keep.log"}, false},
		{".abcd/.work.local/", []string{"/.abcd/"}, true},
		{".abcd/work/drafts/", []string{"/.abcd/"}, true},
	}
	for _, c := range cases {
		if got := len(droppedPatterns([]string{c.line}, c.lines)) == 0; got != c.covered {
			t.Errorf("%s under %q: covered = %v, want %v", c.line, c.lines, got, c.covered)
		}
	}
}

// installPublic is one setup run of repo with public visibility, approving
// every change.
func installPublic(t *testing.T, repo *gittest.Repo) InstallResult {
	t.Helper()
	yes := true
	res, err := Install(repo.Root(), InstallOptions{
		Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
		ValueOverrides: map[string]string{"visibility": "public"},
	}, RefusingPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// TestThePersonsOwnLineDoesNotNarrowTheBlock: a block that lists no local tier
// line because the person's own /.abcd/ covers it is not a narrow one, so the
// full line is there when the person takes theirs away.
func TestThePersonsOwnLineDoesNotNarrowTheBlock(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", "/.abcd/\n")
	forceAdd(t, repo, ".abcd/docs-lint.json", "{}\n")
	repo.Git("commit", "-q", "-m", "settings")
	installPublic(t, repo)
	installPublic(t, repo)
	raw, err := os.ReadFile(filepath.Join(repo.Root(), ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	repo.Write(".gitignore", strings.Replace(string(raw), "/.abcd/\n", "", 1))
	installPublic(t, repo)
	wantBlock(t, repo, "/.abcd/", "/memory/")
}

// TestOnlyBothLinesMakeABlockNarrow: with the local tier's line kept outside
// and no record tracked, the full line is written.
func TestOnlyBothLinesMakeABlockNarrow(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", ".abcd/.work.local/\n"+gitignoreBegin+"\n/memory/\n"+gitignoreEnd+"\n")
	forceAdd(t, repo, ".abcd/docs-lint.json", "{}\n")
	plan := planIgnoreBlock(repo.Root(), "public", "public")
	if !slices.Contains(plan.entries, "/.abcd/") {
		t.Errorf("entries = %v, want the full line", plan.entries)
	}
}

// TestALineThatCoversNeedsNoQuestion: the person's /.abcd/ line keeps the
// folder out whatever ! line stands beside it, so nothing is to be asked.
func TestALineThatCoversNeedsNoQuestion(t *testing.T) {
	repo := ignoreBlockRepo(t, "/.abcd/\n!.env.example\n", "/.abcd/", "/memory/")
	if plan := planIgnoreBlock(repo.Root(), "public", "public"); plan.replace != nil {
		t.Errorf("a question is owed where nothing would change: %+v", plan)
	}
}

// TestAReIncludedFolderIsAskedAboutAndReported: under the person's /.abcd/*
// with a folder re-included, a yes uncovers files, so the question and the
// report name the line and say nothing of records that stay out.
func TestAReIncludedFolderIsAskedAboutAndReported(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Commit("first")
	installPublic(t, repo)
	raw, err := os.ReadFile(filepath.Join(repo.Root(), ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	repo.Write(".gitignore", "/.abcd/*\n!/.abcd/work/\n"+string(raw))
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	p := &ignorePrompter{terminal: true, replace: true}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 || !strings.Contains(p.lineAsked[0], "in place of /.abcd/.") {
		t.Fatalf("the question does not name the line: %q", p.lineAsked)
	}
	if strings.Contains(p.lineAsked[0], "each new record then shows") {
		t.Errorf("the question says new records show: %q", p.lineAsked[0])
	}
	if !slices.ContainsFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, "git no longer ignores /.abcd/")
	}) {
		t.Errorf("the report does not name the line: %q", res.Report.Done)
	}
}

// TestADroppedLineIsNamedUnlessGitStillIgnoresIt: a line taken from a narrow
// block is named where the person's own lines ignore less than it did, and not
// where they ignore as much.
func TestADroppedLineIsNamedUnlessGitStillIgnoresIt(t *testing.T) {
	for outside, named := range map[string]bool{
		"/notes/\n":              true,
		"notes/\n!notes/keep/\n": false,
	} {
		t.Run(outside, func(t *testing.T) {
			setupHermetic(t)
			repo := gittest.NewRepo(t)
			repo.Write(trackedRecord, "# A finding\n")
			repo.Commit("record")
			installPublic(t, repo)
			repo.Write(".gitignore", outside+gitignoreBegin+"\n.abcd/.work.local/\n/memory/\nnotes/\n"+gitignoreEnd+"\n")
			res := installPublic(t, repo)
			if got := slices.ContainsFunc(res.Report.Done, func(line string) bool {
				return strings.Contains(line, "git no longer ignores notes/")
			}); got != named {
				t.Errorf("named = %v, want %v: %q", got, named, res.Report.Done)
			}
		})
	}
}

// TestAHeldBlockWithIndentedLinesSettles: a line that starts with a space or a
// tab is read one way, so a block written as planned is not reported as drift.
func TestAHeldBlockWithIndentedLinesSettles(t *testing.T) {
	repo := ignoreBlockRepo(t, "", "/.abcd/", "  notes/", "  # a note", "\t", "/memory/")
	if _, err := applyVisibilityBlock(repo.Root(), "public"); err != nil {
		t.Fatal(err)
	}
	if gitignoreBlockDrifts(repo.Root(), "public") {
		t.Error("drift reported straight after the block was written")
	}
}

// TestADroppedReInclusionIsNamed: a ! line a rewrite takes from the block is
// named in the report.
func TestADroppedReInclusionIsNamed(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Commit("first")
	installPublic(t, repo)
	repo.Write(".gitignore", gitignoreBegin+"\n/.abcd/*\n!/.abcd/docs-lint.json\n/memory/\n"+gitignoreEnd+"\n")
	res := installPublic(t, repo)
	if !slices.ContainsFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, "!/.abcd/docs-lint.json")
	}) {
		t.Errorf("the report does not name the line: %q", res.Report.Done)
	}
}

// TestAYesWithNothingLeftToReplaceNeedsYou: where git stops answering between
// the question and the write, the report says the line was not replaced.
func TestAYesWithNothingLeftToReplaceNeedsYou(t *testing.T) {
	repo := publicRepo(t)
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	p := &ignorePrompter{terminal: true, replace: true,
		onLine: func() { repo.Write(".git/index", "corrupt") }}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times", len(p.lineAsked))
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
	if !slices.ContainsFunc(res.Report.NeedsYou, func(s ReportStep) bool {
		return strings.Contains(s.Why, "you said yes")
	}) {
		t.Errorf("the report does not say the yes came to nothing: %+v", res.Report)
	}
}
