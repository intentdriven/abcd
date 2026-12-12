package guard

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// walkMaxHops bounds the links a walk follows, as the kernel's own limit does; a
// chain longer than that is one the kernel refuses (ELOOP), and so does the guard.
const walkMaxHops = 40

// kernelWalk is where the kernel takes the absolute path p, spelled as written and
// never cleaned first: one component at a time from the root, each existing link
// followed (one whose target is not yet made included, since writing through it makes
// that target), and each `..` stepping up from the directory reached so far, not from
// the name spelt before it. The part not yet made is joined as written. false when
// the walk follows more links than the kernel would.
func kernelWalk(p string) (string, bool) {
	hops := 0
	return walkFrom(p, &hops)
}

func walkFrom(p string, hops *int) (string, bool) {
	vol := filepath.VolumeName(p)
	sep := string(filepath.Separator)
	cur := vol + sep
	for _, c := range strings.Split(p[len(vol):], sep) {
		switch c {
		case "", ".":
			continue
		case "..":
			cur = filepath.Dir(cur)
			continue
		}
		next := filepath.Join(cur, c)
		fi, err := os.Lstat(next)
		if err != nil || fi.Mode()&os.ModeSymlink == 0 {
			cur = next
			continue
		}
		target, err := os.Readlink(next)
		if err != nil {
			cur = next
			continue
		}
		if *hops++; *hops > walkMaxHops {
			return "", false
		}
		if !filepath.IsAbs(target) {
			target = cur + sep + target
		}
		var ok bool
		if cur, ok = walkFrom(target, hops); !ok {
			return "", false
		}
	}
	return cur, true
}

// kernelWalkOwn is kernelWalk for a command that acts on the link its operand names:
// every component but the last is walked, and the last joined as written. An operand
// whose last part is "." or ".." is walked whole, since that part names a directory.
func kernelWalkOwn(p string) (string, bool) {
	i := strings.LastIndexByte(p, filepath.Separator)
	if i < 0 {
		return kernelWalk(p)
	}
	base := p[i+1:]
	if base == "" || base == "." || base == ".." {
		return kernelWalk(p)
	}
	dir, ok := kernelWalk(p[:i+1])
	if !ok {
		return "", false
	}
	return filepath.Join(dir, base), true
}

// sameFileNamed reports whether the absolute paths a and b, each already walked as the
// kernel walks it, name one file: the same text (folded where the filesystem folds),
// the same existing file, or, for a file not yet made, the same name in one existing
// directory.
func sameFileNamed(a, b string, fold bool) bool {
	if fsutil.FoldPath(a, fold) == fsutil.FoldPath(b, fold) {
		return true
	}
	fa, erra := os.Stat(a)
	fb, errb := os.Stat(b)
	switch {
	case erra == nil && errb == nil:
		return os.SameFile(fa, fb)
	case erra == nil || errb == nil:
		return false
	}
	na, nb := filepath.Base(a), filepath.Base(b)
	if na != nb && !(fold && strings.EqualFold(na, nb)) {
		return false
	}
	da, erra := os.Stat(filepath.Dir(a))
	db, errb := os.Stat(filepath.Dir(b))
	return erra == nil && errb == nil && os.SameFile(da, db)
}
