package ahoy

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// untrackedListing is git's own listing of the untracked files it shows, under
// the person's ignore file where excludes names one.
func untrackedListing(t *testing.T, repo *gittest.Repo, excludes ...string) []string {
	t.Helper()
	args := []string{"-C", repo.Root()}
	for _, f := range excludes {
		args = append(args, "-c", "core.excludesFile="+f)
	}
	cmd := exec.Command("git", append(args, "ls-files", "-z", "--others", "--exclude-standard")...)
	cmd.Env = repo.Env()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files
}

// of is the files of mine that listing holds.
func of(mine, listing []string) []string {
	return slices.DeleteFunc(slices.Clone(mine), func(f string) bool { return !slices.Contains(listing, f) })
}

func readIgnore(t *testing.T, repo *gittest.Repo) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo.Root(), ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func needsSay(res InstallResult, part string) bool {
	return slices.ContainsFunc(res.Report.NeedsYou, func(s ReportStep) bool {
		return strings.Contains(s.Step+" "+s.Why, part)
	})
}

// TestAWaitingBlockStaysWhereItStands: while the line waits for its yes, no way
// setup runs moves abcd's block or changes what git ignores. The person's own
// lines after the block keep deciding, a line the block lacks is added where the
// block stands, and where that line would hide a file of the person's the block
// stays as it is and the report says so.
func TestAWaitingBlockStaysWhereItStands(t *testing.T) {
	const after = "!/.abcd/\n/.abcd/.work.local/\n"
	block := func(entries string) string {
		return gitignoreBegin + "\n" + gitignoreHeader + "\n" + entries + gitignoreEnd + "\n"
	}
	cases := []struct {
		name string
		// before and want are .gitignore as the person has it and as setup
		// leaves it; an empty want is before.
		before, want string
		memory, said bool
	}{
		{name: "nothing missing", before: block("/.abcd/\n/memory/\n") + after},
		{name: "a line outside already listed", before: block("/.abcd/\n/memory/\n") + after + "/memory/\n"},
		{
			name:   "a missing line added in place",
			before: block("/.abcd/\n") + after,
			want:   block("/.abcd/\n/memory/\n") + after,
		},
		{name: "a missing line that would hide a file", before: block("/.abcd/\n") + after, memory: true, said: true},
	}
	ways := []struct {
		name          string
		yes, terminal bool
	}{
		{name: "yes flag", yes: true, terminal: true},
		{name: "no at the terminal", terminal: true},
		{name: "no terminal"},
	}
	for _, c := range cases {
		for _, way := range ways {
			t.Run(c.name+"/"+way.name, func(t *testing.T) {
				repo := publicRepo(t)
				forceAdd(t, repo, trackedRecord, "# A finding\n")
				repo.Write(".gitignore", c.before)
				mine := []string{untrackedRecord, ".abcd/work/new.md"}
				for _, f := range mine {
					repo.Write(f, "x\n")
				}
				if c.memory {
					mine = append(mine, "memory/session.md")
					repo.Write("memory/session.md", "x\n")
				}
				listed := of(mine, untrackedListing(t, repo))
				if len(listed) != len(mine) {
					t.Fatalf("before the run git lists %q, want every one of %q", listed, mine)
				}
				// A new machine: the run has a change of configuration to approve.
				t.Setenv("ABCD_BIN_TARGET", filepath.Join(t.TempDir(), "bin", "abcd"))
				res, err := Install(repo.Root(), InstallOptions{Yes: way.yes, VerifyProvenance: acceptProvenance},
					&ignorePrompter{terminal: way.terminal})
				if err != nil {
					t.Fatal(err)
				}
				if got := of(mine, untrackedListing(t, repo)); !slices.Equal(got, listed) {
					t.Errorf("git listed %q, and now %q", listed, got)
				}
				repo.Write(".abcd/development/later.md", "x\n")
				if !slices.Contains(untrackedListing(t, repo), ".abcd/development/later.md") {
					t.Error("git hides a new record")
				}
				if want := cmp.Or(c.want, c.before); readIgnore(t, repo) != want {
					t.Errorf(".gitignore is\n%q, want\n%q", readIgnore(t, repo), want)
				}
				if got := needsSay(res, "did not add /memory/"); got != c.said {
					t.Errorf("the report says the line was not added = %v, want %v: %+v", got, c.said, res.Report)
				}
				if slices.ContainsFunc(res.Report.Done, func(line string) bool {
					return strings.Contains(line, "git no longer ignores")
				}) {
					t.Errorf("the report says git ignores less: %q", res.Report.Done)
				}
			})
		}
	}
}

// TestTheQuestionCountsWhatGitWillList: the files the question lists are the
// files git lists once the yes is written, with the ignore files below the root
// and the person's own ignore file read as git reads them.
func TestTheQuestionCountsWhatGitWillList(t *testing.T) {
	repo := publicRepo(t)
	home := os.Getenv("HOME")
	excludes := filepath.Join(home, "myignore")
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(excludes, ".DS_Store\n")
	write(filepath.Join(home, ".gitconfig"), "[core]\n\texcludesFile = "+excludes+"\n")
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(".gitignore", "*.log\n"+readIgnore(t, repo))
	repo.Write(".abcd/development/.gitignore", "!keep.log\n")
	repo.Write(".abcd/development/keep.log", "x\n")
	repo.Write(".abcd/development/drop.log", "x\n")
	repo.Write(".abcd/development/.DS_Store", "x\n")
	repo.Write(".abcd/cache/.gitignore", "*\n")
	repo.Write(".abcd/cache/blob", "x\n")

	before := untrackedListing(t, repo, excludes)
	var listed []string
	p := &ignorePrompter{terminal: true, replace: true}
	p.onLine = func() {
		for _, b := range IgnoreLineInFull(IgnoreLineGapID, repo.Root()) {
			if len(b.Items) > 0 && strings.HasPrefix(b.Items[0], ".abcd/") {
				listed = slices.Clone(b.Items)
			}
		}
	}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times: %+v", len(p.lineAsked), res.Report)
	}
	// Every file listed is one git lists now and did not before, and every file
	// of the fixture that git newly lists is listed.
	now := untrackedListing(t, repo, excludes)
	for _, f := range listed {
		if slices.Contains(before, f) || !slices.Contains(now, f) {
			t.Errorf("the list names %s, which git did not newly list", f)
		}
	}
	for _, f := range []string{".abcd/development/keep.log", ".abcd/development/.gitignore", ".abcd/config.json"} {
		if !slices.Contains(listed, f) {
			t.Errorf("the list lacks %s: %q", f, listed)
		}
	}
	for _, f := range []string{".abcd/development/drop.log", ".abcd/development/.DS_Store", ".abcd/cache/blob"} {
		if slices.Contains(listed, f) || slices.Contains(now, f) {
			t.Errorf("%s: listed %v, git lists it %v", f, slices.Contains(listed, f), slices.Contains(now, f))
		}
	}
}

// TestTheLineIsAskedOnlyWhereTheLocalFolderStaysIgnored: the question is put
// only where git confirms that abcd's local folder stays ignored after a yes;
// elsewhere the line stays and the report says why.
func TestTheLineIsAskedOnlyWhereTheLocalFolderStaysIgnored(t *testing.T) {
	repo := publicRepo(t)
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(".abcd/.gitignore", "!.work.local/\n")
	repo.Write(".abcd/.work.local/private-names.txt", "x\n")
	p := &ignorePrompter{terminal: true, replace: true}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 0 {
		t.Errorf("asked about the line: %q", p.lineAsked)
	}
	wantBlock(t, repo, "/.abcd/", "/memory/")
	if !needsSay(res, ".abcd/.work.local/") || !needsSay(res, "kept the line /.abcd/") {
		t.Errorf("the report does not say why: %+v", res.Report)
	}
}

// TestAfterAYesGitIsAskedAboutTheLocalFolder: a yes is judged again once it is
// written, and a file of abcd's local folder that git lists then is named as
// the person's to act on.
func TestAfterAYesGitIsAskedAboutTheLocalFolder(t *testing.T) {
	repo := publicRepo(t)
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	repo.Write(".abcd/.work.local/private-names.txt", "x\n")
	p := &ignorePrompter{terminal: true, replace: true,
		// The repository differs from the one the question was put about.
		onLine: func() { repo.Write(".abcd/.gitignore", "!.work.local/\n") }}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times", len(p.lineAsked))
	}
	if !needsSay(res, ".abcd/.work.local/private-names.txt") {
		t.Errorf("the report does not name the local file git lists: %+v", res.Report)
	}
}

// TestAYesHoldsForTheBlockThatWasShown: a block that changed while the question
// was open loses nothing, and the report says so.
func TestAYesHoldsForTheBlockThatWasShown(t *testing.T) {
	repo := publicRepo(t)
	forceAdd(t, repo, trackedRecord, "# A finding\n")
	changed := gitignoreBegin + "\n/.abcd/\n/memory/\nsecrets/\n" + gitignoreEnd + "\n"
	p := &ignorePrompter{terminal: true, replace: true, onLine: func() { repo.Write(".gitignore", changed) }}
	res, err := Install(repo.Root(), InstallOptions{VerifyProvenance: acceptProvenance}, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.lineAsked) != 1 {
		t.Fatalf("the line was asked about %d times", len(p.lineAsked))
	}
	if got := readIgnore(t, repo); got != changed {
		t.Errorf(".gitignore is %q, want it as it was changed", got)
	}
	if !needsSay(res, "changed while the question was open") {
		t.Errorf("the report does not say nothing was taken out: %+v", res.Report)
	}
}

// TestTooManyLinesAreNotCompared: past the bound on the lines compared, the
// report says so and points at git status.
func TestTooManyLinesAreNotCompared(t *testing.T) {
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
	var lines strings.Builder
	for i := range 300 {
		lines.WriteString("x" + strconv.Itoa(i) + "/\n")
	}
	repo.Write(".gitignore", gitignoreBegin+"\n.abcd/.work.local/\n/memory/\n"+lines.String()+gitignoreEnd+"\n")
	res, err := Install(repo.Root(), InstallOptions{Yes: true, VerifyProvenance: acceptProvenance}, RefusingPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(res.Report.Done, func(line string) bool {
		return strings.Contains(line, "too many lines to compare") && strings.Contains(line, "git status")
	}) {
		t.Errorf("the report does not say the lines were not compared: %.300q", res.Report.Done)
	}
}
