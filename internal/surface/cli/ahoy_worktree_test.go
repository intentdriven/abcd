package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/embargo/storepath"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// `abcd ahoy worktree` is the worktree store's front door
// (spc-2609301811532881): bare and `list` render the repository's worktrees
// and its lane, `list --all` every lane on the machine. The core judges the
// rows and masks every string in them; this door lays them out.

// worktreeFixture is a repository with one commit under a fresh HOME, the
// caller standing in it, and the forge answering nothing.
func worktreeFixture(t *testing.T) *gittest.Repo {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	repo := newRepo(t)
	repo.Write("a.txt", "a\n")
	repo.Commit("one")
	t.Chdir(repo.Root())
	prev := worktreeForge
	worktreeForge = func(string, ...string) (string, error) { return "", errors.New("no git remotes found") }
	t.Cleanup(func() { worktreeForge = prev })
	return repo
}

// laneWorktree adds the worktree name to repo's lane on a new branch.
func laneWorktree(t *testing.T, repo *gittest.Repo, name string) string {
	t.Helper()
	base := repo.Git("rev-parse", "main")
	got, err := worktree.Add(repo.Root(), worktree.AddOptions{Name: name, Base: base,
		Git: func(dir string, args ...string) (string, error) { return gitutil.Run(dir, args...) }})
	if err != nil {
		t.Fatal(err)
	}
	return got.Path
}

// runWorktree runs `ahoy worktree` with args and returns what it printed and
// the exit code it asked for.
func runWorktree(t *testing.T, asJSON bool, args ...string) (string, int) {
	t.Helper()
	// A prune stands on its dry run (iss-2611281623098395): run it first, as a
	// person does, so the test reaches the prune it tests. A test of the gate
	// runs the front door without this harness (previewgate_apply_test.go).
	if dry := previewOf(append([]string{"ahoy", "worktree"}, args...)); dry != nil {
		pre := newAhoyWorktreeCommand(&asJSON)
		pre.SetOut(io.Discard)
		pre.SetErr(io.Discard)
		pre.SetArgs(dry[2:])
		_ = pre.Execute()
	}
	cmd := newAhoyWorktreeCommand(&asJSON)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	code := 0
	if err != nil {
		code = 1
		var coded interface{ ExitCode() int }
		if errors.As(err, &coded) {
			code = coded.ExitCode()
		}
		out.WriteString(err.Error())
	}
	return out.String(), code
}

// TestAhoyWorktreeListEscapesGitsReasons: a lock reason carrying an escape
// sequence and a line break reaches neither form raw, so it can neither
// recolour the terminal nor forge a row of its own.
func TestAhoyWorktreeListEscapesGitsReasons(t *testing.T) {
	repo := worktreeFixture(t)
	p := laneWorktree(t, repo, "held")
	repo.Git("worktree", "lock", "--reason", "paused\x1b[31m red\nforged  row  clean", p)

	text, code := runWorktree(t, false)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, text)
	}
	if strings.ContainsAny(text, "\x1b\x9b") || !strings.Contains(text, "locked: paused?[31m red?forged  row  clean") {
		t.Fatalf("the text form masks the reason in its row:\n%q", text)
	}
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if strings.HasPrefix(line, "forged") {
			t.Fatalf("the reason forged a line of its own:\n%s", text)
		}
	}
	if !strings.Contains(text, "no forge answered") {
		t.Fatalf("the run says once that the forge did not answer:\n%s", text)
	}

	js, code := runWorktree(t, true, "list")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, js)
	}
	if strings.Contains(js, `\u001b`) || strings.Contains(js, `\n`) {
		t.Fatalf("the JSON form carries the masked reason:\n%s", js)
	}
	var got worktree.Listing
	if err := json.Unmarshal([]byte(js), &got); err != nil {
		t.Fatalf("%v\n%s", err, js)
	}
	if len(got.Worktrees) != 1 || got.Worktrees[0].LockReason != "paused?[31m red?forged  row  clean" {
		t.Fatalf("the row: %+v", got.Worktrees)
	}
}

// TestAhoyWorktreeListNeverPrintsTheAbsolutePath: the row's absolute path is
// for a caller that acts on it, and reaches neither the text nor the JSON form
// of list, for a worktree inside HOME or outside it.
func TestAhoyWorktreeListNeverPrintsTheAbsolutePath(t *testing.T) {
	repo := worktreeFixture(t)
	laneWorktree(t, repo, "inside")
	repo.Git("worktree", "add", "-q", "--detach", filepath.Join(filepath.Dir(repo.Root()), "outside"))
	got, err := worktree.List(repo.Root(), worktree.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var abs []string
	for _, r := range got.Worktrees {
		if r.Abs == "" {
			t.Fatalf("%s carries no absolute path", r.Name)
		}
		abs = append(abs, r.Abs, fsutil.RealExistingPath(r.Abs))
	}
	if len(got.Worktrees) != 2 {
		t.Fatalf("two rows: %+v", got.Worktrees)
	}
	for _, asJSON := range []bool{false, true} {
		out, code := runWorktree(t, asJSON, "list")
		if code != 0 {
			t.Fatalf("json=%v: exit %d:\n%s", asJSON, code, out)
		}
		for _, a := range abs {
			if strings.Contains(out, a) {
				t.Fatalf("json=%v: %s reached the output:\n%s", asJSON, a, out)
			}
		}
	}
}

// TestAhoyWorktreeListAllEmitsArrays: --all walks the store, and the JSON
// form's collections are arrays, never null, an empty store included.
func TestAhoyWorktreeListAllEmitsArrays(t *testing.T) {
	repo := worktreeFixture(t)
	js, code := runWorktree(t, true, "list", "--all")
	if code != 0 || !strings.Contains(js, `"lanes": []`) {
		t.Fatalf("an empty store lists no lanes as an array (exit %d):\n%s", code, js)
	}
	laneWorktree(t, repo, "wt")
	js, code = runWorktree(t, true, "list", "--all")
	var got worktree.AllListing
	if err := json.Unmarshal([]byte(js), &got); err != nil || code != 0 {
		t.Fatalf("exit %d, %v\n%s", code, err, js)
	}
	if len(got.Lanes) != 1 || len(got.Lanes[0].Worktrees) != 1 || got.Lanes[0].Worktrees[0].Name != "wt" {
		t.Fatalf("one lane holding wt: %+v", got.Lanes)
	}
	text, code := runWorktree(t, false, "list", "--all")
	if code != 0 || !strings.Contains(text, "wt") || !strings.Contains(text, got.Lanes[0].Key) {
		t.Fatalf("the text form names the lane and its worktree (exit %d):\n%s", code, text)
	}
}

// rootCommit is repo's root commit, the key its lane is named by.
func rootCommit(t *testing.T, repo *gittest.Repo) string {
	t.Helper()
	return strings.TrimSpace(repo.Git("rev-list", "--max-parents=0", "HEAD"))
}

// writeRegistry writes body as ~/.abcd.noindex/history/index.json under the
// fixture's HOME, with the modes abcd gives its own home.
func writeRegistry(t *testing.T, body string) {
	t.Helper()
	dir := filepath.Join(os.Getenv("HOME"), filepath.FromSlash(abcdhome.Rel("history")))
	if err := os.MkdirAll(dir, abcdhome.DirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte(body), abcdhome.FileMode); err != nil {
		t.Fatal(err)
	}
}

// twoLanes lays one worktree in the lane of the fixture's repository and one
// in the lane of a second repository, and returns both root commits.
func twoLanes(t *testing.T) (string, string) {
	t.Helper()
	alpha := worktreeFixture(t)
	laneWorktree(t, alpha, "wa")
	beta := newRepo(t)
	beta.Write("b.txt", "b\n")
	beta.Commit("one")
	laneWorktree(t, beta, "wb")
	return rootCommit(t, alpha), rootCommit(t, beta)
}

// listAllLabels runs `list --all` in both forms and returns each lane's label
// by key and the note from the JSON form, and the text form.
func listAllLabels(t *testing.T) (map[string]string, string, string) {
	t.Helper()
	js, code := runWorktree(t, true, "list", "--all")
	var got worktree.AllListing
	if err := json.Unmarshal([]byte(js), &got); err != nil || code != 0 {
		t.Fatalf("exit %d, %v\n%s", code, err, js)
	}
	labels := map[string]string{}
	for _, l := range got.Lanes {
		labels[l.Key] = l.Label
	}
	text, code := runWorktree(t, false, "list", "--all")
	if code != 0 {
		t.Fatalf("text form: exit %d\n%s", code, text)
	}
	return labels, got.ForgeNote, text
}

// TestAhoyWorktreeListAllLabelsRegisteredLanes is itd-2609091014076309's
// ac-7 at the door: a lane whose root commit is registered in
// ~/.abcd.noindex/history/index.json is shown under the registry's name, an
// unregistered one under its root commit, and a registry path that no longer
// exists changes nothing.
func TestAhoyWorktreeListAllLabelsRegisteredLanes(t *testing.T) {
	alpha, beta := twoLanes(t)
	writeRegistry(t, `{"schema": 1, "repos": [{"root_commit": "`+alpha+`", "name": "alpha-repo", "path": "/no/such/checkout", "status": "active"}]}`)
	labels, note, text := listAllLabels(t)
	if strings.Contains(note, registryUnreadNote) {
		t.Fatalf("a readable registry adds no note: %q", note)
	}
	if labels[alpha] != "alpha-repo" {
		t.Fatalf("the registered lane is shown under its registry name, got %q: %v", labels[alpha], labels)
	}
	if labels[beta] != beta {
		t.Fatalf("the unregistered lane is shown under its root commit, got %q: %v", labels[beta], labels)
	}
	if !strings.Contains(text, "alpha-repo ("+alpha+")") {
		t.Fatalf("the text form heads the registered lane with its name and key:\n%s", text)
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, beta) && line != beta {
			t.Fatalf("the unregistered lane is headed by its key alone, got %q:\n%s", line, text)
		}
	}
}

// TestAhoyWorktreeListAllWithoutARegistry: a registry that is absent,
// malformed, not a regular file or reached through a symlinked history
// directory labels no lane: every lane is shown under its root commit and the
// listing does not fail. A registry that is there but cannot be read or is
// refused adds one note, naming no path, in both forms; an absent one adds
// none.
func TestAhoyWorktreeListAllWithoutARegistry(t *testing.T) {
	unread := map[string]bool{"absent": false, "malformed": true, "not a regular file": true, "symlinked history": true}
	cases := map[string]func(t *testing.T, alpha string){
		"absent": func(*testing.T, string) {},
		"malformed": func(t *testing.T, alpha string) {
			writeRegistry(t, `{"repos": [{"root_commit": "`+alpha+`", "name": "alpha-repo"`)
		},
		"not a regular file": func(t *testing.T, _ string) {
			dir := filepath.Join(os.Getenv("HOME"), filepath.FromSlash(abcdhome.Rel("history")), "index.json")
			if err := os.MkdirAll(dir, abcdhome.DirMode); err != nil {
				t.Fatal(err)
			}
		},
		"symlinked history": func(t *testing.T, alpha string) {
			elsewhere := t.TempDir()
			body := `{"schema": 1, "repos": [{"root_commit": "` + alpha + `", "name": "alpha-repo"}]}`
			if err := os.WriteFile(filepath.Join(elsewhere, "index.json"), []byte(body), abcdhome.FileMode); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(os.Getenv("HOME"), filepath.FromSlash(abcdhome.Rel("history")))
			if err := os.Symlink(elsewhere, link); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, arrange := range cases {
		t.Run(name, func(t *testing.T) {
			alpha, beta := twoLanes(t)
			arrange(t, alpha)
			labels, note, text := listAllLabels(t)
			if len(labels) != 2 || labels[alpha] != alpha || labels[beta] != beta {
				t.Fatalf("every lane is shown under its root commit: %v", labels)
			}
			if got := strings.Contains(note, registryUnreadNote); got != unread[name] {
				t.Fatalf("the registry note is present=%v, want %v: %q", got, unread[name], note)
			}
			if got := strings.Contains(text, "note: "+registryUnreadNote); got != unread[name] {
				t.Fatalf("the text form's registry note is present=%v, want %v:\n%s", got, unread[name], text)
			}
			for _, leak := range []string{os.Getenv("HOME"), "index.json", "history"} {
				if strings.Contains(note, leak) {
					t.Fatalf("the note names %q: %q", leak, note)
				}
			}
		})
	}
}

// TestAhoyWorktreeListAllReadsTheRegistryFromTheMachineHome: inside a walled
// stage the process's HOME is the stage's, while the lanes are listed from the
// person's home (abcdhome.MachineHome). The registry is read from that same
// home, so a lane is named from the person's registry, never the stage's.
func TestAhoyWorktreeListAllReadsTheRegistryFromTheMachineHome(t *testing.T) {
	alpha, beta := twoLanes(t)
	person := os.Getenv("HOME")
	writeRegistry(t, `{"schema": 1, "repos": [{"root_commit": "`+alpha+`", "name": "person-name"}]}`)
	stage := t.TempDir()
	t.Setenv("HOME", stage)
	t.Setenv(abcdhome.StageHomeEnv, stage)
	t.Setenv(abcdhome.PersonHomeEnv, person)
	writeRegistry(t, `{"schema": 1, "repos": [{"root_commit": "`+alpha+`", "name": "stage-name"}, {"root_commit": "`+beta+`", "name": "stage-beta"}]}`)
	if got, err := abcdhome.MachineHome(); err != nil || got != person {
		t.Fatalf("the fixture's machine home is %q (%v), want the person's %q", got, err, person)
	}
	labels, note, _ := listAllLabels(t)
	if labels[alpha] != "person-name" || labels[beta] != beta {
		t.Fatalf("the lanes are named from the person's registry alone: %v", labels)
	}
	if strings.Contains(note, registryUnreadNote) {
		t.Fatalf("a readable registry adds no note: %q", note)
	}
}

// TestAhoyWorktreeRefusesOutsideARepository: a fault exits 2.
func TestAhoyWorktreeRefusesOutsideARepository(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())
	if out, code := runWorktree(t, false, "list"); code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, out)
	}
}

// mergedLaneWorktree adds name to the lane with a commit of its own and
// fast-forwards main over it: merged and clean.
func mergedLaneWorktree(t *testing.T, repo *gittest.Repo, name string) string {
	t.Helper()
	p := laneWorktree(t, repo, name)
	repo.Git("-C", p, "commit", "-q", "--allow-empty", "-m", "work on "+name)
	repo.Git("merge", "-q", "--ff-only", name)
	return p
}

// TestAhoyWorktreePruneExitCodes is decision 8: 1 when the run reclaimed
// nothing, an empty lane included; 0 once one worktree is reclaimed; a dry
// run answers the code the real run would, and --json carries the rows.
func TestAhoyWorktreePruneExitCodes(t *testing.T) {
	repo := worktreeFixture(t)
	if out, code := runWorktree(t, false, "prune"); code != 1 {
		t.Fatalf("an empty lane: exit %d, want 1:\n%s", code, out)
	}
	work := laneWorktree(t, repo, "work")
	repo.Git("-C", work, "commit", "-q", "--allow-empty", "-m", "unmerged work")
	if out, code := runWorktree(t, false, "prune"); code != 1 || !strings.Contains(out, "work") || !strings.Contains(out, "unmerged") {
		t.Fatalf("an unmerged worktree is kept: exit %d:\n%s", code, out)
	}
	done := mergedLaneWorktree(t, repo, "done")

	js, code := runWorktree(t, true, "prune", "--dry-run")
	if code != 0 {
		t.Fatalf("a dry run answers the real run's code: exit %d:\n%s", code, js)
	}
	var dry worktree.Pruned
	if err := json.Unmarshal([]byte(js), &dry); err != nil || !dry.DryRun || len(dry.Rows) != 2 {
		t.Fatalf("the dry run's rows (%v):\n%s", err, js)
	}
	if _, err := gitutil.Run(done, "rev-parse", "HEAD"); err != nil {
		t.Fatalf("a dry run removes nothing: %v", err)
	}
	text, code := runWorktree(t, false, "prune")
	if code != 0 || !strings.Contains(text, "done") || !strings.Contains(text, "reclaimed") {
		t.Fatalf("a merged clean worktree is reclaimed: exit %d:\n%s", code, text)
	}
}

// shippedWorktreeTrimCache is the trim prune ships with; TestMain keeps it and
// stands in for it, so only a test that sets a temporary GOCACHE runs it.
var shippedWorktreeTrimCache func([]string, bool, time.Time) worktree.CacheTrim

// shippedLaneOpened is what the binary hands the build loop to call when it makes
// a lane; TestMain keeps it and clears the loop's, so no test starts a real trim.
var shippedLaneOpened func(string, string)

// tempGoCacheEntries has `go env GOCACHE` name a temporary directory holding one
// old entry of five bytes and one fresh entry, and restores the shipping trim
// for this test, with a limit nothing fits under so the old entry goes. It
// answers the two entries' paths.
func tempGoCacheEntries(t *testing.T) (cache, old, fresh string) {
	t.Helper()
	cache = t.TempDir()
	t.Setenv("GOCACHE", cache)
	prev := worktreeTrimCache
	worktreeTrimCache = func(_ []string, dry bool, now time.Time) worktree.CacheTrim {
		return worktree.TrimGoCacheToForTest(tinyCacheLimit, dry, now)
	}
	t.Cleanup(func() { worktreeTrimCache = prev })
	if err := os.WriteFile(filepath.Join(cache, "README"), []byte("This directory holds cached build artifacts from the Go build system.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(cache, "ab"), 0o755); err != nil {
		t.Fatal(err)
	}
	old, fresh = filepath.Join(cache, "ab", "abc123-d"), filepath.Join(cache, "ab", "def456-a")
	if err := os.WriteFile(old, []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fresh, []byte("fresh"), 0o644); err != nil {
		t.Fatal(err)
	}
	stale := time.Now().Add(-worktree.CacheTrimKeep - 2*time.Hour)
	if err := os.Chtimes(old, stale, stale); err != nil {
		t.Fatal(err)
	}
	return cache, old, fresh
}

func fileExists(p string) bool { _, err := os.Lstat(p); return err == nil }

// TestAhoyWorktreePruneTrimsTheGoCache: a removal trims and says so, in both
// renderings; a dry run says the same and deletes nothing; a run that removes
// nothing leaves the cache and says nothing of it.
func TestAhoyWorktreePruneTrimsTheGoCache(t *testing.T) {
	repo := worktreeFixture(t)
	cache, old, fresh := tempGoCacheEntries(t)

	if out, code := runWorktree(t, false, "prune"); code != 1 || strings.Contains(out, "go build cache") || !fileExists(old) {
		t.Fatalf("no worktree went, so no trim: exit %d:\n%s", code, out)
	}

	mergedLaneWorktree(t, repo, "done")
	dry, code := runWorktree(t, false, "prune", "--dry-run")
	if code != 0 || !strings.Contains(dry, "would remove 1 entry, freeing 5 B, leaving 5 B of a limit of 5 B") {
		t.Fatalf("the dry run says what would go: exit %d:\n%s", code, dry)
	}
	if !fileExists(old) || !fileExists(fresh) {
		t.Fatal("a dry run deletes nothing")
	}
	js, code := runWorktree(t, true, "prune", "--dry-run")
	var dryJSON worktree.Pruned
	if err := json.Unmarshal([]byte(js), &dryJSON); err != nil || code != 0 || dryJSON.CacheTrim == nil || dryJSON.CacheTrim.EntriesRemoved != 1 {
		t.Fatalf("the dry run's JSON (%v), exit %d:\n%s", err, code, js)
	}

	js, code = runWorktree(t, true, "prune")
	var got worktree.Pruned
	if err := json.Unmarshal([]byte(js), &got); err != nil || code != 0 {
		t.Fatalf("the run's JSON (%v), exit %d:\n%s", err, code, js)
	}
	if tr := got.CacheTrim; tr == nil || tr.EntriesRemoved != 1 || tr.BytesFreed != 5 || tr.Path != cache || tr.LimitBytes != tinyCacheLimit || tr.LeftBytes != 5 || tr.KeepHours != 3 {
		t.Fatalf("the trim in the JSON: %+v\n%s", got.CacheTrim, js)
	}
	if fileExists(old) || !fileExists(fresh) {
		t.Fatal("the old entry goes and the fresh one stays")
	}
}

// TestAhoyWorktreePrunePrintsTheTrim: the line a real run prints, and a real
// run's exit code when the trim has nothing to work on.
func TestAhoyWorktreePrunePrintsTheTrim(t *testing.T) {
	repo := worktreeFixture(t)
	_, old, _ := tempGoCacheEntries(t)
	mergedLaneWorktree(t, repo, "done")

	out, code := runWorktree(t, false, "prune")

	if code != 0 || !strings.Contains(out, "removed 1 entry, 5 B freed, 5 B left of a limit of 5 B") || fileExists(old) {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}

// TestAhoyWorktreePruneSkipsAMissingGoCache: one line, and the prune succeeds.
func TestAhoyWorktreePruneSkipsAMissingGoCache(t *testing.T) {
	repo := worktreeFixture(t)
	tempGoCacheEntries(t)
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "nope"))
	mergedLaneWorktree(t, repo, "done")

	out, code := runWorktree(t, false, "prune")

	if code != 0 || !strings.Contains(out, "reclaimed") || strings.Count(out, "go build cache not trimmed: ") != 1 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}

// TestAhoyWorktreePruneSurvivesAFailingTrim: entries the trim could not remove
// are named and the prune still answers 0.
func TestAhoyWorktreePruneSurvivesAFailingTrim(t *testing.T) {
	repo := worktreeFixture(t)
	prev := worktreeTrimCache
	worktreeTrimCache = func([]string, bool, time.Time) worktree.CacheTrim {
		return worktree.CacheTrim{Path: "cache", Failed: 3}
	}
	t.Cleanup(func() { worktreeTrimCache = prev })
	mergedLaneWorktree(t, repo, "done")

	out, code := runWorktree(t, false, "prune")

	if code != 0 || !strings.Contains(out, "3 could not be read or removed") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}

// TestAhoyWorktreePruneRefusesAStoreItCannotTrust is criterion 12 at the
// door: exit 2, nothing removed.
func TestAhoyWorktreePruneRefusesAStoreItCannotTrust(t *testing.T) {
	repo := worktreeFixture(t)
	done := mergedLaneWorktree(t, repo, "done")
	l, err := worktree.LaneFor(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(l.Dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if out, code := runWorktree(t, false, "prune"); code != 2 || !strings.Contains(out, "writable by its group or by every user") {
		t.Fatalf("exit %d, want 2:\n%s", code, out)
	}
	if _, err := os.Stat(done); err != nil {
		t.Fatalf("nothing is removed: %v", err)
	}
}

// TestAhoyWorktreePruneKeepsWhatTheLoopHolds: the door hands prune the build
// loop's own reader, and a run whose state cannot be read holds every
// worktree named after it.
func TestAhoyWorktreePruneKeepsWhatTheLoopHolds(t *testing.T) {
	repo := worktreeFixture(t)
	busy := mergedLaneWorktree(t, repo, "run-0000000000000007-lane-1")
	repo.Write(".abcd/.work.local/run/run-0000000000000007/state.json", "not a state file\n")
	out, code := runWorktree(t, false, "prune")
	if code != 1 || !strings.Contains(out, "held by the build loop's run run-0000000000000007") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if _, err := os.Stat(busy); err != nil {
		t.Fatalf("the held worktree stands: %v", err)
	}
}

// TestAhoyWorktreePruneRedactsFileNamesInItsReasons: a file the archive
// cannot take is named in the kept row's reason, and that name passes the
// same redaction as the files themselves, in the text and the JSON forms.
func TestAhoyWorktreePruneRedactsFileNamesInItsReasons(t *testing.T) {
	token := "ghp_" + strings.Repeat("a", 40)
	for name, content := range map[string][]byte{
		"binary":    {0, 1, 2, 0xff},
		"oversized": bytes.Repeat([]byte("x"), 4<<20+1),
	} {
		t.Run(name, func(t *testing.T) {
			repo := worktreeFixture(t)
			repo.Write(".gitignore", ".abcd/.work.local/\n")
			repo.Commit("ignore the local tier")
			p := mergedLaneWorktree(t, repo, "kept")
			tier := filepath.Join(p, ".abcd", ".work.local")
			if err := os.MkdirAll(tier, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(tier, "note-"+token+".bin"), content, 0o644); err != nil {
				t.Fatal(err)
			}
			for _, asJSON := range []bool{false, true} {
				out, code := runWorktree(t, asJSON, "prune")
				if code != 1 || !strings.Contains(out, "notes could not be archived") {
					t.Fatalf("json=%v: the worktree is kept (exit %d):\n%s", asJSON, code, out)
				}
				if strings.Contains(out, token) {
					t.Fatalf("json=%v: the file name reached the output unredacted:\n%s", asJSON, out)
				}
			}
		})
	}
}

// worktreeDaysOn sets the door's clock days past now, for one test.
func worktreeDaysOn(t *testing.T, days int) {
	t.Helper()
	prev := worktreeNow
	worktreeNow = func() time.Time { return time.Now().AddDate(0, 0, days) }
	t.Cleanup(func() { worktreeNow = prev })
}

// TestAhoyWorktreePruneListsAndNamesQuietCandidates is criterion 11 at the
// door: fifteen days on, a quiet candidate is listed with its dossier, dirty
// state first, and left (exit 1); `--yes <name>` removes that one alone
// (exit 0); a name not in the lane refuses the run (exit 2), nothing removed.
func TestAhoyWorktreePruneListsAndNamesQuietCandidates(t *testing.T) {
	repo := worktreeFixture(t)
	gone := laneWorktree(t, repo, "gone")
	repo.Git("-C", gone, "commit", "-q", "--allow-empty", "-m", "try the idea (itd-2609091014076309)")
	stay := laneWorktree(t, repo, "stay")
	worktreeDaysOn(t, 15)

	out, code := runWorktree(t, false, "prune")
	if code != 1 || !strings.Contains(out, "quiet  gone") || !strings.Contains(out, "quiet  stay") {
		t.Fatalf("both are quiet candidates, left in place (exit %d):\n%s", code, out)
	}
	at := func(s string) int {
		i := strings.Index(out, s)
		if i < 0 {
			t.Fatalf("the dossier carries %q:\n%s", s, out)
		}
		return i
	}
	if !(at("dirty: none") < at("commits: 1 not on the default branch") && at("commits: 1") < at("try the idea") &&
		at("try the idea") < at("records: itd-2609091014076309") && at("records:") < at("last activity: ") &&
		at("last activity: ") < at("next: open a pull request")) {
		t.Fatalf("the dossier's order, dirty state first:\n%s", out)
	}
	for _, p := range []string{gone, stay} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("a candidate no one named stands: %v", err)
		}
	}

	if out, code := runWorktree(t, false, "prune", "--yes", "gone", "--yes", "nope"); code != 2 || !strings.Contains(out, "nope") {
		t.Fatalf("a name not in the lane refuses the run (exit %d):\n%s", code, out)
	}
	if _, err := os.Stat(gone); err != nil {
		t.Fatalf("a refused run removes nothing: %v", err)
	}

	js, code := runWorktree(t, true, "prune", "--yes", "gone")
	var got worktree.Pruned
	if err := json.Unmarshal([]byte(js), &got); err != nil || code != 0 {
		t.Fatalf("exit %d (%v):\n%s", code, err, js)
	}
	for _, r := range got.Rows {
		switch {
		case r.Name == "gone" && r.Outcome != worktree.OutcomeReclaimed:
			t.Errorf("the named candidate is reclaimed: %+v", r)
		case r.Name == "stay" && (r.Outcome != worktree.OutcomeQuiet || r.Dossier == nil):
			t.Errorf("the other candidate is listed and left: %+v", r)
		}
	}
	if _, err := os.Stat(gone); err == nil {
		t.Fatal("the named candidate is removed")
	}
	if _, err := os.Stat(stay); err != nil {
		t.Fatalf("the other candidate stands: %v", err)
	}
}

// TestAhoyWorktreePruneReadsTheQuietWindow: the door reads
// worktrees.quiet_days through the layered resolver, so a window wider than
// the quiet spell lists no candidate, and a bad value refuses the run naming
// its file before anything is judged.
func TestAhoyWorktreePruneReadsTheQuietWindow(t *testing.T) {
	repo := worktreeFixture(t)
	idle := laneWorktree(t, repo, "idle")
	worktreeDaysOn(t, 15)

	repo.Write(".abcd/config.json", `{"worktrees":{"quiet_days":20}}`)
	if out, code := runWorktree(t, false, "prune"); code != 1 || strings.Contains(out, "quiet  idle") || !strings.Contains(out, "unmerged") {
		t.Fatalf("a twenty-day window lists no candidate (exit %d):\n%s", code, out)
	}
	for _, bad := range []string{`{"worktrees":{"quiet_days":0}}`, `{"worktrees":{"quiet_dayz":3}}`} {
		repo.Write(".abcd/config.json", bad)
		out, code := runWorktree(t, false, "prune", "--yes", "idle")
		if code != 2 || !strings.Contains(out, ".abcd/config.json") {
			t.Fatalf("%s refuses the run naming its file (exit %d):\n%s", bad, code, out)
		}
	}
	if _, err := os.Stat(idle); err != nil {
		t.Fatalf("nothing is removed: %v", err)
	}
}

// TestAhoyWorktreeAddPrintsThePath is criteria 1 and 19: add makes the
// worktree in the lane on a new branch cut from the default branch, prints
// its path home-redacted (and as `path` in JSON), leaves the checkout's
// parent as it was, and narrows the worktree to 0700.
func TestAhoyWorktreeAddPrintsThePath(t *testing.T) {
	repo := worktreeFixture(t)
	parent := filepath.Dir(repo.Root())
	before, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	l, err := worktree.LaneFor(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	text, code := runWorktree(t, false, "add", "feature")
	if code != 0 || text != fsutil.RedactHome(l.Path("feature"))+"\n" || strings.Contains(text, l.Home) {
		t.Fatalf("exit %d; want the path alone, home-redacted:\n%q", code, text)
	}
	if b := repo.Git("-C", l.Path("feature"), "rev-parse", "--abbrev-ref", "HEAD"); b != "feature" {
		t.Fatalf("the worktree is on its new branch: %q", b)
	}
	if b, m := repo.Git("rev-parse", "feature"), repo.Git("rev-parse", "main"); b != m {
		t.Fatalf("the branch is cut from the default branch: %s, main %s", b, m)
	}
	if fi, err := os.Lstat(l.Path("feature")); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("the worktree is 0700: %v %v", fi, err)
	}
	after, err := os.ReadDir(parent)
	if err != nil || len(after) != len(before) {
		t.Fatalf("nothing is made beside the checkout: %d -> %d entries (%v)", len(before), len(after), err)
	}

	js, code := runWorktree(t, true, "add", "second")
	var got struct{ Name, Branch, Path string }
	if err := json.Unmarshal([]byte(js), &got); err != nil || code != 0 {
		t.Fatalf("exit %d, %v\n%s", code, err, js)
	}
	if got.Name != "second" || got.Branch != "second" || got.Path != fsutil.RedactHome(l.Path("second")) {
		t.Fatalf("the JSON form names the worktree: %+v", got)
	}
}

// TestAhoyWorktreeAddChecksOutAnExistingBranch is criterion 4's last half:
// --branch checks an existing branch out and makes none.
func TestAhoyWorktreeAddChecksOutAnExistingBranch(t *testing.T) {
	repo := worktreeFixture(t)
	repo.Git("branch", "topic")
	refs := repo.Git("for-each-ref", "refs/heads/")
	text, code := runWorktree(t, false, "add", "wt", "--branch", "topic")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, text)
	}
	l, _ := worktree.LaneFor(repo.Root())
	if b := repo.Git("-C", l.Path("wt"), "rev-parse", "--abbrev-ref", "HEAD"); b != "topic" {
		t.Fatalf("the existing branch is checked out: %q", b)
	}
	if after := repo.Git("for-each-ref", "refs/heads/"); after != refs {
		t.Fatalf("no branch is made: %q -> %q", refs, after)
	}
}

// TestAhoyWorktreeAddRefusesAndWritesNothing is criterion 4: `../x`, `-x`, a
// taken name, the embargo store's name, a branch that already exists without
// --branch, and a repository with no commits each exit 2 naming the reason,
// and write nothing.
func TestAhoyWorktreeAddRefusesAndWritesNothing(t *testing.T) {
	repo := worktreeFixture(t)
	home, _ := os.UserHomeDir()
	repo.Git("branch", "exists")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"add", "../x"}, "plain path segment"},
		{[]string{"add", "--", "-x"}, "plain path segment"},
		{[]string{"add", storepath.Name}, "embargo"},
		{[]string{"add", "exists"}, "--branch exists"},
		{[]string{"add", "wt", "--branch", "absent"}, "no local branch"},
	} {
		text, code := runWorktree(t, false, tc.args...)
		if code != 2 || !strings.Contains(text, tc.want) {
			t.Errorf("%v: exit %d, want 2 naming %q:\n%s", tc.args, code, tc.want, text)
		}
		if _, err := os.Lstat(abcdhome.Path(home)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%v: a refused add writes nothing under the home: %v", tc.args, err)
		}
	}

	if _, code := runWorktree(t, false, "add", "taken"); code != 0 {
		t.Fatal("the first add of a name succeeds")
	}
	l, _ := worktree.LaneFor(repo.Root())
	lane, err := os.ReadDir(l.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if text, code := runWorktree(t, false, "add", "taken"); code != 2 || !strings.Contains(text, "occupied") {
		t.Fatalf("a taken name: exit %d:\n%s", code, text)
	}
	if after, err := os.ReadDir(l.Dir); err != nil || len(after) != len(lane) {
		t.Fatalf("the lane is left as it was: %d -> %d (%v)", len(lane), len(after), err)
	}

	t.Setenv("HOME", t.TempDir())
	t.Chdir(newRepo(t).Root())
	home, _ = os.UserHomeDir()
	if text, code := runWorktree(t, false, "add", "wt"); code != 2 || !strings.Contains(text, "no root commit") {
		t.Fatalf("a repository with no commits: exit %d:\n%s", code, text)
	}
	if _, err := os.Lstat(abcdhome.Path(home)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a repository with no commits writes nothing under the home: %v", err)
	}
}

// TestAhoyWorktreeAddChecksOutWhatTheGlobalFilterSmudges is
// iss-2610111729375108 at the store's door: a content filter defined in the
// person's global config (as a global `git lfs install` defines LFS's) applies
// to the worktree add makes, as it does to the person's own `git worktree
// add`, so the file holds the smudged bytes, not the committed pointer text.
func TestAhoyWorktreeAddChecksOutWhatTheGlobalFilterSmudges(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX sed filter")
	}
	repo := worktreeFixture(t)
	repo.Write(".gitattributes", "*.bin filter=fake\n")
	repo.Write("asset.bin", "PTR\n")
	repo.Commit("an asset behind a filter")
	// Defined after the commit and in the global config alone, so only a git
	// that reads the person's global config smudges the checkout.
	cfg := filepath.Join(os.Getenv("HOME"), ".gitconfig")
	if err := os.WriteFile(cfg, []byte("[filter \"fake\"]\n\tsmudge = sed s/PTR/REAL/\n\tclean = sed s/REAL/PTR/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)

	out, code := runWorktree(t, true, "add", "assets")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	l, err := worktree.LaneFor(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(l.Path("assets"), "asset.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "REAL\n" {
		t.Fatalf("the worktree holds what the person's own git checks out: asset.bin = %q, want %q", got, "REAL\n")
	}
}

// writeHook installs the repository's post-checkout hook with body.
func writeHook(t *testing.T, repo *gittest.Repo, body string) {
	t.Helper()
	hook := filepath.Join(repo.Root(), ".git", "hooks", "post-checkout")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestAhoyWorktreeAddRunsTheRepositorysPostCheckoutHook (iss-2610111729399920):
// the person's own `git worktree add` runs the repository's post-checkout hook
// (the one `git lfs install` installs) in the new worktree, so the store's add
// runs it too, as the build loop's lanes do.
func TestAhoyWorktreeAddRunsTheRepositorysPostCheckoutHook(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX hook script")
	}
	repo := worktreeFixture(t)
	mark := filepath.Join(t.TempDir(), "post-checkout")
	writeHook(t, repo, "pwd -P > "+mark)

	if out, code := runWorktree(t, false, "add", "hooked"); code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	got, err := os.ReadFile(mark)
	if err != nil {
		t.Fatal("adding the worktree did not run the repository's post-checkout hook")
	}
	l, err := worktree.LaneFor(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if want := fsutil.RealExistingPath(l.Path("hooked")); strings.TrimSpace(string(got)) != want {
		t.Fatalf("the hook ran in %q, want the new worktree %q", strings.TrimSpace(string(got)), want)
	}
}

// TestAhoyWorktreeAddStopsACheckoutPastItsBound: a post-checkout hook that
// never finishes cannot hold add forever. Past the checkout's bound git and
// the hook are stopped, so git removes its lock files, and add is refused
// naming the checkout and the bound.
func TestAhoyWorktreeAddStopsACheckoutPastItsBound(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX hook script")
	}
	repo := worktreeFixture(t)
	writeHook(t, repo, "exec sleep 60")
	prev := worktreeAddTimeout
	worktreeAddTimeout = time.Second
	t.Cleanup(func() { worktreeAddTimeout = prev })

	began := time.Now()
	out, code := runWorktree(t, false, "add", "stalled")
	if took := time.Since(began); took > 20*time.Second {
		t.Fatalf("add took %s; the checkout's bound did not stop it", took)
	}
	if code != 2 || !strings.Contains(out, "did not finish") || !strings.Contains(out, "within 1s") {
		t.Fatalf("add is refused naming the checkout and its bound (exit %d):\n%s", code, out)
	}
	// git runs the hook after it has made and registered the worktree, so
	// the worktree stands, and add finishes it and says so.
	l, err := worktree.LaneFor(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	p := l.Path("stalled")
	if !strings.Contains(out, "stands") || !strings.Contains(repo.Git("worktree", "list", "--porcelain"), "/stalled\nHEAD ") {
		t.Fatalf("the worktree git made stands, and add says so:\n%s", out)
	}
	if fi, err := os.Lstat(filepath.Join(l.Dir, ".starts", "stalled")); err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("its start record is written: %v", err)
	}
	if fi, err := os.Lstat(filepath.Join(p, ".abcd", ".work.local")); err != nil || !fi.IsDir() {
		t.Fatalf("its local tier is laid: %v", err)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("it is the caller's alone: %v %v", fi.Mode(), err)
	}
	if again, code := runWorktree(t, false, "add", "stalled"); code != 2 || !strings.Contains(again, "occupied") || strings.Contains(again, "does not list") {
		t.Fatalf("a second add is refused as a taken name (exit %d):\n%s", code, again)
	}
	err = filepath.WalkDir(filepath.Join(repo.Root(), ".git"), func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == "index.lock" {
			t.Errorf("git left a lock behind: %s", p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestAhoyWorktreePruneDossierShowsIgnoredFiles: the dossier's dirty line
// reads "none" for a tree whose only files are ignored, so a line of its own
// says what a removal deletes unarchived.
func TestAhoyWorktreePruneDossierShowsIgnoredFiles(t *testing.T) {
	repo := worktreeFixture(t)
	idle := laneWorktree(t, repo, "idle")
	exclude := filepath.Join(repo.Root(), ".git", "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exclude, []byte("*.local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(idle, "env.local"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	worktreeDaysOn(t, 15)

	out, _ := runWorktree(t, false, "prune")
	if !strings.Contains(out, "ignored: 1 removed with it, unarchived: env.local") {
		t.Fatalf("the dossier does not name the ignored file a removal deletes:\n%s", out)
	}
}

// TestAhoyWorktreePruneRowsNameTheIgnoredFilesARemovalTakes: a merged
// worktree's would-reclaim row names the ignored file that goes with it, and
// the worktree is still offered for reclaiming.
func TestAhoyWorktreePruneRowsNameTheIgnoredFilesARemovalTakes(t *testing.T) {
	repo := worktreeFixture(t)
	done := mergedLaneWorktree(t, repo, "done")
	exclude := filepath.Join(repo.Root(), ".git", "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exclude, []byte("*.local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(done, "env.local"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, _ := runWorktree(t, false, "prune", "--dry-run")
	if !strings.Contains(out, "would reclaim  done") || !strings.Contains(out, "1 ignored path(s) outside its local tier go with it, unarchived: env.local") {
		t.Fatalf("the would-reclaim row does not name the ignored file a removal takes:\n%s", out)
	}
}

// TestRenderPrunedSaysWhenTheIgnoredFilesCouldNotBeListed: a failed listing
// reads as such on a row prune reclaims, never as nothing ignored.
func TestRenderPrunedSaysWhenTheIgnoredFilesCouldNotBeListed(t *testing.T) {
	var b strings.Builder
	renderPruned(&b, worktree.Pruned{Rows: []worktree.PruneRow{{Name: "done", Outcome: worktree.OutcomeReclaimed,
		Ignored: &worktree.IgnoredState{Unread: true, Why: "its status could not be read"}}}})
	if !strings.Contains(b.String(), "its ignored files could not be listed (its status could not be read), and any went with it") {
		t.Fatalf("the row does not say its ignored files could not be listed:\n%s", b.String())
	}
}

// TestRenderDossierSaysWhenTheIgnoredFilesCouldNotBeListed: an unread listing
// prints as such, never as a dossier with no ignored line.
func TestRenderDossierSaysWhenTheIgnoredFilesCouldNotBeListed(t *testing.T) {
	var b strings.Builder
	renderDossier(&b, worktree.Dossier{Ignored: worktree.IgnoredState{Unread: true}})
	if !strings.Contains(b.String(), "ignored: could not be listed") {
		t.Fatalf("the dossier does not say its ignored files could not be listed:\n%s", b.String())
	}
}

// tinyCacheLimit is what tempGoCacheEntries' trim works to: its fresh entry fits
// and its old one does not.
const tinyCacheLimit = 5

// TestCacheTrimLineSaysItIsOverTheLimit: entries kept over the limit are said,
// with the keep that kept them, and a figure in GiB reads as the limit does.
func TestCacheTrimLineSaysItIsOverTheLimit(t *testing.T) {
	line := cacheTrimLine(worktree.CacheTrim{Path: "/c", LimitBytes: 100 << 30, LeftBytes: 150 << 30, KeepHours: 3, OverLimit: true}, false)
	for _, want := range []string{"150.0 GiB left of a limit of 100.0 GiB", "still over the limit", "used in the last 3 hours"} {
		if !strings.Contains(line, want) {
			t.Fatalf("lacks %q: %s", want, line)
		}
	}
}

// TestAhoyWorktreeTrimCache: the verb trims with no worktree to remove, a dry run
// deletes nothing and leaves the marker alone, a real run saves its answer for the
// next lane to read, and a skip exits 1 and says why.
func TestAhoyWorktreeTrimCache(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	gittest.Env(t)
	cache, old, fresh := tempGoCacheEntries(t)
	marker := abcdhome.Path(home, "go-cache-trim.json")

	dry, code := runWorktree(t, false, "trim-cache", "--dry-run")
	if code != 0 || !strings.Contains(dry, "would remove 1 entry") || !fileExists(old) {
		t.Fatalf("the dry run: exit %d:\n%s", code, dry)
	}
	if fileExists(marker) {
		t.Fatal("a dry run records nothing")
	}

	js, code := runWorktree(t, true, "trim-cache")
	var got worktree.CacheTrim
	if err := json.Unmarshal([]byte(js), &got); err != nil || code != 0 || got.EntriesRemoved != 1 || got.Path != cache {
		t.Fatalf("the JSON (%v), exit %d:\n%s", err, code, js)
	}
	if fileExists(old) || !fileExists(fresh) {
		t.Fatal("the old entry goes and the fresh one stays")
	}
	if !fileExists(marker) {
		t.Fatal("a real run records its answer")
	}

	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "nope"))
	out, code := runWorktree(t, false, "trim-cache")
	if code != 1 || !strings.Contains(out, "go build cache not trimmed: ") {
		t.Fatalf("a skip: exit %d:\n%s", code, out)
	}
}

// laneHeld is what a lane hands the kick to hold the trim's go outside of: the
// checkout it was opened from and its own worktree.
var laneHeld = []string{"/checkout", "/store/lane"}

// TestALaneStartsOneDetachedTrimAnHour: the first lane asks for the trim, the next
// inside the hour does not, and neither says anything while all is well.
func TestALaneStartsOneDetachedTrimAnHour(t *testing.T) {
	home := t.TempDir()
	now := time.Now()
	spawned := 0
	spawn := func(dir string, held []string) error {
		spawned++
		if strings.Join(held, "\n") != strings.Join(laneHeld, "\n") {
			t.Errorf("the trim holds what the lane named, %q, not %q", laneHeld, held)
		}
		// The trim runs from a directory of its own in the abcd home, empty, so
		// it holds no checkout a prune may remove and no program.
		if dir == home || !fsutil.PathWithin(dir, abcdhome.Path(home), false) {
			t.Errorf("the trim runs from its own directory in the abcd home, not %s", dir)
		}
		if ents, err := os.ReadDir(dir); err != nil || len(ents) != 0 {
			t.Errorf("the trim's directory is an empty directory: %v %v", ents, err)
		}
		return nil
	}
	var errw bytes.Buffer

	kickCacheTrim(&errw, home, laneHeld, now, spawn)
	kickCacheTrim(&errw, home, laneHeld, now.Add(time.Minute), spawn)

	if spawned != 1 || errw.Len() != 0 {
		t.Fatalf("one trim, quietly: %d, %q", spawned, errw.String())
	}
}

// trimFakeGo puts a stand-in go at bin/go, the only go on PATH, reached by bin's
// absolute path. It answers `go env GOCACHE` with a cache of the go command's
// shape and leaves the file ran behind when it runs.
func trimFakeGo(t *testing.T, bin string) (ran string) {
	t.Helper()
	cache := filepath.Join(t.TempDir(), "go-build")
	for _, d := range []string{cache, bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	readme := "This directory holds cached build artifacts from the Go build system.\n"
	if err := os.WriteFile(filepath.Join(cache, "README"), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}
	ran = filepath.Join(t.TempDir(), "ran")
	// PATH holds bin alone, so the script names what it runs by its path.
	script := "#!/bin/sh\n/usr/bin/touch '" + ran + "'\necho '" + cache + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	return ran
}

// laneCheckout is a git working tree a lane was opened from, outside the home.
func laneCheckout(t *testing.T) string {
	t.Helper()
	checkout := t.TempDir()
	if err := os.Mkdir(filepath.Join(checkout, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return checkout
}

// trimAsKicked stands in for spawnCacheTrim: it runs the verb the kick asks for,
// with the arguments it hands the real spawn, from the directory it hands it, in
// this process and with the shipping trim, and keeps what the verb answered.
func trimAsKicked(t *testing.T, got **worktree.CacheTrim) func(dir string, held []string) error {
	prev := worktreeTrimCache
	worktreeTrimCache = shippedWorktreeTrimCache
	t.Cleanup(func() { worktreeTrimCache = prev })
	return func(dir string, held []string) error {
		t.Chdir(dir)
		var out, errb bytes.Buffer
		Run(append(cacheTrimArgs(held), "--json"), &out, &errb)
		var r worktree.CacheTrim
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatalf("the verb answered no trim: %v\n%s\n%s", err, out.String(), errb.String())
		}
		*got = &r
		return nil
	}
}

// TestALaneTrimAsksAGoInstalledUnderTheHome (iss-2612092210441243): a go the
// person installed under their home, where the go.dev tarball leaves it, is no
// repository's, so the trim a lane's start runs asks it where the cache is. The
// trim ran from the home, which the in-checkout rule holds a program inside of,
// so every hourly trim skipped.
func TestALaneTrimAsksAGoInstalledUnderTheHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	ran := trimFakeGo(t, filepath.Join(home, ".local", "go", "bin"))
	var got *worktree.CacheTrim
	var errw bytes.Buffer

	kickCacheTrim(&errw, home, []string{laneCheckout(t), t.TempDir()}, time.Now(), trimAsKicked(t, &got))

	if got == nil || got.Skipped != "" || errw.Len() != 0 {
		t.Fatalf("the trim asked the go under the home: %+v, %q", got, errw.String())
	}
	if _, err := os.Stat(ran); err != nil {
		t.Fatalf("the go under the home never ran: %v", err)
	}
}

// TestALaneTrimRefusesAGoInsideTheLanesCheckout: the trim runs from a directory
// of its own, and holds the go it asks outside the checkout the lane was opened
// from all the same, so a go in that checkout's own bin folder, put on PATH by
// its absolute path (a direnv PATH_add bin), is never run.
func TestALaneTrimRefusesAGoInsideTheLanesCheckout(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	checkout := laneCheckout(t)
	ran := trimFakeGo(t, filepath.Join(checkout, "bin"))
	var got *worktree.CacheTrim
	var errw bytes.Buffer

	kickCacheTrim(&errw, home, []string{checkout, t.TempDir()}, time.Now(), trimAsKicked(t, &got))

	if got == nil || !strings.Contains(got.Skipped, "never run") {
		t.Fatalf("the go inside the lane's checkout is refused: %+v, %q", got, errw.String())
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Fatalf("the go inside the lane's checkout ran (%v)", err)
	}
}

// TestALaneTrimRefusesAGoInsideTheLanesWorktree: the lane's own worktree lives
// in the store, outside the checkout the lane was opened from, and is held all
// the same, so a go in its bin folder is never run.
func TestALaneTrimRefusesAGoInsideTheLanesWorktree(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	lane := t.TempDir()
	if err := os.WriteFile(filepath.Join(lane, ".git"), []byte("gitdir: /nowhere\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ran := trimFakeGo(t, filepath.Join(lane, "bin"))
	var got *worktree.CacheTrim
	var errw bytes.Buffer

	kickCacheTrim(&errw, home, []string{laneCheckout(t), lane}, time.Now(), trimAsKicked(t, &got))

	if got == nil || !strings.Contains(got.Skipped, "never run") {
		t.Fatalf("the go inside the lane's worktree is refused: %+v, %q", got, errw.String())
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Fatalf("the go inside the lane's worktree ran (%v)", err)
	}
}

// TestALaneTrimWithNoCheckoutToHoldIsSkipped: the trim runs from a directory of
// its own, which holds no checkout, so a lane that names none to hold its go
// outside of, or one that is not an absolute path, starts no trim: the skip is
// said, recorded for the next lane, and no go is run.
func TestALaneTrimWithNoCheckoutToHoldIsSkipped(t *testing.T) {
	for name, held := range map[string][]string{
		"none":       nil,
		"empty":      {"", "/lane"},
		"a relative": {"/checkout", "lane"},
	} {
		t.Run(name, func(t *testing.T) {
			home, now := t.TempDir(), time.Now()
			var errw bytes.Buffer
			spawned := 0
			kickCacheTrim(&errw, home, held, now, func(string, []string) error { spawned++; return nil })
			if spawned != 0 || !strings.Contains(errw.String(), "no checkout") {
				t.Fatalf("said %q, spawned %d", errw.String(), spawned)
			}
			last, _, err := worktree.ClaimCacheTrim(home, now.Add(time.Hour))
			if err != nil || last.Trim == nil || !strings.Contains(last.Trim.Skipped, "no checkout") {
				t.Fatalf("the skip is recorded: %+v %v", last, err)
			}
		})
	}
}

// TestTrimCacheRefusesARelativeLaneCheckout: a relative checkout would hold
// nothing, so the verb refuses it and trims nothing.
func TestTrimCacheRefusesARelativeLaneCheckout(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var out, errb bytes.Buffer
	if code := Run(cacheTrimArgs([]string{"rel/checkout"}), &out, &errb); code != 2 || !strings.Contains(errb.String(), "absolute path") {
		t.Fatalf("exit %d, said %q", code, errb.String())
	}
}

// TestALaneSaysWhatTheLastTrimCouldNotDo: a run's failure has no terminal of its
// own, so the next lane to ask says it on stderr, and starts the next trim all
// the same. All that is said is masked: the marker is a file on disk.
func TestALaneSaysWhatTheLastTrimCouldNotDo(t *testing.T) {
	spawnOK := func(string, []string) error { return nil }
	now := time.Now()
	for name, c := range map[string]struct {
		save *worktree.CacheTrim
		want string
	}{
		"did not finish": {nil, "did not finish"},
		"skipped":        {&worktree.CacheTrim{Skipped: "no go\x1b[2J command"}, "no go"},
		"failed":         {&worktree.CacheTrim{Path: "/c", LimitBytes: 100, Failed: 7}, "7 could not be read or removed"},
		"over":           {&worktree.CacheTrim{Path: "/c", LimitBytes: 100, LeftBytes: 200, KeepHours: 3, OverLimit: true}, "still over the limit"},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			var errw bytes.Buffer
			kickCacheTrim(&errw, home, laneHeld, now, spawnOK)
			if c.save != nil {
				if err := worktree.SaveCacheTrim(home, now, *c.save); err != nil {
					t.Fatal(err)
				}
			}
			spawned := 0
			kickCacheTrim(&errw, home, laneHeld, now.Add(time.Hour), func(string, []string) error { spawned++; return nil })
			if !strings.Contains(errw.String(), c.want) || spawned != 1 {
				t.Fatalf("said %q, spawned %d", errw.String(), spawned)
			}
			if strings.ContainsRune(errw.String(), 0x1b) {
				t.Fatalf("an escape reached the terminal: %q", errw.String())
			}
		})
	}
	t.Run("a clean run says nothing", func(t *testing.T) {
		home := t.TempDir()
		var errw bytes.Buffer
		kickCacheTrim(&errw, home, laneHeld, now, spawnOK)
		if err := worktree.SaveCacheTrim(home, now, worktree.CacheTrim{Path: "/c", LimitBytes: 100, LeftBytes: 50, EntriesRemoved: 3}); err != nil {
			t.Fatal(err)
		}
		kickCacheTrim(&errw, home, laneHeld, now.Add(time.Hour), spawnOK)
		if errw.Len() != 0 {
			t.Fatalf("said %q", errw.String())
		}
	})
}

// TestALaneSurvivesATrimThatCannotStart: what stops the trim is said on stderr and
// stops nothing else.
func TestALaneSurvivesATrimThatCannotStart(t *testing.T) {
	t.Run("the spawn fails", func(t *testing.T) {
		var errw bytes.Buffer
		home, now := t.TempDir(), time.Now()
		kickCacheTrim(&errw, home, laneHeld, now, func(string, []string) error { return errors.New("no fork") })
		if !strings.Contains(errw.String(), "no fork") {
			t.Fatalf("said %q", errw.String())
		}
		// An hour on, the next lane names the spawn, not a run that did not finish.
		errw.Reset()
		kickCacheTrim(&errw, home, laneHeld, now.Add(time.Hour), func(string, []string) error { return nil })
		if !strings.Contains(errw.String(), "could not start: no fork") || strings.Contains(errw.String(), "did not finish") {
			t.Fatalf("said %q", errw.String())
		}
	})
	t.Run("the home cannot be trusted", func(t *testing.T) {
		home := t.TempDir()
		if err := os.Symlink(t.TempDir(), abcdhome.Path(home)); err != nil {
			t.Fatal(err)
		}
		var errw bytes.Buffer
		spawned := 0
		kickCacheTrim(&errw, home, laneHeld, time.Now(), func(string, []string) error { spawned++; return nil })
		if spawned != 0 || !strings.Contains(errw.String(), "not trimmed") {
			t.Fatalf("said %q, spawned %d", errw.String(), spawned)
		}
	})
}

// TestTheBuildLoopIsWiredToTheKick: the binary hands the loop the kick; TestMain
// keeps it off for every other test here, so none starts a real trim.
func TestTheBuildLoopIsWiredToTheKick(t *testing.T) {
	if shippedLaneOpened == nil {
		t.Fatal("the build loop asks for no trim when it makes a lane")
	}
	if loop.LaneOpened != nil {
		t.Fatal("TestMain keeps the trim off")
	}
}

// trimChildEnv marks this test binary's child as the trim's verb (TestMain).
const trimChildEnv = "ABCD_TEST_TRIM_CHILD"

// TestSpawnCacheTrimRunsTheVerbDetached: the real spawn starts a real process that
// runs the verb from the home and leaves its answer in the marker, under a private
// home; TestMain's stand-in answers in place of the trim, so no cache is touched.
func TestSpawnCacheTrimRunsTheVerbDetached(t *testing.T) {
	home := t.TempDir()
	// The child is detached and waited on apart, so the test cannot wait for it: it can
	// still be writing under the home after its answer lands, and TempDir's own
	// removal then fails on a directory that filled again. This cleanup runs
	// first and removes the home until a removal holds, for the child's last
	// writes, before TempDir looks.
	t.Cleanup(func() {
		deadline := time.Now().Add(30 * time.Second)
		for {
			err := os.RemoveAll(home)
			if err == nil {
				if _, err = os.Stat(home); errors.Is(err, os.ErrNotExist) {
					return
				}
			}
			if time.Now().After(deadline) {
				t.Errorf("the detached child still writes under the home: %v", err)
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	})
	t.Setenv("HOME", home)
	gittest.Env(t)
	t.Setenv(trimChildEnv, "1")
	marker := abcdhome.Path(home, "go-cache-trim.json")

	if err := spawnCacheTrim(home, []string{t.TempDir()}); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(time.Minute)
	for {
		raw, err := os.ReadFile(marker)
		if err == nil && strings.Contains(string(raw), "a test stands in for the trim") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the child left no answer: %v %q", err, raw)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// worktreeAddStep is the host-run step both the plugin page and AGENTS.md carry
// (spc-2609301811532881, criteria 20 and 21): the verb an agent runs for a
// checkout of its own.
const worktreeAddStep = "ahoy worktree add <name>"

// repoSection is the part of the repository file rel from the line heading
// down to the next heading of the same level, its whitespace folded so a
// reflowed paragraph still matches.
func repoSection(t *testing.T, rel, heading string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testRepoRoot(), rel))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	start := strings.Index(text, "\n"+heading)
	if start < 0 {
		t.Fatalf("%s has no section headed %q", rel, heading)
	}
	rest := text[start+1:]
	level := heading[:strings.Index(heading, " ")+1]
	if end := strings.Index(rest[len(heading):], "\n"+level); end >= 0 {
		rest = rest[:len(heading)+end]
	}
	return strings.Join(strings.Fields(rest), " ")
}

// TestAhoyPageCarriesTheWorktreeHostRunStep is criterion 21: the ahoy plugin
// page's worktree section tells an agent that needs an isolated checkout to run
// the store's add verb and work in the path it prints, never where a host would
// put a worktree by default, and documents list, prune and the forge read.
func TestAhoyPageCarriesTheWorktreeHostRunStep(t *testing.T) {
	section := repoSection(t, filepath.Join("commands", "ahoy.md"), "## `worktree` — ")
	for _, want := range []string{
		"**The host-run step.**",
		"a lane, a subagent or a peer session",
		"run `abcd " + worktreeAddStep + "` and work in the path it prints",
		"the place your host would put a worktree by default",
		abcdhome.Display("worktrees", "<root-sha>", "<name>") + "/",
		"ahoy worktree list --all",
		"ahoy worktree prune --dry-run",
		"`--yes <name>`",
		"**The forge read.**",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("the ahoy page's worktree section lacks %q", want)
		}
	}
}

// TestAgentsNamesTheWorktreeVerbAndNoSiblingForm is criterion 20: AGENTS.md's
// concurrent-sessions convention makes a session's checkout with the store's
// verb, at the store's path, tells the session to work in the path the verb
// prints, and names no plain `git worktree add` aimed at a directory beside the
// checkout.
func TestAgentsNamesTheWorktreeVerbAndNoSiblingForm(t *testing.T) {
	section := repoSection(t, "AGENTS.md", "## Concurrent sessions")
	flat := strings.Join(strings.Fields(section), " ")
	for _, want := range []string{
		"`scripts/abcd.sh " + worktreeAddStep + "`",
		"`" + abcdhome.Display("worktrees", "<root-sha>", "<name>") + "/`",
		"work in the path it prints",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("AGENTS.md's concurrent-sessions convention lacks %q", want)
		}
	}
	for _, sibling := range []string{"git worktree add", "../"} {
		if strings.Contains(section, sibling) {
			t.Errorf("AGENTS.md's concurrent-sessions convention names %q, a form that puts a worktree outside the store", sibling)
		}
	}
}
