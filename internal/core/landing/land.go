package landing

// land.go is `abcd land [<branch>]` (iss-2610150524235929,
// iss-2610150524246898, with iss-2610090642376032's queue confirmation for
// this verb): one landing path for any branch, a build lane's or not. Each
// step is idempotent, so a re-run resumes where the last one stopped:
//
//  1. resolve: the branch (the checkout's current one, or the one named, in
//     the worktree that has it checked out) and its head; refused on a
//     detached HEAD and a tree with uncommitted changes. With land.push and
//     land.enqueue both off nothing else runs.
//     A person's stop (stophold.go) holds anything else, here, again after the
//     gate and again at the arming.
//  2. origin: origin's every fetch and push URL must be the repository the
//     forge client resolves here, and the forge's default branch must be the
//     one origin itself names (git ls-remote --symref, never fetched or
//     written) and not the branch; checked before the gate, so a landing the
//     forge refuses never runs the preflight. A stale or missing local
//     origin/HEAD is passed over, and the step says so: land goes on with
//     the agreed default, fetches it when it is not tracked here, and leaves
//     origin/HEAD as it is.
//  3. landed: origin's default branch is fetched, and a head already on it
//     has landed; so has a head the forge lists a merged pull request from
//     this repository's branch into the default branch at (a squash or
//     rebase merge leaves no ancestry). Either way the verb says so and stops,
//     pushing, gating and queueing nothing (a re-run after the merge never
//     recreates the deleted branch), and a forge that cannot be asked, or a
//     listing its bound filled with none at the head, gets no push. A head
//     that has not landed and no longer merges cleanly into the default
//     branch as fetched is refused, naming the paths (mergecheck.go).
//  4. gate: skipped when a preflight receipt already names the head (in any
//     worktree, as the pre-push hook looks); otherwise `make preflight` runs in
//     the branch's checkout (it waits on the machine load waiter itself), and
//     HEAD must be unchanged and a receipt present after it, and origin's
//     URLs as they were before it (the branch's preflight could rewrite them).
//     Then the release hold (releasehold.go), judged from the checkout land
//     runs in: nothing is pushed, armed or queued while another session cuts
//     a release, or when it cannot be read.
//  5. announce (with land.push on, announce.go): "merging <item>" on the
//     person's status branch for each issue, intent or pull request the
//     branch's own commits name in a Refs:, Resolves: or Delivers: trailer,
//     through claim.AnnounceBeforePush, the code `abcd announce` runs; the
//     push waits until each is on origin, and one that cannot be published
//     refuses the landing, nothing pushed.
//  6. withdraw (withdraw.go): an arming at the head the push will move is
//     withdrawn and read back, as is this account's at a local head the merge
//     gate refuses. One that cannot be, another account's at such a head, or a
//     forge that cannot be asked, stops the landing, nothing pushed.
//  7. push (land.push): a plain `git push --porcelain origin
//     <head>:refs/heads/B` from the branch's checkout, so the commit pushed is
//     the one the gate checked whatever the branch names by then, the
//     repository's hooks running, never forced, never the default branch.
//     Off, it prints the command and names the layer that turned it off.
//  8. enqueue (land.enqueue): the open pull request for the branch, armed by
//     the merge gate (mergeGate), pinned to the head, and confirmed in the
//     merge queue (PRStateQuery, asked of the repository the forge client
//     named when origin was checked). No arming is made before checks.go has
//     read the pull request's checks. Unless a required check already keeps it
//     back on the forge, the step stops without arming while a check is
//     running, not started or failed, while the list is younger than
//     ChecksSettle, or when the checks are unreadable; only the person's
//     --ignore-checks goes ahead then. A conflict found by that read is
//     refused with or without the flag.
//     Before it arms or toggles, a pull
//     request whose body names a dependency in a Depends-On line stops
//     unarmed while one has not merged, and is refused when one is closed,
//     cannot be resolved, or is on a cycle, or when its wait passes its
//     limit (depends.go). Before it arms, a branch that shares a
//     commit not on the default branch with another pull request queued or
//     armed into it (one cut from that one's branch) stops unarmed, naming
//     it: the queue would remove this one as an invalid merge commit
//     (stacked.go). With no pull request it composes the
//     body from the branch's commits into the local tier, prints the
//     `gh pr create` command naming it, and stops (prbody.go). It never opens a
//     pull request, never overrides an arming someone else made at a head the
//     push does not move, and never edits the repository's settings.
//
// The trust boundaries: the remote is `origin` only, and its every fetch and
// push URL must be the repository the forge client resolves here; a pull
// request from another repository is never armed; the merge rule is read from
// the ruleset mirror at origin's default branch as just fetched, never at the
// branch's tip, so the branch cannot change the rule it lands by; the forge
// client's and git's environments are scrubbed of GIT_DIR and GIT_CONFIG_*; a
// credential in a URL git or the forge client quotes never reaches land's text.
// The receipt is a convenience check, not a security boundary: CI runs
// every gate before the change lands. The preflight is the branch's own `make
// preflight`, run with the person's environment, so land is for branches the
// person trusts.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/core/spotcheck"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/shellquote"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Remote is the one remote a branch lands through.
const Remote = "origin"

// The statuses a step reports.
const (
	// StatusDone: the step did its act.
	StatusDone = "done"
	// StatusSkipped: the step's act was already done (a receipt names HEAD).
	StatusSkipped = "skipped"
	// StatusOff: a configuration key or a flag turned the act off.
	StatusOff = "off"
	// StatusStopped: the step cannot act yet; its note says what to do, and
	// running abcd land again resumes it.
	StatusStopped = "stopped"
	// StatusLeft: the act is a person's, and land leaves it to them.
	StatusLeft = "left"
	// StatusLanded: the branch's head is already on the default branch.
	StatusLanded = "landed"
)

// preflightGateWait is how long `make preflight` waits at the load gate for
// its turn as one whole run: the --timeout its recipe gives the gate's
// command form (itd-2610262127138979). TestGateTimeoutOutlastsTheWholeRunWait
// reads that --timeout from the Makefile and holds gateTimeout above it, so
// the two cannot drift.
const preflightGateWait = 12 * time.Hour

// preflightRaceGateWait is how long an admitted run's race stage may wait at
// the race gate: the --timeout preflight-stages gives `implement load
// --race-gate`, which TestGateTimeoutOutlastsTheWholeRunWait reads too. Above
// one slot an admitted run can spend it all.
const preflightRaceGateWait = 2 * time.Hour

// preflightRunBound is how long a whole preflight run may take once the gate
// admits it, on a loaded machine: the gates, the eval lanes, build, vet, and
// the unit and race stages, each of those two under a 40-minute package
// budget, or machineload.TestTimeoutMaxFactor times that when the load passes
// one runnable per core as the stage starts
// (TestRunBoundHoldsBothStagesAtTheTimeoutCap).
const preflightRunBound = 4 * time.Hour

// gateTimeout bounds one `make preflight`: its wait at the load gate, the
// whole run it admits and its race stage's wait at the race gate inside that
// run, so land never kills a preflight still waiting its turn or partway
// through its run. A var so a test can shorten it.
var gateTimeout = PreflightBound

// PreflightBound is gateTimeout's value, for a reader outside landing.
const PreflightBound = preflightGateWait + preflightRaceGateWait + preflightRunBound

// PreflightAdmittedBound is the most a drive counts against one `make
// preflight` once the load gate has let it through, its waits for a turn left
// out: the whole run's bound and two hours over it, for what no line tells
// apart.
const PreflightAdmittedBound = preflightRaceGateWait + preflightRunBound

// PreflightLongestWait is the longest any one wait for a turn inside a
// `make preflight` lasts by the limit of what it waits for: the first and the
// narrow gate's --timeout, the most a progressing queue stretches the race
// gate's to, and the check directory's lock (the tests of this package hold
// each to it).
const PreflightLongestWait = preflightGateWait

// gateWaitDelay bounds the wait for the preflight's output once it has exited
// or been killed (procgroup.Bound).
const gateWaitDelay = 10 * time.Second

// Options are one landing's inputs and its seams. A nil seam takes the real
// one: Forge is GH, Git is gitutil.Net (the networked git runner, hooks
// running), Gate runs `make preflight`.
type Options struct {
	// Branch is the branch to land; "" is the checkout's current branch.
	Branch string
	// NoPush and NoEnqueue are --no-push and --no-enqueue.
	NoPush    bool
	NoEnqueue bool
	// IgnoreChecks is --ignore-checks: arm whatever the checks say, naming
	// each passed over (checksBeforeArming).
	IgnoreChecks bool
	// Roots are where land.push and land.enqueue are read: the working
	// directory's repository layer and the machine layer. The landed branch's
	// own checkout is read as a repository layer beside them.
	Roots layered.Roots
	// Forge runs the forge client with args from dir.
	Forge func(dir string, args ...string) (string, error)
	// Git runs one networked git command (a push, a fetch, or the ls-remote
	// that asks origin for its default branch) from dir.
	Git GitFunc
	// Gate runs the preflight in the branch's checkout at dir.
	Gate func(dir string) error
	// GateOutput receives the preflight's output; nil discards it.
	GateOutput io.Writer
	// Sleep pauses between the forge readings that wait for land's own push
	// to show; nil is time.Sleep.
	Sleep func(time.Duration)
	// Now is the clock the enqueue step judges a pull request's dependencies
	// by (depends.go); nil is time.Now.
	Now func() time.Time
	// StopRead reads a person's stop; nil is the read every other verb makes.
	StopRead func() runstop.Reading
	// Announce is the options the announcements before the push are made
	// with (announce.go): its Home "" is Roots.Home, its Embargo nil the
	// check `abcd announce` uses, its ForgeUser nil the forge's user
	// endpoint, asked only when git's identity does not name the sender.
	Announce claim.Options

	// from is the checkout the landing was asked from, resolved: the
	// toplevel git finds from the working directory. The merge gate reads no
	// review receipt or recorded approval when it, or the branch's own
	// checkout, is a drive lane's worktree or lies inside one (fromDriveLane).
	from string
}

// Step is what one step of the landing did.
type Step struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Note    string `json:"note"`
	Command string `json:"command,omitempty"`
}

// Result is the landing's report, filled as far as it got: a refused landing
// returns the steps it completed beside the refusal.
type Result struct {
	Branch   string `json:"branch"`
	Head     string `json:"head"`
	Checkout string `json:"checkout"`
	Default  string `json:"default_branch"`
	Push     Switch `json:"push"`
	Enqueue  Switch `json:"enqueue"`
	PR       int    `json:"pull_request,omitempty"`
	PRURL    string `json:"pull_request_url,omitempty"`
	// Pushed is the commit the push step sent, the head the gate checked.
	Pushed string `json:"pushed,omitempty"`
	// Landed is set when the head was already on the default branch, or the
	// forge lists PR as merged at it.
	Landed bool `json:"landed,omitempty"`
	// PassedOver is what --ignore-checks armed past, each check by name.
	PassedOver []string `json:"checks_passed_over,omitempty"`
	Steps      []Step   `json:"steps"`
	// Notices are lines the landing shows beside its steps, whatever its
	// outcome: each release dated ahead that the release hold did not count.
	Notices []string `json:"notices,omitempty"`
}

func (r *Result) add(name, status, note, command string) {
	r.Steps = append(r.Steps, Step{Name: name, Status: status, Note: clean(note), Command: clean(command)})
}

// clean drops any credential from a URL in text git or the forge client
// supplied (a remote URL carrying a token), before land reports it.
func clean(s string) string { return gitutil.ScrubURLCredentials(s) }

// Refusal is a landing refused: Reason says why, Fix what settles it. Held
// marks a landing a release being cut holds (releaseHold) or a person's stop
// holds (stopHold): contention, which the surface exits 3 on, as every verb that
// backs off does.
type Refusal struct {
	Reason string
	Fix    string
	Held   bool
}

func (r *Refusal) Error() string {
	if r.Fix == "" {
		return r.Reason
	}
	return r.Reason + "; " + r.Fix
}

func refuse(reason, fix string) error { return &Refusal{Reason: clean(reason), Fix: clean(fix)} }

func (o Options) withDefaults() Options {
	if o.Forge == nil {
		o.Forge = GH
	}
	if o.Git == nil {
		o.Git = gitutil.Net
	}
	if o.GateOutput == nil {
		o.GateOutput = io.Discard
	}
	if o.Sleep == nil {
		o.Sleep = time.Sleep
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Gate == nil {
		o.Gate = makePreflight(o.GateOutput)
	}
	if o.StopRead == nil {
		o.StopRead = readStop
	}
	return o
}

// Land lands the branch from the checkout at cwd.
func Land(cwd string, o Options) (Result, error) {
	o = o.withDefaults()
	var res Result
	root, err := gitutil.Toplevel(cwd)
	if err != nil {
		return res, refuse("the working directory is not inside a git checkout", "run abcd land from the branch's checkout")
	}
	dir, branch, err := resolveBranch(root, o.Branch)
	if err != nil {
		return res, err
	}
	if claim.FolderClash(branch) || claim.BelowRecord(branch) {
		return res, refuse(claim.FolderClashReason, "rename the branch (git branch -m <new-name>), then run abcd land again")
	}
	o.from = fsutil.RealExistingPath(root)
	res.Branch, res.Checkout = branch, fsutil.RedactHome(dir)
	// The default as this checkout last fetched it is only a first reading:
	// origin/HEAD can be stale or missing, so checkOrigin asks the forge and
	// origin, and their agreed answer replaces it.
	local := trackedDefault(dir)
	res.Default = local
	head, err := headOf(dir)
	if err != nil {
		return res, err
	}
	res.Head = head
	if dirty, err := dirtyTree(dir); err != nil {
		return res, err
	} else if dirty {
		return res, refuse(fsutil.RedactHome(dir)+" holds uncommitted changes (staged, unstaged or untracked), and the preflight vouches only for a clean tree",
			"commit or remove them, then run abcd land again; nothing was pushed")
	}
	if res.Push, res.Enqueue, err = readSwitches(o.Roots, branchRepoRoot(o.Roots, dir), o.NoPush, o.NoEnqueue); err != nil {
		return res, refuse("the land configuration cannot be read: "+fsutil.RedactHome(err.Error()), "correct the file it names; nothing was pushed")
	}

	if !res.Push.On && !res.Enqueue.On {
		// Neither the forge nor origin is asked, so no default is claimed.
		res.Default = ""
		res.add("gate", StatusSkipped, "land.push and land.enqueue are both off, so nothing would land: the preflight did not run", "")
		addPushOff(&res)
		res.add("enqueue", StatusOff, res.Enqueue.offText()+": nothing was armed or queued", "")
		return res, nil
	}
	if err := stopHold(&res, o); err != nil {
		return res, err
	}
	origin, def, err := checkOrigin(o, dir, branch)
	if err != nil {
		return res, err
	}
	res.Default = def
	if local != def {
		settleStaleDefault(&res, dir, local, def)
	}
	tracking, on, err := Landed(o.Git, dir, def, head)
	var fe *FetchError
	switch {
	case errors.As(err, &fe):
		return res, refuse(fsutil.RedactHome(fe.Error()), "settle what git reports, then run abcd land again; nothing was pushed")
	case err != nil:
		return res, fmt.Errorf("placing %s on %s: %w", short(head), tracking, err)
	case on:
		res.Landed = true
		res.add("land", StatusLanded, short(head)+" is already on "+Remote+"/"+def+", so "+branch+" has landed: nothing was gated, pushed or queued"+observed(dir, def), "")
		return res, nil
	}
	// A squash or rebase merge puts another commit on the default branch, so
	// the ancestor check says no: the forge's merged pull request at this head
	// is the proof, and a forge that cannot answer gets no push.
	pr, prURL, err := mergedAt(func(args ...string) (string, error) { return o.Forge(dir, args...) }, branch, def, head)
	var full *MergedListingFullError
	switch {
	case errors.Is(err, ErrNoForgeClient):
		return res, noForgeClient()
	case errors.As(err, &full):
		return res, refuse(full.Error()+", so land cannot prove a push would not recreate merged work",
			"if "+branch+" has not merged, push it yourself (git push "+Remote+" "+shellQuote("refs/heads/"+branch+":refs/heads/"+branch)+") or land it under a less common name; nothing was gated or pushed")
	case err != nil:
		return res, refuse("the forge client could not say whether a pull request for "+branch+" already merged at "+short(head)+" (a squash or rebase merge leaves it off "+Remote+"/"+def+"), so land cannot prove a push would not recreate merged work: "+forgeWhy(err),
			"settle what the forge client reports (gh auth status), then run abcd land again; nothing was gated or pushed")
	case pr > 0:
		res.Landed, res.PR, res.PRURL = true, pr, prURL
		res.add("land", StatusLanded, fmt.Sprintf("pull request #%d merged %s into %s (by a squash or rebase, so the commit itself is not on %s/%s), so %s has landed: nothing was gated, pushed or queued", pr, short(head), def, Remote, def, branch)+observed(dir, def), "")
		return res, nil
	}
	// A head that no longer merges cleanly into the default branch as just
	// fetched is refused before the gate and the push (mergecheck.go): the
	// queue would never take it. A merge git cannot compute is no verdict, so
	// it is said and the landing goes on.
	if paths, err := mergeConflicts(dir, tracking, head); err != nil {
		res.Notices = append(res.Notices, "the merge check could not merge "+short(head)+" into "+Remote+"/"+def+", so it was skipped: "+fsutil.RedactHome(clean(err.Error())))
	} else if len(paths) > 0 {
		return res, refuse(ConflictText(def, head, paths), ConflictFix(def)+"; nothing was gated or pushed")
	}
	// In auto, a head the merge gate would leave unarmed for want of a review
	// receipt is refused here, before the preflight runs and before anything
	// is announced or pushed (reviewfirst.go).
	if err := reviewBeforePush(&res, o, dir, tracking); err != nil {
		return res, err
	}
	rcp, err := gate(&res, o, dir, head)
	if err != nil {
		return res, err
	}
	// The preflight is the branch's own and runs with the person's
	// environment: it could rewrite origin's URLs (a pushurl, a pushInsteadOf)
	// after they were checked, so they are read again before the push.
	if err := origin.unchanged(dir); err != nil {
		return res, err
	}
	// The gate has passed, origin's URLs included: the receipt it counted is
	// kept as the landing's report (keepReport, report.go), which never fails
	// the landing.
	keepReport(&res, o.Roots.Home, dir, head, rcp)
	if err := stopHold(&res, o); err != nil {
		return res, err
	}
	// The hold is judged from the checkout land runs in, not the branch's:
	// that is the copy the reservation verbs run here speak for, so a session
	// that reserved the release here lands through its own hold whichever
	// worktree has the branch checked out.
	notice, err := releaseHold(root, o.Roots.Home)
	if notice != "" {
		res.Notices = append(res.Notices, notice)
	}
	if err != nil {
		return res, err
	}
	if err := announceStep(&res, o, root, dir, tracking); err != nil {
		return res, err
	}
	atHead, err := withdrawBeforePush(&res, o, dir, tracking, origin.repo.NameWithOwner)
	if err != nil {
		return res, err
	}
	moved, err := push(&res, o, dir)
	if err != nil {
		return res, err
	}
	var pushedAt time.Time
	if moved {
		pushedAt = now()
	}
	return res, enqueue(&res, o, dir, tracking, origin.repo.NameWithOwner, moved, atHead, pushedAt)
}

// branchRepoRoot is the repository layer's root for the landed branch's own
// checkout at dir, or "" when it is the working directory's own, so its
// .abcd/config.json is read beside the working directory's.
func branchRepoRoot(r layered.Roots, dir string) string {
	b, _ := layered.RootsFor(dir)
	if b.Repo == "" || fsutil.RealExistingPath(b.Repo) == fsutil.RealExistingPath(r.Repo) {
		return ""
	}
	return b.Repo
}

// resolveBranch finds the checkout to land from: the one at root on its
// current branch, or the worktree that has branch checked out. The path it
// returns is resolved (fsutil.RealExistingPath), never the string git lists,
// so the merge gate tells a drive lane's worktree by where the checkout is,
// whatever path names it.
func resolveBranch(root, branch string) (dir, name string, err error) {
	wts, err := gitutil.ListWorktrees(root, gitutil.MaxWorktreeListing)
	if err != nil {
		return "", "", fmt.Errorf("listing the repository's worktrees: %w", err)
	}
	if branch == "" {
		here := fsutil.RealExistingPath(root)
		for _, wt := range wts {
			if wt.Bare || fsutil.RealExistingPath(wt.Path) != here {
				continue
			}
			name, ok := strings.CutPrefix(wt.Branch, "refs/heads/")
			if !ok || name == "" {
				return "", "", refuse("HEAD is detached, so there is no branch to land",
					"check out the branch to land (or name it: abcd land <branch>), then run abcd land again")
			}
			return here, name, nil
		}
		return "", "", refuse("git lists no worktree at this checkout", "run abcd land from the branch's checkout")
	}
	if !gitutil.RefIsSafe(branch) {
		return "", "", refuse("the branch name is not one git takes", "name the branch as git lists it (git branch)")
	}
	if _, err := gitutil.Run(root, "check-ref-format", "refs/heads/"+branch); err != nil {
		return "", "", refuse("the branch name is not one git takes", "name the branch as git lists it (git branch)")
	}
	for _, wt := range wts {
		if !wt.Bare && wt.Branch == "refs/heads/"+branch {
			return fsutil.RealExistingPath(wt.Path), branch, nil
		}
	}
	return "", "", refuse(branch+" is not checked out in any worktree, and the preflight runs in the branch's own checkout",
		"check it out (git switch "+branch+", or git worktree add), then run abcd land again")
}

func headOf(dir string) (string, error) {
	head, err := gitutil.Run(dir, "rev-parse", "--verify", "--quiet", "HEAD^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(head) {
		return "", refuse("the checkout's HEAD cannot be read", "commit the branch's work, then run abcd land again")
	}
	return head, nil
}

// dirtyTree reports whether the checkout at dir holds a staged, unstaged or
// untracked change, read as the person's own git reads it (their ignore files
// included). It leaves uncommitted changes inside a submodule's working tree
// out (gitutil.StatusArgs), while the preflight's receipt counts them as
// git's status reads the repository's settings: where those count them, a
// preflight run on such a tree mints no receipt, so the land is refused at
// the receipt. A change made inside a submodule after the receipt for HEAD
// was minted is seen by neither.
func dirtyTree(dir string) (bool, error) {
	out, err := gitutil.WorkingTreeCommand(dir, gitutil.StatusArgs("--porcelain", "--untracked-files=normal")...).Output()
	if err != nil {
		return false, fmt.Errorf("reading the checkout's status: %w", err)
	}
	return strings.TrimSpace(string(out)) != "", nil
}

// gate is step 4. A receipt found only in a drive lane's worktree does not
// skip the preflight (receiptOutsideLanes), and does not stand in for the
// receipt the preflight run here mints once it passes: that one counts
// outside the lanes, or, run from inside a lane, only in the checkout it ran
// in (ownReceipt). It returns the receipt it counted, which the landing keeps
// as its report once origin's URLs are read again unchanged (Land), never
// before: a landing refused there keeps no report.
func gate(res *Result, o Options, dir, head string) (string, error) {
	rcp, err := receiptOutsideLanes(dir, head)
	if err != nil {
		return "", err
	}
	if rcp != "" {
		res.add("gate", StatusSkipped, "a preflight receipt already names "+short(head)+" ("+fsutil.RedactHome(rcp)+")", "")
		return rcp, nil
	}
	if err := o.Gate(dir); err != nil {
		var r *Refusal
		if errors.As(err, &r) {
			return "", err
		}
		return "", refuse("the preflight did not pass on "+short(head)+": "+fsutil.RedactHome(err.Error()),
			"settle what it reports, then run abcd land again; nothing was pushed")
	}
	now, err := headOf(dir)
	if err != nil {
		return "", err
	}
	if now != head {
		return "", refuse(fmt.Sprintf("HEAD moved from %s to %s while the preflight ran, so its receipt does not vouch for what would be pushed", short(head), short(now)),
			"run abcd land again to gate the new head; nothing was pushed")
	}
	if rcp, err = receiptOutsideLanes(dir, head); err != nil {
		return "", err
	}
	if rcp == "" && insideDriveLane(dir) {
		if rcp, err = ownReceipt(dir, head); err != nil {
			return "", err
		}
	}
	if rcp == "" {
		return "", refuse("the preflight finished but no preflight receipt names "+short(head)+" (it mints one only on a tree that matched HEAD throughout)",
			"keep the tree clean while it runs, then run abcd land again; nothing was pushed")
	}
	res.add("gate", StatusDone, "the preflight passed and its receipt names "+short(head), "")
	return rcp, nil
}

// makePreflight is the real gate: `make preflight` in the branch's checkout,
// run directly (it waits on the machine load waiter itself, so it is never
// wrapped in another), its output to out. A repository whose make file
// declares no preflight target has no gate that mints a receipt, and gets no
// push.
func makePreflight(out io.Writer) func(dir string) error {
	return func(dir string) error {
		if !hasPreflightTarget(dir) {
			return refuse("the repository has no preflight gate that mints a receipt (its make file declares no preflight target), so land pushes nothing",
				"add a preflight target that mints "+ReceiptsRelDir+"/<commit> on a clean tree, or push the branch yourself")
		}
		// The preflight's gates run git in dir. Looked at first: from a held
		// lane no make could be judged either.
		dir, err := gitutil.HeldLane(dir)
		if err != nil {
			return fmt.Errorf("make preflight was not run: %w", err)
		}
		bin, err := tools.LookPath("make", dir)
		if errors.Is(err, tools.ErrInsideWorkingTree) {
			return refuse("the make PATH finds is never run: "+tools.ErrInsideWorkingTree.Error(),
				"put a make outside the checkout first on PATH, then run abcd land again; nothing was pushed")
		}
		if err != nil {
			return refuse("make is not installed, and the preflight runs through it", "install make, then run abcd land again; nothing was pushed")
		}
		// The preflight leads its own process group, so the bound, or an
		// interrupt at the terminal (which a group of its own does not
		// receive), stops every process it started, not make alone.
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		ctx, cancel := context.WithTimeout(ctx, gateTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, "preflight")
		cmd.Dir = dir
		cmd.Env = gitutil.ScrubbedEnv()
		cmd.Stdout, cmd.Stderr = out, out
		procgroup.Bound(cmd, gateWaitDelay)
		if err := cmd.Run(); err != nil {
			if ctx.Err() != nil {
				return fmt.Errorf("make preflight was stopped (%v), and its process group with it", context.Cause(ctx))
			}
			return fmt.Errorf("make preflight: %v", err)
		}
		return nil
	}
}

// preflightTargetRe is a make rule line naming the preflight target.
var preflightTargetRe = regexp.MustCompile(`(?m)^preflight[ \t]*:([^=]|$)`)

// hasPreflightTarget reports whether the make file make reads in dir (the
// first of GNUmakefile, makefile, Makefile) declares a preflight target.
func hasPreflightTarget(dir string) bool {
	for _, name := range []string{"GNUmakefile", "makefile", "Makefile"} {
		raw, err := fsutil.ReadGuarded(filepath.Join(dir, name), 1<<20)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			// A make file that cannot be read safely (a symlink, a device, one
			// past the cap) is no gate land can vouch for.
			return false
		}
		return preflightTargetRe.Match(raw)
	}
	return false
}

// forgeRepo is the forge client's view of the repository.
type forgeRepo struct {
	NameWithOwner    string `json:"nameWithOwner"`
	URL              string `json:"url"`
	SSHURL           string `json:"sshUrl"`
	DefaultBranchRef struct {
		Name string `json:"name"`
	} `json:"defaultBranchRef"`
}

// trackedDefault is origin's default branch as this checkout last fetched it
// (gitutil.DefaultRef: origin/HEAD's target, or a conventional name on the
// remote), or "" when none names a remote-tracking branch of origin.
func trackedDefault(dir string) string {
	def, ok := strings.CutPrefix(gitutil.DefaultRef(dir), "refs/remotes/"+Remote+"/")
	if !ok || def == "HEAD" {
		return ""
	}
	return def
}

// settleStaleDefault is the landing going on past a stale or missing local
// default (local, "" when nothing names one) with def, the default the forge
// and origin agree on, and saying loudly that origin was asked. It fetches
// nothing: the landed check that follows fetches origin's def into
// refs/remotes/origin/<def> whatever was tracked before. It never writes
// origin/HEAD: that ref is the person's, and every worktree of the repository
// shares it.
func settleStaleDefault(res *Result, dir, local, def string) {
	was := "is missing here"
	if local != "" {
		if originHEADSet(dir) {
			was = "here is stale (it resolves to " + local + ")"
		} else {
			was = "is missing here (the guess from a conventional name was " + local + ")"
		}
	}
	res.add("origin", StatusDone, Remote+"/HEAD "+was+", so "+Remote+" was asked: its default branch is "+def+", as the forge's is; "+Remote+"/HEAD was left as it is", "")
}

// originHEADSet reports whether the checkout names origin's default with a
// symbolic origin/HEAD, as opposed to the conventional-name guess
// trackedDefault falls back to when it is unset.
func originHEADSet(dir string) bool {
	_, err := gitutil.Run(dir, "symbolic-ref", "--quiet", "refs/remotes/"+Remote+"/HEAD")
	return err == nil
}

// checkOrigin refuses unless every fetch and push URL of origin is the
// repository the forge client resolves here, so the push and the pull request
// land in the same place, and unless the forge's default branch is the one
// origin itself names (git ls-remote --symref) and is not branch. It returns
// that agreed default. The checkout's own origin/HEAD is never consulted: it
// can be stale (the default renamed after the clone) or missing, and the forge
// and origin are the authorities on which branch land must never push. A
// forge and an origin that disagree are two authorities on one repository at
// odds (the forge client resolving another repository, say), and are refused.
func checkOrigin(o Options, dir, branch string) (originURLs, string, error) {
	out, err := o.Forge(dir, "repo", "view", "--json", "nameWithOwner,url,sshUrl,defaultBranchRef")
	if err != nil {
		if errors.Is(err, ErrNoForgeClient) {
			return originURLs{}, "", noForgeClient()
		}
		return originURLs{}, "", refuse("the forge client could not say which repository origin is and which branch is its default, so land cannot prove the push is safe: "+forgeWhy(err),
			"settle what the forge client reports (gh auth status), then run abcd land again; nothing was gated or pushed")
	}
	var repo forgeRepo
	if json.Unmarshal([]byte(out), &repo) != nil {
		return originURLs{}, "", refuse("the forge client's view of the repository does not parse", "check the forge client (gh --version), then run abcd land again; nothing was pushed")
	}
	keys := forgerepo.Keys(repo.URL, repo.SSHURL)
	urls, err := readOriginURLs(dir, repo, keys)
	if err != nil {
		return originURLs{}, "", err
	}
	fdef := repo.DefaultBranchRef.Name
	switch {
	case fdef == "":
		return urls, "", refuse("the forge client reports no default branch for the repository, so land cannot prove "+branch+" is not it",
			"check the forge client (gh repo view), then run abcd land again; nothing was gated or pushed")
	case fdef == branch:
		return urls, "", refuse(branch+" is the forge's default branch, and land never pushes the default branch",
			"land a branch of your own and merge it through a pull request; nothing was gated or pushed")
	}
	odef, err := gitutil.RemoteHeadBranch(o.Git, dir, Remote)
	switch {
	case err != nil:
		return urls, "", refuse("land asked "+Remote+" which branch is its default (git ls-remote --symref "+Remote+" HEAD) and got no answer it can trust, so it cannot prove "+branch+" is not the default: "+fsutil.RedactHome(err.Error()),
			"settle what git reports, then run abcd land again; nothing was gated or pushed")
	case odef != fdef:
		return urls, "", refuse("the forge's default branch is "+fdef+", but "+Remote+" names "+odef+" as its default (git ls-remote --symref "+Remote+" HEAD): two authorities on one repository disagree (the forge client may resolve another repository), so land cannot tell which branch is the default",
			"settle which is right (gh repo view; git ls-remote --symref "+Remote+" HEAD), then run abcd land again; nothing was gated or pushed")
	}
	return urls, fdef, nil
}

// originURLs are origin's fetch and push URLs as checked against the forge's
// repository, insteadOf and pushInsteadOf rewrites applied.
type originURLs struct {
	repo        forgeRepo
	keys        map[string]bool
	fetch, push []string
}

// readOriginURLs reads origin's every fetch and push URL locally (git applies
// the person's insteadOf and pushInsteadOf rules) and refuses unless each is
// the forge's repository, one of keys.
func readOriginURLs(dir string, repo forgeRepo, keys map[string]bool) (originURLs, error) {
	got := originURLs{repo: repo, keys: keys}
	for _, push := range []bool{false, true} {
		args := []string{"remote", "get-url", "--all"}
		what := "fetch URL"
		if push {
			args, what = append(args, "--push"), "push URL"
		}
		out, err := gitutil.LocalGit(dir, append(args, Remote)...)
		urls := strings.Fields(out)
		if err != nil || len(urls) == 0 {
			return got, refuse("the repository has no remote named "+Remote+", the one remote land pushes to", "add it, then run abcd land again; nothing was pushed")
		}
		if push {
			got.push = urls
		} else {
			got.fetch = urls
		}
		if u, k, found := forgerepo.Stranger(urls, keys); found {
			return got, otherOrigin(u, k, what, push, repo, keys)
		}
	}
	return got, nil
}

// unchanged reads origin's URLs again, against the forge's repository as
// checked before, and refuses when any differs from what was checked.
func (v originURLs) unchanged(dir string) error {
	now, err := readOriginURLs(dir, v.repo, v.keys)
	if err == nil && slices.Equal(now.fetch, v.fetch) && slices.Equal(now.push, v.push) {
		return nil
	}
	why := "they no longer match what was checked"
	if r := (*Refusal)(nil); errors.As(err, &r) {
		why = r.Reason
	}
	return refuse(Remote+"'s URLs changed while the preflight ran ("+why+"), so land cannot prove the push reaches the forge's repository",
		"check what changed "+Remote+"'s URLs (git remote get-url --all --push "+Remote+"; git config --get-regexp '^url\\.'), then run abcd land again; nothing was pushed")
}

// otherOrigin is the refusal of origin's URL u (key k), which is not the
// forge's repository: an ssh host alias is named as one, with the insteadOf
// rule that maps it in u's own form, and a URL on another real host is said
// to be on another host, with only the set-url that points origin back.
func otherOrigin(u, k, what string, push bool, repo forgeRepo, keys map[string]bool) error {
	setURL := "git remote set-url "
	if push {
		setURL += "--push "
	}
	setURL += Remote + " " + shellQuote(repo.SSHURL)
	alias, real := sshAlias(u, k, keys)
	switch {
	case alias != "" && looksLikeSSHAlias(alias):
		from, to := sshPrefixes(u, real)
		return refuse(fmt.Sprintf("%s's %s names the host %s, but the forge's repository is on %s: %s looks like an SSH host alias (a Host entry in ssh config), which land does not resolve, so it cannot prove the push reaches the forge's repository",
			Remote, what, alias, real, alias),
			fmt.Sprintf("point %s at the forge's own host (%s, choosing the key with core.sshCommand), or map the alias for git with an insteadOf rule (git config url.%s.insteadOf %s), then run abcd land again; nothing was pushed",
				Remote, setURL, shellQuote(to), shellQuote(from)))
	case alias != "":
		return refuse(fmt.Sprintf("%s's %s (%s) is on the host %s, but the forge's repository is on %s, a different host", Remote, what, display(k), alias, real),
			fmt.Sprintf("point %s at the forge's repository (%s), or the forge client at %s (gh repo set-default), then run abcd land again; nothing was pushed", Remote, setURL, Remote))
	}
	return refuse(fmt.Sprintf("%s's %s (%s) is not the repository the forge client resolves here (%s)", Remote, what, display(k), display(forgerepo.Key(repo.URL))),
		"point every "+Remote+" URL at the forge's repository, or the forge client at "+Remote+" (gh repo set-default), then run abcd land again; nothing was pushed")
}

// sshAlias reports, for an origin URL u in ssh form (scp-like or ssh://)
// whose key k names a path one of the forge's keys names on another host, the
// host u names and the forge's: the shape of an ssh config host alias.
func sshAlias(u, k string, keys map[string]bool) (alias, real string) {
	scp := !strings.Contains(u, "://") && strings.Contains(u, ":")
	if !scp && !strings.HasPrefix(strings.ToLower(u), "ssh://") {
		return "", ""
	}
	host, path := forgerepo.SplitKey(k)
	if host == "" {
		return "", ""
	}
	for fk := range keys {
		if fh, fp := forgerepo.SplitKey(fk); fp == path && fh != "" && fh != host {
			return host, fh
		}
	}
	return "", ""
}

// sshAliasRe is a host as an ssh config Host alias names it: one label with
// no dot (so no public forge's host, and no IP address), with any port.
var sshAliasRe = regexp.MustCompile(`^[A-Za-z0-9_-]+(:[0-9]+)?$`)

// looksLikeSSHAlias reports whether host (with any port) is clearly an ssh
// config alias rather than a real host: a single label that is not localhost.
func looksLikeSSHAlias(host string) bool {
	name, _, _ := strings.Cut(host, ":")
	return sshAliasRe.MatchString(host) && !strings.EqualFold(name, "localhost")
}

// sshPrefixes are the insteadOf rule's two sides for the ssh URL u, in u's own
// form (scp-like or scheme): from is u's prefix up to its path as written, so
// the rule matches u; to is the same prefix on the host real, with no port,
// and any password dropped. "git@github-work:" maps to "git@github.com:", and
// "ssh://git@github-work:2222/" to "ssh://git@github.com/".
func sshPrefixes(u, real string) (from, to string) {
	if i := strings.Index(u, "://"); i >= 0 {
		scheme, rest := u[:i+3], u[i+3:]
		auth, _, _ := strings.Cut(rest, "/")
		user := ""
		if at := strings.LastIndexByte(auth, '@'); at >= 0 {
			user = auth[:at+1]
		}
		if name, _, hasPass := strings.Cut(user, ":"); hasPass {
			user = name + "@"
		}
		return scheme + auth + "/", scheme + user + real + "/"
	}
	c := strings.Index(u, ":")
	user := ""
	if at := strings.Index(u[:c], "@"); at >= 0 {
		user = u[:at+1]
	}
	if name, _, hasPass := strings.Cut(user, ":"); hasPass {
		user = name + "@"
	}
	return u[:c+1], user + real + ":"
}

func display(k string) string {
	if k == "" {
		return "unreadable"
	}
	return strings.TrimPrefix(k, ":")
}

// noForgeClient is the refusal when the forge client is not installed.
func noForgeClient() error {
	return refuse("the forge client `gh` is not installed, and land reads the repository and its pull request through it",
		"install gh and sign in with your own identity (gh auth login), or turn land.push and land.enqueue off")
}

// forge runs the forge client through the seam, its failures as refusals
// whose reason is the client's text cleaned and bounded (forgeWhy).
func forge(o Options, dir string, args ...string) (string, error) {
	out, err := o.Forge(dir, args...)
	if errors.Is(err, ErrNoForgeClient) {
		return "", noForgeClient()
	}
	if err != nil {
		return "", refuse(forgeWhy(err), "settle what the forge client reports, then run abcd land again")
	}
	return out, nil
}

// pushArgs is the push, plain: no force, no hook skipped, the commit head
// (the one the gate checked) to the branch's name on origin. A sha, not the
// branch's ref, so a branch that moves after the gate cannot change what is
// pushed.
func pushArgs(head, branch string) []string {
	return []string{"push", "--porcelain", Remote, head + ":refs/heads/" + branch}
}

// addPushOff is the push step when land.push is off.
func addPushOff(res *Result) {
	ref := "refs/heads/" + res.Branch
	res.add("push", StatusOff, res.Push.offText()+": nothing was pushed; push it yourself with the command", "git push "+Remote+" "+shellQuote(ref+":"+ref))
}

// maxPushReport bounds how much of a failed push's porcelain report its
// refusal carries.
const maxPushReport = 2048

// push is step 5. moved reports that the push changed the branch on origin.
func push(res *Result, o Options, dir string) (moved bool, err error) {
	if !res.Push.On {
		addPushOff(res)
		return false, nil
	}
	out, err := o.Git(dir, pushArgs(res.Head, res.Branch)...)
	if err != nil {
		reason := "git could not push " + res.Branch + " at " + short(res.Head) + " to " + Remote + ": " + fsutil.RedactHome(err.Error())
		if report := pushReport(out); report != "" {
			reason += "; git reports: " + report
		}
		return false, refuse(reason, "settle what git or the pre-push hook reports, then run abcd land again; land never forces a push or skips a hook")
	}
	res.Pushed = res.Head
	note, moved := "pushed "+res.Branch+" at "+short(res.Head)+" to "+Remote, true
	if strings.Contains(out, "\n=\t") || strings.HasPrefix(out, "=\t") {
		note, moved = Remote+" already held "+res.Branch+" at "+short(res.Head)+"; the push changed nothing", false
	}
	res.add("push", StatusDone, note, "")
	return moved, nil
}

// pushReport is a failed porcelain push's per-ref lines (git's own reasons
// for each rejection), one line, bounded and free of control characters.
func pushReport(out string) string {
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" && l != "Done" && !strings.HasPrefix(l, "To ") {
			lines = append(lines, strings.Join(strings.Fields(l), " "))
		}
	}
	r := termsafe.Sanitize(fsutil.RedactHome(strings.Join(lines, "; ")))
	if len(r) > maxPushReport {
		r = r[:maxPushReport]
	}
	return r
}

// openPR is the branch's open pull request as the forge lists it.
type openPR struct {
	Number            int    `json:"number"`
	URL               string `json:"url"`
	IsCrossRepository bool   `json:"isCrossRepository"`
	HeadRefOid        string `json:"headRefOid"`
	BaseRefName       string `json:"baseRefName"`
}

// prState is what the forge reports of a pull request's way to the merge.
type prState struct {
	// ID is the pull request's node id, the dequeue's handle.
	ID string `json:"id"`
	// State is OPEN, MERGED or CLOSED, "" when the answer has none (unread).
	State            string `json:"state"`
	Mergeable        string `json:"mergeable"`
	MergeStateStatus string `json:"mergeStateStatus"`
	// IsInMergeQueue is nil, and AutoMergeRequest and MergeQueueEntry empty,
	// when the answer has no such field (unread). A null is off for the two
	// object fields only: a null isInMergeQueue leaves it nil, unread.
	IsInMergeQueue    *bool           `json:"isInMergeQueue"`
	MergeQueueEntry   json.RawMessage `json:"mergeQueueEntry"`
	AutoMergeRequest  json.RawMessage `json:"autoMergeRequest"`
	HeadRefOid        string          `json:"headRefOid"`
	ReviewDecision    string          `json:"reviewDecision"`
	StatusCheckRollup *checkRollup    `json:"statusCheckRollup"`
	// viewer is the forge client's own login, from the same answer.
	viewer string
}

// checkRollup is the head commit's checks and statuses as the forge rolls
// them up, each node a check run (name, status, conclusion, completedAt) or a
// commit status (context, state, createdAt), with whether this pull request
// requires it; PageInfo says whether the forge holds more than land read.
type checkRollup struct {
	State    string `json:"state"`
	Contexts struct {
		PageInfo struct {
			HasNextPage bool `json:"hasNextPage"`
		} `json:"pageInfo"`
		Nodes []checkContext `json:"nodes"`
	} `json:"contexts"`
}

// newestRequiredPass is when the last of the required checks that have passed
// passed: a check run's completedAt, a commit status's createdAt (a status is
// created in its state, so a passing one's createdAt is when it passed).
// false when no passing required check gives a time that parses.
func (r *checkRollup) newestRequiredPass() (time.Time, bool) {
	var newest time.Time
	for _, c := range r.Contexts.Nodes {
		if l := readCheck(c); !l.required || l.kind != checkPassed {
			continue
		}
		// A check run has completedAt, a commit status createdAt.
		at := c.CompletedAt
		if c.Context != "" || c.State != "" {
			at = c.CreatedAt
		}
		if t, err := time.Parse(time.RFC3339, at); err == nil && t.After(newest) {
			newest = t
		}
	}
	return newest, !newest.IsZero()
}

// pendingRequiredListed reports whether a required check land read has not
// finished: a check run not completed, or a commit status pending or expected.
func (r *checkRollup) pendingRequiredListed() bool {
	return slices.ContainsFunc(r.Contexts.Nodes, func(c checkContext) bool {
		l := readCheck(c)
		return l.required && l.kind != checkPassed && l.kind != checkFailed
	})
}

type checkContext struct {
	// DatabaseID and CheckSuite are read by ChecksQuery alone.
	DatabaseID int64 `json:"databaseId"`
	CheckSuite *struct {
		DatabaseID  int64        `json:"databaseId"`
		WorkflowRun *workflowRef `json:"workflowRun"`
	} `json:"checkSuite"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	Conclusion  string `json:"conclusion"`
	Context     string `json:"context"`
	State       string `json:"state"`
	IsRequired  bool   `json:"isRequired"`
	CompletedAt string `json:"completedAt"`
	CreatedAt   string `json:"createdAt"`
}

// passingConclusions are the check-run conclusions a required check passes
// with (the forge counts a skipped required check as passed).
var passingConclusions = map[string]bool{"SUCCESS": true, "NEUTRAL": true, "SKIPPED": true}

// maxCheckName bounds one check's name in a report.
const maxCheckName = 80

// heldChecks are the required checks that have not passed, each named as
// the forge names it (sanitised and bounded) with its state, in the forge's
// order.
func (s prState) heldChecks() []string {
	if s.StatusCheckRollup == nil {
		return nil
	}
	var held []string
	for _, c := range s.StatusCheckRollup.Contexts.Nodes {
		if l := readCheck(c); l.required && l.kind != checkPassed {
			held = append(held, l.label())
		}
	}
	return held
}

func (s prState) armed() bool { return rawSet(s.AutoMergeRequest) }

// rawSet reports whether a field the forge answered is there and not null.
func rawSet(raw json.RawMessage) bool {
	t := strings.TrimSpace(string(raw))
	return t != "" && t != "null"
}

// queued reports whether the forge shows the pull request in the merge queue:
// its flag, or a queue entry whatever the flag says.
func (s prState) queued() bool {
	return s.IsInMergeQueue != nil && *s.IsInMergeQueue || rawSet(s.MergeQueueEntry)
}

// queueEntry is the forge's merge queue entry for a pull request.
type queueEntry struct {
	Enqueuer *struct {
		Login string `json:"login"`
	} `json:"enqueuer"`
}

// enqueuer is the login the forge says queued the pull request, "" when it
// names none.
func (s prState) enqueuer() string {
	var e queueEntry
	if json.Unmarshal(s.MergeQueueEntry, &e) != nil || e.Enqueuer == nil {
		return ""
	}
	return e.Enqueuer.Login
}

// ownQueue reports whether the forge says the account the forge client signs
// in as queued the pull request.
func (s prState) ownQueue() bool {
	return s.queued() && s.viewer != "" && strings.EqualFold(s.enqueuer(), s.viewer)
}

// unread names the first field the dependency check and its withdrawal read
// that the answer lacks, or that does not parse, "" when the answer is whole:
// autoMergeRequest, isInMergeQueue and mergeQueueEntry always (null is off
// for the two object fields, and a null isInMergeQueue is unread),
// the viewer's login where the pull request is armed or queued, the node id
// where it is queued, and the pull request's state.
func (s prState) unread() string {
	var a autoMerge
	var e queueEntry
	switch {
	case len(s.AutoMergeRequest) == 0 || json.Unmarshal(s.AutoMergeRequest, &a) != nil:
		return "autoMergeRequest"
	case s.IsInMergeQueue == nil:
		return "isInMergeQueue"
	case len(s.MergeQueueEntry) == 0 || json.Unmarshal(s.MergeQueueEntry, &e) != nil:
		return "mergeQueueEntry"
	case (s.armed() || s.queued()) && s.viewer == "":
		return "viewer login"
	case s.queued() && s.ID == "":
		return "id"
	case s.State == "":
		return "state"
	}
	return ""
}

// autoMerge is the forge's arming of a pull request.
type autoMerge struct {
	MergeMethod string `json:"mergeMethod"`
	EnabledAt   string `json:"enabledAt"`
	EnabledBy   *struct {
		Login string `json:"login"`
	} `json:"enabledBy"`
}

func (s prState) autoMerge() autoMerge {
	var a autoMerge
	_ = json.Unmarshal(s.AutoMergeRequest, &a)
	return a
}

// ownArming reports whether the forge says the account the forge client
// signs in as made the arming. The forge cannot tell land's arming from the
// person's own, so either counts as land's.
func (s prState) ownArming() bool {
	a := s.autoMerge()
	return s.armed() && s.viewer != "" && a.EnabledBy != nil && strings.EqualFold(a.EnabledBy.Login, s.viewer)
}

// armedFor is how long the arming has been in place (armed), by the forge's
// enabledAt, and how long it has sat armed with every required check
// passed: from the later of enabledAt and the newest passing required check's
// time (newestRequiredPass), so checks that take 25 minutes leave a re-run at
// arming+31 six minutes into the grace. false when the forge gives no arming
// time that parses.
//
// Both compare the forge's clock with the local one, and land makes no forge
// call to read the forge's: a local clock running fast shortens the grace by
// its lead, and one running slow lengthens it. A forge time later than the
// local clock counts as no time elapsed, so land never toggles an arming whose
// enabledAt, or whose last check's time, is in the future.
func (s prState) armedFor() (armed, clean time.Duration, ok bool) {
	if !s.armed() {
		return 0, 0, false
	}
	t, err := time.Parse(time.RFC3339, s.autoMerge().EnabledAt)
	if err != nil {
		return 0, 0, false
	}
	start := t
	if s.StatusCheckRollup != nil {
		if p, ok := s.StatusCheckRollup.newestRequiredPass(); ok && p.After(start) {
			start = p
		}
	}
	return max(now().Sub(t), 0), max(now().Sub(start), 0), true
}

// maxListedPRs bounds the forge's listing of a branch's open pull requests:
// a fork's pull requests from a branch of the same name are listed too.
const maxListedPRs = 20

// PRStateQuery is the forge's GraphQL query for a pull request's way to the
// merge: `gh pr view --json` has no merge-queue field (gh 2.100.0 refuses
// isInMergeQueue), so the state is read through the forge's API instead.
//
// It also reads the pull request's state (whether the forge merged it), its
// node id (what the dequeue takes), the
// viewer's login (whose arming is land's own), who queued it, the review
// decision, when and by whom the arming was made, and the head's checks with
// whether this pull request requires each (isRequired takes the pull
// request's number; with neither it nor an id the forge refuses the field).
// Every field is pinned in ghcontract, and testdata/ holds the forge's
// answers to this query.
//
// The checks are read a page at the forge's maximum (it refuses first:101,
// "exceeds the `first` limit of 100 records"), with whether more follow, and
// each with the time it finished (completedAt; a status's createdAt), which
// times the toggle's grace.
const PRStateQuery = `query($o:String!,$r:String!,$n:Int!){viewer{login} repository(owner:$o,name:$r){pullRequest(number:$n){id state isInMergeQueue mergeQueueEntry{state position enqueuer{login}} autoMergeRequest{mergeMethod enabledAt enabledBy{login}} reviewDecision mergeStateStatus mergeable headRefOid statusCheckRollup{state contexts(first:100){pageInfo{hasNextPage} nodes{... on CheckRun{name status conclusion completedAt isRequired(pullRequestNumber:$n)} ... on StatusContext{context state createdAt isRequired(pullRequestNumber:$n)}}}}}}}`

// prStateArgs are the forge client's arguments for PRStateQuery on pull
// request n of the repository owner/name. The owner and the name go as raw
// strings (-f), never read as a file or a number; n as a number (-F).
func prStateArgs(owner, name, n string) []string {
	return []string{"api", "graphql", "-f", "query=" + PRStateQuery, "-f", "o=" + owner, "-f", "r=" + name, "-F", "n=" + n}
}

// prStateAnswer is the forge's answer to PRStateQuery. An answer may carry
// errors beside its data (a field the token may not read comes back null),
// and gh exits 0 on some of them, so Errors is read, never left to gh.
type prStateAnswer struct {
	Data struct {
		Viewer *struct {
			Login string `json:"login"`
		} `json:"viewer"`
		Repository *struct {
			PullRequest *prState `json:"pullRequest"`
		} `json:"repository"`
	} `json:"data"`
	Errors []json.RawMessage `json:"errors"`
}

// maxForgeErrorText bounds how much of the forge's error messages a refusal
// carries.
const maxForgeErrorText = 512

// errorText is the forge's messages in an answer's errors, sanitised and
// bounded; an error with no message is shown as its raw JSON.
func (a prStateAnswer) errorText() string { return forgeErrorText(a.Errors) }

// forgeErrorText is the messages in a GraphQL answer's errors, sanitised and
// bounded; an error with no message is shown as its raw JSON.
func forgeErrorText(errs []json.RawMessage) string {
	var msgs []string
	for _, raw := range errs {
		var e struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(raw, &e) != nil || strings.TrimSpace(e.Message) == "" {
			msgs = append(msgs, string(raw))
			continue
		}
		msgs = append(msgs, e.Message)
	}
	return boundForgeText(termsafe.Sanitize(fsutil.RedactHome(gitutil.ScrubURLCredentials(strings.Join(msgs, "; ")))))
}

// forgeCutMark ends a forge text boundForgeText cut, so a reader can tell
// the forge said more.
const forgeCutMark = " [cut]"

// boundForgeText is t cut to at most maxForgeErrorText bytes, forgeCutMark
// included, at a character's start, so a character that crosses the cut is
// dropped whole; a text within the bound is left as it is.
func boundForgeText(t string) string {
	if len(t) <= maxForgeErrorText {
		return t
	}
	i := maxForgeErrorText - len(forgeCutMark)
	for i > 0 && !utf8.RuneStart(t[i]) {
		i--
	}
	return t[:i] + forgeCutMark
}

// openPRArgs is the listing of branch's open pull requests: the one forge
// read the wait for land's own push repeats.
func openPRArgs(branch string) []string {
	return []string{"pr", "list", "--head=" + branch, "--state=open",
		"--json=number,url,isCrossRepository,headRefOid,baseRefName", fmt.Sprintf("--limit=%d", maxListedPRs)}
}

// The wait for the forge to show land's own push. Two real runs
// (iss-2610151855227496, 2026-10-15 and 2026-10-16) read pull request #1020
// at the old head right after a push that moved it, and a re-run 12 and 14
// seconds later saw the new one: a reading every 2 s finds the head within a
// beat of the forge, and 30 s, over twice the slower of the two, bounds the wait
// at sixteen listings at most.
const (
	headWaitInterval = 2 * time.Second
	headWaitCap      = 30 * time.Second
)

// listOwnPR lists branch's one open pull request from this repository. ok is
// false with a nil error when there is none, and the stop is reported, with the
// body composed from the commits tracking..HEAD (createStop).
func listOwnPR(res *Result, o Options, dir, tracking string) (openPR, bool, error) {
	out, err := forge(o, dir, openPRArgs(res.Branch)...)
	if err != nil {
		return openPR{}, false, err
	}
	var listed []openPR
	if json.Unmarshal([]byte(out), &listed) != nil {
		return openPR{}, false, refuse("the forge's listing of "+res.Branch+"'s pull requests does not parse", "check the forge client (gh --version), then run abcd land again")
	}
	// A fork's pull request from a branch of the same name is not this
	// branch's: it is set aside, and refused only when it is all there is.
	var prs []openPR
	for _, pr := range listed {
		if !pr.IsCrossRepository {
			prs = append(prs, pr)
		}
	}
	switch {
	case len(prs) == 0 && len(listed) > 0:
		return openPR{}, false, refuse("pull request #"+fmt.Sprint(listed[0].Number)+" for "+res.Branch+" comes from another repository (a fork), and land arms only a pull request from this repository's own branch",
			"merge it by hand on the forge, or open one from this repository's branch, then run abcd land again")
	case len(prs) == 0:
		createStop(res, dir, tracking)
		return openPR{}, false, nil
	case len(prs) > 1:
		return openPR{}, false, refuse("the forge lists more than one open pull request for "+res.Branch+" from this repository", "close all but one, then run abcd land again")
	}
	return prs[0], true, nil
}

// enqueue is step 6. tracking is origin's default branch as just fetched;
// nameWithOwner is the repository as the forge client resolved it when origin
// was checked, the one the pull request's state is asked of. atHead says an
// arming is already at the local head, which land left as it is, and pushedAt
// is when land's push moved the branch, zero when it moved nothing.
func enqueue(res *Result, o Options, dir, tracking, nameWithOwner string, moved, atHead bool, pushedAt time.Time) error {
	if !res.Enqueue.On {
		res.add("enqueue", StatusOff, res.Enqueue.offText()+": nothing was armed or queued", "")
		return nil
	}
	pr, ok, err := listOwnPR(res, o, dir, tracking)
	if err != nil || !ok {
		return err
	}
	// Right after land's own push moves the remote head, the forge can still
	// report the old one: the listing alone is read again, a bounded number of
	// times, until it shows the pushed commit. A push that changed nothing
	// gives the forge nothing new to show, so it is not waited for.
	var waited time.Duration
	for moved && pr.HeadRefOid != res.Head && waited < headWaitCap {
		o.Sleep(headWaitInterval)
		waited += headWaitInterval
		if pr, ok, err = listOwnPR(res, o, dir, tracking); err != nil || !ok {
			return err
		}
	}
	if pr.Number <= 0 {
		return refuse("the forge lists a pull request for "+res.Branch+" with no number", "check the forge client, then run abcd land again")
	}
	res.PR, res.PRURL = pr.Number, pr.URL
	n := fmt.Sprint(pr.Number)
	if pr.HeadRefOid != res.Head {
		note := fmt.Sprintf("pull request #%s's head on the forge is %s, not %s's head %s, so nothing was armed: if the forge's head is newer, pull it into the branch and run abcd land again, which gates it; if it is older, wait for the forge to see the push, then run abcd land again",
			n, short(pr.HeadRefOid), res.Branch, short(res.Head))
		if waited > 0 {
			note += fmt.Sprintf(" (land waited %d s after its push for the forge to show it)", int(waited/time.Second))
		}
		res.add("enqueue", StatusStopped, note, "")
		return nil
	}
	if pr.BaseRefName != res.Default {
		res.add("enqueue", StatusLeft, "pull request #"+n+" merges into "+pr.BaseRefName+", not the default branch "+res.Default+", whose ruleset land reads; its merge is left to a person", "")
		return nil
	}
	// The rule is read at the default branch's tip as just fetched: out of
	// the branch's reach as the merge base is, and fresher.
	tip, err := gitutil.Run(dir, "rev-parse", "--verify", "--quiet", tracking+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(tip) {
		return refuse(Remote+"/"+res.Default+" cannot be read after the fetch, so the merge rule cannot be read", "fetch it (git fetch "+Remote+"), then run abcd land again")
	}
	rule, err := ReadMergeRule(dir, tip, res.Default, Remote+"/"+res.Default)
	var me *MirrorError
	switch {
	case errors.As(err, &me):
		return refuse(me.Reason, me.Fix+", then run abcd land again")
	case err != nil:
		return err
	}
	owner, name, ok := splitRepo(nameWithOwner)
	if !ok {
		return refuse("the forge client names the repository "+strconv.Quote(nameWithOwner)+", not owner/name, so land cannot ask the forge for pull request #"+n+"'s state, and nothing was armed",
			"check the forge client (gh repo view), then run abcd land again")
	}
	// viewAs reads the pull request's state; left is what an answer with
	// errors says became of the arming. view is the step's own read.
	viewAs := func(left string) (prState, error) {
		out, err := forge(o, dir, prStateArgs(owner, name, n)...)
		if err != nil {
			return prState{}, err
		}
		var a prStateAnswer
		if json.Unmarshal([]byte(out), &a) != nil {
			return prState{}, refuse("the forge's view of pull request #"+n+" does not parse", "check the forge client, then run abcd land again")
		}
		if len(a.Errors) > 0 {
			return prState{}, refuse("the forge answered the query for pull request #"+n+"'s state with errors"+left+": "+a.errorText(),
				"settle what the forge reports (gh pr view "+n+"), then run abcd land again")
		}
		if a.Data.Repository == nil || a.Data.Repository.PullRequest == nil {
			return prState{}, refuse("the forge reports no pull request #"+n+" in "+nameWithOwner, "check the forge client (gh pr view "+n+"), then run abcd land again")
		}
		st := *a.Data.Repository.PullRequest
		if a.Data.Viewer != nil {
			st.viewer = a.Data.Viewer.Login
		}
		return st, nil
	}
	view := func() (prState, error) { return viewAs(", so nothing was armed") }
	// viewAfter is view once land has asked for an arming, when no answer
	// can say that none was made.
	viewAfter := func() (prState, error) { return viewAs("") }
	// withdraw is withdrawOwn from the state s that land read, each read after
	// it an answer with errors that says nothing of an arming.
	withdraw := func(s prState) func() (string, error) {
		return func() (string, error) {
			return withdrawOwn(o, dir, n, s, func() (prState, error) { return viewAs("") })
		}
	}
	// ownChecked is the dependency check, with its withdrawal, for this
	// account's arming at the gated head that a return before the check would
	// leave in place: held or an error stops the step, the check's outcome
	// standing for the return's.
	ownChecked := func(s prState) (bool, error) {
		if s.queued() || !s.ownArming() || s.HeadRefOid != res.Head {
			return false, nil
		}
		held, err := dependsHold(res, o, dir, owner, name, pr.Number, withdraw(s))
		return held || err != nil, err
	}
	// atHeadChecked reads the state for ownChecked where the push step left an
	// arming at the local head (atHead). A state land cannot read whole stops
	// nothing: unread says why, and the return says the arming is left as it is
	// with its dependencies unread.
	atHeadChecked := func() (stop bool, unread string, err error) {
		if !atHead {
			return false, "", nil
		}
		s, err := viewAs("")
		var r *Refusal
		switch {
		case errors.As(err, &r):
			// A refusal from the read is land's own, its forge text already
			// cleaned and bounded where land read it (forge, forgeErrorText),
			// so it is cleaned again and not cut a second time.
			return false, termsafe.Sanitize(r.Reason), nil
		case err != nil:
			return false, forgeWhy(err), nil
		}
		if why := s.unread(); why != "" {
			return false, "the forge's answer for pull request #" + n + "'s state gives no " + why, nil
		}
		stop, err = ownChecked(s)
		return stop, "", err
	}
	// leftAtHead is what an early return says of the arming the push step left
	// at the local head.
	leftAtHead := func(unread string) string {
		t := "the arming already at " + short(res.Head) + " is left as it is"
		if unread != "" {
			t += ", its dependencies unread, since " + unread
		}
		return t
	}
	// The merge gate (facilitator.go): the mode as the default branch's tip
	// just fetched and the machine layer declare it, never the branch's own
	// checkout (dcn-2610230058333177), the author's role, the approvals of
	// the head, and in auto a review receipt naming it.
	d, err := DecideMerge(MergeQuery{RepoRoot: dir, From: o.from, Roots: o.Roots, Tip: tip, TipName: Remote + "/" + res.Default, Default: res.Default,
		Rule: rule, RuleRead: true, Repo: nameWithOwner, PR: n, Head: res.Head, Forge: func(args ...string) (string, error) { return o.Forge(dir, args...) }})
	if err == nil {
		// The spot-check's record of the decision, made from the decision
		// alone: a record that cannot be written changes nothing but the
		// reason, which says so.
		if note := recordGate(dir, spotcheck.SiteLand, n, res.Head, d); note != "" {
			d.Why += "; " + note
		}
	}
	if err != nil {
		stop, unread, cerr := atHeadChecked()
		if stop {
			return cerr
		}
		left := ", so nothing was armed"
		if atHead {
			left = ", and " + leftAtHead(unread)
		}
		return refuse(fsutil.RedactHome(err.Error())+" at "+Remote+"/"+res.Default+left, "correct the file it names, then run abcd land again")
	}
	if !d.Arm {
		stop, unread, cerr := atHeadChecked()
		if stop {
			return cerr
		}
		note := "pull request #" + n + ": " + d.Why
		if atHead {
			note += "; " + leftAtHead(unread)
		}
		res.add("enqueue", StatusLeft, note, "")
		return nil
	}
	if err := stopHold(res, o); err != nil {
		return err
	}
	// The arming is pinned to the head land checked: the forge refuses it when
	// the pull request's head is another commit.
	armArgs := []string{"pr", "merge", n, "--auto", d.Method, "--match-head-commit=" + res.Head}
	arm := func() error {
		_, err := forge(o, dir, armArgs...)
		return err
	}
	s, err := view()
	if err != nil {
		return err
	}
	if s.Mergeable == "CONFLICTING" || s.MergeStateStatus == "DIRTY" {
		// This account's arming at the gated head is judged first: the
		// conflict leaves it in place.
		if stop, cerr := ownChecked(s); stop {
			return cerr
		}
		return conflictRefusal(res, n)
	}
	note := "pull request #" + n + ": " + d.Why
	if s.queued() {
		res.add("enqueue", StatusDone, note+reviewText(s)+"; it is already in the merge queue", "")
		return nil
	}
	// This account's arming on a head other than the one land gated may merge
	// a commit land did not check: refused, as after a fresh arming, and before
	// the dependency check, whose wait would hide it.
	if s.ownArming() && s.HeadRefOid != res.Head {
		return refuse(fmt.Sprintf("pull request #%s is armed by this account, but its head on the forge is %s, not %s, the head land gated, so the arming may merge a commit land did not check", n, short(s.HeadRefOid), short(res.Head)),
			"withdraw the arming (gh pr merge "+n+" --disable-auto), bring the branch to the commit you mean to merge (pull the forge's head, or push the gated one), then run abcd land again: land gates and arms only the branch's local head")
	}
	// The dependency check (depends.go), before land arms or toggles anything,
	// on a state read whole: a pull request another account armed is reported
	// below as before. This account's arming already in place comes off on a
	// wait or a refusal (withdrawOwn).
	if why := s.unread(); why != "" {
		// With no viewer login the pull request is armed (a queued one was
		// reported above): land cannot say by whom.
		if why == "viewer login" {
			return refuse("the forge's answer for pull request #"+n+"'s state gives no viewer login, so land cannot say by whom #"+n+" is armed, or judge its dependencies: land arms nothing, and the arming is left as it is",
				"check who armed #"+n+" (gh pr view "+n+"): withdraw it if this account made it (gh pr merge "+n+" --disable-auto), then run abcd land again, which says what holds it")
		}
		return refuse("the forge's answer for pull request #"+n+"'s state gives no "+why+", so land cannot confirm whether it is armed or queued, or judge its dependencies: land arms nothing, and any arming already in place is left as it is",
			unconfirmedFix(n, s))
	}
	switch s.State {
	case prStateOpen:
	case prStateMerged:
		res.add("enqueue", StatusDone, "pull request #"+n+": the forge reports it already merged into "+res.Default+", so nothing was armed", "")
		return nil
	default:
		res.add("enqueue", StatusLeft, "pull request #"+n+": the forge reports it "+strings.ToLower(termsafe.Sanitize(s.State))+", not open, so nothing was armed", "")
		return nil
	}
	if !s.armed() || s.ownArming() {
		var off func() (string, error)
		if s.armed() {
			off = withdraw(s)
		}
		if held, err := dependsHold(res, o, dir, owner, name, pr.Number, off); err != nil || held {
			return err
		}
	}
	// rearm makes the arming again after a toggle: land's own arguments for
	// an arming it makes now, the forge's method for one already made.
	rearm := armArgs
	switch {
	case s.armed() && !s.ownArming():
		// An arming another account made is someone's decision: it is left
		// as it is, never re-armed or toggled, and its queue state reported.
		res.add("enqueue", StatusDone, "pull request #"+n+" is already armed ("+armedMethod(s)+"), an arming another account made (or one the forge does not attribute), which land leaves as it is"+reviewText(s)+"; it is not in the merge queue yet: "+holdText(s, res.Default)+
			cleanAdvice(s, "land leaves an arming it did not make as it is, on this run and every re-run", n, rearmArgs(s, n, res.Head)), "")
		return nil
	case s.armed():
		// This account's arming, land's own from an earlier run (the forge
		// cannot tell land's arming from the person's own): the grace below
		// decides whether it has sat long enough to toggle. Its head is the one
		// land gated: another was refused above.
		note = "pull request #" + n + " is already armed (" + armedMethod(s) + ") by this account"
		rearm = rearmArgs(s, n, res.Head)
	default:
		// A branch carrying another queued or armed pull request's commits
		// (one cut from its branch) is removed by the merge queue as soon as
		// it enters (stacked.go): the arming waits until that one merges.
		// With no queue nothing removes it, and the forge's auto-merge arms.
		if rule.Method != "" {
			on, err := stackedOn(o, dir, tracking, owner, name, res.Default, pr.Number, res.Head)
			if err != nil {
				return err
			}
			if len(on) > 0 {
				res.add("enqueue", StatusStopped, stackedNote(n, res.Branch, res.Default, on), "")
				return nil
			}
		}
		// The checks are looked at before an arming is made, never at one
		// already there (checks.go).
		ok, checked, err := checksBeforeArming(res, o, dir, nameWithOwner, n, strings.Replace(note, armClause(rule, res.Default), "", 1), pushedAt)
		if err != nil || !ok {
			return err
		}
		note += checked
		// An arming command that fails may still have armed or merged, its
		// reply lost, so the state is read once more either way.
		armErr := arm()
		after, readErr := viewAfter()
		if armErr != nil && readErr == nil && after.unread() == "" && after.State == prStateOpen && !after.armed() && !after.queued() {
			if rule.Method == "" {
				// With no queue the arming is the forge's auto-merge, which a
				// repository can leave switched off: said, not retried.
				res.add("enqueue", StatusLeft, "pull request #"+n+": no merge queue gates "+res.Default+", and the forge refused to arm its auto-merge ("+forgeWhy(armErr)+"), so nothing was armed: allow auto-merge in the repository's settings, or merge it yourself", "")
				return nil
			}
			return armErr
		}
		if s, err = confirmView(func() (prState, error) { return after, readErr }, n, res.Head); err != nil {
			return err
		}
	}
	note += reviewText(s)
	// The confirmation (iss-2610090642376032): an armed pull request the
	// forge reports CLEAN can still sit outside the queue, and toggling
	// auto-merge once has queued it where the forge's enqueue call failed. It
	// also queues one by itself, after a wait (round 5), so the toggle waits
	// out toggleGrace, timed from the later of the forge's enabledAt and its
	// last required check's pass (armedFor). Both paths here hold the forge's
	// head at res.Head: confirmView refuses another after a fresh arming, and
	// the re-run path above refuses it.
	if _, clean, ok := s.armedFor(); rule.Method != "" && ok && clean > toggleGrace && s.State == prStateOpen && s.MergeStateStatus == "CLEAN" {
		if _, err := forge(o, dir, "pr", "merge", n, "--disable-auto"); err != nil {
			return err
		}
		if _, err := forge(o, dir, rearm...); err != nil {
			why := err.Error()
			if r := (*Refusal)(nil); errors.As(err, &r) {
				why = r.Reason
			}
			return refuse("pull request #"+n+" is now DISARMED: land withdrew its auto-merge to queue it again and the forge refused the new arming ("+why+")",
				"arm it again yourself with: gh "+strings.Join(shellWords(rearm), " ")+" (or run abcd land again)")
		}
		note += fmt.Sprintf("; its required checks passed %d min ago and it was still CLEAN outside the queue, past the %d-minute grace, so auto-merge was toggled once", int(clean/time.Minute), int(toggleGrace/time.Minute))
		if s, err = confirmView(viewAfter, n, res.Head); err != nil {
			return err
		}
	}
	// The forge client merges at once a pull request that can merge now,
	// even where the repository leaves auto-merge off, so what the forge says
	// now is what is reported, never what was asked for: without an arming,
	// the gate's and an earlier run's words for one come off.
	unarmed := func() string {
		return strings.Replace(strings.Replace(note, armClause(rule, res.Default), "", 1), "is already armed", "was armed", 1)
	}
	neither := func() string {
		return unarmed() + "; the forge reports no merge and no arming for it at present: check with gh pr view " + n
	}
	switch {
	case s.State == prStateMerged:
		note = unarmed() + "; the forge merged it into " + res.Default + " at once"
		if !s.listsRequired() {
			note += "; no check the forge lists is required, so none held the merge"
		}
	case rule.Method == "":
		// No queue to confirm or toggle: the forge merges an armed pull
		// request once its required checks pass.
		switch {
		case s.queued():
			note += "; it waits in a merge queue the ruleset mirror (.abcd/work/rulesets/) does not show for " + res.Default
		case s.armed() && s.State == prStateOpen:
			note += "; the forge merges it once its required checks pass"
		default:
			note = neither()
		}
	case s.queued():
		note += "; it is in the merge queue"
	case s.armed() && s.State == prStateOpen:
		note += "; it is not in the merge queue yet: " + holdText(s, res.Default) + waitText(s, n, rearm)
	default:
		note = neither()
	}
	res.add("enqueue", StatusDone, note, "")
	return nil
}

// conflictRefusal refuses a pull request the forge shows in conflict with the
// default branch.
func conflictRefusal(res *Result, n string) error {
	return refuse("pull request #"+n+" conflicts with "+res.Default+", and a conflicting pull request never enters the queue, so land arms nothing, and any arming already in place is left as it is",
		"merge "+res.Default+" into "+res.Branch+" and settle the conflict, then run abcd land again")
}

// The pull request states the forge reports that land reads.
const (
	prStateOpen   = "OPEN"
	prStateMerged = "MERGED"
)

// listsRequired reports whether a check the answer lists is one this pull
// request requires, or whether more lie past the page read.
func (s prState) listsRequired() bool {
	r := s.StatusCheckRollup
	if r == nil {
		return false
	}
	if r.Contexts.PageInfo.HasNextPage {
		return true
	}
	return slices.ContainsFunc(r.Contexts.Nodes, func(c checkContext) bool { return c.IsRequired })
}

// toggleGrace is how long this account's arming may sit CLEAN outside the
// merge queue (armedFor's clean time) before land toggles it. On 2026-10-15 pull
// request #1018, armed at 12:52:16Z, had its last required check pass at
// 12:59:42Z and was seen CLEAN, armed and unqueued at 12:59:47Z; the forge
// queued it by itself at 13:15:01Z, a 15m14s pickup: a normal wait, which a
// toggle would only have churned. The grace is about twice that.
const toggleGrace = 30 * time.Minute

// now is land's clock, a var so a test can fix it. An arming's age is read
// from the forge's enabledAt against it; land keeps no clock state of its own.
var now = time.Now

// waitText is what the person can do about this account's arming the forge
// reports CLEAN yet outside the merge queue (rearm arms it again): inside
// the grace, wait and run land again after it; past it (land has toggled it
// once on this run) or with no arming time from the forge, wait or toggle it
// by hand. "" for any other state, which the forge settles itself.
func waitText(s prState, n string, rearm []string) string {
	if s.MergeStateStatus != "CLEAN" {
		return ""
	}
	armed, clean, ok := s.armedFor()
	switch {
	case !ok:
		return cleanAdvice(s, "the forge gives no time for this arming, so land does not toggle it", n, rearm)
	case clean <= toggleGrace:
		since := fmt.Sprintf("armed %d min ago", int(armed/time.Minute))
		if clean < armed {
			since += fmt.Sprintf(", its required checks passed %d min ago", int(clean/time.Minute))
		}
		return fmt.Sprintf("; armed; the forge has not queued it yet (%s); run abcd land again after %s if it is still not queued",
			since, ceilMinute(now().Add(toggleGrace-clean)).UTC().Format("15:04 UTC"))
	}
	return cleanAdvice(s, "land toggles an arming once a run", n, rearm)
}

// ceilMinute is t rounded up to the minute, so a time to come back after is
// never inside the grace.
func ceilMinute(t time.Time) time.Time {
	if r := t.Truncate(time.Minute); !r.Equal(t) {
		return r.Add(time.Minute)
	}
	return t
}

// cleanAdvice is what the person can do about an armed pull request the forge
// reports CLEAN yet outside the merge queue, which a re-run of land does not
// change (why says so): wait for the forge, or withdraw the arming and make it
// again with rearm (the forge client's arguments). "" for any other state,
// which the forge settles itself (a check passing, an approval).
func cleanAdvice(s prState, why, n string, rearm []string) string {
	if s.MergeStateStatus != "CLEAN" {
		return ""
	}
	return "; " + why + ": wait for the forge to queue it, or withdraw the arming and arm it again yourself (gh pr merge " + n + " --disable-auto, then gh " + strings.Join(shellWords(rearm), " ") + ")"
}

// rearmArgs arms pull request n again by the method of the arming the forge
// reports, pinned to head.
func rearmArgs(s prState, n, head string) []string {
	flag := MergeMethods[strings.ToUpper(armedMethod(s))]
	if flag == "" {
		flag = "--merge"
	}
	return []string{"pr", "merge", n, "--auto", flag, "--match-head-commit=" + head}
}

// confirmView views the pull request after an arming and refuses when its
// head on the forge is no longer head: the arming would merge a commit land
// did not check. Land has already asked for the arming when this runs, so a
// failed read does not mean nothing happened, and the refusal says so.
func confirmView(view func() (prState, error), n, head string) (prState, error) {
	s, err := view()
	var r *Refusal
	if errors.As(err, &r) {
		return s, refuse(r.Reason+"; the arming request had already gone out, so the pull request may now be armed or merged",
			"look at it (gh pr view "+n+"), then run abcd land again")
	}
	if err != nil {
		return s, err
	}
	if s.HeadRefOid != head {
		return s, refuse(fmt.Sprintf("pull request #%s's head on the forge moved from %s to %s after land armed it, so the arming may merge a commit land did not check", n, short(head), short(s.HeadRefOid)),
			"withdraw the arming (gh pr merge "+n+" --disable-auto), then run abcd land again to gate and arm the new head")
	}
	if s.State == "" {
		return s, refuse("the forge's answer for pull request #"+n+"'s state gives no state, so land cannot say whether it is merged or armed after land asked for the arming",
			"look at it (gh pr view "+n+"), then run abcd land again")
	}
	return s, nil
}

// armedMethod is the merge method of the arming the forge reports.
func armedMethod(s prState) string {
	if m := s.autoMerge().MergeMethod; m != "" {
		return strings.ToLower(m)
	}
	return "auto-merge"
}

// shellWords quotes each word for a POSIX shell where it needs it.
func shellWords(ws []string) []string {
	out := slices.Clone(ws)
	for i, w := range out {
		out[i] = shellQuote(w)
	}
	return out
}

// maxHeldChecks bounds how many held required checks a report names.
const maxHeldChecks = 8

// holdText says what holds a pull request out of the queue: the required
// checks that have not passed, named first, then the forge's merge state.
// BEHIND is no holder where land arms, since a merge queue gates def and
// builds each entry on top of it, but only when land read every check and
// the forge's rollup is not waiting on one land did not list: a required
// check with no run yet (just after a push) or beyond the page land read can
// hold it too, and the forge's rollup state is the authority on that.
func holdText(s prState, def string) string {
	var b strings.Builder
	if held := s.heldChecks(); len(held) > 0 {
		shown := held[:min(len(held), maxHeldChecks)]
		b.WriteString("required checks have not passed: " + strings.Join(shown, ", "))
		if more := len(held) - len(shown); more > 0 {
			fmt.Fprintf(&b, ", and %d more", more)
		}
		b.WriteString("; ")
	}
	unread := false
	if r := s.StatusCheckRollup; r != nil {
		// A CLEAN pull request has every required check it needs; a pending
		// rollup there is a check that is not required, which holds nothing.
		if (r.State == "PENDING" || r.State == "EXPECTED") && !r.pendingRequiredListed() && s.MergeStateStatus != "CLEAN" {
			b.WriteString("checks are still pending (the forge's rollup is " + r.State + "), and no required check land read is pending: one may not have started yet; ")
			unread = true
		}
		if r.Contexts.PageInfo.HasNextPage {
			b.WriteString("the forge lists more checks than land read (the first 100), so one beyond them may hold it; ")
			unread = true
		}
	}
	st := s.MergeStateStatus
	if st == "" {
		st = "no merge state"
	}
	why := map[string]string{
		"BLOCKED":  "a required check or review has not passed",
		"BEHIND":   "",
		"UNSTABLE": "a check is failing",
		"UNKNOWN":  "the forge has not computed it yet",
		"DRAFT":    "the pull request is a draft",
		"CLEAN":    "it is mergeable, but the forge has not queued it",
	}[st]
	b.WriteString("the forge reports " + termsafe.Sanitize(st))
	switch {
	case st == "BEHIND" && unread:
		b.WriteString(" (the queue tests it on top of " + def + ")")
	case st == "BEHIND":
		b.WriteString(", which does not hold it: the queue tests it on top of " + def)
	case why != "":
		b.WriteString(" (" + why + ")")
	}
	return b.String()
}

// reviewText is the forge's review decision on the pull request, as a note
// clause: the forge's word, never the ruleset mirror's approval rule, which
// covers only the paths code owners own.
func reviewText(s prState) string {
	switch s.ReviewDecision {
	case "REVIEW_REQUIRED":
		return "; the forge holds it for a person's approval"
	case "APPROVED":
		return "; the forge reports it approved"
	case "CHANGES_REQUESTED":
		return "; a reviewer requested changes, which hold it"
	case "":
		return "; the forge requires no review for this pull request"
	}
	return "; the forge reports the review decision " + termsafe.Sanitize(s.ReviewDecision)
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// shellSafeRe is what a shell takes unquoted.
var shellSafeRe = regexp.MustCompile(`^[A-Za-z0-9._/:@%+=-]+$`)

// shellQuote quotes s for a POSIX shell when it needs it.
func shellQuote(s string) string {
	if shellSafeRe.MatchString(s) {
		return s
	}
	return shellquote.Single(s)
}

// observeLanding is spotcheck.AfterLanding, the seam a test counts the
// observations through.
var observeLanding = spotcheck.AfterLanding

// observed is the spot-check's note on a landing land has just proved, the
// branch's head on origin's default branch def as just fetched, set after
// "; ", or "" when it has nothing to say. Whatever it says, the landing
// stands as proved.
func observed(dir, def string) string {
	if note := observeLanding(context.Background(), spotcheck.Observed{Root: dir, Default: def, Site: spotcheck.SiteLand}); note != "" {
		return "; " + note
	}
	return ""
}

// recordGate is RecordMergeGate, the seam a test turns the record off
// through to compare what land does without it.
var recordGate = RecordMergeGate

// RecordMergeGate keeps d, the merge gate's answer about pull request pr at
// head, for the spot-check (spc-2610301925429250 step 1), when the answer is
// one abcd took as the facilitator alone (takenAlone): read from the fields
// the gate set as it decided, never from the words of its reason. The record
// (spotcheck.Decision of kind merge-gate) names site, the pull request and
// its head, the answer as the gate gave it (whether it armed, the method, the
// reason and whether it rests on an answer the gate could not read) and the
// three facts it was taken on: the mode, whether the author can write to the
// repository and whether a person's approval counted. Nothing else is read
// for it: no forge, no mode, no receipt. It is committed on the store's local
// copy and reaches no network, and the gate asked again over the same head
// with the same answer keeps the one record. A record that cannot be written
// changes nothing: the reason is returned for the caller to add to the
// decision's Why, "" when the record is kept or not taken.
func RecordMergeGate(root, site, pr, head string, d MergeDecision) string {
	if !takenAlone(d) {
		return ""
	}
	n, _ := strconv.Atoi(pr)
	ctx, cancel := context.WithTimeout(context.Background(), spotcheck.WriteTimeout)
	defer cancel()
	canWrite, counted, receipt := d.AuthorCanWrite, d.ApprovalCounted, d.ReceiptNamedHead
	w := spotcheck.Write(ctx, root, spotcheck.Batch{Decisions: []spotcheck.Decision{{Kind: spotcheck.KindMergeGate, At: time.Now(),
		Holder: spotcheck.Holder(), Site: site, PR: n, Head: head, Arm: d.Arm, Method: d.Method, Why: d.Why, Unread: d.Unread,
		Mode: d.Mode, AuthorCanWrite: &canWrite, ApprovalCounted: &counted, ModeLayer: d.ModeLayer, ReceiptNamedHead: &receipt}}})
	switch {
	case errors.Is(w.Err, spotcheck.ErrNoOrigin):
		return ""
	case w.Err != nil:
		return "the spot-check's record of this decision was not written (" + termsafe.Sanitize(fsutil.RedactHome(w.Err.Error())) + "), and nothing the gate decided waits on it"
	case len(w.Unkeepable) > 0:
		return "the spot-check's store cannot keep a record of this decision (" + termsafe.Sanitize(w.Unkeepable[0]) + "), and nothing the gate decided waits on it"
	}
	return ""
}

// takenAlone reports whether d is an answer abcd took as the facilitator
// with no person involved, by the fields the gate set as it decided: the
// gate ran in auto mode, the pull request's author can write to the
// repository, and no person's approval counted.
func takenAlone(d MergeDecision) bool {
	return d.Mode == ModeAuto && d.AuthorCanWrite && !d.ApprovalCounted
}
