package matrix

// declaredcheck.go is the check an experiment scores a code copy by where its
// task has no hidden tests: the command the repository itself commits in
// experiment.check (spc-2612160118357936 step 6, dcn-2612160115343130,
// dcn-2612161424522261). The setting is read at the commit the run freezes and
// carried in the declaration, so the plan's digest covers it and what a copy
// writes to its own configuration is never what runs. It runs as hidden tests
// do, in an export of the copy and under their bounds (hiddenrun.go), and
// proves that nothing broke, never that the item was delivered: a copy may
// edit what the check rests on, so such an edit is flagged on its trial, and a
// copy that changed nothing is not a pass.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// ExperimentCheckKey is the repository's own check, a list of words run with
// no shell, read from the .abcd/config.json committed at the commit a run
// freezes and from nowhere else: what a person's machine sets would score the
// same commit otherwise on another one.
const ExperimentCheckKey = "experiment.check"

// ScoreCheck is which kind of check scored a code copy.
type ScoreCheck string

const (
	// ScoredByHiddenTests: the task's hidden tests, which no copy was shown.
	ScoredByHiddenTests ScoreCheck = "hidden_tests"
	// ScoredByDeclaredCheck: the repository's own check (ExperimentCheckKey).
	ScoredByDeclaredCheck ScoreCheck = "declared_check"
)

// called is the kind of check as a sentence names it.
func (s ScoreCheck) called() string {
	if s == ScoredByDeclaredCheck {
		return "declared check"
	}
	return "hidden tests"
}

// Words is the kind of check as a report names it.
func (s ScoreCheck) Words() string {
	switch s {
	case ScoredByHiddenTests:
		return "hidden tests"
	case ScoredByDeclaredCheck:
		return "the repository's own check"
	}
	return "not recorded"
}

// The score details of a copy the declared check scores: one it ran on, and
// one that changed nothing, which it does not run on.
const (
	declaredScoreDetail  = "abcd ran the repository's own check in an export of the copy; the score is that run's exit status"
	unchangedScoreDetail = "the copy changed nothing, so the repository's own check did not run on it, and it is not a pass"
)

// DeclaredCheckConsent is the repository's own check as the plan shows it:
// the tasks it scores, its command, and the sentence saying what abcd does
// with that command.
type DeclaredCheckConsent struct {
	Tasks   []string `json:"tasks"`
	Command []string `json:"command"`
	Consent string   `json:"consent"`
}

// CommandLine is the check's command as the person reads it: its words, each
// that holds a space, a quote or a letter outside ASCII quoted.
func (c DeclaredCheckConsent) CommandLine() string { return commandLine(c.Command) }

// ErrCheckSetting is a repository's own check that is set and cannot be used,
// told apart from a configuration that cannot be read.
var ErrCheckSetting = errors.New(ExperimentCheckKey + " cannot be used")

// ExperimentCheck is the repository's own check as commit sets it, the
// checked-out commit where commit is empty, or nil where it sets none. It
// refuses, naming the setting and its file, one that is not a list of bounded
// plain words, and one whose program could not start: a program not on this
// machine, or a path that is no executable file of the commit, which no copy
// could pass by, or is a link there, whose end is not looked up; each is
// ErrCheckSetting.
func ExperimentCheck(repoRoot, commit string) ([]string, error) {
	if commit == "" {
		commit = "HEAD"
	}
	at, err := gitutil.ResolveCommit(repoRoot, commit)
	if err != nil {
		return nil, err
	}
	s, err := layered.Load(layered.Config, layered.Roots{Repo: repoRoot, RepoAt: at, RepoAtName: at[:12], RepoAtAsStored: true, HomeRefused: true})
	if err != nil {
		return nil, err
	}
	if err := s.Claim("experiment", "check"); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCheckSetting, err)
	}
	found, err := s.Lookup(ExperimentCheckKey)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	refuse := func(err error) ([]string, error) {
		return nil, fmt.Errorf("%s: %w: %w", found[0].Origin, ErrCheckSetting, err)
	}
	words, err := layered.Decode[[]string](found[0].Raw)
	if err != nil {
		return refuse(errors.New(`it is not a list of words, such as ["make", "test"]`))
	}
	if len(words) == 0 {
		return refuse(errors.New("it is empty; name the command that checks the repository, or leave the setting out"))
	}
	if err := commandWords("the command", words); err != nil {
		return refuse(err)
	}
	if err := checkStarts(repoRoot, at, words[0]); err != nil {
		return refuse(err)
	}
	return words, nil
}

// checkStarts refuses a declared check's program that could not start in a
// copy of commit.
func checkStarts(repoRoot, commit, program string) error {
	if !strings.Contains(program, "/") || path.IsAbs(program) {
		return programStarts(repoRoot, program)
	}
	p, ok := insidePath(program)
	if !ok {
		return fmt.Errorf("the program %q is outside the repository", clip(program))
	}
	// The word is a path and never one of git's patterns: the copy's export is
	// asked for it as it stands.
	out, err := reviewGit(context.Background(), repoRoot, maxCommandWord+128, "--literal-pathspecs", "ls-tree", "-z", "--full-tree", commit, "--", p)
	if err != nil {
		return fmt.Errorf("the program %q cannot be looked up in the commit: %w", clip(program), err)
	}
	switch mode, _, _ := strings.Cut(string(out), " "); mode {
	case "100755":
		return nil
	case "120000":
		// One that leads to nothing that runs would fail every copy.
		return fmt.Errorf("the program %q is a link in the commit; name the file it leads to", clip(program))
	default:
		return fmt.Errorf("the program %q is no executable file the commit holds", clip(program))
	}
}

// programStarts refuses a program named by a bare word or a whole path that a
// run scoring a copy could not start, or that would test the person's project
// and not the copy: it is looked up on the search path such a run is given,
// which names nothing inside the checkout and no virtual environment's bin
// folder (runner.SearchPathOutside).
func programStarts(repoRoot, program string) error {
	_, err := lookProgram(runner.SearchPathOutside(os.Getenv("PATH"), repoRoot), program)
	whole := path.IsAbs(program)
	if err == nil && !(whole && runner.OutsideSearchPath(filepath.Dir(program), repoRoot)) {
		return nil
	}
	if _, anywhere := exec.LookPath(program); anywhere != nil {
		return fmt.Errorf("the program %q is not one this machine runs", clip(program))
	}
	where := "is found only in"
	if whole {
		where = "is in"
	}
	return fmt.Errorf("the program %q %s a virtual environment's bin folder or inside this checkout, "+
		"where it would test the project installed there and not the copy; name uv run pytest, "+
		"or a committed script that builds its own environment", clip(program), where)
}

// testCommandsStart refuses a task's test_command whose program a scoring run
// could not start (programStarts), so no run ends on it once a copy is paid
// for. A program named by a path inside the copy is read against its export,
// and is not looked up here.
func testCommandsStart(repoRoot string, d Declaration) error {
	for _, t := range d.Tasks {
		if len(t.TestCommand) == 0 {
			continue
		}
		program := t.TestCommand[0]
		if strings.Contains(program, "/") && !path.IsAbs(program) {
			continue
		}
		if err := programStarts(repoRoot, program); err != nil {
			return fmt.Errorf("task %s: its test_command cannot run: %w", t.ID, err)
		}
	}
	return nil
}

// insidePath is a word as the path it names in a copy's tree, where it names
// one there.
func insidePath(w string) (string, bool) {
	if w == "" || path.IsAbs(w) {
		return "", false
	}
	p := path.Clean(w)
	return p, p != ".." && !strings.HasPrefix(p, "../")
}

// heldToCheck refuses an experiment's declaration that carries another check
// than the commit its plan is pinned at sets: the commit checked out can move
// between the reading and the lab.
func heldToCheck(repoRoot, commit string, carried []string) error {
	set, err := ExperimentCheck(repoRoot, commit)
	if err != nil {
		return err
	}
	if !slices.Equal(set, carried) {
		return fmt.Errorf("the declaration's check `%s` is not the one %s sets at the commit the run freezes, `%s`; plan the experiment again",
			commandLine(carried), ExperimentCheckKey, commandLine(set))
	}
	return nil
}

// declaredCheckOf is the repository's own check with the line the person
// consents to, nil where it scores no task of d.
func declaredCheckOf(d Declaration) *DeclaredCheckConsent {
	var tasks []string
	for _, t := range d.Tasks {
		if t.scoredByDeclared(d) {
			tasks = append(tasks, t.ID)
		}
	}
	if len(tasks) == 0 {
		return nil
	}
	return &DeclaredCheckConsent{Tasks: tasks, Command: slices.Clone(d.Experiment.Check),
		Consent: fmt.Sprintf("abcd will run each copy's code of %s with `%s`, the repository's own check (%s at the frozen commit), in an export of the copy, never in its clone, "+
			"as this account and not sandboxed; a code copy's result is that run's exit status, and a copy that edited a test, or a file or folder the check rests on, is counted and flagged",
			strings.Join(tasks, ", "), commandLine(d.Experiment.Check), ExperimentCheckKey)}
}

// scoredByDeclared reports whether the repository's own check, carried in d,
// scores task t: a code task that names no hidden tests.
func (t Task) scoredByDeclared(d Declaration) bool {
	return t.Kind == KindCode && t.HiddenTests == "" && d.Experiment != nil && len(d.Experiment.Check) > 0
}

// copyChecks is what abcd scores a code task's copies by: its hidden tests as
// the run placed them, or the repository's own check, and the command.
type copyChecks struct {
	by      ScoreCheck
	tests   []ContentRef
	command []string
}

// checksOf is what abcd scores task's copies by, hidden being its hidden tests
// as the run placed them, or nil where it runs nothing of its own and the host
// reports the result.
func checksOf(d Declaration, task Task, hidden []ContentRef) *copyChecks {
	switch {
	case hidden != nil:
		return &copyChecks{by: ScoredByHiddenTests, tests: hidden, command: task.TestCommand}
	case task.scoredByDeclared(d):
		return &copyChecks{by: ScoredByDeclaredCheck, command: d.Experiment.Check}
	}
	return nil
}

// programReads is what a program reads by default to settle what it runs, in
// the directory it is started in or one its words name. It holds the programs
// a repository's check is commonly started by; a file only another file names
// (an included makefile, a script the Makefile runs) is not followed.
var programReads = map[string][]string{
	"make":  {"GNUmakefile", "makefile", "Makefile"},
	"gmake": {"GNUmakefile", "makefile", "Makefile"},
	"just":  {"justfile", ".justfile", "Justfile"},
	"npm":   {"package.json"},
	"pnpm":  {"package.json"},
	"yarn":  {"package.json"},
	"bun":   {"package.json"},
	"go":    {"go.mod", "go.work"},
	"cargo": {"Cargo.toml"},
}

// restsOn is every path in a copy's tree the check command rests on: those its
// words name, and those a program among them reads by default. A word is read
// whole and in its parts, so a file named after an option's = or inside a
// line handed to a shell is found. A path that names no file costs nothing.
func restsOn(command []string) []string {
	var words []string
	for _, w := range command {
		words = append(words, w)
		words = append(words, strings.FieldsFunc(w, func(r rune) bool { return strings.ContainsRune(" \t;&|()<>\"'`=,", r) })...)
	}
	seen := map[string]bool{}
	var out []string
	add := func(w string) {
		if p, ok := insidePath(w); ok && p != "." && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, w := range words {
		add(w)
		for _, name := range programReads[path.Base(w)] {
			add(name)
			for _, dir := range words {
				if p, ok := insidePath(dir); ok {
					add(p + "/" + name)
				}
			}
		}
	}
	return out
}

// addedPath reports whether the copy's tree, opened at root, holds a file or a
// folder at p that the frozen commit does not: a folder at a word's path can
// stand for what the program was asked to make, as `make test` takes one called
// test. On a filesystem that folds letter case, a frozen path under another
// spelling is not added, nor is a folder that is another repository's place. A
// word too long to be a file's name, as a line handed to a shell can be, names
// no path.
func addedPath(root *os.Root, p string, tree frozenTree) (bool, error) {
	fi, err := root.Lstat(filepath.FromSlash(p))
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.ENAMETOOLONG) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	depth := strings.Count(p, "/") + 1
	held := func(other string) bool {
		if fi.IsDir() {
			segs := strings.Split(other, "/")
			other = strings.Join(segs[:min(depth, len(segs))], "/")
		}
		if !strings.EqualFold(other, p) {
			return false
		}
		ofi, err := root.Lstat(filepath.FromSlash(other))
		return err == nil && os.SameFile(fi, ofi)
	}
	for other := range tree.files {
		if held(other) {
			return false, nil
		}
	}
	return !slices.ContainsFunc(tree.modules, held), nil
}

// unchangedCopy reports whether the copy at clone changed nothing of frozen:
// git, run from the check's own scratch repository (cloneView), finds no file
// changed, deleted or added. A file the tree's own ignore rules name, which a
// build or a test run leaves behind, is no change.
func unchangedCopy(ctx context.Context, repoRoot, clone, frozen string) (bool, error) {
	root, err := os.OpenRoot(clone)
	if err != nil {
		return false, errors.New("the copy's clone could not be opened")
	}
	defer root.Close()
	base, done, err := cloneView(ctx, repoRoot, root, clone, frozen)
	if err != nil {
		return false, err
	}
	defer done()
	for _, ask := range [][]string{
		{"diff", "--name-only", "-z", "--no-renames"},
		{"ls-files", "--others", "--exclude-standard", "--directory", "-z"},
	} {
		out, err := gitRawCtx(ctx, checkGitBound, append(slices.Clone(base), ask...)...)
		if err != nil || len(out) > 0 {
			return false, err
		}
	}
	return true, nil
}

// scoreUnchanged is made copy t, which the declared check is to score, as a
// copy that did not pass where it changed nothing, as unexamined where whether
// it did cannot be told, and as it was otherwise.
func scoreUnchanged(repoRoot, clone string, t TrialRecord) TrialRecord {
	ctx, cancel := context.WithTimeout(context.Background(), complianceDeadline)
	defer cancel()
	switch same, err := unchangedCopy(ctx, repoRoot, clone, t.FrozenCommit); {
	case err != nil:
		t.Status, t.Reason = StatusUnexamined, "whether the copy changed anything could not be told, so the repository's own check did not run on it"
	case same:
		t.Status, t.Reason = StatusFailed, "the copy changed nothing, which is not a pass"
		t.Score = &Score{Passed: 0, Total: 1, Detail: unchangedScoreDetail}
	}
	return t
}

// changedNothing reports whether t is a copy scoreUnchanged scored.
func (t TrialRecord) changedNothing() bool {
	return t.ScoredBy == ScoredByDeclaredCheck && t.Score != nil && t.Score.Detail == unchangedScoreDetail
}

// CheckUsed is the kind of check that scored the copy, or was to: its task's
// hidden tests, abcd's run of them or the host's report, or the repository's
// own check; "" for a trial no check scores.
func (t TrialRecord) CheckUsed() ScoreCheck {
	switch {
	case t.ScoredBy != "":
		return t.ScoredBy
	case t.AbcdRanHiddenTests() || t.Score != nil:
		return ScoredByHiddenTests
	}
	return ""
}

// abcdScores reports whether the copy's score is abcd's own to make, by either
// kind of check.
func (t TrialRecord) abcdScores() bool {
	return t.AbcdRanHiddenTests() || t.ScoredBy == ScoredByDeclaredCheck
}
