package writewall

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Protection is what a wall refuses, every path resolved as far as it exists.
type Protection struct {
	// Personal are folders nothing may be written below, but for Open.
	Personal []string
	// Open are the checkout and git folders let through inside Personal.
	Open []string
	// Folders are refused whole and Files one file each, also inside Open.
	Folders []string
	Files   []string
	// Labs are lab stores, of which only the records of approved runs and the
	// folders on the way to them are refused (labPatterns).
	Labs []string
	// Anchors are the folders and links above a protected path: none may be
	// removed or renamed, which would move the path out from under its rule.
	Anchors []string
}

// Protect builds the Protection of r.
//
// A listed path that is a link, or lies below one, is refused both as the link
// and as what it leads to, but where it leads to a device, or a folder's leads
// to one holding a home: the link alone is refused then. A path not there yet
// is refused as it would be made.
func Protect(r Request) Protection {
	var p Protection
	anchors := map[string]bool{}
	above := func(path string) {
		for d := filepath.Dir(path); d != filepath.Dir(d); d = filepath.Dir(d) {
			anchors[d] = true
		}
	}
	homes := bothSpellings(r.Homes)
	for _, l := range protectedList(r) {
		var dest *[]string
		switch l.Kind {
		case File:
			dest = &p.Files
		case Folder:
			dest = &p.Folders
		case Lab:
			dest = &p.Labs
		default:
			dest = &p.Personal
		}
		end, links := follow(l.Path)
		switch {
		case device(end):
		case leadsToAHome(l, end, homes):
			r.note(false, leftOff, l.Path)
		default:
			*dest = append(*dest, end)
			above(end)
		}
		for _, k := range links {
			switch {
			case k.last && l.Kind == Lab:
				p.Files = append(p.Files, k.path)
			case k.last:
				*dest = append(*dest, k.path)
			default:
				anchors[k.path] = true
			}
			above(k.path)
		}
	}
	for _, c := range slices.Concat([]string{r.Checkout}, r.GitFolders, r.Also) {
		if c == "" || !filepath.IsAbs(c) {
			continue
		}
		end, _ := follow(c)
		for _, folder := range p.Personal {
			if !strings.EqualFold(end, folder) && within(end, folder) {
				p.Open = append(p.Open, end)
				break
			}
		}
	}
	for d := range anchors {
		p.Anchors = append(p.Anchors, d)
	}
	for _, s := range []*[]string{&p.Personal, &p.Open, &p.Folders, &p.Files, &p.Labs, &p.Anchors} {
		slices.Sort(*s)
		*s = slices.Compact(*s)
	}
	return p
}

// bothSpellings are homes each as given and as it resolves.
func bothSpellings(homes []string) []string {
	var out []string
	for _, h := range distinct(homes...) {
		end, _ := follow(h)
		out = append(out, h, end)
	}
	return out
}

// leadsToAHome reports whether l is a folder that resolves to end, one holding
// a home: refusing that would refuse the home whole, so it is left off.
func leadsToAHome(l Listed, end string, homes []string) bool {
	return l.Kind != File && holdsAHome(end, homes)
}

// within reports whether path is folder or lies below it, in either letter
// case, as the usual macOS volume holds names.
func within(path, folder string) bool {
	// The root of the disk ends in the separator already, and holds everything.
	if folder == string(filepath.Separator) {
		return filepath.IsAbs(path)
	}
	if len(path) < len(folder) || !strings.EqualFold(path[:len(folder)], folder) {
		return false
	}
	return len(path) == len(folder) || path[len(folder)] == filepath.Separator
}

// metLink is a link follow went through; last when it is the path's own entry
// rather than a folder on the way to it.
type metLink struct {
	path string
	last bool
}

// maxLinks bounds a chain of links, as the system's own lookup does.
const maxLinks = 40

// follow walks path one name at a time and returns where it leads, with the
// links met. What is not there is kept as spelt below the last thing that is.
// A `..`, in path or in a link's target, is taken as the walk meets it, never by
// spelling, since after a link it names the parent of what that one leads to.
func follow(path string) (string, []metLink) {
	sep := string(filepath.Separator)
	parts := names(path)
	at := sep
	var links []metLink
	for i := 0; i < len(parts); i++ {
		if parts[i] == ".." {
			// at holds no link, so its parent is the folder `..` names.
			at = filepath.Dir(at)
			continue
		}
		next := filepath.Join(at, parts[i])
		info, err := os.Lstat(next)
		// What is not there is walked as the folder it would be made as, so
		// that a link met after a later `..` is still followed.
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			at = next
			continue
		}
		to, err := os.Readlink(next)
		if err != nil || len(links) >= maxLinks {
			return filepath.Join(append([]string{next}, parts[i+1:]...)...), links
		}
		links = append(links, metLink{path: next, last: i == len(parts)-1})
		if filepath.IsAbs(to) {
			at = sep
		}
		parts, i = append(names(to), parts[i+1:]...), -1
	}
	return at, links
}

// names are the names of path in order, `..` among them.
func names(path string) []string {
	return slices.DeleteFunc(strings.Split(path, string(filepath.Separator)), func(n string) bool { return n == "" || n == "." })
}
