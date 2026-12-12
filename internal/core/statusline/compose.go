package statusline

// Compose is the one composition of the row, in core, for both front doors:
// the status verb the harness invokes and the bare `/abcd` board. It gathers
// the three inputs spc-70 names — the parsed harness payload, the repository,
// and the record — into an Input and hands it to renderRow, so the verb and the
// board cannot disagree about a single element.
//
// It reads, and that is the whole of what separates it from renderRow: the mode
// store and its file's time, the clock, git's answer for the branch, one
// directory listing for each of the two counts, and, through the front door's
// readers, the facilitator.mode reading and the away store's prompt record. It
// writes nothing, and it never touches the network. It also never asks
// whether the repository is MANAGED: that decision belongs to the
// caller, because the package that can answer it (ahoy) is a consumer of this
// one, and a composition that imported its own consumer would be a cycle.
//
// THE COUNTS ARE FOLDER COUNTS, NOT PARSES. The harness runs the status verb
// on every refresh, and a composition that loaded and parsed every open issue
// and every intent and spec — the board's readers — was measured at 0.96 s
// over 20,001 open records: a status line that costs that is a status line
// people switch off (the argument ahoy's Managed makes for its own read).
// Folder membership is the record's own status signal — an issue is open
// because it is in open/, an intent is unshipped because it is in drafts/ or
// planned/ — so a count of the files named for the family in each folder is
// the same number the board's readers give, except for a record those readers
// would skip as unreadable, which the folder still holds. One guarded readdir
// per folder, no parse, no subprocess (2026-09-15).

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Result is what Compose returns: the state the badge reports, the row, and
// the notes the composition had to make on the way.
//
// Notes are the out-of-band channel the rest of core uses (rules.Resolve,
// history.Resolve, LoadFrom here): a count the readers could not take is
// dropped from the row and NAMED, because a row that silently lost an element
// is exactly the plausible-wrong-answer the drop rule is meant to make
// visible. Core never prints; the front door puts them on stderr.
type Result struct {
	State State    `json:"state"`
	Row   Row      `json:"row"`
	Notes []string `json:"-"`
}

// RecordRelDir is the durable record's root, repo-relative. Its presence is
// what says a repository has a record to count: without it the two count
// elements are switched off rather than rendered as zeros nobody means.
const RecordRelDir = ".abcd/development"

// Compose renders the row for an already-resolved checkout root.
//
// The caller resolves the root (CheckoutRoot, or gitutil.CheckoutRoot) and
// decides whether the repository is managed before calling; Compose takes the
// root as given. The state is read from the mode store, and a store that
// cannot be read — a fourth word, a symlink, a device — is an ERROR rather
// than a quiet badge, for the reason mode.ReadAt gives: somebody wrote
// something there, and reporting "nobody is waiting" over it would hide the
// parked stop the badge exists to show.
//
// The table is the bundled table with the machine's and the repository's
// config.json over it (loadTableHome), read as two files with no git question.
// The chip is chosen from the mode store's block, dated by the store file's
// modification time, and the sources behind its seams (readChipSources), and
// the view follows it (viewFor). The merging reader is asked whatever shows,
// since `waiting` turns on the mode it reads; the prompt reader
// (PromptsRecorded) and the two counts are asked only for an element that
// shows.
//
// The branch comes from git: the symbolic ref's short name, or the short sha
// on a detached HEAD, or nothing (the element drops) when git will not answer.
// The counts are the record's folder counts (see the package comment), and are
// switched off in a repository that has no record. The settings are copied
// before any switch is thrown, so the caller's own Settings are never mutated.
//
// Every git question is bounded by ctx. A git that
// has not answered when ctx ends is killed and its element drops, exactly as
// it drops when git will not answer at all, so a slow branch costs the row its
// branch and nothing else: the badge, the repository and the counts still
// render (iss-2610050556383525). A stored mode is the exception: it is read
// only once git says it tracks none of it, and one git cannot be asked about
// in time is an error, so the row blanks rather than badge a parked stop as
// managed.
//
// read is the merging element's reader: the board reads facilitator.mode
// live, as its own line does, where the status verb reads the kept reading
// (ComposeContext, through MergingMode); nil reads nothing.
func Compose(ctx context.Context, root string, p Payload, set Settings, read func(context.Context, string) (Merging, string)) (Result, error) {
	state, since, err := mode.ReadSinceAtContext(ctx, root)
	if err != nil {
		return Result{}, err
	}
	table, notes := loadTableHome(ctx, root)
	in := Input{
		State:      state,
		StateSince: since,
		Now:        composeNow(),
		Repo:       Repo{Name: filepath.Base(root), Branch: branch(ctx, root)},
		Payload:    p,
		Table:      table,
	}
	// The chip reads the mode whether or not any element that names it shows
	// (criterion 22): `waiting` turns on it.
	if read != nil {
		m, note := read(ctx, root)
		in.Merging = m
		if note != "" {
			notes = append(notes, note)
		}
	}
	notes = append(notes, readChipSources(ctx, root, &in)...)
	in.View = viewFor(chooseChip(in), in.Merging.State)
	shown := func(k ElementKey) bool { return isShown(table, set, k, in.View) }

	set = clone(set)
	if shown(KeyPrompts) && PromptsRecorded != nil {
		c, note := PromptsRecorded(ctx, root)
		in.Prompts = c
		if note != "" {
			notes = append(notes, note)
		}
	}
	// The counts are read only for an element that shows: a hidden count
	// costs the row nothing (the bundled table hides both, decision 40).
	countIssues, countIntents := shown(KeyIssues), shown(KeyIntents)
	if (countIssues || countIntents) && fsutil.IsRealDir(filepath.Join(root, filepath.FromSlash(RecordRelDir))) {
		if countIssues {
			if n, err := openIssues(root); err != nil {
				set.Elements[KeyIssues] = false
				notes = append(notes, dropped(KeyIssues, "issue ledger", root, err))
			} else {
				in.Counts.Issues = n
			}
		}
		if countIntents {
			if n, err := unshippedIntents(root); err != nil {
				set.Elements[KeyIntents] = false
				notes = append(notes, dropped(KeyIntents, "intent store", root, err))
			} else {
				in.Counts.Intents = n
			}
		}
	} else {
		set.Elements[KeyIssues] = false
		set.Elements[KeyIntents] = false
	}

	return Result{State: state, Row: renderRow(in, set), Notes: notes}, nil
}

// composeNow is the clock a block's age is counted to; a test replaces it.
var composeNow = time.Now

// readChipSources asks each source of the chip's rungs beyond the mode store
// (the block seam, the review rung, the builds rung) and puts what it answers
// in in. A source that has not shipped is nil and asked nothing; one that
// fails takes no part in the choice, and its failure is a note.
func readChipSources(ctx context.Context, root string, in *Input) []string {
	var notes []string
	unread := func(what string, err error) {
		notes = append(notes, "statusline: the chip left out "+what+", which could not be read ("+
			termsafe.CleanProseLine(fsutil.RedactHome(err.Error()), 200)+")")
	}
	for _, src := range BlockSources {
		if src == nil {
			continue
		}
		bs, err := src(ctx, root)
		if err != nil {
			unread("a block source", err)
			continue
		}
		in.Blocks = append(in.Blocks, bs...)
	}
	if ReviewSource != nil {
		if rs, err := ReviewSource(ctx, root); err != nil {
			unread("the reviews owed", err)
		} else {
			in.Reviews = rs
		}
	}
	if BuildsSource != nil {
		if b, err := BuildsSource(ctx, root); err != nil {
			unread("the builds running", err)
		} else {
			in.Building = b
		}
	}
	return notes
}

// ComposeContext is Compose with the status verb's reader, the kept reading
// MergingMode names.
func ComposeContext(ctx context.Context, root string, p Payload, set Settings) (Result, error) {
	return Compose(ctx, root, p, set, MergingMode)
}

// Merging is what a composition knows of the repository's facilitator.mode.
type Merging struct {
	State MergingState `json:"state"`
	// Whose is whose setting decides the mode; "" with no mode, but for
	// WhoseComputerUnread, which says why there is none.
	Whose MergingWhose `json:"whose,omitempty"`
	// Read is when the reading was made, as the row says it, where the
	// default branch is known to have moved since, or cannot be told not to
	// have; "" for a reading that still stands.
	Read string `json:"read,omitempty"`
}

// MergingState is the mode, or why there is none.
type MergingState string

const (
	// MergingUnasked: the composition had no reader, or the element is
	// switched off, so nothing was read and nothing is said.
	MergingUnasked MergingState = ""
	// MergingUnknown: a reader was asked and does not know the mode. It is
	// never drawn as either mode.
	MergingUnknown MergingState = "unknown"
	MergingHuman   MergingState = "human"
	MergingAuto    MergingState = "auto"
)

// MergingWhose is whose setting decides the mode, as the resolver's layer
// says: the default branch's committed file (the project's), the computer's
// file (the person's global setting), neither, the computer's file that could
// not be read because abcd refused the home, where the resolver's own answer
// stands, or a HOME that is not the person's own.
type MergingWhose string

const (
	WhoseProject        MergingWhose = "project"
	WhoseComputer       MergingWhose = "computer"
	WhoseUnset          MergingWhose = "unset"
	WhoseComputerUnread MergingWhose = "computer-unread"
	// WhoseNotYourHome is a HOME that is not this account's own, where no
	// setting of the person's is read on purpose and the project leaves the
	// mode to each.
	WhoseNotYourHome MergingWhose = "not-your-home"
)

// MergingMode reads facilitator.mode for the repository at root as the status
// line's row shows it, and a note, masked, for the front door's stderr when a
// file that declares it was refused. The row calls it inside its git share, so
// it must ask git nothing.
//
// It is set by the front door (internal/surface/cli, to landing.KeptMerging)
// rather than called here, because this package cannot import landing: landing
// reaches ahoy (through embargo, capture and site), and ahoy reads this
// package, so the import would close a cycle — the same reason MANAGED is the
// caller's decision. While it is nil the merging element drops silently, with
// no note: a composition with no reader has nothing it failed to read.
var MergingMode func(ctx context.Context, root string) (Merging, string)

// branch is the checkout's branch name, the short sha when HEAD is detached,
// or "" when git will not answer — in which case the element drops, the same
// answer an absent payload field gets. Both questions are bounded by ctx
// (gitQuery); a git still running when it ends is killed.
func branch(ctx context.Context, root string) string {
	if name, err := gitQuery(ctx, root, "symbolic-ref", "--quiet", "--short", "HEAD"); err == nil && name != "" {
		return name
	}
	if sha, err := gitQuery(ctx, root, "rev-parse", "--short", "HEAD"); err == nil {
		return sha
	}
	return ""
}

// openIssues counts the ledger's open folder: the regular files named
// iss-*.md directly in open/. The folder is the ledger's own path constant and
// the open state's own directory name, the first of the status folders —
// nothing here restates where the ledger is. Both are read from the leaves
// core/capture derives them from (recordid, issueschema), not from capture
// itself: capture reads the site package's section walk, the site package
// reaches ahoy, and ahoy reads this package, so an import of capture here
// closes a cycle.
func openIssues(root string) (int, error) {
	return countRecords(filepath.Join(root, filepath.FromSlash(recordid.IssuesRelDir), issueschema.StatusDirs[0]), "iss-")
}

// unshippedIntents counts the intents not yet shipped: the itd-*.md files in
// the drafts bucket plus the planned one, the intent store's own two names.
func unshippedIntents(root string) (int, error) {
	n := 0
	for _, bucket := range []string{intent.BucketDrafts, intent.BucketPlanned} {
		c, err := countRecords(filepath.Join(root, filepath.FromSlash(intent.IntentsRelDir), bucket), "itd-")
		if err != nil {
			return 0, err
		}
		n += c
	}
	return n, nil
}

// countRecords is one guarded readdir: the number of regular files in dir
// whose name carries the family's prefix and the record suffix. A folder that
// does not exist holds no records and counts zero, which is a fact about the
// record rather than a failure. Anything else standing where the folder
// should be is an error the caller drops the count over: the directory is
// opened O_NOFOLLOW|O_DIRECTORY, so a symlinked folder (ELOOP) is refused
// rather than followed — a checkout can commit a link to anywhere, and a
// count taken through it would be a count of somewhere else — and a file
// (ENOTDIR) is refused rather than read. One open, no lstat-then-open window.
// A symlinked ENTRY is not a regular file and is simply not counted, the same
// answer the board's readers give it.
func countRecords(dir, prefix string) (int, error) {
	f, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return 0, nil
	case errors.Is(err, syscall.ELOOP):
		return 0, fmt.Errorf("%s is a symlink; the count reads only a real directory", dir)
	case errors.Is(err, syscall.ENOTDIR):
		return 0, fmt.Errorf("%s is not a directory", dir)
	case err != nil:
		return 0, err
	}
	defer f.Close()
	entries, err := f.ReadDir(-1)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if e.Type().IsRegular() && strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".md") {
			n++
		}
	}
	return n, nil
}

// dropped phrases the note for a count that could not be taken. The error
// carries the absolute path of the folder it refused; it is stripped to the
// repo-relative form and sanitised before it can reach a terminal, so no
// diagnostic carries a local path (iss-76, iss-81).
func dropped(k ElementKey, store, root string, err error) string {
	msg := err.Error()
	if root != "" {
		msg = strings.ReplaceAll(msg, root+string(os.PathSeparator), "")
		msg = strings.ReplaceAll(msg, root, ".")
	}
	if errors.Is(err, os.ErrPermission) {
		msg = "permission denied"
	}
	return fmt.Sprintf("statusline: DROPPED the %s count — the %s could not be read (%s)",
		k, store, termsafe.CleanProseLine(msg, 200))
}
