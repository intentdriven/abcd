package checklist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TierRelPath is the local tier the checklist lives in, repo-relative and
// slash-separated (an os.Root path). As for the mode store, its presence is the
// managed-only property: the writer requires it and never creates it.
const TierRelPath = ".abcd/.work.local"

// FileRelPath is the checklist, one per working copy (dcn-2610180913444971),
// and LastGoodRelPath the copy only a checked write produces
// (spc-2610230805429429, "The write"). The drop tips are kept beside them
// (DroppedHeadsRelPath, heads.go).
const (
	FileRelPath     = TierRelPath + "/checklist.live.json"
	LastGoodRelPath = TierRelPath + "/checklist.last-good.json"
)

// storePerm is the files' mode: the tier's other stores are written 0600, and
// a session's checklist is no wider than they are.
const storePerm fs.FileMode = 0o600

// maxReadBytes caps the guarded read. It is not a size limit on the checklist,
// which the spec refuses to set ("A write is never refused for the file's
// total size"); it only keeps a device or a runaway file planted at the path
// from being read into memory, and sits far above any list a session writes.
// A var only so a test can lower it.
var maxReadBytes int64 = 64 << 20

// tempPrefix is the name fsutil.WriteFileAtomicInRoot gives its temp file, so a
// writer killed before its rename leaves a file of this name in the tier.
const tempPrefix = ".abcd-tmp-"

// tornAfter is how old a temp file must be before the next write removes it.
// The tier is shared with the other local stores, and a write running beside
// this one renames its temp file within moments, so only one older than this
// was cut off (the claim status store's tmpKeep, on the same reasoning).
const tornAfter = time.Minute

// ErrNoLocalTier is the write's refusal when the checkout has no local tier.
var ErrNoLocalTier = errors.New("checklist: no local-ephemeral tier")

// ErrTracked is the write's refusal when git tracks a checklist file: a write
// would change the committed file, and the reader refuses a tracked file, so
// every item written would be lost to the next read.
var ErrTracked = errors.New("checklist: git tracks the checklist in this checkout; untrack it with `git rm --cached` first")

// ErrLaneHeld is the write's refusal in a lane a fenced launch holds, where
// git cannot be asked whether it tracks the checklist (gitutil.ErrLaneHeld).
var ErrLaneHeld = errors.New("checklist: this working copy is in a fenced launch, so the checklist waits until the launch ends")

// ErrNotKept is the write's refusal when the checklist the reader would see
// is one it refuses for its mode, its owner or its link count: a filesystem
// that does not keep the 0600 mode or the owner, or a file changed by
// something other than the verb. A write the next read refuses loses every
// item, so none is made. The refusal itself is a *NotKeptError, which
// errors.Is matches to ErrNotKept and which names the cause and its remedy.
var ErrNotKept = errors.New("checklist: the checklist file here is one the reader refuses for its mode, owner or link count")

// The file gate's clauses (fileVerdict), held as constants so NotKeptError
// can give each cause its own remedy.
const (
	clauseShared = "is readable by others than its owner, so a checked write did not make it"
	clauseOwner  = "is owned by another account, or its owner could not be read"
	clauseLinked = "has another name as well (a hard link), so a checked write did not make it"
	clauseFolder = "is a folder"
)

// NotKeptError is ErrNotKept with the file gate's own clause, so the person
// is told which of the mode, the owner or a second name failed and the one
// step that clears it; Written says the write had already replaced the files
// when the gate fired, as it does on a filesystem that does not keep the mode
// or the owner. No remedy says to delete the list: its items are still in it.
type NotKeptError struct {
	Clause  string
	Written bool
	// File is the refused file, repo-relative.
	File string
}

// Is matches ErrNotKept, so every caller that tests for it still does.
func (e *NotKeptError) Is(target error) bool { return target == ErrNotKept }

func (e *NotKeptError) Error() string {
	name := path.Base(e.File)
	if e.File == "" {
		name = path.Base(FileRelPath)
	}
	var remedy string
	switch e.Clause {
	case clauseShared:
		remedy = "as its owner, " + modeRemedy(clauseShared) + TierRelPath + "/" + name + " and add again, on a filesystem that keeps the owner-only mode"
	case clauseOwner:
		remedy = "chmod from this account changes nothing: the account that owns it, or an administrator, gives it to this account (chown), on a filesystem that keeps owners, and then add again"
	case clauseLinked:
		remedy = "chmod changes nothing: copy it to a new file beside it and rename that over " + name + ", " +
			"or remove the other name, and add again"
	default:
		remedy = "as its owner, " + modeRemedy(clauseShared) + TierRelPath + "/" + name + " and add again, on a filesystem that keeps the owner-only mode and the owner"
	}
	head := "checklist: " + name + " " + e.Clause + ", and the reader refuses such a file, so the list cannot be kept in this working copy"
	if e.Written {
		head = "checklist: " + name + " and its last good copy were written, but " + name + " now " + e.Clause +
			", which this filesystem imposed, so the next read refuses it"
	}
	return head + "; " + remedy + ". Its items are still in it, so do not delete it to get past this"
}

// ownerOf, gitRun and gitList are the owner lookup, the git runner for one
// short answer and the listing of git's index, held as vars so a test can
// provoke another account's file and a git that fails inside a checkout. The
// owner is read from the FileInfo of the file being judged, never from a second
// lookup by path, so the file judged is the file whose owner is read. gitList
// answers every entry or an error, never part of the index.
var (
	ownerOf = fsutil.InfoOwnerUID
	gitRun  = func(ctx context.Context, root string, args ...string) (string, error) {
		return gitutil.RunLimitedContext(ctx, root, 1<<20, args...)
	}
	gitList = gitutil.TrackedFilesContext
)

// ErrScannerUnavailable is the refusal when the native secret scanner cannot be
// built or runs degraded. Both the write and the read fail closed on it: a file
// that could not be checked is never written, and never shown.
var ErrScannerUnavailable = errors.New("checklist: the secret scanner is unavailable")

// SecretError is the write's refusal for a field the native scanner matched
// (adr-2610222026265719): the field's path and the pattern kind, never the
// match.
type SecretError struct {
	Field string
	Kind  string
}

func (e *SecretError) Error() string {
	return fmt.Sprintf("checklist: %s matches the secret pattern %s; nothing was written, and the match is not repeated here", e.Field, e.Kind)
}

// JoinError is the refusal where joining what was read would give something no
// later read accepts. Nothing is saved: each file stays and its entries are
// still shown.
type JoinError struct{ Cause error }

// joinClears is what a person does about a JoinError.
const joinClears = "move one of checklist.json or checklist.live.json aside, or mend in it what is named"

func (e *JoinError) Error() string {
	return fmt.Sprintf("checklist: the lists the files hold cannot be saved as one: %s. Every file is as it was. "+
		"To clear it, %s, then run the command again; what only a file moved aside holds is then no longer in the list",
		strings.TrimPrefix(e.Cause.Error(), "checklist: "), joinClears)
}

func (e *JoinError) Unwrap() error { return e.Cause }

// clause is why the joined list is refused, in abcd's own words and field
// names, so a session's context can carry it.
func (e *JoinError) clause() string {
	var se *SecretError
	var fe *FieldError
	switch {
	case errors.As(e.Cause, &se) && bundledKinds()[se.Kind]:
		return secretClause + se.Field + " (" + se.Kind + ")"
	case errors.As(e.Cause, &se):
		return secretClause + se.Field + " (a pattern abcd does not ship)"
	case errors.As(e.Cause, &fe):
		return fe.Field + " " + fe.Problem
	}
	return "it could not be encoded"
}

// joinRefusal is err, a write's refusal of its own list, or a *JoinError where
// the files of seen, joined, are already refused.
func joinRefusal(sc *scanner.Scanner, seen *lists, err error) error {
	if seen == nil {
		return err
	}
	all := merge(*seen).list
	if all.Schema == "" {
		return err
	}
	if _, joined := listBytes(sc, all); joined != nil && !errors.Is(joined, ErrScannerUnavailable) {
		return &JoinError{Cause: joined}
	}
	return err
}

// ErrChanged is a write's refusal when a list file is not what the change was
// built on: it was altered since the read, or the read could not use it and it
// now holds an entry the change lacks, or a transient cause hid it from the
// read. The next run reads it as it is.
var ErrChanged = errors.New("checklist: a list file is not as the change read it")

// ErrFolder is a write's refusal while a folder stands where the list or its
// last good copy goes.
var ErrFolder = errors.New("checklist: a folder is in the way")

// write validates c, scans every string field with the native secret scanner,
// and writes it atomically under an already-resolved checkout root: first the
// drop tips to DroppedHeadsRelPath (heads.go), then the list, which holds none,
// to FileRelPath, and the same bytes to LastGoodRelPath (spc-2610230805429429
// step 1, "The write").
//
// These refusals come before any byte is written: a schema violation (a
// *FieldError), an absent tier (ErrNoLocalTier), a folder in the way
// (ErrFolder), a tracked file (ErrTracked), a scanner that cannot vouch for the
// text (ErrScannerUnavailable), a secret (a *SecretError), a list that is not as
// the change read it (ErrChanged), and a tips' file that is there and fails the
// reader's checks (a *DroppedHeadsError). Between them and the list, settle
// keeps what the write would replace and, the first time, moves the list.
//
// write takes no lock: a read-change-write goes through UpdateKept, which holds
// the checklist's lock across the read, the change and this write. A caller that
// reads, changes and calls write itself loses a concurrent writer's item.
//
// Last-good is written from this call's own validated and scanned bytes, never
// copied from the file already on disk: that file may have been changed by
// anything other than this verb, and promoting it would let an unchecked edit
// become the copy the reader falls back to.
func write(repoRoot string, c Checklist) error {
	_, err := writeKeeping(repoRoot, c, nil, nil, nil)
	return err
}

// writeKeeping is write, making way first (settle), after every refusal: it
// records in beside what it kept, and answers the name a file the reader could
// not use was set aside as, or "". seen is the read c was built on, which the
// files are held against (confirm), or nil for a write built on no read.
// carried is the commits the items of that read held, which the drop tips' file
// takes over (heads.go).
func writeKeeping(repoRoot string, c Checklist, beside *Beside, seen *lists, carried map[string]map[string]string) (string, error) {
	if err := c.Validate(); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "", fmt.Errorf("checklist: opening the checkout to write: %w", err)
	}
	defer root.Close()
	// The reader's own tier judgement: a symlink standing in for either level,
	// even one inside the checkout, or a submodule's top, is not the tier.
	if tierState(root) != tierPlain {
		return "", fmt.Errorf("%w: %s/ is not a plain directory in this checkout, and it is never created on the way to a write",
			ErrNoLocalTier, TierRelPath)
	}
	// No file can be written over a folder, and the list and its copy are
	// written one after the other, so both are looked at before either.
	for _, rel := range []string{FileRelPath, LastGoodRelPath} {
		if isDir(root, rel) {
			return "", fmt.Errorf("%w: %s is a folder; move that folder away (nothing in it is touched), then run the command again",
				ErrFolder, rel)
		}
	}
	if tracked, err := trackedFiles(context.Background(), repoRoot); err != nil {
		return "", trackedRefusal(err)
	} else if len(tracked) > 0 {
		return "", trackedError(repoRoot, tracked)
	}
	sc, err := newScanner(repoRoot)
	if err != nil {
		return "", err
	}
	if field, kind, err := scan(sc, c); err != nil {
		return "", err
	} else if field != "" {
		return "", joinRefusal(sc, seen, &SecretError{Field: field, Kind: kind})
	}
	judged, err := confirm(root, sc, seen, c)
	if err != nil {
		return "", err
	}
	// A write built on a read carries what the files that read held.
	var held merged
	if seen != nil {
		held = merge(judged)
	}
	parted, tips, err := planDroppedHeads(root, sc, held, &c, carried)
	if err != nil {
		return "", err
	}
	data, err := listBytes(sc, parted)
	if err != nil {
		return "", joinRefusal(sc, seen, err)
	}
	removeTorn(root, time.Now())
	if beside == nil {
		beside = &Beside{}
	}
	kept, move, late, untip, changed, err := settle(context.Background(), root, judged, beside, tips)
	// A refusal from here on names the file set aside, so it is not lost
	// from sight, and is marked written when anything changed (Wrote), so a
	// front door does not say nothing was written.
	fail := func(err error, wrote bool) error {
		// A file put back since it was set aside is not named as set aside.
		now := beside.onlyThere(root)
		aside := kept != "" && !gone(root, kept)
		// Something did change, so no refusal goes on to claim an untouched
		// disk. This comes before err is wrapped, which fixes its words.
		var moved *changedError
		if errors.As(err, &moved) {
			switch {
			case aside:
				moved.left = append(moved.left, "What was set aside stays so")
			case changed && len(moved.left) == 0:
				moved.left = append(moved.left, "What was kept beside stays so")
			}
		}
		if aside {
			also := ""
			for _, name := range now.Aside {
				also += ", and another file as " + name
			}
			err = fmt.Errorf("%w (the unreadable %s was set aside as %s%s)", err, path.Base(now.Replaced), kept, also)
		}
		err = secretsSaid(root, err, now)
		// A copy kept or a version replaced is named in the failure too, whether
		// or not the list reached the disk.
		copied := len(now.Files) > 0 || len(now.TipCopies) > 0
		// An undo that stopped half way has told it already.
		if d := strings.TrimSuffix(now.Differed(), "."); (wrote || copied) && d != "" && !strings.Contains(err.Error(), d) {
			err = fmt.Errorf("%w. %s", err, d)
		}
		if wrote || changed {
			return &writtenError{err: err}
		}
		return err
	}
	if err != nil {
		return "", fail(err, false)
	}
	// Where the list has moved, each name is looked at once more as it is
	// written over, against the files as they were last judged.
	// A move looks as it does so too, and holds what it replaces.
	save := func(at, rel string, s source) (was []byte, err error) {
		if move != nil {
			return nil, move.write(at, rel, data, asJudged(s))
		}
		return put(root, at, rel, data, asJudged(s).while(beside.relies(root)))
	}
	wasList, err := save("write-list", FileRelPath, judged.live)
	if err != nil {
		// A move made for this change is reversed with it, the tips included.
		if move != nil {
			return "", secretsSaid(root, move.refused(err), *beside)
		}
		tipsStay, err := unsaveTips(untip, err)
		return "", fail(err, tipsStay)
	}
	if late != nil {
		late.now[FileRelPath], late.now[DroppedHeadsRelPath] = data, tips.data
	}
	_, err = save("write-list-mirror", LastGoodRelPath, judged.mirror)
	// Another program saved over the copy: the list goes back too, and nothing
	// of this write stays.
	if errors.Is(err, ErrChanged) {
		if move != nil {
			return "", secretsSaid(root, move.refused(err), *beside)
		}
		listStays := false
		from := madeFrom(root, FileRelPath, []source{judged.live, judged.old, judged.mirror}, wasList)
		if berr := takeBack(root, FileRelPath, data, wasList, from); errors.Is(berr, errStays) {
			err, listStays = alsoStays(err, berr), true
		} else if berr != nil {
			return "", fail(fmt.Errorf("%w; %s holds this change although its copy does not, and could not be put back: %w",
				err, FileRelPath, berr), true)
		}
		tipsStay, err := unsaveTips(untip, err)
		return "", fail(err, listStays || tipsStay)
	}
	move.done()
	if late != nil && err == nil {
		late.now[LastGoodRelPath] = data
	}
	late.done()
	if err != nil {
		return "", fail(fmt.Errorf("checklist: %s was written, but %s was not updated: %w", FileRelPath, LastGoodRelPath, err), true)
	}
	// A filesystem that does not keep the mode or the owner (a mount with
	// fixed modes, a volume ignoring ownership) shows it only now; the reader
	// would refuse what was written, so the caller is told rather than every
	// later change silently starting a new list.
	if why := fileGate(root, FileRelPath); why != "" {
		return "", fail(&NotKeptError{Clause: why, File: FileRelPath, Written: true}, true)
	}
	return kept, nil
}

// WriteForTest writes c as write does, for a test outside this package that
// needs a checklist on disk; production writes go through UpdateKept.
func WriteForTest(repoRoot string, c Checklist) error { return write(repoRoot, c) }

// MarkWrittenForTest marks err as raised after a write changed a file, as
// writeKeeping does, for a front door's test that cannot provoke such a
// filesystem; Wrote answers true for it.
func MarkWrittenForTest(err error) error { return &writtenError{err: err} }

// Source says which file a Read used.
type Source string

const (
	// FromFile is the checklist itself.
	FromFile Source = "checklist"
	// FromLastGood is the last copy a checked write produced, used because the
	// checklist itself failed.
	FromLastGood Source = "last-good"
	// FromNothing means neither file passed; the result carries no checklist.
	FromNothing Source = "nothing"
)

// Result is a Read's answer: the checklist (zero for FromNothing), the file it
// came from, and the reason as one sentence a render can print as it stands.
// The reason names files, fields and bundled pattern kinds, never a value.
//
// WHY the reason is fixed text: the session-start hook injects it into every
// session's context, where nothing taken from the repository may go
// (iss-2608241115201044, cli.go's session-start notices). So no clause carries
// an error's text, which can quote the tracked .abcd/config/pii.json or name
// the checkout's absolute path, nor a pattern kind that file declared; each
// names a file abcd defines and a cause in abcd's own words.
type Result struct {
	Checklist Checklist
	// TipsPassedOver says the drop tips' file is there and failed the checks,
	// so no tip holds. Reason says why; a terminal and a session start say it
	// happened in TipsPassedOverLine.
	TipsPassedOver bool
	// tipsWhy is why a read left the tips' file out, kept for the refusal of a
	// change made from this Result.
	tipsWhy string
	// otherWork is the ids whose entries in the tips' file are not applied
	// (merged.other).
	otherWork map[string]bool
	Source    Source
	Reason    string
	// Warn says a file was passed over or two were read as one, so Reason is
	// worth showing though a list was read.
	Warn bool
	// PassedOver says the checklist answered may lack entries a file holds,
	// because one was left out of it: a caller that looks for an id and misses
	// must not answer that no item has it.
	PassedOver bool
	// Untold is the entries an earlier write took one version of and could
	// not yet say so, which Reason ends by naming (Told).
	Untold Beside
	// plainReason and plainWarn are Reason and Warn without that sentence.
	plainReason string
	plainWarn   bool
	// Unread says, of a FromNothing, that a list may exist and could not be
	// read: false only where none has been written.
	Unread bool
	// read is each file as this answer judged it, which a write built on the
	// answer is held against; nil where no file was looked at.
	read *lists
}

// TipsPassedOverLine is the sentence for the terminal and the session-start
// notice when the tips' file fails its checks. It is constant text, with nothing
// from the repository in it.
const TipsPassedOverLine = "The drop tips in checklist.dropped-heads.json were passed over; `abcd checklist --json` says why."

// secretClause starts load's answer for a file that carries a secret.
const secretClause = "carries a secret in "

// Read reads the checklist under an already-resolved checkout root. The reader
// is the enforcement (the spec's "Settled here"): a file written past the verb,
// by a shell or an editor, reaches it unchecked, so it validates and scans
// each file it reads, and answers every entry that FileRelPath, OldFileRelPath
// where it is still a file, and LastGoodRelPath hold (union.go); with none
// that passes, FromNothing. A list that read is then joined with the drop tips
// (heads.go), from DroppedHeadsRelPath judged the same way. It writes none of
// these files, so a read never promotes a file to last-good; to ask the volume
// whether two spellings are one name it may make a file in the tier and remove
// it (tracked.go). A temp file a killed writer left is never read: only the
// named paths are.
func Read(repoRoot string) Result { return ReadContext(context.Background(), repoRoot) }

// ReadContext is Read with its git calls bound to ctx, the tracked check and
// the scanner's identity probe: when ctx ends, git is killed and the read
// answers as for a git that could not say, or a scanner that could not run,
// FromNothing. A hook reads under its own deadline through it.
func ReadContext(ctx context.Context, repoRoot string) (answered Result) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return Result{Source: FromNothing, Unread: true, Reason: "No checklist to show: the checkout could not be opened."}
	}
	defer root.Close()
	switch tierState(root) {
	case tierAbsent:
		return Result{Source: FromNothing, Reason: "No checklist has been written in this working copy yet."}
	case tierNotDir:
		return Result{Source: FromNothing, Unread: true, Reason: "No checklist to show: .abcd/.work.local is not a plain directory in this checkout."}
	}
	tracked, trackedErr := trackedFiles(ctx, repoRoot)
	if trackedErr != nil {
		why := "git could not say whether the checklist files are tracked."
		switch {
		case errors.Is(trackedErr, errCutShort):
			why = "the time given ran out before it was read."
		case errors.Is(trackedErr, gitutil.ErrLaneHeld):
			why = "this working copy is in a fenced launch, so abcd asks git nothing in it until the launch ends."
		case errors.Is(trackedErr, gitutil.ErrGitFileUnread):
			why = "this working copy's .git file cannot be read, so abcd cannot tell whether a fenced launch holds it."
		}
		return Result{Source: FromNothing, Unread: true, Reason: "No checklist to show: " + why}
	}
	res, err := within(ctx, func() (Result, error) {
		sc, scanErr := newScannerContext(ctx, repoRoot)
		// The drop tips are read before the list (heads.go).
		tipsTracked := ""
		if entries := tracked[DroppedHeadsRelPath]; len(entries) > 0 {
			tipsTracked = trackedReason(DroppedHeadsRelPath, entries)
		}
		judge := func(rel string) (Checklist, string) {
			if entries := tracked[rel]; len(entries) > 0 {
				return Checklist{}, trackedReason(rel, entries)
			}
			return load(root, sc, scanErr, rel)
		}
		// A move writes the tips' file before the lists, so tips and lists
		// that straddle one are read again.
		for attempt := 1; ; attempt++ {
			join, replaced := readDroppedHeads(root, sc, scanErr, tipsTracked)
			l := readLists(root, sc, judge)
			res := answer(l)
			switch {
			case !replaced():
				join(&res)
			case attempt < readAttempts && ctx.Err() == nil:
				continue
			case res.Source != FromNothing:
				joinRead(nil, replacedClause, &res)
			}
			res.read = &l
			return res, nil
		}
	})
	if err != nil {
		return Result{Source: FromNothing, Unread: true, Reason: "No checklist to show: the time given ran out before it was read."}
	}
	// What is on record is asked about on its own, so that an answer that does
	// not come in time leaves this result its list and costs it the sentence. A
	// caller that then finds its own time spent may show neither, as a session
	// start does. A record git tracks is the repository's, so it is not read.
	if len(tracked[UntoldRelPath]) == 0 {
		pending, err := within(ctx, func() (Beside, error) { return pendingFor(ctx, root, res.Checklist), nil })
		if err == nil {
			res.tell(pending)
		}
	}
	return res
}

// absent is load's answer for a file that is not there, compared by Read to
// say "nothing written yet" rather than list two absences.
const absent = "is absent"

// The tier's states, as tierState reads them.
const (
	tierPlain = iota
	tierAbsent
	tierNotDir
)

// tierState is whether each level of the local tier is a plain directory:
// Lstat on .abcd and then on the tier, so a symlink at either level is not
// followed to a file write never wrote, and a level holding a .git entry is
// a submodule's (or another repository's) top, whose files the outer git
// does not list, so the tracked check could not vouch for them.
func tierState(root *os.Root) int {
	for _, rel := range []string{path.Dir(TierRelPath), TierRelPath} {
		fi, err := root.Lstat(rel)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return tierAbsent
		case err != nil || !fi.IsDir():
			return tierNotDir
		}
		if _, err := root.Lstat(rel + "/.git"); !errors.Is(err, fs.ErrNotExist) {
			return tierNotDir
		}
	}
	return tierPlain
}

// fileGate is why the file at rel is not one this working copy's own write
// could have made, or "", judged on its Lstat. An absent or irregular file is
// load's to judge, and so is a name that gave a nameless file at every look.
func fileGate(root *os.Root, rel string) string {
	for attempt := 1; attempt <= readAttempts; attempt++ {
		fi, err := root.Lstat(rel)
		if err != nil || !fi.Mode().IsRegular() {
			return ""
		}
		if !unnamed(fi) {
			return fileVerdict(fi)
		}
	}
	return ""
}

// unnamed says fi is of a file with no name left: another program renamed a new
// one over the name, after it was opened or as it was looked at. That passes by
// itself, and no verdict on such a file is one on what is at the name now.
func unnamed(fi os.FileInfo) bool {
	n, ok := linkCount(fi)
	return ok && n == 0
}

// fileVerdict is why the file fi describes is not one this working copy's own
// write could have made, or "". write makes each tier file as the caller, a
// regular file with no bit for group or others, and by a rename, so with one
// name. fi is an Lstat of the path or the Stat of an opened handle: a caller
// that opens a file judges the handle too, so the file read or appended to is
// the one judged, not only the file its path named a moment before.
func fileVerdict(fi os.FileInfo) string {
	if !fi.Mode().IsRegular() {
		return "is not a regular file"
	}
	if fi.Mode().Perm()&0o077 != 0 {
		return clauseShared
	}
	if uid, err := ownerOf(fi); err != nil || uid != uint32(os.Getuid()) {
		return clauseOwner
	}
	if n, ok := linkCount(fi); !ok || n != 1 {
		return clauseLinked
	}
	return ""
}

// linkCount is how many names the file fi describes has.
func linkCount(fi os.FileInfo) (uint64, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return uint64(st.Nlink), true
}

// readAttempts bounds readKept's re-judging of a file replaced between its
// Lstat and its open: a checked write renames a new file over the old, so a
// read beside it can see one swap, and only a file replaced every time is
// refused.
const readAttempts = 8

// readKept's clauses for a file that gave it no content. The first two are
// transient causes, over which confirm refuses a write; the third is lasting,
// and a write renames such a file as it does a bad one.
const (
	clauseUnread  = "could not be read"
	clauseSwapped = "was replaced each time it was read"
	clauseDenied  = "is one this account is not permitted to read"
)

// openKept opens a tier file, held as a var so a test can stand in an open
// that fails, or one another program's write comes ahead of.
var openKept = (*os.Root).OpenFile

// readKept reads rel when it is a file this working copy's own write could
// have made, or answers why not as a clause that follows the file's name. The
// path is judged by its Lstat, and the opened handle is judged again and must
// be the very file the Lstat saw, so the bytes read are the judged file's.
// O_NONBLOCK keeps a FIFO or a device put at the path from holding the open,
// and maxReadBytes caps both the handle's size and the bytes read.
func readKept(root *os.Root, rel string) ([]byte, string) {
	for attempt := 1; ; attempt++ {
		data, why, replaced := readKeptOnce(root, rel)
		if !replaced {
			return data, why
		}
		if attempt == readAttempts {
			return nil, clauseSwapped
		}
	}
}

// readKeptOnce is one judging and one read of readKept; replaced reports a
// handle that is not the file the Lstat judged, or a look at a file with no
// name left.
func readKeptOnce(root *os.Root, rel string) (data []byte, why string, replaced bool) {
	fi, err := lookKept(root, rel)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, absent, false
	case err != nil:
		return nil, clauseUnread, false
	case fi.IsDir():
		return nil, clauseFolder, false
	case unnamed(fi):
		return nil, "", true
	}
	if why := fileVerdict(fi); why != "" {
		return nil, why, false
	}
	f, err := openKept(root, rel, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, "", true
	case errors.Is(err, fs.ErrPermission):
		return nil, clauseDenied, false
	case err != nil:
		return nil, clauseUnread, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, clauseUnread, false
	}
	if !os.SameFile(fi, st) || unnamed(st) {
		return nil, "", true
	}
	if why := fileVerdict(st); why != "" {
		return nil, why, false
	}
	tooBig := fmt.Sprintf("is larger than the %d-byte read cap", maxReadBytes)
	if st.Size() > maxReadBytes {
		return nil, tooBig, false
	}
	data, err = io.ReadAll(io.LimitReader(f, maxReadBytes+1))
	switch {
	case err != nil:
		return nil, clauseUnread, false
	case int64(len(data)) > maxReadBytes:
		return nil, tooBig, false
	}
	return data, "", false
}

// load reads one of the two files and answers the checklist, or why it cannot
// be used as a clause that follows the file's name.
func load(root *os.Root, sc *scanner.Scanner, scanErr error, rel string) (Checklist, string) {
	// write makes both files storePerm; a file group or others can read was
	// made some other way, most often checked out of a commit at the umask's
	// 0644, and is refused before its bytes are read.
	data, why := readKept(root, rel)
	if why != "" {
		return Checklist{}, why
	}
	c, err := decode(data)
	if err != nil {
		// WHY a fixed sentence: the decoder names an unknown or repeated key by
		// the file's own spelling, a key is as able to hold a token as a value
		// is, and a redaction still keeps a fingerprint of it (its head, tail
		// and length), which invariant 24 counts as a part of the secret.
		return Checklist{}, "does not decode as one v1 checklist (malformed JSON, or an unknown or repeated key)"
	}
	if err := c.Validate(); err != nil {
		var fe *FieldError
		if errors.As(err, &fe) {
			return Checklist{}, "fails the schema: " + fe.Field + " " + fe.Problem
		}
		return Checklist{}, "fails the schema"
	}
	if clause := scanClause(sc, scanErr, c.stringFields()); clause != "" {
		return Checklist{}, clause
	}
	return c, ""
}

// scanClause is the secret scan of a file's fields as a reader's clause, ""
// when they are clean.
func scanClause(sc *scanner.Scanner, scanErr error, fields []field) string {
	if scanErr != nil {
		return scannerDown
	}
	name, kind, err := scanFields(sc, fields)
	switch {
	case err != nil:
		return scannerDown
	case name != "" && bundledKinds()[kind]:
		return secretClause + name + " (" + kind + ")"
	case name != "":
		return secretClause + name + " (a pattern abcd does not ship)"
	}
	return ""
}

// scannerDown is load's clause for a scanner that cannot vouch for the text.
// The scanner's own reason quotes .abcd/config/pii.json, a tracked file, so
// it stays with `abcd lint`, which a person runs.
const scannerDown = "could not be checked for secrets, because the secret scanner is unavailable; `abcd lint` says why"

// bundledKinds is the set of pattern kinds abcd ships. A finding's kind
// outside it was named by the repository's scanner config (or an augmenter's
// rules), which the reason never repeats.
var bundledKinds = sync.OnceValue(func() map[string]bool {
	kinds := map[string]bool{}
	for _, p := range scanner.DefaultPatterns() {
		kinds[p.Kind] = true
	}
	return kinds
})

// newScanner builds the native scanner for repoRoot, with the repository's
// pattern overrides folded in, and refuses one that is degraded: the
// decide and decisions stores' fail-closed stance, since a checklist is
// re-injected into every later session.
func newScanner(repoRoot string) (*scanner.Scanner, error) {
	return newScannerContext(context.Background(), repoRoot)
}

// newScannerContext is newScanner with the identity probe's git calls bound to
// ctx: a probe ctx cut short is a scanner that is unavailable, so the read
// falls back as for any scanner that cannot run.
func newScannerContext(ctx context.Context, repoRoot string) (*scanner.Scanner, error) {
	// An augmenter is a process of its own, so it is stopped with ctx too.
	sc, err := scanner.NewContext(ctx, repoRoot, scanner.WithRunContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrScannerUnavailable, err)
	}
	if unavail, why := sc.Unavailable(); unavail {
		return nil, fmt.Errorf("%w: %s", ErrScannerUnavailable, why)
	}
	return sc, nil
}

// scan is scanFields over the list's own string fields.
func scan(sc *scanner.Scanner, c Checklist) (field, kind string, err error) {
	return scanFields(sc, c.stringFields())
}

// scanFields runs every field through the scanner and answers the first
// field a secret pattern matched, with the pattern's kind, or "" when none did.
//
// The fields are scanned as one text, one field to a line, so a repository's
// opt-in augmenter runs once per file rather than once per field; a
// finding's line names its field. That mapping holds because each caller
// validates first, which refuses a line break in every field.
func scanFields(sc *scanner.Scanner, fields []field) (name, kind string, err error) {
	lines := make([]string, len(fields))
	for i, f := range fields {
		lines[i] = f.value
	}
	findings := sc.ScanText(strings.Join(lines, "\n"), "checklist")
	// A failed augmenter run degrades the scanner during the call.
	if unavail, why := sc.Unavailable(); unavail {
		return "", "", fmt.Errorf("%w: %s", ErrScannerUnavailable, why)
	}
	for _, f := range findings {
		if !isSecret(f) {
			continue
		}
		name = "a field"
		if f.Line >= 1 && f.Line <= len(fields) {
			name = fields[f.Line-1].name
		}
		return name, f.Kind, nil
	}
	return "", "", nil
}

// isSecret is the class the write refuses: a hard-fail finding or a token of
// any severity, but not an identity finding (a name, a home path, an address),
// which adr-2610222026265719 does not reach. It is the scanner's own line
// between a secret span and the rest (its hasSecret), drawn from the exported
// kind predicates.
func isSecret(f scanner.Finding) bool {
	return (f.Severity == scanner.SeverityHardFail || scanner.IsTokenKind(f.Kind)) && !scanner.IsIdentityKind(f.Kind)
}

// listBytes is the one way a list becomes the bytes a write, or a move, puts
// under a list's names. It turns down whatever a later read would not accept: a
// schema failure, a match of the secret scan or a scan that cannot run, and
// more bytes than a read takes.
func listBytes(sc *scanner.Scanner, c Checklist) ([]byte, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if field, kind, err := scan(sc, c); err != nil {
		return nil, err
	} else if field != "" {
		return nil, &SecretError{Field: field, Kind: kind}
	}
	data, err := encode(c)
	if err != nil {
		return nil, fmt.Errorf("checklist: encoding: %w", err)
	}
	if int64(len(data)) > maxReadBytes {
		return nil, refuse("items", fmt.Sprintf("would make a list larger than the %d-byte read cap", maxReadBytes))
	}
	return data, nil
}

// matched is the places of the values a secret pattern matches. It answers none
// where the scanner cannot vouch for them: listBytes refuses then.
func matched(sc *scanner.Scanner, values []string) []int {
	if sc == nil || len(values) == 0 {
		return nil
	}
	var at []int
	for _, f := range sc.ScanText(strings.Join(values, "\n"), "checklist") {
		if isSecret(f) && f.Line >= 1 && f.Line <= len(values) {
			at = append(at, f.Line-1)
		}
	}
	return at
}

// encode is the list's one spelling (encodeJSON), with no items as [].
func encode(c Checklist) ([]byte, error) {
	if c.Items == nil {
		c.Items = []Item{}
	}
	return encodeJSON(c)
}

// encodeJSON is a file's one spelling: indented, with a trailing newline, and
// without encoding/json's HTML escaping, which would turn a promise's "=>"
// into "=>" in a file a person may read.
func encodeJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// removeTorn removes, best effort, every temp file in the tier a killed writer
// left behind: the atomic writer's prefix, a regular file, and older than
// tornAfter, unless git tracks it. A younger one may belong to a write still
// running. The tier is opened as a root of its own and must be the plain
// directory its Lstat saw,
// and each removal goes through that opened tier, so it is the judged
// directory's files that are listed and removed.
func removeTorn(root *os.Root, now time.Time) {
	want, err := root.Lstat(TierRelPath)
	if err != nil || !want.IsDir() {
		return
	}
	tier, err := root.OpenRoot(TierRelPath)
	if err != nil {
		return
	}
	defer tier.Close()
	if got, err := tier.Stat("."); err != nil || !os.SameFile(want, got) {
		return
	}
	dir, err := tier.Open(".")
	if err != nil {
		return
	}
	entries, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return
	}
	var torn []string
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), tempPrefix) {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || now.Sub(info.ModTime()) <= tornAfter {
			continue
		}
		torn = append(torn, TierRelPath+"/"+e.Name())
	}
	if len(torn) == 0 {
		return
	}
	// A file git tracks is the repository's, not a write's leftover.
	tracked, err := trackedOf(context.Background(), root.Name(), torn)
	if err != nil {
		return
	}
	for _, rel := range torn {
		if len(tracked[rel]) == 0 {
			_ = tier.Remove(path.Base(rel))
		}
	}
}

// LockRelPath is the lock every read-change-write of the checklist holds.
const LockRelPath = TierRelPath + "/checklist.lock"

// lockTimeout bounds the wait for another writer's cycle: a read of the
// checklist's files, their scans and the writes, and once the move of the list.
// A var only so a test can shorten it.
var lockTimeout = 10 * time.Second

// ErrLockHeld is UpdateKept's refusal when another writer held the checklist's
// lock past the wait, or the lock file is not a plain file: nothing was
// written.
var ErrLockHeld = errors.New("checklist: another writer holds the checklist's lock, or its lock file is not a plain file; nothing was written")

// UpdateKept is the one read-change-write cycle: it reads the checklist as Read
// does, hands the result to change, and writes what change returns, holding the
// checklist's lock across all three. Every writer that builds on what is there
// goes through it. It answers the repo-relative path a list the reader could
// not use was set aside as, or "" when none was, and fills beside, when given,
// with what else it kept. A change that drops an entry the read held is
// refused.
//
// WHY a lock: a session's verb, its stop hook and sub-agents sharing the
// worktree write one checklist, and two unlocked cycles that read the same
// list each write back their own item over the other's, losing one; a lost
// item is the failure the checklist exists to prevent. The lock is fsutil's
// one inter-process primitive (iss-129), the one `abcd decide` and the memory
// store take, never a lock of this package's own.
//
// WHY keep it: when the list fails and the last good copy reads, the write
// builds on that copy and replaces the list, and whatever the list held past it
// (a newer abcd's items, a write cut off before its last-good rename) would go
// with no trace (iss-2612210147010741). So before the replacing rename the file
// is set aside, unchanged, as checklist.unreadable-<UTC stamp>.json beside it
// (asideTo), never over a name already there; a file that cannot be set
// aside refuses the write. A transient cause is no failure of the file: where
// one cost the read its content or its secret check, confirm refuses the
// write and the file is left in place.
func UpdateKept(repoRoot string, change func(Result) (Checklist, error), beside ...*Beside) (string, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "", fmt.Errorf("checklist: opening the checkout to write: %w", err)
	}
	defer root.Close()
	// Through the checkout's os.Root, so a .abcd swapped for a symlink cannot
	// carry the tier check or the lock file out of the checkout; Lstat, not
	// Stat, as write judges the tier, and the lock file is never created in a
	// tier that is not there.
	if tierState(root) != tierPlain {
		return "", fmt.Errorf("%w: %s/ is not a plain directory in this checkout, and it is never created on the way to a write",
			ErrNoLocalTier, TierRelPath)
	}
	if tracked, err := trackedFiles(context.Background(), repoRoot); err != nil {
		return "", trackedRefusal(err)
	} else if len(tracked) > 0 {
		return "", trackedError(repoRoot, tracked)
	}
	ran := false
	kept := ""
	out := &Beside{}
	if len(beside) > 0 && beside[0] != nil {
		out = beside[0]
	}
	err = fsutil.WithFileLockIn(root, LockRelPath, lockTimeout, func() error {
		ran = true
		// A checklist the reader refuses for its mode or owner is not
		// changed: a new list written over it would hide what it holds, and
		// on a filesystem that does not keep the mode the next read would
		// refuse the new one too.
		for _, rel := range []string{FileRelPath, OldFileRelPath} {
			if why := fileGate(root, rel); why != "" {
				return &NotKeptError{Clause: why, File: rel}
			}
		}
		res := Read(repoRoot)
		// A read that left the tips' file out gave every item no commit, so a
		// change made from it would start short of what is recorded. Refuse on
		// the read's own finding, before the change is made: a check made
		// afterwards may find every file sound and let the save through. A list
		// file that same read could not check is refused again by confirm,
		// which also covers a working copy with no tips' file.
		if res.TipsPassedOver {
			return &DroppedHeadsError{Why: res.tipsWhy}
		}
		// A read that stopped before it looked at the files saw none.
		seen := res.read
		if seen == nil {
			seen = &lists{old: source{why: absent}, live: source{why: absent}, mirror: source{why: absent}}
		}
		// Taken before change, which edits the items in place.
		had, carried := itemIDs(res.Checklist), carriedCommits(res.Checklist)
		c, err := change(res)
		if err != nil {
			return err
		}
		if id := lacking(c, had); id != "" {
			return fmt.Errorf("checklist: the list to write lacks the entry %s, which this working copy's list holds; nothing was written", id)
		}
		kept, err = writeKeeping(repoRoot, c, out, seen, carried)
		return err
	})
	// fn's own error comes back unwrapped, so only an error before fn ran is
	// the lock's own.
	if !ran && (errors.Is(err, fsutil.ErrLockContention) || errors.Is(err, fsutil.ErrLockPathUnsafe)) {
		return "", ErrLockHeld
	}
	if err != nil {
		return "", err
	}
	return kept, nil
}

// writtenError marks a refusal raised after the write changed a file or set
// one aside, so a front door does not say nothing was written.
type writtenError struct{ err error }

func (e *writtenError) Error() string { return e.err.Error() }
func (e *writtenError) Unwrap() error { return e.err }

// Wrote reports whether err was raised after the write had changed a
// checklist file or set one aside.
func Wrote(err error) bool {
	var w *writtenError
	return errors.As(err, &w)
}

// settable says from is there and is something to set aside: anything but a
// folder. A link or a pipe holds no list, but abcd never put it there, and a
// write that takes the name keeps it and says where it went.
func settable(root *os.Root, from string) (bool, error) {
	fi, err := root.Lstat(from)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("checklist: setting the unreadable %s aside: %w", from, err)
	}
	return !fi.IsDir(), nil
}

// asideTo sets from, a list the reader could not use, aside under rel, never
// over a name already there, and takes its own name away.
//
// WHY the name is moved rather than the bytes copied: the write replaces
// the file anyway, and moving the name keeps the exact bytes, needs no
// disk space for a second copy, cannot leave a truncated file when the disk
// is full, never opens the file (so a FIFO cannot hold the lock and a file
// past the read cap is not read), and is safe to retry: once the file
// is gone, a write that failed after it finds only the last good copy and
// sets nothing aside again. A hard link is made first because it fails on a
// name already there, a planted file or link included, where a rename would
// replace it. Should the process die between the link and its removal, the
// file is left with two names and nothing is lost; the next write refuses it
// as a hard link and says how to clear that.
//
// A program without the lock may save to a name at any moment, and an unlink
// there would delete such a save. So once the link has shown that rel is free
// and that the volume can set a file aside, rel is given up again and the name
// renamed to it, which keeps whatever is there.
//
// there says a file is left at rel, whatever err says.
func asideTo(root *os.Root, from source, rel string) (there bool, err error) {
	seen := want{file: from.seen}
	if err := link(root, "set-aside", from.rel, rel, seen); err != nil {
		if errors.Is(err, ErrChanged) {
			return false, err
		}
		return false, asideError(from.rel, err)
	}
	// rel is taken away only while from still names the file.
	spare := want{moved: from.seen}.while(func() error { return stillOne(root, from.rel, rel) })
	err = remove(root, "aside-unlink", rel, spare)
	if err == nil {
		err = rename(root, "aside-rename", from.rel, rel, seen, want{})
	}
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, ErrChanged) && !isUnlooked(err):
		return present(root, rel), err
	}
	// Take the new name back, so the file is left with the one name it had and
	// the next read judges it as before.
	switch uerr := remove(root, "aside-unlink", rel, spare); {
	case errors.Is(uerr, ErrChanged):
		return present(root, rel), uerr
	case uerr != nil:
		return true, fmt.Errorf("checklist: %s was linked as %s but neither name could be removed, so the list was not written: %w; "+
			"the two names hold one file, so remove %s and add again", from.rel, rel, err, rel)
	}
	if isUnlooked(err) {
		return false, err
	}
	return false, fmt.Errorf("checklist: %s could not be set aside before the write replaced it, so the list was not written: %w; "+
		"this account must be able to remove a name in %s/ (chmod u+w on it), then add again",
		from.rel, err, TierRelPath)
}

// errNotSetAside is a file that could not be given a second name.
var errNotSetAside = errors.New("could not be set aside")

func asideError(from string, cause error) error {
	return fmt.Errorf("checklist: %s %w before the write replaced it, so the list was not written: %w; "+
		"this account must be able to add a name in %s/ (chmod u+w on it, on a filesystem that keeps hard links), "+
		"then add again; where the filesystem keeps none, move it away yourself first", from, errNotSetAside, cause, TierRelPath)
}
