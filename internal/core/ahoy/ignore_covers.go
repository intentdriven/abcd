package ahoy

// Whether the lines of a .gitignore still ignore what one line did is one
// judgement, made as git makes it: the last matching line decides, and git does
// not look inside a folder that is itself ignored, so no ! line brings a file
// back from one. Where that cannot be told, the line is not covered, and is
// then named.

import (
	"path"
	"slices"
	"strings"
)

func isNegation(p string) bool { return strings.HasPrefix(p, "!") }

// isAnchored reports whether git matches the pattern p from the root only.
func isAnchored(p string) bool { return strings.Contains(strings.TrimSuffix(p, "/"), "/") }

// folderOf is the path the pattern p names, and whether it ignores only what is
// inside it.
func folderOf(p string) (name string, inside bool) {
	name = bare(p)
	for _, tail := range []string{"/**", "/*"} {
		if dir, ok := strings.CutSuffix(name, tail); ok {
			return dir, true
		}
	}
	return name, false
}

// covers reports whether git, reading lines in order, still ignores what the
// line h does.
func covers(lines []string, h string) bool {
	target, _ := folderOf(h)
	// whole: the folder itself, or one above it, is ignored. within: only what
	// is inside it is, so a later ! line may bring a file back.
	whole, within := false, false
	for _, line := range lines {
		p, negated := strings.CutPrefix(line, "!")
		if negated {
			whole = whole && !mayMatch(p, target)
			within = within && !mayReach(p, target)
			continue
		}
		name, inside := folderOf(p)
		above := name == target || strings.HasPrefix(target, name+"/") ||
			!isAnchored(p) && slices.Contains(strings.Split(target, "/"), name)
		switch {
		case !above, isAnchored(p) && !isAnchored(h):
		case name == target && strings.HasSuffix(p, "/") && !strings.HasSuffix(h, "/") && !isFullLine(h):
		case inside || strings.ContainsAny(name, "*?["):
			within = true
		default:
			whole = true
		}
	}
	return whole || within
}

// mayMatch reports whether the ! line naming p could bring back the folder
// target or one above it.
func mayMatch(p, target string) bool {
	parts := strings.Split(target, "/")
	for i, name := range parts {
		if isAnchored(p) {
			name = strings.Join(parts[:i+1], "/")
		}
		if ok, err := path.Match(bare(p), name); ok || err != nil {
			return true
		}
	}
	return strings.Contains(p, "**")
}

// mayReach reports whether the ! line naming p could bring back a file inside
// the folder target.
func mayReach(p, target string) bool {
	if !isAnchored(p) || strings.ContainsAny(target, "*?[") {
		return true
	}
	fixed := bare(p)
	if i := strings.IndexAny(fixed, "*?["); i >= 0 {
		fixed = fixed[:i]
	}
	return strings.HasPrefix(fixed+"/", target+"/") || strings.HasPrefix(target+"/", fixed)
}

// droppedPatterns is each ignoring line of held that the lines now no longer
// cover.
func droppedPatterns(held, now []string) []string {
	var out []string
	for _, h := range held {
		if strings.TrimSpace(h) != "" && !isNegation(h) && !covers(now, h) && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}
