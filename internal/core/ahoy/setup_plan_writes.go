package ahoy

// The plan's lines for the writes setup makes with no question of their own are
// judged by what each step asks before it writes, of the repository and the
// computer as that step will find them (iss-2612301119044112). The gaps
// detection raised do not say this: an earlier step of the same run changes
// what a later one finds, and one step closes several gaps or none.

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// planIgnoreItem is the plan's line for a run that writes .gitignore.
const planIgnoreItem = "abcd's lines in .gitignore, which say what stays out of commits"

// judgedByWrite reports whether the plan's line for the gap id comes from what
// the run will write rather than from the gap.
func judgedByWrite(id string) bool {
	switch id {
	case "visibility.gitignore_drift", LocalTierShownGapID, "banlist.hook_missing", "banlist.merge_hook_missing",
		"banlist.hook_eol_unpinned", "banlist.public_family_missing", "banlist.private_stub_missing":
		return true
	}
	return strings.HasPrefix(id, "symlink.")
}

// writeItems is the plan's lines for those writes in scope.
func (f planFacts) writeItems(scope string) []string {
	var items []string
	switch scope {
	case "repo":
		if f.ignoreItem != "" {
			items = append(items, f.ignoreItem)
		}
		for _, w := range []struct {
			written bool
			title   string
		}{
			{f.guard.guard, guardHookTitle("pre-commit")},
			{f.guard.merge, guardHookTitle("pre-merge-commit")},
			{f.guard.publicFamily, publicFamilyTitle},
			{f.guard.eolPin, hookEOLTitle},
			{f.guard.privateStub, privateStubTitle},
		} {
			if w.written {
				items = append(items, w.title)
			}
		}
	case "machine":
		items = f.entryItems()
	}
	return items
}

// visibilityForced reports whether a flag changes the saved visibility, which
// rewrites abcd's block with no approval of its own.
func (f planFacts) visibilityForced() bool {
	v := f.opts.ValueOverrides["visibility"]
	return f.stored.Visibility != "" && inSet(v, visibilityChoices) && v != f.stored.Visibility
}

// judgeIgnore is the plan's line for .gitignore, "" where the run leaves the
// file as it is, and the text the file will hold: abcd's block as the
// visibility step writes it without a yes about the /.abcd/ line, then the
// local folder's line where git would not keep that folder out.
func (f planFacts) judgeIgnore() (line string, next []byte) {
	raw, err := fsutil.ReadGuarded(filepath.Join(f.cwd, ".gitignore"), gitignoreMaxBytes)
	if errors.Is(err, fs.ErrNotExist) {
		raw, err = nil, nil
	}
	if err != nil {
		return "", nil // the steps refuse such a file and write nothing
	}
	next = raw
	var held []string
	visibility := f.visibility()
	if _, known := visibilityEntries[visibility]; known && (f.present[ConfigChange] || f.visibilityForced()) {
		block := planIgnoreBlock(f.cwd, visibility, f.stored.Visibility)
		held = block.held
		if block.replace == nil {
			next = rewrittenIgnore(raw, block.entries)
		} else if added, _ := missingAdded(f.cwd, raw, block); added != nil {
			next = added
		}
	}
	next = withTierKept(f.cwd, next, tierThere(f.cwd) || f.present[SafeAutocreate] && f.raised[localTierGapID])
	if bytes.Equal(raw, next) {
		return "", next
	}
	return ignoreLine(held, ignorePatterns(string(next))), next
}

// withTierKept is the .gitignore text raw as stepKeepLocalTier leaves it: the
// local folder's line added where git would not keep that folder out. folder
// is whether the folder is there when that step runs.
func withTierKept(cwd string, raw []byte, folder bool) []byte {
	ctx := context.Background()
	if tierJudged(ctx, cwd) {
		if kept, err := tierKept(ctx, cwd, raw, folder); err == nil && !kept {
			if added, ok := tierLineAdded(ctx, cwd, raw); ok {
				return added
			}
		}
	}
	return raw
}

// ignoreLine is the plan's line for a rewrite that takes the block's patterns
// held to the file's patterns now: what git ignores less afterwards is said.
func ignoreLine(held, now []string) string {
	if len(held) > ignoreComparedHeld || len(now) > ignoreComparedNow {
		return planIgnoreItem + "; too many lines to compare, so git may ignore less afterwards"
	}
	if dropped := droppedPatterns(held, now); len(dropped) > 0 {
		return planIgnoreItem + "; afterwards " + lessIgnored(dropped, now)
	}
	return planIgnoreItem
}

// ignoresUnder is checkBanlistIgnores' answer were text the repository's
// .gitignore.
func ignoresUnder(cwd string, text []byte) ignoreVerdict {
	if !gitutil.InRepo(cwd) {
		return ignoreVerdict{}
	}
	set, err := judgedWith(context.Background(), cwd, text, banlistIgnorePaths, gitutil.CheckIgnoredInTree)
	if err != nil || len(set) == 0 {
		return ignoreVerdict{}
	}
	return verdictOf(set)
}

// judgeGuard is which of the name guard's files the run writes, under the
// .gitignore text ignore.
func (f planFacts) judgeGuard(ignore []byte) banlistWrites {
	if !f.present[SafeAutocreate] {
		return banlistWrites{}
	}
	root, err := os.OpenRoot(f.cwd)
	if err != nil {
		return banlistWrites{}
	}
	defer func() { _ = root.Close() }()
	return banlistWritesFor(f.cwd, root, f.has, ignoresUnder(f.cwd, ignore))
}

// has reports whether detection raised the gap id.
func (f planFacts) has(id string) bool { return f.raised[id] }

// entryChanges is what a run does to abcd's PATH entry: whether it writes the
// entry, whether it writes abcd's record of it, and the dead links it removes
// besides.
type entryChanges struct {
	places, records bool
	removes         []string
}

// judgeEntry is what stepSymlink and stepPathEntry will do.
func (f planFacts) judgeEntry() (c entryChanges) {
	root, target := f.det.pluginRoot, f.target
	if root == "" || target == "" {
		return c
	}
	forced := modeWouldChange(f.opts, f.det, target)
	driven := entryGapDriven(f.present, f.has)
	if driven || forced {
		kind, answers := classifyBinTarget(target, root), entryAnswers(target, root)
		if clearsDangling(f.cwd, root, target, f.opts.Dev) {
			kind, answers = binTargetAbsent, false
		}
		switch {
		case kind == binTargetForeign:
		case f.opts.Dev:
			c.places = kind != binTargetDevShim
		case ownedCopySourceReady(f.cwd, root):
			c.places = kind != binTargetOwnedCopy || !holdsAttested(target, root)
		}
		if driven && (answers || c.places) {
			c.removes = strandedEntries(target, root)
		}
	}
	c.records = c.places
	if !c.places && (f.present[ConfigChange] || forced) {
		digest, _ := entryRecordOwed(target, root)
		c.records = digest != ""
	}
	return c
}

// holdsAttested reports whether the file at target is the attested cache's
// artefact already.
func holdsAttested(target, pluginRoot string) bool {
	att, problem := cacheBindingProblem(pluginDataDir(pluginRoot).dir)
	sum, ok := fileSHA256Hex(target)
	return problem == "" && ok && sum == att.sha
}

// The plan's lines for the PATH entry where no gap's title says them.
const (
	planSwitchEntryItem = "switch abcd's entry on your PATH, as the option asks"
	planRecordEntryItem = "abcd's record of its PATH entry, brought up to date"
	planRemoveEntryItem = "remove abcd's own dead PATH entry "
)

// entryItems is the plan's lines for the PATH entry: each change the run makes,
// and none it does not.
func (f planFacts) entryItems() []string {
	var items []string
	recordSaid := false
	for _, g := range f.det.Gaps {
		record := g.ID == "symlink.unrecorded"
		if !g.Resolvable || !strings.HasPrefix(g.ID, "symlink.") || !(f.entry.places || record && f.entry.records) {
			continue
		}
		recordSaid = recordSaid || record
		if !slices.Contains(items, g.Title) {
			items = append(items, g.Title)
		}
	}
	switch {
	case f.entry.places && len(items) == 0:
		items = append(items, planSwitchEntryItem)
	case f.entry.records && !f.entry.places && !recordSaid:
		items = append(items, planRecordEntryItem)
	}
	for _, p := range f.entry.removes {
		items = append(items, planRemoveEntryItem+displayPath(p))
	}
	return items
}
