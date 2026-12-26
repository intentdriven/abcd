package guard

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// homepath.go reads a delete's target against where the home folder stands.
// An entry that names the home names it as `~` and `$HOME`; an absolute path
// that names the same folder, or one that holds it, is read once more in the
// `~` form and compared with the same list (argValueMatches). It is read as
// text alone: no link in the target is followed, so a link to the home
// elsewhere and a second path to the same disk are not read.

// homeSpelling is one absolute path the home folder stands at, as its
// components, spelled as FoldPath spells them where the file system folds.
type homeSpelling struct {
	parts []string
	fold  bool
}

// homeSpellings is every path the home stands at: the account's home as given
// and where it leads, and, in a walled stage, the stage's home likewise. An
// empty or relative home names none.
func homeSpellings(f *Files) []homeSpelling {
	fold := approveFoldsCase()
	var out []homeSpelling
	var seen []string
	for _, home := range []string{f.home, f.stageHome} {
		if !filepath.IsAbs(home) {
			continue
		}
		for _, p := range []string{filepath.Clean(home), fsutil.RealExistingPath(home)} {
			key := fsutil.FoldPath(filepath.ToSlash(p), fold)
			if slices.Contains(seen, key) {
				continue
			}
			seen = append(seen, key)
			out = append(out, homeSpelling{parts: pathParts(key), fold: fold})
		}
	}
	return out
}

// pathParts is a slash path's components, none for the root.
func pathParts(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

// homeForm is p, an absolute path with its redundant separators taken out,
// written as the `~` path it names: the components up to the home's depth are
// each the home's, or a glob that can match it, and what follows the home is
// written after `~/`. A path that ends above the home holds it, and reads as
// `~` itself. A trailing slash is kept. ok is false for any other path.
func (h homeSpelling) homeForm(p string) (form string, ok bool) {
	if !strings.HasPrefix(p, "/") {
		return "", false
	}
	tally(len(p))
	parts := pathParts(p)
	for i, want := range h.parts {
		if i == len(parts) {
			break
		}
		got := fsutil.FoldPath(parts[i], h.fold)
		if got != want && !(strings.ContainsAny(got, "*?[") && globMatches(got, want)) {
			return "", false
		}
	}
	form = "~"
	if len(parts) > len(h.parts) {
		form += "/" + strings.Join(parts[len(h.parts):], "/")
	}
	if strings.HasSuffix(p, "/") {
		form += "/"
	}
	return form, true
}

// namesTheHome reports whether an entry's operand words name the home.
func namesTheHome(values []string) bool {
	return slices.Contains(values, "~")
}

// written is p as its entry wrote it, without the home read into it
// (withHomes), which is what two registries are compared by.
func (p Pattern) written() Pattern {
	p.homes = nil
	return p
}

// withHomes is r with each entry that names the home told where it stands, so
// its matcher reads the home's own path as `~`. r's entries are not written
// to.
func (r Registry) withHomes(f *Files) Registry {
	if f == nil {
		return r
	}
	var homes []homeSpelling
	entries := make(map[string]Entry, len(r.Entries))
	for id, e := range r.Entries {
		if namesTheHome(e.Pattern.ArgValues) {
			if homes == nil {
				homes = homeSpellings(f)
			}
			e.Pattern.homes = homes
		}
		entries[id] = e
	}
	r.Entries = entries
	return r
}
