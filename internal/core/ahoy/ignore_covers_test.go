package ahoy

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestALineCoversAsGitReadsIt: whether the lines of a .gitignore still ignore
// what one line did is said only where it is certain, and each row is put to
// git too: what is said to be covered, git keeps out. file is one the line
// kept out, and lists whether git shows it under lines.
func TestALineCoversAsGitReadsIt(t *testing.T) {
	cases := []struct {
		line          string
		lines         []string
		covered       bool
		file          string
		lists         bool
		nested, folds string
	}{
		{line: "/.abcd/", lines: []string{"/.abcd/", "!.env.example"}, covered: true, file: ".abcd/.env.example"},
		{line: "/.abcd/", lines: []string{"/.abcd/", "!*.log"}, covered: true, file: ".abcd/a.log"},
		{line: "/.abcd/", lines: []string{"!/.abcd/work/", "/.abcd/"}, covered: true, file: ".abcd/work/a.md"},
		{line: "/.abcd/", lines: []string{"/.abcd/*"}, file: ".abcd/a.md"},
		{line: "/.abcd/", lines: []string{"/.abcd/*", "!/.abcd/work/"}, file: ".abcd/work/a.md", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/*", "!.env.example"}, file: ".abcd/.env.example", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/*/"}, file: ".abcd/a.md", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/**/"}, file: ".abcd/a.md", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/", "!/.ABCD/"}, file: ".abcd/a.md", lists: true, folds: "true"},
		{line: "/.abcd/", lines: []string{"/.abcd/", "![!x]abcd/"}, file: ".abcd/a.md", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/", "![[:punct:]]abcd/"}, file: ".abcd/a.md", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/*", `!/\.abcd/development/`}, file: ".abcd/development/a.md", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/*", `!\.abcd/work`}, file: ".abcd/work/a.md", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/*"}, file: ".abcd/a.md", lists: true, nested: "!a.md\n"},
		{line: "/.abcd/", lines: []string{"/.abcd/", "!/.abcd/"}, file: ".abcd/a.md", lists: true},
		{line: "/.abcd/", lines: []string{"/.abcd/", "!*/"}, file: ".abcd/a.md", lists: true},
		{line: "notes/", lines: []string{"notes/", "!notes/keep/"}, covered: true, file: "notes/keep/a.md"},
		{line: "notes/", lines: []string{"/notes/"}, file: "sub/notes/a.md", lists: true},
		{line: "/notes/", lines: []string{"notes/"}, covered: true, file: "notes/a.md"},
		{line: "notes/", lines: []string{"notes/", "!sub/notes/"}, file: "sub/notes/a.md", lists: true},
		{line: "notes/", lines: []string{"notes/", "!sub/no*/"}, file: "sub/notes/a.md", lists: true},
		{line: "notes/", lines: []string{"notes/", "!sub/keep/"}, covered: true, file: "notes/a.md"},
		{line: "notes", lines: []string{"notes/"}, file: "notes", lists: true},
		{line: "config/secrets", lines: []string{"secrets/"}, file: "config/secrets", lists: true},
		{line: "*.log", lines: []string{"*.log", "!keep.log"}, file: "keep.log", lists: true},
		{line: "*.log", lines: []string{"*.log", "!.env.example"}, covered: true, file: "a.log"},
		{line: ".abcd/.work.local/", lines: []string{"/.abcd/"}, covered: true, file: ".abcd/.work.local/a"},
		{line: ".abcd/work/drafts/", lines: []string{"/.abcd/"}, covered: true, file: ".abcd/work/drafts/a.md"},
	}
	for _, c := range cases {
		name := c.line + " under " + strings.Join(c.lines, " ")
		if got := len(droppedPatterns([]string{c.line}, c.lines)) == 0; got != c.covered {
			t.Errorf("%s: covered = %v, want %v", name, got, c.covered)
		}
		repo := gittest.NewRepo(t)
		repo.Git("config", "core.ignorecase", cmp.Or(c.folds, "false"))
		repo.Write(".gitignore", strings.Join(c.lines, "\n")+"\n")
		repo.Write(c.file, "x\n")
		if c.nested != "" {
			repo.Write(".abcd/.gitignore", c.nested)
		}
		listed := strings.Split(repo.Git("ls-files", "--others", "--exclude-standard"), "\n")
		if got := slices.Contains(listed, c.file); got != c.lists {
			t.Errorf("%s: git lists %s = %v, want %v", name, c.file, got, c.lists)
		}
		if c.covered && c.lists {
			t.Errorf("%s: a row says covered where git lists the file", name)
		}
	}
}

// TestAnOutsideLineSparesTheQuestionOnlyForTheFolder: a line outside abcd's
// block spares the question only where it ignores .abcd/ itself and no ! line
// can bring it back.
func TestAnOutsideLineSparesTheQuestionOnlyForTheFolder(t *testing.T) {
	for _, outside := range []string{
		"/.abcd/*\n",
		"/.abcd/*/\n",
		"/.abcd/**/\n",
		"/.abcd/\n!/.ABCD/\n",
		"/.abcd/\n![!x]abcd/\n",
		"/.abcd/\n![[:punct:]]abcd/\n",
		"/.abcd/*\n!/\\.abcd/development/\n",
	} {
		t.Run(outside, func(t *testing.T) {
			repo := ignoreBlockRepo(t, outside, "/.abcd/", "/memory/")
			if plan := planIgnoreBlock(repo.Root(), "public", "public"); plan.replace == nil {
				t.Errorf("the line is not held for its own yes: %+v", plan)
			}
		})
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

// TestOnlyBothLinesMakeABlockNarrow: with no record tracked, a block without
// the full line is a narrow one only where the local tier's line stands in it or
// above it and /memory/ stands in it or outside it. Short of that the full line
// is written.
func TestOnlyBothLinesMakeABlockNarrow(t *testing.T) {
	const tier, memory = ".abcd/.work.local/\n", "/memory/\n"
	for name, c := range map[string]struct {
		file   string
		narrow bool
	}{
		"both in the block":               {fencedBlock(tier + memory), true},
		"tier above, memory in the block": {tier + fencedBlock(memory), true},
		"memory above, tier in the block": {memory + fencedBlock(tier), true},
		"memory below, tier in the block": {fencedBlock(tier) + memory, true},
		"both above":                      {memory + tier + fencedBlock(""), true},
		"tier alone":                      {fencedBlock(tier), false},
		"memory alone":                    {fencedBlock(memory), false},
		"tier below the block":            {fencedBlock(memory) + tier, false},
		"tier above and brought back":     {tier + "!" + tier + fencedBlock(memory), false},
		"memory outside and brought back": {memory + "!" + memory + fencedBlock(tier), false},
		"both outside and no block":       {memory + tier, false},
		"memory at any depth outside":     {"memory/\n" + fencedBlock(tier), false},
	} {
		t.Run(name, func(t *testing.T) {
			repo := gittest.NewRepo(t)
			repo.Write(".gitignore", c.file)
			forceAdd(t, repo, ".abcd/docs-lint.json", "{}\n")
			plan := planIgnoreBlock(repo.Root(), "public", "public")
			if got := !slices.Contains(plan.entries, "/.abcd/"); got != c.narrow {
				t.Errorf("narrow = %v, want %v: entries = %v", got, c.narrow, plan.entries)
			}
		})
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
				return strings.Contains(line, `git now ignores "notes/" at the root only`)
			}); got != named {
				t.Errorf("named = %v, want %v: %q", got, named, res.Report.Done)
			}
			if !named && slices.ContainsFunc(res.Report.Done, func(line string) bool {
				return strings.Contains(line, "notes")
			}) {
				t.Errorf("a line git still ignores is named: %q", res.Report.Done)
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

// TestTheQuestionNamesEveryLineAYesTakesOut: a line in abcd's block that abcd
// did not write is named before the yes, in the question, in the list behind it
// and in a dry run, and the count is not given as the whole. After the yes a
// second run asks and reports nothing.
func TestTheQuestionNamesEveryLineAYesTakesOut(t *testing.T) {
	setupHermetic(t)
	repo := ignoreBlockRepo(t, "", "/.abcd/", "/memory/", "secrets/", "!secrets/keep")
	repo.Write("secrets/key", "x\n")
	p := &ignorePrompter{terminal: true}
	yes := true
	if _, err := Install(repo.Root(), InstallOptions{Adopt: &yes, VerifyProvenance: acceptProvenance}, p); err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times", len(p.lineAsked))
	}
	var listed []string
	for _, b := range IgnoreLineInFull(IgnoreLineGapID, repo.Root()) {
		listed = append(listed, b.Items...)
	}
	det, err := DryRun(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(det.Gaps, func(g Gap) bool { return g.ID == IgnoreLineGapID })
	if i < 0 {
		t.Fatalf("the dry run says nothing of the line: %+v", det.Gaps)
	}
	for _, line := range []string{"secrets/", "!secrets/keep"} {
		if !strings.Contains(p.lineAsked[0], line) {
			t.Errorf("the question does not name %s:\n%s", line, p.lineAsked[0])
		}
		if !slices.Contains(listed, line) {
			t.Errorf("the list does not name %s: %q", line, listed)
		}
		if !strings.Contains(det.Gaps[i].Detail, line) {
			t.Errorf("the dry run does not name %s: %q", line, det.Gaps[i].Detail)
		}
	}
	for name, said := range map[string]string{"question": p.lineAsked[0], "dry run": det.Gaps[i].Detail} {
		if !strings.Contains(said, "uncovers at least ") {
			t.Errorf("the %s gives its count as the whole: %q", name, said)
		}
	}
	p.replace = true
	for n, want := range []int{2, 2} {
		res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.lineAsked) != want {
			t.Errorf("run %d: asked about the line %d times, want %d", n, len(p.lineAsked), want)
		}
		if n == 1 && slices.ContainsFunc(res.Report.Done, func(line string) bool {
			return strings.Contains(line, "git no longer ignores") || strings.Contains(line, "at the root only")
		}) {
			t.Errorf("a run with nothing to do reports: %q", res.Report.Done)
		}
	}
}

// TestNoFileIsNotClaimedWhereAnotherLineGoes: where git lists no file and a
// line abcd did not write goes too, nothing says that no file is uncovered.
func TestNoFileIsNotClaimedWhereAnotherLineGoes(t *testing.T) {
	repo := publicRepo(t)
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Git("add", "-f", "--", ".abcd")
	repo.Git("commit", "-q", "-m", "records")
	raw, err := os.ReadFile(filepath.Join(repo.Root(), ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	repo.Write(".gitignore", strings.Replace(string(raw), "/memory/\n", "/memory/\n.work/\n", 1))
	p := &ignorePrompter{terminal: true}
	if _, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p); err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times", len(p.lineAsked))
	}
	if strings.Contains(p.lineAsked[0], "no file") || !strings.Contains(p.lineAsked[0], ".work/") {
		t.Errorf("the question is %q", p.lineAsked[0])
	}
}

// TestARewriteThatKeepsTheRootSaysOnlyThat: a line without a leading slash,
// rewritten to the root's, is not reported as no longer ignored, and no count
// is given for what it kept out below the root.
func TestARewriteThatKeepsTheRootSaysOnlyThat(t *testing.T) {
	for held, unsaid := range map[string]string{
		"/.abcd/\nmemory/\n": "uncovers no file",
		".abcd/\n/memory/\n": "git no longer ignores .abcd/",
	} {
		t.Run(held, func(t *testing.T) {
			setupHermetic(t)
			repo := gittest.NewRepo(t)
			repo.Commit("first")
			installPublic(t, repo)
			repo.Write(".gitignore", gitignoreBegin+"\n"+held+gitignoreEnd+"\n")
			repo.Write("internal/memory/a.go", "package memory\n")
			done := strings.Join(installPublic(t, repo).Report.Done, "\n")
			wantBlock(t, repo, "/.abcd/", "/memory/")
			if strings.Contains(done, unsaid) || !strings.Contains(done, "at the root only") {
				t.Errorf("the report says %q", done)
			}
		})
	}
}

// TestTheNoteOfANarrowBlockIsTrue: where the block stays narrow and no record
// is tracked, the run says git does not ignore new records, and the way it
// names gives the full line back. Where the person's own line ignores the
// folder, it says neither.
func TestTheNoteOfANarrowBlockIsTrue(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Write(trackedRecord, "# A finding\n")
	repo.Commit("record")
	const published, open = "record tiers remain published", "does not keep new records"
	notes := func() string { return strings.Join(installPublic(t, repo).Notes, "\n") }
	// A run with nothing to do says nothing, so each later run is given a line
	// to take out of the block.
	stale := func(text string) string { return strings.Replace(text, "/memory/\n", "/memory/\nstale/\n", 1) }
	if said := notes(); !strings.Contains(said, published) {
		t.Errorf("with a record tracked the run says %q", said)
	}
	repo.Git("rm", "-q", "--cached", "--", trackedRecord)
	forceAdd(t, repo, ".abcd/docs-lint.json", "{}\n")
	repo.Git("commit", "-q", "-m", "settings only")
	raw, err := os.ReadFile(filepath.Join(repo.Root(), ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	repo.Write(".gitignore", stale(string(raw)))
	if said := notes(); strings.Contains(said, published) || !strings.Contains(said, open) {
		t.Errorf("with no record tracked the run says %q", said)
	}
	repo.Write(".gitignore", "/.abcd/\n"+stale(string(raw)))
	if said := notes(); strings.Contains(said, published) || strings.Contains(said, open) {
		t.Errorf("under the person's own line the run says %q", said)
	}
	repo.Write(".gitignore", strings.Replace(string(raw), ".abcd/.work.local/\n", "", 1))
	installPublic(t, repo)
	wantBlock(t, repo, "/.abcd/", "/memory/")
}

// TestTheNoteNamesALineStandingAboveTheBlock: setup writes a narrow block
// without the local tier's line where the person's own line lists it above, so
// with no record tracked the note sends the person above the block too. Followed
// in its order it gives the full line back, and git ignores the local folder
// after each step.
func TestTheNoteNamesALineStandingAboveTheBlock(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", ".abcd/.work.local/\n")
	repo.Write(trackedRecord, "# A finding\n")
	repo.Commit("record")
	installPublic(t, repo)
	wantBlock(t, repo, "/memory/")
	repo.Git("rm", "-q", "--cached", "--", trackedRecord)
	forceAdd(t, repo, ".abcd/docs-lint.json", "{}\n")
	repo.Git("commit", "-q", "-m", "settings only")
	// A run with nothing to do says nothing, so this one is given a line to
	// take out of the block.
	repo.Write(".gitignore", strings.Replace(readIgnore(t, repo), "/memory/\n", "/memory/\nstale/\n", 1))
	said := strings.Join(installPublic(t, repo).Notes, "\n")
	for _, want := range []string{
		"does not keep new records",
		"first add the line /.abcd/ to that block, then delete each line .abcd/.work.local/ from that block and from above it",
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the run's note lacks %q: %q", want, said)
		}
	}
	wantBlock(t, repo, "/memory/")
	repo.Write(laterFile, "x\n")
	for _, step := range [][2]string{{"/memory/\n", "/.abcd/\n/memory/\n"}, {".abcd/.work.local/\n", ""}} {
		repo.Write(".gitignore", strings.Replace(readIgnore(t, repo), step[0], step[1], 1))
		if !gitCheckIgnored(t, repo, laterFile) {
			t.Fatalf("git stops ignoring the local folder; .gitignore:\n%s", readIgnore(t, repo))
		}
	}
	installPublic(t, repo)
	wantBlock(t, repo, "/.abcd/", "/memory/")
}

// TestATrackedSettingLeavesTheFullBlock: in a block that holds /.abcd/, a
// settings file forced into git changes nothing on the next run, unasked.
func TestATrackedSettingLeavesTheFullBlock(t *testing.T) {
	repo := publicRepo(t)
	forceAdd(t, repo, ".abcd/docs-lint.json", "{}\n")
	repo.Write(untrackedRecord, "# A plan\n")
	p := &ignorePrompter{terminal: true, replace: true}
	if _, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p); err != nil {
		t.Fatal(err)
	}
	installPublic(t, repo)
	if len(p.lineAsked) != 0 {
		t.Errorf("asked about the line: %q", p.lineAsked)
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
	if !gitCheckIgnored(t, repo, untrackedRecord) {
		t.Error("git no longer ignores the record")
	}
}

// TestALineKeptAsItStoodIsNotReportedGone: a rewrite that leaves a line and
// the ! lines after it as they were names it as no longer ignored nowhere.
func TestALineKeptAsItStoodIsNotReportedGone(t *testing.T) {
	setupHermetic(t)
	repo := ignoreBlockRepo(t, "", "/.abcd/*", "!/.abcd/docs-lint.json")
	res := installPublic(t, repo)
	wantBlock(t, repo, "/.abcd/*", "!/.abcd/docs-lint.json", "/memory/")
	if slices.ContainsFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, "git no longer ignores")
	}) {
		t.Errorf("the report says git ignores less: %q", res.Report.Done)
	}
}
