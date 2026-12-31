package fence

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// ownerFile says whose a folder of one wrap is, so what a killed abcd left
// behind can be told from what a live one uses.
const ownerFile = "owner"

// started is when this process began, near enough to tell it from a later one
// that is given its number.
var started = time.Now().UTC()

// drawName is n random characters that are a file name on every volume.
var drawName = func(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz234567"
	b := make([]byte, n)
	rand.Read(b) // never fails (crypto/rand)
	for i, c := range b {
		b[i] = letters[int(c)%len(letters)]
	}
	return string(b)
}

// NewCheckFolder makes the folder of a wrap that belongs to no run, or of one
// whose run keeps none for it: fence/checks/<name> under abcd's home, for this
// account alone. It holds what a run's fence folder would. run is the run it is
// made for, "" for none. The wrap's cleanup removes it.
func NewCheckFolder(home, run string) (string, error) {
	return newFolder(home, fences+"/"+checks, 16, run)
}

// NewTempFolder makes the short folder of one wrap, fence/t/<name> under abcd's
// home, with s in it for the fence's own temporary files and t for the
// launch's, and gives t. Its name is short because a socket's whole path has a
// bound. The wrap's cleanup removes it.
func NewTempFolder(home, run string) (string, error) {
	dir, err := newFolder(home, fences+"/"+temps, 8, run)
	if err != nil {
		return "", err
	}
	for _, n := range []string{fenceTemp, temps} {
		if err := os.Mkdir(filepath.Join(dir, n), 0o700); err != nil {
			return "", errors.Join(err, os.RemoveAll(dir))
		}
	}
	return filepath.Join(dir, temps), nil
}

// NewWorkFolder makes the one directory of a launch that works in none of the
// person's: a judge, a wall proof and a limit probe. It is d in
// fence/d/<name> under abcd's home, beside the folder's owner, so the launch,
// which may write it, is given no part of the shared temporary folder. The
// caller removes its parent once the launch has ended. run is the run it is
// made for, "" for none.
func NewWorkFolder(home, run string) (string, error) {
	dir, err := newFolder(home, fences+"/"+works, 8, run)
	if err != nil {
		return "", err
	}
	in := filepath.Join(dir, works)
	if err := os.Mkdir(in, 0o700); err != nil {
		return "", errors.Join(err, os.RemoveAll(dir))
	}
	return in, nil
}

// fenceTemp is the fence's own temporary folder beside a launch's.
const fenceTemp = "s"

// newFolder makes a new folder in the folder parent of abcd's home, under a
// name nothing has, and writes its owner into it.
func newFolder(home, parent string, length int, run string) (string, error) {
	if !filepath.IsAbs(home) {
		return "", errors.New("fence: the home directory is not an absolute path")
	}
	rel := filepath.ToSlash(abcdhome.Rel(parent))
	if err := fsutil.EnsureRealDirAll(home, rel, abcdhome.DirMode); err != nil {
		return "", err
	}
	in := filepath.Join(home, filepath.FromSlash(rel))
	for range 20 {
		dir := filepath.Join(in, drawName(length))
		// Mkdir fails where the name is taken, a link included, so a folder
		// that was there is never used.
		err := os.Mkdir(dir, 0o700)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		raw, err := json.Marshal(struct {
			Run     string    `json:"run"`
			PID     int       `json:"pid"`
			Started time.Time `json:"started"`
		}{run, os.Getpid(), started})
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, ownerFile), raw, 0o600)
		}
		if err != nil {
			return "", errors.Join(err, os.RemoveAll(dir))
		}
		return dir, nil
	}
	return "", errors.New("fence: no unused name was drawn in " + strings.TrimPrefix(in, home))
}
