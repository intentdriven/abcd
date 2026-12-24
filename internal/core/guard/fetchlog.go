package guard

import (
	"path"
	"slices"
	"strings"
)

// The names a text's fetches write are kept once, each with the place it was
// first fetched, so what a command sees is a length and no set is copied at a
// download.

// fetchLog is the names fetched, in the order first fetched. A string's log
// starts from what its carrier held: parent, up to upto names.
type fetchLog struct {
	parent *fetchLog
	upto   int
	// base is the place of the first name kept here.
	base    int
	names   map[string]int
	spelled map[string]int
	keys    []fetchKey
}

// fetchKey is one fetched name: as a path, or as the text spells it
// (spelledFile).
type fetchKey struct {
	spelled bool
	name    string
}

// fetchedSet is what a command sees of a log: the names before place n, and
// whether a fetch wrote a name the line does not fix, which can be any file.
// It is never changed once a command holds it.
type fetchedSet struct {
	log  *fetchLog
	n    int
	wild bool
}

// with is s, which may be nil, and one more name.
func (s *fetchedSet) with(k fetchKey) *fetchedSet {
	var next fetchedSet
	if s != nil {
		next = *s
	}
	if _, ok := next.place(k); ok {
		return s
	}
	tally(1)
	l := next.log
	// A log another set has since added to, or a string's first fetch, takes
	// a log of its own.
	if l == nil || next.n != l.base+len(l.keys) {
		l = &fetchLog{parent: l, upto: next.n, base: next.n, names: map[string]int{}, spelled: map[string]int{}}
	}
	if k.spelled {
		l.spelled[k.name] = next.n
	} else {
		l.names[k.name] = next.n
	}
	l.keys = append(l.keys, k)
	next.log = l
	next.n++
	return &next
}

// anyName is s, which may be nil, holding a name the line does not fix.
func (s *fetchedSet) anyName() *fetchedSet {
	var next fetchedSet
	if s != nil {
		next = *s
	}
	next.wild = true
	return &next
}

// place is where k stands among the names s sees.
func (s *fetchedSet) place(k fetchKey) (int, bool) {
	if s == nil {
		return 0, false
	}
	upto := s.n
	for l := s.log; l != nil; l = l.parent {
		tally(1)
		m := l.names
		if k.spelled {
			m = l.spelled
		}
		if at, ok := m[k.name]; ok && at < upto {
			return at, true
		}
		upto = min(upto, l.upto)
	}
	return 0, false
}

// hasName reports whether s holds the path name.
func (s *fetchedSet) hasName(name string) bool {
	_, ok := s.place(fetchKey{name: path.Clean(name)})
	return ok
}

// movedKey is the name a download moved to a bare name is kept by: it counts
// only where a word starts it by a path (hasMoved). No word holds a NUL.
func movedKey(name string) fetchKey {
	return fetchKey{name: "\x00" + path.Clean(name)}
}

// hasMoved reports whether s holds name as a download moved to a bare name.
func (s *fetchedSet) hasMoved(name string) bool {
	_, ok := s.place(movedKey(name))
	return ok
}

// hasSpelled reports whether s holds the file text spells.
func (s *fetchedSet) hasSpelled(text string) bool {
	_, ok := s.place(fetchKey{spelled: true, name: spelledFile(text)})
	return ok
}

// textFilters are the commands that print a file they are handed.
var textFilters = []string{"cat", "sed", "awk", "head", "tail", "grep", "tr", "cut", "sort", "uniq",
	"base64", "gzip", "gunzip", "zcat", "xz", "openssl", "jq", "yq"}

// readKeys is the names c reads and prints: its input redirection and the
// operands of a text filter it names.
func readKeys(c segment) []fetchKey {
	var out []fetchKey
	for _, r := range c.redirects {
		if r.op == "<" {
			out = append(out, fetchKey{name: path.Clean(r.target.text)}, fetchKey{spelled: true, name: spelledFile(r.target.raw)})
		}
	}
	for _, a := range commandSites(c) {
		held, _ := c.programs(a.idx)
		if !slices.ContainsFunc(held, func(w []string) bool { return slices.Contains(textFilters, path.Base(w[0])) }) {
			continue
		}
		for i := a.idx + 1; i < len(c.tokens); i++ {
			tally(1)
			if !unfixed(c.tokens[i]) && !strings.HasPrefix(c.tokens[i], "-") {
				out = append(out, fetchKey{name: path.Clean(c.tokens[i])})
			}
			for _, t := range c.spelled[i] {
				if t != "" {
					out = append(out, fetchKey{spelled: true, name: spelledFile(t)})
				}
			}
		}
	}
	return out
}

// listReads answers, for one list of commands, whether a command of a run
// reads a fetched name: the least place each command reads, held in a tree
// over the list.
type listReads struct {
	// readers is the commands that read each name.
	readers map[fetchKey][]int
	// seen is, per log, how many of its names have been filed, and tree the
	// least place read under each node.
	trees map[*fetchLog]*readTree
}

type readTree struct {
	seen int
	// parentDone records that the parent log's names are filed.
	parentDone bool
	least      []int
}

const unread = int(^uint(0) >> 1)

// readsOne reports whether a command of the run f reads a name set holds.
func (l *segList) readsOne(f feed, set *fetchedSet) bool {
	if set == nil || set.log == nil {
		return false
	}
	if l.reading == nil {
		r := &listReads{readers: map[fetchKey][]int{}, trees: map[*fetchLog]*readTree{}}
		for i, c := range l.segs {
			tally(1)
			for _, k := range readKeys(c) {
				r.readers[k] = append(r.readers[k], i)
			}
		}
		l.reading = r
	}
	r := l.reading
	if len(r.readers) == 0 {
		return false
	}
	size := len(l.segs)
	t := r.trees[set.log]
	if t == nil {
		t = &readTree{least: make([]int, 2*size)}
		for i := range t.least {
			t.least[i] = unread
		}
		r.trees[set.log] = t
		tally(size)
	}
	file := func(k fetchKey, at int) {
		for _, i := range r.readers[k] {
			for j := i + size; j > 0; j /= 2 {
				tally(1)
				if t.least[j] <= at {
					break
				}
				t.least[j] = at
			}
		}
	}
	if !t.parentDone {
		upto := set.log.upto
		for p := set.log.parent; p != nil; p = p.parent {
			for i, k := range p.keys {
				if p.base+i < upto {
					file(k, p.base+i)
				}
			}
			upto = min(upto, p.upto)
		}
		t.parentDone = true
	}
	for ; t.seen < len(set.log.keys); t.seen++ {
		file(set.log.keys[t.seen], set.log.base+t.seen)
	}
	for lo, hi := f.lo+size, min(f.hi, size)+size; lo < hi; lo, hi = lo/2, hi/2 {
		tally(1)
		if lo&1 == 1 {
			if t.least[lo] < set.n {
				return true
			}
			lo++
		}
		if hi&1 == 1 {
			hi--
			if t.least[hi] < set.n {
				return true
			}
		}
	}
	return false
}
