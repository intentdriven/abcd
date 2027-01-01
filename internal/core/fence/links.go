package fence

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// linkBound is how many entries LinksOut looks at before it gives up, which
// refuses the launch.
const linkBound = 200000

// LinksOut refuses a policy whose denied folders hold a link that leads where
// the launch may write. A mechanism asks it just before it wraps.
func LinksOut(p Policy) error {
	fold := runtime.GOOS == "darwin" || fsutil.CaseFoldingFS()
	within := func(list []string, at string) bool {
		for _, root := range list {
			if _, in := fsutil.RelWithin(root, at, fold); in {
				return true
			}
		}
		return false
	}
	seen := 0
	for _, denied := range p.WriteDeny {
		err := filepath.WalkDir(denied, func(at string, e fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			if seen++; seen > linkBound {
				return errors.New("there is too much in it to look through")
			}
			if e.Type()&fs.ModeSymlink == 0 || at == denied {
				return nil
			}
			end, err := leadsTo(at)
			if err != nil {
				return err
			}
			if within(p.Write, end) && !within(p.WriteDeny, end) {
				return fmt.Errorf("the link %s leads to %s, which the launch may write, and a denied folder may hold no such link", at, end)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("fence: %s, which the launch may not write: %w", denied, err)
		}
	}
	return nil
}

// leadsTo is where the link at leads, through every further link, whether
// anything is there yet or not.
func leadsTo(at string) (string, error) {
	for range 40 {
		if end, err := filepath.EvalSymlinks(at); err == nil {
			return end, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		// Something on the way is not there. Resolve what is, and follow the
		// next link by hand.
		dir, rest := at, ""
		for {
			fi, err := os.Lstat(dir)
			if err == nil && fi.Mode()&fs.ModeSymlink != 0 {
				target, err := os.Readlink(dir)
				if err != nil {
					return "", err
				}
				if !filepath.IsAbs(target) {
					parent, err := filepath.EvalSymlinks(filepath.Dir(dir))
					if err != nil {
						return "", err
					}
					target = filepath.Join(parent, target)
				}
				at = filepath.Join(target, rest)
				break
			}
			if err == nil {
				real, err := filepath.EvalSymlinks(dir)
				if err != nil {
					return "", err
				}
				return filepath.Join(real, rest), nil
			}
			if !errors.Is(err, fs.ErrNotExist) {
				return "", err
			}
			dir, rest = filepath.Dir(dir), filepath.Join(filepath.Base(dir), rest)
		}
	}
	return "", errors.New("its links lead on without end")
}
