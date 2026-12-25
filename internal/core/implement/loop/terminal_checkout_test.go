//go:build unix

package loop

import (
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/gittest"
)

// seenByPreflight is what one preflight found in the checkout it was given.
type seenByPreflight struct {
	dir     string
	aGo     string
	goWork  bool
	strayGo bool
}

// watchPreflight records what each preflight of w finds in its checkout.
func watchPreflight(w *terminalWorld) *[]seenByPreflight {
	var seen []seenByPreflight
	w.onPreflight = func(dir string) error {
		a, _ := os.ReadFile(filepath.Join(dir, "a.go"))
		_, werr := os.Lstat(filepath.Join(dir, "go.work"))
		_, zerr := os.Lstat(filepath.Join(dir, "zz_x.go"))
		seen = append(seen, seenByPreflight{dir: dir, aGo: string(a), goWork: werr == nil, strayGo: zerr == nil})
		return nil
	}
	return &seen
}

// TestTheDrivesPreflightRunsInItsOwnCheckoutOfTheHead: whatever the lane's
// worktree holds beside the head (an index whose entry names the head's blob
// with stat data matching a changed file, an ignored go.work at its root, a
// file hidden by a widened info/exclude), each reading clean to git status
// there, the drive's preflight runs once, in a checkout of its own that holds
// the head's files and nothing else, the lane lands on the receipt it took,
// and the checkout is gone afterwards.
func TestTheDrivesPreflightRunsInItsOwnCheckoutOfTheHead(t *testing.T) {
	cases := []struct {
		name  string
		lane  func(t *testing.T, w *terminalWorld, wt *gittest.Repo)
		check func(s seenByPreflight) string
	}{
		{name: "an index whose entry names the head's blob",
			lane: func(t *testing.T, w *terminalWorld, wt *gittest.Repo) {
				blob, err := hex.DecodeString(strings.TrimSpace(wt.Git("rev-parse", w.head+":a.go")))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(w.worktree, "a.go")
				wt.Write("a.go", "package a\n\nvar changed = 1\n")
				past := time.Now().Add(-10 * time.Second)
				if err := os.Chtimes(path, past, past); err != nil {
					t.Fatal(err)
				}
				wt.Git("add", "a.go")
				craftIndexBlob(t, strings.TrimSpace(wt.Git("rev-parse", "--path-format=absolute", "--git-path", "index")), "a.go", blob)
			},
			check: func(s seenByPreflight) string {
				if s.aGo != "package a\n" {
					return "a.go is not the head's: " + s.aGo
				}
				return ""
			}},
		{name: "an ignored go.work",
			lane: func(t *testing.T, w *terminalWorld, wt *gittest.Repo) {
				wt.Write("go.work", "go 1.22\n\nuse .\n")
			},
			check: func(s seenByPreflight) string {
				if s.goWork {
					return "a go.work stood in the checkout"
				}
				return ""
			}},
		{name: "a file a widened info/exclude hides",
			lane: func(t *testing.T, w *terminalWorld, wt *gittest.Repo) {
				exclude := filepath.Join(strings.TrimSpace(wt.Git("rev-parse", "--path-format=absolute", "--git-common-dir")), "info", "exclude")
				if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
					t.Fatal(err)
				}
				was, _ := os.ReadFile(exclude)
				if err := os.WriteFile(exclude, append(was, []byte("\nzz_*.go\n")...), 0o644); err != nil {
					t.Fatal(err)
				}
				wt.Write("zz_x.go", "package a\n\nfunc init() {}\n")
			},
			check: func(s seenByPreflight) string {
				if s.strayGo {
					return "zz_x.go stood in the checkout"
				}
				return ""
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newTerminalWorld(t)
			w.plantedReceipt = true
			wt := gittest.OpenRepo(t, w.worktree)
			c.lane(t, w, wt)
			if out := wt.Git("status", "--porcelain"); out != "" {
				t.Fatalf("the lane's worktree does not read clean, so the case shows nothing: %q", out)
			}
			seen := watchPreflight(w)
			o := oneLane(t, w)
			res, err := RunTerminal(context.Background(), w.repo.Root(), o)
			if err != nil {
				t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
			}
			if len(*seen) != 1 {
				t.Fatalf("the preflight ran %d times, want once:\n%s", len(*seen), strings.Join(w.lines, "\n"))
			}
			s := (*seen)[0]
			if s.dir == w.worktree {
				t.Fatalf("the preflight ran in the lane's worktree %s, not the drive's own checkout", s.dir)
			}
			if why := c.check(s); why != "" {
				t.Fatalf("the preflight did not run on the head's files: %s", why)
			}
			if len(lanesDone(t, w.repo)) != 1 {
				t.Fatalf("the lane did not land on the receipt the drive took: %+v\n%s", res, strings.Join(w.lines, "\n"))
			}
			if _, err := os.Lstat(filepath.Join(w.repo.Root(), filepath.FromSlash(landing.ReceiptsRelDir), w.head)); err != nil {
				t.Fatalf("the receipt is not in the main checkout's tier: %v", err)
			}
			if _, err := os.Lstat(s.dir); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the drive's checkout %s is still there: %v", s.dir, err)
			}
			if strings.Contains(w.repo.Git("worktree", "list", "--porcelain"), filepath.Base(filepath.Dir(s.dir))) {
				t.Fatalf("git still lists the drive's checkout:\n%s", w.repo.Git("worktree", "list", "--porcelain"))
			}
		})
	}
}

// TestAHeldSettingChangedBeforeThePreflightHoldsTheLanding: a setting that
// changes what a checkout writes, changed after the drive started and before
// the lane's preflight, holds the landing naming it, and no preflight runs.
func TestAHeldSettingChangedBeforeThePreflightHoldsTheLanding(t *testing.T) {
	w := newTerminalWorld(t)
	w.plantedReceipt = true
	for i := range w.stages {
		if w.stages[i].Name == StageValidate {
			run := w.stages[i].Run
			w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
				w.repo.Git("config", "core.autocrlf", "input")
				return run(c, l)
			}
		}
	}
	o := oneLane(t, w)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	said := strings.Join(w.lines, "\n") + "\n" + res.Why
	if err != nil {
		said += "\n" + err.Error()
	}
	if len(lanesDone(t, w.repo)) != 0 {
		t.Fatalf("a lane landed after a held setting changed: %+v\n%s", res, said)
	}
	if len(w.preflights) != 0 {
		t.Fatalf("the preflight ran after a held setting changed: %q", w.preflights)
	}
	if !strings.Contains(said, "core.autocrlf") {
		t.Fatalf("the hold does not name the setting:\n%s", said)
	}
}

// ownCheckoutHome points the drive's preflight checkouts at a home of the
// test's own and returns the folder they are made in.
func ownCheckoutHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	was := preflightCheckoutHome
	preflightCheckoutHome = func() (string, error) { return home, nil }
	t.Cleanup(func() { preflightCheckoutHome = was })
	return abcdhome.Path(home, preflightCheckoutsDir)
}

// ignoreInHead commits lines added to the lane's .gitignore as the lane's
// head.
func ignoreInHead(t *testing.T, w *terminalWorld, lines string) {
	t.Helper()
	wt := gittest.OpenRepo(t, w.worktree)
	was, err := os.ReadFile(filepath.Join(w.worktree, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	wt.Write(".gitignore", string(was)+lines)
	wt.Commit("ignore more")
	w.head = strings.TrimSpace(wt.Git("rev-parse", "HEAD"))
}

// checkoutGone fails t unless the drive's checkout dir, inside parent, is
// gone from disk and from git's worktrees, and parent holds nothing.
func checkoutGone(t *testing.T, w *terminalWorld, parent, dir string) {
	t.Helper()
	if dir != "" {
		if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the drive's checkout %s is still there: %v", dir, err)
		}
	}
	if list := w.repo.Git("worktree", "list", "--porcelain"); strings.Contains(list, preflightCheckoutPrefix) {
		t.Fatalf("git still lists the drive's checkout:\n%s", list)
	}
	left, err := os.ReadDir(parent)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("the drive left %d entries in %s", len(left), parent)
	}
}

// TestAPreflightThatChangesTheCheckoutLeavesNoReceiptTaken: a checkout that no
// longer holds the head's content once the preflight ran (a tracked file
// changed, an untracked file the head's own .gitignore files do not ignore
// left, though the repository's info/exclude does, an untracked .gitignore
// that ignores itself and its directory, or an untracked .gitattributes the
// head ignores as a file in a directory it does not ignore) holds the landing, the lane
// does not land, the preflight is not run again on the same head, and the
// checkout is removed.
func TestAPreflightThatChangesTheCheckoutLeavesNoReceiptTaken(t *testing.T) {
	for name, c := range map[string]struct {
		ignore string
		change func(dir string) error
	}{
		"a tracked file changed": {change: func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\nvar later = 1\n"), 0o644)
		}},
		"an untracked file the head does not ignore": {change: func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "zz_x.go"), []byte("package a\n"), 0o644)
		}},
		"an untracked .gitignore": {change: func(dir string) error {
			if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, "sub", "f"), []byte("f\n"), 0o644); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "sub", ".gitignore"), []byte("*\n"), 0o644)
		}},
		"an untracked .gitattributes": {ignore: "/sub/.gitattributes\n", change: func(dir string) error {
			if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "sub", ".gitattributes"), []byte("*.go -text\n"), 0o644)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			parent := ownCheckoutHome(t)
			w := newTerminalWorld(t)
			w.plantedReceipt = true
			if c.ignore != "" {
				ignoreInHead(t, w, c.ignore)
			}
			w.onPreflight = c.change
			exclude := filepath.Join(strings.TrimSpace(w.repo.Git("rev-parse", "--path-format=absolute", "--git-common-dir")), "info", "exclude")
			if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(exclude, []byte("zz_*.go\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			o := oneLane(t, w)
			res, err := RunTerminal(context.Background(), w.repo.Root(), o)
			if err != nil {
				t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
			}
			if len(lanesDone(t, w.repo)) != 0 {
				t.Fatalf("a lane landed on a checkout its preflight changed: %+v\n%s", res, strings.Join(w.lines, "\n"))
			}
			if len(w.preflights) != 1 {
				t.Fatalf("the preflight ran %d times on one head, want once:\n%s", len(w.preflights), strings.Join(w.lines, "\n"))
			}
			if !strings.Contains(strings.Join(w.lines, "\n"), "once its preflight ran") {
				t.Fatalf("the hold does not say why:\n%s", strings.Join(w.lines, "\n"))
			}
			checkoutGone(t, w, parent, w.preflights[0])
		})
	}
}

// TestAnIgnoredBuildOutputLeftByThePreflightPasses: what the preflight leaves
// that the head's own .gitignore ignores holds nothing (go.work, and a tool's
// cache directory the head ignores, which holds a .gitignore of `*` and a
// .gitattributes of its own), and the lane lands on the receipt the drive
// took.
func TestAnIgnoredBuildOutputLeftByThePreflightPasses(t *testing.T) {
	parent := ownCheckoutHome(t)
	w := newTerminalWorld(t)
	w.plantedReceipt = true
	ignoreInHead(t, w, ".pytest_cache/\n")
	w.onPreflight = func(dir string) error {
		if err := os.WriteFile(filepath.Join(dir, "go.work"), []byte("go 1.22\n"), 0o644); err != nil {
			return err
		}
		cache := filepath.Join(dir, ".pytest_cache")
		if err := os.MkdirAll(filepath.Join(cache, "v", "cache"), 0o755); err != nil {
			return err
		}
		for name, body := range map[string]string{
			".gitignore":             "# Created by pytest automatically.\n*\n",
			"README.md":              "# pytest cache directory #\n",
			"v/cache/.gitattributes": "* -text\n",
		} {
			if err := os.WriteFile(filepath.Join(cache, filepath.FromSlash(name)), []byte(body), 0o644); err != nil {
				return err
			}
		}
		return nil
	}
	o := oneLane(t, w)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if len(lanesDone(t, w.repo)) != 1 {
		t.Fatalf("the lane did not land past an ignored build output: %+v\n%s", res, strings.Join(w.lines, "\n"))
	}
	if len(w.preflights) != 1 {
		t.Fatalf("the preflight ran %d times, want once", len(w.preflights))
	}
	checkoutGone(t, w, parent, w.preflights[0])
}

// TestACheckoutThatDiffersBeforeThePreflightRunsNone: a post-checkout hook
// that leaves a file in the drive's checkout, one the head's .gitignore
// ignores, holds the landing before any preflight runs, and the checkout is
// removed.
func TestACheckoutThatDiffersBeforeThePreflightRunsNone(t *testing.T) {
	parent := ownCheckoutHome(t)
	w := newTerminalWorld(t)
	w.plantedReceipt = true
	hooks := strings.TrimSpace(w.repo.Git("rev-parse", "--path-format=absolute", "--git-path", "hooks"))
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	hook := "#!/bin/sh\ncase \"$(pwd)\" in *" + preflightCheckoutPrefix + "*) printf 'go 1.22\\n' > go.work ;; esac\n"
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	o := oneLane(t, w)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	said := strings.Join(w.lines, "\n") + "\n" + res.Why
	if err != nil {
		t.Fatalf("%v\n%s", err, said)
	}
	if len(w.preflights) != 0 {
		t.Fatalf("the preflight ran in a checkout that differed from the head: %q\n%s", w.preflights, said)
	}
	if len(lanesDone(t, w.repo)) != 0 {
		t.Fatalf("a lane landed: %+v\n%s", res, said)
	}
	if !strings.Contains(said, "so its preflight is not run") || !strings.Contains(said, "go.work") {
		t.Fatalf("the hold does not say why:\n%s", said)
	}
	checkoutGone(t, w, parent, "")
}

// TestAStopAtThePreflightIsCountedAlikeWhateverItsCauseSays: a lane stopped at
// its preflight is handed back at the third in a row whatever each refusal
// says, and the hand-back names the last cause. A checkout that cannot be made,
// a check after a pass, and a plain error and such a check in turn read
// differently at each run, so these show the count. A missing receipt and a
// changed checkout are not run again and repeat one reason, so these show the
// label and the words alone.
func TestAStopAtThePreflightIsCountedAlikeWhateverItsCauseSays(t *testing.T) {
	passedCheck := func(n int) error {
		found := fmt.Sprintf("a folder gained entry-%d", n)
		return &PreflightPassedCheckFailed{Check: "the check of the programs the preflight runs", Detail: found, Err: errors.New(found)}
	}
	for name, arm := range map[string]func(t *testing.T, w *terminalWorld, o *TerminalOptions) (last func() string){
		// git's words name the folder it was making, a new one each time.
		"the checkout cannot be made": func(t *testing.T, w *terminalWorld, _ *TerminalOptions) func() string {
			hooks := strings.TrimSpace(w.repo.Git("rev-parse", "--path-format=absolute", "--git-path", "hooks"))
			if err := os.MkdirAll(hooks, 0o755); err != nil {
				t.Fatal(err)
			}
			made := filepath.Join(t.TempDir(), "made")
			hook := "#!/bin/sh\ncase \"$(pwd)\" in *" + preflightCheckoutPrefix + "*) pwd >> '" + made + "'; pwd >&2; exit 1 ;; esac\n"
			if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte(hook), 0o755); err != nil {
				t.Fatal(err)
			}
			return func() string {
				data, err := os.ReadFile(made)
				if err != nil {
					t.Fatal(err)
				}
				dirs := strings.Split(strings.TrimSpace(string(data)), "\n")
				if len(dirs) != 3 || dirs[0] == dirs[2] {
					t.Fatalf("premise: three checkouts of different names: %q", dirs)
				}
				return filepath.Base(filepath.Dir(dirs[2]))
			}
		},
		"a check after a passed preflight": func(_ *testing.T, _ *terminalWorld, o *TerminalOptions) func() string {
			n := 0
			o.Preflight = func(context.Context, string, string, io.Writer) error {
				n++
				return passedCheck(n)
			}
			return func() string { return "entry-3" }
		},
		// The clock passes the minutes bound's gap at each run, so the count
		// is what hands the lane back.
		"a plain error and a check after a pass in turn": func(_ *testing.T, w *terminalWorld, o *TerminalOptions) func() string {
			n := 0
			o.Preflight = func(context.Context, string, string, io.Writer) error {
				n++
				w.clock.t = w.clock.t.Add(20 * time.Minute)
				if n%2 == 0 {
					return passedCheck(n)
				}
				return fmt.Errorf("ending-%d", n)
			}
			return func() string { return "ending-3" }
		},
		"a passed preflight with no receipt": func(_ *testing.T, _ *terminalWorld, o *TerminalOptions) func() string {
			o.Preflight = func(context.Context, string, string, io.Writer) error { return nil }
			return func() string { return "that could be taken: " }
		},
		"a file left in the checkout": func(t *testing.T, _ *terminalWorld, o *TerminalOptions) func() string {
			o.Preflight = func(_ context.Context, checkout, _ string, _ io.Writer) error {
				return os.WriteFile(filepath.Join(checkout, "left-by-the-preflight"), []byte("left"), 0o600)
			}
			return func() string { return "left-by-the-preflight" }
		},
	} {
		t.Run(name, func(t *testing.T) {
			ownCheckoutHome(t)
			w := newTerminalWorld(t)
			w.noReceipt = true
			o := oneLane(t, w)
			last := arm(t, w, &o)
			res, err := RunTerminal(context.Background(), w.repo.Root(), o)
			said := strings.Join(w.lines, "\n") + "\n" + res.Why
			if err != nil {
				t.Fatalf("%v\n%s", err, said)
			}
			run, lane, st := diskLane(t, w)
			if len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck || lane.Refused == nil {
				t.Fatalf("the lane is handed back as stuck: %+v\n%s", st.HandBacks, said)
			}
			if lane.Refused.Check != preflightCheck || lane.Refused.Count != 3 || len(refusalsOf(run)) != 1 {
				t.Fatalf("counted as one row of three under the label: %+v, %q", lane.Refused, refusalsOf(run))
			}
			const stopped = "it was stopped at its preflight 3 times in a row at land"
			cause := last()
			if why := st.HandBacks[0].Reason; !strings.Contains(why, stopped) || !strings.Contains(why, cause) {
				t.Fatalf("the hand-back names the count and the last cause %q: %q", cause, why)
			}
			if !strings.Contains(said, stopped+", the last: ") {
				t.Fatalf("the hand-back's line says the last cause:\n%s", said)
			}
		})
	}
}

// TestASparseCheckoutLeftPartialRunsNoPreflight: with sparse checkout on in
// the checkout the drive copies, set before the drive starts, `git worktree
// add` copies its patterns into the drive's checkout, which then lacks every
// file they leave out. The comparison reads that checkout as missing files, so
// no preflight runs, the lane does not land, the hold says the checkout is
// missing files and names sparse checkout, and the checkout is removed. Both
// cases, patterns that leave out a file at the top (non-cone) and every
// directory (cone), were watched failing with the staging that read the
// patterns, where the preflight ran on the partial tree and the lane landed.
func TestASparseCheckoutLeftPartialRunsNoPreflight(t *testing.T) {
	for name, c := range map[string]struct {
		cone     string
		patterns string
		missing  string
	}{
		"a file left out": {cone: "false", patterns: "/*\n!/a.go\n", missing: "a.go"},
		// Cone patterns that keep the top level alone leave out every
		// directory; the hold names the first file git lists, under .abcd/.
		"every directory left out": {cone: "true", patterns: "/*\n!/*/\n", missing: "\".abcd/"},
	} {
		t.Run(name, func(t *testing.T) {
			parent := ownCheckoutHome(t)
			w := newTerminalWorld(t)
			w.plantedReceipt = true
			sparse := strings.TrimSpace(w.repo.Git("rev-parse", "--path-format=absolute", "--git-path", "info/sparse-checkout"))
			if err := os.MkdirAll(filepath.Dir(sparse), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(sparse, []byte(c.patterns), 0o644); err != nil {
				t.Fatal(err)
			}
			w.repo.Git("config", "core.sparseCheckout", "true")
			w.repo.Git("config", "core.sparseCheckoutCone", c.cone)
			o := oneLane(t, w)
			res, err := RunTerminal(context.Background(), w.repo.Root(), o)
			said := strings.Join(w.lines, "\n") + "\n" + res.Why
			if err != nil {
				t.Fatalf("%v\n%s", err, said)
			}
			if len(w.preflights) != 0 {
				t.Fatalf("the preflight ran in a checkout sparse checkout left partial: %q\n%s", w.preflights, said)
			}
			if len(lanesDone(t, w.repo)) != 0 {
				t.Fatalf("a lane landed on a partial checkout: %+v\n%s", res, said)
			}
			if !strings.Contains(said, "so its preflight is not run") || !strings.Contains(said, "the checkout is missing files the head holds") ||
				!strings.Contains(said, c.missing) || !strings.Contains(said, "sparse checkout") {
				t.Fatalf("the hold does not say the checkout is missing files, naming sparse checkout:\n%s", said)
			}
			checkoutGone(t, w, parent, "")
		})
	}
}

// TestAGlobalFilterIsReadAsTheCheckoutWasWritten: a content filter defined
// only in the global settings file (GIT_CONFIG_GLOBAL), as a global large-file
// install defines one, writes the drive's checkout through its smudge, and the
// comparison reads it back through its clean, so the stored head compares
// equal and the lane lands.
func TestAGlobalFilterIsReadAsTheCheckoutWasWritten(t *testing.T) {
	ownCheckoutHome(t)
	w := newTerminalWorld(t)
	w.plantedReceipt = true
	wt := gittest.OpenRepo(t, w.worktree)
	wt.Write(".gitattributes", "*.dat filter=swap\n")
	wt.Write("x.dat", "stored\n")
	wt.Commit("a filtered file")
	w.head = strings.TrimSpace(wt.Git("rev-parse", "HEAD"))
	// The world's PATH holds its stand-in programs alone, so sed is named
	// where it is; the filter is required, so one that cannot run fails the
	// checkout rather than writing the stored bytes.
	sed := ""
	for _, p := range []string{"/usr/bin/sed", "/bin/sed"} {
		if _, err := os.Stat(p); err == nil {
			sed = p
			break
		}
	}
	if sed == "" {
		t.Skip("no sed at /usr/bin or /bin")
	}
	global := filepath.Join(t.TempDir(), "global")
	if err := os.WriteFile(global, []byte("[user]\n\tname = A Person\n\temail = a@example.invalid\n"+
		"[filter \"swap\"]\n\tsmudge = "+sed+" s/^stored/written/\n\tclean = "+sed+" s/^written/stored/\n\trequired = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	var written string
	w.onPreflight = func(dir string) error {
		b, err := os.ReadFile(filepath.Join(dir, "x.dat"))
		written = string(b)
		return err
	}
	o := oneLane(t, w)
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if len(w.preflights) != 1 {
		t.Fatalf("the preflight ran %d times, want once:\n%s", len(w.preflights), strings.Join(w.lines, "\n"))
	}
	if written != "written\n" {
		t.Fatalf("the checkout was not written through the global filter: %q", written)
	}
	if len(lanesDone(t, w.repo)) != 1 {
		t.Fatalf("the lane did not land on a checkout written through the global filter: %+v\n%s", res, strings.Join(w.lines, "\n"))
	}
}

// TestThePreflightCheckoutIsMadeUnderAbcdsHome: the checkout's directory has a
// random name under preflight-checkouts in abcd's home, the account's machine
// home, and both are the account's alone (0700); removing the checkout leaves
// the folder empty.
func TestThePreflightCheckoutIsMadeUnderAbcdsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(abcdhome.StageHomeEnv, "")
	was := preflightCheckoutHome
	preflightCheckoutHome = abcdhome.MachineHome
	t.Cleanup(func() { preflightCheckoutHome = was })
	repo := gittest.NewRepo(t)
	repo.Write("a.go", "package a\n")
	repo.Commit("a commit")
	head := strings.TrimSpace(repo.Git("rev-parse", "HEAD"))
	c, err := makePreflightCheckout(repo.Root(), head)
	if err != nil {
		t.Fatal(err)
	}
	parent := abcdhome.Path(home, preflightCheckoutsDir)
	if filepath.Dir(c.tmp) != parent || !strings.HasPrefix(filepath.Base(c.tmp), preflightCheckoutPrefix) || filepath.Dir(c.dir) != c.tmp {
		t.Fatalf("the checkout %s is not in a directory of its own under %s", c.dir, parent)
	}
	for _, d := range []string{abcdhome.Path(home), parent, c.tmp} {
		fi, err := os.Lstat(d)
		if err != nil {
			t.Fatal(err)
		}
		if !fi.IsDir() || fi.Mode().Perm() != 0o700 {
			t.Errorf("%s is %v, want a directory at 0700", d, fi.Mode())
		}
	}
	if b, err := os.ReadFile(filepath.Join(c.dir, "a.go")); err != nil || string(b) != "package a\n" {
		t.Fatalf("the checkout does not hold the head: %q %v", b, err)
	}
	if err := c.remove(repo.Root()); err != nil {
		t.Fatal(err)
	}
	if left, err := os.ReadDir(parent); err != nil || len(left) != 0 {
		t.Fatalf("removing the checkout left %d entries: %v", len(left), err)
	}
}

// craftIndexBlob sets the object id of name's entry in the index file at path
// to blob, leaving the entry's stat data as it is, and writes the index's
// trailing checksum again: version 2 or 3, SHA-1.
func craftIndexBlob(t *testing.T, path, name string, blob []byte) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 32 || string(raw[:4]) != "DIRC" || len(blob) != sha1.Size {
		t.Fatalf("%s is not a SHA-1 index this helper reads", path)
	}
	version := binary.BigEndian.Uint32(raw[4:8])
	if version != 2 && version != 3 {
		t.Fatalf("index version %d is not one this helper reads", version)
	}
	found := false
	off := 12
	for i := uint32(0); i < binary.BigEndian.Uint32(raw[8:12]); i++ {
		flags := binary.BigEndian.Uint16(raw[off+60 : off+62])
		header := 62
		if version == 3 && flags&0x4000 != 0 {
			header += 2
		}
		n := int(flags & 0x0fff)
		if string(raw[off+header:off+header+n]) == name {
			copy(raw[off+40:off+60], blob)
			found = true
		}
		off += (header + n + 8) &^ 7
	}
	if !found {
		t.Fatalf("the index holds no entry %s", name)
	}
	sum := sha1.Sum(raw[:len(raw)-sha1.Size])
	copy(raw[len(raw)-sha1.Size:], sum[:])
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}
