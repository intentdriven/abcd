package landreview

import (
	"bytes"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// change.go takes the branch's change from git in one reading. The diff that is
// sent and all that is said about it (which files it touches, which of them
// moved, which lines of each it holds) come out of the same output, so no label
// can claim more for the diff than it carries.

// change is one entry of the diff.
type change struct {
	// from is the path before the change, path the one after it; they differ
	// for a moved file.
	from, path              string
	oldMode, newMode, oldID string
	newID, status           string
	// diff is what the sent diff holds of this entry.
	diff string
	// changed is its hunks in the lines of the file at the head, and shown how
	// many of those lines the diff holds.
	changed []lineRange
	shown   int
}

// The modes git lists for a side that is absent and for a submodule.
const (
	noMode      = "000000"
	gitlinkMode = "160000"
)

// unread is the refusal of git output in a shape this abcd does not know.
var unread = errors.New("git listed the change in a form this abcd does not read")

// errPastRead marks output of git longer than is read, where the reading goes
// on without it.
var errPastRead = errors.New("git's output is longer than is read")

// readChange is every entry of base..head and the diff that is sent: every file
// whose sides are all text diffed as text whatever .gitattributes says of it, so
// a removed line is never hidden behind "Binary files differ", and a file with a
// binary side, or a submodule, diffed as git does it. A side that cannot be read
// to tell refuses the review. Moved files are paired, copies are not sought,
// whatever this checkout's configuration asks for. Where the diff cannot be had,
// the entries listed are returned with the error, without their lines.
func readChange(root, base, head string, gitRead func(string, ...string) (string, error)) ([]*change, string, error) {
	span := base + ".." + head
	args := []string{"-c", "diff.renames=true", "diff", "--no-color", "--ignore-submodules=none", "--no-ext-diff",
		"--no-textconv", "--find-renames", "--raw", "--no-abbrev", "-z"}
	out, err := gitRead(root, append(slices.Clone(args), span)...)
	if err != nil {
		return nil, "", err
	}
	listed, _, err := parseRaw(out)
	if err != nil {
		return nil, "", err
	}
	var text, other []string
	for _, c := range listed {
		binary, err := binarySide(root, c)
		if err != nil {
			return nil, "", err
		}
		paths := []string{":(literal)" + c.path}
		if c.from != c.path {
			paths = append(paths, ":(literal)"+c.from)
		}
		if binary {
			other = append(other, paths...)
		} else {
			text = append(text, paths...)
		}
	}
	// The lines of context are said here, so no setting of the repository
	// narrows or widens what a reviewer is given.
	patch := []string{"-p", "--unified=3", "--inter-hunk-context=0"}
	var runs [][]string
	switch {
	case len(listed) == 0:
	case len(other) == 0:
		runs = [][]string{slices.Concat(patch, []string{"--text", span})}
	default:
		if len(text) > 0 {
			runs = append(runs, slices.Concat(patch, []string{"--text", span, "--"}, text))
		}
		runs = append(runs, slices.Concat(patch, []string{span, "--"}, other))
	}
	var changes []*change
	var diff strings.Builder
	for _, run := range runs {
		out, err := gitRead(root, slices.Concat(args, run)...)
		if err != nil {
			return listed, "", err
		}
		entries, patch, err := parseRaw(out)
		if err != nil {
			return nil, "", err
		}
		patch = hunkTail.ReplaceAllString(patch, "$1")
		diff.WriteString(patch)
		parts := sectionsOf(patch)
		for _, c := range entries {
			// A change of type is listed once and patched twice.
			n := 1
			if strings.HasPrefix(c.status, "T") {
				n = 2
			}
			if len(parts) < n {
				return nil, "", unread
			}
			for _, p := range parts[:n] {
				if err := c.readHunks(p); err != nil {
					return nil, "", err
				}
				c.diff += p
			}
			parts = parts[n:]
		}
		if len(parts) != 0 {
			return nil, "", unread
		}
		changes = append(changes, entries...)
	}
	return changes, diff.String(), nil
}

// parseRaw splits git's NUL-ended raw listing from the patch that follows it.
func parseRaw(out string) ([]*change, string, error) {
	var changes []*change
	for strings.HasPrefix(out, ":") {
		// ":<old mode> <new mode> <old object> <new object> <status>", then
		// the path, and the second path of a move.
		meta, rest, _ := strings.Cut(out[1:], "\x00")
		f := strings.Fields(meta)
		path, rest, ok := strings.Cut(rest, "\x00")
		if len(f) != 5 || !ok {
			return nil, "", unread
		}
		c := &change{oldMode: f[0], newMode: f[1], oldID: f[2], newID: f[3], status: f[4], from: path, path: path}
		if strings.HasPrefix(c.status, "R") || strings.HasPrefix(c.status, "C") {
			if c.path, rest, ok = strings.Cut(rest, "\x00"); !ok {
				return nil, "", unread
			}
		}
		changes = append(changes, c)
		out = rest
	}
	return changes, strings.TrimPrefix(out, "\x00"), nil
}

// sectionsOf cuts a patch at each file's opening line. A line of a file's text
// always carries a prefix in a patch, so none can pose as one.
func sectionsOf(patch string) []string {
	var parts []string
	for patch != "" {
		end := strings.Index(patch, "\ndiff --git ")
		if end < 0 {
			return append(parts, patch)
		}
		parts = append(parts, patch[:end+1])
		patch = patch[end+1:]
	}
	return parts
}

// hunkTail is what follows a hunk heading's line numbers, which is not sent:
// a heading is sent as its numbers alone. Only a heading opens a patch line
// with "@@ ".
var hunkTail = regexp.MustCompile(`(?m)^(@@ -\d+(?:,\d+)? \+\d+(?:,\d+)? @@).*$`)

var hunkHead = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// readHunks adds one section's hunks to c. Lines that were only removed are
// kept as a range ending one below its start, at the line they stood before.
func (c *change) readHunks(section string) error {
	var old, left, at int
	removed := false
	flush := func() {
		if removed {
			c.changed = append(c.changed, lineRange{at, at - 1})
			removed = false
		}
	}
	count := func(s string) (int, error) {
		if s == "" {
			return 1, nil
		}
		return strconv.Atoi(s)
	}
	for _, l := range strings.Split(section, "\n") {
		if old <= 0 && left <= 0 {
			flush()
			m := hunkHead.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			var e1, e2, e3 error
			old, e1 = count(m[1])
			at, e2 = strconv.Atoi(m[2])
			left, e3 = count(m[3])
			if err := errors.Join(e1, e2, e3); err != nil {
				return unread
			}
			if left == 0 {
				at++
			}
			continue
		}
		switch {
		case strings.HasPrefix(l, `\`):
		case strings.HasPrefix(l, "+"):
			removed = false
			c.changed = append(c.changed, lineRange{at, at})
			at, left = at+1, left-1
			c.shown++
		case strings.HasPrefix(l, "-"):
			removed = true
			old--
		default:
			flush()
			at, old, left = at+1, old-1, left-1
			c.shown++
		}
	}
	flush()
	return nil
}

// silent reports whether the file's content changed and the diff shows none of
// its lines, as where one side is binary.
func (c *change) silent() bool {
	return c.oldID != c.newID && !strings.Contains(c.diff, "\n@@ ")
}

// headShown reports whether the diff shows lines of the file as the head has
// it: its context lines and added lines, counted from the hunks. A hunk that
// only takes lines out shows none.
func (c *change) headShown() bool { return c.shown > 0 }

// binarySniff is how many of a blob's first bytes git reads to call it binary:
// a NUL among them.
const binarySniff = 8000

// sniffer keeps the first binarySniff bytes written to it and takes the rest.
type sniffer struct{ b []byte }

func (s *sniffer) Write(p []byte) (int, error) {
	if room := binarySniff - len(s.b); room > 0 {
		s.b = append(s.b, p[:min(room, len(p))]...)
	}
	return len(p), nil
}

// binarySide reports whether either side of c is a submodule or a binary file.
func binarySide(root string, c *change) (bool, error) {
	for _, side := range [][2]string{{c.oldMode, c.oldID}, {c.newMode, c.newID}} {
		switch side[0] {
		case noMode:
		case gitlinkMode:
			return true, nil
		default:
			var s sniffer
			if err := gitutil.StreamAsStored(root, &s, "cat-file", "blob", side[1]); err != nil {
				return false, refuse(1, "whether %s is text cannot be read, so its removed lines cannot be sent; nothing was sent", named(root, c.path))
			}
			if bytes.IndexByte(s.b, 0) >= 0 {
				return true, nil
			}
		}
	}
	return false, nil
}
