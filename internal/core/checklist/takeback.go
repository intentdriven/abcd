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

	"github.com/intentdriven/abcd/internal/fsutil"
)

// takeback.go — undoing the move of the list off the old name. A change that is
// refused leaves every file as it was, so each step of the move records how to
// reverse it, and a failure reverses them. The move still writes the list
// before any file leaves its name, so a process killed part way, which undoes
// nothing, keeps every entry where the reader looks. No step reverses what the
// move did not do, at the old name above all.

// The names the move copies a file to until the change is written. They carry
// the atomic writer's temp prefix, so a later write, this release's or an
// earlier one's, removes a copy left behind: each holds only what was judged,
// which the list or a kept copy has too.
const (
	heldLive   = TierRelPath + "/" + tempPrefix + "held-list"
	heldMirror = TierRelPath + "/" + tempPrefix + "held-last-good"
	heldTips   = TierRelPath + "/" + tempPrefix + "held-drop-tips"
)

// moving is one move of the list: what reverses each step taken, oldest first,
// and what it kept beside, the names files were set aside as among it.
type moving struct {
	root   *os.Root
	beside *Beside
	aside  []string
	back   []func() error
	// copies is the temporary names in use, each with the file it stands for.
	copies []heldCopy
	// takenAs is the kept name what is at the old name goes to, on record
	// before it goes, and took is the file as the last look read it.
	takenAs string
	took    []byte
}

type heldCopy struct{ at, of string }

func (m *moving) did(undo func() error) { m.back = append(m.back, undo) }

// spare is held, or held with a number after it where something is at it, a
// folder among the things that can be.
func (m *moving) spare(held string) string {
	for n := 0; n < 100; n++ {
		name := held
		if n > 0 {
			name += fmt.Sprintf("-%d", n)
		}
		if _, err := m.root.Lstat(name); errors.Is(err, fs.ErrNotExist) {
			return name
		}
	}
	return held
}

// hold moves rel, the list, its copy or the tips' file, out of the way, and puts
// it back with a rename, which needs no room on the disk. Where nothing is at
// rel, what the move writes there later is removed.
func (m *moving) hold(rel, held string) error {
	fi, err := m.root.Lstat(rel)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		m.did(func() error { return removeIfThere(m.root, rel) })
		return nil
	case err != nil:
		return fmt.Errorf("checklist: moving %s aside: %w", rel, err)
	case fi.IsDir():
		return fmt.Errorf("checklist: %s is a folder, so nothing can be written there", rel)
	}
	to := m.spare(held)
	if err := m.root.Rename(rel, to); err != nil {
		return fmt.Errorf("checklist: moving %s aside: %w", rel, err)
	}
	m.copies = append(m.copies, heldCopy{to, rel})
	m.did(func() error { return m.root.Rename(to, rel) })
	return nil
}

// remember is hold for a file the move writes over. It copies the file, at the
// same permissions, so the name is never empty and what goes back is what was
// there, and takes the room the copy needs before anything is replaced. A file
// that no longer reads as same judged it refuses the move: replacing it would
// leave what it holds in a temporary copy alone.
func (m *moving) remember(rel, held string, same func([]byte) bool) error {
	fi, err := m.root.Lstat(rel)
	if err != nil || !fi.Mode().IsRegular() {
		return m.hold(rel, held)
	}
	data, why := readKept(m.root, rel)
	if why != "" {
		return fmt.Errorf("checklist: %s %s, so it could not be copied before it is replaced", rel, why)
	}
	if !same(data) {
		return &changedError{file: path.Base(rel)}
	}
	to := m.spare(held)
	if err := fsutil.CreateExclusiveIn(m.root, to, data, fi.Mode().Perm()); err != nil {
		return fmt.Errorf("checklist: copying %s before it is replaced: %w", rel, err)
	}
	m.copies = append(m.copies, heldCopy{to, rel})
	m.did(func() error { return m.root.Rename(to, rel) })
	return nil
}

// take moves what is at the old name to the name it is on record under; putBack
// reverses it.
func (m *moving) take() error {
	if _, err := m.root.Lstat(m.takenAs); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("checklist: %s is in the way of what is taken from %s", m.takenAs, path.Base(OldFileRelPath))
	}
	if err := m.root.Rename(OldFileRelPath, m.takenAs); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return &changedError{file: path.Base(OldFileRelPath)}
		}
		return fmt.Errorf("checklist: moving %s aside: %w", OldFileRelPath, err)
	}
	m.did(func() error { return m.putBack(m.takenAs, OldFileRelPath) })
	return nil
}

// putBack renames from back to rel. A file saved at the old name since is newer
// than the one that left it, so it is left as it is. The look and the rename
// are two steps, and a save landing at the old name between them is written
// over: a link would refuse it, but a process killed between that link and the
// unlink would leave the old name a file with two names, which every later
// write refuses until a person clears it.
func (m *moving) putBack(from, rel string) error {
	if rel == OldFileRelPath && present(m.root, rel) {
		return fmt.Errorf("a new file was saved at %s meanwhile", path.Base(rel))
	}
	return m.root.Rename(from, rel)
}

// errStays is takeBack's answer for a name that is not known to be the write's.
var errStays = errors.New("is not known to hold what this change saved there, so it stays as it is")

// takeBack puts rel back as a write found it, was, nil for nothing there. It
// replaces or removes only what reads as put, what the write saved: anything
// else, a file that cannot be judged among it, can be another program's, and
// stays (errStays). A name found free takes was back.
func takeBack(root *os.Root, rel string, put, was []byte) error {
	ours := standing{holds: func(now []byte) bool { return bytes.Equal(now, put) }}
	stays := fmt.Errorf("%s %w", path.Base(rel), errStays)
	if was == nil {
		now, err := ours.look(root, rel)
		switch {
		case err != nil:
			return stays
		case now == nil:
			return nil
		}
		return removeIfThere(root, rel)
	}
	return fsutil.WriteFileAtomicCheckedInRoot(root, rel, was, storePerm, func() error {
		if _, err := ours.look(root, rel); err != nil {
			return stays
		}
		return nil
	})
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

func removeIfThere(root *os.Root, rel string) error {
	if err := root.Remove(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// done drops the temporary copies once the change is written; one that cannot
// be removed now is removed by a later write. The file taken from the old name
// is read once more: what was written to it since the last look stays under its
// kept name, on record and said.
func (m *moving) done() {
	if m == nil {
		return
	}
	for _, c := range m.copies {
		_ = m.root.Remove(c.at)
	}
	if m.took == nil {
		return
	}
	saved := true
	if data, why := readKept(m.root, m.takenAs); why == absent || why == "" && bytes.Equal(data, m.took) {
		_ = m.root.Remove(m.takenAs)
		saved = false
	} else {
		m.beside.Held = append(m.beside.Held, m.takenAs)
	}
	// If updating the record fails at this point, nothing in it changes, and
	// whichever write follows examines the file again.
	r, _, why := loadUntold(m.root)
	if why != "" {
		return
	}
	name := path.Base(m.takenAs)
	files := slices.DeleteFunc(r.Files, func(f keptFile) bool { return !saved && f.Name == name })
	for i := range files {
		if files[i].Name == name {
			files[i].Kind = kindSaved
		}
	}
	_ = storeUntold(m.root, files, r.Older)
}

// refused reverses the move after cause, newest step first, and stops at the
// first that cannot be reversed: every step before it left the entries where
// the reader looks, and reversing further could not be relied on.
func (m *moving) refused(cause error) error {
	for i := len(m.back) - 1; i >= 0; i-- {
		err := step("put-back")
		if err == nil {
			err = m.back[i]()
		}
		if err != nil {
			// The message, and the caller's own telling, name only what the
			// undo has left.
			*m.beside = m.beside.onlyThere(m.root)
			said := ""
			if d := m.beside.Differed(); d != "" {
				said = ". " + strings.TrimSuffix(d, ".")
			}
			return &writtenError{err: fmt.Errorf("%w; the change was not written, and putting the files back failed as well (%v). "+
				"In %s/ now: %s. Every entry is in these files, so move none by hand: give this account write access there, "+
				"on a disk with room, and run the command again%s", cause, err, TierRelPath, m.stands(), said)}
		}
	}
	m.back = nil
	*m.beside = Beside{}
	return fmt.Errorf("%w; every file is as it was", cause)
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
	for _, c := range m.copies {
		say(c.at, "is "+path.Base(c.of)+" as it was")
	}
	for _, rel := range m.aside {
		say(rel, "is a file that could not be read, set aside")
	}
	for _, rel := range m.beside.Files {
		say(rel, "is a copy of a list that differed")
	}
	for _, rel := range m.beside.TipCopies {
		say(rel, "is a copy of the drop tips as they were")
	}
	for _, rel := range m.beside.Held {
		say(rel, "is what an earlier move left behind")
	}
	for _, rel := range m.beside.Earlier {
		say(rel, "is a file an earlier write set aside")
	}
	for _, rel := range m.beside.Records {
		say(rel, "is an earlier record of what was still to be told, which could not be read")
	}
	say(UntoldRelPath, "notes the files kept beside that have yet to be said")
	return strings.Join(at, "; ")
}
