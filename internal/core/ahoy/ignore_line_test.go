package ahoy

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The line /.abcd/ in abcd's .gitignore block keeps all of .abcd/ out of git.
// Taking it away is the person's own decision: it is asked at a terminal,
// naming the files git would stop ignoring, and no other answer stands in for
// it. A repository that commits its records keeps the narrower block, unasked.

// ignorePrompter answers as a person at a terminal (terminal) or a piped answer
// stream: yes to the adoption and every approval, replace to the question about
// the /.abcd/ line, public to the visibility question.
type ignorePrompter struct {
	terminal, replace bool
	// lineAsked are the questions about the /.abcd/ line, as they were put.
	lineAsked []string
	// onLine runs as the question about the line is put.
	onLine func()
}

func (p *ignorePrompter) Confirm(q string) bool {
	if strings.Contains(q, "Replace the line /.abcd/") {
		p.lineAsked = append(p.lineAsked, q)
		if p.onLine != nil {
			p.onLine()
		}
		return p.replace
	}
	id := setupConfirmID(q)
	return id == "adopt" || strings.HasPrefix(id, approvePrefix)
}

func (p *ignorePrompter) Prompt(key string, _ []string, def string) string {
	if key == "visibility" {
		return "public"
	}
	return def
}

func (p *ignorePrompter) AtTerminal() bool { return p.terminal }

// publicRepo is a repository set up with public visibility while git tracked
// nothing below .abcd/, so abcd's block holds /.abcd/.
func publicRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	// A first commit, so that setup knows the repository again.
	repo.Commit("first")
	yes := true
	if _, err := Install(repo.Root(), InstallOptions{
		Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
		ValueOverrides: map[string]string{"visibility": "public"},
	}, RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
	return repo
}

// forceAdd writes rel and stages it past the ignore rules.
func forceAdd(t *testing.T, repo *gittest.Repo, rel, body string) {
	t.Helper()
	repo.Write(rel, body)
	cmd := exec.Command("git", "-C", repo.Root(), "add", "-f", "--", rel)
	cmd.Env = repo.Env()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add -f %s: %v: %s", rel, err, out)
	}
}

// wantBlock fails unless abcd's block in .gitignore holds exactly entries.
func wantBlock(t *testing.T, repo *gittest.Repo, entries ...string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo.Root(), ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	inner, count := extractGitignoreBlock(raw)
	if count != 1 {
		t.Fatalf(".gitignore holds %d abcd blocks:\n%s", count, raw)
	}
	got := parseGitignoreEntries(inner)
	if len(got) != len(entries) {
		t.Errorf("abcd's block holds %v, want %v", got, entries)
		return
	}
	for _, e := range entries {
		if !got[e] {
			t.Errorf("abcd's block holds %v, want %v", got, entries)
			return
		}
	}
}

const (
	untrackedRecord = ".abcd/development/activity/a-plan.md"
	trackedRecord   = ".abcd/work/issues/open/iss-1-a-finding.md"
)

// TestOnlyATrackedRecordNarrowsTheBlock: a file git tracks in a record folder
// narrows public visibility's entries; a tracked settings file does not.
func TestOnlyATrackedRecordNarrowsTheBlock(t *testing.T) {
	for tracked, narrows := range map[string]bool{
		trackedRecord:          true,
		".abcd/docs-lint.json": false,
		".abcd/rules.json":     false,
	} {
		t.Run(tracked, func(t *testing.T) {
			repo := gittest.NewRepo(t)
			forceAdd(t, repo, tracked, "{}\n")
			plan := planIgnoreBlock(repo.Root(), "public", "public")
			if got := !slices.Contains(plan.entries, "/.abcd/"); got != narrows {
				t.Errorf("entries = %v, narrowed = %v, want %v", plan.entries, got, narrows)
			}
		})
	}
}

// TestAFirstInstallWithOnlySettingsTrackedWritesTheFullLine: with nothing but
// settings tracked below .abcd/, public visibility writes /.abcd/.
func TestAFirstInstallWithOnlySettingsTrackedWritesTheFullLine(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Write(".abcd/rules.json", `{"schema_version": 1}`+"\n")
	repo.Commit("settings")
	yes := true
	if _, err := Install(repo.Root(), InstallOptions{
		Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
		ValueOverrides: map[string]string{"visibility": "public"},
	}, RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
}

// TestTheIgnoreLineStaysWithoutItsOwnYes: with a record tracked, --yes, a
// piped run and a no at the terminal each keep the line; the two runs nobody
// answered say so in the report's ordinary words.
func TestTheIgnoreLineStaysWithoutItsOwnYes(t *testing.T) {
	cases := []struct {
		name            string
		yes, terminal   bool
		asked, reported bool
	}{
		{name: "yes flag", yes: true, terminal: true, reported: true},
		{name: "no terminal", reported: true},
		{name: "answered no", terminal: true, asked: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := publicRepo(t)
			repo.Write(untrackedRecord, "# A plan\n")
			forceAdd(t, repo, trackedRecord, "# A finding\n")
			p := &ignorePrompter{terminal: c.terminal, replace: !c.asked}
			res, err := Install(repo.Root(), InstallOptions{Yes: c.yes, VerifyProvenance: acceptProvenance}, p)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(p.lineAsked) != 0; got != c.asked {
				t.Errorf("asked about the line = %v, want %v", got, c.asked)
			}
			wantBlock(t, repo, "/.abcd/", "/memory/")
			if !gitCheckIgnored(t, repo, untrackedRecord) {
				t.Error("git no longer ignores the record")
			}
			said := slices.ContainsFunc(res.Report.Noted, func(s string) bool {
				return strings.Contains(s, "left the lines of its block")
			})
			if said != c.reported {
				t.Errorf("the report says the line was kept = %v, want %v: %+v", said, c.reported, res.Report)
			}
		})
	}
}

// TestAYesReplacesTheIgnoreLineAndNamesWhatItUncovers: the question counts and
// names the files, and the report's ordinary lines say what git no longer
// ignores.
func TestAYesReplacesTheIgnoreLineAndNamesWhatItUncovers(t *testing.T) {
	repo := publicRepo(t)
	repo.Write(untrackedRecord, "# A plan\n")
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	p := &ignorePrompter{terminal: true, replace: true}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times: %q", len(p.lineAsked), p.lineAsked)
	}
	// .abcd/config.json and .abcd/rules.json are uncovered beside the record;
	// the tracked file was already listed, and is not one of them.
	for _, want := range []string{" files", untrackedRecord, "everybody who pulls", "A no keeps the line."} {
		if !strings.Contains(p.lineAsked[0], want) {
			t.Errorf("the question lacks %q:\n%s", want, p.lineAsked[0])
		}
	}
	if strings.Contains(p.lineAsked[0], trackedRecord) {
		t.Errorf("the question names a file git already tracks:\n%s", p.lineAsked[0])
	}
	wantBlock(t, repo, ".abcd/.work.local/", "/memory/")
	if gitCheckIgnored(t, repo, untrackedRecord) {
		t.Error("the yes left the record ignored")
	}
	if !slices.ContainsFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, "git no longer ignores /.abcd/") && strings.Contains(line, untrackedRecord)
	}) {
		t.Errorf("the report does not say what git no longer ignores: %q", res.Report.Done)
	}
}

// TestChangingToPrivateKeepsTheIgnoreLineUntilAYes: a switch of visibility
// takes /.abcd/ away only on the same yes, and then names /memory/ too.
func TestChangingToPrivateKeepsTheIgnoreLineUntilAYes(t *testing.T) {
	repo := publicRepo(t)
	repo.Write(untrackedRecord, "# A plan\n")
	repo.Write("memory/session.md", "notes\n")
	private := map[string]string{"visibility": "private"}
	res, err := Install(repo.Root(), InstallOptions{Yes: true, VerifyProvenance: acceptProvenance, ValueOverrides: private}, RefusingPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
	if !slices.ContainsFunc(res.Report.Noted, func(s string) bool {
		return strings.Contains(s, "left the lines of its block")
	}) {
		t.Errorf("the report does not say the line was kept: %+v", res.Report)
	}

	p := &ignorePrompter{terminal: true, replace: true}
	res, err = Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times: %q", len(p.lineAsked), p.lineAsked)
	}
	wantBlock(t, repo, ".abcd/.work.local/")
	if !slices.ContainsFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, "git no longer ignores /.abcd/ and /memory/")
	}) {
		t.Errorf("the report does not say what git no longer ignores: %q", res.Report.Done)
	}
}

// TestACommittedRecordInAPublicRepositoryIsNotHidden: the person answers public
// where git already tracks a record. Setup writes no /.abcd/ line, asks nothing
// about one, and finds no drift and no offer afterwards, with no setting beside
// the visibility to say the record is committed.
func TestACommittedRecordInAPublicRepositoryIsNotHidden(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Write(trackedRecord, "# A finding\n")
	repo.Commit("record")
	p := &ignorePrompter{terminal: true}
	if _, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p); err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 0 {
		t.Errorf("asked about the line: %q", p.lineAsked)
	}
	wantBlock(t, repo, ".abcd/.work.local/", "/memory/")
	if gitCheckIgnored(t, repo, untrackedRecord) {
		t.Error("git ignores a new record")
	}
	det, err := Detect(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range det.Gaps {
		if g.ID == "visibility.gitignore_drift" || g.ID == IgnoreLineGapID {
			t.Errorf("setup reports %s: %s", g.ID, g.Detail)
		}
	}
}

// TestANarrowBlockStaysUnasked: a repository that commits its records, and one
// whose block is already narrow while git tracks a file below .abcd/, keep the
// block as it is.
func TestANarrowBlockStaysUnasked(t *testing.T) {
	for _, tracked := range []string{trackedRecord, ".abcd/docs-lint.json"} {
		t.Run(tracked, func(t *testing.T) {
			setupHermetic(t)
			repo := gittest.NewRepo(t)
			repo.Write(trackedRecord, "# A finding\n")
			repo.Commit("record")
			yes := true
			if _, err := Install(repo.Root(), InstallOptions{
				Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
				ValueOverrides: map[string]string{"visibility": "public"},
			}, RefusingPrompter{}); err != nil {
				t.Fatal(err)
			}
			wantBlock(t, repo, ".abcd/.work.local/", "/memory/")
			if tracked != trackedRecord {
				repo.Git("rm", "-q", "--cached", "--", trackedRecord)
				forceAdd(t, repo, tracked, "{}\n")
				repo.Git("commit", "-q", "-m", "settings only")
			}
			p := &ignorePrompter{terminal: true, replace: true}
			res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
			if err != nil {
				t.Fatal(err)
			}
			if res.Status == "aborted" {
				t.Fatal("the install stopped before it judged the block")
			}
			if len(p.lineAsked) != 0 {
				t.Errorf("asked about the line: %q", p.lineAsked)
			}
			wantBlock(t, repo, ".abcd/.work.local/", "/memory/")
		})
	}
}

// TestALineOutsideTheBlockNeedsNoQuestion: the person's own /.abcd/ line
// outside abcd's block keeps the records out whatever the block holds.
func TestALineOutsideTheBlockNeedsNoQuestion(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", "/.abcd/\n")
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(untrackedRecord, "# A plan\n")
	yes := true
	p := &ignorePrompter{terminal: true, replace: true}
	if _, err := Install(repo.Root(), InstallOptions{Adopt: &yes, VerifyProvenance: acceptProvenance}, p); err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 0 {
		t.Errorf("asked about the line: %q", p.lineAsked)
	}
	if !gitCheckIgnored(t, repo, untrackedRecord) {
		t.Error("git no longer ignores the record")
	}
}

// TestALineAddedOutsideTheBlockNeedsNoQuestion: where the person writes their
// own .abcd/ line beside a block that holds /.abcd/, the block is brought to
// the narrow form with no question, git ignores what it did, and the report
// names nothing as no longer ignored.
func TestALineAddedOutsideTheBlockNeedsNoQuestion(t *testing.T) {
	repo := publicRepo(t)
	raw, err := os.ReadFile(filepath.Join(repo.Root(), ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	repo.Write(".gitignore", ".abcd/\n"+string(raw))
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(untrackedRecord, "# A plan\n")
	p := &ignorePrompter{terminal: true, replace: true}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 0 {
		t.Errorf("asked about the line: %q", p.lineAsked)
	}
	wantBlock(t, repo, ".abcd/.work.local/", "/memory/")
	if !gitCheckIgnored(t, repo, untrackedRecord) {
		t.Error("git no longer ignores the record")
	}
	if slices.ContainsFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, "git no longer ignores")
	}) {
		t.Errorf("the report says git ignores less: %q", res.Report.Done)
	}
}

// TestTheDryRunSaysTheLineIsKept: the detection a dry run prints names no
// rewrite of a block that would not be rewritten, and says what a yes to the
// line would uncover.
func TestTheDryRunSaysTheLineIsKept(t *testing.T) {
	repo := publicRepo(t)
	repo.Write(untrackedRecord, "# A plan\n")
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	det, err := DryRun(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if hasGapID(det.Gaps, "visibility.gitignore_drift") {
		t.Error("the dry run says the block will be rewritten")
	}
	i := slices.IndexFunc(det.Gaps, func(g Gap) bool { return g.ID == "visibility.ignore_line" })
	if i < 0 {
		t.Fatalf("the dry run says nothing of the line: %+v", det.Gaps)
	}
	if g := det.Gaps[i]; g.Required || !strings.Contains(g.Detail, untrackedRecord) {
		t.Errorf("the gap is %+v", g)
	}
}

// ignoreBlockRepo is a repository whose .gitignore holds the person's lines
// outside and abcd's block with inside, with one record git tracks and one it
// does not.
func ignoreBlockRepo(t *testing.T, outside string, inside ...string) *gittest.Repo {
	t.Helper()
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", outside+gitignoreBegin+"\n"+strings.Join(inside, "\n")+"\n"+gitignoreEnd+"\n")
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(untrackedRecord, "# A plan\n")
	return repo
}

// TestOnlyAPatternGitHonoursCoversTheLine: a doubled slash is not a spelling
// git matches, so such a line beside the block covers nothing.
func TestOnlyAPatternGitHonoursCoversTheLine(t *testing.T) {
	for _, outside := range []string{"//.abcd//\n", "//.abcd/\n"} {
		t.Run(outside, func(t *testing.T) {
			repo := ignoreBlockRepo(t, outside, "/.abcd/", "/memory/")
			if plan := planIgnoreBlock(repo.Root(), "public", "public"); plan.replace == nil {
				t.Errorf("the line is not held for its own yes: %+v", plan)
			}
		})
	}
}

// TestALineOpeningWithTwoSlashesStandsInForNoBlockLine: git matches nothing
// with such a line, so a run writes the block's own line beside it
// (iss-2701020301467334).
func TestALineOpeningWithTwoSlashesStandsInForNoBlockLine(t *testing.T) {
	for _, c := range []struct{ line, file string }{
		{"//.abcd/", untrackedRecord},
		{"//memory/", "memory/session.md"},
	} {
		t.Run(c.line, func(t *testing.T) {
			setupHermetic(t)
			repo := gittest.NewRepo(t)
			repo.Write(".gitignore", c.line+"\n")
			repo.Write(c.file, "notes\n")
			if gitCheckIgnored(t, repo, c.file) {
				t.Fatalf("git matches %s with %s, so the case proves nothing", c.file, c.line)
			}
			installPublic(t, repo)
			wantBlock(t, repo, "/.abcd/", "/memory/")
			if !gitCheckIgnored(t, repo, c.file) {
				t.Errorf("git does not ignore %s after setup", c.file)
			}
		})
	}
}

// TestEveryFullSpellingIsHeld: a block that keeps out everything below .abcd/
// by another spelling stays as written until the yes.
func TestEveryFullSpellingIsHeld(t *testing.T) {
	for _, line := range []string{"/.abcd/*", "/.abcd/**", ".abcd/*"} {
		t.Run(line, func(t *testing.T) {
			repo := ignoreBlockRepo(t, "", gitignoreHeader, line, "!/.abcd/docs-lint.json", "/memory/")
			if plan := planIgnoreBlock(repo.Root(), "public", "public"); plan.replace == nil {
				t.Errorf("the line is not held for its own yes: %+v", plan)
			}
			if _, err := applyVisibilityBlock(repo.Root(), "public"); err != nil {
				t.Fatal(err)
			}
			wantBlock(t, repo, line, "!/.abcd/docs-lint.json", "/memory/")
			if !gitCheckIgnored(t, repo, untrackedRecord) {
				t.Error("git no longer ignores the record")
			}
		})
	}
}

// TestAChangeToPublicWritesTheFullLine: a run that changes visibility to public
// does not take a narrow block as its answer.
func TestAChangeToPublicWritesTheFullLine(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Commit("first")
	yes := true
	install := func(visibility string) {
		t.Helper()
		if _, err := Install(repo.Root(), InstallOptions{
			Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
			ValueOverrides: map[string]string{"visibility": visibility},
		}, RefusingPrompter{}); err != nil {
			t.Fatal(err)
		}
	}
	install("private")
	repo.Write(".gitignore", gitignoreBegin+"\n.abcd/.work.local/\n/memory/\n"+gitignoreEnd+"\n")
	forceAdd(t, repo, ".abcd/docs-lint.json", "{}\n")
	install("public")
	wantBlock(t, repo, "/.abcd/", "/memory/")
}

// TestOnlyAbcdsOwnLinesAreGitPaths: a line added inside the block by hand takes
// no file out of the count, and no control character reaches the question.
func TestOnlyAbcdsOwnLinesAreGitPaths(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Commit("first")
	yes := true
	if _, err := Install(repo.Root(), InstallOptions{
		Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
		ValueOverrides: map[string]string{"visibility": "public"},
	}, RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	repo.Write(".gitignore", gitignoreBegin+"\n/.abcd/\n/memory/\n:(exclude).abcd/development\nnotes\x1b[2J/\n"+gitignoreEnd+"\n")
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(untrackedRecord, "# A plan\n")
	p := &ignorePrompter{terminal: true, replace: true}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 || !strings.Contains(p.lineAsked[0], untrackedRecord) {
		t.Fatalf("the question does not name the record: %q", p.lineAsked)
	}
	for _, line := range append(append([]string{}, p.lineAsked...), res.Report.Done...) {
		if strings.ContainsRune(line, '\x1b') {
			t.Errorf("a control character is shown: %q", line)
		}
	}
}

// TestAListingGitCannotGiveIsNotAsked: where git cannot list the files, the
// line stays, nothing is asked, and the report says why.
func TestAListingGitCannotGiveIsNotAsked(t *testing.T) {
	repo := publicRepo(t)
	repo.Write(untrackedRecord, "# A plan\n")
	repo.Write(".git/index", "corrupt")
	p := &ignorePrompter{terminal: true, replace: true}
	res, err := Install(repo.Root(), InstallOptions{
		VerifyProvenance: acceptProvenance, ValueOverrides: map[string]string{"visibility": "private"},
	}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 0 {
		t.Errorf("asked about the line: %q", p.lineAsked)
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
	if !slices.ContainsFunc(res.Report.NeedsYou, func(s ReportStep) bool {
		return strings.Contains(s.Why, "git did not list the files")
	}) {
		t.Errorf("the report does not say why: %+v", res.Report)
	}
}

// TestTheIgnoreLineListsEveryFileInFull: the list behind ? names every file,
// past the few the question has room for.
func TestTheIgnoreLineListsEveryFileInFull(t *testing.T) {
	repo := publicRepo(t)
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	names := []string{"one", "two", "three", "four", "five", "six"}
	for _, n := range names {
		repo.Write(".abcd/development/activity/"+n+".md", "x\n")
	}
	var listed []string
	for _, b := range IgnoreLineInFull(IgnoreLineGapID, repo.Root()) {
		listed = append(listed, b.Items...)
	}
	for _, n := range names {
		if !slices.Contains(listed, ".abcd/development/activity/"+n+".md") {
			t.Errorf("the list lacks %s: %q", n, listed)
		}
	}
	if got := IgnoreLineInFull("visibility", repo.Root()); got != nil {
		t.Errorf("another question has the list: %+v", got)
	}
}

// TestThePlanListsTheLineWithNoVisibilitySet: with no visibility set, the plan
// judges the line as its own default, private, would.
func TestThePlanListsTheLineWithNoVisibilitySet(t *testing.T) {
	repo := ignoreBlockRepo(t, "", "/.abcd/", "/memory/")
	if got := ignoreLineAsks(repo.Root(), InstallOptions{}); got == "" {
		t.Error("the plan does not list the question about the line")
	}
}

// TestAFailedWriteAfterAYesNeedsYou: a yes that could not be written is left
// for the person, not ended as clean.
func TestAFailedWriteAfterAYesNeedsYou(t *testing.T) {
	repo := publicRepo(t)
	repo.Write(untrackedRecord, "# A plan\n")
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	// A folder where the file's lock goes refuses the write.
	if err := os.Mkdir(filepath.Join(repo.Root(), ".gitignore.lock"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := &ignorePrompter{terminal: true, replace: true}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times", len(p.lineAsked))
	}
	if !slices.ContainsFunc(res.Report.NeedsYou, func(s ReportStep) bool {
		return strings.Contains(s.Why, "you said yes")
	}) {
		t.Errorf("the report does not say the yes was not written: %+v", res.Report)
	}
}

// TestEveryLineARewriteDropsIsNamed: a line added inside abcd's block by hand
// goes with the rewrite, so the report names it, made safe for the terminal,
// and counts no files it did not ask git about.
func TestEveryLineARewriteDropsIsNamed(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Write(trackedRecord, "# A finding\n")
	repo.Commit("record")
	yes := true
	if _, err := Install(repo.Root(), InstallOptions{
		Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
		ValueOverrides: map[string]string{"visibility": "public"},
	}, RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	repo.Write(".gitignore", gitignoreBegin+"\n.abcd/.work.local/\n/memory/\n.abcd/work/drafts/\nnotes\x1b[2J/\nbell\x07\u009b\u202e/\n"+gitignoreEnd+"\n")
	repo.Write(".abcd/work/drafts/a.md", "x\n")
	res, err := Install(repo.Root(), InstallOptions{Yes: true, VerifyProvenance: acceptProvenance}, RefusingPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	wantBlock(t, repo, ".abcd/.work.local/", "/memory/")
	i := slices.IndexFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, `git no longer ignores ".abcd/work/drafts/"`)
	})
	if i < 0 {
		t.Fatalf("the report does not name the dropped line: %q", res.Report.Done)
	}
	for _, want := range []string{`"notes?[2J/"`, `"bell???/"`, "git status shows the files"} {
		if line := res.Report.Done[i]; !strings.Contains(line, want) {
			t.Errorf("the report's line lacks %s: %q", want, line)
		}
	}
	said := slices.Concat(res.Report.Done, res.Notes, res.Changes)
	for _, step := range res.Report.NeedsYou {
		said = append(said, step.Step, step.Why)
	}
	for _, line := range said {
		if strings.ContainsFunc(line, func(r rune) bool { return unicode.IsControl(r) || r == '\u202e' }) {
			t.Errorf("a raw control byte reaches the report: %q", line)
		}
	}
}

// TestALineUnderAWiderOneIsNotNamed: going from private to public visibility
// drops the local tier's line for one that covers it, so git ignores no less.
func TestALineUnderAWiderOneIsNotNamed(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Commit("first")
	yes := true
	var res InstallResult
	for _, visibility := range []string{"private", "public"} {
		var err error
		if res, err = Install(repo.Root(), InstallOptions{
			Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
			ValueOverrides: map[string]string{"visibility": visibility},
		}, RefusingPrompter{}); err != nil {
			t.Fatal(err)
		}
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
	if slices.ContainsFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, "git no longer ignores")
	}) {
		t.Errorf("the report says git ignores less: %q", res.Report.Done)
	}
}

// TestABlockHeldForTheYesKeepsEveryLine: until the yes, a line added beside a
// re-included folder stays, so git ignores no less than it did.
func TestABlockHeldForTheYesKeepsEveryLine(t *testing.T) {
	lines := []string{"/.abcd/*", "!/.abcd/work/", ".abcd/work/drafts/", "/memory/"}
	repo := ignoreBlockRepo(t, "", lines...)
	repo.Write(".abcd/work/drafts/a.md", "x\n")
	if _, err := applyVisibilityBlock(repo.Root(), "public"); err != nil {
		t.Fatal(err)
	}
	wantBlock(t, repo, lines...)
	if !gitCheckIgnored(t, repo, ".abcd/work/drafts/a.md") {
		t.Error("git no longer ignores the draft")
	}
}
