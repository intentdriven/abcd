// Package dryrun is the one vocabulary a practice run reports in
// (itd-2610301428390406, spc-2610301431131636): what a writing command that
// reads a filled-in input would write, and what it would do that is not a
// file, had the input been submitted for real.
//
// A writing command's core splits its check from its write: a Plan stage
// does everything up to the first write (decode, validate, resolve, redact,
// compose) and returns the writes and effects below, and the real call is
// that Plan followed by applying it. So a practice run and the real write
// share every check by construction. This package holds only the shapes the
// plans are reported in; it is a leaf, so every core package that plans can
// import it without importing another.
//
// The verbs that move, rewrite or delete a record or a transcript plan in the
// same vocabulary for their --dry-run (iss-2611281623098395), and the
// receipt subpackage is the gate that holds their real run to it.
package dryrun

import "sort"

// Action is what a planned write does to its path.
type Action string

const (
	// Create writes a path that does not exist yet.
	Create Action = "create"
	// Replace rewrites a path that exists.
	Replace Action = "replace"
	// Move moves a path to another; From names where it moves from.
	Move Action = "move"
	// Delete removes a path: a file, or a directory with what it holds.
	Delete Action = "delete"
)

// Write is one file a real run would write. Path is repo-relative, or
// ~/-relative for a file in abcd's home, so no absolute home path is echoed.
// Bytes is the size the file would have. Pending, when set, says what the
// write itself settles that a plan cannot: a record id minted at the write,
// and the size of a record another writer composes.
type Write struct {
	Path    string `json:"path"`
	Action  Action `json:"action"`
	Bytes   int    `json:"bytes"`
	From    string `json:"from,omitempty"`
	Pending string `json:"pending,omitempty"`
	// Content is the bytes the write would lay, where the plan composed
	// them. It is the plan's own, for the apply stage and for a front door
	// that shows a single record's opening; it is never marshalled.
	Content []byte `json:"-"`
}

// Effect is one thing a real run would do that is not a file write: a tag,
// a push, a release, a record another store files or resolves.
type Effect struct {
	Effect string `json:"effect"`
	Target string `json:"target"`
}

// Plan is what a practice run reports: every planned write, then every
// planned effect. Both are empty for a run that would write nothing (an
// input already recorded).
type Plan struct {
	Writes  []Write  `json:"would_write"`
	Effects []Effect `json:"would_do"`
}

// MintedID is the placeholder a planned path carries where the real write
// mints a record id: the id is drawn from the clock and entropy at the
// moment of the write, so no plan can name it in advance.
const MintedID = "<id>"

// Rewrites adds to p the files a link repoint would rewrite after p's moves,
// given as the bytes each would hold, in path order: each as a replace, except
// a file p already writes (a record the same run moves), whose write takes the
// rewritten bytes instead, since the repoint rewrites it where it lands.
func (p *Plan) Rewrites(files map[string]string) {
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		folded := false
		for i := len(p.Writes) - 1; i >= 0 && !folded; i-- {
			if p.Writes[i].Path == path {
				p.Writes[i].Bytes, p.Writes[i].Content = len(files[path]), []byte(files[path])
				folded = true
			}
		}
		if !folded {
			p.Writes = append(p.Writes, Write{Path: path, Action: Replace, Bytes: len(files[path]), Content: []byte(files[path])})
		}
	}
}

// Paths is every path p touches: each write's path, and the path a move
// leaves.
func (p Plan) Paths() []string {
	var out []string
	for _, w := range p.Writes {
		out = append(out, w.Path)
		if w.From != "" {
			out = append(out, w.From)
		}
	}
	return out
}

// Normalise returns p with nil lists made empty, so a plan marshals as two
// lists and never as null.
func (p Plan) Normalise() Plan {
	if p.Writes == nil {
		p.Writes = []Write{}
	}
	if p.Effects == nil {
		p.Effects = []Effect{}
	}
	return p
}
