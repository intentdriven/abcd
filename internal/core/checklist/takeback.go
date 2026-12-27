package checklist

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
)

// takeback.go — undoing the move of the list off the old name. A change that is
// refused leaves every file as it was, so each step of the move records how to
// reverse it, and a failure reverses them. The move still writes the list
// before any file leaves its name, so a process killed part way, which undoes
// nothing, keeps every entry where the reader looks. Each reversal is told what
// it expects at a name (gate.go), so what another program has saved since stays.

// moving is one move of the list: what reverses each step taken, and what it
// kept beside.
type moving struct {
	root   *os.Root
	beside *Beside
	// back reverses the steps taken, oldest first, and unrecord puts the note of
	// what is kept back, once every step has been reversed.
	back     []func() error
	unrecord func() error
	// files is that record as the move wrote it, recorded its bytes, and
	// older and list are what a sentence about the files needs.
	files    []keptFile
	recorded []byte
	older    bool
	list     Checklist
	// names is the kept name each file the move replaces is copied under,
	// chosen and on record before anything is made there, held the copies
	// made, and now what each of those files holds, as judged or last written.
	names map[string]string
	held  []heldCopy
	now   map[string][]byte
	// aside is the names files were set aside as.
	aside []string
	// takenAs is the kept name what is at the old name goes to, on record
	// before it goes, and took is the file as the last look read it.
	takenAs string
	took    []byte
	// redundant is what an earlier move took and the list holds all of.
	redundant []redundant
	// unread is the names of the taken files the move could not judge.
	unread []string
	// read is the lists the move was made from.
	read []source
}

type heldCopy struct {
	at, of string
	as     want
}

func (m *moving) did(undo func() error) { m.back = append(m.back, undo) }

// hold keeps what is at rel, which must be as w says, before the move first
// writes there. The way back renames the kept copy, which needs no room on the
// disk; where it cannot, the copy stays under its name, which is on record.
func (m *moving) hold(rel string, w want) error {
	if _, done := m.now[rel]; done {
		return nil
	}
	if isDir(m.root, rel) {
		return fmt.Errorf("checklist: %s is a folder, so nothing can be written there", rel)
	}
	data, fi, err := look(m.root, rel, w)
	if isUnlooked(err) {
		return err
	}
	if err != nil {
		if _, why := readKept(m.root, rel); why != "" && why != absent {
			return fmt.Errorf("checklist: %s %s, so it could not be copied before it is replaced", rel, why)
		}
		return err
	}
	to := m.names[rel]
	// written is what the way back takes off rel, putting back there: what the
	// move wrote, from a list only while what it was made from is still read,
	// and from the drop tips' file only while the lists that carried commits
	// are. Bytes the move did not put at rel are bound by neither. The copy
	// also goes back while the list holds what the move last wrote to it,
	// which has every entry the copy then does.
	written := func(back []byte) want {
		w := holding(m.now[rel])
		// A copy with the very bytes the name already has takes nothing off.
		if back != nil && bytes.Equal(m.now[rel], back) {
			return w
		}
		switch rel {
		case FileRelPath:
			w = w.while(madeFrom(m.root, rel, m.read, back))
		case LastGoodRelPath:
			from := madeFrom(m.root, rel, m.read, back)
			w = w.while(func() error {
				listed := changedAt(FileRelPath)
				if list := m.now[FileRelPath]; list != nil {
					listed = holds(m.root, redundant{rel: FileRelPath, data: list})
				}
				if listed == nil {
					return nil
				}
				err := from()
				if err != nil && isUnlooked(listed) {
					return listed
				}
				return err
			})
		case DroppedHeadsRelPath:
			w = w.while(madeFrom(m.root, rel, withCommits(m.read), back))
		}
		return w
	}
	var as want
	switch {
	case fi == nil:
		m.now[rel] = nil
		m.did(func() error {
			if m.now[rel] == nil {
				return nil
			}
			return remove(m.root, "put-back", rel, written(nil))
		})
		return nil
	case fi.Mode().IsRegular():
		why := ""
		if data == nil {
			data, why = readKept(m.root, rel)
		}
		if failedRead(why) {
			return unlookedAt(rel)
		}
		if why != "" {
			return fmt.Errorf("checklist: %s %s, so it could not be copied before it is replaced", rel, why)
		}
		if err := create(m.root, "hold", to, data, fi.Mode().Perm()); err != nil {
			return fmt.Errorf("checklist: copying %s before it is replaced: %w", rel, err)
		}
		m.now[rel], as = data, holding(data)
	default:
		if err := rename(m.root, "hold", rel, to, w, want{}); err != nil {
			return fmt.Errorf("checklist: moving %s aside: %w", rel, err)
		}
		m.now[rel], as = nil, want{moved: fi}
	}
	m.held = append(m.held, heldCopy{to, rel, as})
	m.did(func() error { return rename(m.root, "put-back", to, rel, as, written(data)) })
	return nil
}

// write puts data at rel under the move: over what w says was judged there, and
// afterwards over what the move itself wrote.
func (m *moving) write(at, rel string, data []byte, w want) error {
	if err := m.hold(rel, w); err != nil {
		return err
	}
	if _, err := put(m.root, at, rel, data, holding(m.now[rel]).while(m.beside.relies(m.root))); err != nil {
		return err
	}
	m.now[rel] = data
	return nil
}

// take moves the old name's file, which must be as w says, to the name it
// is on record under.
func (m *moving) take(w want) error {
	// The file's identity is noted before the rename, so reversing this step
	// does not depend on examining it afterwards.
	var taken fs.FileInfo
	note := func() (err error) {
		switch taken, err = lookKept(m.root, OldFileRelPath); {
		case errors.Is(err, fs.ErrNotExist):
			return changedAt(OldFileRelPath)
		case err != nil:
			return unlookedAt(OldFileRelPath)
		}
		return nil
	}
	err := rename(m.root, "remove-old", OldFileRelPath, m.takenAs, w.while(m.beside.relies(m.root)).while(note), want{})
	if errors.Is(err, ErrChanged) {
		return err
	}
	if err != nil {
		return blockRefusal(err)
	}
	// Whatever is written to it from now on, it is this file that goes back:
	// the one found where it went, a save just ahead of the move included.
	if found, err := lookKept(m.root, m.takenAs); err == nil {
		taken = found
	}
	m.did(func() error {
		return rename(m.root, "put-back", m.takenAs, OldFileRelPath, want{moved: taken}, want{})
	})
	return nil
}

// errStays is takeBack's answer for a name it leaves as it is.
var errStays = errors.New("is not known to hold what this change saved there, so it stays as it is")

// takeBack puts rel back as a write with no move found it, was, nil for nothing
// there. It replaces or removes only what reads as saved, what the write put:
// anything else, a file that cannot be judged among it, can be another
// program's, and stays (errStays). A name found free takes was back.
func takeBack(root *os.Root, rel string, saved, was []byte, while ...func() error) error {
	w := holding(saved)
	// Where the change left the bytes as they were, putting them back takes
	// nothing off, so nothing else is asked of the other files.
	if was == nil || !bytes.Equal(saved, was) {
		for _, still := range while {
			w = w.while(still)
		}
	}
	var err error
	if was == nil {
		err = remove(root, "put-back", rel, w)
	} else {
		_, err = put(root, "put-back", rel, was, w)
	}
	var changed *changedError
	switch {
	case !errors.As(err, &changed):
		return err
	case !changed.unlooked:
		return fmt.Errorf("%s %w", path.Base(rel), errStays)
	case changed.file == path.Base(rel):
		return fmt.Errorf("%s could not be examined: it %w", changed.file, errStays)
	}
	return fmt.Errorf("%s could not be examined, and %s %w", changed.file, path.Base(rel), errStays)
}

// alsoStays is cause saying too what the write saved and could not take back as
// its own (stays).
func alsoStays(cause, stays error) error {
	var changed *changedError
	if errors.As(cause, &changed) {
		changed.left = append(changed.left, stays.Error())
		return cause
	}
	return fmt.Errorf("%w; %w", cause, stays)
}

// done drops the copies the move held once the change is written, and what was
// taken from the old name, now or by an earlier move, unless it was written to
// since it was read, or a list or tips' file that had some of it has been. What
// does not go stays under its kept name, on record and said. A write that makes
// no move calls it for an earlier move's file alone.
func (m *moving) done() {
	if m == nil {
		return
	}
	// Nothing goes unless what took its place is still where the move put it.
	replaced := func() error {
		for rel, data := range m.now {
			if data == nil {
				continue
			}
			if err := holds(m.root, redundant{rel: rel, data: data}); err != nil {
				return err
			}
		}
		return holds(m.root, m.beside.relied...)
	}
	for _, h := range m.held {
		if remove(m.root, "drop-held", h.at, h.as.while(replaced)) != nil && !gone(m.root, h.at) {
			m.beside.Before = append(m.beside.Before, h.at)
		}
	}
	// What an earlier move took was counted as held by the lists this move
	// read, so those it wrote nothing over are looked at again too. The old
	// list, once taken, is in the two it wrote.
	taken, read := slices.Clone(m.redundant), m.read
	if m.took != nil {
		taken = append(taken, redundant{rel: m.takenAs, data: m.took})
		read = slices.DeleteFunc(slices.Clone(read), func(s source) bool { return s.rel == OldFileRelPath })
	}
	// Each taken name that is settled now, and whether its file stays as one
	// the list may be short of. A removal that did not go through, with nothing
	// seen to be missing, settles nothing: the name stays on record, to be
	// looked at afresh.
	stays := map[string]bool{}
	for _, r := range taken {
		still := holding(r.data).while(replaced).while(heldStill(m.root, read, m.now))
		switch {
		case remove(m.root, "drop-taken", r.rel, still) == nil || gone(m.root, r.rel):
			stays[path.Base(r.rel)] = false
		case m.short(r, read):
			m.beside.Held = append(m.beside.Held, r.rel)
			stays[path.Base(r.rel)] = true
		}
	}
	// If updating the record fails at this point, nothing in it changes, and
	// whichever write follows examines the files again.
	r, data, why := loadUntold(m.root)
	if why != "" {
		return
	}
	files := slices.DeleteFunc(slices.Clone(r.Files), func(f keptFile) bool {
		kept, was := stays[f.Name]
		return f.Kind == kindBefore && gone(m.root, f.rel()) || was && !kept
	})
	for i := range files {
		if stays[files[i].Name] {
			files[i].Kind = kindSaved
		}
	}
	_ = storeUntold(m.root, files, r.Older, holding(data))
}

// short says a look showed that something of the taken file r may be held no
// longer: r, or a file counted as holding it, was read and reads otherwise than
// it did when judged, or has no file at its name. A look or a read that failed
// shows neither.
func (m *moving) short(r redundant, read []source) bool {
	counted := append([]redundant{r}, m.beside.relied...)
	for rel, data := range m.now {
		if data != nil {
			counted = append(counted, redundant{rel: rel, data: data})
		}
	}
	for _, f := range counted {
		if differs(m.root, f.rel, holding(f.data).holds) {
			return true
		}
	}
	return slices.ContainsFunc(read, func(s source) bool {
		return s.read() && m.now[s.rel] == nil && differs(m.root, s.rel, listIs(s.list))
	})
}

// differs says rel was read and does not pass same, or holds no file.
func differs(root *os.Root, rel string, same func([]byte) bool) bool {
	data, why := readKept(root, rel)
	if why == "" {
		return !same(data)
	}
	return why == absent || why == clauseFolder
}

// refused reverses the move after cause, newest step first. A name seen not to
// be as its step expects stays as it is, and the rest go back.
// Any other failure stops the reversal, a look that did not go through among
// them: every step before it left the entries where the reader looks, and
// reversing further could not be relied on.
func (m *moving) refused(cause error) error {
	// stays is the names that hold another's file, kept the lists that keep
	// the change.
	var stays, kept []string
	reverse := func(undo func() error) error {
		err := undo()
		var changed *changedError
		var from *madeFromError
		switch {
		case errors.As(err, &changed) && !changed.unlooked:
			stays = append(stays, changed.file)
		case errors.As(err, &from):
			kept = append(kept, from.Error())
		default:
			return err
		}
		return nil
	}
	var err error
	for i := len(m.back) - 1; i >= 0 && err == nil; i-- {
		err = reverse(m.back[i])
	}
	whole := len(stays) == 0 && len(kept) == 0
	if err == nil && whole && m.unrecord != nil {
		err = reverse(m.unrecord)
	}
	m.back = nil
	whole = len(stays) == 0 && len(kept) == 0
	if err == nil && whole && Wrote(cause) {
		// The cause names what it could not leave as it was.
		return cause
	}
	if err == nil && whole {
		*m.beside = Beside{}
		// A refused join says it itself.
		var unjoined *JoinError
		if errors.As(cause, &unjoined) {
			return cause
		}
		return fmt.Errorf("%w; every file is as it was", cause)
	}
	// Part of the change stays on disk, so the cause must not claim
	// otherwise.
	var moved *changedError
	if errors.As(cause, &moved) && len(moved.left) == 0 {
		moved.left = []string{"This change was not saved"}
	}
	// The message, and the caller's own telling, name only what the undo has
	// left.
	now := m.beside.onlyThere(m.root)
	if err == nil {
		now = m.left(now)
	}
	*m.beside = now
	said := ""
	if d := now.Differed(); d != "" {
		said = ". " + strings.TrimSuffix(d, ".")
	}
	if err == nil {
		if len(stays) > 0 {
			// True of a name this write had written and of one it had not.
			kept = append(kept, "not as this write expected, so left alone: "+strings.Join(stays, ", "))
		}
		return &writtenError{err: fmt.Errorf("%w; the change was not written, and not every file is as it was: %s%s",
			cause, strings.Join(kept, "; "), said)}
	}
	why, then := err.Error(), "give this account write access there, on a disk with room, and run the command again"
	var unlooked *changedError
	if errors.As(err, &unlooked) {
		why, then = unlooked.file+" could not be examined", "run the command again"
	}
	return &writtenError{err: fmt.Errorf("%w; the change was not written, and putting the files back failed as well (%s). "+
		"In %s/ now: %s. Every entry is in these files, so move none by hand: %s%s", cause, why, TierRelPath, m.stands(), then, said)}
}

// left is b with the files a reversal that could not finish leaves kept, which
// stay on record.
func (m *moving) left(b Beside) Beside {
	files := slices.DeleteFunc(slices.Clone(m.files), func(f keptFile) bool { return gone(m.root, f.rel()) })
	for i := range files {
		// A file with nothing the list lacks remains pending, for a later look.
		held := slices.ContainsFunc(m.redundant, func(r redundant) bool { return r.rel == files[i].rel() })
		if files[i].Kind == kindTaken && !held && !slices.Contains(m.unread, files[i].Name) {
			files[i].Kind = kindSaved
		}
	}
	if m.recorded != nil {
		_ = storeUntold(m.root, files, m.older, holding(m.recorded))
	}
	// What this write set aside is no earlier write's, and the refusal names it
	// for itself.
	others := slices.DeleteFunc(slices.Clone(files), func(f keptFile) bool { return slices.Contains(m.aside, f.rel()) })
	return b.And(besideOf(others, m.list, m.older))
}

// stands is what is at each name the move touches, for the message of a move
// that could not be reversed.
func (m *moving) stands() string {
	var at []string
	said := map[string]bool{}
	say := func(rel, what string) {
		_, err := lookKept(m.root, rel)
		if said[rel] || err != nil && noSuchName(err) {
			return
		}
		// A name the look failed on is said too: its file may be there.
		if err != nil {
			what += " (not confirmed: the look at it failed)"
		}
		said[rel] = true
		at = append(at, path.Base(rel)+" "+what)
	}
	say(FileRelPath, "holds the list")
	switch _, err := m.root.Lstat(OldFileRelPath); {
	case isDir(m.root, OldFileRelPath):
		say(OldFileRelPath, "is the folder that keeps an earlier abcd off the list")
	case errors.Is(err, fs.ErrNotExist):
		at = append(at, "nothing at "+path.Base(OldFileRelPath)+", where an earlier abcd could write until the next write")
	default:
		say(OldFileRelPath, "holds the list as an earlier abcd reads it")
	}
	say(LastGoodRelPath, "is the last good copy")
	say(DroppedHeadsRelPath, "holds the drop tips")
	if m.takenAs != "" {
		say(m.takenAs, "is what was taken from "+path.Base(OldFileRelPath)+", which the next write keeps where the list lacks any of it")
	}
	for _, h := range m.held {
		say(h.at, "is "+path.Base(h.of)+" as it was")
	}
	for _, rel := range m.aside {
		say(rel, "is a file that could not be used, set aside")
	}
	for _, rel := range m.beside.Files {
		say(rel, "is a copy of a list that differed")
	}
	for _, rel := range m.beside.TipCopies {
		say(rel, "is a copy of the drop tips as they were")
	}
	for _, rel := range m.beside.Held {
		say(rel, "is what a move took and kept")
	}
	for _, rel := range m.beside.Before {
		say(rel, "is a file as it was before a change")
	}
	for _, rel := range m.beside.Earlier {
		say(rel, "is a file a write set aside")
	}
	for _, rel := range m.beside.Records {
		say(rel, "is an earlier record of what was still to be told, which could not be read")
	}
	say(UntoldRelPath, "notes the files kept beside that have yet to be said")
	return strings.Join(at, "; ")
}
