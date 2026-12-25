package ahoy

// The line /.abcd/ in abcd's .gitignore block keeps all of .abcd/ out of git.
// Taking it away lets git commit what it hid, so it is a change only the
// person approves, asked as its own question, on the pattern of the
// commit-checks offer (commit_checks.go):
//
//   - It is asked only of a person at a terminal, naming the files git would
//     stop ignoring: --yes never gives the yes, and off a terminal it is never
//     put. Its category is never asked as an approval. Where git cannot list
//     the files, it is not asked.
//   - Until the yes, the line stays whatever else the run writes, and the
//     report says so.
//   - A block that is already narrow is left narrow, unasked.

import (
	"os"
	"path/filepath"
	"slices"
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

// ignoreLineNamed is how many files the question and the report name; the rest
// are counted.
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
	// held is the patterns abcd's block holds now.
	held []string
}

// planIgnoreBlock reads .gitignore and git, and writes nothing. was is the
// visibility saved before this run. The line needs no keeping where a line
// outside abcd's block already covers .abcd/.
func planIgnoreBlock(cwd, visibility, was string) ignorePlan {
	_, inside, outside := readIgnoreFile(cwd)
	others := ignorePatterns(outside)
	rules, _ := effectiveVisibilityEntries(cwd, visibility, was)
	plan := ignorePlan{entries: rules, held: inside}
	coveredOutside := slices.ContainsFunc(others, isFullLine) &&
		!slices.ContainsFunc(others, isNegation)
	if rules == nil || coveredOutside || !slices.ContainsFunc(inside, isFullLine) || slices.ContainsFunc(rules, isFullLine) {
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

func isMemoryLine(p string) bool { return bare(p) == "memory" }
func isNegation(p string) bool   { return strings.HasPrefix(p, "!") }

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

// droppedPatterns is each ignoring line of held that nothing in now
// covers: the same path, or a folder above it.
func droppedPatterns(held, now []string) []string {
	var out []string
	for _, h := range held {
		covered := slices.ContainsFunc(now, func(n string) bool {
			return !isNegation(n) && (isFullLine(h) && isFullLine(n) || bare(h) == bare(n) || strings.HasPrefix(bare(h), bare(n)+"/"))
		})
		if !covered && !isNegation(h) && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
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
	args := slices.Concat([]string{"ls-files", "-z", "--others"}, how, []string{"--"}, paths,
		[]string{":(exclude).abcd/.work.local"})
	out, err := gitutil.RunCappedBytes(cwd, ignoreListMax, args...)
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
// held plan.replace. It asks git with the lines the file would then hold, so it
// writes nothing.
func wouldUncover(cwd string, plan ignorePlan) ([]string, bool) {
	hidden, ok := ignoredBelow(cwd, plan.held)
	if !ok {
		return nil, false
	}
	_, _, outside := readIgnoreFile(cwd)
	var how []string
	for _, p := range append(ignorePatterns(outside), fencedGitignoreEntries(plan.replace, outside)...) {
		how = append(how, "--exclude="+p)
	}
	if info, err := gitutil.Run(cwd, "rev-parse", "--git-path", "info/exclude"); err == nil {
		if !filepath.IsAbs(info) {
			info = filepath.Join(cwd, info)
		}
		if _, err := os.Stat(info); err == nil {
			how = append(how, "--exclude-from="+info)
		}
	}
	listed, ok := untrackedBelow(cwd, plan.held, how...)
	if !ok {
		return nil, false
	}
	return inBoth(hidden, listed), true
}

// fileNames is the first files and how many more there are. A name is the
// repository's own text, so it is made safe for a terminal; width cuts the
// middle out of a longer one, and 0 keeps each whole.
func fileNames(files []string, width int) string {
	shown := make([]string, len(files))
	for i, f := range files {
		r := []rune(termsafe.SanitizeLine(f))
		if width > 0 && len(r) > width {
			r = slices.Concat(r[:width/3], []rune("..."), r[len(r)-(width-width/3-3):])
		}
		shown[i] = string(r)
	}
	return named(shown, ignoreLineNamed)
}

// ignoreLineWidth is the widest file name the question and the gap show.
const ignoreLineWidth = 36

// ignoreLineEffect says what replacing the line uncovers.
func ignoreLineEffect(files []string, known bool) string {
	switch {
	case !known:
		return "git did not list the files that uncovers."
	case len(files) == 0:
		return "It uncovers no file today; each new record then shows in git status."
	}
	return "It uncovers " + countOf(len(files), "file") + ": " + fileNames(files, ignoreLineWidth) + "."
}

// ignoreLineQuestion is what the person consents to: why the line would go,
// what takes its place, which files git then stops ignoring, and who else the
// shared file reaches.
func ignoreLineQuestion(cwd, visibility string, plan ignorePlan, files []string) string {
	why := "Git tracks records below .abcd/, and /.abcd/ hides new ones."
	if visibility != "public" {
		why = "Visibility " + visibility + " commits abcd's records."
	}
	_, _, outside := readIgnoreFile(cwd)
	// The question names abcd's own lines; the report names every line.
	gone := slices.DeleteFunc(droppedPatterns(plan.held, append(ignorePatterns(outside), plan.replace...)),
		func(p string) bool { return ownPath(p) == "" })
	// The lines a yes adds: one the block already holds is not named again.
	added := slices.DeleteFunc(slices.Clone(plan.replace), func(e string) bool { return slices.Contains(plan.held, e) })
	if len(added) == 0 {
		added = plan.replace
	}
	return why + " A yes puts " + planJoin(added) + " in place of " + planJoin(gone) + ". " +
		ignoreLineEffect(files, true) + " .gitignore is shared: after a push it holds for everybody who pulls." +
		"\n" + ignoreLineAsk
}

// isIgnoreLineQuestion reports whether text is the offer to replace the line.
func isIgnoreLineQuestion(text string) bool {
	_, ask := splitConfirm(text)
	return ask == ignoreLineAsk
}

// IgnoreLineInFull is the list behind the question with the id id, or nil for
// any other: every file a yes would stop git ignoring.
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
	files, _ := wouldUncover(cwd, plan)
	if len(files) == 0 {
		return nil
	}
	shown := make([]string, len(files))
	for i, f := range files {
		shown[i] = termsafe.SanitizeLine(f)
	}
	return []question.Block{{Kind: question.KindParagraph, Text: "A yes stops git ignoring:"},
		{Kind: question.KindList, Items: shown}}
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
		Detail: "abcd's block keeps all of .abcd/ out of git, and visibility=" + visibility +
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
		files, known := wouldUncover(cwd, plan)
		gaps[i].Detail += " " + ignoreLineEffect(files, known)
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
	if planIgnoreBlock(cwd, visibility, saved.Visibility).replace == nil {
		return ""
	}
	return "the .gitignore line /.abcd/: whether to replace it, so git stops ignoring abcd's records"
}

// askIgnoreLine puts the offer, and reports a yes. It never asks under --yes
// or off a terminal, nor where git cannot list what a yes would uncover: then
// the line stays, and the report says why.
func (a *applyCtx) askIgnoreLine(visibility string) bool {
	if a.autoYes || !atTerminal(a.prompter) {
		return false
	}
	plan := planIgnoreBlock(a.cwd, visibility, a.visibilityWas)
	if plan.replace == nil {
		return false
	}
	files, known := wouldUncover(a.cwd, plan)
	if !known {
		a.needYou("Run abcd ahoy install again once git can list this repository's files",
			"git did not list the files a yes would uncover, so setup did not ask and kept the line /.abcd/ in .gitignore.")
		return false
	}
	return a.prompter.Confirm(ignoreLineQuestion(a.cwd, visibility, plan, files))
}

// belowOwn reports whether pattern names a path in a folder one of abcd's own
// lines in held keeps out.
func belowOwn(pattern string, held []string) bool {
	return slices.ContainsFunc(held, func(h string) bool {
		own := ownPath(h)
		return own != "" && strings.HasPrefix(bare(pattern)+"/", own+"/")
	})
}

// ignoresNoMore is the report's line for a rewrite of abcd's block that left
// git ignoring less: every pattern gone, a line added by hand included, and the
// files among hidden (ignored before the write) that git now lists. held is the
// block's patterns before the write. It is "" where nothing held is gone.
func ignoresNoMore(cwd string, held, hidden []string, known bool) string {
	_, inside, outside := readIgnoreFile(cwd)
	gone := droppedPatterns(held, append(ignorePatterns(outside), inside...))
	if len(gone) == 0 {
		return ""
	}
	shown := make([]string, len(gone))
	for i, p := range gone {
		shown[i] = termsafe.SanitizeLine(p)
	}
	line := "git no longer ignores " + planJoin(shown) + " (.gitignore): "
	listed, ok := untrackedBelow(cwd, held, "--exclude-standard")
	files := inBoth(hidden, listed)
	switch {
	case !known || !ok || slices.ContainsFunc(gone, func(p string) bool { return !belowOwn(p, held) }):
		// git was asked only about abcd's own folders, so a count would miss
		// what another line kept out.
		return line + "git status shows the files that uncovers"
	case len(files) == 0:
		return line + "it uncovers no file today, and each new one shows in git status"
	}
	verb := " now show"
	if len(files) == 1 {
		verb = " now shows"
	}
	return line + countOf(len(files), "file") + verb + " in git status: " + fileNames(files, 0)
}
