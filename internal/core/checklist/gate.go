package checklist

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"syscall"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// gate.go — every change the package makes to a name passes here, and
// gate_test.go fails a file that changes one past it. An operation that can
// take something away is told what the write expects at the name (want), looks
// immediately before it acts, and leaves anything else where it is. A save that
// lands between that look and the act is the one thing no operation here can
// see. Each one runs the step hook first, so a test can stop or fill a name
// before any change.
//
// Outside the gate, and named by that test, are the clearing of temporary files
// abcd left, the probe of how the volume compares names, and the lock.

// step runs before each change a write makes on disk, so a test can stop a
// write there as a kill, a full disk or a refused permission would.
var step = func(root, name string) error { return nil }

// want is what a write expects at a name it is about to change. The zero value
// is nothing there.
type want struct {
	// holds passes a file the reader's gate takes that reads so.
	holds func([]byte) bool
	// file is that very file, not written to since; moved is that file
	// whatever it now holds, for a rename that only takes it back.
	file, moved fs.FileInfo
	// folder is a folder.
	folder bool
	// and is what else must still be so for the change to lose nothing: the
	// other places that are to hold what it takes away (while).
	and []func() error
}

// while is w, allowed only as long as still passes as well.
func (w want) while(still func() error) want {
	w.and = append(slices.Clip(w.and), still)
	return w
}

// holding is a file of exactly these bytes; nil is nothing.
func holding(data []byte) want {
	if data == nil {
		return want{}
	}
	return want{holds: func(now []byte) bool { return bytes.Equal(now, data) }}
}

// listing is a file that reads as the list c.
func listing(c Checklist) want { return want{holds: listIs(c)} }

// asJudged is s as the write judged it: the list it read, the very file it could
// not use, or nothing.
func asJudged(s source) want {
	if s.read() {
		return listing(s.list)
	}
	return want{file: s.seen}
}

// unchanged says a and b are one file, not written to in between.
func unchanged(a, b fs.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

// look is the last look at rel. Nothing there is nil and no error, since no
// change takes anything from a free name. Anything w does not allow was not
// put there by this write nor judged by it, and is changedError; where the look
// or the read did not go through, that error says so (unlookedAt). data is what
// a w that reads the file found.
func look(root *os.Root, rel string, w want) (data []byte, fi fs.FileInfo, err error) {
	data, fi, err = lookAt(root, rel, w)
	if err != nil || fi == nil {
		return data, fi, err
	}
	for _, still := range w.and {
		if err := still(); err != nil {
			return nil, nil, err
		}
	}
	return data, fi, nil
}

// lookAt is look's answer about rel itself.
func lookAt(root *os.Root, rel string, w want) (data []byte, fi fs.FileInfo, err error) {
	fi, err = lookKept(root, rel)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil, nil
	case err != nil:
		return nil, nil, unlookedAt(rel)
	case w.holds != nil:
		data, why := readKept(root, rel)
		if failedRead(why) {
			return nil, nil, unlookedAt(rel)
		}
		if why == "" && w.holds(data) {
			return data, fi, nil
		}
	case w.file != nil:
		if unchanged(w.file, fi) {
			return nil, fi, nil
		}
	case w.moved != nil:
		if os.SameFile(w.moved, fi) {
			return nil, fi, nil
		}
	case w.folder:
		if fi.IsDir() {
			return nil, fi, nil
		}
	}
	return nil, nil, changedAt(rel)
}

func changedAt(rel string) error { return &changedError{file: path.Base(rel)} }

// unlookedAt is changedAt's counterpart for a look or a read that did not go
// through: nothing is known of what is at rel, so nothing is said of it.
func unlookedAt(rel string) error { return &changedError{file: path.Base(rel), unlooked: true} }

// isUnlooked says err is of a look or a read that did not go through.
func isUnlooked(err error) bool {
	var changed *changedError
	return errors.As(err, &changed) && changed.unlooked
}

// failedRead says why, a clause of readKept's, is of a read that did not go
// through, not of what the file holds.
func failedRead(why string) bool {
	return why == clauseUnread || why == clauseSwapped || why == clauseDenied
}

// stillOne says the two names hold one file.
func stillOne(root *os.Root, a, b string) error {
	var found [2]fs.FileInfo
	for i, rel := range []string{a, b} {
		fi, err := lookKept(root, rel)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return changedAt(rel)
		case err != nil:
			return unlookedAt(rel)
		}
		found[i] = fi
	}
	if !os.SameFile(found[0], found[1]) {
		return changedAt(a)
	}
	return nil
}

// holds says each of files still reads as these bytes.
func holds(root *os.Root, files ...redundant) error {
	for _, f := range files {
		data, why := readKept(root, f.rel)
		if failedRead(why) {
			return unlookedAt(f.rel)
		}
		if why != "" || !bytes.Equal(data, f.data) {
			return changedAt(f.rel)
		}
	}
	return nil
}

// relies is what b's write counts on while it replaces other files.
func (b *Beside) relies(root *os.Root) func() error {
	return func() error { return holds(root, b.relied...) }
}

// madeFromError is a list a way back leaves holding the change, because a file
// it was made from has been written over and no other holds what it held.
type madeFromError struct{ list, from string }

func (e *madeFromError) Error() string {
	return fmt.Sprintf("%s keeps this change, because %s, which it was made from, has been written over since", e.list, e.from)
}

func (e *madeFromError) Is(target error) bool { return target == errStays }

// madeFrom is the condition for taking off list what a write put there: every
// list the write read is still, as it was read, in one of the three files a
// read takes entries from. A kept copy is none of them. back is what the way
// back puts at list, nil where it puts nothing.
func madeFrom(root *os.Root, list string, read []source, back []byte) func() error {
	return func() error {
		for _, s := range read {
			if !s.read() || s.rel == list || back != nil && listIs(s.list)(back) {
				continue
			}
			var failed error
			found := slices.ContainsFunc([]string{OldFileRelPath, FileRelPath, LastGoodRelPath}, func(at string) bool {
				if at == list {
					return false
				}
				_, fi, err := look(root, at, listing(s.list))
				if isUnlooked(err) {
					failed = err
				}
				return err == nil && fi != nil
			})
			switch {
			case found:
			case failed != nil:
				return failed
			default:
				return &madeFromError{path.Base(list), path.Base(s.rel)}
			}
		}
		return nil
	}
}

// withCommits is the read lists that carry a drop's commit inside an item.
func withCommits(read []source) []source {
	var out []source
	for _, s := range read {
		if s.read() && slices.ContainsFunc(s.list.Items, func(it Item) bool { return len(it.DroppedHeads) > 0 }) {
			out = append(out, s)
		}
	}
	return out
}

// somewhere says one of the list's own files, or the old name as the move took
// it, holds these bytes, so a copy of them is not the last.
func somewhere(root *os.Root, data []byte, taken string) func(string) func() error {
	return func(copy string) func() error {
		return func() error {
			var failed error
			for _, rel := range []string{FileRelPath, LastGoodRelPath, OldFileRelPath, DroppedHeadsRelPath, taken} {
				if rel == "" {
					continue
				}
				err := holds(root, redundant{rel: rel, data: data})
				if err == nil {
					return nil
				}
				if isUnlooked(err) {
					failed = err
				}
			}
			if failed != nil {
				return failed
			}
			return changedAt(copy)
		}
	}
}

// put writes data at rel over what w allows, or over nothing. The look is taken
// once the new file is on the disk and only the rename is left; was is what it
// read.
func put(root *os.Root, at, rel string, data []byte, w want) (was []byte, err error) {
	if err := step(root.Name(), at); err != nil {
		return nil, err
	}
	err = fsutil.WriteFileAtomicCheckedInRoot(root, rel, data, storePerm, func() error {
		was, _, err = look(root, rel, w)
		return err
	})
	switch {
	case errors.Is(err, ErrChanged):
		return nil, err
	case err != nil:
		return nil, fmt.Errorf("checklist: writing %s: %w", rel, err)
	}
	return was, nil
}

// create makes rel a new file of data, and refuses a name already there.
func create(root *os.Root, at, rel string, data []byte, perm os.FileMode) error {
	if err := step(root.Name(), at); err != nil {
		return err
	}
	return fsutil.CreateExclusiveIn(root, rel, data, perm)
}

// mkdir makes the folder rel, and refuses a name already there.
func mkdir(root *os.Root, at, rel string) error {
	if err := step(root.Name(), at); err != nil {
		return err
	}
	return root.Mkdir(rel, 0o700)
}

// linkIn gives a file a second name inside root, held as a var so a test can
// stand in a volume that has no hard links.
var linkIn = (*os.Root).Link

// mustBe says there is a file at rel and it is as w says.
func mustBe(root *os.Root, rel string, w want) error {
	_, fi, err := look(root, rel, w)
	if err == nil && fi == nil {
		return changedAt(rel)
	}
	return err
}

// link gives the file at from, which must be as w says, the second name to. It
// refuses a name already there.
func link(root *os.Root, at, from, to string, w want) error {
	if err := step(root.Name(), at); err != nil {
		return err
	}
	if err := mustBe(root, from, w); err != nil {
		return err
	}
	return linkIn(root, from, to)
}

// rename moves the file at from, which must be as w says, to the name to, where
// there must be nothing, or what over allows.
func rename(root *os.Root, at, from, to string, w, over want) error {
	if err := step(root.Name(), at); err != nil {
		return err
	}
	if err := mustBe(root, from, w); err != nil {
		return err
	}
	if _, _, err := look(root, to, over); err != nil {
		return err
	}
	return root.Rename(from, to)
}

// remove takes away what is at rel, which must be as w says. A free name is
// done already. A folder goes only while it is empty.
func remove(root *os.Root, at, rel string, w want) error {
	if err := step(root.Name(), at); err != nil {
		return err
	}
	if _, fi, err := look(root, rel, w); err != nil || fi == nil {
		return err
	}
	switch err := root.Remove(rel); {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case w.folder && errors.Is(err, syscall.ENOTEMPTY):
		return changedAt(rel)
	default:
		return err
	}
}
