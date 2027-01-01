package credential

import (
	"path/filepath"
	"slices"
	"strings"
)

// PointedFiles are the files under home that the index points abcd at for a
// credential another tool keeps, sorted. A fenced launch is refused each
// (spc-2610161751056096, step 10). An index that cannot be read is an error,
// since what it names could then not be refused; a missing one names none.
func PointedFiles(home string) ([]string, error) {
	idx, err := readIndex(home)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range idx {
		if e.File == "" {
			continue
		}
		rel := strings.TrimPrefix(e.File, "~/")
		if !filepath.IsAbs(rel) {
			rel = filepath.Join(home, rel)
		}
		out = append(out, filepath.Clean(rel))
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}
