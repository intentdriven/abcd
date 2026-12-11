package oracle

import (
	"slices"
	"strconv"
	"unicode"
)

// NewestFirst orders a service's listed model ids newest first, for the
// setup's short list (the Connect lab, requirement F). Where the list gives a
// created time (created, beside ids; 0 for none) the times decide, an id
// with none after every id with one. Where it gives none, the version
// numbers in the names decide, compared number by number ("gemini-3-pro"
// before "gemini-2.5-flash"), an id with no number after every id with one.
// Ties keep the service's own order. ids is not changed.
func NewestFirst(ids []string, created []int64) []string {
	type entry struct {
		id      string
		at      int64
		version []int
	}
	es := make([]entry, len(ids))
	dated := false
	for i, id := range ids {
		es[i] = entry{id: id, version: versionNumbers(id)}
		if i < len(created) && created[i] > 0 {
			es[i].at = created[i]
			dated = true
		}
	}
	slices.SortStableFunc(es, func(a, b entry) int {
		if dated {
			return compareDesc(a.at, b.at)
		}
		return compareVersionsDesc(a.version, b.version)
	})
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.id
	}
	return out
}

// compareDesc orders larger first.
func compareDesc(a, b int64) int {
	switch {
	case a > b:
		return -1
	case a < b:
		return 1
	}
	return 0
}

// compareVersionsDesc orders the larger version first, number by number; a
// name with no number sorts after one with any, and a version that runs out
// first is the smaller (2.5 before 2).
func compareVersionsDesc(a, b []int) int {
	switch {
	case len(a) == 0 && len(b) == 0:
		return 0
	case len(a) == 0:
		return 1
	case len(b) == 0:
		return -1
	}
	for i := 0; i < len(a) && i < len(b); i++ {
		if c := compareDesc(int64(a[i]), int64(b[i])); c != 0 {
			return c
		}
	}
	return compareDesc(int64(len(a)), int64(len(b)))
}

// versionNumbers is every run of digits in id, in order, each at most nine
// digits long (a longer run is cut to its first nine).
func versionNumbers(id string) []int {
	var out []int
	run := ""
	flush := func() {
		if run == "" {
			return
		}
		if len(run) > 9 {
			run = run[:9]
		}
		n, _ := strconv.Atoi(run)
		out = append(out, n)
		run = ""
	}
	for _, r := range id {
		if unicode.IsDigit(r) && r < 128 {
			run += string(r)
			continue
		}
		flush()
	}
	flush()
	return out
}
