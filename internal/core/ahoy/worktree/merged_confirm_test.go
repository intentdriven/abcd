package worktree_test

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/gittest"
)

// block is a short stanza, and added is the stanza with one line put in. In a
// file of two stanzas the patch is the same whichever stanza gets the line.
const (
	block  = "job:\n  a\n  b\n  c\n  d\n  e\n  f\n"
	added  = "job:\n  a\n  b\n  c\n  new\n  d\n  e\n  f\n"
	twice  = block + block + "end\n"
	inOne  = added + block + "end\n"
	inTwo  = block + added + "end\n"
	inBoth = added + added + "end\n"
)

// cut returns a repository with files committed on main and branch b checked
// out from there.
func cut(t *testing.T, files map[string]string) *gittest.Repo {
	t.Helper()
	repo, _ := repoWithCommit(t)
	for name, content := range files {
		repo.Write(name, content)
	}
	repo.Commit("base")
	repo.Git("switch", "-q", "-c", "b")
	return repo
}

// landOnMain commits files on main as one commit.
func landOnMain(repo *gittest.Repo, files map[string]string) string {
	repo.Git("switch", "-q", "main")
	for name, content := range files {
		repo.Write(name, content)
	}
	repo.Commit("land")
	return repo.Git("rev-parse", "HEAD")
}

func utf16le(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		b.WriteByte(c)
		b.WriteByte(0)
	}
	return b.String()
}

// TestMergedSeesTheSameEditAtAnotherPlace: an edit made in one of two equal
// blocks has not landed because the same edit landed in the other.
func TestMergedSeesTheSameEditAtAnotherPlace(t *testing.T) {
	t.Run("squash", func(t *testing.T) {
		repo := cut(t, map[string]string{"f.txt": twice})
		commitFile(repo, "g.txt", "g\n")
		commitFile(repo, "f.txt", inTwo)
		landOnMain(repo, map[string]string{"g.txt": "g\n", "f.txt": inOne})
		wantMerged(t, repo, "b", false)
	})
	t.Run("rebase", func(t *testing.T) {
		repo := cut(t, map[string]string{"f.txt": twice})
		c := commitFile(repo, "g.txt", "g\n")
		commitFile(repo, "f.txt", inTwo)
		rebaseOnMain(repo, c)
		commitFile(repo, "f.txt", inOne)
		wantMerged(t, repo, "b", false)
		if worktree.Rebased(context.Background(), repo.Root(), "main", repo.Git("rev-parse", "b")) {
			t.Error("Rebased says yes")
		}
	})
}

// TestMergedSeesARenameAfterABinaryFile: the name of a file whose patch follows
// a binary file's is part of the change.
func TestMergedSeesARenameAfterABinaryFile(t *testing.T) {
	repo := cut(t, map[string]string{"k.txt": "k\n"})
	repo.Write("a.png", "\x00\x01a")
	repo.Write("b.png", "\x00\x01b")
	repo.Commit("two pictures")
	squashOnMain(repo, "b")
	wantMerged(t, repo, "b", true)
	repo.Git("switch", "-q", "b")
	repo.Git("mv", "b.png", "c.png")
	repo.Git("commit", "-q", "-m", "rename")
	repo.Git("switch", "-q", "main")
	wantMerged(t, repo, "b", false)
}

// TestMergedSeesTextAfterANUL: a line that differs only past a NUL byte is a
// different line, where an attribute has git show the file as text.
func TestMergedSeesTextAfterANUL(t *testing.T) {
	files := map[string]string{".gitattributes": "*.rc diff\n", "app.rc": utf16le("hello one\n")}
	t.Run("another word landed", func(t *testing.T) {
		repo := cut(t, files)
		commitFile(repo, "app.rc", utf16le("hello two\n"))
		landOnMain(repo, map[string]string{"app.rc": utf16le("hello six\n")})
		wantMerged(t, repo, "b", false)
	})
	t.Run("the same word landed", func(t *testing.T) {
		repo := cut(t, files)
		commitFile(repo, "app.rc", utf16le("hello two\n"))
		landOnMain(repo, map[string]string{"app.rc": utf16le("hello two\n")})
		wantMerged(t, repo, "b", true)
	})
}

// TestMergedIsNotSwayedByDiffSettings: settings of the repository's own that
// change the patch's shape change no answer.
func TestMergedIsNotSwayedByDiffSettings(t *testing.T) {
	t.Run("diff.context", func(t *testing.T) {
		lines := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n"
		repo := cut(t, map[string]string{"l.txt": lines})
		commitFile(repo, "l.txt", strings.Replace(lines, "9\n", "9\nnew\n", 1))
		landOnMain(repo, map[string]string{"l.txt": strings.Replace(lines, "2\n", "2\nnew\n", 1)})
		repo.Git("config", "diff.context", "0")
		wantMerged(t, repo, "b", false)
	})
	t.Run("diff.suppressBlankEmpty", func(t *testing.T) {
		repo := cut(t, map[string]string{"blank.txt": "one\n\n\nfour\nfive\n", "second.txt": "1\n2\n3\n4\n5\n", "third.txt": "x\n"})
		commitFile(repo, "blank.txt", "one\n\n\nFOUR\nfive\n")
		commitFile(repo, "second.txt", "1\n2\nTHREE\n4\n5\n")
		squashOnMain(repo, "b")
		repo.Git("switch", "-q", "b")
		commitFile(repo, "third.txt", "y\n")
		repo.Git("switch", "-q", "main")
		repo.Git("config", "diff.suppressBlankEmpty", "true")
		wantMerged(t, repo, "b", false)
	})
}

// TestMergedUnderAMergeDriverOfTheRepositorys: a merge driver the repository
// configures, here one that always keeps the default branch's side, is not run
// for the judgement.
func TestMergedUnderAMergeDriverOfTheRepositorys(t *testing.T) {
	withDriver := func(t *testing.T) *gittest.Repo {
		t.Helper()
		repo := cut(t, map[string]string{"f.txt": twice, ".gitattributes": "f.txt merge=keepdefault\n"})
		repo.Git("config", "merge.keepdefault.driver", "true")
		return repo
	}
	t.Run("an edit that did not land", func(t *testing.T) {
		repo := withDriver(t)
		commitFile(repo, "f.txt", inTwo)
		landOnMain(repo, map[string]string{"f.txt": inOne})
		wantMerged(t, repo, "b", false)
	})
	// Both sides change f.txt, so a replay runs a driver for it.
	t.Run("an edit that landed beside another", func(t *testing.T) {
		repo := withDriver(t)
		commitFile(repo, "f.txt", inTwo)
		landOnMain(repo, map[string]string{"f.txt": "top\n" + twice})
		landOnMain(repo, map[string]string{"f.txt": "top\n" + inTwo})
		wantMerged(t, repo, "b", true)
	})
}

// TestMergedCountsExactLandingsAmongOtherChanges: the landings that must still
// count, with other work on main between, above the change included.
func TestMergedCountsExactLandingsAmongOtherChanges(t *testing.T) {
	above := strings.Repeat("top\n", 9)
	t.Run("squash", func(t *testing.T) {
		repo := cut(t, map[string]string{"f.txt": twice})
		commitFile(repo, "f.txt", inTwo)
		commitFile(repo, "g.txt", "g\n")
		landOnMain(repo, map[string]string{"f.txt": above + twice})
		landOnMain(repo, map[string]string{"other.txt": "o\n"})
		landOnMain(repo, map[string]string{"f.txt": above + inTwo, "g.txt": "g\n"})
		wantMerged(t, repo, "b", true)
	})
	t.Run("rebase", func(t *testing.T) {
		repo := cut(t, map[string]string{"f.txt": twice})
		commitFile(repo, "f.txt", inTwo)
		commitFile(repo, "f.txt", inBoth)
		landOnMain(repo, map[string]string{"f.txt": above + twice})
		landOnMain(repo, map[string]string{"f.txt": above + inTwo})
		landOnMain(repo, map[string]string{"f.txt": above + inBoth})
		wantMerged(t, repo, "b", true)
	})
	t.Run("two binary files", func(t *testing.T) {
		repo := cut(t, map[string]string{"k.txt": "k\n"})
		repo.Write("a.png", "\x00\x01a")
		repo.Write("b.png", "\x00\x01b")
		repo.Commit("two pictures")
		landOnMain(repo, map[string]string{"other.txt": "o\n"})
		landOnMain(repo, map[string]string{"a.png": "\x00\x01a", "b.png": "\x00\x01b"})
		wantMerged(t, repo, "b", true)
	})
}

// oldMergeTree stands in a git older than 2.40, whose merge-tree does not know
// `--merge-base`.
func oldMergeTree(t *testing.T) {
	t.Helper()
	shimGit(t, `for a in "$@"; do
  case "$a" in --merge-base=*) echo "error: unknown option 'merge-base'" >&2; exit 129 ;; esac
done`)
}

// TestMergedByContentNeedsAReplay: a git that cannot replay a change shows
// nothing merged by its content, and still takes git's ancestry.
func TestMergedByContentNeedsAReplay(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "squashed")
	commitFile(repo, "s.txt", "s\n")
	squashOnMain(repo, "squashed")
	repo.Git("switch", "-q", "-c", "kept")
	commitFile(repo, "k.txt", "k\n")
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--no-ff", "-m", "merge kept", "kept")
	oldMergeTree(t)
	wantMerged(t, repo, "squashed", false)
	if merged, by := mergedInto(t, repo, "kept"); !merged || by != "ancestry" {
		t.Errorf("a branch merged by a merge commit: merged %v by %q, want ancestry", merged, by)
	}
}

// TestMergedTriesEachCommitOfOneID: several commits of the default branch can
// share the patch id of the branch's change; each is tried in turn, up to a
// small number, and past it the branch is not merged.
func TestMergedTriesEachCommitOfOneID(t *testing.T) {
	// blocks is ten equal blocks, those named in edited holding the line.
	blocks := func(edited map[int]bool) string {
		var b strings.Builder
		for i := range 10 {
			if edited[i] {
				b.WriteString(added)
			} else {
				b.WriteString(block)
			}
		}
		return b.String() + "end\n"
	}
	for _, c := range []struct {
		later int
		want  bool
	}{{later: 1, want: true}, {later: 9, want: false}} {
		t.Run(fmt.Sprintf("%d newer", c.later), func(t *testing.T) {
			repo := cut(t, map[string]string{"f.txt": blocks(nil)})
			commitFile(repo, "f.txt", blocks(map[int]bool{9: true}))
			landOnMain(repo, map[string]string{"other.txt": "o\n"})
			edited := map[int]bool{9: true}
			landOnMain(repo, map[string]string{"f.txt": blocks(edited)})
			for i := range c.later {
				edited[i] = true
				landOnMain(repo, map[string]string{"f.txt": blocks(edited)})
			}
			wantMerged(t, repo, "b", c.want)
		})
	}
}

// TestASingleJudgementStopsAfterFailedReads: a read that failed counts against
// what one judgement may read, so a history git cannot show is not read through
// to its end.
func TestASingleJudgementStopsAfterFailedReads(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	mine := commitFile(repo, "f.py", plain)
	repo.Git("switch", "-q", "main")
	for i := range 40 {
		commitFile(repo, "m.txt", fmt.Sprintln(i))
	}
	log := filepath.Join(t.TempDir(), "reads")
	shimGit(t, `patch= own=
for a in "$@"; do
  case "$a" in -p) patch=1 ;; `+mine+`) own=1 ;; esac
done
if [ -n "$patch" ] && [ -z "$own" ]; then echo read >> '`+log+`'; exit 128; fi`)
	wantMerged(t, repo, "b", false)
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "read"); n > 8 {
		t.Errorf("%d reads failed in one judgement, want at most 8", n)
	}
}

// TestASingleJudgementReplaysABoundedNumberOfCommits: each commit of a rebase
// merge is replayed, a process a commit, and the judgement the shell guard asks
// under its hook's time limit makes a bounded number of them; a run of its own
// makes them all.
func TestASingleJudgementReplaysABoundedNumberOfCommits(t *testing.T) {
	repo, _ := repoWithCommit(t)
	base := repo.Git("rev-parse", "main")
	repo.Git("switch", "-q", "-c", "b")
	for i := range 257 {
		commitFile(repo, fmt.Sprintf("n/%d.txt", i), "n\n")
	}
	repo.Git("switch", "-q", "main")
	commitFile(repo, "other.txt", "o\n")
	repo.Git("cherry-pick", base+"..b")
	// The count of replays is what is tried, so the time is lifted.
	defer worktree.SwapSingleTimeForTest(time.Hour)()
	wantMerged(t, repo, "b", false)
	tip := repo.Git("rev-parse", "b")
	if _, _, why := worktree.Merged(context.Background(), repo.Root(), "main", "b", tip, nil); why != worktree.NotInFull {
		t.Errorf("a judgement that spent its replays says %d, want not judged in full", why)
	}
	if !worktree.Rebased(context.Background(), repo.Root(), "main", tip) {
		t.Error("a run of its own did not replay every commit")
	}
}

// filesIn is every file below dir, a repository's git directory included.
func filesIn(t *testing.T, dir string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out[p] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestJudgingByContentAddsNoFileToTheRepository: a replay's merge stores what
// it makes somewhere other than the judged repository, for a match, a refused
// match and a conflict, so a dry run writes nothing. The one object name of 64
// digits is judged the same.
func TestJudgingByContentAddsNoFileToTheRepository(t *testing.T) {
	blockC := strings.Replace(block, "  c\n", "  C\n", 1)
	for _, c := range []struct {
		name, format string
		tip          string
		between      string // main's f.txt before the landing, "" for as cut
		landed       string
		want         bool
	}{
		{name: "a match", tip: inOne, landed: inOne, want: true},
		{name: "a match by names of 64 digits", format: "sha256", tip: inOne, landed: inOne, want: true},
		{name: "a refused match", tip: inTwo, landed: inOne},
		{name: "a conflict", tip: inOne, between: blockC + block + "end\n", landed: blockC + added + "end\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.format != "" {
				t.Setenv("GIT_DEFAULT_HASH", c.format)
			}
			repo := cut(t, map[string]string{"f.txt": twice, "g.txt": "g\n"})
			commitFile(repo, "f.txt", c.tip)
			repo.Git("switch", "-q", "main")
			commitFile(repo, "g.txt", "another\n")
			if c.between != "" {
				commitFile(repo, "f.txt", c.between)
			}
			landOnMain(repo, map[string]string{"f.txt": c.landed})
			tip := repo.Git("rev-parse", "b")
			if c.format != "" && len(tip) != 64 {
				t.Fatalf("the repository names %s by %d digits, want 64", tip, len(tip))
			}
			before := filesIn(t, repo.Root())
			for name, run := range map[string]func() (bool, string){
				"one judgement": func() (bool, string) {
					merged, by, _ := worktree.Merged(context.Background(), repo.Root(), "main", "b", tip, nil)
					return merged, by
				},
				"a whole run": func() (bool, string) {
					return worktree.NewRun(context.Background(), repo.Root()).Merged("main", "b", tip, nil)
				},
			} {
				if got, by := run(); got != c.want {
					t.Errorf("%s: merged %t (%q), want %t", name, got, by, c.want)
				}
			}
			after := filesIn(t, repo.Root())
			for p := range after {
				if !before[p] {
					t.Errorf("judging made %s", p)
				}
			}
			for p := range before {
				if !after[p] {
					t.Errorf("judging removed %s", p)
				}
			}
		})
	}
}
