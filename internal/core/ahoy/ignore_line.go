package ahoy

// The line /.abcd/ in abcd's .gitignore block keeps all of .abcd/ out of git.
// Taking it away lets git commit what it hid, so it is asked as its own
// question, on the pattern of the commit-checks offer (commit_checks.go):
//
//   - It is asked only where the input is a terminal, naming the files git
//     would stop ignoring: --yes never gives the yes, and off a terminal it is
//     never put. Its category is never asked as an approval. The terminal test
//     is a check against mistakes and not a wall: a program that gives the run
//     a pseudo-terminal passes it.
//   - It is asked only where git confirms which files the yes uncovers and that
//     abcd's local folder stays ignored (wouldUncover).
//   - Until the yes, abcd's block stays where it stands and git ignores what it
//     did, and the report says so.
//   - A yes holds for the block the question showed.
//   - A block that is already narrow is left narrow, unasked.

import (
	"context"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// IgnoreLine covers taking the line /.abcd/ out of abcd's .gitignore block.
const IgnoreLine GapCategory = "ignore-line"

// IgnoreLineGapID is the offer to replace the line.
const IgnoreLineGapID = "visibility.ignore_line"

// ignoreLineAsk is the question the offer ends on.
const ignoreLineAsk = "Replace the line /.abcd/, so git stops ignoring abcd's records?"

// visibilityDefault is the visibility the setup plan takes where none is set.
const visibilityDefault = "private"

// recordTiers are the folders below .abcd/ that hold records. A file git
// tracks in one of them is what says a repository commits its records; a
// tracked settings file beside them says nothing of the kind.
var recordTiers = []string{".abcd/development", ".abcd/work", ".abcd/memory"}

// ignoreLineNamed is how many files are named; the rest are counted.
const ignoreLineNamed = 3

// ignoreListMax caps the listing of the files below the ignored folders.
const ignoreListMax = 16 << 20

// ignorePlan is what abcd's block in .gitignore takes for one visibility here.
type ignorePlan struct {
	// entries is what any run that writes the block writes.
	entries []string
	// replace is set where the block holds the full line and the visibility's
	// rules would take it away: entries keeps the block's own lines, and
	// replace is written only on the person's own yes.
	replace []string
	// records is set where the visibility is public and git tracks a record.
	records bool
	// held is the patterns abcd's block holds now.
	held []string
}

// planIgnoreBlock reads .gitignore and git, and writes nothing. was is the
// visibility saved before this run. The line needs no keeping where a line
// outside abcd's block already covers .abcd/.
func planIgnoreBlock(cwd, visibility, was string) ignorePlan {
	_, inside, outside := readIgnoreFile(cwd)
	others := ignorePatterns(outside)
	rules, _, records := effectiveVisibilityEntries(cwd, visibility, was)
	plan := ignorePlan{entries: rules, held: inside, records: records}
	if rules == nil || covers(others, "/.abcd/") || !slices.ContainsFunc(inside, isFullLine) || slices.ContainsFunc(rules, isFullLine) {
		return plan
	}
	// Every line of the block stays as written, so git ignores no less.
	plan.entries = slices.Clone(inside)
	if !slices.ContainsFunc(plan.entries, isMemoryLine) && slices.ContainsFunc(rules, isMemoryLine) {
		plan.entries = append(plan.entries, "/memory/")
	}
	plan.replace = rules
	return plan
}

// narrowsPublic reports whether a run writes public visibility's block without
// the /.abcd/ line.
func (p ignorePlan) narrowsPublic(visibility string) bool {
	return visibility == "public" && !slices.ContainsFunc(p.entries, isFullLine)
}

// inRecordTier reports whether the file f is a record: it stands in one of the
// record folders.
func inRecordTier(f string) bool {
	return slices.ContainsFunc(recordTiers, func(tier string) bool { return strings.HasPrefix(f, tier+"/") })
}

// bare is a pattern without its one anchoring slash and its one folder slash.
// A second slash at either end makes a pattern git matches nothing with, so it
// stays.
func bare(pattern string) string {
	return strings.TrimSuffix(strings.TrimPrefix(pattern, "/"), "/")
}

// isFullLine reports whether git reads p as keeping out everything below the
// root's .abcd/.
func isFullLine(p string) bool {
	switch strings.TrimPrefix(p, "/") {
	case ".abcd", ".abcd/", ".abcd/*", ".abcd/**":
		return true
	}
	return false
}

func isMemoryLine(p string) bool    { return bare(p) == "memory" }
func isLocalTierLine(p string) bool { return bare(p) == ".abcd/.work.local" }

// ownPath is the folder a line abcd itself writes keeps out of git, or "" for
// any other line. Only these are given to git as paths, so a line added by hand
// cannot change what is listed.
func ownPath(p string) string {
	switch {
	case isFullLine(p):
		return ".abcd"
	case isMemoryLine(p):
		return "memory"
	}
	return ""
}

// ignorePatterns is every pattern in text, as git reads each line.
func ignorePatterns(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if s := gitignoreLinePattern(line); s != "" && !strings.HasPrefix(s, "#") {
			out = append(out, s)
		}
	}
	return out
}

// readIgnoreFile parts cwd/.gitignore into the patterns a rewrite takes away
// (those in abcd's block) and the text it keeps, and says whether it holds a
// block at all. A file that cannot be read holds neither; the rewrite refuses
// it on its own.
func readIgnoreFile(cwd string) (block bool, inside []string, outside string) {
	raw, err := fsutil.ReadGuarded(filepath.Join(cwd, ".gitignore"), gitignoreMaxBytes)
	if err != nil {
		return false, nil, ""
	}
	_, count := extractGitignoreBlock(raw)
	outside = removeGitignoreBlocks(string(raw), gitignoreEOL(raw))
	kept := map[string]int{}
	for _, p := range ignorePatterns(outside) {
		kept[p]++
	}
	for _, p := range ignorePatterns(string(raw)) {
		if kept[p] > 0 {
			kept[p]--
			continue
		}
		inside = append(inside, p)
	}
	return count > 0, inside, outside
}

// localTier is abcd's local folder, which is to stay on this machine.
const localTier = ".abcd/.work.local"

// untrackedFiles is git ls-files' answer for the untracked files, under the
// options args and the person's own ignore file. ok is false where git did not
// answer whole.
func untrackedFiles(ctx context.Context, cwd string, args ...string) (files []string, ok bool) {
	own, err := gitutil.OwnExcludesArgs(ctx, cwd)
	if err != nil {
		return nil, false
	}
	out, err := gitutil.RunCappedBytesContext(ctx, cwd, ignoreListMax,
		slices.Concat(own, []string{"ls-files", "-z", "--others"}, args)...)
	if err != nil {
		return nil, false
	}
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files, true
}

// untrackedBelow lists the untracked files below the folders patterns keep out,
// under the exclude options how, less the local tier. ok is false where git did
// not answer whole.
func untrackedBelow(cwd string, patterns []string, how ...string) (files []string, ok bool) {
	var paths []string
	for _, p := range patterns {
		if s := ownPath(p); s != "" && !slices.Contains(paths, s) {
			paths = append(paths, s)
		}
	}
	if len(paths) == 0 {
		return nil, true
	}
	return untrackedFiles(context.Background(), cwd, slices.Concat(how, []string{"--"}, paths, []string{":(exclude)" + localTier})...)
}

// ignoredBelow is the untracked files git ignores now below the folders
// patterns keep out.
func ignoredBelow(cwd string, patterns []string) ([]string, bool) {
	return untrackedBelow(cwd, patterns, "--ignored", "--exclude-standard")
}

// inBoth is each file of hidden that listed holds too, records first.
func inBoth(hidden, listed []string) []string {
	seen := map[string]bool{}
	for _, f := range listed {
		seen[f] = true
	}
	var records, rest []string
	for _, f := range hidden {
		switch {
		case !seen[f]:
		case inRecordTier(f):
			records = append(records, f)
		default:
			rest = append(rest, f)
		}
	}
	return append(records, rest...)
}

// wouldUncover is the files git ignores now and would list once abcd's block
// held plan.replace, with every ignore file read as git reads it. doubt is why
// setup cannot ask, "" where it can: git did not list the files, or it does not
// confirm that the local tier stays ignored. It writes nothing in the
// repository.
func wouldUncover(cwd string, plan ignorePlan) (files []string, doubt string) {
	const unlisted = "git did not list the files a yes would uncover"
	hidden, ok := ignoredBelow(cwd, plan.held)
	if !ok {
		return nil, unlisted
	}
	raw, err := fsutil.ReadGuarded(filepath.Join(cwd, ".gitignore"), gitignoreMaxBytes)
	if err != nil {
		return nil, unlisted
	}
	ignored, err := ignoredWith(context.Background(), cwd, rewrittenIgnore(raw, plan.replace), append(slices.Clone(hidden), localTier))
	if err != nil {
		return nil, unlisted
	}
	if !ignored[localTier] {
		return nil, "git does not confirm that " + localTier + "/, abcd's local folder, would stay ignored"
	}
	return inBoth(hidden, slices.DeleteFunc(slices.Clone(hidden), func(f string) bool { return ignored[f] })), ""
}

// safeNames is names made safe for a terminal, for they are the repository's
// own text; width cuts the middle out of a longer one, and 0 keeps each whole.
func safeNames(names []string, width int) []string {
	shown := make([]string, len(names))
	for i, f := range names {
		r := []rune(termsafe.SanitizeLine(f))
		if width > 0 && len(r) > width {
			r = slices.Concat(r[:width/3], []rune("..."), r[len(r)-(width-width/3-3):])
		}
		shown[i] = string(r)
	}
	return shown
}

// fileNames is the first files and how many more there are.
func fileNames(files []string, width int) string {
	return named(safeNames(files, width), ignoreLineNamed)
}

// linesTaken is each pattern of abcd's block that a yes takes out, whoever
// wrote it, the ones abcd did not write first.
func linesTaken(plan ignorePlan) []string {
	var theirs, ours []string
	seen := map[string]bool{}
	for _, h := range plan.held {
		stays := slices.ContainsFunc(plan.replace, func(e string) bool {
			return normaliseGitignorePattern(e) == normaliseGitignorePattern(h)
		})
		if strings.TrimSpace(h) == "" || stays || seen[h] {
			continue
		}
		seen[h] = true
		switch {
		case ownPath(h) == "":
			theirs = append(theirs, h)
		default:
			ours = append(ours, h)
		}
	}
	return append(theirs, ours...)
}

// allCounted reports whether a count of the files below abcd's folders is all
// that taking lines out can uncover: each is one of abcd's own, anchored at the
// root.
func allCounted(lines []string) bool {
	return !slices.ContainsFunc(lines, func(p string) bool { return ownPath(p) == "" || !isAnchored(p) })
}

// shownPatterns is patterns made safe for a terminal, each one abcd does not
// write in quotation marks: a line of the repository's own stands apart from
// abcd's words.
func shownPatterns(patterns []string, width int) []string {
	shown := safeNames(patterns, width)
	for i, p := range patterns {
		if ownPath(p) == "" && !isLocalTierLine(p) {
			shown[i] = strconv.Quote(shown[i])
		}
	}
	return shown
}

// ignoreLineWidth is the widest file name the question and the gap show.
const ignoreLineWidth = 36

// ignoreLineShown is the widest list of lines named whole, and
// ignoreLineNarrow the widest name of a line in one cut short.
const (
	ignoreLineShown  = 70
	ignoreLineNarrow = 28
)

// shownLines is the lines as the question names them: each where that stays
// short, else the first two and a count. The list behind it has them all.
func shownLines(lines []string) string {
	if all := planJoin(shownPatterns(lines, 0)); len(all) <= ignoreLineShown {
		return all
	}
	if len(lines) <= 2 {
		return planJoin(shownPatterns(lines, ignoreLineNarrow))
	}
	return named(shownPatterns(lines, ignoreLineNarrow), 2)
}

// ignoreLineEffect says what a yes uncovers; whole is whether the files git
// listed are all of it.
func ignoreLineEffect(files []string, whole bool) string {
	switch {
	case len(files) == 0 && whole:
		return "It uncovers no file today."
	case len(files) == 0:
		return "abcd cannot count what those lines keep out."
	}
	if !whole {
		return "It uncovers at least " + countOf(len(files), "file") + ": " + named(safeNames(files, ignoreLineWidth), 2) + "."
	}
	return "It uncovers " + countOf(len(files), "file") + ": " + fileNames(files, ignoreLineWidth) + "."
}

// ignoreLineQuestion is what the person consents to: why the line would go,
// which lines go and what takes their place, which files git then stops
// ignoring, and who else the shared file reaches.
func ignoreLineQuestion(visibility string, plan ignorePlan, files []string) string {
	why := "Git tracks records below .abcd/, and /.abcd/ hides new ones."
	if visibility != "public" {
		why = "Visibility " + visibility + " commits abcd's records."
	}
	gone := linesTaken(plan)
	// The lines a yes adds: one the block already holds is not named again.
	added := slices.DeleteFunc(slices.Clone(plan.replace), func(e string) bool { return slices.Contains(plan.held, e) })
	if len(added) == 0 {
		added = plan.replace
	}
	change := " A yes takes out " + shownLines(gone) + ". "
	if allCounted(gone) {
		change = " A yes puts " + planJoin(added) + " in place of " + shownLines(gone) + ". "
	}
	return why + change + ignoreLineEffect(files, allCounted(gone)) +
		" A no keeps the line. .gitignore is shared: after a push a yes holds for everybody who pulls." +
		"\n" + ignoreLineAsk
}

// isIgnoreLineQuestion reports whether text is the offer to replace the line.
func isIgnoreLineQuestion(text string) bool {
	_, ask := splitConfirm(text)
	return ask == ignoreLineAsk
}

// IgnoreLineInFull is the list behind the question with the id id, or nil for
// any other: every line a yes takes out and every file it would stop git
// ignoring.
func IgnoreLineInFull(id, cwd string) []question.Block {
	if id != IgnoreLineGapID {
		return nil
	}
	saved, err := loadPersistedInstallConfig(cwd)
	if err != nil {
		return nil
	}
	plan := planIgnoreBlock(cwd, saved.Visibility, saved.Visibility)
	if plan.replace == nil {
		return nil
	}
	files, doubt := wouldUncover(cwd, plan)
	if doubt != "" {
		return []question.Block{{Kind: question.KindParagraph, Text: "Setup keeps the line: " + doubt + "."}}
	}
	gone := linesTaken(plan)
	blocks := []question.Block{{Kind: question.KindParagraph, Text: "A yes takes these lines out of abcd's block:"},
		{Kind: question.KindList, Items: safeNames(gone, 0)}}
	if len(files) == 0 {
		return append(blocks, question.Block{Kind: question.KindParagraph, Text: ignoreLineEffect(nil, allCounted(gone))})
	}
	head := "A yes stops git ignoring:"
	if !allCounted(gone) {
		head = "A yes stops git ignoring these files, and may uncover more:"
	}
	return append(blocks, question.Block{Kind: question.KindParagraph, Text: head},
		question.Block{Kind: question.KindList, Items: safeNames(files, 0)})
}

// detectIgnoreLine raises the offer while the block keeps a line the
// visibility's rules would take away. It names no file: every detection runs
// it, a hook's among them, and only a run a person reads lists the files
// (nameUncovered).
func detectIgnoreLine(cwd, visibility string) []Gap {
	plan := planIgnoreBlock(cwd, visibility, visibility)
	if plan.replace == nil {
		return nil
	}
	return []Gap{{
		ID: IgnoreLineGapID, Category: IgnoreLine, Scope: "repo",
		Title: "the line /.abcd/ in .gitignore stays until you say yes to replacing it",
		Detail: "abcd's block holds a line for all of .abcd/, and visibility=" + visibility +
			" would put " + planJoin(plan.replace) + " there.",
		FixHint:  "ahoy install asks at a terminal and replaces the line only on a yes; --yes and a run with no terminal keep it.",
		Required: false, Resolvable: true,
	}}
}

// nameUncovered adds to the offer's gap, where det holds it, what a yes to it
// would uncover.
func nameUncovered(cwd string, gaps []Gap) {
	i := slices.IndexFunc(gaps, func(g Gap) bool { return g.ID == IgnoreLineGapID })
	if i < 0 {
		return
	}
	saved, err := loadPersistedInstallConfig(cwd)
	if err != nil {
		return
	}
	if plan := planIgnoreBlock(cwd, saved.Visibility, saved.Visibility); plan.replace != nil {
		files, doubt := wouldUncover(cwd, plan)
		if doubt != "" {
			gaps[i].Detail += " Setup will not ask: " + doubt + "."
			return
		}
		gone := linesTaken(plan)
		gaps[i].Detail += " A yes takes " + planJoin(shownPatterns(gone, 0)) + " out of the block. " +
			ignoreLineEffect(files, allCounted(gone))
	}
}

// ignoreLineAsks is the line the plan lists for the offer, or "" where the run
// will not put it. The visibility judged is the one --visibility gives, else
// the saved one, else the plan's own default.
func ignoreLineAsks(cwd string, opts InstallOptions) string {
	saved, err := loadPersistedInstallConfig(cwd)
	if err != nil {
		return ""
	}
	visibility := opts.ValueOverrides["visibility"]
	if !inSet(visibility, visibilityChoices) {
		visibility = saved.Visibility
	}
	if visibility == "" {
		visibility = visibilityDefault
	}
	plan := planIgnoreBlock(cwd, visibility, saved.Visibility)
	if plan.replace == nil {
		return ""
	}
	if _, doubt := wouldUncover(cwd, plan); doubt != "" {
		return ""
	}
	return "the .gitignore line /.abcd/: whether to replace it, so git stops ignoring abcd's records"
}

// askIgnoreLine puts the offer, and on a yes returns what it showed, else nil.
// It never asks under --yes or off a terminal, nor where wouldUncover has a
// doubt: then the line stays, and the report says why.
func (a *applyCtx) askIgnoreLine(visibility string) *ignorePlan {
	if a.autoYes || !atTerminal(a.prompter) {
		return nil
	}
	plan := planIgnoreBlock(a.cwd, visibility, a.visibilityWas)
	if plan.replace == nil {
		return nil
	}
	files, doubt := wouldUncover(a.cwd, plan)
	if doubt != "" {
		a.needYou("Read what git ignores here, then run abcd ahoy install again",
			doubt+", so setup did not ask and kept the line /.abcd/ in .gitignore.")
		return nil
	}
	if !a.prompter.Confirm(withAlso(ignoreLineQuestion(visibility, plan, files), a.ignoreLineBrings(plan))) {
		return nil
	}
	return &plan
}

// reInclusionsGone is the report's line for the ! lines of held, the block's
// patterns before the write, that a rewrite took out, or "" where it took none.
func reInclusionsGone(cwd string, held []string) string {
	_, inside, outside := readIgnoreFile(cwd)
	stands := map[string]bool{}
	for _, p := range append(ignorePatterns(outside), inside...) {
		stands[p] = true
	}
	var gone []string
	for _, p := range held {
		if isNegation(p) && !stands[p] {
			gone = append(gone, p)
		}
	}
	if len(gone) == 0 {
		return ""
	}
	return "took " + planJoin(shownPatterns(gone, 0)) + " out of abcd's block in .gitignore"
}

// The most lines of abcd's block, and of .gitignore, that are compared to say
// what git no longer ignores: each block line is judged against each line. A
// block abcd wrote holds a handful.
const (
	ignoreComparedHeld = 256
	ignoreComparedNow  = 4096
)

// lessIgnored says what git ignores less once the patterns dropped are gone
// and now stand: those no longer ignored, and those ignored at the root only.
func lessIgnored(dropped, now []string) string {
	var gone, atRoot []string
	for _, p := range dropped {
		if !isAnchored(p) && covers(now, "/"+p) {
			atRoot = append(atRoot, p)
		} else {
			gone = append(gone, p)
		}
	}
	var said []string
	if len(gone) > 0 {
		said = append(said, "git no longer ignores "+planJoin(shownPatterns(gone, 0)))
	}
	if len(atRoot) > 0 {
		said = append(said, "git now ignores "+planJoin(shownPatterns(atRoot, 0))+" at the root only")
	}
	return strings.Join(said, ", and ")
}

// ignoresNoMore is the report's line for a rewrite of abcd's block that left
// git ignoring less: every line no longer covered, one added by hand included,
// and the files among hidden (ignored before the write) that git now lists.
// held is the block's patterns before the write. A line that the file still
// ignores at the root is said to do that only. It is "" where nothing held is
// gone.
func ignoresNoMore(cwd string, held, hidden []string, known bool) string {
	_, inside, outside := readIgnoreFile(cwd)
	now := append(ignorePatterns(outside), inside...)
	if len(held) > ignoreComparedHeld || len(now) > ignoreComparedNow {
		return "abcd's block or .gitignore holds too many lines to compare, so abcd does not say what git no longer ignores: read git status (.gitignore)"
	}
	dropped := droppedPatterns(held, now)
	if len(dropped) == 0 {
		return ""
	}
	line := lessIgnored(dropped, now) + " (.gitignore): "
	listed, ok := untrackedBelow(cwd, held, "--exclude-standard")
	files := inBoth(hidden, listed)
	switch {
	case !known || !ok || !allCounted(dropped):
		// git was asked only about abcd's own folders at the root, so a count
		// would miss what another line kept out.
		return line + "git status shows the files that uncovers"
	case len(files) == 0:
		return line + "it uncovers no file today"
	}
	verb := " now show"
	if len(files) == 1 {
		verb = " now shows"
	}
	return line + countOf(len(files), "file") + verb + " in git status: " + fileNames(files, 0)
}
