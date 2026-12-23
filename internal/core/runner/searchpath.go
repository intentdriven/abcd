package runner

// searchpath.go is the search path a model-matrix copy is built and checked on.
// A check or a build looks programs up on it, so a folder of the person's own
// checkout, or of a virtual environment the checkout is installed in, would
// test the person's project and not the copy.

import (
	"os"
	"path/filepath"
	"strings"
)

// SearchPathOutside is list, a search path, without every entry at or inside
// checkout and every virtual environment's bin folder, one whose parent holds a
// pyvenv.cfg. A relative entry is kept: it is read against the folder a program
// runs in, which is the copy's.
func SearchPathOutside(list, checkout string) string {
	var kept []string
	for _, d := range filepath.SplitList(list) {
		if !OutsideSearchPath(d, checkout) {
			kept = append(kept, d)
		}
	}
	return strings.Join(kept, string(os.PathListSeparator))
}

// OutsideSearchPath reports whether SearchPathOutside leaves the folder d out,
// read both as it is written and through its links.
func OutsideSearchPath(d, checkout string) bool {
	if !filepath.IsAbs(d) {
		return false
	}
	forms := []string{filepath.Clean(d)}
	if r, err := filepath.EvalSymlinks(d); err == nil {
		forms = append(forms, r)
	}
	var roots []string
	if checkout != "" {
		roots = append(roots, filepath.Clean(checkout))
		if r, err := filepath.EvalSymlinks(checkout); err == nil {
			roots = append(roots, r)
		}
	}
	for _, f := range forms {
		for _, root := range roots {
			if rel, err := filepath.Rel(root, f); err == nil && filepath.IsLocal(rel) {
				return true
			}
		}
		if filepath.Base(f) != "bin" {
			continue
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(f), "pyvenv.cfg")); err == nil {
			return true
		}
	}
	return false
}
