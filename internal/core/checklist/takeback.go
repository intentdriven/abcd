package checklist

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// takeback.go — undoing the move of the list off the old name. A change that is
// refused leaves every file as it was, so each step of the move records how to
// reverse it, and a failure reverses them. The move still writes the list
// before any file leaves its name, so a process killed part way, which undoes
// nothing, keeps every entry where the reader looks.

// The names the move holds a file under until the change is written. They carry
// the atomic writer's temp prefix, so a later write removes one left behind.
const (
	heldOld    = TierRelPath + "/" + tempPrefix + "held-checklist"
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
}

func (m *moving) did(undo func() error) { m.back = append(m.back, undo) }

// hold moves rel out of the way under held, and puts it back with a rename,
// which needs no room on the disk. Where nothing is at rel, what is written
// there later is removed.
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
	if err := m.root.Rename(rel, held); err != nil {
		return fmt.Errorf("checklist: moving %s aside: %w", rel, err)
	}
	m.did(func() error {
		// A file saved at the old name since it was taken is newer than the
		// one held, so it is left as it is.
		if rel == OldFileRelPath && present(m.root, rel) {
			return fmt.Errorf("a new file was saved at %s meanwhile", path.Base(rel))
		}
		return m.root.Rename(held, rel)
	})
	return nil
}

// remember is hold for a file the move writes over. It copies the file to held,
// at the same permissions, so the name is never empty and what goes back is
// what was there, and takes the room the copy needs before anything is
// replaced.
func (m *moving) remember(rel, held string) error {
	fi, err := m.root.Lstat(rel)
	if err != nil || !fi.Mode().IsRegular() {
		return m.hold(rel, held)
	}
	data, why := readKept(m.root, rel)
	if why != "" {
		return fmt.Errorf("checklist: %s %s, so it could not be copied before it is replaced", rel, why)
	}
	err = removeIfThere(m.root, held)
	if err == nil {
		err = fsutil.CreateExclusiveIn(m.root, held, data, fi.Mode().Perm())
	}
	if err != nil {
		return fmt.Errorf("checklist: copying %s before it is replaced: %w", rel, err)
	}
	m.did(func() error { return m.root.Rename(held, rel) })
	return nil
}

func removeIfThere(root *os.Root, rel string) error {
	if err := root.Remove(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// done drops the held files once the change is written. One that cannot be
// removed now is removed by a later write.
func (m *moving) done() {
	if m == nil {
		return
	}
	for _, rel := range []string{heldOld, heldLive, heldMirror, heldTips} {
		_ = m.root.Remove(rel)
	}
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
	say := func(rel, what string) {
		if _, err := m.root.Lstat(rel); err == nil {
			at = append(at, path.Base(rel)+" "+what)
		}
	}
	say(FileRelPath, "holds the list")
	switch {
	case isDir(m.root, OldFileRelPath):
		say(OldFileRelPath, "is the folder that keeps an earlier abcd off the list")
	case present(m.root, OldFileRelPath):
		say(OldFileRelPath, "holds the list as an earlier abcd reads it")
	default:
		at = append(at, "nothing at "+path.Base(OldFileRelPath)+", where an earlier abcd could write until the next write")
	}
	say(LastGoodRelPath, "is the last good copy")
	say(DroppedHeadsRelPath, "holds the drop tips")
	say(heldOld, "is "+path.Base(OldFileRelPath)+" as it was")
	say(heldLive, "is "+path.Base(FileRelPath)+" as it was")
	say(heldMirror, "is "+path.Base(LastGoodRelPath)+" as it was")
	say(heldTips, "is "+path.Base(DroppedHeadsRelPath)+" as it was")
	for _, rel := range m.aside {
		say(rel, "is a file that could not be read, set aside")
	}
	for _, rel := range m.beside.Files {
		say(rel, "is a copy of a list that differed")
	}
	for _, rel := range m.beside.TipCopies {
		say(rel, "is a copy of the drop tips as they were")
	}
	say(UntoldRelPath, "records the entries still to be told of")
	return strings.Join(at, "; ")
}
