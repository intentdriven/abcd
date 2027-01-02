package ahoy

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// Canonical .gitignore fence markers and the do-not-hand-edit header. The
// header is plain ASCII (iss-2610020704163406): an adopting repository whose
// writing rules ban non-ASCII bytes cannot edit a managed line. Detection reads
// only the fences and the entries, never the comment, so a block an earlier
// install wrote with the old em-dash header is the same block, not drift; the
// next apply that rewrites the block rewrites its header too.
const (
	gitignoreBegin  = "# BEGIN ABCD"
	gitignoreEnd    = "# END ABCD"
	gitignoreHeader = "# abcd-managed block, do not hand-edit; run /abcd:ahoy to refresh."
)

// gitignoreMaxBytes caps how large a .gitignore we will round-trip.
const gitignoreMaxBytes = 256 * 1024

// visibilityEntries is the canonical abcd-managed entry set per visibility,
// per the brief's visibility table (§1). Order preserved for stable diffs.
// A private repo commits the whole .abcd/ namespace and gitignores only the
// local-ephemeral tier; a public repo gitignores that namespace outright — one
// switch, no per-subdirectory exceptions, so .abcd/.work.local/ needs no
// separate entry there — plus the legacy root-level memory/ snapshot.
// The table means the repo-root directories, so the public entries are
// anchored: a gitignore pattern with no non-trailing slash matches at any
// depth, and unanchored .abcd/ or memory/ would also ignore e.g. a nested
// src/.abcd/ or an internal/memory/ source package. The leading slash anchors
// the pattern to the .gitignore's own directory — the repository root. The
// private entry's internal slash already anchors it, so it takes no leading
// slash.
var visibilityEntries = map[string][]string{
	"private": {".abcd/.work.local/"},
	"public":  {"/.abcd/", "/memory/"},
}

// effectiveVisibilityEntries resolves the entry set the visibility's rules give
// for a repo, whether public's set was narrowed, and whether git tracks a record
// below .abcd/. The table's public set
// fences the whole .abcd/ namespace — but an ignore rule cannot untrack
// committed files, so on a repo that COMMITS the record tiers (the documented
// three-tier layout, and this repository itself) the wholesale fence only hides
// every NEW record from git status and makes `git add` refuse them (iss-255).
// Where git tracks a file in a record tier, the /.abcd/ entry — and ONLY that
// entry — narrows to the local-ephemeral tier; every other declared entry (the
// /memory/ snapshot fence) is kept, because its justification is untouched by
// the tracked-tier argument. A tracked settings file narrows nothing, but a
// block already narrow (it holds no full line, the local tier's line stands in
// it or above it, and /memory/ in it or outside it) stays narrow while git tracks any file below .abcd/, unless was, the visibility saved before the
// run, is private: a change to public writes the declared set. Narrowing needs
// positive evidence: a repo whose git cannot be asked keeps the declared set —
// the fence is the public setting's whole purpose — and so does a directory
// that is not a git repository.
//
// A run writes this set less one change: a block that holds /.abcd/ keeps it
// until the person says yes (planIgnoreBlock, ignore_line.go).
func effectiveVisibilityEntries(cwd, visibility, was string) (entries []string, narrowed, records bool) {
	declared, ok := visibilityEntries[visibility]
	if !ok || visibility != "public" {
		return declared, false, false
	}
	if !gitutil.InRepo(cwd) {
		return declared, false, false
	}
	out, err := gitutil.RunLimited(cwd, ignoreListMax, "ls-files", "-z", "--", ".abcd")
	if err != nil || out == "" {
		return declared, false, false
	}
	tracked := strings.Split(out, "\x00")
	records = slices.ContainsFunc(tracked, inRecordTier)
	// Only the block's own lines say what abcd wrote there, less a narrow line
	// the file lists outside it, which a rewrite does not write again. The
	// local tier's line counts outside only above the block: one below it may
	// be keepLocalTier's, which says nothing of what the block was.
	block, inside, outside := readIgnoreFile(cwd)
	raw, _ := fsutil.ReadGuarded(filepath.Join(cwd, ".gitignore"), gitignoreMaxBytes)
	above, _, _ := bytes.Cut(raw, []byte(gitignoreBegin))
	listed := append(fencedGitignoreEntries([]string{visibilityEntries["private"][0]}, string(above)),
		fencedGitignoreEntries([]string{"/memory/"}, outside)...)
	lacking := func(e string) bool {
		return !slices.ContainsFunc(inside, func(p string) bool { return bare(p) == bare(e) })
	}
	alreadyNarrow := was != "private" && block && !slices.ContainsFunc(inside, isFullLine) &&
		!slices.ContainsFunc(listed, lacking)
	if !records && !alreadyNarrow {
		return declared, false, false
	}
	narrowedSet := make([]string, 0, len(declared))
	for _, e := range declared {
		if isFullLine(e) {
			narrowedSet = append(narrowedSet, visibilityEntries["private"]...)
			continue
		}
		narrowedSet = append(narrowedSet, e)
	}
	return narrowedSet, true, records
}

// canonicalGitignoreBlock returns the block lines (EOL-naive) for an entry set.
func canonicalGitignoreBlock(entries []string) []string {
	lines := []string{gitignoreBegin, gitignoreHeader}
	lines = append(lines, entries...)
	lines = append(lines, gitignoreEnd)
	return lines
}

// gitignoreEOL returns "\r\n" when the first newline is CRLF, else "\n".
func gitignoreEOL(raw []byte) string {
	nl := bytes.IndexByte(raw, '\n')
	if nl == -1 {
		return "\n"
	}
	if nl > 0 && raw[nl-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}

// gitignoreBlockDrifts reports whether the abcd-managed block in cwd/.gitignore
// differs from the canonical entry set for visibility, less the entries the
// lines outside the block already list (fencedGitignoreEntries). Read-only; fail-closed
// (drift) on any unsafe/unreadable shape so apply is offered.
func gitignoreBlockDrifts(cwd, visibility string) bool {
	if _, ok := visibilityEntries[visibility]; !ok {
		return false
	}
	plan := planIgnoreBlock(cwd, visibility, visibility)
	path := filepath.Join(cwd, ".gitignore")
	// ReadGuarded folds the absent / symlink / non-regular / oversize / unreadable
	// cases into one guarded open (iss-109): every one is drift here (fail-closed),
	// so no distinct signal is lost by collapsing the manual Lstat guard into it.
	raw, err := fsutil.ReadGuarded(path, gitignoreMaxBytes)
	if err != nil {
		return true
	}
	inner, count := extractGitignoreBlock(raw)
	if count == 0 {
		return true // no abcd block — apply plants it
	}
	if count > 1 {
		return true // duplicate blocks — collapse on apply
	}
	outside := removeGitignoreBlocks(string(raw), gitignoreEOL(raw))
	// A block that waits for the yes is only ever given the lines it lacks
	// (addMissing), so only those are drift.
	if plan.replace != nil {
		return len(missingLines(plan, outside)) > 0
	}
	current := parseGitignoreEntries(inner)
	// The fence is expected to carry only what the lines outside it do not
	// already list (iss-2610020704152047), so a fence an earlier install filled
	// with a copy of the repository's own line reads as drift and apply drops
	// the copy.
	fenced := fencedGitignoreEntries(plan.entries, outside)
	expected := make(map[string]bool, len(fenced))
	for _, e := range fenced {
		expected[e] = true
	}
	// Beside a ! line, the block may hold a line for the local tier that the
	// rules do not ask of it: keepLocalTier puts one where git needs it.
	if slices.ContainsFunc(ignorePatterns(outside), isNegation) {
		maps.DeleteFunc(current, func(e string, _ bool) bool { return isLocalTierLine(e) && !expected[e] })
	}
	if len(current) != len(expected) {
		return true
	}
	for e := range current {
		if !expected[e] {
			return true
		}
	}
	return false
}

// extractGitignoreBlock returns the inner bytes between the single BEGIN/END
// pair and the number of pairs found. count==0 => no block; count>1 => drift.
func extractGitignoreBlock(raw []byte) (inner []byte, count int) {
	begin := []byte(gitignoreBegin)
	end := []byte(gitignoreEnd)
	beginCount := bytes.Count(raw, begin)
	endCount := bytes.Count(raw, end)
	if beginCount == 0 && endCount == 0 {
		return nil, 0
	}
	if beginCount != 1 || endCount != 1 {
		return nil, 2
	}
	bi := bytes.Index(raw, begin)
	lineEnd := bytes.IndexByte(raw[bi:], '\n')
	if lineEnd == -1 {
		return nil, 2
	}
	lineEnd += bi
	ei := bytes.Index(raw[lineEnd+1:], end)
	if ei == -1 {
		return nil, 2
	}
	ei += lineEnd + 1
	return raw[lineEnd+1 : ei], 1
}

// parseGitignoreEntries returns the entry set inside a block body, each line
// read as git reads it (ignorePatterns), as the plan's own lines are.
func parseGitignoreEntries(block []byte) map[string]bool {
	entries := map[string]bool{}
	for _, p := range ignorePatterns(string(block)) {
		entries[p] = true
	}
	return entries
}

// applyVisibilityBlock ensures cwd/.gitignore carries exactly one canonical
// abcd block for visibility. It strips every existing block (including
// unbalanced fragments and stray END lines) then appends one canonical block,
// preserving non-block content. The block omits every entry the non-block
// content already lists (fencedGitignoreEntries), and is written even when
// that leaves it empty. A block that holds /.abcd/ and waits for the yes is not
// rewritten (addMissing). Returns (wrote, err). Fail-closed on unsafe files: an
// error is returned and the user's file is preserved.
func applyVisibilityBlock(cwd, visibility string) (bool, error) {
	done, err := writeVisibilityBlock(cwd, visibility, visibility, nil)
	return done.wrote, err
}

// blockWrite is what one write of abcd's block did.
type blockWrite struct {
	wrote bool
	// waits: the block holds the /.abcd/ line and no yes was given, so git
	// ignores what it did.
	waits bool
	// lacks are the lines a waiting block could not be given.
	lacks []string
	// changed: the yes was given for another block than the file holds now,
	// and nothing was written.
	changed bool
}

// writeVisibilityBlock is applyVisibilityBlock for a run whose saved visibility
// was was: it takes the /.abcd/ line away only where yes is what the person
// said yes to and the file still holds that block.
func writeVisibilityBlock(cwd, visibility, was string, yes *ignorePlan) (done blockWrite, err error) {
	if _, ok := visibilityEntries[visibility]; !ok {
		return done, &ahoyError{"unknown visibility: " + visibility}
	}
	path := filepath.Join(cwd, ".gitignore")
	err = withRewriteLock(path, func() error {
		plan := planIgnoreBlock(cwd, visibility, was)
		var err error
		switch {
		case yes != nil && !(slices.Equal(plan.held, yes.held) && slices.Equal(plan.replace, yes.replace)):
			done.changed = true
		case yes != nil:
			done.wrote, err = rewriteVisibilityBlock(path, plan.replace)
		case plan.replace != nil:
			done.waits = true
			done.wrote, done.lacks, err = addMissing(cwd, path, plan)
		default:
			done.wrote, err = rewriteVisibilityBlock(path, plan.entries)
		}
		return err
	})
	return done, err
}

// missingLines is the lines a waiting block is to hold and does not, less those
// the lines outside it already list.
func missingLines(plan ignorePlan, outside string) []string {
	held := map[string]bool{}
	for _, p := range plan.held {
		held[p] = true
	}
	var lacks []string
	for _, e := range plan.entries {
		if !held[e] {
			lacks = append(lacks, e)
		}
	}
	return fencedGitignoreEntries(lacks, outside)
}

// addMissing gives a block that waits for the yes the lines it lacks, before
// its end marker, so that the block stays where it stands. It writes nothing,
// and returns those lines, where one would change what git ignores for a file
// there now, where git does not say, or where there is not one block to add to.
func addMissing(cwd, path string, plan ignorePlan) (wrote bool, lacks []string, err error) {
	raw, err := fsutil.ReadGuarded(path, gitignoreMaxBytes)
	if err != nil {
		return false, nil, err
	}
	next, lacks := missingAdded(cwd, raw, plan)
	if next == nil {
		return false, lacks, nil
	}
	if err := fsutil.WriteFileAtomicPreserveMode(path, next); err != nil {
		return false, nil, err
	}
	return true, nil, nil
}

// missingAdded is raw with the lines a waiting block lacks put before its end
// marker, or nil with those lines where they are not to be added. It writes
// nothing.
func missingAdded(cwd string, raw []byte, plan ignorePlan) (next []byte, lacks []string) {
	eol := gitignoreEOL(raw)
	missing := missingLines(plan, removeGitignoreBlocks(string(raw), eol))
	if len(missing) == 0 {
		return nil, nil
	}
	at := bytes.Index(raw, []byte(gitignoreEnd))
	if _, count := extractGitignoreBlock(raw); count != 1 || at < 1 || raw[at-1] != '\n' {
		return nil, missing
	}
	next = slices.Concat(raw[:at], []byte(strings.Join(missing, eol)+eol), raw[at:])
	// A line that ignores can only take files out of what git lists.
	listed, ok := untrackedBelow(cwd, missing, "--exclude-standard")
	if !ok {
		return nil, missing
	}
	ignored, err := ignoredWith(context.Background(), cwd, next, listed)
	if err != nil || len(ignored) > 0 {
		return nil, missing
	}
	return next, nil
}

// rewrittenIgnore is the .gitignore a rewrite of raw with entries leaves: every
// block of abcd's taken out and one appended.
func rewrittenIgnore(raw []byte, entries []string) []byte {
	eol := gitignoreEOL(raw)
	withoutBlocks := removeGitignoreBlocks(string(raw), eol)
	trimmedLeft := strings.TrimRight(withoutBlocks, "\r\n")
	// An entry the file already lists outside the fence is not written again
	// inside it (iss-2610020704152047); the fence itself is always written, even
	// empty, so detection still finds abcd's block.
	canonical := strings.Join(canonicalGitignoreBlock(fencedGitignoreEntries(entries, withoutBlocks)), eol) + eol
	if trimmedLeft != "" {
		return []byte(trimmedLeft + eol + eol + canonical)
	}
	return []byte(canonical)
}

// rewriteVisibilityBlock is applyVisibilityBlock's read, change and write of
// path, run under the file's lock (withRewriteLock) so an edit another abcd
// makes to .gitignore between the read and the write is kept (iss-127).
func rewriteVisibilityBlock(path string, entries []string) (bool, error) {
	// Keep the symlink pre-check: it yields a DISTINCT refusal that ReadGuarded's
	// O_NOFOLLOW would otherwise collapse into a raw ELOOP passthrough error.
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return false, &ahoyError{"refusing to overwrite symlinked .gitignore"}
	}

	// ReadGuarded validates regular-file + size cap on the SAME descriptor it
	// reads, closing the Lstat->ReadFile swap window (iss-109). Its sentinels map
	// back to the existing refusals, and os.IsNotExist keeps the fresh-write path.
	raw, err := fsutil.ReadGuarded(path, gitignoreMaxBytes)
	switch {
	case err == nil:
		// existing regular file within cap — fall through to the round-trip below
	case os.IsNotExist(err):
		eol := "\n"
		body := strings.Join(canonicalGitignoreBlock(entries), eol) + eol
		if werr := fsutil.WriteFileAtomicPreserveMode(path, []byte(body)); werr != nil {
			return false, werr
		}
		return true, nil
	case errors.Is(err, fsutil.ErrNotRegular):
		return false, &ahoyError{"refusing to overwrite non-regular .gitignore"}
	case errors.Is(err, fsutil.ErrTooBig):
		return false, &ahoyError{"refusing to overwrite oversize .gitignore"}
	default:
		return false, err
	}

	newBytes := rewrittenIgnore(raw, entries)
	if bytes.Equal(newBytes, raw) {
		return false, nil // byte-identical — preserve mtime
	}
	if err := fsutil.WriteFileAtomicPreserveMode(path, newBytes); err != nil {
		return false, err
	}
	return true, nil
}

// fencedGitignoreEntries returns the entries, in order, that the fence must
// carry: every one of entries except those the lines outside the fence
// (outside, the file with abcd's blocks removed) already list in force
// (iss-2610020704152047). Writing such an entry again would leave the file
// holding it twice, with the repository's own line made the redundant one.
//
// "Already list" is a line match on the normalised pattern, not a git
// check-ignore probe: a probe also answers from the global excludes file and
// .git/info/exclude, which other clones do not share, so an entry dropped on
// their word would leave every other clone without it. Only a rule with the
// same meaning counts — a broader rule (.abcd/ for .abcd/.work.local/) does
// not, nor does a commented-out line. A line is read as git reads it
// (gitignoreLinePattern), so a line git would not match the entry with never
// counts. Any !-negation after the line, of whatever spelling, keeps the entry
// in the fence: the fence used to sit last and so always won, and a
// re-inclusion such as !.abcd/* must not leave the entry unignored.
func fencedGitignoreEntries(entries []string, outside string) []string {
	inForce := make(map[string]bool, len(entries))
	for _, line := range strings.Split(outside, "\n") {
		s := gitignoreLinePattern(line)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		if strings.HasPrefix(s, "!") {
			clear(inForce)
			continue
		}
		pattern := normaliseGitignorePattern(s)
		for _, e := range entries {
			if normaliseGitignorePattern(e) == pattern {
				inForce[e] = true
			}
		}
	}
	fenced := make([]string, 0, len(entries))
	for _, e := range entries {
		if !inForce[e] {
			fenced = append(fenced, e)
		}
	}
	return fenced
}

// normaliseGitignorePattern folds two spellings of one gitignore rule into one:
// a leading slash is dropped when the rest of the pattern holds a slash before
// its last character, because that slash already anchors the pattern to the
// .gitignore's directory (.abcd/.work.local/ and /.abcd/.work.local/ match the
// same paths). A pattern whose only other slash is trailing keeps its leading
// slash: /memory/ matches the root directory alone, memory/ one at any depth.
// A pattern opening with two slashes stays as written: git matches nothing with
// it, so it is no spelling of the pattern with one.
func normaliseGitignorePattern(p string) string {
	rest, ok := strings.CutPrefix(p, "/")
	if ok && !strings.HasPrefix(rest, "/") && strings.Contains(strings.TrimSuffix(rest, "/"), "/") {
		return rest
	}
	return p
}

// removeGitignoreBlocks strips every BEGIN..END block (inclusive) plus any
// stray END without a BEGIN, preserving all other content.
func removeGitignoreBlocks(text, eol string) string {
	if !strings.Contains(text, gitignoreBegin) && !strings.Contains(text, gitignoreEnd) {
		return text
	}
	lines := splitKeepEOL(text)
	var out []string
	var buffered []string // lines held since an as-yet-unclosed BEGIN
	inside := false
	for _, line := range lines {
		stripped := strings.TrimRight(strings.TrimRight(line, "\r\n"), " \t")
		if !inside {
			if stripped == gitignoreBegin {
				inside = true
				buffered = nil
				continue
			}
			if stripped == gitignoreEnd {
				continue // stray END — drop
			}
			out = append(out, line)
			continue
		}
		if stripped == gitignoreEnd {
			inside = false
			buffered = nil // matched BEGIN..END span removed in full
			continue
		}
		buffered = append(buffered, line) // hold until we know the block closes
	}
	// An unbalanced BEGIN with no matching END must NOT swallow everything to EOF:
	// that would silently delete the user's own ignore rules. Mirror the stray-END
	// policy — drop the orphan BEGIN line alone and preserve the content after it.
	if inside {
		out = append(out, buffered...)
	}
	return strings.Join(out, "")
}

// splitKeepEOL splits text into lines that each retain their terminator.
func splitKeepEOL(text string) []string {
	var out []string
	idx := 0
	for idx < len(text) {
		nl := strings.IndexByte(text[idx:], '\n')
		if nl == -1 {
			out = append(out, text[idx:])
			break
		}
		out = append(out, text[idx:idx+nl+1])
		idx += nl + 1
	}
	return out
}

// ahoyError is a small local error type so the package needs no fmt import here.
type ahoyError struct{ msg string }

func (e *ahoyError) Error() string { return e.msg }

// gitignoreLinePattern is a .gitignore line as git reads its pattern: a
// trailing carriage return dropped, then trailing spaces unless the last is
// escaped with a backslash. Leading whitespace and trailing tabs stay part of
// the pattern, as they do for git, so "\t.abcd/.work.local/" is not the entry.
func gitignoreLinePattern(line string) string {
	line = strings.TrimSuffix(line, "\r")
	for strings.HasSuffix(line, " ") && !strings.HasSuffix(line, "\\ ") {
		line = line[:len(line)-1]
	}
	return line
}
