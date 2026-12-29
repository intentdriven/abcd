package site

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestLoadHistoryDatesNonASCIIPath proves the git history walk reads paths
// verbatim, not git's default C-quoted form for non-ASCII bytes: a record whose
// path carries a non-ASCII character must still be placed in time, not seated in
// the undated bucket because its quoted key never matched the filesystem path.
func TestLoadHistoryDatesNonASCIIPath(t *testing.T) {
	r := gittest.NewRepo(t)
	const rel = ".abcd/development/principles/café-rule.md"
	r.Write(rel, "# Café rule\n")
	r.Commit("add café rule")

	h, err := LoadHistory(r.Root())
	if err != nil {
		t.Fatalf("LoadHistory: %v", err)
	}
	d, ok := h.Files[rel]
	if !ok {
		t.Fatalf("history has no entry for %q (a quoted key would not match)", rel)
	}
	if d.Created == "" || d.Touched == "" {
		t.Errorf("non-ASCII path left undated: %+v", d)
	}
}

// commitOn records a commit, empty or not, authored on the given day.
func commitOn(r *gittest.Repo, day, msg string) {
	r.Git("add", "-A")
	r.Git("commit", "--allow-empty", "--date="+day+"T12:00:00Z", "-m", msg)
}

// TestLoadHistoryDatesEveryFileOfALongLog reads a log of about 15 KiB, far
// past any one line of it: each file keeps all three dates, the last line git
// writes among them, and a newest commit that changes no file still counts.
func TestLoadHistoryDatesEveryFileOfALongLog(t *testing.T) {
	r := gittest.NewRepo(t)
	paths := make([]string, 80)
	for i := range paths {
		paths[i] = fmt.Sprintf("notes/%s-%02d.md", strings.Repeat("n", 80), i)
		r.Write(paths[i], "one\n")
	}
	commitOn(r, "2026-01-01", "add")
	for _, p := range paths {
		r.Write(p, "two\n")
	}
	commitOn(r, "2026-01-02", "edit")

	want := FileDates{Created: "2026-01-01", Entered: "2026-01-01", Touched: "2026-01-02"}
	check := func(last string, commits int) {
		t.Helper()
		h, err := LoadHistory(r.Root())
		if err != nil {
			t.Fatalf("LoadHistory: %v", err)
		}
		if h.First != "2026-01-01" || h.Last != last || h.Commits != commits {
			t.Errorf("First %q, Last %q, Commits %d; want 2026-01-01, %s, %d", h.First, h.Last, h.Commits, last, commits)
		}
		if len(h.Files) != len(paths) {
			t.Errorf("%d files dated, want %d", len(h.Files), len(paths))
		}
		for _, p := range paths {
			if got := h.Files[p]; got != want {
				t.Errorf("%s: %+v, want %+v", p, got, want)
			}
		}
	}
	check("2026-01-02", 2)
	commitOn(r, "2026-01-03", "no files")
	check("2026-01-03", 3)
}

// TestLoadHistoryRefusesALineAtTheLimit moves the line limit about two log
// lines of one length. Under it both paths are dated; at it, and past it, the
// read is refused, naming where the first of them begins, its control rune
// escaped.
func TestLoadHistoryRefusesALineAtTheLimit(t *testing.T) {
	const override = "\u202e" // right-to-left override: git writes it as it is
	first := "notes/a" + override + strings.Repeat("p", 150) + "-tail.md"
	second := "notes/b" + strings.Repeat("q", 153) + "-tail.md"
	r := gittest.NewRepo(t)
	r.Write(first, "one\n")
	r.Write(second, "two, and nothing like the other\n")
	r.Commit("add")

	saved := maxLogLine
	t.Cleanup(func() { maxLogLine = saved })
	line := len("A\t" + first)

	maxLogLine = line + 1
	h, err := LoadHistory(r.Root())
	if err != nil {
		t.Fatalf("LoadHistory with every line under the limit: %v", err)
	}
	for _, p := range []string{first, second} {
		if h.Files[p].Created == "" {
			t.Errorf("%q is undated under the limit", p)
		}
	}

	for _, limit := range []int{line, line - 20} {
		maxLogLine = limit
		h, err = LoadHistory(r.Root())
		if err == nil {
			t.Fatalf("limit %d, line %d: LoadHistory answered, want a refusal", limit, line)
		}
		if !reflect.DeepEqual(h, History{}) {
			t.Errorf("limit %d: a refusal came with a history: %+v", limit, h)
		}
		msg := err.Error()
		if !strings.Contains(msg, `notes/a\u202e`+strings.Repeat("p", 40)) {
			t.Errorf("limit %d: the refusal does not name where the first path begins: %s", limit, msg)
		}
		for _, absent := range []string{override, "-tail.md", "notes/b"} {
			if strings.Contains(msg, absent) {
				t.Errorf("limit %d: the refusal holds %q: %s", limit, absent, msg)
			}
		}
	}
}

// TestLoadHistoryGivesNothingWhenGitFails takes the newest commit's tree away,
// so git writes the older commit and then dies: that much is not a history.
func TestLoadHistoryGivesNothingWhenGitFails(t *testing.T) {
	r := gittest.NewRepo(t)
	r.Write("first.md", "one\n")
	r.Commit("first")
	r.Write("second.md", "two\n")
	r.Commit("second")
	tree := r.Git("rev-parse", "HEAD^{tree}")
	if err := os.Remove(filepath.Join(r.Root(), ".git", "objects", tree[:2], tree[2:])); err != nil {
		t.Fatal(err)
	}

	h, err := LoadHistory(r.Root())
	if err == nil {
		t.Fatalf("LoadHistory answered %+v over a missing tree, want git's failure", h)
	}
	if !reflect.DeepEqual(h, History{}) {
		t.Errorf("a failed read came with a history: %+v", h)
	}
}

// TestLoadHistoryReadsCommitsAsStored cuts the newest commit from its parent
// with a replace ref. The dates still come from the commits as they are stored,
// so the older file keeps the day it was written.
func TestLoadHistoryReadsCommitsAsStored(t *testing.T) {
	r := gittest.NewRepo(t)
	r.Write("older.md", "one\n")
	commitOn(r, "2026-01-01", "first")
	r.Write("newer.md", "two\n")
	commitOn(r, "2026-01-02", "second")
	r.Git("replace", "--graft", "HEAD")

	h, err := LoadHistory(r.Root())
	if err != nil {
		t.Fatalf("LoadHistory: %v", err)
	}
	want := FileDates{Created: "2026-01-01", Entered: "2026-01-01", Touched: "2026-01-01"}
	if got := h.Files["older.md"]; got != want || h.Commits != 2 {
		t.Errorf("older.md %+v over %d commits, want %+v over 2", got, h.Commits, want)
	}
}

// TestLoadHistoryBoundsThePathsItHolds lowers the limit on what the walk holds
// to two short paths. A deleted path counts, a moved one counts only under its
// new name, also when that name is one already held, and a history one byte
// past the limit is refused.
func TestLoadHistoryBoundsThePathsItHolds(t *testing.T) {
	saved := maxHeldCharge
	t.Cleanup(func() { maxHeldCharge = saved })
	two := 2 * pathCharge("a.md")

	r := gittest.NewRepo(t)
	r.Write("a.md", "one\n")
	commitOn(r, "2026-01-01", "add a")
	r.Git("rm", "-q", "a.md")
	commitOn(r, "2026-01-02", "delete a")
	r.Write("b.md", "two, and nothing like the first\n")
	commitOn(r, "2026-01-03", "add b")
	r.Git("mv", "b.md", "c.md")
	commitOn(r, "2026-01-04", "move b to c")

	maxHeldCharge = two
	h, err := LoadHistory(r.Root())
	if err != nil {
		t.Fatalf("LoadHistory at the limit: %v", err)
	}
	if len(h.Files) != 1 || h.Files["c.md"].Created != "2026-01-03" {
		t.Errorf("files %+v, want c.md alone, created 2026-01-03", h.Files)
	}

	maxHeldCharge = two - 1
	h, err = LoadHistory(r.Root())
	if err == nil {
		t.Fatalf("LoadHistory answered %+v past the limit, want a refusal", h)
	}
	if !reflect.DeepEqual(h, History{}) {
		t.Errorf("a refusal came with a history: %+v", h)
	}
	for _, want := range []string{"too many paths", "2 so far", fmt.Sprintf("charged %d bytes", two), fmt.Sprintf("limit of %d", two-1)} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal lacks %q: %s", want, err)
		}
	}

	r.Git("mv", "c.md", "a.md")
	commitOn(r, "2026-01-05", "move c to the deleted a")
	r.Write("d.md", "three, unlike either of them\n")
	commitOn(r, "2026-01-06", "add d")
	maxHeldCharge = two
	if _, err := LoadHistory(r.Root()); err != nil {
		t.Fatalf("LoadHistory after a move onto a held path: %v", err)
	}
}

// TestLoadHistoryCopiesThePathsItKeeps hands the walk paths cut from log lines,
// as it gets them, and finds no name or directory it stored inside a line: one
// that were would keep the whole line in memory.
func TestLoadHistoryCopiesThePathsItKeeps(t *testing.T) {
	var lines []string
	paths := func(line string) []string {
		line = strings.Clone(line)
		lines = append(lines, line)
		return strings.Split(line, "\t")[1:]
	}
	live := map[string]*fileHist{}
	p := paths("A\tdir/one.md")
	touch(live, p[0], "2026-01-01")
	p = paths("R100\tdir/one.md\tother/two.md")
	rename(live, p[0], p[1], "2026-01-02")
	p = paths("A\tother/three.md")
	touch(live, p[0], "2026-01-03")
	// Onto a name already held.
	p = paths("R100\tother/three.md\tother/two.md")
	rename(live, p[0], p[1], "2026-01-04")
	p = paths("A\tdir/four.md")
	touch(live, p[0], "2026-01-05")

	within := func(s, line string) bool {
		at := uintptr(unsafe.Pointer(unsafe.StringData(s)))
		start := uintptr(unsafe.Pointer(unsafe.StringData(line)))
		return s != "" && at >= start && at < start+uintptr(len(line))
	}
	if len(live) != 2 {
		t.Fatalf("%d paths held, want 2", len(live))
	}
	for path, f := range live {
		for _, line := range lines {
			if within(path, line) {
				t.Errorf("the name %q is part of the line %q", path, line)
			}
			if within(f.dir, line) {
				t.Errorf("the directory of %q is part of the line %q", path, line)
			}
		}
	}
}

// TestLoadHistoryNeedsTheParentsAReplaceRefOrGraftHides takes away a parent
// that a replace ref, or a graft, tells ordinary git not to look for. git log
// still answers there; the read as stored does not.
func TestLoadHistoryNeedsTheParentsAReplaceRefOrGraftHides(t *testing.T) {
	for name, hide := range map[string]func(t *testing.T, r *gittest.Repo){
		"replace ref": func(_ *testing.T, r *gittest.Repo) { r.Git("replace", "--graft", "HEAD") },
		"graft file": func(_ *testing.T, r *gittest.Repo) {
			r.Write(".git/info/grafts", r.Git("rev-parse", "HEAD")+"\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := gittest.NewRepo(t)
			r.Write("older.md", "one\n")
			r.Commit("first")
			parent := r.Git("rev-parse", "HEAD")
			r.Write("newer.md", "two\n")
			r.Commit("second")
			hide(t, r)
			if err := os.Remove(filepath.Join(r.Root(), ".git", "objects", parent[:2], parent[2:])); err != nil {
				t.Fatal(err)
			}
			r.Git("log", "--format=%H")

			h, err := LoadHistory(r.Root())
			if err == nil {
				t.Fatalf("LoadHistory answered %+v over a missing parent, want git's failure", h)
			}
			if !reflect.DeepEqual(h, History{}) {
				t.Errorf("a failed read came with a history: %+v", h)
			}
		})
	}
}
