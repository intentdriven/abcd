package ahoy

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/identity"
	"github.com/intentdriven/abcd/internal/core/shellpath"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The steps only a person can approve (itd-2610240823055889, criterion 3):
// the commit identity, a download, the assistant's settings and the shell
// settings. Each is asked as its own question naming the value and where it
// is written, whatever the answer to the plan or to an approval of a kind of
// change, so none is ever listed under, or declined by, a generic approval.

// personOnlyGap reports whether the gap id is closed by a question of its own
// rather than by the approval of its category: the commit identity's gaps,
// which stepGitIdentity asks about at a terminal.
func personOnlyGap(id string) bool {
	return slices.Contains(establishGapIDs, id) || id == UnrecordedGapID || id == LegacyPinGapID || id == ShellPathOfferGapID ||
		id == HooksArmGapID || id == IgnoreLineGapID
}

// shellSettingsAsks is the line the plan lists for the shell settings
// question (itd-2610240919030303), or nil where stepShellPath will not ask it:
// the folder the run puts abcd in is already on the PATH, the person's
// settings already add it, or the file is one setup does not edit.
var shellSettingsAsks = func(cwd string, det DetectionResult, target string) []string {
	if target == "" {
		return nil
	}
	dir := filepath.Dir(target)
	if dirOnPath(dir) {
		return nil
	}
	plan := shellpath.PlanFor(shellEnv(), dir)
	if plan.State != shellpath.Offer {
		return nil
	}
	return []string{"the shell settings: one line in " + displayPath(plan.File)}
}

// plannedBinTarget is the PATH entry the run will act on, as the plan lists
// it before the run resolves it: the --bin-dir entry, or the entry an owned
// install already holds, else the default. It probes nothing.
func plannedBinTarget(opts InstallOptions, det DetectionResult) string {
	if opts.BinDir != "" {
		return filepath.Join(opts.BinDir, binName)
	}
	return effectiveBinTarget(det.pluginRoot)
}

// statusLineReachable reports whether the status line can be wired in this
// run: what will stand at abcd's PATH place when the run ends is on record
// and passes the checks the wiring makes, or the download question can put a
// copy there first.
func statusLineReachable(cwd string, det DetectionResult, opts InstallOptions, target string, downloadOffered bool) bool {
	if downloadOffered {
		return true
	}
	// A --dev run puts the dev shim at an entry that is abcd's to write, and
	// the line is never wired to the shim, whatever stands there now
	// (iss-2612301119044112).
	if opts.Dev && det.pluginRoot != "" && target != "" && classifyBinTarget(target, det.pluginRoot) != binTargetForeign {
		return false
	}
	// The plugin's verified cache supplies the PATH copy earlier in this run.
	if !opts.Dev && det.pluginRoot != "" && ownedCopySourceReady(cwd, det.pluginRoot) {
		return true
	}
	entry, _ := (&applyCtx{det: det}).statusLineEntry()
	return entry != ""
}

// approvalGaps is the gaps the approvals are asked over: the status-line
// offer is left out where the status line cannot be wired, so it is never
// asked about only to be refused after the answers (iss-2610240823574047).
func approvalGaps(cwd string, det DetectionResult, opts InstallOptions, target string) []Gap {
	_, dl := downloadOffer(cwd, det, opts, target)
	if statusLineReachable(cwd, det, opts, target, dl) {
		return det.Gaps
	}
	return slices.DeleteFunc(slices.Clone(det.Gaps), func(g Gap) bool { return g.ID == StatusLineOfferGapID })
}

// personAsks is the questions only a person answers that a run puts, each
// group the plan's lines for one question, in the order the run asks them.
type personAsks struct {
	ignoreLine, sessions, download, shell, hooks, statusLine, machineIdentity, repoIdentity, tools []string
	// identityAsked is whether the machine identity question is put: the
	// record offer only where there is an identity to propose
	// (stepIdentityRecord), the move of a stored pin whenever it is listed.
	identityAsked bool
}

// accountAsked reports whether the run asks a question about the person's own
// account rather than the repository: the abcd download, the shell settings,
// the status line, or who they commit as on this machine. A run that asks one
// is setting abcd up for the person, the run criterion 5 of
// itd-2610240823055889 holds to six questions plus one per tool
// (dcn-2612111428163372).
func (q personAsks) accountAsked() bool {
	return len(q.download)+len(q.shell)+len(q.statusLine) > 0 || q.identityAsked
}

// list is every line, in the order the run asks.
func (q personAsks) list() []string {
	var out []string
	for _, g := range [][]string{q.ignoreLine, q.sessions, q.download, q.shell, q.hooks, q.statusLine, q.machineIdentity, q.repoIdentity, q.tools} {
		out = append(out, g...)
	}
	return out
}

// personOnlyAsks is the plan's list of the questions that follow whatever the
// answer to it, in the order the run asks them: the replacement of the /.abcd/
// line, the live brief session question (only in a run that asks nothing about
// the person's own account), the abcd download, the shell settings, the commit
// checks, the status line, the commit identity, and one question for each tool
// abcd offers to install. Each is listed only where the run will put it.
func personOnlyAsks(cwd string, det DetectionResult, opts InstallOptions, target string) []string {
	return personOnlyQuestions(cwd, det, opts, target).list()
}

// personOnlyQuestions is personOnlyAsks by question.
func personOnlyQuestions(cwd string, det DetectionResult, opts InstallOptions, target string) personAsks {
	var q personAsks
	present := gapIDSet(det.Gaps)
	if line := ignoreLineAsks(cwd, opts); line != "" {
		q.ignoreLine = append(q.ignoreLine, line)
	}
	tag, dl := downloadOffer(cwd, det, opts, target)
	if dl {
		line := "the abcd download: abcd " + tag + " to " + displayPath(target)
		// An answers file can give this yes from the plan alone, so the plan
		// says what it brings too.
		approvable, _ := presentCategories(det.Gaps, nil)
		has := func(id string) bool { return present[id] }
		if brings := downloadBrings(cwd, det, opts, target, entryGapDriven(approvable, has)); brings != "" {
			line += ". " + strings.TrimSuffix(brings, ".")
		}
		q.download = append(q.download, line)
	}
	// The shell question judges the entry the run leaves, so it is listed
	// only where there will be one.
	if entryWillExist(cwd, det, target, dl) {
		q.shell = append(q.shell, shellSettingsAsks(cwd, det, target)...)
	}
	if armOffered(cwd, det) {
		q.hooks = append(q.hooks, "the commit checks: core.hooksPath set to "+guardHooksDirRelPath+" in this clone's .git/config")
	}
	if present[StatusLineOfferGapID] && statusLineReachable(cwd, det, opts, target, dl) {
		q.statusLine = append(q.statusLine, "the status line: one entry in your assistant's settings, "+displayPath(harnessSettingsPath()))
	}
	switch {
	case present[LegacyPinGapID]:
		q.machineIdentity = append(q.machineIdentity, "the commit identity: move the identity this repository names to its owner's own record on this machine")
		q.identityAsked = true
	case present[UnrecordedGapID]:
		q.machineIdentity = append(q.machineIdentity, "the commit identity: record who you commit as, on this machine")
		_, ok, err := identity.ProposeRecord(cwd)
		q.identityAsked = err == nil && ok
	}
	for _, id := range establishGapIDs {
		if present[id] {
			q.repoIdentity = append(q.repoIdentity, "the commit identity: who commits here, in this repository's .git/config")
			break
		}
	}
	// A tool is asked about only where abcd offers its own copy: a copy it
	// will use, or a tool it cannot install here, asks nothing.
	for _, g := range det.Gaps {
		if g.Category == Dependency && g.Tool != nil && g.Resolvable && g.Tool.Plan != nil && g.Tool.Plan.Action == tools.InstallOwn {
			q.tools = append(q.tools, "installing "+g.Tool.Tool+", a tool abcd uses")
		}
	}
	// The live brief session question runs after the README pair and before
	// the download (stepSessions); --live-sessions answers it unasked. It
	// waits while the run sets abcd up for the person (sessionsWait).
	if present[SessionsOfferGapID] && opts.LiveSessions == "" && !q.accountAsked() {
		q.sessions = append(q.sessions, "the live brief session question: whether the team edits its brief live, and where sessions may run, kept in .abcd/config.json")
	}
	return q
}

// sessionsWait reports whether the live brief session question waits for a
// later run: this run asks a question about the person's own account
// (personAsks.accountAsked). The question is the team's, not the account's,
// and is none of the six a fresh account's setup asks (dcn-2612111428163372);
// asking it there would make seven. It is asked on the next setup run, once
// the account is set up, and by abcd session start, and the run's report
// lists it under optional_skipped with --live-sessions, which answers it in
// any run.
func sessionsWait(cwd string, det DetectionResult, opts InstallOptions, target string) bool {
	return personOnlyQuestions(cwd, det, opts, target).accountAsked()
}

// entryWillExist reports whether the run leaves abcd's PATH entry on disk:
// it is there now, the download question can put it there, or the plugin's
// verified cache supplies the copy.
func entryWillExist(cwd string, det DetectionResult, target string, downloadOffered bool) bool {
	if target == "" {
		return false
	}
	if present, err := fsutil.ExistsNoFollow(target); err == nil && present {
		return true
	}
	return downloadOffered || (det.pluginRoot != "" && ownedCopySourceReady(cwd, det.pluginRoot))
}
