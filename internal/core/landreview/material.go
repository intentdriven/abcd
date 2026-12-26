package landreview

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// material.go turns the branch's range into the review's input. Most touched
// files appear in full. One larger than MaxFileBytes, or marked
// linguist-generated at the base, appears as excerpts around its hunks, and
// while the input is bigger than MaxMaterialBytes further files give way to
// excerpts, biggest first (iss-2612241043273192). The diff is never shortened.

const (
	// MaxReadBytes and maxReadTotalBytes bound what is read from the head,
	// for one file and for all of them together. The checks inspect an
	// excerpted file from end to end, so it is read in full.
	MaxReadBytes      = 4 << 20
	maxReadTotalBytes = 16 << 20
)

// partContexts is how many unchanged lines a part carries each side of a
// change, tried in order: the second only where the first cannot be made to
// fit.
var partContexts = []int{20, 5}

// material is one run's review input.
type material struct {
	// sent is what goes to the provider; full is the same material with every
	// touched file whole, which the checks judge.
	sent, full string
	// parts are the files sent in part, in the material's order.
	parts []filePart
}

// filePart is a touched file sent in part: its path, its whole text at the
// head, and the lines of it that are sent.
type filePart struct {
	path, text string
	ranges     []lineRange
}

// lineRange is the lines from through to of a file, 1-based, both sent.
type lineRange struct{ from, to int }

// sends reports whether line n is in one of the ranges.
func (p filePart) sends(n int) bool {
	return slices.ContainsFunc(p.ranges, func(r lineRange) bool { return n >= r.from && n <= r.to })
}

// touched is a file the change touches and does not delete.
type touched struct {
	path, shown, text string
	lines             []string
	// reduce says the file is never sent whole where it can be cut: it is
	// over MaxFileBytes, or generated.
	reduce bool
	// asText says the diff carries the file's lines.
	asText bool
	// changed is the change's hunks in the head's lines, read on first use.
	changed []lineRange
	read    bool
}

// section is one touched file as the material holds it.
type section struct {
	text string
	part *filePart
}

func whole(tok string, f *touched) section {
	return section{text: fmt.Sprintf("=== %s FILE %s ===\n%s\n=== %s END FILE %s ===\n", tok, f.shown, f.text, tok, f.shown)}
}

// reduced is f in the smaller form, with around lines each side of a change:
// its changed parts, or, where the diff already holds its every line, one line
// saying so. Where the parts are the whole file, it is f whole.
func reduced(tok string, f *touched, around int) section {
	n := len(f.lines)
	added := 0
	for _, h := range f.changed {
		if h.to >= h.from {
			added += h.to - h.from + 1
		}
	}
	if f.asText && n > 0 && added >= n {
		return section{text: fmt.Sprintf("=== %s FILE NOT REPEATED %s (every line of it is in the DIFF above) ===\n", tok, f.shown)}
	}
	var ranges []lineRange
	for _, h := range f.changed {
		from, to := h.from, h.to
		if to < from {
			// Lines were only removed, after line from-1.
			from, to = to, from
		}
		r := lineRange{max(1, from-around), min(n, to+around)}
		if r.to < r.from {
			continue
		}
		if last := len(ranges) - 1; last >= 0 && r.from <= ranges[last].to+1 {
			ranges[last].to = max(ranges[last].to, r.to)
			continue
		}
		ranges = append(ranges, r)
	}
	if len(ranges) == 1 && ranges[0] == (lineRange{1, n}) {
		return whole(tok, f)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "=== %s PART OF FILE %s (%d lines; only its changed parts are shown, the lines between them are unchanged and not sent) ===\n", tok, f.shown, n)
	if len(ranges) == 0 {
		b.WriteString("(no line of its text is changed)\n")
	}
	for _, r := range ranges {
		fmt.Fprintf(&b, "--- lines %d-%d ---\n%s\n", r.from, r.to, strings.Join(f.lines[r.from-1:r.to], "\n"))
	}
	fmt.Fprintf(&b, "=== %s END PART OF FILE %s ===\n", tok, f.shown)
	return section{text: b.String(), part: &filePart{path: f.path, text: f.text, ranges: ranges}}
}

var hunkHead = regexp.MustCompile(`(?m)^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// readChanged fills f.changed from the change's own hunks of the file. A hunk
// that only removes lines is kept with to one below from.
func readChanged(f *touched, base, head string, gitRead func(string, ...string) (string, error), root string) error {
	if f.read {
		return nil
	}
	out, err := gitRead(root, "diff", "--no-color", "--text", "--unified=0", "--inter-hunk-context=0", "--no-renames",
		"--ignore-submodules=none", "--no-ext-diff", "--no-textconv", base+".."+head, "--", ":(literal)"+f.path)
	if err != nil {
		return err
	}
	for _, m := range hunkHead.FindAllStringSubmatch(out, -1) {
		from, err := strconv.Atoi(m[1])
		if err != nil {
			return err
		}
		n := 1
		if m[2] != "" {
			if n, err = strconv.Atoi(m[2]); err != nil {
				return err
			}
		}
		if n == 0 {
			from++
		}
		f.changed = append(f.changed, lineRange{from, from + n - 1})
	}
	f.read = true
	return nil
}

// generated is which of paths the base commit's .gitattributes marks
// linguist-generated, never the branch's own. A git too old to read a commit's
// attributes marks none, so each file is then sent by its size alone.
func generated(ctx context.Context, root, base string, paths []string) map[string]bool {
	marked := map[string]bool{}
	if len(paths) == 0 {
		return marked
	}
	out, err := gitutil.RunCappedBytesAsStoredContext(ctx, root, strings.Join(paths, "\x00")+"\x00", MaxMaterialBytes,
		"check-attr", "--source="+base, "-z", "--stdin", "linguist-generated")
	if err != nil {
		return marked
	}
	// Three fields a path: the path, the attribute and its value.
	for f := strings.Split(string(out), "\x00"); len(f) >= 3; f = f[3:] {
		if f[2] == "set" || f[2] == "true" {
			marked[f[0]] = true
		}
	}
	return marked
}

// assemble builds the review input: commit messages, the full diff and each
// touched file, whole or in part. Past MaxMaterialBytes it says so. Every read
// is of history as stored, as the landing's own checks read it, so a replace
// ref cannot send the reviewer other text than a push carries.
func assemble(ctx context.Context, root, base, head, tok string) (material, error) {
	var m material
	// A read that ran past the cap is told by git's own overflow, never by the
	// length of what was kept: a cut inside a run of blanks leaves text that
	// looks small enough.
	gitRead := func(root string, args ...string) (string, error) {
		out, err := gitutil.RunCappedBytesAsStoredContext(ctx, root, "", MaxMaterialBytes, args...)
		if err != nil && strings.Contains(err.Error(), "exceeded the") {
			return "", refuse(2, "the review material is over the cap of %d bytes; nothing was sent", MaxMaterialBytes)
		}
		return string(out), err
	}
	// The token is made for this run; material that already holds it was made
	// to forge a marker, so none of it is sent.
	forged := func() *Refusal {
		return refuse(1, "the change holds this run's section-marker token, so its text cannot be told from the markers; nothing was sent; run the review again")
	}
	failed := func(err error, what string) error {
		if r, ok := err.(*Refusal); ok {
			return r
		}
		return refuse(2, "%s cannot be read: %s", what, termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	var b strings.Builder
	over := func(n int) *Refusal {
		return refuse(2, "the review material is at least %d bytes, over the cap of %d; nothing was sent", n, MaxMaterialBytes)
	}
	logOut, err := gitRead(root, "log", "--reverse", "--no-color", "--format=commit %H%n%n%B%n", base+".."+head)
	if err != nil {
		return m, failed(err, "the commit messages")
	}
	if strings.Contains(logOut, tok) {
		return m, forged()
	}
	fmt.Fprintf(&b, "=== %s COMMIT MESSAGES (%s..%s) ===\n%s\n\n", tok, base, head, logOut)
	if b.Len() > MaxMaterialBytes {
		return m, over(b.Len())
	}
	diff, binary, err := changeDiff(root, base, head, gitRead)
	if err != nil {
		return m, failed(err, "the diff")
	}
	if strings.Contains(diff, tok) {
		return m, forged()
	}
	fmt.Fprintf(&b, "=== %s DIFF (%s..%s) ===\n%s\n\n", tok, base, head, diff)
	if b.Len() > MaxMaterialBytes {
		return m, over(b.Len())
	}
	// Every path the change touches, deleted ones included (a deleted file's
	// whole text travels in the diff), is judged by its name before anything
	// is read for sending.
	all, err := gitRead(root, "diff", "--name-only", "--ignore-submodules=none", "-z", "--no-renames", base+".."+head)
	if err != nil {
		return m, failed(err, "the touched files")
	}
	var secret []string
	fixtures := declaredFixtures(ctx, root, base)
	for _, path := range strings.Split(all, "\x00") {
		if path != "" && secretName(path, fixtures) {
			secret = append(secret, strconv.Quote(path))
		}
	}
	if len(secret) > 0 {
		return m, refuse(1, "the change touches %s, named like a file that holds a secret; nothing was sent; "+
			"a scanner catches only vendor-shaped tokens, so split it out of this branch or review it by hand; "+
			"a test key passes only where the repository's base .abcd/config.json lists it under land_review.fixture_paths",
			termsafe.Sanitize(strings.Join(secret, ", ")))
	}
	names, err := gitRead(root, "diff", "--name-only", "--ignore-submodules=none", "--diff-filter=d", "-z", "--no-renames", base+".."+head)
	if err != nil {
		return m, failed(err, "the touched files")
	}
	paths := slices.DeleteFunc(strings.Split(names, "\x00"), func(p string) bool { return p == "" })
	marked := generated(ctx, root, base, paths)
	var files []*touched
	var unsent []string
	read := 0
	for _, path := range paths {
		text, skip := fileText(ctx, root, head, path)
		if skip != "" {
			unsent = append(unsent, fmt.Sprintf("%q (%s)", path, skip))
			continue
		}
		if read += len(text); read > maxReadTotalBytes {
			return m, refuse(2, "the touched files are over %d bytes in all, too much to check; nothing was sent", maxReadTotalBytes)
		}
		shown := markName(path)
		if strings.Contains(text, tok) || strings.Contains(shown, tok) {
			return m, forged()
		}
		lines := strings.Split(text, "\n")
		if lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		files = append(files, &touched{path: path, shown: shown, text: text, lines: lines,
			reduce: marked[path] || len(text) > MaxFileBytes, asText: !binary[path]})
	}
	if len(unsent) > 0 {
		return m, refuse(1, "the review would judge less than the change: %s not sent as text; nothing was sent; "+
			"a file the model cannot be given is a file no review covers, so split it out of this branch or review it by hand",
			strings.Join(unsent, ", "))
	}
	b.WriteString("=== " + tok + " TOUCHED FILES, TEXT AT THE HEAD ===\n")
	head0 := b.String()
	room := MaxMaterialBytes - len(instructions(head, tok)) - len(head0)

	// The largest go first, a tie by path, so the same branch is cut the same
	// way every time.
	bySize := slices.Clone(files)
	slices.SortFunc(bySize, func(x, y *touched) int {
		return cmp.Or(cmp.Compare(len(y.text), len(x.text)), cmp.Compare(x.path, y.path))
	})
	var sections map[*touched]section
	total := 0
	for _, around := range partContexts {
		sections, total = map[*touched]section{}, 0
		for _, f := range files {
			s := whole(tok, f)
			if f.reduce {
				if err := readChanged(f, base, head, gitRead, root); err != nil {
					return m, failed(err, "the diff")
				}
				s = reduced(tok, f, around)
			}
			sections[f] = s
			total += len(s.text)
		}
		for _, f := range bySize {
			if total <= room {
				break
			}
			if f.reduce {
				continue
			}
			if err := readChanged(f, base, head, gitRead, root); err != nil {
				return m, failed(err, "the diff")
			}
			if s := reduced(tok, f, around); len(s.text) < len(sections[f].text) {
				total += len(s.text) - len(sections[f].text)
				sections[f] = s
			}
		}
		if total <= room {
			break
		}
	}
	if total > room {
		return m, refuse(2, "the review material is %d bytes, over the cap of %d, even with every touched file that can be cut sent as its changed parts; nothing was sent",
			MaxMaterialBytes-room+total, MaxMaterialBytes)
	}
	var sent, full bytes.Buffer
	sent.WriteString(head0)
	full.WriteString(head0)
	for _, f := range files {
		s := sections[f]
		sent.WriteString(s.text)
		full.WriteString(whole(tok, f).text)
		if s.part != nil {
			m.parts = append(m.parts, *s.part)
		}
	}
	m.sent, m.full = sent.String(), full.String()
	return m, nil
}
