package decisions

// ruletexts.go is the declaration a decision makes of the texts it changes on
// who approves or does an act (iss-2612251255369938): their paths, or that it
// changes none. Where the repository asks for the declaration, a named text
// that the change under way leaves as it was also needs an open issue to reword
// it; an issue that is named, asked for or not, must list each such path in
// full. A decision held for the facilitator is not acted on, so it edits none:
// it names the issue, and is refused while a named text is changed.
// Which repository asks for the declaration is record-lint's ruling_texts rule
// to say (lint.RulingTextsAsked); this file judges what was declared.

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The refusals of the declaration. Nothing is written on any of them.
var (
	// ErrUndeclared: a declaration was asked for and none was given.
	ErrUndeclared = errors.New("the decision declares no rule texts")
	// ErrRuleIssueNeeded: named texts are left as they were, and no issue was
	// named to reword them.
	ErrRuleIssueNeeded = errors.New("a named text is not edited and no issue is named")
	// ErrRuleIssueNotOpen: the named issue is not an open record of this
	// checkout.
	ErrRuleIssueNotOpen = errors.New("not an open issue of this repository")
	// ErrRuleIssueSilent: the named issue does not list a text left as it was.
	ErrRuleIssueSilent = errors.New("the issue does not list a text that is not edited")
	// ErrRuleTextPattern, ErrRuleTextFolder and ErrRuleTextAbsent: a named
	// path is not one file, being a pattern, a folder, or a path that neither
	// the working tree nor the branch point holds.
	ErrRuleTextPattern = errors.New("a rule text is a pattern, not one file")
	ErrRuleTextFolder  = errors.New("a rule text is a folder, not one file")
	ErrRuleTextAbsent  = errors.New("a rule text is not a file of the tree or of the branch point")
	// ErrRuleTextOutside: a named text is reached through a link out of the
	// checkout, or lies in git's own folder.
	ErrRuleTextOutside = errors.New("a rule text is not among the repository's own files")
	// ErrRuleTextHeld: a held decision names a text the change under way has
	// already changed.
	ErrRuleTextHeld = errors.New("a held decision's rule text is already changed")
)

// TextRefusal is a refusal about some of the named texts: Why is one of the
// sentinels above, and Paths the texts it is about. Every path in it has passed
// ValidFile and the secret scanner.
type TextRefusal struct {
	Why   error
	Paths []string
}

func (r *TextRefusal) Error() string { return r.Why.Error() + ": " + strings.Join(r.Paths, ", ") }

// Unwrap is the sentinel, for errors.Is.
func (r *TextRefusal) Unwrap() error { return r.Why }

// ruleIssueRe is an issue id as a declaration names it.
var ruleIssueRe = regexp.MustCompile(`^iss-[1-9][0-9]{0,31}$`)

// maxStatusBytes bounds the git answers that say which texts were edited.
const maxStatusBytes = 4 << 20

// DeclareRuleTexts judges m's declaration against the checkout dir sits in and
// returns m as it is to be recorded. asked is whether the repository asks for
// a declaration: where it does not, one that names nothing, or names texts left
// as they were with no issue, is recorded as it stands. A named text or issue
// that does not hold is refused either way. Where every named text is edited by
// the change under way, m carries RuleTextsEdited. Where m is held for the
// facilitator (HeldFor), a named text that is changed is refused, so a held
// decision never carries the mark.
func DeclareRuleTexts(dir string, m Meta, asked bool) (Meta, error) {
	root, err := gitutil.CheckoutRoot(dir, "the decisions folder")
	if err != nil {
		return Meta{}, err
	}
	if len(m.RuleTexts) == 0 {
		if asked && !m.NoRuleText {
			return Meta{}, ErrUndeclared
		}
		return m, nil
	}
	texts, err := committedPaths(root, m.RuleTexts, "rule texts")
	if err != nil {
		return Meta{}, err
	}
	if err := oneFileEach(root, texts); err != nil {
		return Meta{}, err
	}
	var issue []byte
	if m.RuleIssue != "" {
		if issue, err = openIssue(root, m.RuleIssue); err != nil {
			return Meta{}, err
		}
	}
	edited := editedPaths(root, texts)
	var unedited, changed []string
	for _, t := range texts {
		if edited[t] {
			changed = append(changed, t)
		} else {
			unedited = append(unedited, t)
		}
	}
	if m.HeldFor != "" && len(changed) > 0 {
		return Meta{}, &TextRefusal{Why: ErrRuleTextHeld, Paths: changed}
	}
	m.RuleTextsEdited = len(unedited) == 0
	switch {
	case m.RuleTextsEdited:
	case m.RuleIssue == "":
		if asked {
			return Meta{}, &TextRefusal{Why: ErrRuleIssueNeeded, Paths: unedited}
		}
	default:
		var unlisted []string
		for _, t := range unedited {
			if !names(string(issue), t) {
				unlisted = append(unlisted, t)
			}
		}
		if len(unlisted) > 0 {
			return Meta{}, &TextRefusal{Why: ErrRuleIssueSilent, Paths: unlisted}
		}
	}
	return m, nil
}

// oneFileEach refuses a path that is not one file, in the working tree or, for
// a text the change under way removes, at the branch point.
func oneFileEach(root string, paths []string) error {
	point := branchPoint(root)
	var outside, patterns, folders, absent []string
	for _, p := range paths {
		if inGitFolder(p) {
			outside = append(outside, p)
			continue
		}
		fi, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p)))
		switch {
		case err == nil && !fi.IsDir():
			if !insideTree(root, p) {
				outside = append(outside, p)
			}
			continue
		case err == nil:
			folders = append(folders, p)
			continue
		case strings.ContainsAny(p, "*?"):
			patterns = append(patterns, p)
			continue
		}
		switch kind, _ := gitutil.Run(root, "cat-file", "-t", point+":"+p); kind {
		case "blob":
		case "tree":
			folders = append(folders, p)
		default:
			absent = append(absent, p)
		}
	}
	switch {
	case len(outside) > 0:
		return &TextRefusal{Why: ErrRuleTextOutside, Paths: outside}
	case len(patterns) > 0:
		return &TextRefusal{Why: ErrRuleTextPattern, Paths: patterns}
	case len(folders) > 0:
		return &TextRefusal{Why: ErrRuleTextFolder, Paths: folders}
	case len(absent) > 0:
		return &TextRefusal{Why: ErrRuleTextAbsent, Paths: absent}
	}
	return nil
}

// inGitFolder reports whether p passes through a folder git keeps for itself,
// in any letter case, since a file system may not tell them apart.
func inGitFolder(p string) bool {
	return slices.ContainsFunc(strings.Split(p, "/"), func(seg string) bool { return strings.EqualFold(seg, ".git") })
}

// insideTree reports whether the file at p is reached inside the checkout and
// outside git's folder once the links among its folders are followed.
func insideTree(root, p string) bool {
	abs := filepath.Join(root, filepath.FromSlash(p))
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(realRoot, filepath.Join(parent, filepath.Base(abs)))
	return err == nil && filepath.IsLocal(rel) && !inGitFolder(filepath.ToSlash(rel))
}

// branchPoint is the commit this branch left the default branch at, or HEAD
// where git names none.
func branchPoint(root string) string {
	if def := gitutil.DefaultRef(root); def != "" {
		if base, err := gitutil.Run(root, "merge-base", def, "HEAD"); err == nil && base != "" {
			return base
		}
	}
	return "HEAD"
}

// openIssue is the bytes of the open issue record id names; an id that names
// no open issue of the checkout is refused.
func openIssue(root, id string) ([]byte, error) {
	if !ruleIssueRe.MatchString(id) {
		return nil, fmt.Errorf("%w: the id given is not iss-<N>", ErrRuleIssueNotOpen)
	}
	rel, found, err := recordid.LookupOne(root, id)
	if err != nil {
		return nil, fmt.Errorf("decisions: %w", err)
	}
	if !found || path.Dir(rel) != recordid.IssuesRelDir+"/open" {
		return nil, fmt.Errorf("%w: %s is not in %s/open/", ErrRuleIssueNotOpen, id, recordid.IssuesRelDir)
	}
	content, err := fsutil.ReadGuarded(filepath.Join(root, filepath.FromSlash(rel)), readLimit)
	if err != nil {
		return nil, fmt.Errorf("decisions: reading %s: %w", rel, err)
	}
	return content, nil
}

// names reports whether text lists the file p: p standing as a whole path,
// alone or after a leading slash, ./ or ../, and not continued into a longer
// one. A full stop or a line number after it ends it.
func names(text, p string) bool {
	for from := 0; ; {
		i := strings.Index(text[from:], p)
		if i < 0 {
			return false
		}
		i += from
		if startsPath(text[:i]) && endsPath(text[i+len(p):]) {
			return true
		}
		from = i + 1
	}
}

// startsPath reports whether what stands before a listed path leaves it whole:
// nothing, or a byte no path holds, with only /, ./ or ../ steps between.
func startsPath(before string) bool {
	for {
		switch {
		case strings.HasSuffix(before, "../"):
			before = strings.TrimSuffix(before, "../")
		case strings.HasSuffix(before, "./"):
			before = strings.TrimSuffix(before, "./")
		default:
			before = strings.TrimSuffix(before, "/")
			return before == "" || !pathByte(before[len(before)-1])
		}
	}
}

func endsPath(after string) bool {
	if after == "" || !pathByte(after[0]) {
		return true
	}
	return after[0] == '.' && (len(after) == 1 || !pathByte(after[1]))
}

// pathByte is a byte a repository path is commonly spelt with.
func pathByte(c byte) bool {
	return c == '_' || c == '-' || c == '.' || c == '/' ||
		('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// editedPaths is which of paths the change under way edits: committed on this
// branch since it left the default branch, or staged, unstaged or untracked in
// the working tree. A read git cannot answer adds nothing, so a text it cannot
// show as edited asks for an issue.
func editedPaths(root string, paths []string) map[string]bool {
	specs := make([]string, len(paths))
	for i, p := range paths {
		specs[i] = ":(top,literal)" + p
	}
	edited := map[string]bool{}
	if def := gitutil.DefaultRef(root); def != "" {
		args := append([]string{"diff", "--name-only", "-z", "--no-renames", "--no-ext-diff", "--no-textconv", def + "...HEAD", "--"}, specs...)
		if out, err := gitutil.RunCappedAsStored(root, maxStatusBytes, args...); err == nil {
			for _, p := range strings.Split(out, "\x00") {
				edited[p] = true
			}
		}
	}
	if entries, err := gitutil.Status(root, maxStatusBytes, gitutil.StatusOptions{Pathspecs: specs}); err == nil {
		for _, e := range entries {
			edited[e.Path] = true
			edited[e.Orig] = true
		}
	}
	return edited
}
