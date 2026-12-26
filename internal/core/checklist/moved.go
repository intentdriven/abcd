package checklist

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// moved.go — the name the list goes by now, and how releases from before it
// are kept off it (iss-2612241040232726). Their saves have two steps: a new
// list is renamed onto checklist.json, then the last good copy is overwritten.
// Both ran even after the release failed to read the list it found, so what
// only that list held was lost from both names. The latest of them
// can move an unreadable list out of the way beforehand, yet none preserves
// the copy it overwrites.
//
// Hence FileRelPath for the list, and a directory at OldFileRelPath, where
// those releases still look. The operating system refuses to rename a file
// onto a directory, so their save ends there and the copy they can read stays
// as it was. This release creates the directory the first time it moves the
// list, during a write or a session start; before that, the old name is
// unguarded.

// OldFileRelPath is the name a released abcd knows the list by.
const OldFileRelPath = TierRelPath + "/checklist.json"

// noteName and note are what the folder holds, for a person who opens it.
const (
	noteName = "the-list-has-moved.txt"
	note     = "The checklist of this working copy is in checklist.live.json, beside this folder.\n" +
		"An earlier abcd looks for it under this folder's name, and the folder keeps it\n" +
		"from writing over the list. Update abcd to read and write the list, and leave\n" +
		"this folder where it is.\n"
)

// keptPrefix starts the name of a copy of a file whose version of an entry a
// merge did not take.
const keptPrefix = "checklist.kept-"

// Beside is what a write kept next to the list rather than replace it.
type Beside struct {
	// Replaced is the file the reader could not use and the write set aside,
	// repo-relative.
	Replaced string
	// Aside is the name a second such file was set aside as.
	Aside []string
	// Files is the copies of the files whose version of an entry the write did
	// not take.
	Files []string
	// IDs is the entries two files held differently.
	IDs []string
	// Taken is the entries under which the write took a recorded commit out of
	// the drop tips' file, and TipCopies the copies of that file as it was.
	Taken, TipCopies []string
	// Held is the kept names of what a move took from the old name and the list
	// does not hold all of.
	Held []string
	// Records is the names a record of what was still to be told was set aside
	// under, where the reader would not take it.
	Records []string
	// Secrets is the names, of those set aside, whose file the reader passed
	// over for a secret it carries.
	Secrets []string
}

// SecretHeld is a sentence for each file set aside that still holds a secret,
// by name, and "" when none does.
func (b Beside) SecretHeld() string {
	says := make([]string, 0, len(b.Secrets))
	for _, name := range b.Secrets {
		says = append(says, name+" still holds the secret the reader found; reading it and removing it are the person's to do.")
	}
	return strings.Join(says, " ")
}

// namedIDs is how many ids a sentence about differing files spells out; the
// rest it counts, so its length does not grow with the list.
const namedIDs = 5

func idList(ids []string) string {
	if len(ids) <= namedIDs {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:namedIDs], ", "), len(ids)-namedIDs)
}

// secretsSaid is err naming each file the write set aside that holds a secret
// and is still there: no later read mentions one.
func secretsSaid(root *os.Root, err error, b Beside) error {
	b.Secrets = slices.DeleteFunc(slices.Clone(b.Secrets), func(name string) bool { return !present(root, name) })
	if said := b.SecretHeld(); said != "" {
		return fmt.Errorf("%w. %s", err, strings.TrimSuffix(said, "."))
	}
	return err
}

// Differed is the sentences that say what a write kept copies of and why, and
// "" when it has none to say. The ids passed the reader's checks, and the names
// are abcd's own.
func (b Beside) Differed() string {
	var says []string
	if len(b.IDs) > 0 {
		says = append(says, "The checklist files differed on "+idList(b.IDs)+
			"; what the list did not take is kept as "+copyList(b.Files)+".")
	}
	if len(b.Taken) > 0 {
		says = append(says, "Drop tips recorded in checklist.dropped-heads.json under "+idList(b.Taken)+
			" no longer apply, since other work has that id now; the file as it was is kept as "+
			copyList(b.TipCopies)+".")
	}
	if len(b.Held) > 0 {
		says = append(says, "A move of the list left behind what it had taken from checklist.json, and the list "+
			"does not hold all of it; it is kept as "+copyList(b.Held)+".")
	}
	if len(b.Records) > 0 {
		says = append(says, "What was on record as still to be told could not be read; it is kept as "+
			copyList(b.Records)+".")
	}
	return strings.Join(says, " ")
}

// copyList is the newest of the copies by name, and how many older there are.
func copyList(files []string) string {
	more := ""
	if len(files) > namedIDs {
		files, more = files[len(files)-namedIDs:], fmt.Sprintf(" and %d older copies beside them", len(files)-namedIDs)
	}
	return strings.Join(files, " and ") + more
}

// step runs before each change a write makes on disk, so a test can stop a
// write there as a kill, a full disk or a refused permission would.
var step = func(string) error { return nil }

// protectWait bounds Protect's wait for a writer, which blocks the old name
// itself. A var only so a test can shorten it.
var protectWait = time.Second

// confirm judges the files again, under the lock and before any of them is
// touched, and answers the judgement the write acts on. seen is the read c was
// built on. A file that read then must read the same now. One the read could
// not use keeps that verdict, so it is set aside whatever it reads as now, and
// refuses the write where it now holds an entry c lacks. With no seen, the
// files are judged and nothing is compared.
func confirm(root *os.Root, sc *scanner.Scanner, seen *lists, c Checklist) (lists, error) {
	now := readLists(root, func(rel string) (Checklist, string) { return load(root, sc, nil, rel) })
	if seen == nil {
		return now, nil
	}
	for _, f := range []struct {
		was source
		is  *source
	}{{seen.old, &now.old}, {seen.live, &now.live}, {seen.mirror, &now.mirror}} {
		var differs bool
		if f.was.failed() {
			differs = f.is.read() && lacking(c, itemIDs(f.is.list)) != ""
		} else {
			differs = f.is.why != f.was.why || !reflect.DeepEqual(f.is.list, f.was.list)
		}
		if differs {
			return now, &changedError{file: path.Base(f.is.rel)}
		}
		if f.was.failed() && f.is.why != absent {
			f.is.list, f.is.why = Checklist{}, f.was.why
		}
	}
	return now, nil
}

// settle makes way for a write of the list, under the lock and after every
// refusal, acting on l, the files as they were last judged: a file the write
// replaces and the reader could not use is set aside, a file whose version of
// an entry the merge does not take is copied, and the old name is made the
// folder, the entries it held written to the list first.
// kept is the name the replaced file was set aside as; changed says something
// on disk stays changed, whatever err says.
//
// The drop tips (tips) are written here, before any list, so no commit leaves a
// list before the tips' file holds it. A move takes them back with the rest;
// with no move, untip takes them back should the caller's own write fail.
//
// Where the old name is not yet the folder this is a move, and every file is as
// it was after an err that reverses (takeback.go). The move is returned so the
// caller can reverse it when its own write fails, and call done once it has
// written. Where ctx ends before the first change, nothing is changed.
func settle(ctx context.Context, root *os.Root, l lists, beside *Beside, tips tipsPlan) (kept string, m *moving, untip func() error, changed bool, err error) {
	now := time.Now()
	aside := func(s source) error {
		if !s.failed() {
			return nil
		}
		var name string
		err := step("set-aside")
		if err == nil {
			name, err = keepUnreadable(root, s.rel, now)
		}
		if err != nil {
			return fmt.Errorf("%w; for %s: %s", err, path.Base(s.rel), repair(s))
		}
		if name == "" {
			return nil
		}
		changed = true
		if m != nil {
			m.aside = append(m.aside, name)
			m.did(func() error { return m.putBack(name, s.rel) })
		}
		if kept == "" {
			kept, beside.Replaced = name, s.rel
		} else {
			beside.Aside = append(beside.Aside, name)
		}
		if strings.HasPrefix(s.why, secretClause) {
			beside.Secrets = append(beside.Secrets, name)
		}
		return nil
	}
	if !l.blocked {
		m = &moving{root: root, beside: beside}
		defer func() {
			if err == nil || m == nil {
				return
			}
			err = m.refused(err)
			if !Wrote(err) {
				kept, changed = "", false
			}
			m = nil
		}()
	}
	for _, s := range []source{l.live, l.old, l.mirror} {
		if err := aside(s); err != nil {
			return kept, m, nil, changed, err
		}
	}
	all := merge(l)
	// The last look before the disk is changed.
	if err := ctx.Err(); err != nil {
		return kept, m, nil, changed, err
	}
	// What an earlier write could not say is said with this one's.
	pending := pendingFor(root, all.list)
	beside.IDs = union(pending.IDs, all.differed)
	beside.Files = union(pending.Files, beside.Files)
	beside.Taken = union(pending.Taken, tips.replaced)
	beside.TipCopies = union(pending.TipCopies, beside.TipCopies)
	beside.Held = union(pending.Held, beside.Held)
	beside.Records = union(pending.Records, beside.Records)
	var copied Beside
	// What an earlier move left in its hand makes way for this one's.
	if present(root, heldOld) {
		if listsAll(root, all) {
			if err := removeIfThere(root, heldOld); err != nil {
				return kept, m, nil, changed, fmt.Errorf("checklist: removing %s: %w", heldOld, err)
			}
		} else {
			err := step("keep-held")
			var name string
			if err == nil {
				name, err = keepHeld(root, now)
			}
			if err != nil {
				return kept, m, nil, changed, err
			}
			changed = true
			if m != nil {
				m.did(func() error { return root.Rename(name, heldOld) })
			}
			beside.Held, copied.Held = append(beside.Held, name), append(copied.Held, name)
		}
	}
	keep := func(data []byte, to ...*[]string) error {
		if err := step("keep"); err != nil {
			return err
		}
		name, err := keepCopy(root, data, now)
		if err != nil {
			return err
		}
		changed = true
		if m != nil {
			m.did(func() error { return removeIfThere(root, name) })
		}
		for _, names := range to {
			*names = append(*names, name)
		}
		return nil
	}
	for _, rel := range all.losing {
		data, why := readKept(root, rel)
		if why != "" {
			return kept, m, nil, changed, fmt.Errorf("checklist: %s %s, so it could not be copied before the write", rel, why)
		}
		if err := keep(data, &beside.Files, &copied.Files); err != nil {
			return kept, m, nil, changed, err
		}
	}
	// The tips' file is copied too where the write takes an entry out of it.
	if len(tips.replaced) > 0 {
		if err := keep(tips.was, &beside.TipCopies, &copied.TipCopies); err != nil {
			return kept, m, nil, changed, err
		}
	}
	// On record before any version is replaced, so it outlasts this process.
	if len(copied.named()) > 0 {
		copied.IDs, copied.Taken = all.differed, tips.replaced
		name, err := recordUntold(root, copied, m)
		if err != nil {
			return kept, m, nil, changed, err
		}
		if name != "" {
			beside.Records = append(beside.Records, name)
		}
	}
	untip, err = saveTips(root, m, tips)
	if err != nil {
		return kept, m, nil, changed, err
	}
	if l.blocked {
		return kept, nil, untip, changed, nil
	}

	if err := step("block"); err != nil {
		return kept, m, nil, changed, err
	}
	// A failed old name is set aside by now, so a regular file here reads.
	if fi, err := root.Lstat(OldFileRelPath); err == nil {
		if fi.Mode().IsRegular() {
			// The list holds every entry before the old name goes.
			data, err := encode(all.list)
			if err != nil {
				return kept, m, nil, changed, fmt.Errorf("checklist: encoding: %w", err)
			}
			if err := m.remember(FileRelPath, heldLive, listIs(l.live.list)); err != nil {
				return kept, m, nil, changed, err
			}
			if err := writeFile(root, "write-live", FileRelPath, data); err != nil {
				return kept, m, nil, changed, err
			}
			changed = true
			if err := m.remember(LastGoodRelPath, heldMirror, listIs(l.mirror.list)); err != nil {
				return kept, m, nil, changed, err
			}
			if err := writeFile(root, "write-mirror", LastGoodRelPath, data); err != nil {
				return kept, m, nil, changed, err
			}
			if why := fileGate(root, FileRelPath); why != "" {
				return kept, m, nil, changed, &NotKeptError{Clause: why, File: FileRelPath}
			}
		}
		if err := step("remove-old"); err != nil {
			return kept, m, nil, changed, err
		}
		if err := m.hold(OldFileRelPath, heldOld); err != nil {
			if errors.Is(err, ErrChanged) {
				return kept, m, nil, changed, err
			}
			return kept, m, nil, changed, blockRefusal(err)
		}
		changed = true
		// A save that landed since the last look is in the file just taken,
		// which done removes: it is read there, and a change refuses the move,
		// which puts the file back.
		data, why := readKept(root, heldOld)
		if why != "" {
			return kept, m, nil, changed, &changedError{file: path.Base(OldFileRelPath)}
		}
		if !listIs(l.old.list)(data) {
			return kept, m, nil, changed, &changedError{file: path.Base(OldFileRelPath)}
		}
		m.took = data
	}
	if err := block(root); err != nil {
		return kept, m, nil, changed, err
	}
	m.did(func() error {
		// Only the folder this move made is taken away.
		if !isDir(root, OldFileRelPath) {
			return fmt.Errorf("something else was put at %s meanwhile", path.Base(OldFileRelPath))
		}
		if err := removeIfThere(root, OldFileRelPath+"/"+noteName); err != nil {
			return err
		}
		return root.Remove(OldFileRelPath)
	})
	return kept, m, nil, true, nil
}

// listIs says the bytes are the list c.
func listIs(c Checklist) func([]byte) bool {
	return func(data []byte) bool {
		now, err := decode(data)
		return err == nil && reflect.DeepEqual(now, c)
	}
}

func writeFile(root *os.Root, name, rel string, data []byte) error {
	if err := step(name); err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomicInRoot(root, rel, data, storePerm); err != nil {
		return fmt.Errorf("checklist: writing %s: %w", rel, err)
	}
	return nil
}

// block makes the old name the folder and writes the note into it. The note is
// for a reader of the folder, so a note that cannot be written fails nothing.
func block(root *os.Root) error {
	if err := step("mkdir"); err != nil {
		return blockRefusal(err)
	}
	if err := root.Mkdir(OldFileRelPath, 0o700); err != nil {
		return blockRefusal(err)
	}
	if step("note") == nil {
		_ = fsutil.CreateExclusiveIn(root, OldFileRelPath+"/"+noteName, []byte(note), storePerm)
	}
	return nil
}

func blockRefusal(err error) error {
	return fmt.Errorf("checklist: the folder %s/, which keeps an earlier abcd off the list, could not be made: %w; "+
		"it needs this account to be able to add and remove names in %s/, on a disk with room", OldFileRelPath, err, TierRelPath)
}

// keepCopy writes data beside the list under a name of its own.
func keepCopy(root *os.Root, data []byte, now time.Time) (string, error) {
	stamp := now.UTC().Format("20060102T150405Z")
	for n := 1; n <= 100; n++ {
		name := keptPrefix + stamp
		if n > 1 {
			name += fmt.Sprintf("-%d", n)
		}
		rel := TierRelPath + "/" + name + ".json"
		err := fsutil.CreateExclusiveIn(root, rel, data, storePerm)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("checklist: keeping the losing list beside: %w", err)
		}
		return rel, nil
	}
	return "", errors.New("checklist: keeping the losing list beside: every name for this second is taken")
}

// OpenError is Protect's answer where a file of the list left the old name
// open. Its words are abcd's own and the reader's fixed clauses, so a session's
// context can carry them.
type OpenError struct{ File, Why string }

func (e *OpenError) Error() string { return "checklist: not moved, because " + e.File + " " + e.Why }

// Sentence is what an OpenError says, as one sentence.
func (e *OpenError) Sentence() string {
	return "The list was not moved, so an earlier abcd may still overwrite it: " + e.File + " " + e.Why + "."
}

// changedError is ErrChanged naming the file.
type changedError struct{ file string }

func (e *changedError) Error() string {
	return fmt.Sprintf("%v (%s), so nothing was written; run the command again", ErrChanged, e.file)
}

// Is matches ErrChanged, so a caller tests for that.
func (e *changedError) Is(target error) bool { return target == ErrChanged }

// Protect blocks the old name where a released abcd could still write over the
// list: a list not yet moved, or a block taken away. A session start calls it.
// It moves an intact list only: where any file fails its checks, whatever the
// cause, it changes nothing and answers an *OpenError naming the file. Where
// there is no checklist it makes nothing. It is answered within ctx's
// deadline, its scans and its merge included, and moves nothing after it: a
// move it did not make for that reason is ErrLate.
func Protect(ctx context.Context, repoRoot string) (beside Beside, err error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return beside, fmt.Errorf("checklist: opening the checkout: %w", err)
	}
	defer root.Close()
	if tierState(root) != tierPlain || isDir(root, OldFileRelPath) {
		return beside, nil
	}
	if !present(root, OldFileRelPath) && !present(root, FileRelPath) && !present(root, LastGoodRelPath) {
		return beside, nil
	}
	// Whatever else went wrong once the time ran out, git stopped or a scan
	// cut short, the answer is that the time ran out. A change that stays on
	// disk is told as it is.
	defer func() {
		if err != nil && ctx.Err() != nil && !Wrote(err) && !isDir(root, OldFileRelPath) {
			err = fmt.Errorf("%w: %w", ErrLate, ctx.Err())
		}
	}()
	tracked, err := trackedFiles(ctx, repoRoot)
	if err != nil {
		return beside, trackedRefusal(err)
	}
	if len(tracked) > 0 {
		for _, rel := range askedPaths {
			if entries := tracked[rel]; len(entries) > 0 {
				why := "is tracked by git; untrack it with `git rm --cached`"
				if respelt(rel, entries) {
					why = trackedRespelt + "; " + respeltRepair
				}
				return beside, &OpenError{File: path.Base(rel), Why: why}
			}
		}
		return beside, nil
	}
	err = fsutil.WithFileLockIn(root, LockRelPath, protectWait, func() error {
		if isDir(root, OldFileRelPath) {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if !present(root, OldFileRelPath) {
			return block(root)
		}
		// Everything read before the move, under the deadline: the scans
		// and the merge take as long as the lists are large.
		judged, err := within(ctx, func() (judgement, error) { return judgeForMove(ctx, root, repoRoot) })
		if err != nil {
			return err
		}
		_, m, _, _, err := settle(ctx, root, judged.lists, &beside, judged.tips)
		var saved *changedError
		if errors.As(err, &saved) && !Wrote(err) {
			return &OpenError{File: saved.file, Why: "did not read the same a second time"}
		}
		if err != nil {
			return secretsSaid(root, err, beside)
		}
		m.done()
		return nil
	})
	// A writer holding the lock blocks the old name itself.
	if errors.Is(err, fsutil.ErrLockContention) {
		return beside, nil
	}
	return beside, err
}

// judgement is what a move acts on: the lists as judged, and the drop tips it
// writes.
type judgement struct {
	lists lists
	tips  tipsPlan
}

// judgeForMove is the files as a move acts on them, the lists read and scanned
// twice and the drop tips once, or why they are not to be moved. It changes
// nothing.
func judgeForMove(ctx context.Context, root *os.Root, repoRoot string) (judgement, error) {
	none := judgement{}
	sc, err := newScannerContext(ctx, repoRoot)
	if err != nil {
		return none, err
	}
	l := readLists(root, func(rel string) (Checklist, string) { return load(root, sc, nil, rel) })
	for _, s := range []source{l.old, l.live, l.mirror} {
		if s.failed() {
			return none, &OpenError{File: path.Base(s.rel), Why: s.why + "; " + repair(s)}
		}
	}
	if err := ctx.Err(); err != nil {
		return none, err
	}
	// The move acts on these judgements and no others: a file that no
	// longer reads as it just did refuses it, before anything is touched.
	judged, err := confirm(root, sc, &l, merge(l).list)
	var moved *changedError
	if errors.As(err, &moved) {
		return none, &OpenError{File: moved.file, Why: "did not read the same a second time"}
	}
	if err != nil {
		return none, err
	}
	// The move takes the commits out of an earlier abcd's list, so it needs a
	// tips' file it can write them to.
	_, tips, err := planDroppedHeads(root, sc, merge(judged), nil, nil)
	var bad *DroppedHeadsError
	if errors.As(err, &bad) {
		s := source{rel: DroppedHeadsRelPath, why: bad.Why}
		return none, &OpenError{File: path.Base(s.rel), Why: s.why + "; " + repair(s)}
	}
	return judgement{lists: judged, tips: tips}, err
}
