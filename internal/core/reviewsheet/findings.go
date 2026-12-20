package reviewsheet

// findings.go reads the findings of a reviewer's return (itd-2612181318193433,
// spc-2612181856357566, step 2): where each stands and how severe its reviewer
// said it was. The location reading is the loop's findings parser's, moved
// here so the loop and the hand writer read a return's findings alike; the
// severity is read from each brief's own shape, and no brief is changed (D5).
//
// A finding is a top-level list item under a return's Findings heading that
// leads with a `file:line` (`- **file:line** ...`), once per location: a
// location led with twice is one finding, the first reading of it standing.
// Its severity is read in one order, and never defaulted:
//
//  1. a bracketed tag straight after the location, one of critical, major,
//     minor, nitpick or security; a security tag stands in the severity's
//     place, so it gives the security mark and an unknown severity;
//  2. a label: one of the four words in parentheses after the location, or
//     opening the finding's text after the location and its dash. A label
//     ends at a closing parenthesis, a colon, a dash, or where emphasis
//     around the word closes; a severity word opening a sentence with none of
//     these after it is statement, never a label. A finding with two
//     different labels is read by its place;
//  3. the finding's place: a FIX FIRST list's finding is blocking, a NOTES
//     list's a note, the structural severity itd-81's binary verdicts set.
//
// A severity word in the finding's statement is never read. Every finding a
// security-role reviewer raises takes the security mark, whatever it reads
// (the fix-round cap reads an untagged finding as major for its own
// hand-back, and the sheet does not copy that default).
//
// Nothing here reads a stored sheet: the text read is the caller's own, and
// what comes back is what that text says.

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/mdrecord"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The bounds a location carries: a path of at most MaxLocationPath bytes
// relative to the lane's worktree, and a line of at most MaxFindingLine.
const (
	MaxLocationPath = 255
	MaxFindingLine  = 10_000_000
)

// FindingsHeading is a return's Findings heading, at any depth.
var FindingsHeading = regexp.MustCompile(`(?m)^[ \t]{0,3}#{1,6}[ \t]+Findings[ \t]*\r?$`)

// leadRe is the opening of a finding bullet: a list marker at the top level,
// then any opening marks its location stands behind.
var leadRe = regexp.MustCompile("^ ?(?:[-*+]|[0-9]{1,9}[.)])[ \\t]+[*_`\\[(<\"']*")

// leadCitationRe is the `file:line` a finding bullet leads with.
var leadCitationRe = regexp.MustCompile(`^(/?[A-Za-z0-9_.][A-Za-z0-9_./+@-]*):([0-9]+)(?:[-:][0-9]+)?`)

// hasLetter is a path's need of a letter: `12:30` is a time, not a location.
var hasLetter = regexp.MustCompile(`[A-Za-z]`)

// tagRe is the bracketed severity tag a finding's text opens with once its
// location is read.
var tagRe = regexp.MustCompile(`^\[(?i:(security|critical|major|minor|nitpick))\]`)

// listLabelRe is the head of a label a return writes between its findings, as
// a line or a sub-heading: FIX FIRST (group 1) or NOTES (group 2). What stands
// after the word is read by listLabel.
var listLabelRe = regexp.MustCompile(`(?i)^[ \t]*(?:#{1,6}[ \t]+)?[*_]*[ \t]*(?:(fix[- ]first)|(notes?))`)

// listLabel reads a label line: the label word, then nothing, or an opening
// parenthesis, a comma, a colon, a dash, or the closing of its emphasis, and
// then any text (`NOTES (the diff ships without them):`, `NOTES, none
// blocking:`). It returns the place the label sets and whether ln is a label.
func listLabel(ln string) (Severity, bool) {
	m := listLabelRe.FindStringSubmatchIndex(ln)
	if m == nil {
		return "", false
	}
	tail := strings.TrimLeft(ln[m[1]:], " \t")
	// Emphasis closing straight after the word (`**NOTES** none blocking`)
	// ends it as a colon does.
	closed := tail != "" && (tail[0] == '*' || tail[0] == '_')
	// A path character straight after the emphasis marks makes it part of a
	// name (`notes_x.go`), not the closing of a label.
	if closed {
		if r := strings.TrimLeft(tail, "*_"); r != "" && strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789./+@-", rune(r[0])) {
			return "", false
		}
	}
	if tail = strings.TrimLeft(tail, "*_ \t"); tail != "" && !closed && !endsListLabel(tail) {
		return "", false
	}
	if m[2] >= 0 {
		return SeverityBlocking, true
	}
	return SeverityNote, true
}

// endsListLabel reports whether s opens with what ends a list label's word.
func endsListLabel(s string) bool {
	return strings.ContainsRune("(,:", rune(s[0])) || strings.HasPrefix(s, "\u2014") || strings.HasPrefix(s, "\u2013") || dashThenSpace(s)
}

// labelWordRe is a severity word at the start of a string, with the marks
// before it in group 1 and the word in group 2.
var labelWordRe = regexp.MustCompile("(?i)^([*_`]*)(critical|major|minor|nitpick)")

// ReadFinding is one finding a return cites: where, and how severe its
// reviewer said it was. No text of the return is kept.
type ReadFinding struct {
	// File is the path the finding cites, relative to the lane's worktree,
	// and Line the line, from 1; Location is "file:line".
	File     string
	Line     int
	Location string
	// Severity is as the reviewer gave it: one of abcd's four words,
	// blocking or note by list place, or unknown.
	Severity Severity
	// Security is the security mark: a security tag, or any finding of a
	// security-role reviewer.
	Security bool
}

// ReadFindings reads the findings of one reviewer's return, in the order the
// return lists them. worktree is the lane's worktree root: a path under it is
// read relative to it. role is the reviewer's role; a security reviewer's
// every finding takes the security mark.
func ReadFindings(text, worktree string, role Role) []ReadFinding {
	var out []ReadFinding
	seen := map[string]bool{}
	place := SeverityUnknown
	// labelDepth is the depth of the heading-form label whose reading is in
	// force, 0 for a label written as a line; prevBreak is whether the last
	// line was blank or a heading, which a label line must follow.
	labelDepth := 0
	prevBreak := true
	EachSectionLine(RelativeTo(text, worktree), FindingsHeading, func(ln string) {
		brk := prevBreak
		prevBreak = strings.TrimSpace(ln) == "" || HeadingDepth(ln) > 0
		// A line that reads as a finding is one, before any label reading.
		file, line, rest, ok := LeadBullet(ln)
		if !ok {
			// A label written as a line stands at column 0: an indented "Note:"
			// paragraph, or a nested "* Note:" item, is no label. A heading-form
			// label may be indented as any heading may.
			if p, isLabel := listLabel(ln); isLabel && (HeadingDepth(ln) > 0 || brk && ln[0] != ' ' && ln[0] != '\t') {
				place, labelDepth = p, HeadingDepth(ln)
				return
			}
			// A heading no label names ends the list before it: the
			// findings under it are read by their own words, never by the
			// last list's. A heading deeper than a heading-form label's
			// stays under it.
			if d := HeadingDepth(ln); d > 0 && (labelDepth == 0 || d <= labelDepth) {
				place, labelDepth = SeverityUnknown, 0
			}
			return
		}
		loc := file + ":" + strconv.Itoa(line)
		if seen[loc] {
			return
		}
		seen[loc] = true
		sev, security := readSeverity(rest, place)
		out = append(out, ReadFinding{File: file, Line: line, Location: loc, Severity: sev, Security: security || role == RoleSecurity})
	})
	return out
}

// readSeverity reads the severity and the security mark from a finding
// bullet's text after its location, place being the list the finding sits in.
func readSeverity(rest string, place Severity) (Severity, bool) {
	s := strings.TrimLeft(rest, "*_`)]>\"' \t")
	if m := tagRe.FindStringSubmatch(s); m != nil {
		if strings.EqualFold(m[1], "security") {
			return SeverityUnknown, true
		}
		return Severity(strings.ToLower(m[1])), false
	}
	var labels []Severity
	s = strings.TrimLeft(s, " \t-:—–")
	for range 3 {
		w, n, ok := labelAt(s)
		if !ok {
			break
		}
		if !slices.Contains(labels, w) {
			labels = append(labels, w)
		}
		s = strings.TrimLeft(s[n:], " \t-:—–")
	}
	if len(labels) == 1 {
		return labels[0], false
	}
	return place, false
}

// labelAt reads a severity label at the start of s, in parentheses or opening
// the text, and returns it with the bytes it spans. A label ends at a closing
// parenthesis, a colon, a dash, or where emphasis around the word closes: a
// word with none of these after it is statement.
func labelAt(s string) (Severity, int, bool) {
	if rest, ok := strings.CutPrefix(s, "("); ok {
		t := strings.TrimLeft(rest, " \t")
		m := labelWordRe.FindStringSubmatch(t)
		if m == nil || m[1] != "" {
			return "", 0, false
		}
		after := strings.TrimLeft(t[len(m[0]):], " \t")
		if !endsLabel(after) {
			return "", 0, false
		}
		n := len(s) - len(after)
		if strings.HasPrefix(after, ")") {
			n++
		}
		return Severity(strings.ToLower(m[2])), n, true
	}
	m := labelWordRe.FindStringSubmatch(s)
	if m == nil {
		return "", 0, false
	}
	n := len(m[0])
	after := s[n:]
	if !endsLabel(strings.TrimLeft(after, " \t")) && !(m[1] != "" && after != "" && strings.ContainsRune("*_`", rune(after[0]))) {
		return "", 0, false
	}
	return Severity(strings.ToLower(m[2])), n, true
}

// endsLabel reports whether s opens with what ends a label: a closing
// parenthesis, a colon, or a dash.
func endsLabel(s string) bool {
	return s != "" && (s[0] == ')' || s[0] == ':' || strings.HasPrefix(s, "\u2014") || strings.HasPrefix(s, "\u2013") || dashThenSpace(s))
}

// dashThenSpace reports whether s opens with a hyphen, or two, that stand
// alone: followed by white space or nothing, never the hyphen inside a word.
func dashThenSpace(s string) bool {
	d := strings.TrimPrefix(strings.TrimPrefix(s, "-"), "-")
	return len(s)-len(d) > 0 && len(s)-len(d) <= 2 && (d == "" || d[0] == ' ' || d[0] == '\t')
}

// RelativeTo is text with every spelling of the lane's worktree before a `/`
// taken out where it starts a token, so a path under it reads relative to
// it: the worktree as given, the directory its links resolve to, and the
// /private twin macOS gives /var, /tmp and /etc, each matched byte for byte.
// A spelling standing after a path's own characters (`x/work/a.go`) is part
// of that path and stays. A spelling may hold a space.
func RelativeTo(text, worktree string) string {
	var spellings []string
	var add func(string)
	add = func(p string) {
		p = strings.TrimSuffix(p, "/")
		if p == "" || slices.Contains(spellings, p) {
			return
		}
		spellings = append(spellings, p)
		if rest, ok := strings.CutPrefix(p, "/private/"); ok {
			add("/" + rest)
		} else if strings.HasPrefix(p, "/var/") || strings.HasPrefix(p, "/tmp/") || strings.HasPrefix(p, "/etc/") {
			add("/private" + p)
		}
	}
	add(worktree)
	if len(spellings) == 0 {
		return text
	}
	if resolved, err := filepath.EvalSymlinks(filepath.FromSlash(worktree)); err == nil {
		add(filepath.ToSlash(resolved))
	}
	slices.SortFunc(spellings, func(a, b string) int { return len(b) - len(a) })
	alt := make([]string, len(spellings))
	for i, s := range spellings {
		alt[i] = regexp.QuoteMeta(s)
	}
	// A spelling that is no valid UTF-8 (a link target's name on a
	// filesystem that allows one) compiles to no pattern; the text is then
	// read as written, so a path under the worktree is no location rather
	// than the verifier stopping.
	re, err := regexp.Compile(`(^|[^A-Za-z0-9_./+@-])(?:` + strings.Join(alt, "|") + `)/`)
	if err != nil {
		return text
	}
	return re.ReplaceAllString(text, "${1}")
}

// ToLocation is the file and line a cited path and line name, and whether
// they name a location.
func ToLocation(path, line string) (string, int, bool) {
	p := strings.TrimPrefix(path, "./")
	p = strings.TrimRight(p, ".")
	n, err := strconv.Atoi(line)
	if !ValidLocation(p) || err != nil || n < 1 || n > MaxFindingLine {
		return "", 0, false
	}
	return p, n, true
}

// ValidLocation reports whether a stored finding's file is one that is
// written: a plain repository path.
func ValidLocation(p string) bool {
	return len(p) <= MaxLocationPath && fsutil.ValidRelPath(p) && strings.ContainsAny(p, "/.") && hasLetter.MatchString(p) &&
		!strings.HasSuffix(p, ".") && !strings.ContainsFunc(p, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_./+@-", r))
	})
}

// LeadItem is the text after the opening of a finding bullet (a list marker
// at the top level and any opening marks), and whether ln is one.
func LeadItem(ln string) (string, bool) {
	m := leadRe.FindStringIndex(ln)
	if m == nil {
		return "", false
	}
	return ln[m[1]:], true
}

// LeadCitation reads the `file:line` that s leads with: its path and line as
// written, the bytes it spans, and whether s leads with one.
func LeadCitation(s string) (path, line string, n int, ok bool) {
	c := leadCitationRe.FindStringSubmatch(s)
	if c == nil {
		return "", "", 0, false
	}
	return c[1], c[2], len(c[0]), true
}

// LeadBullet is the location a finding bullet line leads with, with the text
// after it, and whether the line is one: a top-level list item whose first
// token, behind any opening marks, is a `file:line`.
func LeadBullet(ln string) (string, int, string, bool) {
	s, ok := LeadItem(ln)
	if !ok {
		return "", 0, "", false
	}
	path, line, n, ok := LeadCitation(s)
	if !ok {
		return "", 0, "", false
	}
	file, at, ok := ToLocation(path, line)
	return file, at, s[n:], ok
}

// HeadingDepth is the depth of a markdown heading line, 0 for any other line.
func HeadingDepth(ln string) int {
	t := strings.TrimLeft(ln, " \t")
	if len(ln)-len(t) > 3 {
		return 0
	}
	d := 0
	for d < len(t) && t[d] == '#' {
		d++
	}
	if d == 0 || d > 6 || d < len(t) && t[d] != ' ' && t[d] != '\t' && t[d] != '\r' && t[d] != '\n' {
		return 0
	}
	return d
}

// EachSectionLine calls fn with each line of text under a heading that
// heading matches, down to the next heading at the same depth or above. A
// heading indented one to three columns, as inside a list item, does not end
// the section: it is a line of it, as the fix-round cap reads one
// (iss-2612191313450933), so the count and the cap hold one section. A line
// inside a fenced code block or an HTML comment, as mdrecord reads both under
// its ListNested rule (a fence nested in a list item included, and each
// delimiter line, as mdrecord.BulletBlocks skips them), is neither a heading
// nor passed on, so a `# comment` in a quoted snippet does not end the
// section, nor a bullet in a snippet or a commented-out note count as a
// finding. The text is split once and read in one pass.
func EachSectionLine(text string, heading *regexp.Regexp, fn func(string)) {
	lines := strings.Split(text, "\n")
	mask := mdrecord.Read(lines, mdrecord.ListNested).Mask
	depth := 0
	for i, ln := range lines {
		if mask[i]&(mdrecord.MaskFence|mdrecord.MaskComment) != 0 {
			continue
		}
		d := HeadingDepth(ln)
		switch {
		case d > 0 && heading.MatchString(ln):
			if depth == 0 || d < depth {
				depth = d
			}
		case d > 0 && d <= depth && ln[0] != ' ' && ln[0] != '\t':
			depth = 0
		case depth > 0:
			fn(ln)
		}
	}
}
