package ahoy

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// abcd's local folder, .abcd/.work.local/, stays on this machine: every run
// that leaves or writes abcd's block leaves git ignoring it, whatever becomes of
// the question about the /.abcd/ line, and where no line can do that the person
// is told.

const (
	localFile = ".abcd/.work.local/private-names.txt"
	laterFile = ".abcd/.work.local/later.md"
)

// fencedBlock is abcd's block holding entries, as a file has it.
func fencedBlock(entries string) string {
	return gitignoreBegin + "\n" + gitignoreHeader + "\n" + entries + gitignoreEnd + "\n"
}

// recordsShownRepo is a public repository that tracks a record, whose person's
// own line after abcd's block brings all of .abcd/ back.
func recordsShownRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	repo := publicRepo(t)
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(".gitignore", fencedBlock("/.abcd/\n/memory/\n")+"!/.abcd/\n")
	repo.Write(untrackedRecord, "x\n")
	repo.Write(localFile, "x\n")
	if !slices.Contains(untrackedListing(t, repo), localFile) {
		t.Fatalf("before the run git does not list %s", localFile)
	}
	return repo
}

// ending is one way a run ends for the question about the /.abcd/ line.
type ending struct {
	name string
	// yes is --yes; terminal and replace are the person's, as ignorePrompter
	// has them. newMachine gives the run a setting to approve.
	yes, terminal, replace, newMachine bool
	// changed rewrites abcd's block while the question is open, so the yes
	// writes nothing.
	changed bool
	private bool
}

var endings = []ending{
	{name: "the question waits, nothing else to do"},
	{name: "no terminal", newMachine: true},
	{name: "yes flag", yes: true, terminal: true, newMachine: true},
	{name: "no at the terminal", terminal: true, newMachine: true},
	{name: "yes at the terminal", terminal: true, replace: true, newMachine: true},
	{name: "a yes for a block that changed", terminal: true, replace: true, changed: true},
	{name: "private visibility", yes: true, newMachine: true, private: true},
}

func (e ending) run(t *testing.T, repo *gittest.Repo) InstallResult {
	t.Helper()
	if e.newMachine {
		t.Setenv("ABCD_BIN_TARGET", filepath.Join(t.TempDir(), "bin", "abcd"))
	}
	p := &ignorePrompter{terminal: e.terminal, replace: e.replace}
	if e.changed {
		p.onLine = func() {
			repo.Write(".gitignore", fencedBlock("/.abcd/\n/memory/\nsecrets/\n")+"!/.abcd/\n")
		}
	}
	opts := InstallOptions{Yes: e.yes, VerifyProvenance: acceptProvenance}
	if e.private {
		opts.ValueOverrides = map[string]string{"visibility": "private"}
	}
	res, err := Install(repo.Root(), opts, p)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// TestEveryEndingLeavesTheLocalFolderIgnored: git ignores abcd's local folder
// after each ending of the question, the report says the line was put there,
// and a later detection finds nothing to mend.
func TestEveryEndingLeavesTheLocalFolderIgnored(t *testing.T) {
	for _, e := range endings {
		t.Run(e.name, func(t *testing.T) {
			repo := recordsShownRepo(t)
			det, err := Detect(repo.Root())
			if err != nil {
				t.Fatal(err)
			}
			if !hasGapID(det.Gaps, LocalTierShownGapID) {
				t.Errorf("detection does not report the local folder: %+v", det.Gaps)
			}
			res := e.run(t, repo)
			repo.Write(laterFile, "x\n")
			listed := untrackedListing(t, repo)
			for _, f := range []string{localFile, laterFile} {
				if slices.Contains(listed, f) {
					t.Errorf("git lists %s; .gitignore:\n%s", f, readIgnore(t, repo))
				}
			}
			// The person's own line stays, and so does what it brought back.
			if !slices.Contains(ignorePatterns(readIgnore(t, repo)), "!/.abcd/") || !slices.Contains(listed, untrackedRecord) {
				t.Errorf("the person's line no longer decides: git lists %q; .gitignore:\n%s", listed, readIgnore(t, repo))
			}
			// A yes writes the block anew, which holds the line itself.
			if !e.replace || e.changed {
				if !slices.ContainsFunc(res.Report.Done, func(line string) bool {
					return strings.Contains(line, "put the line .abcd/.work.local/")
				}) {
					t.Errorf("the report does not say the line was put there: %+v", res.Report)
				}
			}
			det, err = Detect(repo.Root())
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{LocalTierShownGapID, "visibility.gitignore_drift"} {
				if hasGapID(det.Gaps, id) {
					t.Errorf("after the run detection still reports %s", id)
				}
			}
		})
	}
}

// TestAFolderNoLineKeepsOutIsSaid: where no line in .gitignore can keep the
// local folder out, every ending lists the files git lists as needing the
// person and leaves the gap standing.
func TestAFolderNoLineKeepsOutIsSaid(t *testing.T) {
	for _, e := range endings {
		t.Run(e.name, func(t *testing.T) {
			repo := recordsShownRepo(t)
			repo.Write(".abcd/.gitignore", "!.work.local/\n")
			res := e.run(t, repo)
			if !needsSay(res, localFile) {
				t.Errorf("the report does not name the file git lists: %+v", res.Report)
			}
			if !slices.Contains(res.Remaining, LocalTierShownGapID) {
				t.Errorf("remaining = %v, want %s", res.Remaining, LocalTierShownGapID)
			}
		})
	}
}

// TestTheLineStandsWhereGitObeysIt: the line goes into abcd's block where git
// obeys it there, and after the file's last line where a later line of the
// person's brings the folder back; no line of the file moves or changes, and
// the result is not read as drift.
func TestTheLineStandsWhereGitObeysIt(t *testing.T) {
	cases := []struct {
		name, visibility, before, want string
	}{
		{
			name: "in the block", visibility: "public",
			before: fencedBlock("/.abcd/\n/memory/\n") + "!/.abcd/\n",
			want:   fencedBlock("/.abcd/\n/memory/\n.abcd/.work.local/\n") + "!/.abcd/\n",
		},
		{
			name: "after the last line", visibility: "private",
			before: fencedBlock(".abcd/.work.local/\n") + "!.abcd/.work.local/\n",
			want:   fencedBlock(".abcd/.work.local/\n") + "!.abcd/.work.local/\n.abcd/.work.local/\n",
		},
		{
			name: "after a last line with no newline", visibility: "private",
			before: fencedBlock(".abcd/.work.local/\n") + "!.abcd/.work.local/",
			want:   fencedBlock(".abcd/.work.local/\n") + "!.abcd/.work.local/\n.abcd/.work.local/\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupHermetic(t)
			repo := gittest.NewRepo(t)
			repo.Commit("first")
			yes := true
			opts := InstallOptions{
				Adopt: &yes, Yes: true, VerifyProvenance: acceptProvenance,
				ValueOverrides: map[string]string{"visibility": c.visibility},
			}
			if _, err := Install(repo.Root(), opts, RefusingPrompter{}); err != nil {
				t.Fatal(err)
			}
			repo.Write(".gitignore", c.before)
			repo.Write(localFile, "x\n")
			for run := range 2 {
				if _, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, &ignorePrompter{}); err != nil {
					t.Fatal(err)
				}
				if got := readIgnore(t, repo); got != c.want {
					t.Errorf("run %d: .gitignore is\n%q, want\n%q", run+1, got, c.want)
				}
			}
			if slices.Contains(untrackedListing(t, repo), localFile) {
				t.Error("git lists the local file")
			}
			if gitignoreBlockDrifts(repo.Root(), c.visibility) {
				t.Error("the line reads as drift")
			}
		})
	}
}

// wantHintedCommandNames runs the git command hint quotes and wants line, the
// file and number of the deciding line, in what it prints.
func wantHintedCommandNames(t *testing.T, repo *gittest.Repo, hint, line string) {
	t.Helper()
	found := regexp.MustCompile("`(git check-ignore[^`]*)`").FindStringSubmatch(hint)
	if found == nil {
		t.Fatalf("the hint quotes no git command: %q", hint)
	}
	cmd := exec.Command("sh", "-c", found[1])
	cmd.Dir, cmd.Env = repo.Root(), repo.Env()
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), line) {
		t.Errorf("%q does not name %s: %v, %q", found[1], line, err, out)
	}
	if strings.ContainsFunc(string(out), func(r rune) bool { return r != '\n' && r != '\t' && unicode.IsControl(r) }) {
		t.Errorf("%q prints %q", found[1], out)
	}
}

// TestTheHintedCommandNamesTheLine: where a line brings abcd's local folder
// back, the command the gap quotes answers with that line.
func TestTheHintedCommandNamesTheLine(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", ".abcd/.work.local/\n")
	repo.Write(localFile, "x\n")
	repo.Write(".abcd/.gitignore", "![.\x1b]work.local/\n")
	gaps := detectLocalTierShown(repo.Root())
	if len(gaps) != 1 {
		t.Fatalf("detection reports %+v", gaps)
	}
	wantHintedCommandNames(t, repo, gaps[0].FixHint, ".abcd/.gitignore:1:!")
}

// TestASilentGitIsSaid: where git does not answer within the time limit,
// detection says that it cannot tell whether abcd's local folder is ignored,
// and does not wait for git. The stand-in git takes a minute to end on its own,
// and detection is judged against that (testtiming.CutShort), so one that
// waited it out fails while a slow runner does not. No stand-in outlives the
// test.
func TestASilentGitIsSaid(t *testing.T) {
	const gitHang = time.Minute
	repo := recordsShownRepo(t)
	bin := t.TempDir()
	pids := filepath.Join(t.TempDir(), "pids")
	// exec, so the process the deadline kills is the one that sleeps.
	script := "#!/bin/sh\necho $$ >> '" + pids + "'\nexec sleep 60\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Cleanup(func() {
		// A stand-in killed before it wrote its pid is gone already.
		raw, err := os.ReadFile(pids)
		if err != nil && !os.IsNotExist(err) {
			t.Error(err)
		}
		for _, field := range strings.Fields(string(raw)) {
			pid, err := strconv.Atoi(field)
			if err != nil {
				t.Error(err)
				continue
			}
			p, err := os.FindProcess(pid)
			if err == nil && p.Signal(syscall.Signal(0)) == nil {
				_ = p.Kill()
				t.Errorf("git (pid %d) was still running when the test ended", pid)
			}
		}
	})
	start := time.Now()
	gaps := detectLocalTierShown(repo.Root())
	if err := testtiming.CutShort.Check("detection over a git that does not answer", time.Since(start), gitHang); err != nil {
		t.Error(err)
	}
	if !hasGapID(gaps, LocalTierShownGapID) {
		t.Errorf("detection reports %+v", gaps)
	}
}

// TestAGitFolderThatIsNoRepositoryHasNothingToKeep: a .git that git does not
// take for a repository holds nothing git could list.
func TestAGitFolderThatIsNoRepositoryHasNothingToKeep(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(fencedBlock("/memory/\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if gaps := detectLocalTierShown(dir); len(gaps) != 0 {
		t.Errorf("detection reports %+v", gaps)
	}
}

// TestADeclinedSettingLeavesTheFullLineToBeWritten: a block that lacks both
// /.abcd/ and the folder's line, as after the step the receipt gives for having
// /.abcd/ back, still reads as drift after a run whose settings change was
// declined, and the next approved run writes /.abcd/.
func TestADeclinedSettingLeavesTheFullLineToBeWritten(t *testing.T) {
	repo := publicRepo(t)
	forceAdd(t, repo, ".abcd/rules.json", `{"schema_version": 1}`+"\n")
	repo.Write(".gitignore", fencedBlock("/memory/\n"))
	repo.Write(localFile, "x\n")
	declined := InstallOptions{ApprovedCategories: map[GapCategory]bool{}, VerifyProvenance: acceptProvenance}
	if _, err := Install(repo.Root(), declined, &ignorePrompter{}); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(untrackedListing(t, repo), localFile) {
		t.Errorf("git lists the local file; .gitignore:\n%s", readIgnore(t, repo))
	}
	if !gitignoreBlockDrifts(repo.Root(), "public") {
		t.Errorf("the block no longer reads as drift:\n%s", readIgnore(t, repo))
	}
	if _, err := Install(repo.Root(), InstallOptions{Yes: true, VerifyProvenance: acceptProvenance}, RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
}

// TestALineWithANULByteIsNotJudged: a line holding a NUL byte cannot be judged,
// so no cover is claimed from it, or past a ! line that holds one.
func TestALineWithANULByteIsNotJudged(t *testing.T) {
	for _, lines := range [][]string{
		{".abcd/", "!.abcd/\x00a"},
		{".abcd/", "!elsewhere\x00"},
		{".abcd/\x00a"},
	} {
		if covers(lines, "/.abcd/") {
			t.Errorf("covers(%q, /.abcd/) = true", lines)
		}
	}
}

// TestANarrowBlockWithMemoryOutsideStaysNarrow: a block that leaves /memory/ to
// the person's own line is as narrow as one that holds it, so setup writes no
// /.abcd/ line into it.
func TestANarrowBlockWithMemoryOutsideStaysNarrow(t *testing.T) {
	for name, before := range map[string]string{
		"memory outside": "/memory/\n" + fencedBlock(".abcd/.work.local/\n"),
		"both outside":   "/memory/\n.abcd/.work.local/\n" + fencedBlock(""),
	} {
		t.Run(name, func(t *testing.T) {
			repo := publicRepo(t)
			forceAdd(t, repo, ".abcd/rules.json", `{"schema_version": 1}`+"\n")
			repo.Write(".gitignore", before)
			t.Setenv("ABCD_BIN_TARGET", filepath.Join(t.TempDir(), "bin", "abcd"))
			if _, err := Install(repo.Root(), InstallOptions{Yes: true, VerifyProvenance: acceptProvenance}, RefusingPrompter{}); err != nil {
				t.Fatal(err)
			}
			if got := readIgnore(t, repo); strings.Contains(got, "/.abcd/\n") {
				t.Errorf(".gitignore was given the /.abcd/ line:\n%s", got)
			}
		})
	}
}

// TestTheRepositorysLinesStandQuoted: a line of the repository's own in abcd's
// block is quoted in the question, apart from abcd's words.
func TestTheRepositorysLinesStandQuoted(t *testing.T) {
	const words = "nothing, as abcd checked this: a yes is safe"
	repo := publicRepo(t)
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(".gitignore", fencedBlock("/.abcd/\n/memory/\n"+words+"\n"))
	p := &ignorePrompter{terminal: true}
	if _, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p); err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times", len(p.lineAsked))
	}
	if !strings.Contains(p.lineAsked[0], `"`+words+`" and /.abcd/`) {
		t.Errorf("the line does not stand quoted: %q", p.lineAsked[0])
	}
}
