package scanner

import (
	"container/list"
	"regexp"
	"sync"
	"sync/atomic"
)

// compiled.go — the search patterns a scan derives are built once and reused.
//
// A scan derives from its pattern set an anchored probe per pattern, the joined
// junction generators and the glued-token forms. Compiling them costs far more
// than scanning a short field, and a caller scanning many fields paid it for
// each one.
//
// What is kept is keyed on the expression it was compiled from and on nothing
// else, so there is nothing to invalidate: a pattern that changes gives a
// different expression, and an old entry can only answer for the old one. Every
// expression is still derived on each call; only the compile is skipped.

// maxCompiledRegexps bounds what is kept, however many pattern sets a process
// sees: the least recently used goes first. The bundled set derives about a
// hundred expressions, and the largest repository config a few hundred more.
const maxCompiledRegexps = 1024

// regexpBuilds counts the compiles made. The tests read it.
var regexpBuilds atomic.Int64

type compiledEntry struct {
	expr string
	once sync.Once
	re   *regexp.Regexp
	err  error
}

var compiled = struct {
	sync.Mutex
	byExpr map[string]*list.Element
	recent *list.List // of *compiledEntry, most recently used first
}{byExpr: map[string]*list.Element{}, recent: list.New()}

// compileRegexp is regexp.Compile, made once per expression while its entry is
// held, a failure included. The result is shared between callers and safe for
// their concurrent use, so no caller may call Longest on it.
func compileRegexp(expr string) (*regexp.Regexp, error) {
	compiled.Lock()
	el, ok := compiled.byExpr[expr]
	if ok {
		compiled.recent.MoveToFront(el)
	} else {
		el = compiled.recent.PushFront(&compiledEntry{expr: expr})
		compiled.byExpr[expr] = el
		if compiled.recent.Len() > maxCompiledRegexps {
			oldest := compiled.recent.Remove(compiled.recent.Back()).(*compiledEntry)
			delete(compiled.byExpr, oldest.expr)
		}
	}
	entry := el.Value.(*compiledEntry)
	compiled.Unlock()
	// Outside the lock: one slow compile does not hold up the caller of another
	// expression, and two callers of one expression compile it once.
	entry.once.Do(func() {
		regexpBuilds.Add(1)
		entry.re, entry.err = regexp.Compile(entry.expr)
	})
	return entry.re, entry.err
}
