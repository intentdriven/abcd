package srt

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/needs"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// entryBound is how many entries of the package and its dependencies are looked
// at before the runtime is refused.
const entryBound = 50000

// ownerOf is the owner of the file fi describes. A variable because a second
// account is not something a test can make.
var ownerOf = func(_ string, fi os.FileInfo) (uint32, error) { return fsutil.InfoOwnerUID(fi) }

// look is one judging of all that a fence is raised with: what is refused, a
// sum of every file seen, and the other accounts that own one.
type look struct {
	rule             needs.Rule
	guards, writable []string
	sum              hash.Hash
	owners           []fence.Owner
	owned            map[uint32]bool
	entries          int
}

// newLook judges against the repository's folders and every folder a launch may
// write: a.Writable and launch, the write list of the launch asked about.
func (a *Adapter) newLook(launch []string) (*look, error) {
	l := &look{rule: needs.Rule{Guards: a.Guards}, sum: sha256.New(), owned: map[uint32]bool{}}
	for _, g := range a.Guards {
		if g == "" {
			continue
		}
		forms, err := tools.GuardForms(g)
		if err != nil {
			return nil, fmt.Errorf("the repository's folders could not be examined: %w", err)
		}
		l.guards = append(l.guards, forms...)
	}
	for _, list := range [][]string{a.Writable, launch} {
		for _, p := range list {
			if p != "" {
				l.writable = append(l.writable, filepath.Clean(p), realPath(p))
			}
		}
	}
	return l, nil
}

// realPath is where p lies, through every link on the part of it that is there.
func realPath(p string) string {
	dir, rest := filepath.Clean(p), ""
	for {
		if at, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(at, rest)
		}
		if dir == filepath.Dir(dir) {
			return filepath.Clean(p)
		}
		dir, rest = filepath.Dir(dir), filepath.Join(filepath.Base(dir), rest)
	}
}

// outOfReach refuses at where a launch may write it or, for a folder, anything
// in it.
func (l *look) outOfReach(at string, folder bool) error {
	bad := within(l.writable, at)
	for _, w := range l.writable {
		bad = bad || folder && within([]string{at}, w)
	}
	if bad {
		return fmt.Errorf("%s, which is run outside the fence, lies in or around a folder a launch may write, so it is never run", at)
	}
	return nil
}

// program holds the program called name, admitted as resolved, away from what a
// launch may write: the file, and every link PATH reaches it through.
func (l *look) program(name, resolved string) error {
	at := []string{resolved}
	if found, err := exec.LookPath(name); err == nil {
		route, err := tools.Walk(found)
		if err != nil {
			return fmt.Errorf("%s could not be examined before it is run: %w", found, err)
		}
		at = append(append(at, route.Links...), route.Real)
	}
	for _, p := range at {
		if err := l.outOfReach(p, false); err != nil {
			return err
		}
	}
	fi, err := os.Stat(resolved)
	if err != nil {
		return fmt.Errorf("%s could not be examined before it is run: %w", resolved, err)
	}
	l.note(resolved, fi)
	return nil
}

// note adds one entry to the sum and its owner to the list. A folder's times
// change with what is put beside what is loaded, so they are not summed.
func (l *look) note(at string, fi os.FileInfo) {
	fmt.Fprintf(l.sum, "%q %v", at, fi.Mode())
	if !fi.IsDir() {
		var ino uint64
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			ino = uint64(st.Ino)
		}
		fmt.Fprintf(l.sum, " %d %d %d", fi.Size(), fi.ModTime().UnixNano(), ino)
	}
	fmt.Fprintln(l.sum)

	uid, err := ownerOf(at, fi)
	if err != nil || uid == 0 || uid == uint32(os.Getuid()) || l.owned[uid] {
		return
	}
	l.owned[uid] = true
	number := strconv.FormatUint(uint64(uid), 10)
	account := "uid " + number
	if u, err := user.LookupId(number); err == nil {
		account = u.Username
	}
	l.owners = append(l.owners, fence.Owner{Account: account, Path: at})
}

// trees looks at every entry of each folder of roots, and of each folder a link
// in one of them leads to: nothing there is another's to write, lies in the
// repository or is a launch's to write.
func (l *look) trees(roots []string) error {
	seen := map[string]bool{}
	for i := 0; i < len(roots); i++ {
		root, err := filepath.EvalSymlinks(roots[i])
		if err != nil {
			return partRefused(roots[i], err)
		}
		if seen[root] {
			continue
		}
		seen[root] = true
		if err := l.outOfReach(root, true); err != nil {
			return err
		}
		err = filepath.WalkDir(root, func(at string, e fs.DirEntry, err error) error {
			if err != nil {
				return partRefused(at, err)
			}
			if l.entries++; l.entries > entryBound {
				return errors.New("the runtime's package holds more than is looked through")
			}
			fi, err := e.Info()
			if err != nil {
				return partRefused(at, err)
			}
			if fi.Mode()&fs.ModeSymlink == 0 {
				switch {
				case l.rule.OthersCanWrite(fi):
					return partRefused(at, &needs.Refusal{Kind: needs.Writable, Path: at})
				case l.inRepository(at):
					return partRefused(at, &needs.Refusal{Kind: needs.Inside, Path: at})
				}
				l.note(at, fi)
				return nil
			}
			end, err := l.rule.Admit(at)
			if err != nil {
				return partRefused(at, err)
			}
			there, err := os.Stat(end)
			if err != nil {
				return partRefused(at, err)
			}
			l.note(at, fi)
			fmt.Fprintf(l.sum, "-> %q\n", end)
			if there.IsDir() {
				roots = append(roots, end)
				return nil
			}
			l.note(end, there)
			return l.outOfReach(end, false)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (l *look) inRepository(at string) bool {
	fold := runtime.GOOS == "darwin" || fsutil.CaseFoldingFS()
	for _, g := range l.guards {
		if fsutil.PathWithin(at, g, fold) {
			return true
		}
	}
	return false
}

func (l *look) summed() string { return hex.EncodeToString(l.sum.Sum(nil)) }

// partRefused says why part of the package is never run.
func partRefused(part string, err error) error {
	var r *needs.Refusal
	why := "cannot be examined"
	if errors.As(err, &r) {
		switch r.Kind {
		case needs.Writable:
			why = "is one group or other can write, or lies in such a folder"
		case needs.Inside:
			why = "lies inside the repository"
		case needs.Unresolved, needs.Unreachable:
			why = "is not there"
		}
	}
	return fmt.Errorf("%s, a part of the runtime's package, %s, so it is never run", part, why)
}
