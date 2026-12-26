package sheetread

// lane.go is what git says of one landed change: the lane's own commits (those
// the merge's second parent reaches and its first does not), in topological
// order, and the files each changed. Everything here is a read of history as
// stored, so no replace ref stands one commit in for another.

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/gitutil"
)

const (
	maxLaneLog  = 32 << 20
	maxFilesOut = 8 << 20
	maxDiffOut  = 16 << 20
)

// laneCommit is one commit of the lane.
type laneCommit struct {
	SHA     string
	Parents []string
	// Records marks the lane's records commit: the one carrying the admission
	// trailer the loop writes (landings.ParseAdmitted).
	Records bool
}

// merge reports whether the commit merges something in: the lane's own work
// is the commits that do not.
func (c laneCommit) merge() bool { return len(c.Parents) > 1 }

// lane is the commits of one change, oldest first.
type lane struct {
	First, Second string
	Commits       []laneCommit
	index         map[string]int
	files         map[string][]string
}

func (r *Reader) git(ctx context.Context, limit int, stdin string, args ...string) (string, error) {
	out, err := gitutil.RunCappedBytesAsStoredContext(ctx, r.Dir, stdin, limit, args...)
	return strings.TrimRight(string(out), "\n"), err
}

// has reports whether the object store holds the commit sha names.
func (r *Reader) has(ctx context.Context, sha string) bool {
	if !gitutil.IsFullSHA(sha) {
		return false
	}
	_, err := r.git(ctx, 1<<10, "", "cat-file", "-e", sha+"^{commit}")
	return err == nil
}

// isAncestor reports whether a is b or one of its ancestors. A commit the
// store does not hold is no ancestor of anything.
func (r *Reader) isAncestor(ctx context.Context, a, b string) bool {
	if a == b {
		return r.has(ctx, a)
	}
	if !r.has(ctx, a) || !r.has(ctx, b) {
		return false
	}
	ok, err := gitutil.IsAncestorAsStored(r.Dir, a, b)
	return err == nil && ok
}

// parentsOf is a commit's own parents.
func (r *Reader) parentsOf(ctx context.Context, commit string) ([]string, error) {
	out, err := r.git(ctx, 1<<12, "", "rev-list", "--parents", "-n", "1", commit, "--")
	if err != nil {
		return nil, err
	}
	f := strings.Fields(out)
	if len(f) == 0 || f[0] != commit {
		return nil, fmt.Errorf("git did not name the parents of %s", commit)
	}
	return f[1:], nil
}

// readLane reads the commits second reaches and first does not.
func (r *Reader) readLane(ctx context.Context, first, second string) (*lane, error) {
	raw, err := r.git(ctx, maxLaneLog, "", "log", "-z", "--topo-order", "--reverse", "--no-show-signature",
		"--format=%H%x1f%P%x1f%B", second, "^"+first, "--")
	if err != nil {
		return nil, err
	}
	ln := &lane{First: first, Second: second, index: map[string]int{}, files: map[string][]string{}}
	for rec := range strings.SplitSeq(raw, "\x00") {
		rec = strings.TrimPrefix(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		f := strings.SplitN(rec, "\x1f", 3)
		if len(f) != 3 || !gitutil.IsFullSHA(f[0]) {
			return nil, fmt.Errorf("the lane's history does not read apart into commits")
		}
		c := laneCommit{SHA: f[0], Parents: strings.Fields(f[1])}
		_, c.Records = landings.ParseAdmitted(f[2])
		ln.index[c.SHA] = len(ln.Commits)
		ln.Commits = append(ln.Commits, c)
	}
	return ln, nil
}

func (ln *lane) in(sha string) bool { _, ok := ln.index[sha]; return ok }

// reach is the lane's commits head reaches, head included.
func (ln *lane) reach(head string) map[string]bool {
	out := map[string]bool{}
	var stack []string
	if ln.in(head) {
		stack = append(stack, head)
	}
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if out[c] {
			continue
		}
		out[c] = true
		for _, p := range ln.Commits[ln.index[c]].Parents {
			if ln.in(p) && !out[p] {
				stack = append(stack, p)
			}
		}
	}
	return out
}

// between is the lane's commits that to reaches and from does not, oldest
// first: what was committed after from, up to and including to.
func (ln *lane) between(from, to string) []laneCommit {
	reachFrom, reachTo := ln.reach(from), ln.reach(to)
	var out []laneCommit
	for _, c := range ln.Commits {
		if reachTo[c.SHA] && !reachFrom[c.SHA] {
			out = append(out, c)
		}
	}
	return out
}

// descends reports whether b is a. or a lane commit above it.
func (ln *lane) descends(b, a string) bool { return ln.reach(b)[a] }

// filesOf is the files one lane commit changed, a merge none: what a merge of
// the default branch brought in is not the lane's own work.
func (r *Reader) filesOf(ctx context.Context, ln *lane, c laneCommit) ([]string, error) {
	if c.merge() {
		return nil, nil
	}
	if f, ok := ln.files[c.SHA]; ok {
		return f, nil
	}
	raw, err := r.git(ctx, maxFilesOut, "", "diff-tree", "-r", "--root", "--no-commit-id", "--name-only", "-z", c.SHA, "--")
	if err != nil {
		return nil, err
	}
	var out []string
	for n := range strings.SplitSeq(raw, "\x00") {
		if n != "" {
			out = append(out, n)
		}
	}
	ln.files[c.SHA] = out
	return out, nil
}

// fileSet is the files the commits changed.
func (r *Reader) fileSet(ctx context.Context, ln *lane, cs []laneCommit) (map[string]bool, error) {
	set := map[string]bool{}
	for _, c := range cs {
		fs, err := r.filesOf(ctx, ln, c)
		if err != nil {
			return nil, err
		}
		for _, f := range fs {
			set[f] = true
		}
	}
	return set, nil
}

// patchID is the stable patch id of one commit's change, "" where it cannot
// be had (an empty change, a change past the bound, a missing commit). Two
// changes can share an id, so joinRebased replays a match before it believes
// it.
func (r *Reader) patchID(ctx context.Context, sha string) string {
	diff, err := r.git(ctx, maxDiffOut, "", "diff-tree", "-p", "--root", "--no-commit-id", sha, "--")
	if err != nil || diff == "" {
		return ""
	}
	out, err := r.git(ctx, 1<<10, diff+"\n", "patch-id", "--stable")
	if err != nil {
		return ""
	}
	if f := strings.Fields(out); len(f) >= 1 {
		return f[0]
	}
	return ""
}

var (
	mergeSubjectRe  = regexp.MustCompile(`^Merge pull request #([0-9]{1,9}) from [A-Za-z0-9_.-]+/(.+)$`)
	squashSubjectRe = regexp.MustCompile(`\(#([0-9]{1,9})\)\s*$`)
)

// branchFromSubject reads the branch a forge's merge commit subject names, "",
// 0 for a subject that is not one.
func branchFromSubject(subject string) (string, int) {
	m := mergeSubjectRe.FindStringSubmatch(strings.TrimSpace(subject))
	if m == nil {
		return "", 0
	}
	var n int
	fmt.Sscanf(m[1], "%d", &n)
	return m[2], n
}

// prFromSubject reads the pull request a first-parent commit's subject names.
func prFromSubject(subject string) int {
	subject = strings.TrimSpace(subject)
	if m := mergeSubjectRe.FindStringSubmatch(subject); m != nil {
		var n int
		fmt.Sscanf(m[1], "%d", &n)
		return n
	}
	if m := squashSubjectRe.FindStringSubmatch(subject); m != nil {
		var n int
		fmt.Sscanf(m[1], "%d", &n)
		return n
	}
	return 0
}

// diffLines is the new-side line ranges the change on b since it left a made
// in file, from the zero-context diff against the merge-base: what the default
// branch gained meanwhile is not the change's.
func (r *Reader) diffLines(ctx context.Context, a, b, file string) ([][2]int, error) {
	out, err := r.git(ctx, maxDiffOut, "", "diff", "-U0", "--no-color", "--no-ext-diff", "--no-textconv", a+"..."+b, "--", file)
	if err != nil {
		return nil, err
	}
	var rs [][2]int
	for line := range bytes.SplitSeq([]byte(out), []byte("\n")) {
		m := hunkRe.FindSubmatch(line)
		if m == nil {
			continue
		}
		var start, n int
		fmt.Sscanf(string(m[1]), "%d", &start)
		n = 1
		if len(m[2]) > 0 {
			fmt.Sscanf(string(m[2]), "%d", &n)
		}
		if n > 0 {
			rs = append(rs, [2]int{start, start + n - 1})
		}
	}
	return rs, nil
}

var hunkRe = regexp.MustCompile(`^@@ -[0-9,]+ \+([0-9]+)(?:,([0-9]+))? @@`)

// changedFiles is every file the change changed since it left the default
// branch, read from the merge-base of the merge's two parents.
func (r *Reader) changedFiles(ctx context.Context, first, second string) (map[string]bool, error) {
	out, err := r.git(ctx, maxFilesOut, "", "diff", "--name-only", "-z", "--no-ext-diff", "--no-textconv", first+"..."+second, "--")
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for n := range strings.SplitSeq(out, "\x00") {
		if n != "" {
			set[n] = true
		}
	}
	return set, nil
}

func indexOfSHA(cs []laneCommit, sha string) int {
	return slices.IndexFunc(cs, func(c laneCommit) bool { return c.SHA == sha })
}
