package ahoy

// Whether the lines of a .gitignore still ignore what one line did is judged as
// git judges it, and only where it can be told: the last matching line decides,
// and git does not look inside a folder that is itself ignored, so no ! line
// brings a file back from one. Anything else counts as not covered, and the
// line is then asked about or named.

import (
	"path"
	"slices"
	"strings"
)

func isNegation(p string) bool { return strings.HasPrefix(p, "!") }

// isAnchored reports whether git matches the pattern p from the root only.
func isAnchored(p string) bool { return strings.Contains(strings.TrimSuffix(p, "/"), "/") }

// isPlain reports whether p names one path, with nothing for git to expand. A
// NUL byte ends a line for git and not here, so such a line names no path abcd
// can judge.
func isPlain(p string) bool { return !strings.ContainsAny(p, "*?[\\\x00") }

// covers reports whether git, reading lines in order, certainly still ignores
// all that the line h does: h itself stands with nothing after it that could
// undo it, or a line ignores whole the folder h names, or one above it.
func covers(lines []string, h string) bool {
	stands, folder := false, ""
	for _, line := range lines {
		if p, negated := strings.CutPrefix(line, "!"); negated {
			stands = stands && !mayUndo(p, h)
			if folder != "" && mayUndo(p, folder) {
				folder = ""
			}
			continue
		}
		stands = stands || normaliseGitignorePattern(line) == normaliseGitignorePattern(h)
		if folder == "" {
			folder = ignoredWhole(line, h)
		}
	}
	return stands || folder != ""
}

// ignoredWhole is the path, h's own or a folder's above it, that line names
// plainly and so ignores with all it holds, or "".
func ignoredWhole(line, h string) string {
	if !isPlain(line) {
		return ""
	}
	// The path of an anchored h is returned anchored, so that a ! line is
	// judged against it as against h.
	root := ""
	if isAnchored(h) {
		root = "/"
	}
	parts := strings.Split(bare(h), "/")
	for i, name := range parts {
		if !isPlain(name) {
			break
		}
		at := strings.Join(parts[:i+1], "/")
		if isAnchored(line) {
			// An h that is not anchored lies at any depth.
			if !isAnchored(h) {
				break
			}
			name = at
		}
		// A line ending in / names folders only, and h's own last part may be
		// a file.
		isFolder := i < len(parts)-1 || strings.HasSuffix(h, "/") || isFullLine(h)
		if name == bare(line) && (isFolder || !strings.HasSuffix(line, "/")) {
			return root + at
		}
	}
	return ""
}

// mayUndo reports whether the ! line naming p could bring back what an ignoring
// line naming target keeps out. Only where it cannot is it said not to: case is
// folded, as git folds it on some file systems, and what Go does not match as
// git does counts as matching.
func mayUndo(p, target string) bool {
	anchored := isAnchored(p)
	// A target without a slash lies at any depth, so a ! line naming a path
	// reaches it by that path's last name.
	deep := !isAnchored(target)
	p, target = strings.ToLower(bare(p)), strings.ToLower(bare(target))
	if strings.ContainsAny(p+target, "[\\\x00") || strings.Contains(p, "**") {
		return true
	}
	parts := strings.Split(target, "/")
	if !isPlain(target) {
		// Only the names the two end on are compared.
		last := path.Base(p)
		ok, err := path.Match(parts[len(parts)-1], last)
		return ok || err != nil || !isPlain(last)
	}
	if deep && anchored {
		ok, err := path.Match(path.Base(p), target)
		return ok || err != nil
	}
	for i, name := range parts {
		if anchored {
			name = strings.Join(parts[:i+1], "/")
		}
		if ok, err := path.Match(p, name); ok || err != nil {
			return true
		}
	}
	return false
}

// standsAsBefore reports whether h stands in now with no ! line after it that
// did not follow it in held.
func standsAsBefore(held, now []string, h string) bool {
	i := slices.Index(now, h)
	if i < 0 {
		return false
	}
	was := held[slices.Index(held, h)+1:]
	return !slices.ContainsFunc(now[i+1:], func(p string) bool {
		return isNegation(p) && !slices.Contains(was, p)
	})
}

// droppedPatterns is each ignoring line of held that neither stands as before
// nor is certainly covered by the lines now.
func droppedPatterns(held, now []string) []string {
	var out []string
	for _, h := range held {
		switch {
		case strings.TrimSpace(h) == "", isNegation(h), slices.Contains(out, h):
		case standsAsBefore(held, now, h), covers(now, h):
		default:
			out = append(out, h)
		}
	}
	return out
}
