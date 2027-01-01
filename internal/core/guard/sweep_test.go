package guard

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The false-positive sweep (iss-2609281134544802, ruling AT).
//
// Each tightening of how the guard reads a value a line carries in a variable
// was weighed by the blocks and warns it adds on ordinary work. This is that
// measurement, committed so the next reading has to keep it: every command line
// the sweep holds goes through Check with the bundled registry, and the counts
// of blocks and warns are held under a ceiling. The sweep reads:
//
//   - testdata/corpus/repo-mined.txt, a line at a time;
//   - testdata/corpus/everyday-variables.txt, a line at a time;
//   - testdata/corpus/forge-posting.txt, a line at a time: benign posting gh
//     commands, which the second pass judges with the forge-text check on;
//   - every recipe line of the repository's Makefile, with make's `$$` read as
//     the shell's `$`;
//   - every line of scripts/*.sh, hooks/*.sh and .githooks/*, and each of those
//     files whole, as one text.
//
// Many lines block for reasons of their own — a script line read alone can
// open a here-document it never closes, and a test harness names the hazards
// it tests — so the ceilings are the measured counts, not zero. Raising one is
// allowed and never quiet: the test logs every block and warn, so the diff
// shows what started firing.
//
// Measured when the carried-value reading landed (iss-2609281134544802): 5,937
// inputs, 390 unparsable, 25 blocks and 29 warns both before the reading and
// after it, the same lines each time.
//
// Blocks raised to 26 when the installer's refuse_older landed
// (hooks/bootstrap.sh): its printf argument line, read alone, blocks as
// program-name-unknown, the same way say_refusal's argument line already did.
// Raised to 30 when the RS003 ledger read's cases landed
// (scripts/check-issue-resolution-cases.sh, iss-2610181757540736): four more
// here-document openers, each read alone as heredoc-unterminated, the same way
// the file's others already are. Raised to 34 when a call of a function the
// line defines came to be read with the call's words in its arguments' place
// (functionCallReadings): three of the scripts read whole as one command
// (.githooks/commit-msg, .githooks/pre-push, scripts/preflight-receipt.sh)
// call a function that reads an argument through an operator no word stands
// for (`${1%/}`, `${1##*/}`, `${1:0:1}`), and are held as function-form-unread,
// and scripts/check-wip-source-cases.sh read whole runs `bash "$SCRIPT"` with a
// case's words, which blocks as that command does. Raised to 39 when such a
// call came to be read in the simple case only, every other call with words of
// a function that reads its arguments held: five more scripts read whole
// (scripts/check-reviews.sh, scripts/check-reviews-cases.sh,
// scripts/check-attribution.sh, scripts/check-attribution-cases.sh,
// scripts/preflight-scans.sh) call a function whose body calls another
// function the script defines, or a program a variable names, and are held as
// function-form-unread. Raised to 42 when a call came to be read only where
// the function is one command on its own line, every other call with words of
// a function that reads its arguments held: three more scripts read whole
// (scripts/abcd.sh, scripts/pr-keep-current.sh, scripts/records-only.sh) call
// a function of more than one command with words, and are held as
// function-form-unread; scripts/check-wip-source-cases.sh is now held the
// same way rather than blocked as the command its case runs. Raised to 49
// when a line that changes what a name runs where the guard does not see it
// came to be held (namesRedefined, segment.namesUnread): seven prose lines
// of the corpus read, as zsh reads them, as a `()` definition of several
// names (`… and refuse() already …`, `… substr() past …`) or a command run
// through zsh's `-` modifier (a backticked `- Generated with …` or `-`, a
// `<file|->`, and a glob qualifier's code `-` in `version (a per-repo …)`).
// Raised to 54 when, with those, a command whose program is a substitution's
// output the guard does not read came to be refused: five lines of prose and
// make that spell one when read as shell, `$(call pinned_gofmt,check)` and its write
// twin, two "```text" fence lines and a sentence holding `(`_*`, …)`.
//
// Warns raised to 33 when the away mode's stop check landed
// (spc-2610180914469489 step 5): hooks/stop.sh and hooks/stop-failure.sh are
// the same launcher as hooks/subagent-stop.sh, and each warns as
// unrecognised-launcher twice, its command line and the file whole, exactly
// as that one already did. Raised to 35 when the PermissionRequest hook's
// shim landed (hooks/permission-request.sh, iss-2610171110154902), for the
// same two warns. Raised to 37 when the checkout's own abcd landed
// (scripts/abcd.sh, iss-2610241240133009): it runs the binary it has just
// built with exec "$bin" "$@", which warns as program-name-unknown twice, its
// command line and the file whole, as the other exec "$BIN" "$@" launchers
// already do. Raised to 39 when the SubagentStart hook's shim landed
// (hooks/subagent-start.sh, spc-2611251757228271): the same launcher, for the
// same two warns.
//
// Blocks raised to 76, and warns lowered to 16, when an assignment after a
// keyword began to be carried (`then x=$(…)`, `while P=…`): the hook
// shims pick their binary with `x=$("$g" hook dogfood-binary)` inside a
// branch and run "$x", which is a program the guard does not read, so each
// shim's command line and the file whole move from warn to block, as the
// same lines do written outside a branch. Measured before and after: 7,603
// allow, 54 block and 34 warn, then 7,599 allow, 76 block and 16 warn.
//
// Blocks raised to 78 when the Notification hook's shim landed
// (hooks/notification.sh, iss-2611290852012305): the same launcher, whose
// command line and file whole block as every other shim's do.
//
// Raised to 80 when make precheck's eval lanes came to wait at the narrow load
// gate (iss-2612131723222298): the smoke and evals-cold-reading recipes start
// `$(PRECHECK_GATE) go test …`, which read as shell is a command whose program
// is a substitution's output, blocked as program-name-unknown the way
// `$(call pinned_gofmt,check)` already is. Make expands it to nothing or to
// cmd/precheck-audits -gated before any shell sees the line.
//
// Warns raised to 17, and blocks lowered to 78, when the dependency bot came
// to author its own bumps (adr-2612162248157957). scripts/dependency-reauthor.sh
// went, and with it its three blocks (the file whole, as git-push-force, and
// its two done <<EOF lines, as heredoc-unterminated) and its warn (the token
// line, as unrecognised-launcher). scripts/check-attribution-cases.sh
// gained its dependency-bot cases: they reset their second scratch repository
// with git -C "$deprepo" reset -q --hard "$depbase" on two lines, each read
// alone as git-reset-hard, as the file's own reset of "$repo" already is, and
// a fixture line, - dependency-name: example.com/lib, read alone blocks as
// function-form-unread. Measured before and after: 8,319 inputs, 80 block and
// 16 warn, then 8,459 inputs, 78 block and 17 warn.
//
// Blocks raised to 79 when a download cut short came to say so
// (hooks/bootstrap.sh, efce5e7820): the argument line of its printf opens with
// "$(safe "$asset")", and read alone it blocks as program-name-unknown, the same
// way say_refusal's argument line already did. Measured before and after: 8,459
// inputs and 78 block, then 8,558 inputs and 79 block, with 17 warn each time.
//
// Blocks raised to 80 when a records-only preflight came to run its gates in a
// make of its own (iss-2612042056121798): the recipe line opens with $(MAKE),
// which read as shell is a command whose program is a substitution's output,
// blocked as program-name-unknown the way `$(call pinned_gofmt,check)` already
// is. Make puts its own path there before anything runs the line. Measured
// before and after: 8,558 inputs and 79 block, then 8,559 inputs and 80 block,
// with 17 warn each time.
//
// Blocks raised to 82 when the preflight recipes took on the write protection
// (iss-2612240110361325). One recipe line is $(REAL_WALL_TESTS) alone, and the
// line that starts the preflight holds $(if $(UNPROTECTED), --unprotected).
// Read as shell, each is a command whose program is a substitution's output
// and blocks as program-name-unknown, the way $(MAKE) already does. Make
// expands both before a shell sees them. Measured on this tree: 9,684 inputs,
// 82 block and 17 warn.
//
// Blocks raised to 84 when the fenced lane took a target of its own
// (spc-2610161751056096). Its recipe line opens with $(PRECHECK_GATE), and
// preflight-wall-tests starts it with $(MAKE): each blocks as
// program-name-unknown, as the eval lanes' lines of the same shape do.
// Measured on this tree: 9,686 inputs, 84 block and 17 warn.
const (
	maxSweepBlocks = 84
	maxSweepWarns  = 17
)

func TestFalsePositiveSweepCeiling(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	var inputs []string
	inputs = append(inputs, readCorpus(t, filepath.Join("testdata", "corpus", "repo-mined.txt"))...)
	inputs = append(inputs, readCorpus(t, filepath.Join("testdata", "corpus", "everyday-variables.txt"))...)
	forgeLines := readCorpus(t, filepath.Join("testdata", "corpus", "forge-posting.txt"))
	if len(forgeLines) < 20 {
		t.Fatalf("the forge-posting corpus holds %d lines; it has gone missing", len(forgeLines))
	}
	inputs = append(inputs, forgeLines...)

	mk, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatalf("reading the Makefile: %v", err)
	}
	for _, line := range strings.Split(string(mk), "\n") {
		if !strings.HasPrefix(line, "\t") {
			continue
		}
		line = strings.TrimLeft(strings.TrimSpace(line), "@-")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		inputs = append(inputs, strings.ReplaceAll(line, "$$", "$"))
	}

	var files []string
	for _, glob := range []string{"scripts/*.sh", "hooks/*.sh", ".githooks/*"} {
		ms, _ := filepath.Glob(filepath.Join(root, glob))
		files = append(files, ms...)
	}
	sort.Strings(files)
	if len(files) < 15 {
		t.Fatalf("found %d scripts; the sweep's script corpus has gone missing", len(files))
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("reading %s: %v", f, err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if l := strings.TrimSpace(line); l != "" && !strings.HasPrefix(l, "#") {
				inputs = append(inputs, l)
			}
		}
		if len(b) <= maxCommandBytes {
			inputs = append(inputs, string(b))
		}
	}

	// Two passes: the bundled registry alone, and a registry loaded for a
	// repository that opted into the forge-text check (forge.go,
	// iss-2610142210511831), so the posting commands in the sweep are judged.
	// The armed pass is held to the same ceilings, and to no forge-text
	// verdict at all: every posting command the sweep holds is benign.
	armedRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(armedRoot, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(armedRoot, ".abcd", "config.json"), []byte(`{"outbound": {"forge": true}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	armed, err := Load(armedRoot)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	armed = armed.ReadingFrom(NewFiles(cwd))
	for _, pass := range []struct {
		name string
		r    Registry
	}{{"bundled", Defaults()}, {"forge-text armed", armed}} {
		t.Run(pass.name, func(t *testing.T) {
			sweepPass(t, pass.r, inputs)
		})
	}
}

// sweepPass checks every input against r and holds the counts to the
// ceilings; a forge-text verdict on any input fails it outright.
func sweepPass(t *testing.T, r Registry, inputs []string) {
	t.Helper()
	var allows, warns, blocks, unparsable, forge int
	for _, in := range inputs {
		d, err := r.Check(in)
		if err != nil {
			unparsable++
			continue
		}
		shown := in
		if len(shown) > 160 {
			shown = shown[:160] + "…"
		}
		if contains(d.Matches, forgeTextEntryID) || contains(d.Matches, forgeUnreadEntryID) ||
			contains(d.Matches, forgeDisclosureEntryID) || contains(d.Matches, forgeMentionEntryID) {
			forge++
			t.Errorf("a forge-text verdict on ordinary work: %s %q", d.EntryID, shown)
		}
		switch d.Verdict {
		case VerdictAllow:
			allows++
		case VerdictWarn:
			warns++
			t.Logf("warn  %-28s %q", d.EntryID, shown)
		case VerdictBlock:
			blocks++
			t.Logf("block %-28s %q", d.EntryID, shown)
		}
	}
	t.Logf("sweep: %d inputs, %d allow, %d block, %d warn, %d unparsable, %d forge-text",
		len(inputs), allows, blocks, warns, unparsable, forge)
	if len(inputs) < 2000 {
		t.Fatalf("the sweep holds %d inputs; a corpus has gone missing", len(inputs))
	}
	if blocks > maxSweepBlocks {
		t.Errorf("the sweep blocks %d inputs, over the ceiling of %d: a reading now refuses ordinary work (the log names each)", blocks, maxSweepBlocks)
	}
	if warns > maxSweepWarns {
		t.Errorf("the sweep warns on %d inputs, over the ceiling of %d: a reading now warns on ordinary work (the log names each)", warns, maxSweepWarns)
	}
}
