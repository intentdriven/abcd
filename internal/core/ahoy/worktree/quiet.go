package worktree

// quiet.go is the quiet rule (spc-2609301811532881, step 5; decision 3): an
// unmerged worktree in the lane is quiet when its last activity is older than
// the quiet window and no pull request for its branch is open (where a forge
// answered; without one the window alone decides). A forge that answers but
// whose open pull requests cannot be read whole leaves no worktree quiet. Prune lists each quiet
// candidate with a dossier and leaves it, unless the person names it with
// --yes; the core never prompts. A named candidate takes prune's own archive,
// refusals and removal, so uncommitted work stays until the person commits or
// discards it.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// OutcomeQuiet is a quiet candidate's outcome: listed with its dossier and
// left in place.
const OutcomeQuiet = "quiet"

// The quiet window's configuration: the layered key, its bundled default,
// and the most days it takes. The ceiling keeps the window's arithmetic far
// from overflow, where a huge window would wrap round and read every
// worktree as quiet.
const (
	QuietDaysKey     = "worktrees.quiet_days"
	DefaultQuietDays = 14
	maxQuietDays     = 36500
)

// The dossier's bounds. A dossier is read by a person deciding whether to
// name a worktree, so it shows the first few of each list, and its reads are
// bounded like every other read of another checkout's history.
const (
	dossierPaths    = 5
	dossierSubjects = 10
	dossierRecords  = 20
	subjectsCap     = 1 << 20
	namesCap        = 1 << 20
	shortstatCap    = 4 << 10
)

// QuietDays reads the quiet window, worktrees.quiet_days, through the layered
// configuration resolver: the repository's .abcd/config.json, then
// ~/.abcd.noindex/config.json, then DefaultQuietDays. It claims the worktrees
// namespace, so a misspelt key, a value below 1 or one that is not a whole
// number is refused naming its file, never replaced by the default.
func QuietDays(r layered.Roots) (int, error) {
	s, err := layered.Load(layered.Config, r)
	if err != nil {
		return 0, err
	}
	if err := s.Claim("worktrees", "quiet_days"); err != nil {
		return 0, err
	}
	v, err := layered.Get(s, QuietDaysKey, DefaultQuietDays, func(n int) error {
		if n < 1 || n > maxQuietDays {
			return fmt.Errorf("want a whole number of days from 1 to %d", maxQuietDays)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return v.V, nil
}

// Dossier is what prune shows of a quiet candidate, dirty state first, so
// the person can tell what naming it would and would not remove.
type Dossier struct {
	Dirty DirtyState `json:"dirty"`
	// Commits counts the branch's commits not on the default branch, and
	// Subjects are the first of them, newest first.
	Commits  int      `json:"commits"`
	Subjects []string `json:"subjects"`
	// Diff is `git diff --shortstat` from the merge base to the tip.
	Diff string `json:"diff"`
	// Records are the record ids the subjects and changed paths cite.
	Records []string `json:"records"`
	// Ignored is what git ignores in the worktree outside the local tier: a
	// removal deletes it, and only the tier is archived.
	Ignored IgnoredState `json:"ignored"`
	// LastActivity is when the worktree was last active, in UTC.
	LastActivity   string `json:"last_activity"`
	Recommendation string `json:"recommendation"`
}

// DirtyState is a candidate's uncommitted changes: counts, and the first
// paths.
type DirtyState struct {
	Modified  int      `json:"modified"`
	Untracked int      `json:"untracked"`
	Paths     []string `json:"paths"`
}

// IgnoredState is a candidate's ignored paths outside the local tier: the
// count, and the first of them (a wholly ignored directory is one path).
// Unread says git refused the listing, so the count says nothing, and Why,
// where a prune row carries it, is why.
type IgnoredState struct {
	Count  int      `json:"count"`
	Paths  []string `json:"paths"`
	Unread bool     `json:"unread"`
	Why    string   `json:"why,omitempty"`
}

// quietness is the quiet rule's answer for one worktree.
type quietness struct {
	quiet bool
	// open is a pull request open for the branch, and unread that the
	// forge's open pull requests could not be read.
	open, unread bool
	// last is the last activity; known says it could be read.
	last  time.Time
	known bool
	// detached is a worktree with no branch checked out, never quiet.
	detached bool
}

// quietFor applies the quiet rule to an unmerged worktree. A last activity
// that cannot be read is not quiet, because a quiet candidate is one a
// person may name for removal. Nor is a detached HEAD: its commits may be
// on no branch, and removing the worktree drops the HEAD reflog that is
// their last reference, so "its branch stays" would not hold.
func quietFor(e entry, opts PruneOptions) quietness {
	if opts.QuietDays <= 0 {
		return quietness{}
	}
	if e.wt.Branch == "" {
		return quietness{detached: true}
	}
	q := quietness{open: e.openPR, unread: e.openUnread}
	q.last, q.known = lastActivity(e)
	cutoff := opts.Now().AddDate(0, 0, -opts.QuietDays)
	q.quiet = q.known && !q.open && !q.unread && q.last.Before(cutoff)
	return q
}

// lastActivity is the later of the tip's committer date and the newest
// modification time of the files git status reports changed or untracked.
// The files are read with Lstat, never followed.
func lastActivity(e entry) (time.Time, bool) {
	out, err := gitutil.Run(e.path, "log", "-1", "--format=%ct", "HEAD", "--")
	if err != nil {
		return time.Time{}, false
	}
	secs, err := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	last := time.Unix(secs, 0)
	// git writes the worktree's link file when it adds the worktree, so a
	// checkout added from an old tip is as recent as its creation.
	if fi, err := os.Lstat(filepath.Join(e.path, ".git")); err == nil && fi.ModTime().After(last) {
		last = fi.ModTime()
	}
	for _, st := range e.status {
		fi, err := os.Lstat(filepath.Join(e.path, filepath.FromSlash(strings.TrimSuffix(st.Path, "/"))))
		if err != nil {
			// A deleted file has no time of its own; the tree is dirty, so
			// a named candidate holding it is kept regardless.
			continue
		}
		if m := fi.ModTime(); m.After(last) {
			last = m
		}
	}
	return last, true
}

// notQuiet is why a worktree named with --yes that is not a quiet candidate
// this run is kept.
func notQuiet(e entry, q quietness, days int) string {
	const named = "named with --yes, but "
	switch {
	case e.merged.merged:
		return named + "merged: a merged worktree needs no name, and prune alone reclaims it once it is clean"
	case days <= 0:
		return named + "this run judges no worktree quiet"
	case q.detached:
		return named + "not quiet: its HEAD is detached, so its commits may be on no branch"
	case q.open:
		return named + "not quiet: a pull request for its branch is open"
	case q.unread:
		return named + "not quiet: whether a pull request for its branch is open could not be read"
	case !q.known:
		return named + "not quiet: its last activity could not be read"
	}
	return fmt.Sprintf("%snot quiet: active within the last %d days", named, days)
}

// dossierFor is e's dossier. Every string is another checkout's bytes and
// is masked; a read that fails leaves its part empty rather than failing
// the row, since the dossier informs and the refusals protect.
func dossierFor(repoRoot string, e entry, q quietness) *Dossier {
	d := &Dossier{Subjects: []string{}, Records: []string{}, LastActivity: q.last.UTC().Format(time.RFC3339)}
	d.Dirty.Paths = []string{}
	d.Ignored.Paths = []string{}
	cited := map[string]bool{}
	for _, st := range e.status {
		if st.XY == "??" {
			d.Dirty.Untracked++
		} else {
			d.Dirty.Modified++
		}
		if len(d.Dirty.Paths) < dossierPaths {
			d.Dirty.Paths = append(d.Dirty.Paths, termsafe.Sanitize(st.Path))
		}
		cite(cited, st.Path)
	}
	historyRead := false
	if def := gitutil.DefaultRef(repoRoot); def != "" {
		historyRead = branchHistory(e.path, def, d, cited)
	}
	ignoredOutsideTier(e.path, d)
	for id := range cited {
		d.Records = append(d.Records, id)
	}
	slices.Sort(d.Records)
	if len(d.Records) > dossierRecords {
		d.Records = d.Records[:dossierRecords]
	}
	d.Recommendation = recommend(e, d, historyRead)
	return d
}

// ignoredOutsideTier fills d.Ignored with what a removal of the worktree at
// dir deletes unarchived, read by the one reader the removals use
// (readIgnored, through IgnoredForRemoval's own read), less the local tier,
// which the archive keeps. A candidate's dossier is often of a dirty tree, so
// the changes the status also names are its dirty line's, not a failure of
// this one. A listing git refuses is marked unread rather than read as nothing
// ignored (iss-2611161729040358).
func ignoredOutsideTier(dir string, d *Dossier) {
	s, _, err := readIgnored(dir)
	if err != nil {
		d.Ignored.Unread = true
		return
	}
	d.Ignored = s
}

// ignoredStatus is git's status of the worktree at dir, ignored files
// included; a test stands in for a git that refuses it.
var ignoredStatus = func(dir string) ([]gitutil.StatusEntry, error) {
	return gitutil.Status(dir, removalStatusCap, gitutil.StatusOptions{Ignored: true})
}

// removalStatusCap bounds the read of a worktree's status for its ignored
// files: past it the read is refused, and the listing fails.
const removalStatusCap = 4 << 20

// IgnoredForRemoval is what a removal of the worktree at dir deletes
// unarchived: its ignored paths outside the local tier, counted as the
// store's own removal will delete them (iss-2611161722120909). It is the one
// reader every form of a removal shows or judges by: the sweep abcd runs on
// its own, the sweep and prune a person runs, and a quiet candidate's
// dossier (readIgnored). They are read by git's status of ignored files
// (gitutil.Status), in the environment prune's `git worktree remove` runs in,
// so a path the global ignore file git reads by default matches is counted,
// which a listing with core.excludesFile turned off would miss. A path a
// global config's core.excludesFile alone ignores is no ignored file to that
// environment: it reads as untracked, so the worktree is dirty and the
// removal refuses it. The error is a status git refused or that passed its
// cap; a status naming anything but ignored paths is an error too, since the
// worktree it read is not the clean one its caller judged. Unread says a
// wholly ignored .abcd/ could not be read past.
func IgnoredForRemoval(dir string) (IgnoredState, error) {
	s, changed, err := readIgnored(dir)
	if err != nil {
		return s, err
	}
	if changed != "" {
		return s, fmt.Errorf("its status names a change (%s), so it is no longer the clean worktree judged", changed)
	}
	return s, nil
}

// readIgnored is the ignored paths outside the local tier of the worktree at
// dir, and the first change the same status names besides them ("" when
// none), masked. The error is a status git refused or that passed its cap.
func readIgnored(dir string) (IgnoredState, string, error) {
	s := IgnoredState{Paths: []string{}}
	st, err := ignoredStatus(dir)
	if err != nil {
		return s, "", fmt.Errorf("its status could not be read: %w", err)
	}
	var paths []string
	changed := ""
	for _, e := range st {
		if e.XY != "!!" {
			if changed == "" {
				changed = e.XY + " " + termsafe.Sanitize(e.Path)
			}
			continue
		}
		paths = append(paths, e.Path)
	}
	outsideTier(dir, paths, &s)
	return s, changed, nil
}

// outsideTier counts each of paths, what git ignores in the worktree at dir,
// in s, less the local tier. A wholly ignored .abcd/ is counted by its
// entries, and one that cannot be read marks s unread.
func outsideTier(dir string, paths []string, s *IgnoredState) {
	for _, p := range paths {
		if p == ".abcd/" {
			entries, err := os.ReadDir(filepath.Join(dir, ".abcd"))
			if err != nil {
				s.Unread = true
				continue
			}
			for _, en := range entries {
				rel := ".abcd/" + en.Name()
				if en.IsDir() {
					rel += "/"
				}
				addIgnored(s, rel)
			}
			continue
		}
		addIgnored(s, p)
	}
}

// addIgnored counts p in s unless it is the local tier or under it.
func addIgnored(s *IgnoredState, p string) {
	if p == tierRel+"/" || strings.HasPrefix(p, tierRel+"/") {
		return
	}
	s.Count++
	if len(s.Paths) < dossierPaths {
		s.Paths = append(s.Paths, termsafe.Sanitize(p))
	}
}

// branchHistory fills d with the branch's commits not on def, the diff
// summary from the merge base, and the records they cite, and says whether
// the commits could be read at all.
func branchHistory(dir, def string, d *Dossier, cited map[string]bool) bool {
	subjects, err := gitutil.RunCappedAsStored(dir, subjectsCap, "log", "--format=%s", def+"..HEAD", "--")
	if err != nil {
		return false
	}
	if subjects != "" {
		lines := strings.Split(subjects, "\n")
		d.Commits = len(lines)
		for i, s := range lines {
			cite(cited, s)
			if i < dossierSubjects {
				d.Subjects = append(d.Subjects, termsafe.Sanitize(s))
			}
		}
	}
	base, err := gitutil.Run(dir, "merge-base", def, "HEAD")
	if err != nil || !gitutil.IsFullSHA(base) {
		return true
	}
	if stat, err := asStored(dir, "", shortstatCap, "diff", "--shortstat", "--no-ext-diff", "--no-textconv", base, "HEAD", "--"); err == nil {
		d.Diff = termsafe.Sanitize(strings.TrimSpace(stat))
	}
	if names, err := asStored(dir, "", namesCap, "diff", "--name-only", "--no-ext-diff", base, "HEAD", "--"); err == nil {
		for _, p := range strings.Split(names, "\n") {
			cite(cited, p)
		}
	}
	return true
}

// cite adds each record id text carries to cited, in its lower-case
// spelling: recordid.HandleInText's reading of a handle, so a path's slug
// after the number does not hide it.
func cite(cited map[string]bool, text string) {
	for text != "" {
		h, ok := recordid.HandleInText(text)
		if !ok {
			return
		}
		cited[strings.ToLower(h)] = true
		i := strings.Index(text, h)
		if i < 0 {
			return
		}
		text = text[i+len(h):]
	}
}

// recommend is the dossier's next step: uncommitted work first, since a
// named candidate holding it is kept; then a branch whose history could not
// be read, which may hold work; then a branch with work of its own, which a
// removal leaves standing as a branch; then a worktree with nothing to lose.
// Ignored files outside the tier are named last, since a removal deletes
// them unarchived whichever step applies.
func recommend(e entry, d *Dossier, historyRead bool) string {
	yes := "`abcd ahoy worktree prune --yes " + termsafe.Sanitize(e.name) + "`"
	var next string
	switch {
	case !e.clean:
		next = "commit or discard the changes, then name it with " + yes
	case !historyRead:
		next = "its branch's history could not be read, so check its branch for work first; then name it with " + yes + " (its branch stays)"
	case d.Commits > 0:
		next = "open a pull request if the work is wanted; otherwise reclaim with " + yes + " (its branch stays)"
	default:
		next = "reclaim with " + yes
	}
	switch {
	case d.Ignored.Unread:
		next += "; its ignored files could not be listed, and any go with it unarchived, so copy any you need first"
	case d.Ignored.Count > 0:
		next += fmt.Sprintf("; %d ignored path(s) go with it, unarchived, so copy any you need first", d.Ignored.Count)
	}
	return next
}
