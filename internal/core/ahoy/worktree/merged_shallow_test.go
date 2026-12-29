package worktree_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/gittest"
)

// fetchShallow gives repo a bare copy of its main and branch, and fetches both
// from it with a depth of one, which cuts repo's own history short at their
// tips while every object stays.
func fetchShallow(t *testing.T, repo *gittest.Repo, branch string) {
	t.Helper()
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, origin)
	repo.Git("push", "-q", origin, "main", branch)
	repo.Git("fetch", "-q", "--depth", "1", "file://"+origin, branch, "main")
	if got := repo.Git("rev-parse", "--is-shallow-repository"); got != "true" {
		t.Fatalf("shallow = %q after a fetch with a depth", got)
	}
}

// alike builds a case that patch ids cannot tell apart: b changes file one way
// and main another, the difference lying where an id does not look, and both
// add the same y. So b has not landed.
func alike(t *testing.T, attributes, file, base, mine, theirs string) *gittest.Repo {
	t.Helper()
	files := map[string]string{file: base}
	if attributes != "" {
		files[".gitattributes"] = attributes
	}
	repo := cut(t, files)
	commitFile(repo, file, mine)
	commitFile(repo, "y.txt", "y\n")
	repo.Git("switch", "-q", "main")
	commitFile(repo, file, theirs)
	commitFile(repo, "y.txt", "y\n")
	return repo
}

// shallowAnswer stands in a git whose answer to whether the repository is
// shallow is body.
func shallowAnswer(t *testing.T, body string) {
	t.Helper()
	shimGit(t, `for a in "$@"; do
  case "$a" in --is-shallow-repository) `+body+` ;; esac
done`)
}

// TestMergedNeedsTheWholeHistory: in a history cut short a listing of a
// branch's commits ends at the cut, so content shows nothing merged; git's
// ancestry still does, since a cut only takes parents away.
func TestMergedNeedsTheWholeHistory(t *testing.T) {
	for name, c := range map[string]struct{ attributes, file, base, mine, theirs string }{
		"text past a NUL byte": {"*.rc diff\n", "app.rc", utf16le("base\n"), utf16le("my own work\n"), utf16le("main has this\n")},
		"indentation":          {"", "f.py", "def f(x):\n    pass\n", "def f(x):\n    return x\n", "def f(x):\n        return x\n"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := alike(t, c.attributes, c.file, c.base, c.mine, c.theirs)
			wantMerged(t, repo, "b", false)
			fetchShallow(t, repo, "b")
			wantMerged(t, repo, "b", false)
			if worktree.Rebased(context.Background(), repo.Root(), "main", repo.Git("rev-parse", "b")) {
				t.Error("Rebased says yes")
			}
		})
		t.Run(name+", cut between the reads", func(t *testing.T) {
			repo := alike(t, c.attributes, c.file, c.base, c.mine, c.theirs)
			fetchShallow(t, repo, "b")
			// git is made to say the history is whole. What is left to refuse
			// is the listing, where a commit at the cut shows no parent.
			shallowAnswer(t, "echo false; exit 0")
			wantMerged(t, repo, "b", false)
			if worktree.Rebased(context.Background(), repo.Root(), "main", repo.Git("rev-parse", "b")) {
				t.Error("Rebased says yes")
			}
		})
	}

	// squashed returns a repository where b landed by a squash and kept by a merge
	// commit, with the commit that b's squash made.
	squashed := func(t *testing.T) (*gittest.Repo, string) {
		t.Helper()
		repo, _ := repoWithCommit(t)
		repo.Git("switch", "-q", "-c", "kept")
		commitFile(repo, "k.txt", "k\n")
		repo.Git("switch", "-q", "main")
		repo.Git("merge", "-q", "--no-ff", "--no-edit", "kept")
		repo.Git("switch", "-q", "-c", "b")
		commitFile(repo, "f.py", plain)
		squashOnMain(repo, "b")
		return repo, repo.Git("rev-parse", "main")
	}
	answers := func(t *testing.T, repo *gittest.Repo, landed string, want bool) {
		t.Helper()
		wantMerged(t, repo, "b", want)
		tip := repo.Git("rev-parse", "b")
		if got := worktree.Rebased(context.Background(), repo.Root(), "main", tip); got != want {
			t.Errorf("Rebased = %v, want %v", got, want)
		}
		if got := worktree.Replayed(context.Background(), repo.Root(), tip+"^", tip, landed); got != want {
			t.Errorf("Replayed = %v, want %v", got, want)
		}
		if merged, by := mergedInto(t, repo, "kept"); !merged || by != "ancestry" {
			t.Errorf("a branch merged by a merge commit: merged %v by %q, want ancestry", merged, by)
		}
	}
	t.Run("a shallow repository keeps a branch that did land", func(t *testing.T) {
		repo, landed := squashed(t)
		answers(t, repo, landed, true)
		// A cut at the first commit hides no parent: the repository is
		// shallow all the same.
		repo.Write(".git/shallow", repo.Git("rev-list", "--max-parents=0", "main")+"\n")
		answers(t, repo, landed, false)
	})
	for name, body := range map[string]string{
		"a read that fails":              "exit 128",
		"a git that does not know it":    `echo "$a"; exit 0`,
		"an answer that is neither word": "echo; exit 0",
	} {
		t.Run("no clear answer: "+name, func(t *testing.T) {
			repo, landed := squashed(t)
			shallowAnswer(t, body)
			answers(t, repo, landed, false)
		})
	}
}

// TestARunAsksOnceWhetherHistoryIsWhole: a listing asks once for all its
// branches, afresh each time, and a judgement of its own asks for itself; only
// a yes by content is asked about once more.
func TestARunAsksOnceWhetherHistoryIsWhole(t *testing.T) {
	repo, _ := repoWithCommit(t)
	for _, name := range []string{"one", "two", "three"} {
		p := addToLane(t, repo, name)
		commitIn(t, repo, p, name+".txt", name+"\n")
	}
	commitFile(repo, "m.txt", "m\n")
	log := filepath.Join(t.TempDir(), "asked")
	shallowAnswer(t, "echo asked >> '"+log+"'")
	asked := func() int {
		t.Helper()
		b, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return strings.Count(string(b), "asked")
	}
	for n := 1; n <= 2; n++ {
		if _, err := worktree.List(repo.Root(), worktree.ListOptions{Forge: unreachable}); err != nil {
			t.Fatal(err)
		}
		if got := asked(); got != n {
			t.Fatalf("after %d listing(s) git was asked %d times, want %d", n, got, n)
		}
	}
	wantMerged(t, repo, "one", false)
	if got := asked(); got != 3 {
		t.Errorf("a judgement of its own: git was asked %d times in all, want 3", got)
	}
	repo.Git("switch", "-q", "-c", "landed")
	commitFile(repo, "l.txt", "l\n")
	squashOnMain(repo, "landed")
	wantMerged(t, repo, "landed", true)
	if got := asked(); got != 5 {
		t.Errorf("a yes by content: git was asked %d times in all, want 5", got)
	}
}

// cutAfterAsked stands in a git that answers the first question whether the
// repository is shallow as it then is, no, and cuts the history at boundary
// straight after, as a fetch with a depth running beside the judgement can.
// Every later question is git's own to answer. It returns a function that
// makes the history whole again and the next question the first.
func cutAfterAsked(t *testing.T, repo *gittest.Repo, boundary string) (again func()) {
	t.Helper()
	shallow := filepath.Join(repo.Root(), ".git", "shallow")
	asked := filepath.Join(t.TempDir(), "asked")
	shallowAnswer(t, "if [ ! -e '"+asked+"' ]; then : > '"+asked+"'; echo "+boundary+" > '"+shallow+"'; echo false; exit 0; fi")
	return func() {
		t.Helper()
		for _, p := range []string{shallow, asked} {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
		}
	}
}

// TestContentAsksAgainBeforeItSaysYes: a fetch with a depth can cut the history
// after a run asked whether it is whole, so every yes by content asks again.
func TestContentAsksAgainBeforeItSaysYes(t *testing.T) {
	// The cut falls on main's side of one of two common ancestors, so that
	// git names the other alone, and main's last commit is then a squash of
	// the change since it: only the second question is left to refuse.
	t.Run("a second common ancestor hidden", func(t *testing.T) {
		repo, _ := repoWithCommit(t)
		repo.Git("switch", "-q", "-c", "b")
		repo.Git("switch", "-q", "main")
		repo.Write("x.txt", "x\n")
		p := commitDated(t, repo, "2020-01-01T00:00:00Z", "add x")
		between := commitFile(repo, "q.txt", "q\n")
		repo.Git("switch", "-q", "b")
		repo.Write("c1.txt", "c1\n")
		c1 := commitDated(t, repo, "2020-01-02T00:00:00Z", "c1")
		repo.Git("switch", "-q", "main")
		repo.Git("merge", "-q", "--no-ff", "--no-edit", "b")
		repo.Git("switch", "-q", "b")
		repo.Git("merge", "-q", "--no-ff", "--no-edit", p)
		commitFile(repo, "w.txt", "w\n")
		repo.Git("switch", "-q", "main")
		repo.Git("rm", "-q", "x.txt")
		repo.Git("commit", "-q", "-m", "main removes x")
		repo.Write("x.txt", "x\n")
		repo.Write("w.txt", "w\n")
		repo.Commit("add x and w")
		tip := repo.Git("rev-parse", "b")
		if n := len(strings.Fields(repo.Git("merge-base", "--all", "main", "b"))); n != 2 {
			t.Fatalf("main and b have %d best common ancestors, want 2", n)
		}
		again := cutAfterAsked(t, repo, between)
		merged, by, why := worktree.Merged(context.Background(), repo.Root(), "main", "b", tip, nil)
		if merged || why != worktree.CutShort {
			t.Errorf("merged %v by %q, reason %d; want not merged, the history cut short", merged, by, why)
		}
		// The cut did hide one of the two.
		if got := strings.Fields(repo.Git("merge-base", "--all", "main", "b")); len(got) != 1 || got[0] != c1 {
			t.Fatalf("after the cut git names %v, want c1 alone", got)
		}
		again()
		wantMerged(t, repo, "b", false)
	})

	// A branch that did land, cut at the first commit, which hides no parent.
	repo, _ := repoWithCommit(t)
	root := repo.Git("rev-parse", "main")
	repo.Git("switch", "-q", "-c", "b")
	commitFile(repo, "f.py", plain)
	squashOnMain(repo, "b")
	tip, landed := repo.Git("rev-parse", "b"), repo.Git("rev-parse", "main")
	ctx := context.Background()
	for name, yes := range map[string]func() bool{
		"Merged": func() bool {
			merged, _, _ := worktree.Merged(ctx, repo.Root(), "main", "b", tip, nil)
			return merged
		},
		"a listing's judgement": func() bool {
			merged, _ := worktree.NewRun(ctx, repo.Root()).Merged("main", "b", tip, nil)
			return merged
		},
		"Rebased":  func() bool { return worktree.Rebased(ctx, repo.Root(), "main", tip) },
		"Replayed": func() bool { return worktree.Replayed(ctx, repo.Root(), tip+"^", tip, landed) },
	} {
		t.Run(name, func(t *testing.T) {
			if !yes() {
				t.Fatal("a landed branch in a whole history reads as not landed")
			}
			cutAfterAsked(t, repo, root)
			if yes() {
				t.Error("yes, over a history cut after the first question")
			}
			if err := os.Remove(filepath.Join(repo.Root(), ".git", "shallow")); err != nil {
				t.Fatal(err)
			}
		})
	}
}
