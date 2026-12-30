package sessionlink

import (
	"errors"
	"io"
	"os"
	"regexp"
	"strconv"
	"syscall"
)

// The names in the requests and replies folders. A number is plain: ASCII
// digits, none leading with a zero.
var (
	numberedRe = regexp.MustCompile(`^([1-9][0-9]{0,5})\.json$`)
	// The name fsutil writes under before it moves a file into place.
	writingRe = regexp.MustCompile(`^\.abcd-tmp-[0-9a-f]{16}$`)
)

const (
	lockName   = "lock"
	limitsName = "limits.json"
	// maxEntries bounds a listing: a folder holding more is not read through.
	maxEntries = 4096
)

func fileName(number int) string { return strconv.Itoa(number) + ".json" }

// ErrCrowded is a folder of the link holding more files than are listed.
var ErrCrowded = errors.New("the folder holds too many files")

// The refusals of a file that is not read.
var (
	errNotOrdinary = errors.New("not an ordinary file")
	errLinked      = errors.New("the file has a second link")
	errTooLarge    = errors.New("the file is too large")
	errChanged     = errors.New("the file changed while it was read")
	errUnreadable  = errors.New("the file may not be read")
)

func isRefusedFile(err error) bool {
	for _, refusal := range []error{errNotOrdinary, errLinked, errTooLarge, errChanged, errUnreadable} {
		if errors.Is(err, refusal) {
			return true
		}
	}
	return false
}

// vettedHook runs between a file's judging and its open, readHook between its
// read and the second look. Both are test seams, nil outside tests.
var vettedHook, readHook func(name string)

// listNames is the names in root, or ErrCrowded.
func listNames(root *os.Root) ([]string, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	var names []string
	for {
		entries, err := dir.ReadDir(maxEntries + 1 - len(names))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		if len(names) > maxEntries {
			return nil, ErrCrowded
		}
		if errors.Is(err, io.EOF) {
			return names, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// readFile reads name in root when it is an ordinary file, with one link, of at
// most limit bytes, and is that same file, unchanged, once read. What is not an
// ordinary file is judged before any open, so nothing is read through a link
// and no pipe is waited for; the open does not block either, for a pipe swapped
// in between. An absent name is os.ErrNotExist.
func readFile(root *os.Root, name string, limit int) ([]byte, error) {
	judge := func(fi os.FileInfo) error {
		st, ok := fi.Sys().(*syscall.Stat_t)
		switch {
		case !fi.Mode().IsRegular() || !ok:
			return errNotOrdinary
		case uint64(st.Nlink) != 1:
			return errLinked
		case fi.Size() > int64(limit):
			return errTooLarge
		}
		return nil
	}
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if err := judge(before); err != nil {
		return nil, err
	}
	if vettedHook != nil {
		vettedHook(name)
	}
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	switch {
	case errors.Is(err, os.ErrPermission):
		return nil, errUnreadable
	case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ELOOP):
		return nil, errChanged
	case err != nil:
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(before, opened) {
		return nil, errChanged
	}
	if err := judge(opened); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errTooLarge
	}
	if readHook != nil {
		readHook(name)
	}
	after, err := f.Stat()
	if err != nil {
		return nil, err
	}
	named, err := root.Lstat(name)
	if err != nil || !os.SameFile(opened, named) || int64(len(data)) != after.Size() || !after.ModTime().Equal(opened.ModTime()) {
		return nil, errChanged
	}
	return data, nil
}
