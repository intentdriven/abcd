package interview

// fenced.go is a turn of an interview behind the fence
// (spc-2610161751056096, step 10). A fenced role is refused the checkout's
// local tier, where an unfenced turn's files lie, so each fenced turn's brief,
// its copy of the planning brief and its receipt are in turn/ of a folder made
// for that one start. What the turn left is kept in the local tier afterwards,
// and only a plain file with one name is read out of turn/.

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	fencing "github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// privateNames is the list of private names a fenced role is never to read.
const privateNames = localTierRel + "/private-names.txt"

// refuseLinkedPrivateNames refuses a fenced interview where a checkout's list
// of private names has a second name, the checkout's own or the main one's: the
// fence refuses the list by its path, and the other name would not be.
func refuseLinkedPrivateNames(repo string) error {
	roots := []string{repo}
	if main, linked := gitutil.LinkedWorktree(repo); linked {
		roots = append(roots, main)
	}
	for _, root := range roots {
		at := filepath.Join(root, filepath.FromSlash(privateNames))
		fi, err := os.Lstat(at)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			return fmt.Errorf("interview: %s could not be examined, so no fenced interview starts: %w", fsutil.RedactHome(at), err)
		case fi.Mode().IsRegular() && !oneName(fi):
			return fmt.Errorf("interview: %s has a second hard link, which a fence would not refuse; remove the other name, then run the interview again",
				fsutil.RedactHome(at))
		}
	}
	return nil
}

// oneName reports whether the file has no second hard link.
func oneName(fi os.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Nlink == 1
}

// fencedTurn is one fenced turn's folder.
type fencedTurn struct {
	// folder is the launch's own and dir the turn/ in it.
	folder, dir string
	root        *os.Root
	// broken is why what the turn left is not to be believed.
	broken error
}

// newFencedTurn makes the folder of one fenced turn of run.
func newFencedTurn(run string) (*fencedTurn, error) {
	home, err := gitutil.AccountHome()
	if err != nil {
		return nil, fmt.Errorf("interview: the account's home cannot be told, so the turn cannot be fenced: %w", err)
	}
	folder, err := fencing.NewCheckFolder(home, run)
	if err != nil {
		return nil, err
	}
	t := &fencedTurn{folder: folder, dir: filepath.Join(folder, "turn")}
	if err := os.Mkdir(t.dir, 0o700); err != nil {
		return nil, errors.Join(err, fencing.RemoveAll(folder))
	}
	if t.root, err = os.OpenRoot(t.dir); err != nil {
		return nil, errors.Join(err, fencing.RemoveAll(folder))
	}
	return t, nil
}

// remove takes the folder away, where the fence's cleanup has not.
func (t *fencedTurn) remove() error {
	_ = t.root.Close()
	return fencing.RemoveAll(t.folder)
}

// files is what the runner is handed for the turn: the brief and the receipt
// in turn/, and the act that keeps the receipt at kept in the local tier once
// the harness has ended.
func (t *fencedTurn) files(brief, receipt string, keepIn *os.Root) *runner.TurnFiles {
	return &runner.TurnFiles{
		Folder:  t.folder,
		Brief:   filepath.Join(t.dir, brief),
		Receipt: filepath.Join(t.dir, receipt),
		Ended: func() error {
			t.broken = t.keep(receipt, keepIn)
			return t.broken
		},
	}
}

// receiptLooked runs between the look at a receipt and its opening; a test
// sets it to change the file there.
var receiptLooked = func() {}

// read gives the bytes of the receipt looked at, judged on the file it opens:
// a process that outlived the turn may have changed it since the look.
func (t *fencedTurn) read(receipt string, looked fs.FileInfo) ([]byte, error) {
	receiptLooked()
	f, err := t.root.OpenFile(receipt, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(looked, opened) || !opened.Mode().IsRegular() || !oneName(opened) {
		return nil, errors.New("it was changed to a link, a file with a second name or no plain file as it was read")
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxReceiptBytes+1))
	if err == nil && len(data) > MaxReceiptBytes {
		err = errors.New("it is longer than a receipt may be")
	}
	return data, err
}

// keep writes the turn's receipt into keepIn. A turn/ that is no longer the
// folder abcd made, or a receipt that is a link, has a second name or is no
// plain file, is kept nowhere and ends the interview. A turn that wrote none
// leaves none.
func (t *fencedTurn) keep(receipt string, keepIn *os.Root) error {
	at, err := os.Lstat(t.dir)
	if err != nil || !at.IsDir() {
		return errors.New("interview: the turn's folder was replaced while the turn ran, so nothing in it is read")
	}
	opened, err := t.root.Stat(".")
	if err != nil || !os.SameFile(at, opened) {
		return errors.New("interview: the turn's folder was replaced while the turn ran, so nothing in it is read")
	}
	fi, err := t.root.Lstat(receipt)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("interview: the turn's receipt cannot be examined: %w", err)
	case !fi.Mode().IsRegular() || !oneName(fi):
		return errors.New("interview: the turn's receipt is a link, has a second name or is no plain file, so it is not read")
	}
	data, err := t.read(receipt, fi)
	if err != nil {
		return fmt.Errorf("interview: the turn's receipt was not read: %w", err)
	}
	if err := fsutil.CreateExclusiveIn(keepIn, receipt, data, 0o600); err != nil {
		return fmt.Errorf("interview: the turn's receipt was not kept: %w", err)
	}
	return nil
}
