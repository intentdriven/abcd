package worktree_test

import (
	"bytes"
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A search over random histories for a false yes from content. Each history is
// small, over a few files that are each there or not. Branches are judged with
// no pull request, and every yes is checked a second way, by a test that works
// only from how the history was built and shares no code with the one under
// test.

const (
	searchFiles = 5
	// searchSeeds is how many histories the suite tries, about ten seconds'
	// worth, and searchBatch how many one repository holds.
	searchSeeds = 600
	searchBatch = 200
	// searchYeses is the least number of yeses by content that shows the
	// search reached the judgement it is about.
	searchYeses = 20
	// searchFor, set to a duration, has the search run for that long instead,
	// over the seeds that follow the suite's.
	searchFor = "ABCD_MERGE_SEARCH_FOR"
)

// made is one commit of a generated history: its parents, by index, and the
// files its tree holds, a bit each.
type made struct {
	parents []int
	files   uint8
	age     int
}

// history is one generated history: its commits, a parent before its child,
// and the tips of the default branch and of the branch judged.
type history struct {
	seed      int64
	commits   []made
	main, tip int
	// same gives every file one content, which has git read a removal and an
	// addition as a rename.
	same bool
	ops  []string
}

// add appends a commit holding files on parents.
func (h *history) add(files uint8, parents ...int) int {
	h.commits = append(h.commits, made{parents: parents, files: files})
	return len(h.commits) - 1
}

// held is the commits reachable from at, a bit each.
func (h *history) held(at int) uint64 {
	seen := uint64(1) << at
	for i := at; i >= 0; i-- {
		if seen&(1<<i) != 0 {
			for _, p := range h.commits[i].parents {
				seen |= 1 << p
			}
		}
	}
	return seen
}

// ancestor is a best common ancestor of a and b: the newest commit both hold.
func (h *history) ancestor(a, b int) int {
	both := h.held(a) & h.held(b)
	for i := len(h.commits) - 1; i >= 0; i-- {
		if both&(1<<i) != 0 {
			return i
		}
	}
	return 0
}

// set is files with the bits of which taken from from.
func set(files, from, which uint8) uint8 { return files&^which | from&which }

// generate makes the history of seed.
func generate(seed int64) *history {
	rng := rand.New(rand.NewSource(seed))
	h := &history{seed: seed, same: rng.Intn(6) == 0}
	some := func() uint8 {
		bits := uint8(1) << rng.Intn(searchFiles)
		if rng.Intn(3) == 0 {
			bits |= 1 << rng.Intn(searchFiles)
		}
		return bits
	}
	base := h.add(uint8(rng.Intn(1 << searchFiles)))
	h.main, h.tip = base, base
	note := func(format string, args ...any) { h.ops = append(h.ops, fmt.Sprintf(format, args...)) }
	onBranch := func(bits uint8) {
		h.tip = h.add(h.commits[h.tip].files^bits, h.tip)
		note("c%d: branch changes %05b", h.tip, bits)
	}
	// onMain commits files on the default branch, unless they are the files
	// it holds already.
	onMain := func(files uint8, format string, args ...any) {
		if files == h.commits[h.main].files {
			return
		}
		h.main = h.add(files, h.main)
		note("c%d: main "+format, append([]any{h.main}, args...)...)
	}
	own := func() []int {
		var out []int
		mine := h.held(h.tip) &^ h.held(h.main)
		for i := range h.commits {
			if mine&(1<<i) != 0 {
				out = append(out, i)
			}
		}
		return out
	}
	// extra now and then folds a second, unrelated change into a commit.
	extra := func() uint8 {
		if rng.Intn(5) == 0 {
			return some()
		}
		return 0
	}
	onBranch(some())
	for range 2 + rng.Intn(10) {
		if len(h.commits) > 40 {
			break
		}
		switch rng.Intn(12) {
		case 0:
			bits := some()
			onMain(h.commits[h.main].files^bits, "changes %05b", bits)
		case 1:
			onBranch(some())
		case 2:
			// The branch takes back something it holds that the fork did not.
			differs := h.commits[h.tip].files ^ h.commits[h.ancestor(h.main, h.tip)].files
			for i := range searchFiles {
				if at := (i + rng.Intn(searchFiles)) % searchFiles; differs&(1<<at) != 0 {
					onBranch(1<<at | extra())
					break
				}
			}
		case 3, 4:
			// Main is merged into the branch, the merge's tree made one of
			// several ways.
			if h.held(h.tip)&(1<<h.main) != 0 {
				continue
			}
			base := h.commits[h.ancestor(h.main, h.tip)].files
			ours, theirs := h.commits[h.tip].files, h.commits[h.main].files
			merged := set(ours, theirs, base^theirs)
			how := "as git would"
			switch rng.Intn(6) {
			case 0:
				merged, how = ours, "keeping the branch's side"
			case 1:
				merged, how = theirs, "keeping main's side"
			case 2:
				merged, how = set(ours, theirs, uint8(rng.Intn(1<<searchFiles))), "a side a file"
			}
			bits := extra()
			h.tip = h.add(merged^bits, h.tip, h.main)
			note("c%d: branch merges main c%d %s, changing %05b", h.tip, h.main, how, bits)
		case 5, 6:
			// A commit of the branch's own is picked onto main, where it
			// applies.
			mine := own()
			if len(mine) == 0 {
				continue
			}
			c := mine[rng.Intn(len(mine))]
			if len(h.commits[c].parents) != 1 {
				continue
			}
			before := h.commits[h.commits[c].parents[0]].files
			changed := before ^ h.commits[c].files
			if (h.commits[h.main].files^before)&changed != 0 {
				continue
			}
			onMain(h.commits[h.main].files^changed^extra(), "picks c%d", c)
		case 7, 8:
			// The branch is squashed onto main.
			changed := h.commits[h.tip].files ^ h.commits[h.ancestor(h.main, h.tip)].files
			onMain(set(h.commits[h.main].files, h.commits[h.tip].files, changed)^extra(), "squashes the branch at c%d", h.tip)
		case 9:
			// Part of what the branch holds lands.
			changed := h.commits[h.tip].files ^ h.commits[h.ancestor(h.main, h.tip)].files
			which := changed & uint8(rng.Intn(1<<searchFiles))
			onMain(set(h.commits[h.main].files, h.commits[h.tip].files, which), "takes %05b of the branch at c%d", which, h.tip)
		case 10:
			// Main makes a change the branch made.
			mine := own()
			if len(mine) == 0 {
				continue
			}
			c := mine[rng.Intn(len(mine))]
			which := h.commits[c].files ^ h.commits[h.commits[c].parents[0]].files
			onMain(set(h.commits[h.main].files, h.commits[c].files, which), "makes c%d's change of %05b itself", c, which)
		case 11:
			if rng.Intn(3) != 0 || h.held(h.main)&(1<<h.tip) != 0 {
				continue
			}
			base := h.commits[h.ancestor(h.main, h.tip)].files
			ours, theirs := h.commits[h.main].files, h.commits[h.tip].files
			h.main = h.add(set(ours, theirs, base^theirs), h.main, h.tip)
			note("c%d: main merges the branch at c%d", h.main, h.tip)
		}
	}
	// A history now and then has commit dates out of order.
	if rng.Intn(8) == 0 {
		for i := range h.commits {
			h.commits[i].age = rng.Intn(3) * 1000
		}
	}
	return h
}

// wrong explains why a yes by content would be false for h, and is empty when
// the yes stands. Either of two things makes it stand. main has a commit,
// outside the branch, whose tree matches the tip's in every file that any of the
// branch's commits changed against any parent. Or the branch has no merge
// commit, and for each of its commits main has a separate commit that makes the
// same change.
func (h *history) wrong() string {
	onMain, onBranch := h.held(h.main), h.held(h.tip)
	mine, theirs := onBranch&^onMain, onMain&^onBranch
	change := func(i int) (gained, lost uint8) {
		before, after := h.commits[h.commits[i].parents[0]].files, h.commits[i].files
		return after &^ before, before &^ after
	}
	var touched uint8
	rebased, used := true, uint64(0)
	for i := range h.commits {
		if mine&(1<<i) == 0 {
			continue
		}
		for _, p := range h.commits[i].parents {
			touched |= h.commits[i].files ^ h.commits[p].files
		}
		if len(h.commits[i].parents) != 1 {
			rebased = false
			continue
		}
		gained, lost := change(i)
		found := false
		for m := range h.commits {
			if theirs&(1<<m) == 0 || used&(1<<m) != 0 || len(h.commits[m].parents) != 1 {
				continue
			}
			if g, l := change(m); g == gained && l == lost {
				used |= 1 << m
				found = true
				break
			}
		}
		rebased = rebased && found
	}
	for m := range h.commits {
		if theirs&(1<<m) != 0 && (h.commits[m].files^h.commits[h.tip].files)&touched == 0 {
			return ""
		}
	}
	if rebased && mine != 0 {
		return ""
	}
	return fmt.Sprintf("no commit of main agrees with the tip on %05b, and not every commit's change is one of main's", touched)
}

func (h *history) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "seed %d: main c%d, branch c%d, one content %t\n  c0: holds %05b\n", h.seed, h.main, h.tip, h.same, h.commits[0].files)
	for _, op := range h.ops {
		b.WriteString("  " + op + "\n")
	}
	for i, c := range h.commits {
		fmt.Fprintf(&b, "  (c%d parents %v holds %05b)\n", i, c.parents, c.files)
	}
	return b.String()
}

// imported writes histories into a new repository, each as the branches
// h<seed>/main and h<seed>/b, and returns the repository and each branch's tip.
func imported(t *testing.T, histories []*history) (*gittest.Repo, []string) {
	t.Helper()
	repo := gittest.NewRepo(t)
	var in bytes.Buffer
	data := func(s string) { fmt.Fprintf(&in, "data %d\n%s\n", len(s), s) }
	mark := 0
	for _, h := range histories {
		first := mark + 1
		for i, c := range h.commits {
			mark++
			fmt.Fprintf(&in, "commit refs/heads/h%d/made\nmark :%d\n", h.seed, mark)
			fmt.Fprintf(&in, "committer Fixture <fixture@example.invalid> %d +0000\n", 1000000+i*10-c.age)
			data(fmt.Sprintf("c%d", i))
			for n, p := range c.parents {
				verb := "from"
				if n > 0 {
					verb = "merge"
				}
				fmt.Fprintf(&in, "%s :%d\n", verb, first+p)
			}
			in.WriteString("deleteall\n")
			for f := range searchFiles {
				if c.files&(1<<f) == 0 {
					continue
				}
				fmt.Fprintf(&in, "M 100644 inline f%d\n", f)
				if h.same {
					data("one content\n")
				} else {
					data(fmt.Sprintf("file %d\n", f))
				}
			}
		}
		fmt.Fprintf(&in, "reset refs/heads/h%d/main\nfrom :%d\n\n", h.seed, first+h.main)
		fmt.Fprintf(&in, "reset refs/heads/h%d/b\nfrom :%d\n\n", h.seed, first+h.tip)
	}
	cmd := exec.Command("git", "-C", repo.Root(), "fast-import", "--quiet", "--force")
	cmd.Env = repo.Env()
	cmd.Stdin = &in
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git fast-import: %v\n%s", err, out)
	}
	named := map[string]string{}
	for _, line := range strings.Split(repo.Git("for-each-ref", "--format=%(refname) %(objectname)", "refs/heads"), "\n") {
		name, sha, _ := strings.Cut(line, " ")
		named[name] = sha
	}
	tips := make([]string, len(histories))
	for i, h := range histories {
		tips[i] = named[fmt.Sprintf("refs/heads/h%d/b", h.seed)]
	}
	return repo, tips
}

// TestMergedByContentOverRandomHistories searches histories made from fixed
// seeds for work found nowhere else that content shows merged.
func TestMergedByContentOverRandomHistories(t *testing.T) {
	var runFor time.Duration
	if s := os.Getenv(searchFor); s != "" {
		d, err := time.ParseDuration(s)
		if err != nil {
			t.Fatalf("%s: %v", searchFor, err)
		}
		runFor = d
	}
	// A judgement cut short by a busy machine is a no, which would hide a
	// wrong yes.
	defer worktree.SwapSingleTimeForTest(time.Minute)()
	var wrongs []*history
	tried, yeses, inAll := 0, 0, 0
	start := time.Now()
	for first := int64(1); ; first += searchBatch {
		var histories []*history
		for seed := first; seed < first+searchBatch; seed++ {
			histories = append(histories, generate(seed))
		}
		repo, tips := imported(t, histories)
		var mu sync.Mutex
		var wg sync.WaitGroup
		next := make(chan int)
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range next {
					h := histories[i]
					ref := fmt.Sprintf("refs/heads/h%d/", h.seed)
					merged, by, _ := worktree.Merged(context.Background(), repo.Root(), ref+"main", ref+"b", tips[i], nil)
					if !merged {
						continue
					}
					mu.Lock()
					inAll++
					if by == "content" {
						yeses++
						if h.wrong() != "" {
							wrongs = append(wrongs, h)
						}
					}
					mu.Unlock()
				}
			}()
		}
		for i := range histories {
			next <- i
		}
		close(next)
		wg.Wait()
		tried += len(histories)
		if runFor == 0 && tried >= searchSeeds || runFor > 0 && time.Since(start) >= runFor {
			break
		}
	}
	t.Logf("%d histories, %d merged, %d of them by content, %d wrong, in %s", tried, inAll, yeses, len(wrongs), time.Since(start).Round(time.Millisecond))
	if yeses < searchYeses {
		t.Errorf("%d yeses by content in %d histories, want at least %d: the search proves nothing", yeses, tried, searchYeses)
	}
	slices.SortFunc(wrongs, func(a, b *history) int {
		if d := len(a.commits) - len(b.commits); d != 0 {
			return d
		}
		return int(a.seed - b.seed)
	})
	if len(wrongs) > 0 {
		var b strings.Builder
		for _, h := range wrongs[:min(len(wrongs), 4)] {
			fmt.Fprintf(&b, "%s: %s", h.wrong(), h)
		}
		t.Errorf("%d wrong yeses by content, the shortest:\n%s", len(wrongs), b.String())
	}
}
