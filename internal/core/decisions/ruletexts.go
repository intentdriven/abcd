package decisions

// ruletexts.go is the declaration a decision makes of the texts it changes on
// who approves or does an act (iss-2612251255369938): their paths, or that it
// changes none. Where the repository asks for the declaration, a named text
// that the change under way leaves as it was also needs an open issue to reword
// it; an issue that is named, asked for or not, must list each such path in
// full. A decision held for the facilitator is not acted on, so it edits none:
// it names the issue, and is refused while a named text is changed.
// Which repository asks for the declaration is record-lint's ruling_texts rule
// to say (lint.RulingTextsAsked); this file judges what was declared. A named
// path that is a link is judged by where it leads: its text is the file there,
// and is edited when that file is. Every name on the way is git's own, so that
// what git reports as changed is found under it.
//
// Git's answer on a named text is one of three: the change under way edits it,
// it leaves it as it was, or git cannot say (readChanges). A text git cannot
// say about is never marked edited, and a held decision that names one is not
// recorded.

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
	// the working tree nor the branch point holds under that spelling, or a link
	// that ends at no file.
	ErrRuleTextPattern = errors.New("a rule text is a pattern, not one file")
	ErrRuleTextFolder  = errors.New("a rule text is a folder, not one file")
	ErrRuleTextAbsent  = errors.New("a rule text is not a file of the tree or of the branch point")
	// ErrRuleTextRemovedLink: a named path is a link the change under way
	// removes.
	ErrRuleTextRemovedLink = errors.New("a rule text is a link that is removed, not a file")
	// ErrRuleTextOutside: a named text is reached through a link out of the
	// checkout, or lies in git's own folder.
	ErrRuleTextOutside = errors.New("a rule text is not among the repository's own files")
	// ErrRuleTextHeld: a held decision names a text the change under way has
	// already changed.
	ErrRuleTextHeld = errors.New("a held decision's rule text is already changed")
	// ErrRuleTextHeldUntold: a held decision names a text git cannot say is
	// left as it was.
	ErrRuleTextHeldUntold = errors.New("whether a held decision's rule text is changed cannot be told")
)

// Why git cannot say whether a named text is changed. A TextRefusal carries one
// as its Cause.
var (
	ErrNoDefaultBranch = errors.New("git names no default branch to compare with")
	ErrNoCommonCommit  = errors.New("no commit in common with the default branch")
	ErrChangeUnread    = errors.New("git did not answer what is changed")
	ErrTextIgnored     = errors.New("git ignores the file and keeps no history of it")
	ErrTextUnlooked    = errors.New("git is told not to look at the file's changes")
)

// TextRefusal is a refusal about some of the named texts: Why is one of the
// sentinels above, and Paths the texts it is about. Every path in it has passed
// ValidFile and the secret scanner.
type TextRefusal struct {
	Why   error
	Paths []string
	// Untold are those of Paths git cannot answer for, and Cause why it
	// cannot.
	Untold []string
	Cause  error
}

func (r *TextRefusal) Error() string {
	s := r.Why.Error() + ": " + strings.Join(r.Paths, ", ")
	if r.Cause != nil {
		s += " (" + r.Cause.Error() + ")"
	}
	return s
}

// Unwrap is the sentinel, for errors.Is.
func (r *TextRefusal) Unwrap() error { return r.Why }

// textRefusal is the refusal why about paths, saying which of them are among
// untold, the texts git cannot answer for.
func textRefusal(why error, paths []string, untold map[string]error) *TextRefusal {
	r := &TextRefusal{Why: why, Paths: paths}
	for _, p := range paths {
		if cause := untold[p]; cause != nil {
			r.Untold, r.Cause = append(r.Untold, p), cause
		}
	}
	return r
}

// ruleIssueRe is an issue id as a declaration names it.
var ruleIssueRe = regexp.MustCompile(`^iss-[1-9][0-9]{0,31}$`)

// maxStatusBytes bounds the git answers that say which texts were edited.
const maxStatusBytes = 4 << 20

// DeclareRuleTexts judges m's declaration against the checkout dir sits in and
// returns m as it is to be recorded. asked is whether the repository asks for
// a declaration: where it does not, one that names nothing, or names texts left
// as they were with no issue, is recorded as it stands. A named text or issue
// that does not hold is refused either way. Where git shows every named text as
// edited by the change under way, m carries RuleTextsEdited. Where m is held
// for the facilitator (HeldFor), a named text that is changed, or that git
// cannot say is left as it was, is refused, so a held decision never carries
// the mark.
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
	ways, err := oneFileEach(root, texts)
	if err != nil {
		return Meta{}, err
	}
	var issue []byte
	if m.RuleIssue != "" {
		if issue, err = openIssue(root, m.RuleIssue); err != nil {
			return Meta{}, err
		}
	}
	var read []string
	for _, t := range texts {
		read = append(read, ways[t]...)
	}
	answers := readChanges(root, read)
	// left are the texts not shown as edited, and untold why git cannot say of
	// one of them. changed and unsure judge every name on the way, for a held
	// decision: unsure are those of onWay git cannot say are left.
	var left, changed, unsure []string
	untold, onWay := map[string]error{}, map[string]error{}
	for _, t := range texts {
		way := ways[t]
		var moved bool
		var why error
		for _, n := range way {
			edited, unknown := answers.of(n)
			moved = moved || edited
			if unknown != nil {
				why = unknown
			}
		}
		switch {
		case moved:
			changed = append(changed, t)
		case why != nil:
			unsure, onWay[t] = append(unsure, t), why
		}
		// The words are in the file the way ends at, so only a change there
		// rewords them. A link changed on the way still changes what is read
		// at the name, which a held decision may not do.
		if edited, unknown := answers.of(way[len(way)-1]); !edited {
			left = append(left, t)
			if unknown != nil {
				untold[t] = unknown
			}
		}
	}
	if m.HeldFor != "" {
		if len(changed) > 0 {
			return Meta{}, textRefusal(ErrRuleTextHeld, changed, nil)
		}
		if len(unsure) > 0 {
			return Meta{}, textRefusal(ErrRuleTextHeldUntold, unsure, onWay)
		}
	}
	m.RuleTextsEdited = len(left) == 0
	switch {
	case m.RuleTextsEdited:
	case m.RuleIssue == "":
		if asked {
			return Meta{}, textRefusal(ErrRuleIssueNeeded, left, untold)
		}
	default:
		var unlisted []string
		for _, t := range left {
			if !names(string(issue), t) {
				unlisted = append(unlisted, t)
			}
		}
		if len(unlisted) > 0 {
			return Meta{}, textRefusal(ErrRuleIssueSilent, unlisted, untold)
		}
	}
	return m, nil
}

// oneFileEach refuses a path that is not one file, in the working tree or, for
// a text the change under way removes, at the branch point. For each path it
// takes, it answers the names reading it passes (route), the file last.
func oneFileEach(root string, paths []string) (map[string][]string, error) {
	point, unknown := branchPoint(root)
	ways := make(map[string][]string, len(paths))
	var outside, patterns, folders, absent, removedLinks []string
	for _, p := range paths {
		if inGitFolder(p) {
			outside = append(outside, p)
			continue
		}
		abs := filepath.Join(root, filepath.FromSlash(p))
		_, err := os.Lstat(abs)
		switch {
		case err == nil:
			// Stat follows a link at the name, and fails on one that leads
			// nowhere or round in a circle.
			end, err := os.Stat(abs)
			if err != nil {
				absent = append(absent, p)
				continue
			}
			way, own := route(root, p)
			switch {
			case !own:
				outside = append(outside, p)
			case end.IsDir():
				folders = append(folders, p)
			case slices.ContainsFunc(way, func(n string) bool { return !asGitSpells(root, n) }):
				absent = append(absent, p)
			default:
				ways[p] = way
			}
			continue
		case strings.ContainsAny(p, "*?"):
			patterns = append(patterns, p)
			continue
		}
		// The entry's mode tells a stored link from a file: both are blobs.
		// git answers a name asked in another Unicode form with its own.
		entry, _ := gitutil.Run(root, "ls-tree", "-z", point, "--", ":(top,literal)"+p)
		head, name, _ := strings.Cut(strings.TrimSuffix(entry, "\x00"), "\t")
		if name != p {
			absent = append(absent, p)
			continue
		}
		switch mode, _, _ := strings.Cut(head, " "); mode {
		case "100644", "100755":
			ways[p] = []string{p}
		case "120000":
			removedLinks = append(removedLinks, p)
		case "040000":
			folders = append(folders, p)
		default:
			absent = append(absent, p)
		}
	}
	switch {
	case len(outside) > 0:
		return nil, &TextRefusal{Why: ErrRuleTextOutside, Paths: outside}
	case len(patterns) > 0:
		return nil, &TextRefusal{Why: ErrRuleTextPattern, Paths: patterns}
	case len(folders) > 0:
		return nil, &TextRefusal{Why: ErrRuleTextFolder, Paths: folders}
	case len(removedLinks) > 0:
		return nil, &TextRefusal{Why: ErrRuleTextRemovedLink, Paths: removedLinks}
	case len(absent) > 0:
		// A removed file is found at the branch point, so say where that is
		// not known.
		return nil, &TextRefusal{Why: ErrRuleTextAbsent, Paths: absent, Cause: unknown}
	}
	return ways, nil
}

// asGitSpells reports whether name, a file or link of the working tree, is
// written as git names it. A file system that folds letter case or Unicode form
// finds it under other spellings too, under which git reports no change.
func asGitSpells(root, name string) bool {
	exact := ":(top,literal)" + name
	if slices.Contains(listed(root, exact, "--cached"), name) {
		return true
	}
	// The index may hold this very file spelled otherwise.
	at := func(n string) os.FileInfo {
		fi, _ := os.Lstat(filepath.Join(root, filepath.FromSlash(n)))
		return fi
	}
	for _, held := range listed(root, ":(top,icase,literal)"+name, "--cached") {
		if os.SameFile(at(held), at(name)) {
			return false
		}
	}
	// git answers for a file the index lacks, but may repeat a folder's
	// spelling as it was asked, so the folders' own listings are read too.
	return slices.Contains(listed(root, exact, "--cached", "--others"), name) && !otherCase(root, name)
}

// listed is the names `git ls-files` answers for spec, none where git cannot
// answer.
func listed(root, spec string, which ...string) []string {
	args := append(append([]string{"ls-files", "-z"}, which...), "--", spec)
	out, err := gitutil.RunCappedAsStored(root, maxStatusBytes, args...)
	if err != nil {
		return nil
	}
	return strings.Split(out, "\x00")
}

// otherCase reports whether a folder on the way to name lists that part of it
// in another letter case only.
func otherCase(root, name string) bool {
	dir := root
	for _, part := range strings.Split(name, "/") {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return true
		}
		if !slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == part }) &&
			slices.ContainsFunc(entries, func(e os.DirEntry) bool { return strings.EqualFold(e.Name(), part) }) {
			return true
		}
		dir = filepath.Join(dir, part)
	}
	return false
}

// inGitFolder reports whether p passes through a folder git keeps for itself,
// in any letter case, since a file system may not tell them apart.
func inGitFolder(p string) bool {
	return slices.ContainsFunc(strings.Split(p, "/"), func(seg string) bool { return strings.EqualFold(seg, ".git") })
}

// maxLinkHops ends a walk along links that change while it reads them; a path
// the file system has followed meets fewer.
const maxLinkHops = 255

// route is the names reading the file at p passes, relative to the checkout:
// each link met on the way, at a folder or at the name, then the file read. It
// takes one part of the path at a time, so no link is resolved unseen. own is
// false where the way enters git's folder, ends out of the checkout, or meets a
// link out of it, one that leads back included. A link out of it that only
// spells the checkout's own place (leadsAbove) is no part of the way.
func route(root, p string) (way []string, own bool) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, false
	}
	// at holds no link, so Join takes a ".." from where the links led.
	at, left, met := realRoot, strings.Split(p, "/"), 0
	for len(left) > 0 {
		next := filepath.Join(at, left[0])
		left = left[1:]
		rel, inside := within(realRoot, next)
		if inside && inGitFolder(rel) {
			return nil, false
		}
		fi, err := os.Lstat(next)
		if err != nil {
			return nil, false
		}
		if fi.Mode()&os.ModeSymlink == 0 {
			at = next
			continue
		}
		if met++; met > maxLinkHops {
			return nil, false
		}
		switch {
		case inside:
			way = append(way, rel)
		case !leadsAbove(next, realRoot):
			return nil, false
		}
		target, err := os.Readlink(next)
		if err != nil {
			return nil, false
		}
		if filepath.IsAbs(target) {
			at = string(filepath.Separator)
		}
		left = append(strings.Split(filepath.ToSlash(target), "/"), left...)
	}
	rel, inside := within(realRoot, at)
	if !inside {
		return nil, false
	}
	return append(way, rel), true
}

// within is abs as a path below realRoot, "." for realRoot itself, and whether
// it is one.
func within(realRoot, abs string) (string, bool) {
	rel, err := filepath.Rel(realRoot, abs)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// leadsAbove reports whether the link at abs leads to the checkout's root or to
// a folder above it, as a link a temporary folder sits under does.
func leadsAbove(abs, realRoot string) bool {
	end, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return false
	}
	_, above := within(end, realRoot)
	return above
}

// branchPoint is the commit this branch left the default branch at. Where git
// names none, it is HEAD, and the error is why.
func branchPoint(root string) (string, error) {
	def := gitutil.DefaultRef(root)
	if def == "" {
		return "HEAD", ErrNoDefaultBranch
	}
	// git exits 1, saying nothing, where the two share no commit it holds.
	out, none, err := gitutil.RunCappedExitOneAsStored(root, maxStatusBytes, "merge-base", def, "HEAD")
	base := strings.TrimSpace(string(out))
	switch {
	case err != nil:
		return "HEAD", fmt.Errorf("%w: %w", ErrChangeUnread, err)
	case none:
		return "HEAD", ErrNoCommonCommit
	case base == "":
		return "HEAD", ErrChangeUnread
	}
	return base, nil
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

// changes is git's answer on which names the change under way edits: committed
// on this branch since it left the default branch, or staged, unstaged or
// untracked in the working tree.
type changes struct {
	edited map[string]bool
	// ignored are the paths git ignores, a folder's ending in "/".
	ignored []string
	// unlooked are the files flagged skip-worktree or assume-unchanged, whose
	// changes status does not list.
	unlooked map[string]bool
	// unknown is why a name not shown as edited cannot be called left.
	unknown error
}

// readChanges asks git about paths. A read that fails leaves what the others
// show as edited, and nothing else can then be called left.
func readChanges(root string, paths []string) changes {
	specs := make([]string, len(paths))
	for i, p := range paths {
		specs[i] = ":(top,literal)" + p
	}
	c := changes{edited: map[string]bool{}, unlooked: map[string]bool{}}
	base, unknown := branchPoint(root)
	if unknown == nil {
		args := append([]string{"diff", "--name-only", "-z", "--no-renames", "--no-ext-diff", "--no-textconv", base, "HEAD", "--"}, specs...)
		out, err := gitutil.RunCappedAsStored(root, maxStatusBytes, args...)
		if err != nil {
			unknown = fmt.Errorf("%w: %w", ErrChangeUnread, err)
		}
		for _, p := range strings.Split(out, "\x00") {
			c.edited[p] = true
		}
	}
	entries, err := gitutil.Status(root, maxStatusBytes, gitutil.StatusOptions{Ignored: true, Pathspecs: specs})
	if err != nil && unknown == nil {
		unknown = fmt.Errorf("%w: %w", ErrChangeUnread, err)
	}
	for _, e := range entries {
		if e.XY == "!!" {
			c.ignored = append(c.ignored, e.Path)
			continue
		}
		c.edited[e.Path] = true
		c.edited[e.Orig] = true
	}
	// A tag of S is skip-worktree, and one in lower case assume-unchanged.
	listed, err := gitutil.RunCappedAsStored(root, maxStatusBytes, append([]string{"ls-files", "-z", "-v", "--"}, specs...)...)
	if err != nil && unknown == nil {
		unknown = fmt.Errorf("%w: %w", ErrChangeUnread, err)
	}
	for _, rec := range strings.Split(listed, "\x00") {
		if len(rec) > 2 && (rec[0] == 'S' || rec[0] >= 'a' && rec[0] <= 'z') {
			c.unlooked[rec[2:]] = true
		}
	}
	c.unknown = unknown
	return c
}

// of is the answer on name: edited, or else left as it was where unknown is
// nil, or else not to be told, for the reason unknown.
func (c changes) of(name string) (edited bool, unknown error) {
	switch {
	case c.edited[name]:
		return true, nil
	case c.unknown != nil:
		return false, c.unknown
	case c.unlooked[name]:
		return false, ErrTextUnlooked
	case slices.ContainsFunc(c.ignored, func(i string) bool {
		return i == name || strings.HasSuffix(i, "/") && strings.HasPrefix(name, i)
	}):
		return false, ErrTextIgnored
	}
	return false, nil
}
