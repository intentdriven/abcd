package ahoy

// The commit checks' own question (iss-2610241134315056). The hooks setup
// commits in .githooks run only in a clone whose core.hooksPath points there,
// and a fresh clone sets no hooks path, so a clone setup reported clean ran
// none of them. Setting the key chooses every hook git runs in the clone, so
// it is a change only the person approves, asked as its own question, on the
// pattern of the shell-settings offer (shell_path.go):
//
//   - It is asked only of a person at a terminal: --yes never gives the yes,
//     and off a terminal it is never put. Its category is never asked as an
//     approval: the question is its own consent.
//   - It is offered only where no hooks path is set at any scope. A hooks path
//     set outside the clone (a global or system dispatcher, banlist.hooks_path
//     "foreign") is left alone, never shadowed by a local one; a local value
//     naming another directory is the person's, and is reported, not replaced.
//   - Until the hooks run, the install is never reported clean: the gap stays,
//     and the report lists the exact command.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// HooksPathCategory covers pointing git at the committed hooks in this clone.
const HooksPathCategory GapCategory = "hooks-path"

// HooksArmGapID is the offer to point git at the committed hooks.
const HooksArmGapID = "banlist.hooks_unarmed"

// HooksElsewhereGapID is a clone whose own config points git at another
// hooks directory, so the committed hooks do not run; abcd does not replace
// the person's value.
const HooksElsewhereGapID = "banlist.hooks_path_elsewhere"

// ArmHooksCommand is the one command that points this clone's git at the
// committed hooks, which the report lists when the question is not answered.
const ArmHooksCommand = "git config --local core.hooksPath " + guardHooksDirRelPath

// armHooksAsk is the question the offer ends on. Whose hooks they are is said
// here, on the line every form of the question ends with.
const armHooksAsk = "Run the commit checks that come from this repository: set core.hooksPath to " + guardHooksDirRelPath + " in .git/config?"

// localHooksPathUnset reports whether this clone's own config sets no
// core.hooksPath. known is false when git did not answer (not a repository,
// a git that failed), which offers nothing.
func localHooksPathUnset(cwd string) (unset, known bool) {
	out, err := gitutil.Run(cwd, "config", "--local", "--get", "core.hooksPath")
	if err == nil {
		return strings.TrimSpace(out) == "", true
	}
	// Exit status 1 is git's "no such key" in a repository it answers for.
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 1 {
		return true, true
	}
	return false, false
}

// detectHooksArm raises the offer (or, for a local value naming another
// directory, the diagnosis) while abcd's committed guard is installed and git
// does not run it in this clone.
func detectHooksArm(cwd string, h BanlistHealth) []Gap {
	if h.Hook != HookInstalled || h.HooksPath != HooksPathStateUnarmed {
		return nil
	}
	unset, known := localHooksPathUnset(cwd)
	switch {
	case !known:
		return nil
	case unset:
		return []Gap{hooksArmGap()}
	}
	return []Gap{{
		ID: HooksElsewhereGapID, Category: ConfigChange, Scope: "repo",
		Title: "git runs another hooks directory in this clone, not " + guardHooksDirRelPath,
		Detail: "This clone's .git/config sets core.hooksPath to another directory (`git config --local --get core.hooksPath` prints it), " +
			"so the commit checks committed in " + guardHooksDirRelPath + " never run here.",
		FixHint: "Call the hooks in " + guardHooksDirRelPath + "/ from the hooks in that directory, or point git at them yourself: " +
			ArmHooksCommand + " (abcd does not replace a value you set).",
		Required: false, Resolvable: false,
	}}
}

func hooksArmGap() Gap {
	return Gap{
		ID: HooksArmGapID, Category: HooksPathCategory, Scope: "repo",
		Title: "git does not run this repository's commit checks in this clone",
		Detail: GuardHookRelPath + " and the other hooks in " + guardHooksDirRelPath + " are committed, but core.hooksPath is not " +
			"set in this clone, so git never runs them and no commit is checked.",
		FixHint:  "ahoy install asks at a terminal and sets it only on a yes; --yes never sets it. Or run it yourself: " + ArmHooksCommand,
		Required: false, Resolvable: true,
	}
}

// hooksArmStep is the report's step for a clone whose committed hooks git
// does not run.
func hooksArmStep() ReportStep {
	return ReportStep{Step: hooksArmAction,
		Why: "git runs the hooks committed in " + guardHooksDirRelPath + " only once core.hooksPath points there, and this clone sets none."}
}

// hooksArmAction is the step, the same words wherever it is listed, so the
// report lists it once.
const hooksArmAction = "Switch on the commit checks: run abcd ahoy install at a terminal and answer yes to that question, or run " +
	ArmHooksCommand

// hooksUnrun reports whether gaps say committed hooks git does not run, which
// keeps the install from being reported clean.
func hooksUnrun(gaps []Gap) bool {
	return hasGapID(gaps, HooksArmGapID) || hasGapID(gaps, HooksElsewhereGapID)
}

// HooksUnrunNotice is the session-start line for a clone whose committed
// hooks git may not run, or "" when gaps say they run (iss-2610241133284600).
// A clone with no hooks path set runs none of them, so no commit there passes
// a check and nothing else says so until a gate fails afterwards. A clone
// whose own config names another directory may still run them, chained from
// that directory's hooks, so that line says so rather than claiming they never
// run. The text is a constant: nothing in it is read from the repository.
func HooksUnrunNotice(gaps []Gap) string {
	switch {
	case HooksUnarmed(gaps):
		return "abcd: git does not run this repository's commit checks (" + guardHooksDirRelPath +
			") in this clone, so no commit made here is checked. " + hooksArmAction + "."
	case hasGapID(gaps, HooksElsewhereGapID):
		return "abcd: this clone's core.hooksPath names another directory, so the commit checks committed in " +
			guardHooksDirRelPath + " run only if that directory's hooks call them; abcd does not replace a value you set."
	}
	return ""
}

// HooksUnarmed reports whether gaps say no hooks path is set in a clone that
// commits abcd's checks: the one state in which the checks certainly do not
// run.
func HooksUnarmed(gaps []Gap) bool { return hasGapID(gaps, HooksArmGapID) }

// armOffered reports whether this run puts the question: abcd's guard is, or
// is about to be, committed, and no hooks path is set at any scope. The plan
// lists it from the same judgement (personOnlyAsks).
func armOffered(cwd string, det DetectionResult) bool {
	present := gapIDSet(det.Gaps)
	if !present[HooksArmGapID] && !present["banlist.hook_missing"] {
		return false
	}
	if hooksPathState(cwd) != HooksPathStateUnarmed {
		return false
	}
	unset, known := localHooksPathUnset(cwd)
	return known && unset
}

// stepArmHooks makes the offer. It runs after stepBanlist, so it judges the
// guard this run committed, a first install's included, and before the
// outbound shim, which plans against the hooks path this step leaves. It
// never runs under --yes or off a terminal.
func (a *applyCtx) stepArmHooks() {
	if a.autoYes || !atTerminal(a.prompter) {
		return
	}
	root, err := os.OpenRoot(a.cwd)
	if err != nil {
		return
	}
	installed := classifyGuardHook(root, GuardHookRelPath) == HookInstalled
	root.Close()
	if !installed || hooksPathState(a.cwd) != HooksPathStateUnarmed {
		return
	}
	if unset, known := localHooksPathUnset(a.cwd); !known || !unset {
		return
	}
	if !a.prompter.Confirm(armHooksQuestion(a.cwd)) {
		return
	}
	if _, err := gitutil.Run(a.cwd, "config", "--local", "core.hooksPath", guardHooksDirRelPath); err != nil {
		a.refuse("core.hooksPath was not set: " + causeInWords(err) + "; " + ArmHooksCommand + " shows git's reason.")
		a.needYou("Switch on the commit checks yourself: "+ArmHooksCommand,
			"you said yes, and git refused to set it: "+causeInWords(err)+".")
		return
	}
	// Read back: the write is the key git now runs hooks from.
	if hooksPathState(a.cwd) != HooksPathStateArmed {
		a.refuse("core.hooksPath was set, but git does not read it back as " + guardHooksDirRelPath + ".")
		a.needYou("Check what git runs here with `git config --get core.hooksPath`, and set it with "+ArmHooksCommand,
			"you said yes, and git does not read the value back as "+guardHooksDirRelPath+".")
		return
	}
	a.changes = append(a.changes, "switched on the commit checks: core.hooksPath = "+guardHooksDirRelPath+" in this clone's .git/config")
}

// armHooksNamed and ownHooksNamed are how many of the hooks a yes runs, and of
// those it skips, the question names; the rest are counted there and listed by
// ArmHooksInFull, so the question fits its rows whatever the folders hold.
const armHooksNamed, ownHooksNamed = 3, 1

// armHooksQuestion is what the person consents to: which hooks start running,
// what else is in their folder, what stops running, how to undo it, and whose
// hooks they are in the question itself.
func armHooksQuestion(cwd string) string {
	theirs, others := hooksIn(filepath.Join(hooksTop(cwd), guardHooksDirRelPath))
	return armHooksText(theirs, others, ownGitHooks(cwd))
}

// armHooksText is the question over the hooks a yes runs, the count of other
// programs beside them, and the hooks it skips.
func armHooksText(theirs []string, others int, own []string) string {
	text := "A yes lets git run the hooks in " + guardHooksDirRelPath + ", any added or changed later too: " + named(theirs, armHooksNamed)
	if others > 0 {
		text += ", beside " + countOf(others, "other program")
	}
	text += ". It then skips .git/hooks"
	if len(own) > 0 {
		text += " (" + named(own, ownHooksNamed) + ")"
	}
	return text + "; `git config --local --unset core.hooksPath` undoes it.\n" + armHooksAsk
}

// ArmHooksInFull is the list behind the question with the id id, or nil for
// any other: every hook a yes lets git run, and every one it then skips.
func ArmHooksInFull(id, cwd string) []question.Block {
	if id != HooksArmGapID {
		return nil
	}
	theirs, _ := hooksIn(filepath.Join(hooksTop(cwd), guardHooksDirRelPath))
	var blocks []question.Block
	for _, l := range []struct {
		lead  string
		names []string
	}{{"From this repository, a yes lets git run:", theirs}, {"Git then skips, from .git/hooks:", ownGitHooks(cwd)}} {
		if len(l.names) > 0 {
			blocks = append(blocks, question.Block{Kind: question.KindParagraph, Text: l.lead},
				question.Block{Kind: question.KindList, Items: l.names})
		}
	}
	return blocks
}

// named is the first most of names and how many more there are.
func named(names []string, most int) string {
	switch {
	case len(names) == 0:
		return "none yet"
	case len(names) > most:
		return strings.Join(names[:most], ", ") + fmt.Sprintf(" and %d more", len(names)-most)
	}
	return strings.Join(names, ", ")
}

// countOf is "1 thing" or "n things".
func countOf(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

// hooksTop is the folder git resolves a relative core.hooksPath from: the top
// of the working tree cwd is in (a linked worktree's own), which is cwd itself
// wherever git does not answer.
func hooksTop(cwd string) string {
	if top, err := gitutil.Toplevel(cwd); err == nil && top != "" {
		return top
	}
	return cwd
}

// isArmHooksQuestion reports whether text is the commit-checks offer.
func isArmHooksQuestion(text string) bool {
	_, ask := splitConfirm(text)
	return ask == armHooksAsk
}

// ownGitHooks names the hooks in this clone's .git/hooks that git runs now.
func ownGitHooks(cwd string) []string {
	dir, err := gitCommonDir(cwd)
	if err != nil {
		return nil
	}
	names, _ := hooksIn(filepath.Join(dir, "hooks"))
	return names
}

// gitHooks are the hooks git documents (githooks(5)), in the order the question
// names them: those that run outside a commit or a push first (a checkout, a
// merge or pull, a change of a ref or the index, then the rest), since a person
// asked about commit checks expects the others, and last those a commit or a
// push runs. git starts a file in its hooks folder by one of these names and no
// other.
var gitHooks = []string{
	"post-checkout", "post-merge", "reference-transaction", "post-index-change",
	"post-rewrite", "pre-rebase", "pre-auto-gc", "fsmonitor-watchman",
	"applypatch-msg", "pre-applypatch", "post-applypatch", "sendemail-validate",
	"push-to-checkout", "pre-receive", "update", "proc-receive", "post-receive", "post-update",
	"p4-changelist", "p4-prepare-changelist", "p4-post-changelist", "p4-pre-submit",
	"pre-commit", "commit-msg", "pre-push", "pre-merge-commit", "prepare-commit-msg", "post-commit",
}

// hooksIn is which of gitHooks dir holds as a file git would run, in that
// order, and how many other executable files it holds. Each hook is looked up
// by its own name, as git does, so a link is judged by what it points at and
// a file system's own rule on letter case holds; no name is taken from the
// folder.
func hooksIn(dir string) (hooks []string, others int) {
	runs := map[string]os.FileInfo{}
	for _, name := range gitHooks {
		if fi, err := os.Stat(filepath.Join(dir, name)); err == nil && runnable(fi) {
			hooks = append(hooks, name)
			runs[name] = fi
		}
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return hooks, 0
	}
	for _, e := range ents {
		if runs[e.Name()] != nil {
			continue
		}
		fi, err := os.Stat(filepath.Join(dir, e.Name()))
		if err != nil || !runnable(fi) {
			continue
		}
		if hook := runs[strings.ToLower(e.Name())]; hook != nil && os.SameFile(hook, fi) {
			continue // the hook itself, spelt in other letters
		}
		others++
	}
	return hooks, others
}

// runnable reports whether git would run the file fi describes.
func runnable(fi os.FileInfo) bool { return fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0 }
