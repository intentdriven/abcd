package ahoy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/shellpath"
	"github.com/intentdriven/abcd/internal/fsutil"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/tools"
)

// Install runs detect + apply over the approved categories. It is idempotent:
// a re-run with zero required+resolvable gaps writes nothing and reports
// "already_up_to_date".
func Install(cwd string, opts InstallOptions, p Prompter) (InstallResult, error) {
	res, err := install(cwd, opts, p)
	if err != nil {
		return res, err
	}
	res.readmeAwaitsConfig = slices.Contains(res.OptionalSkipped, ReadmeOfferGapID) && !readmeStorable(cwd)
	res.sessionsAwaitsConfig = slices.Contains(res.OptionalSkipped, SessionsOfferGapID) && !readmeStorable(cwd)
	res.explain()
	res.composeReport()
	return res, nil
}

// install is Install without the person-facing summary, which Install composes
// once over whichever of the several outcomes below was reached.
func install(cwd string, opts InstallOptions, p Prompter) (res InstallResult, err error) {
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return InstallResult{}, err
	}
	if p == nil {
		p = RefusingPrompter{}
	}

	// No git, no repository or no agent harness: there is nothing to set up,
	// so setup stops before its first question with one message naming what
	// is missing (setup_basics.go).
	if !gitInstalled() {
		return InstallResult{Status: "refused", Notes: []string{missingGitStop()}}, nil
	}
	det, err := detectJudged(abs)
	if err != nil {
		return InstallResult{}, err
	}
	// The host-reach warnings, set once the run is past its refusals and its
	// adoption question (below).
	var hostReach []Gap
	// The question limits' unread layer, when one was not read (below): every
	// outcome past the resolution carries it, for the front door to say.
	var limitsUnread string
	// Every outcome past detection carries the warnings, the early returns
	// included: a tool's own file holding the owner's words hides AGENTS.md
	// whether or not this run changed anything. The full apply sets them from
	// its final detection instead.
	defer func() {
		if err == nil {
			res.limitsUnread = limitsUnread
		}
		if err == nil && res.Warnings == nil {
			res.Warnings = installWarnings(det.Gaps, hostReach)
		}
		if err == nil && res.needs == nil && res.Status != "refused" && res.Status != "aborted" {
			res.needs = remainingSteps(abs, det.Gaps)
		}
		// An early return judged nothing it did not change: committed hooks
		// git does not run keep it from being reported up to date.
		if err == nil && res.Status == "already_up_to_date" && hooksUnrun(det.Gaps) {
			res.heldByHooks, res.Status = res.Status, "partial"
		}
	}()

	// Not a repository, or no harness: nothing to act on, said in one message.
	if reason := setupBasicsStop(det); reason != "" {
		return InstallResult{Status: "refused", Notes: []string{reason}}, nil
	}

	// A committed `.abcd` that exists but is NOT a real directory — a symlink
	// (git mode 120000) or any non-directory — gates the whole install
	// (GHSA-xrf8-4432-gw2f). classify keys ManagedRepo off a marker block alone, so
	// a hostile clone can classify managed while `.abcd` is a symlink pointing
	// outside the tree; the config/rules/identity writers would then resolve
	// cwd/.abcd/... through it and land attacker-chosen JSON outside the clone.
	// The IsRealDir result is a WRITE GATE here, not merely a detection signal: the
	// install refuses up front so nothing is half-written, and the InRoot writers
	// below are the second, structural line of defence.
	if reason := abcdDirHazard(abs); reason != "" {
		return InstallResult{Status: "refused", Notes: []string{reason}}, nil
	}

	// itd-111 refusal: a binary that is stale against its own source tip, or
	// whose vintage cannot be determined, must not run stale install logic
	// against the machine — the trap the evidence session (iss-228) fell into.
	// The check is disk-only; an explicit --allow-stale-binary override proceeds.
	// It sits before the adoption question and before resolveInstallTarget, whose
	// --bin-dir writability probe creates and removes a temp file, so a refusal
	// asks nothing and touches nothing (AC2, iss-2609291942529461).
	if !opts.AllowStaleBinary {
		if reason := staleBinaryRefusal(currentVintage(), abs); reason != "" {
			return InstallResult{Status: "refused", Notes: []string{reason}}, nil
		}
	}

	// A docs.target setup no longer writes (claude_md, both) stops the run
	// before its first write and before the adoption question, unless this run
	// changes that one setting to a value setup writes: the person is told the
	// one command, and nothing is half-done (itd-2610030814013772, A6).
	if reason := retiredDocsTargetRefusal(abs, opts.ValueOverrides); reason != "" {
		return InstallResult{Status: "refused", Notes: []string{reason}}, nil
	}

	// A --readme-parts value naming a part abcd does not write stops the run
	// before its first write, naming the parts it does.
	if opts.ReadmeParts != "" {
		if _, perr := ParseReadmeParts(opts.ReadmeParts); perr != nil {
			return InstallResult{Status: "refused", Notes: []string{perr.Error()}}, nil
		}
	}

	// A --live-sessions value that is not an answer stops the run before its
	// first write, naming the answers.
	if opts.LiveSessions != "" {
		if perr := ParseLiveSessions(opts.LiveSessions); perr != nil {
			return InstallResult{Status: "refused", Notes: []string{perr.Error()}}, nil
		}
	}

	// The question limits in force here (layered.QuestionLimits,
	// itd-2610301914350541), resolved once before the first question: the
	// README pair is cut to them. A refused value stops the run here, before
	// any question, naming the key, the value, the bounds and the file; a file
	// that could not be read leaves the defaults in force, and the front door
	// says so.
	limits, unreadLimits, lerr := questionLimits(abs)
	if lerr != nil {
		return InstallResult{Status: "refused", Notes: []string{limitsRefusal(lerr)}}, nil
	}
	limitsUnread = unreadLimits

	// The yes to the after-update offer (--only-waiting): only what waits is
	// put, and the yes approved every kind of change.
	opts, waiting, err := onlyWaitingRun(abs, det, opts)
	if err != nil {
		return InstallResult{}, err
	}
	if waiting != nil {
		p = waiting.prompter(p)
	}

	// git not answering is not an unmanaged repository: the repository may be
	// registered, so install never ASKS to adopt it on that reading
	// (iss-2610051434156079). An explicit --adopt is the person's own word and
	// stands; without one, nothing is installed until git answers.
	gitUnanswered := det.RepoIdentity.RootErr()
	if det.RootSHA != "" {
		gitUnanswered = nil
	}
	if gitUnanswered != nil && det.FolderKind == UnmanagedRepo && opts.Adopt == nil {
		return InstallResult{}, wordedError{
			text: "git gave no root commit for this repository (" + rootCommitCause(gitUnanswered) +
				"), so abcd cannot tell whether it already manages it; run the install again once git answers, or pass --adopt to adopt it anyway",
			cause: gitUnanswered,
		}
	}

	// The plan screen (setup_plan.go): for a repository abcd does not manage
	// yet it is asked before the adoption, which proceeding or customising
	// approves, so the plan is the one question that adopts.
	planAsked := false
	var planChoice PlanChoice
	if det.FolderKind == UnmanagedRepo && opts.Adopt == nil {
		var np Prompter
		np, planChoice, planAsked = askSetupPlan(abs, det, opts, plannedBinTarget(opts, det), p)
		if planAsked {
			if planChoice == PlanCancel {
				return InstallResult{Status: "aborted"}, nil
			}
			p = np
			yes := true
			opts.Adopt = &yes
		}
	}

	// Adoption gate for an unmanaged repo.
	adopted := false
	if det.FolderKind == UnmanagedRepo {
		switch {
		case opts.Adopt != nil && !*opts.Adopt:
			return InstallResult{Status: "aborted"}, nil
		case opts.Adopt != nil && *opts.Adopt:
			adopted = true
		default:
			if !p.Confirm("Adopt this unmanaged repo into abcd?") {
				return InstallResult{Status: "aborted"}, nil
			}
			adopted = true
		}
	}
	_ = adopted

	// What keeps AGENTS.md from the agent tool from outside the project's own
	// files: a personal file at the root, a file in a folder above it, an old
	// host (itd-2610030814013772). Install checks only, made once per run and
	// never by Detect, which the status board and the hooks also call. It runs
	// a subprocess, so it waits until the run is past every refusal above and
	// the adoption question: a run that refuses or is declined starts nothing.
	hostReach = detectHostReach(abs)

	// Where the PATH entry goes, decided BEFORE any write but AFTER the adoption
	// gate: an explicit --bin-dir abcd cannot write to fails the whole install
	// loudly rather than being discovered halfway through, and abcd never re-runs
	// itself with privilege. Deciding it after adoption keeps the writability
	// probe — which creates and removes a temp file — out of a run the user
	// declines.
	binTargetPath, err := resolveInstallTarget(opts, det.pluginRoot)
	if err != nil {
		return InstallResult{}, err
	}

	// Idempotency: zero required+resolvable gaps => exact no-op. Three exceptions
	// fall through: the person's own identity record (and the move of a pin
	// the repository still stores) and the status-line offer, the optional
	// gaps install closes against a confirmed answer (never under --yes), as
	// their fix hints advertise; and an explicit value override that
	// differs from the persisted config, which forces an apply-as-update on an
	// otherwise-clean repo (iss-107).
	// An explicit --dev (or a plain install over an existing dev shim) forces an
	// apply-as-update on an otherwise-clean repo, the same way an explicit value
	// override does (iss-107): the requested install mode differs from what is on
	// disk, so there is work to do even with zero gaps.
	modeForced := modeWouldChange(opts, det, binTargetPath)

	if len(actionable(det.Gaps)) == 0 &&
		!(!opts.Yes && len(optionalAskable(abs, det.Gaps, p)) > 0) &&
		!overridesWouldChange(abs, opts.ValueOverrides) &&
		!attributionWouldChange(abs, opts) &&
		!readmeWouldChange(abs, opts) &&
		!sessionsWouldChange(abs, opts) &&
		!outboundWouldChange(abs, opts) &&
		!modeForced {
		// One state reaches here that is NOT a no-op: a config.json that could not
		// be parsed. It raises exactly one gap, deliberately non-resolvable — the
		// file is the user's data — so it counts zero actionable gaps, and
		// overridesWouldChange reports "no change" because it cannot read the file
		// to compare against. Reporting that as already_up_to_date is the loudest
		// possible silence: abcd has stopped touching the repo's config and an
		// explicit --visibility went nowhere. Say both, and say them here, because
		// no apply step — and so no applyCtx — will run to say them later.
		if gapIDSet(det.Gaps)[malformedConfigGapID] {
			_, cfgErr := loadPersistedInstallConfig(abs)
			return InstallResult{
				Status:          "partial",
				Notes:           malformedConfigNotes(cfgErr, opts.ValueOverrides),
				OptionalSkipped: optionalSkipped(opts, abs, det.Gaps, p),
			}, nil
		}
		// An owned copy is the entry this run would report as abcd's without
		// promoting anything, so it is verified first, read-only, and a copy
		// that fails keeps the run from being reported up to date
		// (iss-2610120955431790).
		if !opts.Dev {
			if note, check, why := entryCopyCheck(binTargetPath, det.pluginRoot, abs, opts.VerifyProvenance); note != "" {
				return InstallResult{
					Status:          "partial",
					Remaining:       []string{UnverifiedCopyGapID},
					Notes:           append(append(readmeStandingNotes(abs, opts), outboundStandingNotes(abs, opts)...), note),
					OptionalSkipped: optionalSkipped(opts, abs, det.Gaps, p),
					unverifiedCheck: check,
					unverifiedWhy:   why,
				}, nil
			}
		}
		// The README parts this run had nothing to write still say what was
		// omitted or left, since no apply step runs to say it.
		return InstallResult{
			Status:          "already_up_to_date",
			Notes:           append(readmeStandingNotes(abs, opts), outboundStandingNotes(abs, opts)...),
			OptionalSkipped: optionalSkipped(opts, abs, det.Gaps, p),
		}, nil
	}

	// A repository abcd already manages is shown the plan once the run knows
	// there is something to do.
	if !planAsked {
		var np Prompter
		np, planChoice, planAsked = askSetupPlan(abs, det, opts, binTargetPath, p)
		if planAsked {
			if planChoice == PlanCancel {
				return InstallResult{Status: "aborted"}, nil
			}
			p = np
		}
	}

	// A value flag that would change a saved setting is held to the settings
	// approval like any other settings change, so it puts the config-change
	// question even where no config-change gap would (iss-2610071538032843).
	// The status line is never asked about where it cannot be wired
	// (iss-2610240823574047).
	approved, declined := resolveApproval(approvalGaps(abs, det, opts, binTargetPath), opts, overrideChanges(abs, opts.ValueOverrides), p)

	ac := &applyCtx{
		cwd:          abs,
		det:          det,
		approved:     approved,
		overrides:    opts.ValueOverrides,
		prompter:     p,
		gapPresent:   gapIDSet(det.Gaps),
		autoYes:      opts.Yes,
		devMode:      opts.Dev,
		modeForced:   modeForced,
		binTarget:    binTargetPath,
		attribution:  opts.Attribution,
		outbound:     opts.Outbound,
		confirmTool:  opts.ConfirmTool,
		provenance:   opts.VerifyProvenance,
		readmeFlag:   opts.ReadmeParts,
		sessionsFlag: opts.LiveSessions,
		sessionsWait: sessionsWait(abs, det, opts, binTargetPath),
		waiting:      waiting,
		opts:         opts,
		limits:       limits,
	}

	// Ordered apply steps.
	ac.stepSkeleton()
	cfg := ac.stepConfigValues()
	ac.stepVisibility(cfg)
	// After stepVisibility, never before: the local tier and the private stub
	// inside it are only written once the .gitignore fence that keeps them
	// untracked is on disk.
	ac.stepLocalTier()
	// After both, and before the private stub: whatever they did, git keeps
	// the local tier out (ignore_tier.go).
	ac.stepKeepLocalTier()
	// The committed tiers the repository lint requires, with the shared tier's
	// decisions folder (iss-2610071538028804, spc-2610110931381316).
	ac.stepCommittedTiers()
	ac.stepBanlist()
	// Beside the guard hooks, and after them: both land in the same committed hooks
	// directory, and the EOL pin stepBanlist appends covers `.githooks/*`.
	ac.stepAttributionHook()
	ac.stepOutboundHook()
	ac.stepOutboundForge()
	ac.stepHistory()
	ac.stepMarker(cfg)
	// After stepMarker, before stepSymlink: the README pair's place in
	// setup's fixed order (decision 7).
	ac.stepReadme()
	// After the README pair: the live brief session questions.
	ac.stepSessions()
	// Before stepSymlink: where abcd is not on the PATH and no verified copy
	// is to hand, the download question puts it there (abcd_download.go).
	ac.stepDownload()
	ac.stepSymlink()
	// After stepSymlink, never before: the record names the entry that step
	// leaves on PATH, and the hooks read it before they will run that entry.
	ac.stepPathEntry()
	// After stepPathEntry: the shell-settings offer judges the entry this run
	// left on disk, and is the first of the consent questions.
	ac.stepShellPath()
	// After stepBanlist, which commits the guard, and before the outbound
	// shim, which plans against the hooks path this leaves: the commit checks'
	// own question (iss-2610241134315056).
	ac.stepArmHooks()
	// After the PATH-entry steps: abcd.binary names the verified copy they left.
	ac.stepOutboundBinary()
	// After stepOutboundBinary: the shim finds abcd through the abcd.binary it
	// wrote, and the two notes read in that order.
	ac.stepOutboundShim()
	// After stepPathEntry: the harness command names the entry the two steps
	// above actually left on PATH.
	ac.stepStatusLine()
	// After the status line, the order the consent questions are asked in.
	ac.stepOracleRouting()
	// After the routing offers: the last of the repository consent questions.
	ac.stepDrainRule()
	// After the last consent question, and so after stepMarker, whose
	// retraction may just have left a tool's own file blank: the retirement
	// offers, one question per file, asked only at a terminal.
	ac.stepConventionsFiles()
	ac.stepRules()
	ac.stepVersionStamp()
	// The person's own identity record first (itd-2610240918547728): a pin the
	// repository still stores moves to its owner's machine, else a person with
	// no record is offered one; each is its own question, asked only at a
	// terminal. Then the repository's git identity is mended against it.
	ac.stepIdentityMigrate()
	ac.stepIdentityRecord()
	ac.stepGitIdentity()
	// The tools last of the questions only a person answers, in the order the
	// plan lists them (personOnlyAsks): nothing above runs a tool, and the
	// final detection below judges the copy this step leaves.
	ac.stepDependencies()
	// After every step that asks its questions first: the kind is the last
	// answer a piped install gives (itd-2609150819432059).
	ac.stepArtefact()
	// Last, because it describes the entry the steps above actually wrote.
	ac.noteReachability()

	// Re-detect to compute what remains.
	final, err := detectJudged(abs)
	if err != nil {
		return InstallResult{}, err
	}
	remaining := gapIDs(actionable(final.Gaps))

	if ac.unverifiedCheck != "" {
		// Detection classifies the copy by its record and never asks the
		// network, so it reports nothing outstanding; the check this run made
		// says otherwise, and the run is not reported green over it.
		remaining = append(remaining, UnverifiedCopyGapID)
		sort.Strings(remaining)
	}
	status := "clean"
	if len(remaining) > 0 {
		status = "partial"
	}
	heldByHooks := ""
	if hooksUnrun(final.Gaps) && status != "partial" {
		// Committed hooks git does not run are not a finished setup, whether
		// the question was declined, not asked, or the value is the person's
		// (iss-2610241134315056).
		heldByHooks, status = status, "partial"
	}
	if ac.configMalformed {
		// The config could not be parsed, so nothing that depends on it ran.
		// config.malformed is a diagnostic (non-resolvable) gap and so never
		// counts in Remaining, but a run that refused its own config is not clean.
		status, heldByHooks = "partial", ""
	}
	return InstallResult{
		Status:             status,
		Warnings:           installWarnings(final.Gaps, hostReach),
		Writes:             ac.writes,
		Changes:            ac.changes,
		Remaining:          remaining,
		DeclinedCategories: declined,
		Notes:              ac.notes,
		OptionalSkipped:    ac.withWaitingSessions(optionalSkipped(opts, abs, final.Gaps, p), final.Gaps),
		writeKinds:         ac.writeKinds,
		unverifiedCheck:    ac.unverifiedCheck,
		unverifiedWhy:      ac.unverifiedWhy,
		// Never nil, so the fallback above, read from the detection before
		// the run, is only for the outcomes that made no second one.
		needs:       append(append([]ReportStep{}, ac.needs...), remainingSteps(abs, final.Gaps)...),
		noted:       ac.noted,
		heldByHooks: heldByHooks,
		owed:        owedCategories(final.Gaps, remaining),
	}, nil
}

// owedCategories is the kinds of change a repository still lacks something in
// after a run: a gap that remains, or a required one that is no optional offer.
// A declined kind outside them took nothing the setup needs.
func owedCategories(gaps []Gap, remaining []string) map[GapCategory]bool {
	owed := map[GapCategory]bool{}
	for _, g := range gaps {
		if slices.Contains(remaining, g.ID) || g.Required && !optionalGapID(g.ID) {
			owed[g.Category] = true
		}
	}
	return owed
}

// abcdDirHazard reports a committed `.abcd` that exists but is not a real
// directory — a symlink or any non-directory a hostile clone plants so the
// repo-.abcd writers escape the working tree (GHSA-xrf8-4432-gw2f). It returns a
// human-facing refusal reason for that state, and "" when `.abcd` is absent (a
// fresh install creates it, contained) or a real directory (the ordinary managed
// repo). Lstat, never Stat: a dangling symlink and one that resolves must both
// read as the symlink they are, not as their target.
func abcdDirHazard(cwd string) string {
	fi, err := os.Lstat(filepath.Join(cwd, ".abcd"))
	if err != nil {
		// Absent (or unstattable): there is nothing to escape through, and the
		// InRoot writers create `.abcd` contained under the repo root.
		return ""
	}
	if fi.IsDir() && fi.Mode()&os.ModeSymlink == 0 {
		return "" // a real directory: the ordinary managed repo
	}
	return "refused to install: .abcd exists but is not a real directory (it is a symlink or a non-directory). " +
		"A committed .abcd symlink would redirect config, rules, and identity writes outside the clone. " +
		"Remove or replace .abcd with a real directory and re-run."
}

// resolveInstallTarget decides where the PATH entry goes, before any write.
//
// The default is the field-standard single-user location (~/.local/bin), created
// when absent; an abcd-owned entry already on PATH is adopted exactly where it
// stands, so a second install is never planted beside a working one. A
// system-wide directory is reachable only through an explicit --bin-dir, and an
// unwritable one is an error: abcd never escalates privileges, so there is
// nothing to fall back to and pretending otherwise would install nothing while
// reporting success.
func resolveInstallTarget(opts InstallOptions, pluginRoot string) (string, error) {
	if opts.BinDir == "" {
		return adoptedBinTarget(pluginRoot), nil
	}
	dir, err := filepath.Abs(opts.BinDir)
	if err != nil {
		return "", fmt.Errorf("abcd ahoy install: --bin-dir %s is not a usable path: %w", opts.BinDir, err)
	}
	// Probe writability without creating the directory: dirWritable creates and
	// removes one temp file in it (or in its nearest existing parent), and the
	// directory itself is created by the apply step, under the same approval as
	// every other write. install runs the stale-binary refusal before this probe.
	probe, existing := dir, false
	if fi, serr := os.Stat(dir); serr == nil {
		if !fi.IsDir() {
			return "", fmt.Errorf("abcd ahoy install: --bin-dir %s is not a directory", displayPath(dir))
		}
		existing = true
	} else {
		probe = nearestExistingDir(dir)
	}
	if !dirWritable(probe) {
		detail := "it could not be created — " + displayPath(probe) + " is not writable"
		if existing {
			detail = "no file can be created in it"
		}
		return "", fmt.Errorf("abcd ahoy install: --bin-dir %s is not writable (%s). abcd never escalates privileges — name a directory you own, or omit --bin-dir to install into ~/.local/bin", displayPath(dir), detail)
	}
	return filepath.Join(dir, binName), nil
}

// nearestExistingDir walks up from dir to the first directory that exists — the
// one whose writability decides whether dir can be created at all.
func nearestExistingDir(dir string) string {
	for {
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		if fi, err := os.Stat(parent); err == nil && fi.IsDir() {
			return parent
		}
		dir = parent
	}
}

// adoptedBinTarget is the PATH entry abcd owns and acts on when no --bin-dir is
// given: an existing owned entry adopted exactly where it stands, else a
// dangling one of ours repaired in place (the entry the user already has on
// PATH, rather than a second one elsewhere), else the default location.
// Empty when the home directory cannot be resolved — there is no user-scope
// location to write, and inventing a privileged one is what iss-171 removes.
//
// With no plugin root the one shape still found on PATH is the dangling link
// ~/.abcd.noindex/path-entry records: the record vouches for it without a root, and it
// is exactly what is left when abcd is gone, the case the owned dangling gap
// sends to `ahoy uninstall`.
func adoptedBinTarget(pluginRoot string) string {
	if pluginRoot != "" {
		if e, ok := ownedPathEntry(pluginRoot); ok {
			return e.path
		}
		if e, ok := danglingPathEntry(pluginRoot); ok {
			return e.path
		}
	} else if p, ok := recordedDanglingPathEntry(); ok {
		return p
	}
	return binTarget()
}

// applyCtx threads the approved-category set and accumulated writes through the
// ordered apply steps.
type applyCtx struct {
	cwd        string
	det        DetectionResult
	approved   map[GapCategory]bool
	overrides  map[string]string
	prompter   Prompter
	gapPresent map[string]bool
	writes     []string
	// writeKinds runs parallel to writes: what each write is, for the summary.
	writeKinds      []writeKind
	changes         []string       // human-readable value changes an explicit override forced
	notes           []string       // loud refusals (refuse) and informational lines (inform), in the order they arose
	autoYes         bool           // --yes: every category auto-approved without interaction
	waiting         *waitingFilter // --only-waiting: what this run puts; nil otherwise
	devMode         bool           // --dev: install the track-latest shim instead of the symlink
	modeForced      bool           // the requested install mode differs from the on-disk state
	attribution     bool           // --attribution: opt this repo into the committed prompt hook
	outbound        bool           // --outbound: opt this repo into both outbound checks, and name the verified copy in abcd.binary
	verifiedCopy    string         // the owned PATH copy whose build provenance this run verified; "" when none
	binTarget       string         // the resolved PATH entry this run installs (never re-derived)
	confirmTool     tools.Confirm
	readmeFlag      string          // --readme-parts as given; "" when not given
	sessionsFlag    string          // --live-sessions as given; "" when not given
	sessionsWait    bool            // the live brief session question waits for a later run (sessionsWait)
	provenance      ProvenanceCheck // the build-provenance check a cache promotion must pass; nil refuses
	unverifiedCheck string          // the hand check for an owned copy whose provenance failed; non-empty reports UnverifiedCopyGapID
	unverifiedWhy   string          // why that copy was not verified, when a fact other than the check says so (an older release than the mark)

	visibilityForced bool     // an explicit --visibility override overwrote a valid value
	visibilityWas    string   // the visibility saved before this run, "" for none
	docsTargetForced bool     // a --docs-target override overwrote a valid value, or this run chose the first one
	markerRetract    []string // marker files a narrowed docs-target override de-selected
	configMalformed  bool     // config.json could not be parsed; the refusal note was given once

	shellPlan  *shellpath.Plan // what stepShellPath found for the entry's folder; nil when it did not look
	shellAdded bool            // stepShellPath added the PATH line this run
	opts       InstallOptions  // the run's options, as the plan left them
	limits     question.Limits // the question limits in force, resolved once before the first question
	downloaded bool            // stepDownload wrote the verified release to the PATH target
	// needs is what a step the person approved left for them when it failed:
	// the step to take by hand and why, reported in the default report ahead
	// of the gaps the run left (itd-2610240918594138, criterion 2).
	needs []ReportStep
	// noted is what the run left as it found it and the person may want to
	// know: the report's noted sentences.
	noted []string
}

// note is the receipt seam; it lives in receipt.go with the path scrub it
// applies, because every apply step below reports its writes through it.

// refuse records a thing abcd deliberately did not do, and why. A refusal that
// shows up only as a still-open gap reads as a silent failure, so the reason
// travels with the install result. Callers pass text already rendered for a
// human — user-scope paths in tilde form.
func (a *applyCtx) refuse(reason string) { a.notes = append(a.notes, reason) }

// inform records something abcd DID that the operator should hear about and
// that no write receipt says — a removal, typically. It travels in the same
// notes as a refusal, because the person reads both in one place, but it is a
// separate call so a reader of the code never mistakes a success for a refusal.
func (a *applyCtx) inform(line string) { a.notes = append(a.notes, line) }

// needYou records what a change the person said yes to, and that then failed,
// leaves them to do: the exact step, and why. A failure of an approved change
// is never only a note behind --details.
func (a *applyCtx) needYou(step, why string) {
	a.needs = append(a.needs, ReportStep{Step: step, Why: why})
}

// refuseMalformedConfig records, once per run, that .abcd/config.json could not
// be parsed and that no step will touch it. Three steps read the file
// (stepConfigValues, stepMarker, stepVersionStamp) and each must fail safe on
// the same error — the advisory GHSA-mchq-gm34-3j34 is precisely one of them
// rebuilding the file another had refused — but the operator needs the reason
// once, not three times.
func (a *applyCtx) refuseMalformedConfig(err error) {
	if a.configMalformed {
		return
	}
	a.configMalformed = true
	a.notes = append(a.notes, malformedConfigNotes(err, a.overrides)...)
}

// malformedConfigNotes renders everything a run that could not parse
// .abcd/config.json owes the operator: the refusal and its cause, and —
// separately — which explicitly-typed value overrides were dropped with it.
//
// It is a free function rather than a method because the SECOND caller has no
// applyCtx: the idempotency early return in Install fires before the first apply
// step is built, and config.malformed is a required but non-resolvable gap, so a
// repo whose config abcd has stopped touching counts zero actionable gaps and
// reported already_up_to_date with nothing to say at all.
func malformedConfigNotes(err error, overrides map[string]string) []string {
	notes := []string{"refused to touch .abcd/config.json: it could not be parsed (" + errText(err) +
		") — repair the file (a merge-conflict marker is the usual cause) and re-run `abcd ahoy install`; " +
		"no config value, marker block or setup stamp was written."}
	if dropped := droppedOverrides(overrides); dropped != "" {
		notes = append(notes, "the value override(s) this run was given ("+dropped+
			") were NOT applied: every config value is written into .abcd/config.json, which this run refused to touch.")
	}
	return notes
}

// droppedOverrides renders the explicit value overrides a refused config.json
// swallowed, as a sorted "key=value" list. A flag the operator typed and abcd
// silently ignored is the failure mode this closes: `--visibility public` over
// an unparseable config leaves the repo private and said so nowhere.
func droppedOverrides(overrides map[string]string) string {
	pairs := make([]string, 0, len(overrides))
	for k, v := range overrides {
		if v == "" {
			continue
		}
		pairs = append(pairs, k+"="+v)
	}
	sort.Strings(pairs)
	return strings.Join(pairs, ", ")
}

func (a *applyCtx) has(id string) bool { return a.gapPresent[id] }

// stepDependencies is the explain-then-install mode at ahoy (itd-63). For each
// dependency gap it hands the tool registry's explanation to the front door's
// confirmation and, only on a yes, installs the pinned, checked download into
// the person's own bin folder (itd-2610240918594138). What was installed, and
// how far it was checked, is a change; a no, a failure or a caller that asked
// nothing is a note carrying the explanation and the capability's standing
// ("continuing on the native secret scanner"), never a silent skip. A copy that
// became usable since detection (installed meanwhile) is used, and nothing is
// asked. The category approval gates reaching this step at all; it never
// stands in for the per-tool answer.
func (a *applyCtx) stepDependencies() {
	if !a.approved[Dependency] && !a.asksToolsItself() {
		return
	}
	for _, g := range a.det.Gaps {
		if g.Category != Dependency || g.Tool == nil {
			continue
		}
		// Whether the person said yes, so a download that then fails is a
		// step left for them rather than a note.
		said := false
		confirm := a.confirmTool
		if confirm != nil {
			inner := confirm
			confirm = func(e tools.Explanation) tools.Answer {
				ans := inner(e)
				said = ans.Yes
				return ans
			}
		}
		res := newToolInstaller(a.cwd).Install(g.Tool.Tool, g.Tool.Capability, confirm)
		if res.Ready && !res.Ran {
			continue
		}
		if res.Ready {
			a.changes = append(a.changes, receiptPath(a.cwd, "dependency: "+res.Summary()))
			continue
		}
		if !res.Ran {
			for _, line := range g.Tool.Lines() {
				a.refuse(receiptPath(a.cwd, "dependency: "+line))
			}
		}
		a.refuse(receiptPath(a.cwd, "dependency: "+res.Summary()))
		if said {
			a.needYou("Install "+g.Tool.Tool+" yourself: "+g.Tool.StepText(),
				receiptPath(a.cwd, "abcd's download of "+g.Tool.Tool+" after your yes did not install: "+strings.TrimSuffix(res.Why, ".")+"."))
		}
	}
}

// asksToolsItself reports whether each tool's question reaches a person at a
// terminal, which makes it its own consent: the kind-of-change approval is
// then not asked for the tools (resolveApproval), and no answer to another
// approval drops a tool's question (itd-2610240823055889, criterion 3).
func (a *applyCtx) asksToolsItself() bool { return !a.autoYes && atTerminal(a.prompter) }

// newToolInstaller is the tool installer seam, guarded on the repository the
// install runs in; a test swaps it for one that records instead of executing.
var newToolInstaller = tools.Default

// stepSkeleton writes .abcd/config.json seed when the skeleton gap is present.
// Detection saw no file, but that read was before the lock: a config another
// abcd wrote since is kept, never replaced by the seed (iss-127).
func (a *applyCtx) stepSkeleton() {
	if !a.approved[SafeAutocreate] || !a.has("skeleton.config_missing") {
		return
	}
	wrote := false
	err := withConfigLock(a.cwd, func() error {
		if _, err := os.Lstat(configPath(a.cwd)); !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		cfg := map[string]any{"meta": map[string]any{"schema_version": 1}}
		if err := writeConfig(a.cwd, cfg); err != nil {
			return err
		}
		wrote = true
		return nil
	})
	if err != nil {
		a.refuse("could not write the starter settings file .abcd/config.json: " + errText(err))
		return
	}
	if wrote {
		a.note(writeSetupRecord, configPath(a.cwd))
	}
}

// stepConfigValues collects and persists the four config values. Each value
// answered is saved on its own: one left unanswered (deferred with "decide
// later", or given an answer setup does not write) stays unset and is
// reported as remaining, and never keeps an answered one out of the file
// (iss-2610170930394303). Every answered value goes into the one atomic write
// of .abcd/config.json. Returns nil when nothing may be saved (the config
// cannot be parsed, the settings change was declined, or the write failed).
func (a *applyCtx) stepConfigValues() *InstallConfig {
	hasConfigGap := a.has("config.visibility_missing") || a.has("config.docs_target_missing") ||
		a.has("config.oracle_backend_missing") || a.has("config.scan_deep_missing")

	// Load any already-valid persisted values. ok=false means config.json is
	// malformed JSON: collecting values and writing them back would rebuild the
	// file from scratch, DESTROYING whatever the user had. Refuse to touch a file
	// we cannot parse and report a partial install so the operator repairs it.
	ic, err := loadPersistedInstallConfig(a.cwd)
	if err != nil {
		a.refuseMalformedConfig(err)
		return nil
	}

	// An explicitly-passed value override forces its slot even when the persisted
	// value is already valid, overwriting it and echoing the change (iss-107). The
	// shared applyOverride path covers all four config slots, so a re-install with
	// an explicit flag is never silently dropped; a re-install with NO override
	// leaves an already-valid value untouched (a silent no-op).
	// Every effect this step sets ahead of its write — the echoed overrides, the
	// forced docs target, the retraction — stands only if the write lands. Each
	// return that saves nothing (a declined category, a failed write) takes them
	// back through this one rollback, so stepMarker
	// never retracts a block for a target change that was not saved and the
	// receipt never echoes one. Receipts earlier steps recorded are kept.
	mark := len(a.changes)
	landed := false
	defer func() {
		if !landed {
			a.rollbackForced(mark)
		}
	}()
	oldDocsTarget := ic.DocsTarget
	saved := *ic // the values on disk, before any override is applied
	a.visibilityWas = saved.Visibility
	visForced := a.applyOverride("visibility", visibilityChoices, &ic.Visibility)
	// The saved docs target is read against every value setup ever wrote; an
	// override may only name one it writes now.
	docsForced := a.applyOverride("docs_target", docsTargetWritable, &ic.DocsTarget)
	oracleForced := a.applyOverride("oracle_backend", oracleBackendChoices, &ic.OracleBackend)
	scanForced := a.applyScanDeepOverride(ic)
	forced := visForced || docsForced || oracleForced || scanForced
	a.visibilityForced = visForced  // stepVisibility must refresh .gitignore for a new visibility
	a.docsTargetForced = docsForced // stepMarker must re-plant markers for a new docs target
	if docsForced {
		// Narrowing the target set (e.g. both -> agents_md, or -> skip) leaves the
		// de-selected file's block orphaned; stepMarker retracts it so nothing is
		// left inconsistent.
		a.markerRetract = markerFilesDropped(oldDocsTarget, ic.DocsTarget)
	}

	if !hasConfigGap && !forced {
		landed = true
		return ic // all values already valid and no override forced a change
	}
	if !a.approved[ConfigChange] {
		// Category declined, or not approved: a required value is missing, or a
		// flag would change a saved one. A value flag is held to the settings
		// approval like any other settings change (iss-2610071538032843), so
		// nothing is saved, every value flag the person typed is dropped, and
		// each is named rather than left silent (iss-2610032027321900).
		for _, n := range declinedOverrideNotes(saved, a.overrides) {
			a.refuse(n)
		}
		return nil
	}

	// Collect the missing values. One left unanswered stays unset and the
	// rest are still asked and saved; re-detection reports it as remaining,
	// so the run is partial.
	got := collectMissingValues(a.cwd, ic, a.overrides, a.resolveValue)
	if got.retired != "" {
		// A retired answer is said, with the one explanation; a typo is never
		// persisted either way.
		a.refuse(got.retired)
	}
	for _, n := range got.refused {
		a.refuse(n)
	}
	if !got.answered && !forced {
		landed = true
		return ic // every missing value left unanswered: nothing to save
	}
	if got.docsChosen {
		// Choosing the target is the approval to plant into it. At the skip
		// default detection previews no marker gap, so the plugin-owned category
		// is never offered, and a first install that names a target would persist
		// it and plant nothing (iss-2609110944498549). The rollback above clears
		// this when the config write does not land.
		a.docsTargetForced = true
	}
	oracleRecorded := got.oracleRecorded

	// Persist into the config map (read-modify-write), under the file's lock and
	// only after every prompt above has been answered: the re-read is the one
	// the write is made from, so a key another abcd wrote since the first read
	// is kept (iss-127). If the file turned malformed since the first read,
	// refuse rather than clobber it. A value left unanswered is not written,
	// so the key stays as the file has it.
	err = withConfigLock(a.cwd, func() error {
		cfgMap, cfgErr := readConfig(a.cwd)
		if cfgErr != nil {
			return cfgErr
		}
		if cfgMap == nil {
			cfgMap = map[string]any{}
		}
		for _, v := range []struct{ section, key, value string }{
			{"repo", "visibility", ic.Visibility},
			{"docs", "target", ic.DocsTarget},
			{"oracle", "backend", ic.OracleBackend},
		} {
			if v.value != "" {
				setSub(cfgMap, v.section, v.key, v.value)
			}
		}
		if ic.ScanDeep != nil {
			setSub(cfgMap, "scan", "deep", *ic.ScanDeep)
		}
		return writeConfig(a.cwd, cfgMap)
	})
	if err != nil {
		// The write did not land: the deferred rollback keeps downstream steps
		// from reconciling .gitignore/markers against a value that was not saved.
		if errors.Is(err, fsutil.ErrLockContention) || errors.Is(err, fsutil.ErrLockPathUnsafe) {
			a.refuse("could not save the settings to .abcd/config.json: " + errText(err))
		}
		return nil
	}
	landed = true
	a.note(writeSettings, configPath(a.cwd))
	if oracleRecorded {
		a.inform(oracleBackendRecordedNote)
	}
	return ic
}

// collectedValues is what collecting the missing config values decided
// beside the values themselves.
type collectedValues struct {
	// answered: at least one missing value was answered with one setup
	// writes, so there is something to save.
	answered bool
	// docsChosen: this run chose the repository's first docs target.
	docsChosen bool
	// oracleRecorded: the one oracle backend with an adapter was recorded
	// without asking.
	oracleRecorded bool
	// retired is the explanation for a retired docs target given as the
	// answer, which is refused.
	retired string
	// refused is a note for each answer that names none of its question's
	// choices (iss-2610020700263496, iss-2610121224332411); an empty answer
	// is decide later and draws none, and a retired docs target has retired.
	refused []string
}

// collectMissingValues fills each config value ic lacks, in the order setup
// asks them, from resolve. An answer that is not a value setup writes
// (deciding later included) leaves that value unset and the values after it
// are still asked, so one deferred value never holds back an answered one
// (iss-2610170930394303); the deep-scan question, asked only of a private
// repository, is not asked while the visibility is unset. It is the one sequence
// the install's value step (stepConfigValues) and the walk before the
// install (WalkConfigValueQuestions) both follow, so the walk puts exactly
// the questions the install would.
func collectMissingValues(cwd string, ic *InstallConfig, overrides map[string]string, resolve func(key string, choices []string, def string) string) collectedValues {
	var c collectedValues
	if ic.Visibility == "" {
		if v := resolve("visibility", visibilityChoices, ""); inSet(v, visibilityChoices) {
			ic.Visibility = v
			c.answered = true
		} else if v != "" {
			c.refused = append(c.refused, refusedAnswerNote("visibility", visibilityChoices, v))
		}
	}
	if ic.DocsTarget == "" {
		v := resolve("docs_target", docsTargetWritable, docsTargetDefault)
		if inSet(v, docsTargetWritable) {
			ic.DocsTarget = v
			c.answered = true
			c.docsChosen = true
		} else if why, retired := RetiredDocsTarget(v); retired {
			c.retired = why
		} else if v != "" {
			c.refused = append(c.refused, refusedAnswerNote("docs_target", docsTargetWritable, v))
		}
	}
	if ic.OracleBackend == "" {
		var v string
		recorded := false
		if overrides["oracle_backend"] == "" && !oracleBackendAsked() {
			// One answer has an adapter, so there is nothing to ask: record it
			// and say so once the write lands (iss-2610031236155833).
			v, recorded = oracleBackendDefault, true
		} else {
			v = resolve("oracle_backend", oracleBackendChoices, oracleBackendDefault)
		}
		if inSet(v, oracleBackendChoices) {
			ic.OracleBackend = v
			c.answered = true
			c.oracleRecorded = recorded
		} else if v != "" {
			c.refused = append(c.refused, refusedAnswerNote("oracle_backend", oracleBackendChoices, v))
		}
	}
	if ic.Visibility == "private" && onPath(cwd, "trufflehog") && ic.ScanDeep == nil {
		// The prompter returns the typed line verbatim, so the answer is re-checked
		// against the choice set exactly as the three slots above are. Comparing it
		// to "true" instead would fold every other spelling into false: a person who
		// answered "yes" to deep secret scanning would get it switched OFF, silently
		// — an unparseable answer must never resolve to a WEAKER scan than the one
		// the operator asked for. An explicit "false" still disables it deliberately.
		ans := resolve("scan_deep", scanDeepChoices, scanDeepDefault)
		if inSet(ans, scanDeepChoices) { // never persist a typo
			v := ans == "true"
			ic.ScanDeep = &v
			c.answered = true
		} else if ans != "" { // "" is decide later, not a refused answer
			c.refused = append(c.refused, refusedAnswerNote("scan_deep", scanDeepChoices, ans))
		}
	}
	return c
}

// WalkConfigValueQuestions puts to answer, writing nothing, the config value
// questions an install at cwd with opts would ask, in the order it asks them
// and exactly as far as it would ask them: a value a flag in
// opts.ValueOverrides gives is not put, and an answer that is not a value
// setup writes (deciding later included) leaves that value unset and the
// walk goes on to the next, as the install's collection does. It is the part of setup's questions settled before
// the install's first write, so a front door that answers from a file checks
// the file against it before Install runs, and a value the file leaves
// unanswered refuses with the repository untouched (iss-2610040025088395).
// The questions whose asking the run itself decides (the status line's
// elements, the offers, the artefact kind) are not walked.
//
// Nothing is put when the install would ask no value question: cwd is not a
// repository, an early refusal ends the install, the adoption is declined, or
// the settings change (config-change) is not approved. approves answers the
// adoption ("adopt") where opts.Adopt is unset, and the approval
// ("approve.config-change") where neither opts.Yes nor
// opts.ApprovedCategories decides it. The error is Detect's.
func WalkConfigValueQuestions(cwd string, opts InstallOptions, approves func(id string) bool, answer func(key string, choices []string, def string) string) error {
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return err
	}
	det, err := Detect(abs)
	if err != nil {
		return err
	}
	// An --only-waiting run approves up front and puts only what waits, so
	// the walk puts only that too.
	opts, waiting, err := onlyWaitingRun(abs, det, opts)
	if err != nil {
		return err
	}
	if waiting != nil {
		walked := answer
		answer = func(key string, choices []string, def string) string {
			if !waiting.asks(key) {
				return ""
			}
			return walked(key, choices, def)
		}
	}
	// install's gates before its first question, in its order: each ends the
	// run before a value is asked.
	if !gitInstalled() || setupBasicsStop(det) != "" || abcdDirHazard(abs) != "" {
		return nil
	}
	if !opts.AllowStaleBinary && staleBinaryRefusal(currentVintage(), abs) != "" {
		return nil
	}
	if retiredDocsTargetRefusal(abs, opts.ValueOverrides) != "" {
		return nil
	}
	if det.FolderKind == UnmanagedRepo {
		if opts.Adopt != nil && !*opts.Adopt || opts.Adopt == nil && !approves("adopt") {
			return nil
		}
	}
	ic, err := loadPersistedInstallConfig(abs)
	if err != nil {
		return nil // a config that cannot be parsed is refused, never asked into
	}
	// stepConfigValues' own conditions: a value is missing, or a flag changes a
	// value already saved (which can make the deep-scan question askable
	// without a gap), and in either case the settings change is approved.
	present := gapIDSet(det.Gaps)
	hasConfigGap := present["config.visibility_missing"] || present["config.docs_target_missing"] ||
		present["config.oracle_backend_missing"] || present["config.scan_deep_missing"]
	if !hasConfigGap && !overridesWouldChange(abs, opts.ValueOverrides) {
		return nil
	}
	switch {
	case opts.ApprovedCategories != nil:
		if !opts.ApprovedCategories[ConfigChange] {
			return nil
		}
	case opts.Yes:
	default:
		if !approves(approvePrefix + string(ConfigChange)) {
			return nil
		}
	}
	// A flag overrides a value already saved, as applyOverride does.
	for _, s := range []struct {
		key     string
		choices []string
		dst     *string
	}{{"visibility", visibilityChoices, &ic.Visibility}, {"docs_target", docsTargetWritable, &ic.DocsTarget}, {"oracle_backend", oracleBackendChoices, &ic.OracleBackend}} {
		if v := opts.ValueOverrides[s.key]; *s.dst != "" && inSet(v, s.choices) {
			*s.dst = v
		}
	}
	collectMissingValues(abs, ic, opts.ValueOverrides, func(key string, choices []string, def string) string {
		if v := opts.ValueOverrides[key]; v != "" {
			return v
		}
		return answer(key, choices, def)
	})
	return nil
}

// valueFlags maps each config value an override can set to the install flag
// that carries it and the setting it is saved as, in the order the flags are
// named.
var valueFlags = []struct{ key, flag, field string }{
	{"visibility", "--visibility", "repo.visibility"},
	{"docs_target", "--docs-target", "docs.target"},
	{"oracle_backend", "--oracle-backend", "oracle.backend"},
	{"scan_deep", "--scan-deep", "scan.deep"},
}

// declinedOverrideNotes renders one note per explicit value flag a declined
// settings change dropped: a flag whose value differs from the one saved. A
// flag that already matched the saved value changed nothing, so it is not
// named (iss-2610032027321900).
func declinedOverrideNotes(saved InstallConfig, overrides map[string]string) []string {
	current := map[string]string{
		"visibility":     saved.Visibility,
		"docs_target":    saved.DocsTarget,
		"oracle_backend": saved.OracleBackend,
	}
	if saved.ScanDeep != nil {
		current["scan_deep"] = fmt.Sprint(*saved.ScanDeep)
	}
	var notes []string
	for _, f := range valueFlags {
		v := overrides[f.key]
		if v == "" || v == current[f.key] {
			continue
		}
		notes = append(notes, f.flag+" "+v+" was not applied: the settings change (config-change) was declined, "+
			"so the setting was not saved; run abcd ahoy install again with the flag and answer y to the config-change question.")
	}
	return notes
}

// rollbackForced discards the effects of a forced override whose config write did
// not land, so the echoed change and the downstream reconciliation steps never
// claim a change that was not persisted. It truncates the change list to mark,
// its length when stepConfigValues began, so a receipt an earlier step recorded
// (a dependency installed in this run) is kept (iss-2610031915495759).
func (a *applyCtx) rollbackForced(mark int) {
	a.changes = a.changes[:mark]
	a.visibilityForced = false
	a.docsTargetForced = false
	a.markerRetract = nil
}

// resolveValue picks a config value: an override wins, else the prompter.
func (a *applyCtx) resolveValue(key string, choices []string, def string) string {
	if a.overrides != nil {
		if v, ok := a.overrides[key]; ok && v != "" {
			return v
		}
	}
	return a.prompter.Prompt(key, choices, def)
}

// loadPersistedInstallConfig returns the already-valid persisted config values.
// A missing or invalid slot is left zero; a malformed config.json yields the
// parse error so callers refuse to touch a file they cannot parse.
//
// The error is RETURNED, not swallowed into a bool: the refusal note quotes it,
// and a caller that had to re-open the file to recover it would be reading a
// file that may have changed underneath — a second read that happens to succeed
// renders the note as "it could not be parsed ()", naming no cause at all.
func loadPersistedInstallConfig(cwd string) (*InstallConfig, error) {
	cfgMap, err := readConfig(cwd)
	if err != nil {
		return nil, err
	}
	ic := &InstallConfig{}
	if v, ok := stringVal(subMap(cfgMap, "repo"), "visibility"); ok && inSet(v, visibilityChoices) {
		ic.Visibility = v
	}
	if v, ok := stringVal(subMap(cfgMap, "docs"), "target"); ok && inSet(v, docsTargetChoices) {
		ic.DocsTarget = v
	}
	if v, ok := stringVal(subMap(cfgMap, "oracle"), "backend"); ok && inSet(v, oracleBackendChoices) {
		ic.OracleBackend = v
	}
	if v, ok := boolVal(subMap(cfgMap, "scan"), "deep"); ok {
		vv := v
		ic.ScanDeep = &vv
	}
	return ic, nil
}

// applyOverride force-sets *dst to an explicit, valid override for key when it
// differs from the current value, echoing the change and reporting whether it
// changed the slot. An empty slot is left for the collect-missing path (no
// overwrite, no echo); a missing/invalid override, or one already equal to the
// current value, is a no-op — so a plain re-install never clobbers (iss-107).
func (a *applyCtx) applyOverride(key string, choices []string, dst *string) bool {
	if *dst == "" {
		return false
	}
	v, ok := a.overrides[key]
	if !ok || v == "" || !inSet(v, choices) || *dst == v {
		return false
	}
	a.echoChange(key, *dst, v)
	*dst = v
	return true
}

// applyScanDeepOverride is applyOverride for the boolean scan.deep slot. It only
// forces an already-set value; an unset slot is left for the conditional
// collect-missing path.
func (a *applyCtx) applyScanDeepOverride(ic *InstallConfig) bool {
	if ic.ScanDeep == nil {
		return false
	}
	v, ok := a.overrides["scan_deep"]
	if !ok || !inSet(v, scanDeepChoices) {
		return false
	}
	want := v == "true"
	if *ic.ScanDeep == want {
		return false
	}
	from := "false"
	if *ic.ScanDeep {
		from = "true"
	}
	a.echoChange("scan_deep", from, v)
	ic.ScanDeep = &want
	return true
}

// echoChange records a human-readable "key: from -> to" line so an explicit
// override that overwrites an already-valid value is surfaced, not silent.
func (a *applyCtx) echoChange(key, from, to string) {
	a.changes = append(a.changes, fmt.Sprintf("%s: %s -> %s", key, from, to))
}

// overridesWouldChange reports whether any explicit value override differs from
// the currently-persisted config — the signal that an otherwise up-to-date repo
// still has work to do, so Install must not short-circuit as already_up_to_date
// (iss-107). A malformed config is treated as "no change": stepConfigValues
// refuses to touch it.
func overridesWouldChange(cwd string, overrides map[string]string) bool {
	return len(overrideChanges(cwd, overrides)) > 0
}

// overrideChanges is one line per saved setting a value flag would change,
// naming the setting, its saved value, the flag's value and the flag, in the
// order the settings are asked; none when no flag changes a saved setting.
// The settings approval lists them, so a person approving a flag's change
// reads what it changes (iss-2610071528375981).
func overrideChanges(cwd string, overrides map[string]string) []string {
	if len(overrides) == 0 {
		return nil
	}
	ic, err := loadPersistedInstallConfig(cwd)
	if err != nil {
		return nil
	}
	var out []string
	change := func(setting, flag, cur, v string) {
		out = append(out, setting+" changes from "+cur+" to "+v+", as "+flag+" asks")
	}
	differs := func(key, setting, flag string, choices []string, cur string) {
		v, ok := overrides[key]
		if ok && v != "" && cur != "" && inSet(v, choices) && cur != v {
			change(setting, flag, cur, v)
		}
	}
	differs("visibility", "repo.visibility", "--visibility", visibilityChoices, ic.Visibility)
	differs("docs_target", "docs.target", "--docs-target", docsTargetWritable, ic.DocsTarget)
	differs("oracle_backend", "oracle.backend", "--oracle-backend", oracleBackendChoices, ic.OracleBackend)
	if v, ok := overrides["scan_deep"]; ok && inSet(v, scanDeepChoices) && ic.ScanDeep != nil {
		if *ic.ScanDeep != (v == "true") {
			change("scan.deep", "--scan-deep", fmt.Sprint(*ic.ScanDeep), v)
		}
	}
	return out
}

// stepVisibility rewrites the .gitignore block for the chosen visibility. It
// also runs when an explicit --visibility override forced a new value on an
// otherwise up-to-date repo (iss-107), so the .gitignore never drifts from the
// freshly-set visibility, and on a yes to replacing the /.abcd/ line
// (ignore_line.go). A rewrite that leaves git ignoring less says which files.
func (a *applyCtx) stepVisibility(cfg *InstallConfig) {
	if cfg == nil || cfg.Visibility == "" {
		return
	}
	yes := a.askIgnoreLine(cfg.Visibility)
	if yes == nil && !a.approved[ConfigChange] && !a.visibilityForced {
		return
	}
	// Read before the write: what git ignores now is what the report compares.
	held := planIgnoreBlock(a.cwd, cfg.Visibility, a.visibilityWas).held
	hidden, known := ignoredBelow(a.cwd, held)
	done, err := writeVisibilityBlock(a.cwd, cfg.Visibility, a.visibilityWas, yes)
	if err != nil {
		// Said, not dropped (iss-2609260057127611): without the block git is not
		// told which abcd files stay on this machine.
		a.refuse("could not write abcd's block into .gitignore: " + errText(err) + "; git is not told which abcd files stay on this machine")
		if yes != nil {
			a.needYou("Run abcd ahoy install again, once .gitignore can be written, and answer the question about the /.abcd/ line",
				"you said yes, and .gitignore could not be written: "+causeInWords(err)+".")
		}
		return
	}
	if done.changed {
		a.needYou("Run abcd ahoy install again and answer the question about the /.abcd/ line",
			"you said yes, but abcd's block in .gitignore changed while the question was open, so nothing was taken out of it.")
	}
	if len(done.lacks) > 0 {
		lacks := planJoin(safeNames(done.lacks, 0))
		a.needYou("Answer the question about the /.abcd/ line at a terminal, or add "+lacks+" to .gitignore yourself",
			"setup did not add "+lacks+" to abcd's block in .gitignore: git would then ignore a file here that it does not ignore now, or setup could not tell.")
	}
	path := filepath.Join(a.cwd, ".gitignore")
	switch {
	case !done.wrote:
	case done.waits:
		a.note(writeGitignore, path)
	default:
		if opened := ignoresNoMore(a.cwd, held, hidden, known); opened != "" {
			a.note(writeGitignoreOpened, path)
			a.changes = append(a.changes, opened)
		} else {
			a.note(writeGitignore, path)
		}
		if taken := reInclusionsGone(a.cwd, held); taken != "" {
			a.changes = append(a.changes, taken)
		}
	}
	// A narrowed public fence is said out loud (iss-255): the reader learns what
	// it leaves published from the receipt rather than from a later surprise in
	// git status. Reached only when the write succeeded — a refused .gitignore
	// holds no fence, and the note must not assert one.
	plan := planIgnoreBlock(a.cwd, cfg.Visibility, a.visibilityWas)
	if !plan.narrowsPublic(cfg.Visibility) {
		return
	}
	_, _, outside := readIgnoreFile(a.cwd)
	switch {
	case plan.records:
		a.refuse("visibility is public, but .abcd/ holds tracked files — an ignore rule cannot untrack committed records, so the .abcd/ fence covers only the local tier (.abcd/.work.local/; the memory/ snapshot fence is kept) and the committed record tiers remain published")
	case !covers(ignorePatterns(outside), "/.abcd/"):
		a.refuse("visibility is public, and abcd's block in .gitignore has no line /.abcd/: it does not keep new records below .abcd/ out; to have that line back, first add the line /.abcd/ to that block, then delete each line .abcd/.work.local/ from that block and from above it, and run abcd ahoy install again")
	}
}

// stepHistory bootstraps ~/.abcd.noindex/history/ (the registry: index.json and the
// per-repo meta.json), opens this repo's transcript store, and
// registers/refreshes the repo entry.
//
// The transcript corpus itself is NOT ahoy's to lay out: it lives at
// ~/.abcd.noindex/transcripts/<root-sha>/records/ (or, opted in, inside the repo) and is
// created by internal/core/history, which is also the only package that may
// judge that path. Install still opens it, so a freshly installed machine has
// the store on disk and the receipt names it — but capture no longer depends on
// install having run (iss-95).
func (a *applyCtx) stepHistory() {
	if !a.approved[UserState] && !a.approved[SafeAutocreate] {
		return
	}
	// Like every install write, a store it could not create is a note naming
	// the store and the reason, never a silent omission.
	root, err := historyRoot()
	if err != nil {
		// A symlinked ~/.abcd.noindex (or ~/.abcd.noindex/history) is refused like every other
		// file abcd keeps there: the registry would land wherever the link
		// points. The error is the whole sentence, the link and the remedy
		// included (iss-2609281129171021).
		if errors.Is(err, fsutil.ErrHomeScopeSymlinked) {
			a.refuse("skipped this machine's history registration, so nothing was written: " + err.Error())
			return
		}
		a.refuse("could not set up this machine's session store: " + errText(err))
		return
	}
	if wrote, err := bootstrapHistory(); err != nil {
		a.refuse("could not set up this machine's session store (" + displayPath(root) + "): " + errText(err))
	} else if wrote {
		a.note(writeSessionStore, filepath.Join(root, "index.json"))
	}
	sha := a.det.RepoIdentity.RootSHA
	if rerr := a.det.RepoIdentity.RootErr(); rerr != nil {
		// git did not answer for the root commit: the repository is not
		// registered or given a store this run, and says so, rather than
		// being passed over as one with no commits (iss-2610051434156079).
		a.refuse("could not register this repository on this machine: git gave no root commit for it (" +
			rootCommitCause(rerr) + "); run `abcd ahoy install` again")
		return
	}
	if sha == "" {
		return
	}
	repoDir := filepath.Join(root, sha)
	store, storeErr := history.Resolve(a.cwd, sha)
	switch {
	case storeErr != nil && a.approved[SafeAutocreate]:
		a.refuse("could not set up this machine's session store for this repository: " + errText(storeErr))
	case storeErr == nil && a.approved[SafeAutocreate]:
		a.note(writeSessionStore, store.Records)
	}
	metaPath := filepath.Join(repoDir, "meta.json")
	if a.approved[UserState] && !fileExists(metaPath) {
		corpus := ""
		if storeErr == nil {
			corpus = fsutil.RedactHome(store.Records)
		}
		meta := map[string]any{
			"root_commit": sha,
			"name":        a.det.RepoIdentity.Name,
			"github":      a.det.RepoIdentity.Github,
			"corpus":      map[string]any{"transcripts": corpus},
		}
		if err := writeJSON(metaPath, meta); err != nil {
			a.refuse("could not register this repository on this machine (" + displayPath(metaPath) + "): " + errText(err))
		} else {
			a.note(writeSessionStore, metaPath)
		}
	}
	if a.approved[UserState] {
		// The legacy heal (GHSA-qc3w-8pv5-crc3): a credential that entered the
		// store before scrubRemoteUserinfo existed is at rest in it, and the write
		// above is guarded on the file's ABSENCE, so it never revisits one. The
		// index needs no equivalent line — loadHistoryIndex scrubs every entry as
		// it reads, so registerRepo's rewrite below writes the whole file back
		// clean, including entries this repo has nothing to do with.
		if scrubMetaCredential(metaPath) {
			a.note(writeSessionStore, metaPath)
			a.changes = append(a.changes,
				"history meta.json: dropped a credential from the recorded remote URL — revoke the token, it has been on disk")
		}
		a.registerRepo(sha)
	}
}

// registerRepo registers or refreshes this repo's entry in index.json by its
// immutable root_commit. Re-founding lineage is only set on explicit confirm.
//
// The load-modify-write runs UNDER withHistoryLock with a re-load inside the lock
// (iss-101), so two concurrent installs cannot drop a registration by racing
// last-rename-wins. The re-founding confirmation, which can block on user input,
// is asked BEFORE the lock is acquired — the lock is never held across a prompt.
// The state that prompt validated (the candidate lineage exists and is still
// linkable) is RE-CHECKED against the re-loaded index inside the lock: if a
// concurrent install changed it, the lineage link the user approved against stale
// state is refused rather than silently applied.
func (a *applyCtx) registerRepo(sha string) {
	idx, err := loadHistoryIndex()
	if err != nil {
		// An index that exists but cannot be read (unreadable, oversize or
		// malformed) skips the registration; like stepHistory's store failures,
		// that is a note naming the index and the reason (iss-2609262032177818).
		// An absent index is bootstrapHistory's to report, above.
		where := "index.json"
		if root, rerr := historyRoot(); rerr == nil {
			where = displayPath(filepath.Join(root, "index.json"))
		}
		a.refuse("could not register this repository on this machine: the session store's index (" + where + ") could not be read: " + errText(err))
		return
	}
	if idx == nil {
		return
	}
	id := a.det.RepoIdentity

	// Decide, OUTSIDE the lock, whether a re-founding prompt is needed. A prompt is
	// only relevant for a not-yet-registered sha with a lineage candidate; the
	// refresh path (sha already present) involves no prompt.
	linkLineage := false
	var candSHA string
	if indexEntry(idx, sha) == nil {
		if cand := findRefoundingCandidate(idx, id); cand != nil {
			candSHA = cand.RootCommit
			linkLineage = a.prompter.Confirm("Re-founded from " + shortSHA(candSHA) + "? Link lineage?")
		}
	}

	wrote := false
	lineageConflict := false
	lockErr := withHistoryLock(func(dir *os.Root) error {
		// Re-load inside the lock: the pre-lock read may be stale after a concurrent
		// install's write, and the mutation must build on the current index. The
		// load and the write go through dir, the directory whose lock is held.
		locked, lerr := loadHistoryIndexIn(dir)
		if lerr != nil || locked == nil {
			return lerr
		}
		if e := indexEntry(locked, sha); e != nil {
			e.Name, e.Github, e.Path = id.Name, id.Github, a.cwd // refresh mutable labels
			if e.Status == "" {
				e.Status = "active"
			}
			// A concurrent install of the same NEW repo may have registered this sha
			// first, landing THIS session — which asked the re-founding question and
			// got a yes — on the refresh branch with a human-approved lineage link
			// still pending. Apply it here too, or the register-race loser silently
			// drops it (iss-128). Re-check the candidate under the lock exactly as the
			// new-entry branch does, and never overwrite a link the winner recorded.
			if linkLineage && e.Supersedes == "" {
				cand := indexEntry(locked, candSHA)
				if cand == nil || cand.SupersededBy != "" {
					linkLineage = false
					lineageConflict = true
				} else {
					e.Supersedes = candSHA
					cand.SupersededBy = sha
					cand.Status = "superseded"
				}
			}
			if werr := writeHistoryIndexIn(dir, locked); werr != nil {
				return werr
			}
			wrote = true
			return nil
		}
		newEntry := historyRepo{RootCommit: sha, Name: id.Name, Github: id.Github, Path: a.cwd, Status: "active"}
		if linkLineage {
			// Re-check the answer-relevant state under the lock: the candidate we
			// prompted about must still exist by its root_commit and still be
			// linkable (not already superseded by a concurrent install). A changed
			// state is a conflict — skip the lineage link rather than write one the
			// user approved against a now-stale index.
			cand := indexEntry(locked, candSHA)
			if cand == nil || cand.SupersededBy != "" {
				linkLineage = false
				lineageConflict = true
			} else {
				newEntry.Supersedes = candSHA
				cand.SupersededBy = sha
				cand.Status = "superseded"
			}
		}
		locked.Repos = append(locked.Repos, newEntry)
		if werr := writeHistoryIndexIn(dir, locked); werr != nil {
			return werr
		}
		wrote = true
		return nil
	})
	if lockErr != nil {
		// A history-lock failure (a contention timeout, or an unreadable lock path)
		// skipped registration entirely. Surface it as a change-note rather than
		// discarding the signal — a silently unregistered repo leaves no marker to
		// find it by (iss-128). The lock error names the store's absolute path
		// under the home directory, so the note renders through receiptPath.
		a.changes = append(a.changes,
			receiptPath(a.cwd, "history registration for "+shortSHA(sha)+" skipped ("+lockErr.Error()+")"))
		return
	}
	if lineageConflict {
		// Surface the refused link rather than silently proceed: the re-founding
		// candidate the user confirmed changed under the lock, so the repo is
		// registered without the lineage link they approved against stale state.
		a.changes = append(a.changes,
			"history lineage: link to "+shortSHA(candSHA)+" skipped (candidate changed under concurrent install)")
	}
	if wrote {
		if root, e2 := historyRoot(); e2 == nil {
			a.note(writeSessionStore, filepath.Join(root, "index.json"))
		}
	}
}

// stepMarker plants/refreshes the block in the docs.target files.
func (a *applyCtx) stepMarker(cfg *InstallConfig) {
	// Also runs when an explicit --docs-target override forced a new value on an
	// otherwise up-to-date repo (iss-107), so the marker block lands in the newly
	// chosen target file.
	if !a.approved[PluginOwned] && !a.docsTargetForced {
		return
	}
	target := docsTargetDefault
	if cfg != nil && cfg.DocsTarget != "" {
		target = cfg.DocsTarget
	} else {
		// fall back to persisted config — and when that cannot be read, plant
		// nothing: the default would write a block into BOTH files against a
		// docs.target the user chose but this run cannot see.
		cm, err := readConfig(a.cwd)
		if err != nil {
			a.refuseMalformedConfig(err)
			return
		}
		if v, ok := stringVal(subMap(cm, "docs"), "target"); ok {
			target = v
		}
	}
	// Only a target setup writes plants a block; a retired one was refused
	// before the first write, and is never planted into here either.
	for _, name := range writableMarkerTargets(target) {
		path := filepath.Join(a.cwd, name)
		wrote, err := installMarkerFile(path)
		if err != nil {
			a.refuse("could not write abcd's block into " + name + ": " + errText(err) + "; the file is left as it was")
			continue
		}
		if wrote {
			a.note(writeConventionsBlock, path)
		}
	}
	// Retract the block from files a narrowed docs-target override de-selected,
	// so a target change (e.g. both -> agents_md, or -> skip) leaves no orphan.
	for _, name := range a.markerRetract {
		path := filepath.Join(a.cwd, name)
		wrote, err := removeMarkerFile(path)
		if err != nil {
			a.refuse("could not remove abcd's block from " + name + ", which you no longer chose: " + errText(err) + "; the file is left as it was")
			continue
		}
		if wrote {
			a.note(writeConventionsBlockRemoved, path)
		}
	}
}

// markerFilesDropped returns the marker files targeted by from but no longer by
// to — the blocks a docs-target narrowing orphans.
func markerFilesDropped(from, to string) []string {
	keep := map[string]bool{}
	for _, n := range markerTargets(to) {
		keep[n] = true
	}
	var dropped []string
	for _, n := range markerTargets(from) {
		if !keep[n] {
			dropped = append(dropped, n)
		}
	}
	return dropped
}

// stepSymlink installs the PATH entry: an abcd-owned regular-file copy of the
// verified cache artefact (default, spc-35), or the track-latest dev shim under
// --dev. With no verified artefact to copy it writes nothing and names the
// command to run first (iss-2609100506263330). It runs
// on a fresh install (the symlink.missing / symlink.dangling gaps), to heal a
// legacy symlink into the plugin root (symlink.legacy — that link dies at the
// next plugin update), or when a mode switch was forced on an already-present
// owned entry (apply-as-update, iss-107). It refuses to clobber a foreign
// binary.
func (a *applyCtx) stepSymlink() {
	if a.binTarget == "" {
		return
	}
	gapDriven := entryGapDriven(a.approved, a.has)
	if a.det.pluginRoot == "" || (!gapDriven && !a.modeForced) {
		// Nothing is written, but an owned copy is still the entry this run
		// reports as abcd's, so it is verified first, read-only
		// (iss-2610120955431790).
		if !a.devMode && !a.downloaded {
			a.adoptOwnedCopy(a.binTarget)
		}
		return
	}
	target := a.binTarget
	a.placeEntry(target)
	if gapDriven {
		a.clearStrandedEntries(target)
	}
}

// entryGapDriven reports whether the settings approval drives a write of the
// PATH entry: there is one to write, repair or replace.
func entryGapDriven(approved map[GapCategory]bool, has func(string) bool) bool {
	return approved[ConfigChange] &&
		(has("symlink.missing") || has("symlink.dangling") || has("symlink.legacy") || has("symlink.superseded"))
}

// placeEntry writes, repairs or adopts the PATH entry at target — the one entry
// the run acts on — or refuses, loudly, when target is not abcd's to write.
func (a *applyCtx) placeEntry(target string) {
	// A dangling entry at the target is cleared first: it resolves to nothing,
	// so removing it destroys nothing, and the entry this run writes takes its
	// place.
	a.clearDanglingEntry(target)
	kind := classifyBinTarget(target, a.det.pluginRoot)
	if kind == binTargetForeign {
		// Never clobber something we do not own — and never in silence. The
		// symlink.foreign gap is advisory, so it is filtered out of Remaining, and
		// with no note the run reports nothing written and no reason why; under an
		// explicit --bin-dir the detection gap does not even describe this location.
		a.refuse("refused to write the PATH entry " + displayPath(target) +
			// dangling is carried, not defaulted: clearDanglingEntry leaves a
			// dangling link in place when this run has nothing to put there,
			// and that is the one way a dangling entry still reaches this
			// refusal — describing it as an ordinary foreign link would name the
			// wrong repair.
			": it is occupied by " + describeEntry(pathEntry{path: target, kind: kind, dangling: linkIsDangling(target)}) +
			". abcd never clobbers a binary it does not own — remove it, or choose another directory with `--bin-dir`.")
		return
	}
	if a.devMode {
		a.installDevShim(target, kind)
		return
	}
	a.installOwnedEntry(target, kind)
}

// clearStrandedEntries removes every abcd-owned PATH entry OTHER than target
// whose own target has gone (iss-2609280932480608). It is iss-2609100506256636's
// rule — danglingness, not provenance, is what makes a link safe to clear —
// applied past the one entry the run acts on: install adopts or writes target,
// and an owned dangling link elsewhere on PATH (typically one a plugin update
// stranded ahead of the one-liner's copy) would otherwise raise
// symlink.dangling on every run, which no run could close.
//
// It acts only once target is a working entry of abcd's own. A link that
// resolves to nothing runs nothing — the shell skips it — so removing it takes
// nothing away; but on a run that left nothing working at target, the dangling
// entry stays as it is and the refusal already given names what to run first,
// the same stance clearDanglingEntry takes at the target itself. Unowned
// dangling links are never touched here: that claim needs the record, or the
// sibling rule, that makes the entry abcd's.
func (a *applyCtx) clearStrandedEntries(target string) {
	if !entryAnswers(target, a.det.pluginRoot) {
		return
	}
	for _, path := range strandedEntries(target, a.det.pluginRoot) {
		// Re-read right before the removal: only a symlink that still
		// resolves to nothing is removed.
		if fi, err := os.Lstat(path); err != nil || fi.Mode()&os.ModeSymlink == 0 || !linkIsDangling(path) {
			continue
		}
		if err := os.Remove(path); err != nil {
			a.refuse("could not remove abcd's own dangling PATH entry " + displayPath(path) + ": " + errText(err))
			continue
		}
		removePathEntryFor(path)
		a.note(writeEntryRemoved, path)
		a.inform("removed abcd's own PATH entry " + displayPath(path) + ": it pointed at a binary that is gone, so it ran nothing, and " +
			displayPath(target) + " is abcd's working entry.")
	}
}

// strandedEntries is every abcd-owned PATH entry other than target whose own
// target has gone: what clearStrandedEntries removes once target answers.
func strandedEntries(target, pluginRoot string) []string {
	var out []string
	for _, e := range scanPathEntries(pluginRoot) {
		if e.owned() && e.dangling && !sameEntry(e.path, target) {
			out = append(out, e.path)
		}
	}
	return out
}

// entryAnswers reports whether target is a working entry of abcd's own: one
// the ownership predicate claims and whose target resolves.
func entryAnswers(target, pluginRoot string) bool {
	switch classifyBinTarget(target, pluginRoot) {
	case binTargetOwnedSymlink, binTargetDevShim, binTargetOwnedCopy:
		return !linkIsDangling(target)
	}
	return false
}

// installOwnedEntry writes the default PATH entry. With a verified cache
// artefact available it installs the abcd-owned regular-file COPY (spc-35):
// the artefact is read once, hashed, checked against the cache meta's recorded
// binary_sha256 — every promotion out of the cache re-verifies, and a mismatch
// refuses loudly and installs nothing — and the very bytes that were verified
// are written 0755 with the provenance recorded in the data dir's path-entry.
// A legacy owned symlink or a dev shim at the target is replaced (the heal); an
// owned copy already matching is left alone once its provenance verifies, and so is an owned copy whose
// build provenance verifies when there is no usable cache to refresh it from
// (adoptOwnedCopy). Otherwise, without a usable
// cache it writes nothing and refuses, naming the command that provides a verified copy
// (coldCacheRefusal): the only other entry there is to write is a symlink into
// the plugin root, which the next plugin update strands
// (iss-2609100506263330). The cache is reached through the
// hook's CLAUDE_PLUGIN_DATA or, from the terminal the bootstrap's notice sends
// the reader to, through the plugin root's .data-dir stamp
// (iss-2609012111168716). Both are ROUTES, not trust: the cache is promoted
// only when ~/.abcd.noindex/cache-attestation — written by the bootstrap after it
// authenticated the cache against the published release manifest — names that
// directory and the hash its record carries (cacheBindingProblem,
// GHSA-4q78-ccfv-f374); the re-verification below is then the same either way.
func (a *applyCtx) installOwnedEntry(target string, kind binTargetKind) {
	look := pluginDataDir(a.det.pluginRoot)
	// The three verdicts are taken ONCE, in order, and the promotion below acts
	// on these locals alone: nothing under the data dir is consulted again
	// after the binding is checked, except the artefact bytes themselves,
	// which are hashed against the attested value. Re-reading the co-located
	// record after the binding is the window the first cut left open.
	var (
		hazard  = dataDirHazard(look.dir, a.cwd)
		present = hazard == "" && cachePresent(look.dir, a.cwd)
		att     cacheAttestation
		unbound string
	)
	if reason := hazard; reason != "" {
		// Said before the degradation below, so the operator learns both that
		// the cache was not used and why this one could never have been the
		// harness's directory. The story names which source proposed it — the
		// environment or the plugin root's stamp — because the refusal is the
		// same either way but the thing to repair is not.
		a.refuse("ignored the plugin data directory (" + look.story + "): " + reason +
			". The harness's persistent data directory never has that shape, so nothing in it was trusted as a verified release artefact.")
	} else if present {
		if att, unbound = cacheBindingProblem(look.dir); unbound != "" {
			// A cache is there, and it is exactly what an attacker who chose the
			// directory would plant: an artefact and a record that agree with
			// each other. The attestation is what the environment cannot write,
			// so its absence or disagreement is the refusal, said in full.
			// The remedy has to match the refusal. "Re-run the hooks" is right
			// for a record that is missing or stale, and useless when the
			// refusal is the HOME the record would live in — the hooks decline
			// to write it into that home for the same reason, so the reader
			// would be sent round a loop that cannot close.
			remedy := "Start a session with network access so the hooks re-authenticate the cache and attest it, then re-run `abcd ahoy install`."
			switch _, herr := homeScopeErr(); {
			case errors.Is(herr, fsutil.ErrHomeScopeSymlinked):
				remedy = "Replace the symlinked " + abcdhome.Display() + " with a real directory first: the hooks decline to write the attestation through the link for the same reason, so no session will produce it until then."
			case herr != nil:
				remedy = "Re-run from a session whose HOME names your own home directory: the hooks refuse to write the attestation into this one for the same reason, so no further session will produce it."
			}
			a.refuse("ignored the cache in the plugin data directory (" + look.story + "): " + unbound +
				". A cache is promoted to the PATH copy only when the attestation the hooks write after authenticating it against the published release manifest names that directory and that hash, so nothing in it was trusted as a verified release artefact. " + remedy)
		}
	}
	if !present || unbound != "" {
		if kind == binTargetOwnedCopy {
			// The copy is already in place — the one the install one-liner
			// writes is exactly this shape — and a cold cache has nothing to
			// refresh it from, so it is adopted as it stands once it passes
			// the check a promotion passes (adoptOwnedCopy). Answering with
			// the remedy below would send the operator who has just run it
			// round a loop it cannot close.
			a.adoptOwnedCopy(target)
			return
		}
		// No verified artefact, so no entry is written (iss-2609100506263330).
		// A symlink into the plugin root is the only other thing there is to
		// write, and it is known to dangle at the next plugin update — a
		// warned-about install that breaks later is harder to diagnose than a
		// refusal now. Fetching the artefact here is not this verb's to do: its
		// documented meaning is local configuration, and the network answers
		// only a verb whose meaning is the fetch (adr-38). So the refusal names
		// the command that is: the install one-liner.
		why := look.explainMissingCache()
		if unbound != "" {
			why = look.story + ", whose cache no attestation binds (above)"
		}
		a.refuse(coldCacheRefusal(target, kind, a.det.pluginRoot, why))
		return
	}
	dataDir := look.dir
	if afterCacheBound != nil {
		afterCacheBound(dataDir)
	}
	artefact := cacheAssetPath(dataDir)
	// The ATTESTED hash, never the record beside the artefact: that record was
	// compared to the attestation above and has no say after it.
	want := att.sha
	data, err := fsutil.ReadGuarded(artefact, maxBinaryArtefactBytes)
	if err != nil {
		a.refuse("could not read the cached release artefact " + displayPath(artefact) + ": " + errText(err))
		return
	}
	// Hash the bytes just read, not the file again: what is verified is exactly
	// what gets written, with no swap window between the two.
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != want {
		a.refuse("refused to install the PATH entry: the cached artefact " + displayPath(artefact) +
			" does not match its recorded SHA-256 checksum, so it may be tampered with or corrupted and nothing was installed. Remove that file and start a session with network access to fetch a fresh verified copy.")
		return
	}
	// An entry already holding these bytes is not written again, but it is
	// checked like any other: the bootstrap refreshes the PATH copy from the
	// cache on the same-page checksum alone where gh cannot verify, so equal
	// bytes are no proof that a provenance check ever passed.
	cur, _ := fileSHA256Hex(target)
	equal := kind == binTargetOwnedCopy && cur == want
	// The attested hash came from checksums.txt on the same release page as
	// the binary, so it proves the cache arrived intact, not who built it:
	// whoever can change that page can change both (iss-2610120617515834).
	// The build provenance release.yml signed is what a page edit cannot
	// forge, so the bytes about to be written are checked against it, through
	// the same in-process check abcd update runs, before anything at target
	// is touched. Any failure refuses; there is no unverified promotion. The
	// check is bound to the release the attestation names: release.yml signs
	// every release's build, so only the provenance naming the commit that
	// tag resolves to shows these are that release's bytes, not an older
	// release's genuine build re-uploaded under a newer tag. An attestation
	// naming no release hands the check no tag, and the check refuses it.
	if perr := a.verifyProvenance(att.releaseTag, sum[:]); perr != nil {
		if equal {
			a.unverifiedCheck = ghAttestationVerifyCommand(target, att.releaseTag)
			a.refuse(unverifiedCopyNote(target, perr, a.unverifiedCheck))
			return
		}
		a.refuse("refused to install the PATH entry: the cached artefact " + displayPath(artefact) +
			" matches the checksum the plugin bootstrap verified, but its build provenance could not be verified, so nothing was installed: " +
			errText(perr) + ". That checksum came from the same release page as the binary, so only the provenance the release workflow signed shows who built it. " +
			"Retry once GitHub's attestations API and the Sigstore TUF repository are reachable, or check the release by hand with `" +
			ghAttestationVerifyCommand(cacheAssetName(), att.releaseTag) + "` after downloading it. " + coldCacheRemedy)
		return
	}
	// The bytes must also claim the release the attestation names.
	if cerr := checkReleaseClaim(data, att.releaseTag); cerr != nil {
		a.refuse("refused to install the PATH entry: the cached artefact " + displayPath(artefact) +
			" verifies as built by the release workflow, but " + errText(cerr) +
			", so nothing was installed. Nothing on this machine needs changing: keep the abcd you have until the release is corrected.")
		return
	}
	if equal {
		a.verifiedCopy = target
		return // the entry already is the verified artefact
	}
	removed, ran := false, entryRuns(target)
	if kind == binTargetOwnedSymlink || kind == binTargetDevShim {
		if err := os.Remove(target); err != nil {
			a.refuse("could not replace the existing PATH entry " + displayPath(target) + ": " + errText(err))
			return
		}
		removed = true
		if kind == binTargetDevShim {
			a.echoChange("install_mode", "dev", "pinned")
		}
	}
	if err := putEntryFile(target, data, 0o755); err != nil {
		a.refuse("could not write the PATH entry " + displayPath(target) + ": " + errText(err))
		if removed {
			a.entryRemovedAndNotWritten(target, ran)
		}
		return
	}
	a.verifiedCopy = target
	a.recordEntry(target, want)
	a.note(writeCommandEntry, target)
}

// adoptOwnedCopy checks the owned copy at target that this run reports as
// abcd's without writing it (entryCopyCheck), and records the refusal and the
// outstanding gap the run's status reports when it fails
// (iss-2610120955431790).
func (a *applyCtx) adoptOwnedCopy(target string) {
	if note, check, why := entryCopyCheck(target, a.det.pluginRoot, a.cwd, a.provenance); note != "" {
		a.refuse(note)
		a.unverifiedCheck = check
		a.unverifiedWhy = why
		return
	}
	// entryCopyCheck answers "" for anything that is not an owned copy too, so
	// only a copy it actually checked is recorded as verified.
	if classifyBinTarget(target, a.det.pluginRoot) == binTargetOwnedCopy {
		a.verifiedCopy = target
	}
}

// entryCopyCheck verifies the owned copy at target before a run that writes
// nothing there calls it abcd's entry, read-only; anything else at target is
// not this check's. A copy holding the bytes of a cache the attestation binds
// is checked as the release that attestation names, the binding the release
// mark keeps from going backwards; any other copy (a cold cache, or bytes the
// cache does not hold) as the release its own build metadata names.
func entryCopyCheck(target, pluginRoot, cwd string, provenance ProvenanceCheck) (note, handCheck, why string) {
	if target == "" || classifyBinTarget(target, pluginRoot) != binTargetOwnedCopy {
		return "", "", ""
	}
	bound := ""
	if ownedCopySourceReady(cwd, pluginRoot) {
		if att, problem := cacheBindingProblem(pluginDataDir(pluginRoot).dir); problem == "" {
			if cur, ok := fileSHA256Hex(target); ok && cur == att.sha {
				bound = att.releaseTag
			}
		}
	}
	return checkOwnedCopy(target, bound, provenance)
}

// checkOwnedCopy verifies the owned copy at target, read-only. The copy was
// written by a promotion, by abcd update, by the bootstrap's refresh, or by
// the install one-liner, and the last two check only the same-page
// checksums.txt where gh cannot verify; calling it abcd's unchecked would let
// it stand on a weaker check than any promotion. The bytes are read once and
// hashed, and the check is the one a promotion runs, bound to tag or, when
// tag is empty, to the release the copy's own build metadata names (read,
// never run). On failure it returns the refusal note and the hand check for
// the file; a copy that fails is not adopted and is left as it is: it is
// abcd's own record's, and removing it would leave no abcd at all.
func checkOwnedCopy(target, tag string, provenance ProvenanceCheck) (note, handCheck, why string) {
	data, err := fsutil.ReadGuarded(target, maxBinaryArtefactBytes)
	if err != nil {
		return "refused to adopt the PATH entry " + displayPath(target) + ": it could not be read to verify its build provenance (" + errText(err) + "), so it was not adopted and was left as it is.",
			ghAttestationVerifyCommand(target, ""), ""
	}
	sum := sha256.Sum256(data)
	var perr error
	if tag == "" {
		tag, perr = copyRelease(data)
		// A release the copy names for itself would let an older release's
		// genuine build verify as itself, so it is held to the newest-release
		// mark: the floor a bound cache (cacheBindingProblem) and the
		// bootstrap keep. A tag the attestation names already met it.
		if perr == nil {
			if mark, ok := ReadReleaseMark(); ok && ReleaseOlder(tag, mark) {
				why = "abcd " + tag + ", older than " + mark + ", the newest release this machine has installed or verified"
				perr = errors.New("it is " + why + " (to go back to " + tag + " on purpose, run `" + LowerReleaseMarkCommand(tag) + "`)")
			}
		}
	} else if cerr := checkReleaseClaim(data, tag); cerr != nil {
		// A tag the caller names binds the copy only if the copy claims it.
		handCheck = ghAttestationVerifyCommand(target, tag)
		return notThisReleaseNote(target, cerr, tag, handCheck), handCheck, ""
	}
	if perr == nil {
		if provenance == nil {
			perr = errors.New("no build-provenance check is configured for this run")
		} else {
			_, perr = provenance(tag, sum[:])
		}
	}
	if perr == nil {
		return "", "", ""
	}
	handCheck = ghAttestationVerifyCommand(target, tag)
	if why != "" {
		return olderThanMarkNote(target, why, tag, handCheck), handCheck, why
	}
	return unverifiedCopyNote(target, perr, handCheck), handCheck, why
}

// olderThanMarkNote is the refusal for an owned copy whose own release is
// older than the newest-release mark. It is not unverifiedCopyNote: that text
// promises a retry once GitHub is reachable fixes it, and nothing a later run
// fetches can, because the copy is refused for which release it is. The hand
// check is bound to that older tag, which a genuine older build passes, so the
// note says what a pass proves and what it does not.
func olderThanMarkNote(target, why, tag, handCheck string) string {
	return "refused to adopt the PATH entry " + displayPath(target) + ": the copy there is the one " + abcdhome.Display("path-entry") +
		" records, but it is " + why + ", so it was not adopted and was left as it is. " +
		"A retry will not change that: the copy is refused for which release it is, not because its build provenance could not be reached. " +
		"`" + handCheck + "` would show only that it is a genuine build of " + tag + "; that proves authenticity, not recency, and does not lift the newest-release floor. " +
		"Reinstall the newest release with the install one-liner in the README (https://github.com/intentdriven/abcd#install), or run `abcd update`, then re-run `abcd ahoy install`. " +
		"To go back to " + tag + " on purpose, run `" + LowerReleaseMarkCommand(tag) + "`."
}

// notThisReleaseNote is the refusal for an owned copy bound to a release its
// own build metadata does not claim. It is not unverifiedCopyNote, for the
// reason olderThanMarkNote is not: no retry changes which release a build is.
func notThisReleaseNote(target string, cerr error, tag, handCheck string) string {
	return "refused to adopt the PATH entry " + displayPath(target) + ": the copy there is the one " + abcdhome.Display("path-entry") +
		" records, but " + errText(cerr) + ", so it was not adopted and was left as it is. " +
		"A retry will not change that: the copy is refused for which release it is, not because its build provenance could not be reached, " +
		"and `" + handCheck + "` checks who built it, not which release it is. " +
		"Reinstall the release with the install one-liner in the README (https://github.com/intentdriven/abcd#install), or run `abcd update`, then re-run `abcd ahoy install`."
}

// unverifiedCopyNote is the refusal for an owned copy left on PATH whose
// build provenance did not verify.
func unverifiedCopyNote(target string, perr error, handCheck string) string {
	return "refused to adopt the PATH entry " + displayPath(target) + ": the copy there is the one " + abcdhome.Display("path-entry") +
		" records, but its build provenance could not be verified, so it was not adopted and was left as it is: " +
		errText(perr) + ". Its recorded checksum shows only that it is the file that was installed, not who built it; only the provenance the release workflow signed shows that. " +
		"Retry once GitHub's attestations API and the Sigstore TUF repository are reachable, or check it by hand with `" +
		handCheck + "`. " + coldCacheRemedy
}

// verifyProvenance runs the front door's build-provenance check; a run
// without one refuses.
func (a *applyCtx) verifyProvenance(tag string, digest []byte) error {
	if a.provenance == nil {
		return errors.New("no build-provenance check is configured for this run")
	}
	_, err := a.provenance(tag, digest)
	return err
}

// recordEntry stamps ~/.abcd.noindex/path-entry for the entry abcd just installed at
// target, and says so loudly when it cannot. It is the ONE install-time route
// to writePathEntry: the record is what the hook shims read before they will
// run an abcd off PATH, so a second writer would be a second answer to "is
// this entry ours", which is the disagreement this whole mechanism exists to
// prevent (one-canonical-primitive).
func (a *applyCtx) recordEntry(target, shaHex string) {
	if err := writePathEntry(target, shaHex, a.det.pluginRoot); err != nil {
		// The entry is genuine and works; without the record every hook ignores
		// it and abcd's own classification of a regular file turns foreign, so
		// the failure is loud rather than latent.
		a.refuse("the PATH entry was installed but its provenance record could not be written (" + errText(err) +
			"); re-run `abcd ahoy install` — without the record the plugin's hooks ignore this abcd and abcd will treat the entry as foreign.")
		return
	}
	if p := userPathEntryPath(); p != "" {
		a.note(writeCommandEntry, p)
	}
}

// putEntryFile writes the file at the PATH target. A seam for tests.
var putEntryFile = fsutil.WriteFileAtomic

// installDevShim writes the track-latest shim, replacing an owned pinned
// symlink or owned copy if one is there. An existing dev shim is left as-is
// (idempotent).
func (a *applyCtx) installDevShim(target string, kind binTargetKind) {
	if kind == binTargetDevShim {
		return
	}
	removed, ran := false, entryRuns(target)
	if kind == binTargetOwnedSymlink || kind == binTargetOwnedCopy {
		if err := os.Remove(target); err != nil {
			a.refuse("could not replace the existing PATH entry " + displayPath(target) + " with the dev shim: " + errText(err) +
				"; the pinned entry is left as it was")
			return
		}
		// The provenance record vouches for an entry that is gone; keeping it
		// would let a later foreign file inherit the ownership claim. Both
		// pinned shapes are recorded now, so both clear it — and stepPathEntry
		// re-stamps the record for the shim written below.
		removePathEntryFor(target)
		removed = true
		a.echoChange("install_mode", "pinned", "dev")
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		a.refuse("could not create the install directory " + displayPath(filepath.Dir(target)) + " for the dev shim: " + errText(err))
		if removed {
			a.entryRemovedAndNotWritten(target, ran)
		}
		return
	}
	content := renderDevShim(a.det.pluginRoot, pluginBinaryPath(a.det.pluginRoot))
	// Atomic no-follow write (rename over the target), matching the rest of the
	// store: a symlink pre-planted at the leaf is replaced, never written through,
	// and the executable bit is set via fchmod on the temp descriptor.
	if err := putEntryFile(target, []byte(content), 0o755); err != nil {
		a.refuse("could not write the dev PATH entry " + displayPath(target) + ": " + errText(err) + "; no abcd was installed there")
		if removed {
			a.entryRemovedAndNotWritten(target, ran)
		}
		return
	}
	a.note(writeCommandEntry, target)
}

// entryRuns reports whether what stands at target leads to a file.
func entryRuns(target string) bool {
	_, err := os.Stat(target)
	return err == nil
}

// entryRemovedAndNotWritten reports a PATH entry this run took away and could
// put nothing in place of. A dead link is one fewer dead link; one that ran is
// a command the person has lost, and what brings it back is said.
func (a *applyCtx) entryRemovedAndNotWritten(target string, ran bool) {
	if !ran {
		a.note(writeEntryRemoved, target)
		return
	}
	a.needYou("Run abcd ahoy install again once "+displayPath(filepath.Dir(target))+" can be written",
		"setup removed the abcd at "+displayPath(target)+" to put a new one there and could not write it, so no abcd is at that path now.")
}

// stepPathEntry records the installed PATH entry in ~/.abcd.noindex/path-entry, for the
// two shapes whose ownership does not already rest on that record: the spc-21
// pinned symlink an earlier release wrote, which install records when it finds
// one working, and the --dev shim. The owned copy stamps itself inside
// installOwnedEntry — its very classification reads the record back, so it
// cannot be recognised here before it has been recorded — and this step then
// leaves it alone.
//
// It exists because the record is not a detail of the copy: it is the gate the
// hook shims put in front of every PATH-resolved abcd (GHSA-gx3m-3224-qqcv).
// An entry no record names is refused by every hook while `ahoy` reports a
// healthy install, so the two shapes install.md and `--dev` actually produce
// were unreachable from a hook. Recording them is not a widening of that gate:
// the record is home-scoped and written only by an install the operator ran
// themselves, which is exactly the distinction the gate draws — a checkout the
// session merely reads may not supply the binary; a binary the operator
// installed may.
//
// It runs AFTER stepSymlink, so it stamps whatever that step left behind, and
// it stamps an entry stepSymlink did not touch — the machines the release
// already produced, whose otherwise-clean install is why symlink.unrecorded is
// a gap in its own right.
func (a *applyCtx) stepPathEntry() {
	// A forced mode switch (--dev, or a plain install over the shim) is the
	// person's own word, and stepSymlink writes the entry on it alone; the
	// entry it writes is recorded on the same word, or every hook ignores it
	// (symlink.unrecorded). The settings approval used to arrive with it only
	// because the identity gaps were approved with the settings.
	if a.det.pluginRoot == "" || a.binTarget == "" || (!a.approved[ConfigChange] && !a.modeForced) {
		return
	}
	digest, failed := entryRecordOwed(a.binTarget, a.det.pluginRoot)
	if failed != "" {
		a.refuse(failed)
	}
	if digest != "" {
		a.recordEntry(a.binTarget, digest)
	}
}

// entryRecordOwed is the digest stepPathEntry records for the entry at target,
// one abcd owns and does not stamp as it writes it, or "" where nothing is to
// be recorded: nothing of ours stands there, or the record says it already.
// failed is the refusal where the entry cannot be hashed.
func entryRecordOwed(target, pluginRoot string) (digest, failed string) {
	// A dangling entry runs nothing, so there is nothing to vouch for: the
	// symlink.dangling gap carries that state and its own remedy.
	if present, err := fsutil.Exists(target); err != nil || !present {
		return "", ""
	}
	switch classifyBinTarget(target, pluginRoot) {
	case binTargetOwnedSymlink:
		// A symlink holds no bytes of its own, so the digest records the binary
		// the link RESOLVES to — "the digest abcd could prove for what this
		// entry runs, when it recorded it". Nothing reads it back: the shims
		// compare `path=` only, and classification takes the symlink branch
		// before the copy predicate, so a digest gone stale under a plugin
		// update is inert rather than wrong.
		dest, err := filepath.EvalSymlinks(target)
		if err != nil {
			return "", ""
		}
		d, ok := fileSHA256Hex(dest)
		if !ok {
			return "", "the PATH entry " + displayPath(target) + " could not be hashed through to " + displayPath(dest) +
				", so no provenance record was written and the plugin's hooks will ignore this abcd."
		}
		digest = d
	case binTargetDevShim:
		d, ok := fileSHA256Hex(target)
		if !ok {
			return "", "the dev shim at " + displayPath(target) +
				" could not be hashed, so no provenance record was written and the plugin's hooks will ignore this abcd."
		}
		digest = d
	default:
		// Absent, foreign, or the owned copy: nothing of ours left to record.
		return "", ""
	}
	if rec, ok := readPathEntry(); ok && sameEntry(rec.path, target) &&
		rec.sha == digest && rec.pluginRoot == pluginRoot {
		return "", "" // already recorded, exactly: an idempotent re-run writes nothing
	}
	return digest, ""
}

// clearDanglingEntry removes a symlink at target whose destination no longer
// exists, so the entry this run writes can take its place. It is deliberately
// narrow: only a SYMLINK, only one that resolves to nothing, and only when this
// run has something to put there — the verified release artefact for the owned
// copy, or the plugin binary the --dev shim rebuilds beside. Nothing is
// destroyed (the link already answered nothing) and the alternative is worse —
// a link that answers whatever reappears at the path it names. When there is
// nothing to write, the link stays exactly as it is: an entry abcd owns is then
// named by installOwnedEntry's refusal together with the command to run first,
// and one it does not own by the foreign refusal in stepSymlink.
//
// A link the provenance record names takes its record with it
// (iss-2609100506263330): the record would otherwise outlive the entry and hand
// the ownership claim to whatever occupies that path next. The entry written in
// its place records itself afresh.
func (a *applyCtx) clearDanglingEntry(target string) {
	if !clearsDangling(a.cwd, a.det.pluginRoot, target, a.devMode) {
		return
	}
	if err := os.Remove(target); err != nil {
		a.refuse("could not remove the dangling PATH entry " + displayPath(target) + ": " + errText(err))
		return
	}
	removePathEntryFor(target)
	a.note(writeEntryRemoved, target)
}

// clearsDangling reports whether clearDanglingEntry removes what stands at
// target: a link that resolves to nothing, with something to put there.
func clearsDangling(cwd, pluginRoot, target string, dev bool) bool {
	fi, err := os.Lstat(target)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		return false
	}
	if present, serr := fsutil.Exists(target); serr != nil || present {
		return false
	}
	if dev {
		return fileExists(pluginBinaryPath(pluginRoot))
	}
	return ownedCopySourceReady(cwd, pluginRoot)
}

// noteReachability describes, on the install result itself, whether the entry
// that was just written can actually be RUN.
//
// Both conditions are required gaps no apply step can close, and neither reaches
// the user any other way: a required+non-resolvable gap is excluded from
// Remaining, InstallResult carries no gaps, and `abcd ahoy doctor` — where the
// gap text lives — cannot be invoked by name on a machine where abcd is not yet
// on PATH. Install is the one place a fresh user sees output, so it says both
// things here. It also computes them against the target actually written, which
// is the only place an explicit --bin-dir is known.
func (a *applyCtx) noteReachability() {
	if a.binTarget == "" {
		return
	}
	present, err := fsutil.ExistsNoFollow(a.binTarget)
	if err != nil || !present {
		return // nothing was installed here; a refusal already said why
	}
	if dir := filepath.Dir(a.binTarget); !dirOnPath(dir) {
		if n := a.shellPathNote(dir); n != "" {
			a.refuse(n)
		}
	}
	if e, ok := shadowingEntry(a.det.pluginRoot, a.binTarget); ok {
		a.refuse(shadowMessage(e, a.binTarget))
	}
}

// modeWouldChange reports whether the requested install mode differs from the
// on-disk PATH target, so an otherwise up-to-date repo still has work to do. A
// foreign occupant is never touched, so it never counts as a change.
func modeWouldChange(opts InstallOptions, det DetectionResult, target string) bool {
	if det.pluginRoot == "" || target == "" {
		return false
	}
	kind := classifyBinTarget(target, det.pluginRoot)
	if kind == binTargetForeign {
		return false
	}
	// A dangling owned entry is not a mode to switch away from: it flows
	// through the symlink.dangling gap, so the ConfigChange approval still
	// gates the write. Forcing it here would let --dev replace the entry past
	// a declined approval (iss-345 review).
	if kind == binTargetOwnedSymlink {
		if present, err := fsutil.Exists(target); err != nil || !present {
			return false
		}
	}
	if opts.Dev {
		// Only a switch away from a pinned entry (legacy symlink or owned copy) is
		// a forced change. A missing entry is NOT forced: it flows through the
		// symlink.missing gap so a declined ConfigChange approval is honoured (a
		// fresh --dev must not bypass consent the way a plain install cannot). An
		// existing dev shim is already correct.
		return kind == binTargetOwnedSymlink || kind == binTargetOwnedCopy
	}
	// Plain install: only a switch away from an existing dev shim is a forced
	// change; a missing entry is handled by the symlink.missing gap, and an owned
	// symlink is already correct.
	return kind == binTargetDevShim
}

// stepRules writes the per-repo .abcd/rules.json override skeleton when absent.
// It is deliberately the empty-domains skeleton, NOT a copy of the bundled
// defaults: the default domains live once in the abcd binary (itd-3), and this
// file only overrides them per-field (one-canonical-primitive). An empty
// domains map inherits every bundled default as-is.
//
// Detection saw no file, but that was before the interactive prompts: a
// rules.json written since is a hand-written override and is kept, never
// replaced by the skeleton (iss-2609281931185016). The exclusive create is the
// re-check and the write in one act, so it needs no lock.
func (a *applyCtx) stepRules() {
	if !a.approved[SafeAutocreate] || !a.has("rules.missing") {
		return
	}
	rules := map[string]any{"schema_version": 1, "disabled": false, "domains": map[string]any{}}
	wrote, err := createRepoJSON(a.cwd, rulesRelPath, rules)
	if wrote {
		a.note(writeRules, filepath.Join(a.cwd, ".abcd", "rules.json"))
	}
	if err != nil {
		// A fault after the create (the mode pin) still reports the file it made.
		a.refuse("could not write .abcd/rules.json: " + errText(err))
	}
}

// stepVersionStamp writes the meta setup block.
func (a *applyCtx) stepVersionStamp() {
	if !a.approved[SafeAutocreate] {
		return
	}
	if !a.has("install_meta.missing") && !a.has("version.upgrade") {
		return
	}
	// Read, stamped and written under the file's lock (iss-127).
	var malformed error
	err := withConfigLock(a.cwd, func() error {
		cfgMap, err := readConfig(a.cwd)
		if err != nil {
			malformed = err
			return nil
		}
		if cfgMap == nil {
			cfgMap = map[string]any{}
		}
		meta := subMap(cfgMap, "meta")
		meta["schema_version"] = 1
		meta["setup_version"] = stampedVersion(meta, pluginVersion())
		meta["setup_date"] = time.Now().UTC().Format("2006-01-02")
		meta["project_name"] = a.det.RepoIdentity.Name
		cfgMap["meta"] = meta
		return writeConfig(a.cwd, cfgMap)
	})
	if malformed != nil {
		// The same posture as stepConfigValues: a file that cannot be parsed is
		// never rebuilt from an empty map (GHSA-mchq-gm34-3j34).
		a.refuseMalformedConfig(malformed)
		return
	}
	if err != nil {
		a.refuse("could not record the setup version in .abcd/config.json: " + errText(err))
		return
	}
	a.note(writeSetupRecord, configPath(a.cwd))
}

// stampedVersion is the setup version a stamp records: the running version,
// unless the meta block already records a release tag the running version is
// not at least (an older release, or a build that is not a release at all),
// in which case the recorded release stays (spc-2610170635097509 step 1). A
// teammate's newer committed setup version is never written back down.
func stampedVersion(meta map[string]any, running string) string {
	recorded, _ := stringVal(meta, "setup_version")
	rv, err := launch.ParseReleaseTag(recorded)
	if err != nil {
		return running
	}
	cv, err := launch.ParseReleaseTag(running)
	if err != nil || launch.CoreGreater(rv, cv) {
		return recorded
	}
	return running
}

// Uninstall removes the marker block, abcd's README parts, abcd's status line
// (handed back to the command it replaced) and the owned PATH entry (the
// spc-35 owned copy plus its provenance record, or a legacy pinned symlink)
// only. It never mutates hooks.json, and leaves the download cache to the
// harness's own uninstall. Its one write in the .abcd/ namespace is
// clearing readme.created from .abcd/config.json once the README.md that
// record vouches for is gone (uninstallReadme); nothing else there is touched.
//
// binDir names the directory to look in, for the one case detection cannot
// derive: an install placed by `--bin-dir` in a directory that is not on PATH is
// invisible to a PATH scan, so uninstall would otherwise orphan it. Empty means
// the derived location — an abcd-owned entry anywhere on PATH, else the default.
func Uninstall(cwd, binDir string) (UninstallReceipt, error) {
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return UninstallReceipt{}, err
	}
	// The two lists are seeded non-nil so an uninstall that touched no file
	// renders [] rather than null (iss-2609120447487070).
	receipt := UninstallReceipt{Marker: MarkerReceipt{Removed: []string{}, Skipped: []string{}}}

	// Marker: clean both surfaces regardless of the current docs.target.
	for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
		path := filepath.Join(abs, name)
		if wrote, err := removeMarkerFile(path); err == nil && wrote {
			receipt.Marker.Removed = append(receipt.Marker.Removed, name)
		} else if err != nil {
			receipt.Marker.Skipped = append(receipt.Marker.Skipped, name)
		}
	}

	// README parts: whatever the stored answer says, as the loop above
	// ignores docs.target (spc-2610031704338417).
	receipt.Readme = uninstallReadme(abs)

	// Status line: hand the harness back the command recorded before abcd took
	// the row (spc-70). Decided by the SHAPE of the harness's command, so it is
	// independent of whether the entry below is still there to be removed.
	receipt.StatusLine = uninstallStatusLine()

	// Tools: the copies abcd installed, by its record, and nothing else.
	receipt.Tools, receipt.ToolsNote = uninstallTools()

	// Symlink: remove only if it points at this plugin's binary. The entry is
	// found the same way detection finds it — an owned entry anywhere on PATH,
	// else the default location — so uninstall reaches the install that exists
	// rather than one blessed path.
	pluginRoot, ok := resolvePluginRoot()
	target := adoptedBinTarget(pluginRoot)
	if binDir != "" {
		if abs, aerr := filepath.Abs(binDir); aerr == nil {
			target = filepath.Join(abs, binName)
		}
	}
	// Shell settings: the PATH line abcd added, found by its record or, with
	// none, by its exact text for the entry's folder (shellpath.Remove).
	shellDir := ""
	if target != "" {
		shellDir = filepath.Dir(target)
	}
	receipt.ShellPath = uninstallShellPath(shellDir)
	if target == "" {
		receipt.Symlink.Note = "no user-scope install location; left untouched"
		return receipt, nil
	}
	// The receipt is written to be pasted into an issue, so the location is
	// rendered in tilde form and never carries the username (iss-177).
	receipt.Symlink.Target = displayPath(target)
	fi, lerr := os.Lstat(target)
	switch {
	case lerr != nil:
		receipt.Symlink.Note = "absent"
	case fi.Mode()&os.ModeSymlink == 0:
		// A regular file: our own dev shim or owned copy (remove it — it is
		// ours, and for the copy the provenance record goes with it), else
		// foreign. The cache in the data dir is deliberately left alone:
		// uninstall removes what abcd owns on PATH, and the harness's
		// uninstall-from-all-scopes deletion owns the data dir itself.
		switch {
		case isDevShimFile(target):
			if err := os.Remove(target); err == nil {
				receipt.Symlink.Removed = true
				receipt.Symlink.Note = "removed dev shim"
				removePathEntryFor(target)
			} else {
				receipt.Symlink.Note = "remove failed"
			}
		case isOwnedCopyFile(target):
			if err := os.Remove(target); err == nil {
				receipt.Symlink.Removed = true
				receipt.Symlink.Note = "removed owned copy"
				removePathEntryFor(target)
			} else {
				receipt.Symlink.Note = "remove failed"
			}
		default:
			receipt.Symlink.Note = "not a symlink; left untouched"
		}
	case recordedDanglingLink(target):
		// Judged before the plugin root: the record vouches for a dangling link
		// without one, and a machine with no plugin root left is the case the
		// owned dangling gap names uninstall for ("if abcd is gone").
		if err := os.Remove(target); err == nil {
			receipt.Symlink.Removed = true
			receipt.Symlink.Note = "removed dangling entry"
			removePathEntryFor(target)
		} else {
			receipt.Symlink.Note = "remove failed"
		}
	case !ok:
		receipt.Symlink.Note = "plugin root unresolved; left untouched"
	default:
		// One ownership predicate for the whole package: classifyBinTarget,
		// which also owns the entry a plugin update stranded (iss-345) — the
		// symlink.dangling fix hint names this verb as the remedy, so the two
		// must agree.
		if classifyBinTarget(target, pluginRoot) == binTargetOwnedSymlink {
			if err := os.Remove(target); err == nil {
				receipt.Symlink.Removed = true
				// The pinned symlink is recorded too, so its record goes with
				// it: a record outliving the entry it names would hand the
				// ownership claim to whatever occupies that path next, and
				// every hook would then run it.
				removePathEntryFor(target)
			} else {
				receipt.Symlink.Note = "remove failed"
			}
		} else {
			receipt.Symlink.Note = "foreign symlink; left untouched"
		}
	}
	return receipt, nil
}

// uninstallTools removes the tool copies the installed-tools record names,
// each only while it is still the bytes abcd wrote (tools.Uninstall). A home
// abcd cannot judge removes nothing and says why.
func uninstallTools() ([]tools.Removal, string) {
	home, refused := homeScope()
	if refused != "" {
		return []tools.Removal{}, "tool copies left untouched: " + refused
	}
	out, err := tools.Uninstall(home)
	if out == nil {
		out = []tools.Removal{}
	}
	if err != nil {
		return out, "tool copies: " + errText(err)
	}
	return out, ""
}

// Doctor runs the detection pass plus a read-only cross-machine audit. Zero
// writes.
func Doctor(cwd string) (DoctorReport, error) {
	det, err := detectJudged(cwd)
	if err != nil {
		return DoctorReport{}, err
	}
	report := DoctorReport{Detection: det}
	report.AuditGaps = auditGaps(cwd, det)
	return report, nil
}

// auditGaps reports read-only reconciliation issues (a stale registered path).
// Both paths it quotes render through displayPath, like every other
// path-bearing gap: doctor's JSON is pasted into issues, and a registered path
// under the home directory would otherwise carry the username
// (GHSA-m8pg-chhv-hxvq). A foreign machine's home in the registered path is
// the user's own cross-machine registry and is left as recorded.
//
// It never returns nil: doctor renders the list as [] when there is nothing to
// reconcile (iss-2609120447487070).
func auditGaps(cwd string, det DetectionResult) []Gap {
	gaps := []Gap{}
	if det.RootSHA == "" {
		return gaps
	}
	idx, err := loadHistoryIndex()
	if err != nil || idx == nil {
		return gaps
	}
	entry := indexEntry(idx, det.RootSHA)
	if entry == nil {
		return gaps
	}
	abs, _ := filepath.Abs(cwd)
	if entry.Path != "" && entry.Path != abs {
		gaps = append(gaps, Gap{
			ID: "history.path_stale", Category: UserState, Scope: "repo",
			Title:   "registered path is stale",
			Detail:  "index.json records " + displayPath(entry.Path) + " but the repo is at " + displayPath(abs) + ".",
			FixHint: "ahoy install refreshes the registered path.", Required: false, Resolvable: true,
		})
	}
	return gaps
}

// ---------------------------------------------------------------------------
// approval + gap helpers
// ---------------------------------------------------------------------------

// malformedConfigGapID is the one gap that means "abcd will not touch this
// repo's config until a human repairs it". It is required and non-resolvable, so
// it never appears in an actionable count, and both the detector that raises it
// and the install path that must not short-circuit past it name it from here.
const malformedConfigGapID = "config.malformed"

// credentialAtRestGapID is the gap that says a git credential is sitting in the
// user-level history store. Named here because the detector that raises it and
// the history step that heals it must agree on the string.
const credentialAtRestGapID = "history.credential_at_rest"

// optionalGapIDs are the advisory gaps install closes only against an answered
// prompt, never under --yes: the identity pin's move and the person's own
// identity record (see stepIdentityMigrate, stepIdentityRecord), the
// status-line offer (see stepStatusLine), the two model-tier routing offers
// (see stepOracleRouting), the drain eligibility record (see stepDrainRule),
// the retirement of a tool's own conventions file (see
// stepConventionsFiles), the README question (see stepReadme) and the live
// brief session question (see stepSessions). In the
// order they are reported.
var optionalGapIDs = []string{IgnoreLineGapID, LegacyPinGapID, UnrecordedGapID, ReadmeOfferGapID, SessionsOfferGapID, ShellPathOfferGapID, HooksArmGapID, StatusLineOfferGapID, OracleRoutingMachineGapID, OracleRoutingRepoGapID, DrainRuleOfferGapID, ConventionsRetireGapID}

// terminalOnlyGapIDs are the optional offers put only to a person at a
// terminal, and their categories: off one, neither the category nor the offer
// is asked, so a piped answer stream keeps the order it had before they
// existed. The README question has no category to ask (resolveApproval leaves
// it out everywhere: the question is the consent).
var terminalOnlyGapIDs = []string{IgnoreLineGapID, LegacyPinGapID, UnrecordedGapID, ReadmeOfferGapID, SessionsOfferGapID, ShellPathOfferGapID, HooksArmGapID, DrainRuleOfferGapID, ConventionsRetireGapID}

var terminalOnlyCategories = []GapCategory{DrainRule, ConventionsFile}

// optionalSkipped lists the optional gaps a run left un-applied without asking.
// --yes approves every resolvable category but never records who a person
// commits as or wires the status line, so the skip is deliberate — and therefore has to
// be reported rather than left ambient (iss-166). Outside --yes each is offered
// as a confirmation, except the terminal-only offers off a terminal (see
// stepDrainRule and stepConventionsFiles) and the README question in a
// repository at cwd with no config to store its answer in, so those are listed
// and nothing is skipped silently.
func optionalSkipped(opts InstallOptions, cwd string, gaps []Gap, p Prompter) []string {
	if opts.Yes {
		return optionalPending(gaps)
	}
	return slices.DeleteFunc(optionalPending(gaps), func(id string) bool { return optionalAsked(cwd, id, p) })
}

// optionalAskable is optionalPending less the offers that will not be asked of
// p in the repository at cwd: the terminal-only offers are put only to a
// person at a terminal, and the README question only where its answer can be
// stored.
func optionalAskable(cwd string, gaps []Gap, p Prompter) []string {
	return slices.DeleteFunc(optionalPending(gaps), func(id string) bool { return !optionalAsked(cwd, id, p) })
}

// optionalAsked reports whether a run that is not --yes puts the optional
// offer id to p in the repository at cwd. The terminal-only offers, the README
// question among them (stepReadme), are put only to a person at a terminal,
// and the README question, as asksReadme decides, only where the config its
// answer is stored in exists (readmeStorable).
func optionalAsked(cwd, id string, p Prompter) bool {
	switch {
	case id == ReadmeOfferGapID, id == SessionsOfferGapID:
		return atTerminal(p) && readmeStorable(cwd)
	case slices.Contains(terminalOnlyGapIDs, id):
		return atTerminal(p)
	}
	return true
}

// optionalPending reports which of the optional gaps are the remaining work.
// They are the gaps install closes through an interactive confirmation (never
// under --yes), so their presence must not be short-circuited by the
// "already_up_to_date" early return.
func optionalPending(gaps []Gap) []string {
	// Only a gap install can close is pending: the identity pin a repository
	// stores for someone else is reported, never offered (detectLegacyPin).
	present := map[string]bool{}
	for _, g := range gaps {
		if g.Resolvable {
			present[g.ID] = true
		}
	}
	var out []string
	for _, id := range optionalGapIDs {
		if present[id] {
			out = append(out, id)
		}
	}
	return out
}

// actionable returns the required+resolvable gaps (the ones install must close).
func actionable(gaps []Gap) []Gap {
	var out []Gap
	for _, g := range gaps {
		if g.Required && g.Resolvable {
			out = append(out, g)
		}
	}
	return out
}

func gapIDs(gaps []Gap) []string {
	ids := make([]string, 0, len(gaps))
	for _, g := range gaps {
		ids = append(ids, g.ID)
	}
	sort.Strings(ids)
	return ids
}

func gapIDSet(gaps []Gap) map[string]bool {
	set := make(map[string]bool, len(gaps))
	for _, g := range gaps {
		set[g.ID] = true
	}
	return set
}

// categoryPromptOrder is the order the approval questions are asked in. It is
// the order the apply pass acts in — dependencies surfaced, the skeleton
// written, config values settled, user-scope state touched, and the marker
// block written last — so what the user is asked about follows what will
// happen to their repo.
//
// A fixed order is a contract, not a cosmetic. The questions are answered
// POSITIONALLY: a human reads down the list, and a non-interactive caller pipes
// answers in sequence. Ranging over the presence map instead handed out a fresh
// permutation on every run, so "answer y to the first question" approved a
// different category each time — a wrong answer that exits 0 and looks like a
// clean install (iss-167).
var categoryPromptOrder = []GapCategory{
	Dependency,
	SafeAutocreate,
	ConfigChange,
	StatusLine,
	OracleRouting,
	DrainRule,
	ConventionsFile,
	UserState,
	PluginOwned,
}

// presentInPromptOrder returns the present categories in categoryPromptOrder,
// with any category the order does not name appended sorted. The tail matters:
// a category added to the type and forgotten here must still land in a FIXED
// place, so the order contract cannot be broken by omission — only made less
// meaningful, which the coverage test catches.
func presentInPromptOrder(present map[GapCategory]bool) []GapCategory {
	out := make([]GapCategory, 0, len(present))
	named := map[GapCategory]bool{}
	for _, c := range categoryPromptOrder {
		named[c] = true
		if present[c] {
			out = append(out, c)
		}
	}
	var rest []string
	for c := range present {
		if !named[c] {
			rest = append(rest, string(c))
		}
	}
	sort.Strings(rest)
	for _, c := range rest {
		out = append(out, GapCategory(c))
	}
	return out
}

// presentCategories is the kinds of change a run over gaps can approve, each
// with the changes its approval lists. The plan reads it too, so what it
// lists is judged by the approvals the run will hold.
func presentCategories(gaps []Gap, flagChanges []string) (map[GapCategory]bool, map[GapCategory][]string) {
	// Categories that have at least one resolvable gap can be approved, and
	// each approval lists the changes it would make.
	present := map[GapCategory]bool{}
	lines := map[GapCategory][]string{}
	for _, g := range gaps {
		// The local tier's line needs no approval (stepKeepLocalTier), so its
		// gap arms no rewrite of abcd's block.
		if g.Resolvable && !personOnlyGap(g.ID) && g.ID != LocalTierShownGapID {
			present[g.Category] = true
			lines[g.Category] = append(lines[g.Category], g.Title)
		}
	}
	if len(flagChanges) > 0 {
		present[ConfigChange] = true
		lines[ConfigChange] = append(lines[ConfigChange], flagChanges...)
	}
	// The README question is its own consent (open question 5): its category
	// is never asked, approved or declined. So are the person's own identity
	// questions (itd-2610240918547728): each is asked as its own question at
	// a terminal, never behind a group approval.
	delete(present, Readme)
	delete(present, MachineIdentity)
	// The shell-settings offer is its own consent too, asked only at a
	// terminal (stepShellPath).
	delete(present, ShellPath)
	// So is pointing git at the committed hooks (stepArmHooks).
	delete(present, HooksPathCategory)
	// So is the live brief session question.
	delete(present, Sessions)
	return present, lines
}

// resolveApproval computes the approved category set once and the declined list.
//
// flagChanges is overrideChanges: a value flag changing a saved setting is a
// settings change of its own, listed in the settings approval.
func resolveApproval(gaps []Gap, opts InstallOptions, flagChanges []string, p Prompter) (map[GapCategory]bool, []string) {
	present, lines := presentCategories(gaps, flagChanges)
	approved := map[GapCategory]bool{}
	switch {
	case opts.ApprovedCategories != nil:
		for c := range present {
			if opts.ApprovedCategories[c] {
				approved[c] = true
			}
		}
	case opts.Yes:
		for c := range present {
			approved[c] = true
		}
	default:
		// The drain eligibility record and the retirement of a tool's own
		// conventions file are offered only to a person at a terminal (see
		// stepDrainRule, stepConventionsFiles): off one their categories are
		// neither asked nor counted as declined, so a piped answer stream keeps
		// the order it had before the offers existed.
		if !atTerminal(p) {
			for _, c := range terminalOnlyCategories {
				delete(present, c)
			}
		} else {
			// At a terminal each tool is its own question (stepDependencies,
			// asksToolsItself), so the tools are never put behind an approval
			// whose no would drop their questions (itd-2610240823055889,
			// criterion 3). A piped stream still meets the approval, in its
			// fixed place, where no tool question can reach a person anyway.
			delete(present, Dependency)
		}
		for _, c := range presentInPromptOrder(present) {
			if c == Dependency && opts.ApproveDependency {
				continue // answered by the named tool; approved below
			}
			if p.Confirm(categoryApprovalText(c, lines[c])) {
				approved[c] = true
			}
		}
	}
	if opts.ApproveDependency && present[Dependency] {
		approved[Dependency] = true
	}
	var declined []string
	for c := range present {
		if !approved[c] {
			declined = append(declined, string(c))
		}
	}
	sort.Strings(declined)
	return approved, declined
}

// setSub sets cfg[section][key] = value, creating the section map as needed.
func setSub(cfg map[string]any, section, key string, value any) {
	sub, ok := cfg[section].(map[string]any)
	if !ok {
		sub = map[string]any{}
	}
	sub[key] = value
	cfg[section] = sub
}
