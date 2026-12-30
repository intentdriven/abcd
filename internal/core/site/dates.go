package site

// The one git pass.
//
// Every date the site shows about a record — when it was written, when it
// entered the lifecycle directory it sits in now, when it was last touched — is
// a fact about git history, and history is the expensive thing to read. So it is
// read ONCE: a single `git log --reverse --name-status` walk, oldest commit
// first, replaying every add, rename and delete to reconstruct each file's
// biography. Per-file `git log` calls would be the obvious alternative and would
// multiply one process by the size of the corpus.
//
// Rename detection is what makes the middle date possible at all: the record
// moves a file between lifecycle directories (drafts → planned → shipped) rather
// than editing a status field, so "the day this intent shipped" IS "the day this
// path's directory last changed", and only `-M` can see that.

import (
	"context"
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// maxLogLine is the line length at which the history read gives up. git's log
// is taken one line at a time and no line is kept (a date or a path the walk
// stores is a copy), so the read has no limit on the log's total size. What the
// walk stores has a limit of its own, maxHeldCharge.
//
// The longest line git writes here is a rename: a status such as R100, then a
// tab and a path, twice over. core.quotePath=false leaves bytes above ASCII
// alone, but git still puts double quotes round a path holding a control byte,
// a quote or a backslash, and then writes a control byte as up to four
// characters (\001). A path of 4096 bytes, Linux's PATH_MAX, can so take
// 2 + 4*4096 = 16386 characters, and its rename line 4 + 2*(1+16386) = 32778.
// 64 KiB is about twice that.
//
// A variable so a test can reach the limit with a short path.
var maxLogLine = 64 << 10

// maxHeldCharge is what the walk may hold, counted over paths. It keeps a
// biography for every path the log names, a deleted one too (a moved one only
// under its new name), so a history can make it hold far more than the
// repository has at HEAD. Each path held is charged its length in bytes and
// heldPathCharge, for what it costs beyond its name: its biography, its slot
// in the walk's map, its slot in the answer and its dates.
//
// 2 GiB is some 6 million paths of 100 bytes, so a million of them are charged
// a sixth of it. In abcd's own repository the walk holds about 20,000 paths,
// 1.4 MB of names, charged under 7 MB: less than a 300th of it.
//
// The charge is a count, and the memory used is more. When measured, a million
// paths of 100 bytes were charged 356 MB and held 414 MB of live heap, while the
// process had taken 620 MB from the system, since Go's collector needs room
// beyond what is live. At those ratios a history at the limit asks about 3.7 GB
// of a machine, of which about 2.5 GB is live heap.
//
// A variable so a test can reach the limit with a few paths.
var maxHeldCharge int64 = 2 << 30

// heldPathCharge is the part of a path's charge that its length does not set.
const heldPathCharge = 256

// pathCharge is what holding a path counts towards maxHeldCharge.
func pathCharge(path string) int64 { return int64(len(path)) + heldPathCharge }

// FileDates is one file's biography, each date as YYYY-MM-DD.
type FileDates struct {
	// Created is the day the file first appeared, under any path.
	Created string `json:"created"`
	// Entered is the day it arrived in the directory it occupies now. For a
	// file that never moved, it equals Created.
	Entered string `json:"entered"`
	// Touched is the day the last commit changed it.
	Touched string `json:"touched"`
}

// History is the result of the one pass.
type History struct {
	// Files maps a repo-relative path (as of HEAD) to its dates.
	Files map[string]FileDates
	// First is the day of the oldest commit; Last the day of the newest.
	First string
	Last  string
	// Commits is the number of commits the walk saw.
	Commits int
}

// fileHist is a path's biography while the walk is still replaying it.
type fileHist struct {
	created string
	entered string
	touched string
	dir     string
	alive   bool
}

// LoadHistory replays the repository's history and returns every live file's
// dates. A directory that is not a git repository yields an empty history and no
// error: an unversioned tree is a state the site renders around, not a fault.
func LoadHistory(repoRoot string) (History, error) {
	h := History{Files: map[string]FileDates{}}
	if !gitutil.InRepo(repoRoot) {
		return h, nil
	}
	// `--diff-merges=first-parent` is load-bearing, not a refinement. Without it
	// git prints NO file lines for a merge commit, so a file whose content
	// entered the trunk only through a merge — a conflict resolution, a rename
	// settled while merging — is invisible to the whole walk and comes out with
	// no dates at all. That is not a rounding error in a published date; it is a
	// record the site cannot place in time, and this repository has two of them.
	//
	// The walk still visits every commit rather than only the trunk, so a file
	// written on a branch keeps the day it was WRITTEN as its creation date; the
	// merge then reads as the day it last changed, which is what landing on the
	// trunk is.
	// The read is as stored: a replace ref, a graft or a commit-graph file
	// does not change which commits and trees the dates come from.
	live := map[string]*fileHist{}
	date := ""
	var held int64
	// A refusal ends git by ending its context, since nothing it could still
	// write would be used. Lines already on their way still arrive.
	ctx, stopGit := context.WithCancel(context.Background())
	defer stopGit()
	var refused error
	refuse := func(err error) {
		refused = err
		stopGit()
	}
	err := gitutil.EachAsStoredContext(ctx, repoRoot, maxLogLine, func(line string) {
		if refused != nil {
			return
		}
		// A longer line arrives cut to the limit with nothing to say so, which
		// makes a line of exactly that length one that cannot be trusted.
		if len(line) >= maxLogLine {
			refuse(overlongLine(line))
			return
		}
		if strings.HasPrefix(line, "\x00") {
			date = strings.Clone(strings.TrimSpace(line[1:]))
			if date == "" {
				return
			}
			if h.First == "" {
				h.First = date
			}
			h.Last = date
			h.Commits++
			return
		}
		if line == "" || date == "" {
			return
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 2 {
			return
		}
		status := fields[0]
		switch {
		case strings.HasPrefix(status, "R") && len(fields) >= 3:
			held += rename(live, fields[1], fields[2], date)
		case strings.HasPrefix(status, "D"):
			if f, ok := live[fields[1]]; ok {
				f.alive = false
				f.touched = date
			}
		default:
			held += touch(live, fields[1], date)
		}
		if held > maxHeldCharge {
			refuse(tooManyPaths(len(live), held))
		}
	},
		"log", "--reverse", "--name-status", "-M", "--diff-merges=first-parent",
		"--date=short", "--pretty=format:%x00%ad")
	// The refusal comes first: ending git made err the context's, which says
	// nothing of why. With no refusal a failed run gives no history, since what
	// it handed over is only part of one.
	if refused != nil {
		return History{}, refused
	}
	if err != nil {
		return History{}, err
	}

	for path, f := range live {
		if !f.alive {
			continue
		}
		h.Files[path] = FileDates{Created: f.created, Entered: f.entered, Touched: f.touched}
	}
	return h, nil
}

// overlongLine is the refusal of a log line at the limit. It shows where the
// line's path begins, quoted with %q because the path is the repository's own
// text and may hold bytes a terminal would act on.
func overlongLine(line string) error {
	_, path, _ := strings.Cut(line, "\t")
	return fmt.Errorf("a line of git's history log reaches the %d-byte line limit, so its path may be cut short and no dates are given; the path begins %q",
		maxLogLine, path[:min(len(path), 120)])
}

// tooManyPaths is the refusal of a history whose paths pass maxHeldCharge.
func tooManyPaths(paths int, charge int64) error {
	return fmt.Errorf("git's history log names too many paths to hold: %d so far, charged %d bytes (each its length and %d more) against a limit of %d, so no dates are given",
		paths, charge, heldPathCharge, maxHeldCharge)
}

// touch records an add or a modification, and returns what it added to the
// charge of the paths held. path is part of a log line, so a path not yet held
// is stored as a copy.
func touch(live map[string]*fileHist, path, date string) (added int64) {
	f, ok := live[path]
	if !ok {
		path = strings.Clone(path)
		f = &fileHist{created: date, entered: date, dir: dirOf(path)}
		live[path] = f
		added = pathCharge(path)
	}
	// A path deleted and later re-added keeps its original creation date — the
	// record's own view is that the file came back, not that it was born twice —
	// but re-entered its directory on the day it returned.
	if !f.alive {
		f.entered = date
	}
	f.alive = true
	f.touched = date
	return added
}

// rename moves a biography from one path to another, resetting the middle date
// only when the DIRECTORY changed: a file renamed inside its lifecycle bucket
// did not change lifecycle state. It returns the change in the charge of the
// paths held. to is stored as a copy every time: assigning to a key a map
// already has replaces the string it keeps.
func rename(live map[string]*fileHist, from, to, date string) (change int64) {
	f, ok := live[from]
	if ok {
		delete(live, from)
		change -= pathCharge(from)
	} else {
		f = &fileHist{created: date, entered: date}
	}
	to = strings.Clone(to)
	if _, held := live[to]; !held {
		change += pathCharge(to)
	}
	if dirOf(to) != f.dir {
		f.entered = date
	}
	f.dir = dirOf(to)
	f.touched = date
	f.alive = true
	live[to] = f
	return change
}

// dirOf is the slash-separated parent directory of a repo-relative path.
func dirOf(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[:i]
	}
	return ""
}

// EnteredBucket is the day a record arrived in the lifecycle directory it sits
// in now — for a shipped intent, the day it shipped. It is the same fact as
// FileDates.Entered, named for the question the site actually asks of it.
func (h History) EnteredBucket(path string) string {
	return h.Files[path].Entered
}

// EffectiveDate is the date a record is placed by: the date it declares in its
// own frontmatter where it carries one, else the day its file first appeared.
// It is the ordering key of both chart arrangements, so it lives here with the
// history rather than being re-derived per consumer.
func (h History) EffectiveDate(path, frontmatterDate string) string {
	if frontmatterDate != "" {
		return frontmatterDate
	}
	return h.Files[path].Created
}

// HeadCommit is the short SHA at HEAD, or "" outside a repository. The footer
// prints it, so a build from a detached tree still says which bytes it read.
func HeadCommit(repoRoot string) string {
	if !gitutil.InRepo(repoRoot) {
		return ""
	}
	out, err := gitutil.Run(repoRoot, "rev-parse", "--short", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
