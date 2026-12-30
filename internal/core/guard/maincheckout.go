package guard

// The main checkout (itd-148 criterion 1, dcn-2612261011397613). Agents work in
// linked worktrees: an agent's write to a tracked file in a repository's main
// checkout, or a command that moves its history or branch, is refused, whoever
// else is working there, and for a sub-agent as for its session. That is what
// keeps several agents from switching one tree under each other (iss-213) and
// stops a command whose shell folder jumped back there (iss-2608230847432285).
// Only an agent's calls are judged, since a person's terminal runs no hook. It
// is a mistake filter on the guard's rung (adr-42): what it cannot place it
// does not refuse, so a program that writes files the line does not name, and a
// command whose directory the line does not fix, pass.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// mainCheckoutEntryID is the reserved id the refusal carries. No registry
	// entry may claim it.
	mainCheckoutEntryID = "main-checkout"
	familyMainCheckout  = "main checkout"

	// mainGitBudget bounds all the git questions one judgement asks. A question
	// past it is unanswered, and what is unanswered is not refused.
	mainGitBudget = 3 * time.Second
	// mainListCap bounds the listing of the tracked files under one path. A
	// longer list is not read in part: the question is unanswered.
	mainListCap = 32 << 20
	// mainNameCap bounds the characters of a file's name a refusal prints.
	mainNameCap = 120
)

// mainGit asks git one question; a test answers it.
var mainGit = gitutil.RunCappedContext

// MainCheckouts is what the front door tells the guard of the checkouts it
// protects. Which trees those are depends on what abcd manages, which this
// package does not judge.
type MainCheckouts struct {
	// At is the protected main checkout a write to the absolute path lands in,
	// its root and the path as the kernel opens it; ok is false elsewhere.
	At func(path string) (root, at string, ok bool)
	// Route is the command that makes a worktree for the repository at root.
	Route func(root string) string
}

// ProtectingMainCheckouts returns the registry refusing, too, what a line
// changes in a checkout m protects. The front door that judges an agent's
// commands attaches it.
func (r Registry) ProtectingMainCheckouts(m MainCheckouts) Registry {
	r.mains = &m
	return r
}

// MainUnjudged is what a front door says where git left the judgement of a
// main checkout unmade, so that a change nothing refused is not read as one
// that was checked.
const MainUnjudged = "git could not answer in full, so whether this changes a main checkout was not judged"

// FileWrite is the refusal of a host file tool's write to a file, given as each
// reading of its absolute path; refused is false where none names a tracked
// file of a protected checkout, and unjudged where git did not answer that. It
// is the shell rule's own refusal, for a write no command line spells.
func (m MainCheckouts) FileWrite(readings ...string) (message string, refused, unjudged bool) {
	ctx, cancel := context.WithTimeout(context.Background(), mainGitBudget)
	defer cancel()
	j := mainJudge{m: &m, ctx: ctx, unjudged: new(bool)}
	for _, path := range readings {
		if root, rel, ok := j.tracked(pathUse{path: path, ok: true}); ok {
			sig := j.mainCheckoutRefusal(root, "writes the tracked file "+quotedName(rel))
			return Registry{}.decide(verdicts{signals: []payloadSignal{sig}}).Message, true, false
		}
	}
	return "", false, *j.unjudged
}

// mainJudge is one judgement. ctx is what its git questions share, unjudged
// records that git left one of them unanswered, and made is the folders the
// line has made a repository in so far.
type mainJudge struct {
	rc       *readCtx
	m        *MainCheckouts
	ctx      context.Context
	unjudged *bool
	made     *[]madeRepo
}

// madeRepo is a folder the line makes a repository in; cloned marks one a
// clone makes, which may fail.
type madeRepo struct {
	dir    string
	cloned bool
}

// mainCheckoutRefusal is the block of the change what, in the checkout at root.
func (j mainJudge) mainCheckoutRefusal(root, what string) payloadSignal {
	return payloadSignal{
		id:      mainCheckoutEntryID,
		verdict: VerdictBlock,
		family:  familyMainCheckout,
		reason: "Agents work in a worktree of their own, never in a repository's main checkout, and this " + what +
			" in the main checkout at " + termsafe.Sanitize(fsutil.RedactHome(root)) +
			". A shell's folder can jump back there: check `pwd`.",
		successor: fmt.Sprintf("`%s`, which makes your worktree and prints its path; then name that path in each command (`git -C <path> …`, or an absolute path). "+
			"The person can make this change in their own terminal.", j.m.Route(root)),
	}
}

// born reports whether the repository at dir has a commit: one with none has no
// worktree to work in instead.
func (j mainJudge) born(dir string) bool {
	_, ok := j.git(dir, "rev-parse", "-q", "--verify", "HEAD")
	return ok
}

// mainCheckoutSignal is the refusal of the first change v's line makes in a
// protected checkout, read where the reading placed each command; unjudged
// reports that nothing was refused and git left a question unanswered.
func (r Registry) mainCheckoutSignal(rc *readCtx, line []placedSeg, v verdicts) (sig payloadSignal, refused, unjudged bool) {
	ctx, cancel := context.WithTimeout(context.Background(), mainGitBudget)
	defer cancel()
	j := mainJudge{rc: rc, m: r.mains, ctx: ctx, unjudged: new(bool), made: new([]madeRepo)}
	for _, p := range placedLine(line, v.segs) {
		// A clone may fail, so its folder is a repository of its own only for
		// what `&&` joins to it.
		if !p.seg.afterAnd {
			*j.made = slices.DeleteFunc(*j.made, func(m madeRepo) bool { return m.cloned })
		}
		for _, st := range p.states {
			if what, root, ok := j.change(p.seg, st); ok {
				return j.mainCheckoutRefusal(root, what), true, false
			}
		}
	}
	return payloadSignal{}, false, *j.unjudged
}

// markElsewhere marks each command of a string that a wrapper runs from
// another folder, and of the strings such a command runs in turn. The rule
// does not place those: only what they name whole is judged. A string follows
// the command that carries it, so one pass reaches every depth.
func markElsewhere(segs []segment) {
	for i, s := range segs {
		if c := s.carrier - 1; c >= 0 && c < i {
			segs[i].elsewhere = segs[c].elsewhere || changesFolder(segs[c], lastSite(segs[c]))
		}
	}
}

// change is what segment s, run in st, changes in a protected checkout.
func (j mainJudge) change(s segment, st *shellState) (what, root string, ok bool) {
	if s.elsewhere {
		st = st.unresolved()
	}
	gitSite := false
	for _, a := range commandSites(s) {
		if isUnknown(s.tokens[a.idx]) {
			continue
		}
		switch writerName(s.tokens[a.idx]) {
		case "git":
			gitSite = true
			if what, root, ok = j.gitAct(s, wrappedState(j.rc, s, st, a.idx), a.idx); ok {
				return what, root, true
			}
		case "gh":
			if what, root, ok = j.ghAct(s, wrappedState(j.rc, s, st, a.idx), a.idx); ok {
				return what, root, true
			}
		}
	}
	return j.fileWrite(s, st, gitSite)
}

// fileWrite is the tracked file s writes or removes by a redirection or a
// writer the guard lists. A git command's own paths are gitAct's to read, so
// of its segment only the redirections are read here.
func (j mainJudge) fileWrite(s segment, st *shellState, gitSite bool) (what, root string, ok bool) {
	// touch changes no content and mkdir makes no file, so neither is a write
	// to a tracked file.
	// The redirections are the shell's, opened in its own folder; a writer's
	// paths are read in the folder its wrappers leave it.
	var uses []pathUse
	for _, w := range redirectWrites(j.rc, s, st) {
		uses = append(uses, pathUse{path: w.path, ok: w.ok})
	}
	if sites := commandSites(s); !gitSite && len(sites) > 0 && len(sitesNamed(s, "touch")) == 0 && len(sitesNamed(s, "mkdir")) == 0 {
		writer := s
		writer.redirects = nil
		uses = append(uses, pathUses(j.rc, writer, wrappedState(j.rc, s, st, sites[0].idx))...)
	}
	for _, u := range uses {
		// A link to a file changes nothing in it, and a find or an rsync
		// judged by its starting point does not say which files go.
		if !u.ok || u.linked || u.bound {
			continue
		}
		if root, rel, ok := j.tracked(u); ok {
			verb := "writes"
			if u.remove {
				verb = "removes"
			}
			return verb + " the tracked file " + quotedName(rel), root, true
		}
	}
	return "", "", false
}

// quotedName is a file's name as a refusal prints it. The repository's author
// chose it, so it is set off in quotes, its control characters escaped and its
// length capped: it reads as a name, never as the guard's own words.
func quotedName(name string) string {
	if runes := []rune(name); len(runes) > mainNameCap {
		return strconv.Quote(string(runes[:mainNameCap])) + "…"
	}
	return strconv.Quote(name)
}

// tracked is the first file git tracks that u changes, in a protected checkout
// with a commit.
func (j mainJudge) tracked(u pathUse) (root, rel string, ok bool) {
	// A removal takes the link a path ends in, not what the link points to,
	// unless a slash after the name goes through it.
	path, link := u.path, ""
	if u.remove && u.glob == "" && !strings.HasSuffix(u.written, "/") {
		if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			path, link = filepath.Dir(path), filepath.Base(path)
		}
	}
	root, at, ok := j.m.At(path)
	if !ok {
		return "", "", false
	}
	at = filepath.Join(at, link)
	below, err := filepath.Rel(root, at)
	if err != nil || below == ".." || strings.HasPrefix(below, ".."+string(filepath.Separator)) {
		return "", "", false
	}
	below = filepath.ToSlash(below)
	magic := ":(literal)"
	fold := approveFoldsCase()
	if fold {
		magic = ":(literal,icase)"
	}
	files := j.files(root, magic+below)
	if len(files) == 0 || !j.born(root) {
		return "", "", false
	}
	same := func(a, b string) bool { return a == b || fold && strings.EqualFold(a, b) }
	if u.glob == "" && same(files[0], below) && len(files) == 1 {
		return root, files[0], true
	}
	// A directory holding tracked files. Only a removal of it, or a tree
	// placed over or into it, changes them.
	dir := below
	if dir == "." {
		dir = ""
	} else {
		dir += "/"
	}
	for _, f := range files {
		if len(f) <= len(dir) || !same(f[:len(dir)], dir) {
			continue
		}
		under := f[len(dir):]
		first, _, _ := strings.Cut(under, "/")
		switch {
		case u.glob != "":
			if shellGlobMatch(u.glob, first) {
				return root, f, true
			}
		case u.remove:
			return root, f, true
		case u.tree && u.in:
			// What lands in the directory lands under a source's own name: a
			// tracked file is changed where a name the line spells is it.
			// Names no line spells are not told, so nothing is refused.
			if slices.ContainsFunc(u.homeNames, func(h homeName) bool {
				return !strings.Contains(h.pattern, "*") && same(under, h.pattern)
			}) {
				return root, f, true
			}
		}
	}
	return "", "", false
}

// ask asks one read-only git question in dir, ok false where git gave no
// answer, and returns what git wrote as it wrote it.
func (j mainJudge) ask(dir string, args ...string) (string, bool) {
	out, err := mainGit(j.ctx, dir, mainListCap, args...)
	// Exit status 1 is git's plain no, where a question has one: a listing has
	// none. Any other failure, a run out of time or an answer past the cap
	// included, leaves the question unanswered.
	if err != nil && (gitutil.ExitCode(err) != 1 || args[0] == "ls-files") {
		*j.unjudged = true
	}
	return out, err == nil
}

// git is ask for an answer of one line.
func (j mainJudge) git(dir string, args ...string) (string, bool) {
	out, ok := j.ask(dir, args...)
	return strings.TrimSpace(out), ok
}

// files is the tracked files the pathspecs name, as dir sees them. A name may
// begin with a space, so the list is not trimmed.
func (j mainJudge) files(dir string, specs ...string) []string {
	out, ok := j.ask(dir, append([]string{"ls-files", "-z", "--"}, specs...)...)
	if !ok || out == "" {
		return nil
	}
	return strings.Split(strings.TrimRight(out, "\x00"), "\x00")
}

// ghAct is `gh pr checkout`, which switches the branch of the tree it runs in.
func (j mainJudge) ghAct(s segment, st *shellState, idx int) (what, root string, ok bool) {
	words := s.tokens[idx+1:]
	if len(words) < 2 || words[0] != "pr" || words[1] != "checkout" || !st.dirOK || st.dir == "" ||
		slices.Contains(words, "--help") || slices.Contains(words, "-h") {
		return "", "", false
	}
	if root, ok = j.standing(st.dir); !ok {
		return "", "", false
	}
	return "`gh pr checkout` switches its branch", root, true
}

// standing is the protected checkout a command run in dir works in. A folder
// that is not there when the line is judged (a worktree or a clone the line
// makes first) is one whose repository the guard cannot tell. A folder of the
// local tier is the checkout's like any other, unless it lies in a bare
// repository of its own or the line makes a repository there.
func (j mainJudge) standing(dir string) (root string, ok bool) {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return "", false
	}
	root, at, ok := j.m.At(dir)
	if !ok {
		return "", false
	}
	if rel, ok := inTier(root, at); ok && (bareRepository(root, at) || j.ownRepository(root, rel)) {
		return "", false
	}
	return root, true
}

// inTier is at, below the checkout at root, where it lies in its local tier.
func inTier(root, at string) (rel string, ok bool) {
	rel, err := filepath.Rel(root, at)
	if err != nil {
		return "", false
	}
	_, ok = fsutil.RelWithin(filepath.FromSlash(localtier.RelDir), rel, approveFoldsCase())
	return rel, ok
}

// bareRepository reports whether at, a folder below root, lies in a bare
// repository of its own: git run there acts on it, though no `.git` marks it.
func bareRepository(root, at string) bool {
	is := func(dir, name string, folder bool) bool {
		fi, err := os.Stat(filepath.Join(dir, name))
		return err == nil && fi.IsDir() == folder
	}
	for dir := at; len(dir) > len(root); dir = filepath.Dir(dir) {
		if is(dir, "HEAD", false) && is(dir, "objects", true) && is(dir, "refs", true) {
			return true
		}
	}
	return false
}

// ownRepository reports whether rel, a folder of root's local tier, lies in
// one the line has made a repository in: git run there
// acts on that repository, which is not there yet when the line is judged.
func (j mainJudge) ownRepository(root, rel string) bool {
	fold := approveFoldsCase()
	return slices.ContainsFunc(*j.made, func(m madeRepo) bool {
		_, at, ok := j.m.At(m.dir)
		if !ok {
			return false
		}
		made, ok := inTier(root, at)
		if !ok {
			return false
		}
		_, in := fsutil.RelWithin(made, rel, fold)
		return in
	})
}

// makes notes the folder that a `git init` or a `git clone`, the subcommand at
// i run in dir, makes a repository in. Where the line names a folder it does
// not fix, the repository is elsewhere for all the guard knows, and none is
// noted.
func (j mainJudge) makes(s segment, st *shellState, dir string, i int) {
	valued := []string{"-b", "--initial-branch", "--template", "--separate-git-dir", "--object-format", "--ref-format"}
	want := 1
	if s.tokens[i] == "clone" {
		valued = append(valued, "-o", "--origin", "--branch", "-u", "--upload-pack", "--reference",
			"--reference-if-able", "--depth", "--shallow-since", "--shallow-exclude", "-c", "--config",
			"--server-option", "-j", "--jobs", "--filter", "--bundle-uri")
		want = 2
	}
	var operands []int
	for k := i + 1; k < len(s.tokens); k++ {
		switch t := s.tokens[k]; {
		case slices.Contains(valued, t):
			k++
		case !strings.HasPrefix(t, "-"):
			operands = append(operands, k)
		}
	}
	switch {
	case len(operands) >= want:
		at := *st
		at.dir, at.dirOK = dir, true
		named, known := at.resolveToken(j.rc, s, operands[want-1])
		if !known {
			return
		}
		dir = named
	case want == 2:
		// A clone given no folder makes one that is not there yet.
		return
	}
	*j.made = append(*j.made, madeRepo{dir: dir, cloned: want == 2})
}

// gitCall is one git command in a protected checkout: the directory it runs
// in, its subcommand and the words after it.
type gitCall struct {
	mainJudge
	s    segment
	st   *shellState
	dir  string
	from int
	args []string
}

// gitAct is the change the git command at idx makes: the tree it acts on is
// the one -C names, else the one it runs in.
func (j mainJudge) gitAct(s segment, st *shellState, idx int) (what, root string, ok bool) {
	// A git directory or working tree named by the environment is another tree
	// the guard does not follow.
	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE"} {
		if _, set := st.vars[name]; set {
			return "", "", false
		}
		for _, t := range s.tokens[:idx] {
			if n, _, is := assignment(t); is && n == name {
				return "", "", false
			}
		}
	}
	dir, known := st.dir, st.dirOK && st.dir != ""
	i := idx + 1
	for ; i < len(s.tokens) && strings.HasPrefix(s.tokens[i], "-"); i++ {
		switch t := s.tokens[i]; {
		case isUnknown(t), strings.ContainsRune(t, varMark):
			return "", "", false
		case t == "-C":
			i++
			at := *st
			at.dir, at.dirOK = dir, known
			if dir, known = at.resolveToken(j.rc, s, i); !known {
				return "", "", false
			}
		case t == "--git-dir", t == "--work-tree", strings.HasPrefix(t, "--git-dir="), strings.HasPrefix(t, "--work-tree="),
			t == "--help", t == "--version":
			return "", "", false
		case gitValueOptions[t]:
			i++
		}
	}
	if !known || i >= len(s.tokens) || isUnknown(s.tokens[i]) {
		return "", "", false
	}
	sub := s.tokens[i]
	if sub == "init" || sub == "clone" {
		j.makes(s, st, dir, i)
		return "", "", false
	}
	if root, ok = j.standing(dir); !ok {
		return "", "", false
	}
	c := gitCall{mainJudge: j, s: s, st: st, dir: dir, from: i + 1, args: s.tokens[i+1:]}
	if len(c.args) > 0 && (c.args[0] == "--help" || c.args[0] == "-h") {
		return "", "", false
	}
	if what = c.judge(sub); what == "" {
		return "", "", false
	}
	if !j.born(dir) {
		return "", "", false
	}
	return what, root, true
}

// flag reports whether an option before `--` is one of names.
func (c gitCall) flag(names ...string) bool {
	for _, a := range c.args {
		if a == "--" {
			return false
		}
		if slices.Contains(names, a) {
			return true
		}
	}
	return false
}

// options is the subcommand's words as git reads its options (gitOpts):
// bundled short options, abbreviations and values.
func (c gitCall) options() optRead {
	r, _ := writerArgs{s: c.s}.gitRead(c.from - 1)
	return r
}

// words is the operands: the words that are not options, before and after
// `--`, and whether there is a `--`. valued names the options whose value is
// the next word.
func (c gitCall) words(valued ...string) (before, after []string, dashed bool) {
	for i := 0; i < len(c.args); i++ {
		switch a := c.args[i]; {
		case dashed:
			after = append(after, a)
		case a == "--":
			dashed = true
		case slices.Contains(valued, a):
			i++
		case strings.HasPrefix(a, "-") && a != "-":
		default:
			before = append(before, a)
		}
	}
	return before, after, dashed
}

// fixed reports whether the line spells every word of words.
func fixed(words []string) bool {
	return !slices.ContainsFunc(words, func(w string) bool {
		return isUnknown(w) || strings.ContainsRune(w, varMark)
	})
}

// changesFiles is a command that rewrites the tracked files its pathspecs
// name, "" where they name none or the line does not spell them.
func (c gitCall) changesFiles(sub string, specs []string) string {
	if len(specs) == 0 || !fixed(specs) {
		return ""
	}
	files := c.files(c.dir, specs...)
	if len(files) == 0 {
		return ""
	}
	return "`git " + sub + "` rewrites the tracked file " + quotedName(files[0])
}

// branch is the branch checked out, "" where HEAD is detached.
func (c gitCall) branch() string {
	out, _ := c.git(c.dir, "symbolic-ref", "-q", "--short", "HEAD")
	return out
}

// onDefault is the default branch where it is the one checked out.
func (c gitCall) onDefault() (string, bool) {
	name := c.branch()
	ref := gitutil.DefaultRefContext(c.ctx, c.dir)
	ref = strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(ref, "refs/remotes/origin/"), "refs/heads/"), "origin/")
	return name, name != "" && name == ref
}

// ancestor reports whether HEAD is an ancestor of rev, so that moving to rev
// is a fast-forward.
func (c gitCall) ancestor(rev string) bool {
	_, ok := c.git(c.dir, "merge-base", "--is-ancestor", "HEAD", rev)
	return ok
}

// fastForwards reports a merge or a rebase that can only fast-forward the
// default branch to its own upstream.
func (c gitCall) fastForwards(ffOnly bool) bool {
	name, on := c.onDefault()
	if !on || c.flag("--no-ff", "--squash", "--abort", "--continue", "--onto") {
		return false
	}
	targets, after, _ := c.words("-m", "-s", "-X", "--strategy")
	if len(targets) > 1 || len(after) > 0 {
		return false
	}
	target := "@{upstream}"
	if len(targets) == 1 {
		target = targets[0]
	}
	if !slices.Contains([]string{"@{upstream}", "@{u}", name + "@{upstream}", name + "@{u}", "origin/" + name,
		"refs/remotes/origin/" + name, "FETCH_HEAD"}, target) {
		return false
	}
	return ffOnly || c.ancestor(target)
}

// pulls reports a pull that does anything but fast-forward the default branch.
func (c gitCall) pulls() bool {
	name, on := c.onDefault()
	if name == "" {
		return true
	}
	if !on || c.flag("--no-ff", "--squash") {
		return true
	}
	words, _, _ := c.words("-s", "-X", "--strategy", "--depth", "-o", "--upload-pack", "-j", "--jobs")
	if len(words) > 2 || len(words) == 2 && words[1] != name && words[1] != "refs/heads/"+name {
		return true
	}
	if c.flag("--ff-only") {
		return false
	}
	// With nothing of its own on the branch, every pull is a fast-forward. A
	// branch never fetched has nothing to count against, and refuses nothing.
	upstream := "refs/remotes/origin/" + name
	if _, ok := c.git(c.dir, "rev-parse", "-q", "--verify", upstream); !ok {
		return false
	}
	out, ok := c.git(c.dir, "rev-list", "--count", upstream+"..HEAD")
	return ok && out != "0"
}

// judge is what the subcommand changes, in the words the refusal uses, "" for
// nothing.
func (c gitCall) judge(sub string) string {
	moves := func(how string) string { return "`git " + sub + "` " + how }
	const history, branch = "moves its history", "switches its branch"
	switch sub {
	case "commit":
		if c.flag("--dry-run") {
			return ""
		}
		return moves(history)
	case "cherry-pick", "revert", "am":
		if c.flag("--quit", "--show-current-patch") {
			return ""
		}
		return moves(history)
	case "merge":
		if c.flag("--quit") || c.fastForwards(c.flag("--ff-only")) {
			return ""
		}
		return moves(history)
	case "rebase":
		if c.flag("--quit", "--show-current-patch") || c.fastForwards(false) {
			return ""
		}
		return moves(history)
	case "pull":
		if c.pulls() {
			return moves("does more than fast-forward its default branch")
		}
	case "switch":
		words, _, _ := c.words()
		if !c.flag("-c", "-C", "--create", "--force-create", "--detach", "-d", "--orphan", "--discard-changes", "-f") &&
			(len(words) == 0 || len(words) == 1 && words[0] == c.branch()) {
			return ""
		}
		return moves(branch)
	case "checkout":
		return c.checkout()
	case "restore":
		r := c.options()
		if r.has('S', "staged") && !r.has('W', "worktree") {
			return ""
		}
		specs := make([]string, 0, len(r.operands))
		for _, i := range r.operands {
			specs = append(specs, c.s.tokens[i])
		}
		return c.changesFiles(sub, specs)
	case "reset":
		return c.reset()
	case "rm":
		if c.flag("--cached", "-n", "--dry-run") {
			return ""
		}
		before, after, _ := c.words()
		return c.changesFiles(sub, append(before, after...))
	case "mv":
		before, after, _ := c.words()
		operands := append(before, after...)
		if c.flag("-n", "--dry-run") || len(operands) < 2 {
			return ""
		}
		return c.changesFiles(sub, operands[:len(operands)-1])
	case "stash":
		verb := "push"
		if len(c.args) > 0 && !strings.HasPrefix(c.args[0], "-") {
			verb = c.args[0]
		}
		if slices.Contains([]string{"push", "save", "pop", "apply", "branch"}, verb) {
			return moves("rewrites its tracked files")
		}
	case "apply":
		// --cached writes the index alone; --check and the reports turn
		// applying off, unless --apply turns it on again (git-apply(1)).
		r := c.options()
		report := r.has(0, "check") || r.has(0, "stat") || r.has(0, "numstat") || r.has(0, "summary")
		if r.has(0, "cached") || report && !r.has(0, "apply") {
			return ""
		}
		// From a folder below the root git applies only what lies below that
		// folder, and nothing below the local tier is tracked.
		if root, at, ok := c.m.At(c.dir); ok {
			if _, in := inTier(root, at); in {
				return ""
			}
		}
		return moves("applies a patch to its tracked files")
	case "branch":
		if !c.flag("-m", "-M", "--move") {
			return ""
		}
		words, _, _ := c.words()
		if len(words) == 1 || len(words) == 2 && words[0] == c.branch() {
			return moves("renames its branch")
		}
	case "bisect":
		if len(c.args) > 0 && !slices.Contains([]string{"log", "view", "visualize", "terms", "help"}, c.args[0]) {
			return moves(branch)
		}
	case "symbolic-ref":
		words, _, _ := c.words("-m")
		if len(words) == 2 && words[0] == "HEAD" {
			return moves(branch)
		}
	case "update-ref":
		words, _, _ := c.words("-m")
		if len(words) > 0 && (words[0] == "HEAD" || words[0] == "refs/heads/"+c.branch()) {
			return moves(history)
		}
	}
	return c.writes(sub)
}

// writes is a tracked file the subcommand writes at a path its words name, as
// the write model reads them: what a patch changes, a diff's --output.
func (c gitCall) writes(sub string) string {
	at := *c.st
	at.dir = c.dir
	a := writerArgs{rc: c.rc, s: c.s, st: &at, from: c.from - 1}
	for _, w := range a.gitTargets() {
		if !w.ok {
			continue
		}
		if _, rel, ok := c.tracked(pathUse{path: w.path, ok: true}); ok {
			return "`git " + sub + "` writes the tracked file " + quotedName(rel)
		}
	}
	return ""
}

// checkout is `git checkout`: a switch of branch, or a restore of paths.
func (c gitCall) checkout() string {
	if c.flag("-b", "-B", "--orphan", "--detach", "-d") {
		return "`git checkout` switches its branch"
	}
	if c.flag("-f", "--force") {
		return "`git checkout -f` discards its uncommitted changes"
	}
	before, after, dashed := c.words("--conflict", "--pathspec-from-file")
	switch {
	case dashed:
		return c.changesFiles("checkout", after)
	case len(before) == 0:
		return ""
	case len(before) == 1 && (before[0] == "HEAD" || before[0] == c.branch()):
		return ""
	}
	if !fixed(before) {
		return "`git checkout` switches its branch or rewrites tracked files"
	}
	if _, isRev := c.git(c.dir, "rev-parse", "-q", "--verify", before[0]+"^{commit}"); !isRev {
		if what := c.changesFiles("checkout", before); what != "" {
			return what
		}
	}
	// A name that is no commit yet may still be one git finds on a remote.
	return "`git checkout` switches its branch"
}

// reset is `git reset`: it moves the branch where it names another commit, and
// rewrites files with --hard, --merge or --keep. Unstaging changes neither.
func (c gitCall) reset() string {
	if c.flag("--hard", "--merge", "--keep") {
		return "`git reset` rewrites its tracked files"
	}
	// With paths, before or after `--`, reset only unstages them.
	words, after, _ := c.words()
	if len(words) != 1 || len(after) > 0 || !fixed(words) {
		return ""
	}
	rev, ok := c.git(c.dir, "rev-parse", "-q", "--verify", words[0]+"^{commit}")
	if !ok {
		return "" // a path to unstage
	}
	if head, ok := c.git(c.dir, "rev-parse", "-q", "--verify", "HEAD"); !ok || head == rev {
		return ""
	}
	return "`git reset` moves its history"
}
