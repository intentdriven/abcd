package autonomy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/identity"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/lease"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// StaleWindow bounds ownership through the reflog or a recorded creation: such
// a branch is the session's own only while it holds a commit of this
// checkout's made within it, or a live reservation links it
// (dcn-2610181003463367).
const StaleWindow = 14 * 24 * time.Hour

// ReadOptions carry what ReadOwed reads; every seam's zero value reads the
// machine.
type ReadOptions struct {
	// Root is the session's working copy: the root of the worktree the
	// session started in.
	Root string
	// Record is the away record as the stop check read it, nil when there is
	// none. The forge is read only while it holds at Now; its queue and
	// HoldPushes decide what a queued push hands back.
	Record *Record
	// Home is the home directory the away store lives under; "" means the
	// process's own.
	Home string
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// Forge runs the forge client; nil means landing.GHContext.
	Forge Forge
	// ForgeDeadline bounds the listing; zero means ForgeDeadline.
	ForgeDeadline time.Duration
	// RulesetDeadline bounds each read that decides whether a merge queue
	// keeps a behind pull request current (forge.go): the default branch's
	// live rules, and its armed or queued pull requests; zero means
	// RulesetDeadline.
	RulesetDeadline time.Duration
	// Reservations reads the reservations as last fetched, with no network,
	// under the check's ctx; nil means claim.ViewContext.
	Reservations func(ctx context.Context, root string, now time.Time) (claim.Snapshot, error)
	// Person is the person's forge name, which tells their pull requests
	// from another person's; "" means the holder name reservations resolve
	// without a network read (claim.ReaderHolder), and when that is unknown
	// too the listing asks for the person's own pull requests alone.
	Person string
	// Email is this checkout's author email, which tells its commits from
	// another author's; "" means the email git would author a commit with.
	Email string
	// SessionID is the stopping session's id, as the Stop payload carries it.
	// With one ValidSessionID accepts, an item another live session holds is
	// left out of the owed work and named in a note (holders.go); "" leaves
	// every item owed as this copy's, as does any item whose holder the
	// evidence cannot tell.
	SessionID string
	// ProcTable reads the machine's process table under the check's ctx, for
	// the live work standing for an owed item (livework.go); nil means
	// machineload.ReadContext. It is read at most once a check, and only
	// when a run's recorded driver is a process with no session (a drive's
	// hold, holders.go) or, while away, a whole run's marker is found.
	ProcTable func(ctx context.Context) (machineload.Snapshot, error)
	// ProcArgs reads the arguments of the processes whose pids it is given,
	// for the slots a whole run holds above one slot (livework.go); nil means
	// machineload.ReadArgs. It is read at most once a check, and only when
	// the account's allowance is above one.
	ProcArgs func([]int) (map[int][]string, error)
	// PreflightSlots reads how many whole preflight runs this account's load
	// gate admits at once, for an owed branch waiting on a full gate
	// (livework.go); nil means the person's own count
	// (implement.PersonPreflightSlots: load.preflights, the environment
	// first, then the machine's config.json, else one). It does not read the
	// run's lowered ceiling (run/limits.json): any agent of the account can
	// lower that with implement load limit, and then any single run would
	// fill the gate. The trade-off: under a lowered ceiling the two-wake
	// refusal returns, which errs toward the session working. A person's
	// count higher than the gate's own only marks fewer branches.
	// It is read only when a counted whole run is live and an item's owed
	// step is its preflight.
	PreflightSlots func(home string) (int, error)
	// LiveSessions reads the sessions running on the machine, each with the
	// checkout it started in; nil means occupancy.Live under Home with the
	// machine's process table. It is read at most once a check, and only
	// when an item may be another session's.
	LiveSessions func() ([]occupancy.Session, error)
	// MergeHold judges the release hold for the checkout at root from the
	// reservations as last fetched, under the check's ctx, with no network
	// and nothing written; nil means claim.MergeHoldsContext under Home, the
	// judgement `abcd land` makes after its fetch, read-only. It is read only
	// while the arming of an own pull request is owed, and only once the fetch
	// stamp and the count of release reservations allow it, at most once a
	// check for each checkout judged (waitForCut).
	MergeHold func(ctx context.Context, root string, now time.Time) (claim.MergeHold, error)
}

func (o ReadOptions) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

// ReadOwed is the owed work of the working copy at o.Root
// (spc-2610180914469489, "Owed work"): the stop check's one reading.
//
// While the person is present (o.Record does not hold) it reads disk only:
// renewals due and unpushed own branches, and never calls the forge. While
// away it adds one listing of the open pull requests under ForgeDeadline,
// for failing, behind, stacked and uncarried work; a listing that fails or
// is late is named in Owed.Notes and the check judges from disk alone
// (adr-2610181003541997). A behind pull request into the default branch is
// judged by its merge queue, read from the forge's live rules under
// RulesetDeadline (queueKeepsCurrent). With --hold-pushes, an unpushed own
// branch a queued step names, whose head contains its base's last-fetched tip
// and has a
// preflight receipt, is handed back: moved out of Owed.Items into
// Owed.HandedBack, for the verdict to accept and the stop hook to record.
// While a release another copy is cutting holds the merge of an own pull
// request a merge queue guards, its arming waits on the cut and is named in a
// note instead of owed (waitForCut).
// Owed.NextRenewal is the earliest renewal due among the live reservations
// under this copy's key, due or not yet, present or away.
//
// The error is a root that is not a working copy; every other failure to read
// something is a note, and the set is judged without it.
func ReadOwed(ctx context.Context, o ReadOptions) (Owed, error) {
	if o.Root == "" {
		return Owed{}, errors.New("autonomy: no working copy to read the owed work of")
	}
	root, err := gitutil.CheckoutRootContext(ctx, o.Root, StoreName)
	if err != nil {
		return Owed{}, err
	}
	home := o.Home
	if home == "" {
		if home, err = os.UserHomeDir(); err != nil {
			home = ""
		}
	}
	r := &owedReader{
		ctx:      ctx,
		root:     root,
		home:     home,
		now:      o.now(),
		email:    o.Email,
		rec:      o.Record,
		me:       o.SessionID,
		liveRead: o.LiveSessions,
		heldRes:  map[string]string{},
	}
	if home != "" {
		r.storeHomes = append(r.storeHomes, home)
	}
	if o.Home == "" {
		// The worktree store's verb keys on the machine home, which a
		// staged process's own home is not.
		if mh, err := abcdhome.MachineHome(); err == nil && mh != "" && mh != home {
			r.storeHomes = append(r.storeHomes, mh)
		}
	}
	r.procTable = o.ProcTable
	r.procArgs = o.ProcArgs
	r.slotsRead = o.PreflightSlots
	r.mergeHold = o.MergeHold
	if r.liveRead == nil {
		r.liveRead = func() ([]occupancy.Session, error) {
			return occupancy.Live(home, sessionname.Live().ReadTable)
		}
	}
	r.away = o.Record.Holds(r.now)
	if r.email == "" {
		r.readEmail()
	}
	r.readRefs()
	r.readReservations(o)
	if r.away {
		r.person = o.Person
		if r.person == "" {
			r.readPerson()
		}
		forge := o.Forge
		if forge == nil {
			forge = landing.GHContext
		}
		deadline := o.ForgeDeadline
		if deadline <= 0 {
			deadline = ForgeDeadline
		}
		r.forge, r.rulesDeadline = forge, o.RulesetDeadline
		if r.rulesDeadline <= 0 {
			r.rulesDeadline = RulesetDeadline
		}
		r.list = listOpen(ctx, forge, root, r.person, deadline)
		if !r.list.read {
			r.unreadNote("the pull requests were not read (%s), so the check judged from disk alone", r.list.unread)
			// The check's own budget, not the forge's, ended the listing:
			// what it leaves unjudged is a reading cut short.
			if r.expired() {
				r.ranOut("the open pull requests")
			}
		}
		if r.list.truncated {
			r.unreadNote("the forge listed %d open pull requests, its limit, so the listing may be truncated: a reservation no listed pull request carries is not counted as uncarried", len(r.list.prs))
		}
	}
	r.readReceiptsMinted()
	r.readLanes()
	r.findOwn()
	r.scope()
	r.dropChecklisted()
	owned := r.ownedRefs()
	r.branchItems()
	r.droppedBranches()
	r.markUnclaimed()
	r.reservationItems()
	r.handBack()
	r.waitForCut()
	r.readLiveWork()
	r.breachNote()
	if r.cut {
		r.ranOut("the rest of this copy's work")
	}
	sort.SliceStable(r.items, func(i, j int) bool {
		a, b := r.items[i], r.items[j]
		if ka, kb := kindRank(a.Kind), kindRank(b.Kind); ka != kb {
			return ka < kb
		}
		if a.Branch != b.Branch {
			return a.Branch < b.Branch
		}
		return a.Record < b.Record
	})
	liveUnread := r.liveTried && !r.liveOK && ValidSessionID(r.me)
	return Owed{Items: r.items, Notes: r.notes, Unread: r.unread, NotOwed: r.notOwed, NextRenewal: r.nextRenewal, WakeBy: r.wakeBy, HandedBack: r.handed, Incomplete: r.incomplete, Owned: owned, Checklist: r.checklist, Dropped: r.dropped, LiveUnread: liveUnread}, nil
}

// dropChecklisted takes out of the own branches each one this copy's
// checklist has dropped (iss-2612162309243963): an item in state dropped
// names it as `branch:<name>` among its owner refs, with the tip it had when
// it was dropped (Item.DroppedHeads) still its tip, and no working or waiting
// item names it (iss-2612210144375158: a dropped item at an older or
// unrecorded tip neither retires the branch nor keeps it). A session that
// recorded a branch as superseded cannot clear it by itself, since deleting
// it is the person's act, so a branch it dropped is not owed, nor counted as
// owned work; droppedBranches then counts what each still holds unpushed, for
// the stop to name. Letter case is ignored when a working or waiting item is
// matched to a branch: spellings that differ only in case can name a single
// ref, and where abcd cannot tell, it leaves the branch owed. Each branch so
// judged, another's too, is kept in r.checklistDropped, for no run of it to
// carry a branch (livework.go). A dropped item that recorded no tip, or a
// branch committed to since, retires nothing by itself. The checklist is read
// through its package (checklist.ReadContext), under the check's ctx, and
// only when an own branch remains; a read the deadline ended takes nothing
// out and marks the reading cut short. What was read is kept in
// Owed.Checklist, so the stop hook's behind check does not read it again.
func (r *owedReader) dropChecklisted() {
	if len(r.own) == 0 {
		return
	}
	res := checklist.ReadContext(r.ctx, r.root)
	if r.cutShort(res.Source == checklist.FromNothing) {
		return
	}
	r.checklist = &res
	if res.Unread {
		r.note("the checklist could not be read, so any branch it dropped counts as owed again")
	}
	if res.TipsPassedOver {
		r.note("the checklist's drop tips were passed over, so any branch it dropped counts as owed again")
	}
	dropped, kept := map[string]bool{}, []string{}
	for _, it := range res.Checklist.Items {
		for _, ref := range it.OwnerRefs {
			name, ok := strings.CutPrefix(ref, "branch:")
			if !ok {
				continue
			}
			b := r.branches[name]
			switch {
			case it.State == checklist.Working || it.State == checklist.Waiting:
				kept = append(kept, name)
			case b != nil && b.head != "" && it.DroppedHeads[name] == b.head:
				dropped[name] = true
			}
		}
	}
	r.checklistDropped = map[string]bool{}
	for name := range dropped {
		if !slices.ContainsFunc(kept, func(k string) bool { return strings.EqualFold(k, name) }) {
			r.checklistDropped[name] = true
		}
	}
	for _, name := range r.ownNames() {
		if r.checklistDropped[name] {
			delete(r.own, name)
			r.droppedNames = append(r.droppedNames, name)
		}
	}
}

// droppedBranches is each branch dropChecklisted retired that still holds
// commits not pushed, with how many, counted where unpushed tells it holds
// any (iss-2612162309243963): the stop names each of them once, whether or
// not anything else is owed, and a retired branch already pushed or landed
// is not named at all.
func (r *owedReader) droppedBranches() {
	for i, name := range r.droppedNames {
		if r.expired() {
			r.ranOut(fmt.Sprintf("%d of %d branches the checklist dropped (from %s on)", len(r.droppedNames)-i, len(r.droppedNames), shownName(name)))
			return
		}
		b := r.branches[name]
		if b == nil {
			continue
		}
		if n := r.unpushedCount(b); n > 0 {
			r.dropped = append(r.dropped, DroppedBranch{Branch: name, Commits: n, Upstream: b.upstream != ""})
		}
	}
}

// ownedRefs is the work this session owns as the reading found it, after
// another live session's share is taken out (scope): each own branch, with
// its open pull request while the forge was read (away only), and each live
// reservation under this copy's key that no other live session's run holds.
// They are spelled as a checklist item's owner_refs names them.
func (r *owedReader) ownedRefs() []OwnedRef {
	var out []OwnedRef
	for _, name := range r.ownNames() {
		ref := OwnedRef{Ref: "branch:" + name}
		if b := r.branches[name]; b != nil {
			ref.Changed = b.committed
		}
		if r.list.read {
			if p, ok := r.list.byHead(name, r.person); ok && p.Number > 0 {
				ref.Aliases = []string{"pr:" + strconv.Itoa(p.Number)}
			}
		}
		out = append(out, ref)
	}
	for _, res := range r.mine {
		if r.heldRes[res.Record] != "" {
			continue
		}
		out = append(out, OwnedRef{Ref: res.Record})
	}
	return out
}

// owedReader is one ReadOwed's state.
type owedReader struct {
	ctx        context.Context
	root, home string
	now        time.Time
	away       bool
	email      string
	person     string
	rec        *Record

	def     string // the default branch's full ref as last fetched
	defName string // its branch name
	defTip  string

	branches map[string]*localBranch
	mine     []claim.Reservation
	list     listing
	lanes    map[string]laneState

	// forge and rulesDeadline make the reads that decide whether a merge
	// queue keeps a behind pull request current, each at most once a check
	// and only while away: the default branch's live rules (queue), and
	// its armed or queued pull requests (armedInto).
	forge         Forge
	rulesDeadline time.Duration
	queueRead     bool
	queue         queueRule
	armedRead     bool
	armedInto     armedSet
	// queueCut is a queue read, the rules or the armed set, the check's
	// deadline ended: a behind pull request then owes nothing on its account.
	queueCut bool
	// defHead is the default branch's head as the forge answers it, read at
	// most once a check and only when a behind pull request shares commits
	// with an armed one against the default branch as last fetched; defHeadWhy
	// is why it cannot stand for the default branch ("" when it can).
	// defHeadCut is that read the check's deadline ended.
	defHeadRead bool
	defHead     string
	defHeadWhy  string
	defHeadCut  bool

	// me is the stopping session (ReadOptions.SessionID), and the rest of
	// this block what holders.go reads to tell its work from another live
	// session's.
	me         string
	liveRead   func() ([]occupancy.Session, error)
	live       map[string]string // a live session's id -> the checkout it started in
	liveTried  bool
	liveOK     bool
	recordedBy map[string]string         // a recorded branch -> the session that created it, "" when none was kept
	runDrivers map[string][]runDriverRec // a live run's key -> each unfinished run's recorded driver
	elsewhere  map[string]string         // a branch -> the other worktree it is checked out in
	checkedOut map[string]string         // a branch -> the worktree it is checked out in, this copy's included
	recut      map[string]string         // a branch checked out in a store worktree added on another -> that other (readRecuts)
	worktrees  []string                  // every worktree of the repository, this copy's included
	rootSHA    string                    // the root commit the away store is keyed on, "" when unread
	storeHomes []string                  // the homes whose worktree store a worktree may stand in
	unclaimed  []string                  // own branches left out as possibly a peer's, for their note
	heldRes    map[string]string         // a reservation -> the live session or drive whose run it is for
	driveHeld  map[string]bool           // the processes of the live drives that hold an item, for their count
	held       map[string]bool           // the other live sessions that hold an item, for their count

	// procTable reads the process table for the live work (livework.go) and
	// for a drive's hold on its lanes (holders.go), once a check (readProcs).
	procTable func(ctx context.Context) (machineload.Snapshot, error)
	procArgs  func([]int) (map[int][]string, error)
	argsRead  bool // the gate's arguments were read this check (gateArgs)
	args      map[int][]string
	argsOK    bool
	procsRead bool
	procSnap  machineload.Snapshot
	procTab   sessionname.Table
	procErr   error

	// slotsRead reads the account's preflight allowance (livework.go); nil
	// means the person's own load.preflights.
	slotsRead func(home string) (int, error)

	receiptsMinted bool
	// checklist is this copy's checklist as dropChecklisted read it, nil when
	// it was not read.
	checklist *checklist.Result
	// droppedNames are the own branches dropChecklisted retired, and dropped
	// those of them droppedBranches found holding commits not pushed.
	droppedNames []string
	dropped      []DroppedBranch
	// checklistDropped are every local branch dropChecklisted judged dropped
	// at its present head, own or not: none of them carries another
	// (livework.go).
	checklistDropped map[string]bool
	// receiptsUnread are the branches whose receipt lookup failed for a mark of
	// live work, and receiptUnreadWhy the first one's cause (livework.go).
	receiptsUnread   []string
	receiptUnreadWhy error
	// reflogShared is the HEAD reflog set aside as proof of ownership, this
	// copy being the main checkout another live session started in too
	// (sharedMain), for the breach note to say.
	reflogShared bool
	own          map[string]bool
	baseNames    []string              // the own branches as findOwn found them, before scope: what stackIdx indexes
	stacks       *stackIndex           // read once, for diskStackBase
	reflogs      map[string]reflogRead // a branch -> its reflog as reflogTips read it, read once a check
	incomplete   bool                  // the time budget ran out before everything was read
	cut          bool                  // a git read failed once the budget had run out
	stackBase    map[string]string     // a branch's base's tip on disk, for the hand-back
	mergedConfl  map[string]int        // a branch's pull request whose forge-reported conflict mergedLocally dropped

	// mergeHold judges the release hold (ReadOptions.MergeHold), and
	// armings are the items it may leave out, by key (addArming).
	mergeHold func(ctx context.Context, root string, now time.Time) (claim.MergeHold, error)
	armings   map[string]bool

	items       []OwedItem
	handed      []OwedItem // handed back by a queued step, for the verdict to accept
	nextRenewal time.Time  // the earliest renewal due among r.mine
	wakeBy      time.Time  // the latest a wake may fire for r.mine (Owed.WakeBy)
	notes       []string
	unread      []string // the notes that say a source was not read (Owed.Unread)
	notOwed     []string // the notes on work read and judged not owed (Owed.NotOwed)
}

type localBranch struct {
	name, head   string
	upstream     string
	upstreamGone bool
	// committed is the head commit's committer time, zero when git gave none.
	committed time.Time
}

type laneState struct {
	key     string
	reviews []laneReview
	// driver is the session its run's control record names as the run's
	// driver, "" when it names none.
	driver string
	// driverHost is the process that record names as the driver, the zero
	// Host when it names none.
	driverHost sessionname.Host
}

type laneReview struct {
	head string
	pass bool
}

func (r *owedReader) note(format string, a ...any) {
	r.notes = append(r.notes, fmt.Sprintf(format, a...))
}

// unreadNote is note for a source whose missing reading could hide owed work,
// which the texts that find nothing owed then name (Owed.Unread).
func (r *owedReader) unreadNote(format string, a ...any) {
	r.note(format, a...)
	r.unread = append(r.unread, r.notes[len(r.notes)-1])
}

// readWhy is the reason a note gives where a read that goes through git has
// failed: one of three fixed phrases, picked by the kind of failure, with none
// of the error's own text in it.
func readWhy(err error) string {
	var refused *localtier.Refused
	switch {
	case !errors.As(err, &refused):
		return "the read failed"
	case refused.Cause != nil:
		return "git could not say what it tracks"
	}
	return "git tracks something where abcd keeps local state"
}

// git runs one git command bound to the check's context: past its deadline
// git is killed and the call fails.
// A failure once the deadline has passed is marked, so a reader that treats
// a failed read as "nothing there" cannot pass a cut-short reading as whole.
func (r *owedReader) git(args ...string) (string, error) {
	out, err := gitutil.RunLimitedContext(r.ctx, r.root, 1<<20, args...)
	r.cutShort(err != nil)
	return out, err
}

// ancestor reports whether a is an ancestor of b; false when git cannot say,
// the deadline passed included.
func (r *owedReader) ancestor(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	_, err := r.git("merge-base", "--is-ancestor", a, b)
	return err == nil
}

// notAncestor reports whether git said a is not an ancestor of b, with the
// check's deadline still live: what owes a merge. Once the deadline has ended
// it cannot say, so it owes none, and the reading is marked cut short. One
// look both marks and decides, so what marks and what owes cannot disagree.
func (r *owedReader) notAncestor(a, b string) bool {
	if r.ancestor(a, b) {
		return false
	}
	return !r.cutShort(true)
}

// expired reports whether the check's time budget has run out.
func (r *owedReader) expired() bool { return r.ctx.Err() != nil }

// cutShort marks the reading cut short when a read under the check's ctx
// failed, or came back empty, once that ctx has ended, and reports whether it
// did, looking at the deadline once: a caller that leaves an item out on its
// answer leaves it out only when the reading is marked. These reads pass
// through it: the author email, the holder, the default branch, the receipt
// folder, the landing receipt, the runs' tracked check, this copy's key and
// the created-branch list's store, the other worktrees, the fetch stamp, the
// stack index, the reservations as last fetched, the live sessions, the merge
// queue's rules and its armed set, the release holds (claim.MergeHoldsContext
// in this copy and in each worktree judged), the checklist
// (checklist.ReadContext in dropChecklisted), the whole test
// runs (the process table and the worktree listing livework.go reads), and
// each call made through `r.git`.
// TestEachOwedReadMarksASpentDeadline holds each of these but `r.git` and the
// whole test runs' two reads: it reaches the whole test runs only at their
// first look at the deadline, before any marker is read.
// TestLiveWorkDeadlineInTheTableRead holds the process table's read, and
// TestLiveWorkDeadlineBeforeTheWorktreeListing the worktree listing. The
// pull-request listing and landed's merge-driver, merge-tree, cherry and
// worktree.Rebased reads are marked by ranOut instead, and finding the
// checkout returns its error.
func (r *owedReader) cutShort(failed bool) bool {
	if failed && r.expired() {
		r.cut = true
		return true
	}
	return false
}

// readEmail reads the checkout's author email, by which own branches are
// told, under the check's ctx.
func (r *owedReader) readEmail() {
	id, err := identity.EffectiveIdentityContext(r.ctx, r.root)
	if err == nil {
		r.email = id.Email
	}
	r.cutShort(err != nil)
}

// readPerson reads the person reservations are held by, the reader's holder,
// under the check's ctx.
func (r *owedReader) readPerson() {
	r.person = claim.ReaderHolderContext(r.ctx, r.root, claim.Options{Home: r.home})
	r.cutShort(r.person == "")
}

// readReceiptsMinted reads whether the repository mints preflight receipts.
func (r *owedReader) readReceiptsMinted() {
	r.receiptsMinted = receiptsMinted(r.ctx, r.root)
	r.cutShort(!r.receiptsMinted)
}

// ranOut marks the reading incomplete, once noting what was not read: the
// verdict then allows the stop, naming it (spc-2610180914469489, "Diff review
// round 1", major 6).
func (r *owedReader) ranOut(what string) {
	if !r.incomplete {
		r.note("the check ran out of its time budget before reading %s", what)
	}
	r.incomplete = true
}

// readDefault reads the default branch's ref as last fetched, under the
// check's ctx.
func (r *owedReader) readDefault() {
	r.def = gitutil.DefaultRefContext(r.ctx, r.root)
	r.cutShort(r.def == "")
}

// readRefs reads the default branch as last fetched and every local branch
// with its head and upstream.
func (r *owedReader) readRefs() {
	r.readDefault()
	switch {
	case strings.HasPrefix(r.def, "refs/remotes/"):
		parts := strings.SplitN(strings.TrimPrefix(r.def, "refs/remotes/"), "/", 2)
		if len(parts) == 2 {
			r.defName = parts[1]
		}
	case strings.HasPrefix(r.def, "refs/heads/"):
		r.defName = strings.TrimPrefix(r.def, "refs/heads/")
	}
	if r.def != "" {
		r.defTip, _ = r.git("rev-parse", "--verify", "--quiet", r.def+"^{commit}")
		r.defTip = strings.TrimSpace(r.defTip)
	}
	r.branches = map[string]*localBranch{}
	out, err := r.git("for-each-ref", "--format=%(refname:short)%00%(objectname)%00%(upstream)%00%(upstream:track)%00%(committerdate:unix)", "refs/heads")
	if err != nil {
		// A listing the deadline cut short is a reading not done, not a
		// copy with no branches: the verdict must fail open and say so.
		if r.expired() {
			r.ranOut("the local branches")
			return
		}
		r.unreadNote("the local branches could not be listed")
		return
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\x00")
		if len(f) != 5 || f[0] == "" {
			continue
		}
		b := &localBranch{name: f[0], head: f[1], upstream: f[2], upstreamGone: strings.Contains(f[3], "gone")}
		if sec, err := strconv.ParseInt(f[4], 10, 64); err == nil && sec > 0 {
			b.committed = time.Unix(sec, 0)
		}
		r.branches[f[0]] = b
	}
}

// readReservations keeps the live reservations under this copy's key, read
// under the check's ctx. A read the deadline ended uses none of what it read
// (claim.ViewContext answers ctx's error then), so a reservation is neither
// read as live from it nor lost from this copy's own without a mark: the
// reading is marked cut short, one look both marking and deciding.
func (r *owedReader) readReservations(o ReadOptions) {
	view := o.Reservations
	if view == nil {
		view = claim.ViewContext
	}
	snap, err := view(r.ctx, r.root, r.now)
	if r.cutShort(err != nil) {
		r.unreadNote("the reservations as last fetched were not read before the check's deadline, so none is counted as this copy's")
		return
	}
	if err != nil {
		r.unreadNote("the reservations as last fetched could not be read")
		return
	}
	for _, res := range snap.Reservations {
		if res.Copy == claim.CopyThis && res.State == claim.StateLive {
			r.mine = append(r.mine, res)
		}
	}
}

func (r *owedReader) liveMine(id string) bool {
	for _, res := range r.mine {
		if res.Record == id {
			return true
		}
	}
	return false
}

// receiptsMinted reports whether the repository mints preflight receipts: a
// receipt folder exists in one of its worktrees.
func receiptsMinted(ctx context.Context, root string) bool {
	wts, err := gitutil.ListWorktreesContext(ctx, root, gitutil.MaxWorktreeListing)
	if err != nil {
		return false
	}
	for _, wt := range wts {
		if wt.Bare {
			continue
		}
		if fi, err := os.Lstat(filepath.Join(wt.Path, filepath.FromSlash(landing.ReceiptsRelDir))); err == nil && fi.IsDir() {
			return true
		}
	}
	return false
}

func (r *owedReader) hasReceipt(head string) bool {
	if head == "" {
		return false
	}
	p, err := landing.ReceiptOutsideLanesContext(r.ctx, r.root, head)
	// A read the deadline ended is not "no receipt names it": marked, so
	// the stop fails open rather than owing a preflight the receipt shows.
	r.cutShort(err != nil)
	return err == nil && p != ""
}

// owesPreflight reports whether the read found no receipt naming head, with
// the check's deadline still live. A read the deadline ended cannot say, so
// it owes none, and the reading is marked cut short. One look both marks and
// decides, so what marks and what owes cannot disagree.
func (r *owedReader) owesPreflight(head string) bool {
	if r.hasReceipt(head) {
		return false
	}
	return !r.cutShort(true)
}

// runIDRe is a run's directory name (loop.ValidRunID's shape).
var runIDRe = regexp.MustCompile(`^run-[0-9]{16}$`)

// runFile is what the owed reading needs of a run's state file, read
// leniently: the loop owns the file, and this reads only its lanes.
type runFile struct {
	Key     string            `json:"key"`
	Pending []json.RawMessage `json:"pending"`
	Lanes   []struct {
		Branch     string `json:"branch"`
		Stage      string `json:"stage"`
		Validation []struct {
			HeadSHA    string `json:"head_sha"`
			Validators []struct {
				Pass bool `json:"pass"`
			} `json:"validators"`
		} `json:"validation"`
	} `json:"lanes"`
}

const runRelDir = ".abcd/.work.local/run"

// readLanes keeps the open lanes of every unfinished run in this copy's local
// tier whose reservation is live under this copy's key.
func (r *owedReader) readLanes() {
	r.lanes = map[string]laneState{}
	r.runDrivers = map[string][]runDriverRec{}
	rt, err := os.OpenRoot(r.root)
	if err != nil {
		return
	}
	defer rt.Close()
	entries, err := fs.ReadDir(rt.FS(), runRelDir)
	if err != nil {
		return
	}
	// A run git tracks anything in came with a commit, so none of its lanes
	// is this copy's to owe: asked once for every run listed, inside the
	// budget, never once a run.
	var runs []string
	for _, e := range entries {
		if e.IsDir() && runIDRe.MatchString(e.Name()) {
			runs = append(runs, runRelDir+"/"+e.Name())
		}
	}
	if err := localtier.UntrackedEach(r.ctx, r.root, runs...); err != nil {
		r.cutShort(true)
		r.unreadNote("the runs' lanes were not read: %s", readWhy(err))
		return
	}
	for _, e := range entries {
		if !e.IsDir() || !runIDRe.MatchString(e.Name()) {
			continue
		}
		raw, err := fsutil.ReadGuardedInRoot(rt, runRelDir+"/"+e.Name()+"/state.json", 8<<20)
		if err != nil {
			continue
		}
		var run runFile
		if json.Unmarshal(raw, &run) != nil || !r.liveMine(run.Key) {
			continue
		}
		finished := len(run.Pending) == 0
		for _, l := range run.Lanes {
			if l.Stage != "done" && l.Stage != "discarded" {
				finished = false
			}
		}
		if finished {
			continue
		}
		driver := runDriver(rt, runRelDir+"/"+e.Name())
		r.runDrivers[run.Key] = append(r.runDrivers[run.Key], driver)
		for _, l := range run.Lanes {
			if l.Branch == "" || l.Stage == "done" || l.Stage == "discarded" || l.Stage == "handed-back" {
				continue
			}
			ls := laneState{key: run.Key, driver: driver.session, driverHost: driver.host}
			for _, v := range l.Validation {
				pass := len(v.Validators) > 0
				for _, val := range v.Validators {
					pass = pass && val.Pass
				}
				ls.reviews = append(ls.reviews, laneReview{head: v.HeadSHA, pass: pass})
			}
			r.lanes[l.Branch] = ls
		}
	}
}

// maxControlBytes bounds the read of a run's control record (the loop's own
// bound on it).
const maxControlBytes = 1 << 20

// runDriverRec is a run's recorded driver: the session abcd keys on, "" when
// the record names none, and the process it names, the zero Host when none.
type runDriverRec struct {
	session string
	host    sessionname.Host
}

// runDriver is the driver a run's control record names (the loop's
// ClaimDriver writes it as each step starts), read leniently: the zero
// record when the control record is absent or unreadable, and no session
// when it names none abcd keys on, which alone says nothing of whose the run
// is. A drive started in a plain terminal names its own process and no
// session (the loop's selfDriver).
func runDriver(rt *os.Root, runDir string) runDriverRec {
	raw, err := fsutil.ReadGuardedInRoot(rt, runDir+"/control.json", maxControlBytes)
	if err != nil {
		return runDriverRec{}
	}
	var c struct {
		Driver *struct {
			Session    string `json:"session"`
			PID        int    `json:"pid"`
			StartUnix  int64  `json:"start_unix"`
			SlackMS    int64  `json:"slack_ms"`
			StartTicks int64  `json:"start_ticks"`
			BootID     string `json:"boot_id"`
		} `json:"driver"`
	}
	if json.Unmarshal(raw, &c) != nil || c.Driver == nil {
		return runDriverRec{}
	}
	var d runDriverRec
	if ValidSessionID(c.Driver.Session) {
		d.session = c.Driver.Session
	}
	if c.Driver.PID > 1 && c.Driver.StartUnix > 0 && c.Driver.SlackMS >= 0 {
		// The driver's start on the boot clock is read where the record keeps one, so
		// the process is judged as the loop judges it: by that start where the table
		// holds one too.
		d.host = sessionname.Host{PID: c.Driver.PID, StartUnix: c.Driver.StartUnix, Slack: time.Duration(c.Driver.SlackMS) * time.Millisecond,
			StartTicks: c.Driver.StartTicks, BootID: c.Driver.BootID}
	}
	return d
}

// reflogBranches are the branches this working copy's HEAD reflog has
// checked out, and the one checked out now.
func (r *owedReader) reflogBranches() []string {
	var out []string
	if cur, err := r.git("symbolic-ref", "--quiet", "--short", "HEAD"); err == nil && strings.TrimSpace(cur) != "" {
		out = append(out, strings.TrimSpace(cur))
	}
	log, err := r.git("reflog", "show", "-n", "5000", "--format=%gs", "HEAD", "--")
	if err != nil {
		return out
	}
	for _, line := range strings.Split(log, "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "checkout: moving from ")
		if !ok {
			continue
		}
		from, to, ok := strings.Cut(rest, " to ")
		if !ok {
			continue
		}
		out = append(out, from, to)
	}
	return out
}

// recordedBranches are the branches this copy's sessions created, as the
// guard's pre-tool hook recorded them; r.recordedBy keeps the session that
// created each, where the record kept one.
func (r *owedReader) recordedBranches() []string {
	r.recordedBy = map[string]string{}
	key := claim.OwnCopyKeyContext(r.ctx, r.root)
	if r.cutShort(key == "") || key == "" || r.home == "" {
		return nil
	}
	st, err := openStoreContext(r.ctx, r.home, r.root)
	if err != nil {
		r.cutShort(true)
		return nil
	}
	r.rootSHA = st.RootSHA()
	list, err := st.CreatedBranches(key)
	if err != nil {
		r.unreadNote("this copy's created-branch list could not be read (%s)", err)
		return nil
	}
	var out []string
	for _, b := range list {
		out = append(out, b.Name)
		if ValidSessionID(b.Session) {
			r.recordedBy[b.Name] = b.Session
		}
	}
	return out
}

// authoredRecently reports whether branch holds, beyond the default branch, a
// commit of this checkout's author email made or rewritten within
// StaleWindow.
func (r *owedReader) authoredRecently(b *localBranch) bool {
	if r.email == "" {
		return false
	}
	args := []string{"log", "-n", "200", "--format=%ae%x09%at%x09%ct", b.head}
	if r.defTip != "" {
		args = append(args, "--not", r.defTip)
	}
	out, err := r.git(append(args, "--")...)
	if err != nil {
		return false
	}
	cutoff := r.now.Add(-StaleWindow).Unix()
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3 || !strings.EqualFold(f[0], r.email) {
			continue
		}
		at, _ := strconv.ParseInt(f[1], 10, 64)
		ct, _ := strconv.ParseInt(f[2], 10, 64)
		if max(at, ct) >= cutoff {
			return true
		}
	}
	return false
}

// linksByName reports whether a branch's name carries the id of a live
// reservation under this copy's key.
func (r *owedReader) linksByName(branch string) bool {
	for _, res := range r.mine {
		if mentionsID(branch, res.Record) {
			return true
		}
	}
	return false
}

// prLinks reports whether p carries the work of the reservation id: the id in
// its head branch's name or on a Resolves: or Delivers: line of its body, or
// on a Refs: line when its head is already own.
func (r *owedReader) prLinks(p pullRequest, id string, headOwn bool) bool {
	if mentionsID(p.HeadRefName, id) || trailerMentions(p.Body, closingKeys, id) {
		return true
	}
	return headOwn && trailerMentions(p.Body, refsKeys, id)
}

// findOwn names the session's own branches (dcn-2610180936568358,
// dcn-2610181003463367): the reflog's, the recorded ones and the ones checked
// out in store worktrees this copy's sessions made (madeHere) while live, the
// live runs' lanes, and the heads of the person's open pull requests linked
// to a live reservation under this copy's key; never the default branch, nor
// a branch whose open pull request another person authored. The HEAD reflog
// is no candidate in the main checkout another live session started in too
// (sharedMain, iss-2612162309243963).
func (r *owedReader) findOwn() {
	r.own = map[string]bool{}
	var linkedHeads []string
	if r.list.read {
		for _, p := range r.list.prs {
			if p.IsCrossRepository || !r.list.authoredBy(p, r.person) {
				continue
			}
			for _, res := range r.mine {
				if r.prLinks(p, res.Record, false) {
					linkedHeads = append(linkedHeads, p.HeadRefName)
					break
				}
			}
		}
	}
	linked := map[string]bool{}
	for _, h := range linkedHeads {
		linked[h] = true
	}
	reflog, recorded := r.reflogBranches(), r.recordedBranches()
	isRecorded := map[string]bool{}
	for _, n := range recorded {
		isRecorded[n] = true
	}
	r.elsewhere = r.checkedOutElsewhere()
	if len(reflog) > 0 && r.sharedMain() {
		// Every session started in the main checkout moves the one HEAD
		// reflog, so it proves nothing of whose a branch is, and names no
		// candidate: the record of a branch created and the store worktrees
		// still do, recent authorship or a reservation's link filtering them,
		// never naming one.
		reflog, r.reflogShared = nil, true
	}
	elsewhere := r.elsewhere
	r.readRecuts()
	made := r.madeHere(isRecorded)
	inMade := map[string]bool{}
	for _, n := range made {
		inMade[n] = true
	}
	candidates := append(append(reflog, recorded...), made...)
	for i, name := range candidates {
		b, ok := r.branches[name]
		if !ok || r.own[name] {
			continue
		}
		// A branch this copy only checked out once, which another worktree
		// has checked out now, is that worktree's: sibling copies on one
		// machine share the author email, so the email cannot tell. One
		// this copy's sessions recorded creating, or a worktree they made
		// for it, is still this copy's, and so is whatever branch is
		// checked out now in a store worktree they made (madeHere).
		if elsewhere[name] != "" && !isRecorded[name] && !linked[name] && !inMade[name] {
			continue
		}
		if r.expired() {
			r.ranOut(fmt.Sprintf("which branches are this copy's own (%d of %d not checked)", len(candidates)-i, len(candidates)))
			break
		}
		if linked[name] || r.linksByName(name) || r.authoredRecently(b) {
			r.own[name] = true
		}
	}
	for name := range r.lanes {
		if _, ok := r.branches[name]; ok {
			r.own[name] = true
		}
	}
	for _, h := range linkedHeads {
		r.own[h] = true
	}
	delete(r.own, r.defName)
	if r.list.read && !r.list.mine && r.person != "" {
		for name := range r.own {
			if p, ok := r.list.byHead(name, r.person); ok && !r.list.authoredBy(p, r.person) {
				delete(r.own, name)
			}
		}
	}
	r.baseNames = r.ownNames()
}

// checkedOutElsewhere are the branches a worktree other than this copy has
// checked out, each with that worktree's path; r.checkedOut keeps every
// worktree's, this copy's included.
func (r *owedReader) checkedOutElsewhere() map[string]string {
	out := map[string]string{}
	r.checkedOut = map[string]string{}
	wts, err := gitutil.ListWorktreesContext(r.ctx, r.root, gitutil.MaxWorktreeListing)
	if err != nil {
		r.cutShort(true)
		return out
	}
	here, _ := os.Stat(r.root)
	for _, wt := range wts {
		r.worktrees = append(r.worktrees, wt.Path)
		name, ok := strings.CutPrefix(wt.Branch, "refs/heads/")
		if !ok {
			continue
		}
		r.checkedOut[name] = wt.Path
		if fi, err := os.Stat(wt.Path); err == nil && here != nil && os.SameFile(fi, here) {
			continue
		}
		out[name] = wt.Path
	}
	return out
}

func (r *owedReader) ownNames() []string {
	names := make([]string, 0, len(r.own))
	for n := range r.own {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// shortObject is an object name as the person compares it: its first twelve
// characters, or "an unknown commit" when it is not known.
func shortObject(sha string) string {
	if sha == "" {
		return "an unknown commit"
	}
	if len(sha) > 12 {
		sha = sha[:12]
	}
	return sha
}

// fetchedAt names when the default branch was last fetched.
func (r *owedReader) fetchedAt() string {
	if r.def != "" {
		if out, err := r.git("reflog", "show", "-n", "1", "--format=%ct", r.def, "--"); err == nil {
			if s, err := strconv.ParseInt(strings.TrimSpace(out), 10, 64); err == nil && s > 0 {
				return showTime(time.Unix(s, 0))
			}
		}
	}
	t := claim.LastFetchedContext(r.ctx, r.root)
	if !t.IsZero() {
		return showTime(t)
	}
	r.cutShort(true)
	return "an unknown time"
}

// stackWalk bounds how far back diskStackBase looks in a branch's own
// history (its commits not in the last-fetched default branch).
const stackWalk = 1000

// stackIndex is what diskStackBase reads once a check, so finding every own
// branch's base takes a fixed number of git calls a branch rather than one a
// pair: the own branches by their current head, and by each tip their reflog
// set other than by creating the branch. It indexes the own branches as
// findOwn found them, before scope left out what another live session holds:
// a branch a peer holds is not owed here, but this session's branch cut from
// it is still stacked on it, and judged by the clearing rule.
type stackIndex struct {
	heads map[string][]string // a commit -> the own branches whose head it is
	tips  map[string][]string // a commit -> the own branches it was a set tip of
	// supersededBy is an own branch -> the re-cuts that supersede it as a
	// stacking base (supersede).
	supersededBy map[string][]string
}

func (r *owedReader) stackIdx() *stackIndex {
	if r.stacks != nil {
		return r.stacks
	}
	idx := &stackIndex{heads: map[string][]string{}, tips: map[string][]string{}}
	made := map[string][]string{}
	for _, name := range r.baseNames {
		c, ok := r.branches[name]
		if !ok {
			continue
		}
		if r.cutShort(true) {
			// An index cut short can miss a base, which reads as none.
			continue
		}
		idx.heads[c.head] = append(idx.heads[c.head], name)
		rl := r.reflogTips(name)
		if !rl.ok {
			continue
		}
		for _, t := range rl.tips {
			idx.tips[t.commit] = append(idx.tips[t.commit], name)
			if t.made {
				made[t.commit] = append(made[t.commit], name)
			}
		}
	}
	// A tip several branches' reflogs name belongs to the branches that made
	// it: one that only moved onto it (a fast-forward, a reset, a rebase)
	// took it from the other.
	for h, names := range made {
		if len(idx.tips[h]) > len(names) {
			idx.tips[h] = names
		}
	}
	idx.supersededBy = r.supersede()
	r.stacks = idx
	return idx
}

// reflogTip is one commit a branch's reflog set it to other than by creating
// the branch, and whether the branch made it rather than moved onto it.
type reflogTip struct {
	commit string
	made   bool
}

// reflogRead is a branch's reflog as reflogTips read it: its tips newest
// first, each once, and whether it was read at all.
type reflogRead struct {
	tips []reflogTip
	set  map[string]bool
	ok   bool
}

// reflogTips is the branch name's reflog, read once a check: each commit it
// set the branch to other than by creating it, newest first, each once. The
// commit a branch was created at is the other branch's, whatever else the
// reflog says of it: a reset back to it names it again. Not ok when git
// cannot read it, the deadline passed included.
func (r *owedReader) reflogTips(name string) reflogRead {
	if rl, ok := r.reflogs[name]; ok {
		return rl
	}
	if r.reflogs == nil {
		r.reflogs = map[string]reflogRead{}
	}
	var rl reflogRead
	out, err := r.git("reflog", "show", "-n", "1000", "--format=%H%x09%gs", "refs/heads/"+name, "--")
	if err == nil {
		rl.ok, rl.set = true, map[string]bool{}
		lines := strings.Split(out, "\n")
		seen := map[string]bool{}
		for _, line := range lines {
			if h, msg, _ := strings.Cut(line, "\t"); strings.HasPrefix(msg, "branch: Created from") {
				seen[h] = true
			}
		}
		for _, line := range lines {
			h, msg, _ := strings.Cut(line, "\t")
			if h == "" || seen[h] {
				continue
			}
			seen[h] = true
			rl.set[h] = true
			rl.tips = append(rl.tips, reflogTip{commit: h, made: !movedOnto(msg)})
		}
	}
	r.reflogs[name] = rl
	return rl
}

// cutFrom reports whether branch b was cut from branch a: b's own history
// holds a commit a's reflog set other than by creating it. False when either
// cannot be read, the deadline passed included, so what cannot be proved is
// never admitted.
func (r *owedReader) cutFrom(b, a string) bool {
	rb, ok := r.branches[b]
	if !ok {
		return false
	}
	rl := r.reflogTips(a)
	if !rl.ok || len(rl.set) == 0 {
		return false
	}
	history, ok := r.ownHistory(rb.head)
	if !ok {
		return false
	}
	for _, h := range history {
		if rl.set[h] {
			return true
		}
	}
	return false
}

// supersede is, for each branch a store worktree was added on, the re-cuts
// that supersede it as a stacking base (iss-2612011425290581): a branch
// checked out now in that worktree and proved cut from it (r.recut, which
// readRecuts admits only on that proof), while the branch itself is checked
// out in no worktree. It was replaced in its worktree, not built on, so a
// merge from it brings the re-cut nothing it needs; diskStackBase never reads
// it as the base of the re-cut, nor of a branch holding the re-cut's head.
// Its own judgement is unchanged.
func (r *owedReader) supersede() map[string][]string {
	out := map[string][]string{}
	recuts := make([]string, 0, len(r.recut))
	for b := range r.recut {
		recuts = append(recuts, b)
	}
	sort.Strings(recuts)
	for _, b := range recuts {
		if a := r.recut[b]; r.checkedOut[a] == "" {
			out[a] = append(out[a], b)
		}
	}
	return out
}

// ownHistory is head's own history, its commits not in the last-fetched
// default branch, newest first in topological order and at most stackWalk of
// them; false when git cannot say.
func (r *owedReader) ownHistory(head string) ([]string, bool) {
	args := []string{"rev-list", "--topo-order", "-n", strconv.Itoa(stackWalk), head}
	if r.defTip != "" {
		args = append(args, "--not", r.defTip)
	}
	out, err := r.git(append(args, "--")...)
	if err != nil {
		return nil, false
	}
	return strings.Fields(out), true
}

// movedOnto says whether a reflog line records a move of the branch onto a
// commit that already existed (a fast-forward, a reset, a rebase), rather
// than a commit the branch made itself. A line it cannot tell counts as made.
func movedOnto(msg string) bool {
	switch {
	case strings.HasPrefix(msg, "merge ") && strings.HasSuffix(msg, ": Fast-forward"),
		strings.HasPrefix(msg, "pull") && strings.HasSuffix(msg, ": Fast-forward"),
		strings.HasPrefix(msg, "reset: moving to "),
		strings.HasPrefix(msg, "branch: Reset to "),
		strings.HasPrefix(msg, "rebase"):
		return true
	}
	return false
}

// diskStackBase is the nearest other own branch whose tip is in b's own
// history (an ancestor of b's head not in the last-fetched default branch),
// or nil. A base that has moved on since b was cut no longer has its tip
// there, so it is found too by a commit of b's own history that was the
// other branch's tip (its reflog set it there other than by creating the
// branch, which tells the base from a branch cut from it) and is still in
// its history. One walk of b's own history, newest first in topological
// order, finds the nearest; the reflogs are read once a check (stackIdx).
// A branch a re-cut supersedes (supersede) is never the base of that re-cut,
// nor of a branch whose own history holds the re-cut's head.
func (r *owedReader) diskStackBase(b *localBranch) *localBranch {
	history, ok := r.ownHistory(b.head)
	if !ok {
		return nil
	}
	idx := r.stackIdx()
	inHistory := make(map[string]bool, len(history))
	for _, h := range history {
		inHistory[h] = true
	}
	superseded := func(n string) bool {
		for _, s := range idx.supersededBy[n] {
			if s == b.name {
				return true
			}
			if c, ok := r.branches[s]; ok && inHistory[c.head] {
				return true
			}
		}
		return false
	}
	pick := func(names []string) *localBranch {
		for _, n := range names {
			if c, ok := r.branches[n]; ok && n != b.name && c.head != b.head && !superseded(n) {
				return c
			}
		}
		return nil
	}
	for _, h := range history {
		if c := pick(idx.heads[h]); c != nil {
			return c
		}
	}
	for _, h := range history {
		if h == b.head {
			continue
		}
		for _, n := range idx.tips[h] {
			c, ok := r.branches[n]
			if !ok || n == b.name || superseded(n) || r.ancestor(b.head, c.head) || !r.ancestor(h, c.head) {
				continue
			}
			return c
		}
	}
	return nil
}

// baseTipOnDisk is a base branch's tip as it stands on disk: the local branch,
// else its remote-tracking ref.
func (r *owedReader) baseTipOnDisk(base string) string {
	if b, ok := r.branches[base]; ok {
		return b.head
	}
	out, err := r.git("rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+base+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func (r *owedReader) lanePassed(branch, head string) (isLane, passed bool) {
	ls, ok := r.lanes[branch]
	if !ok {
		return false, false
	}
	for _, v := range ls.reviews {
		if v.head == head && v.pass {
			return true, true
		}
	}
	return true, false
}

func (r *owedReader) add(i OwedItem) { r.items = append(r.items, i) }

// branchItems judges each own branch: failing and behind pull requests,
// stacked branches by the clearing rule, and unpushed commits.
func (r *owedReader) branchItems() {
	r.stackBase = map[string]string{}
	r.mergedConfl = map[string]int{}
	names := r.ownNames()
	for i, name := range names {
		if r.expired() {
			r.ranOut(fmt.Sprintf("%d of %d own branches (from %s on)", len(names)-i, len(names), shownName(name)))
			return
		}
		b := r.branches[name]
		head := ""
		if b != nil {
			head = b.head
		}
		var p pullRequest
		hasPR := false
		if r.away && r.list.read {
			p, hasPR = r.list.byHead(name, r.person)
			if hasPR && head == "" {
				head = p.HeadRefOid
			}
		}
		if r.away {
			r.forgeItems(name, b, head, p, hasPR)
		}
		if b != nil && r.unpushed(b) {
			r.add(OwedItem{Kind: OwedUnpushed, Capped: true, Branch: name, Head: head,
				ReplacedConflictPR: r.mergedConfl[name],
				Reason:             fmt.Sprintf("branch %s has commits not pushed", shownName(name))})
		}
	}
}

// addArming adds the arming of an own pull request a merge queue guards
// (queueUnarmed): the one owed step a release hold refuses (waitForCut).
func (r *owedReader) addArming(i OwedItem) {
	if r.armings == nil {
		r.armings = map[string]bool{}
	}
	r.armings[i.key()] = true
	r.add(i)
}

// forgeItems is the away half of a branch's judgement.
func (r *owedReader) forgeItems(name string, b *localBranch, head string, p pullRequest, hasPR bool) {
	// Stacked: its pull request's base is not the default branch, or, with no
	// pull request read, its nearest own ancestor branch is not in the
	// default branch.
	base, baseTip := "", ""
	switch {
	case hasPR && p.BaseRefName != "" && p.BaseRefName != r.defName:
		base, baseTip = p.BaseRefName, r.baseTipOnDisk(p.BaseRefName)
	case !hasPR && b != nil:
		if sb := r.diskStackBase(b); sb != nil {
			base, baseTip = sb.name, sb.head
		}
	}
	if base != "" {
		r.stackBase[name] = baseTip
		r.stacked(name, head, base, baseTip, p, hasPR)
		return
	}
	if hasPR {
		if p.checks() == checksFailing {
			r.add(OwedItem{Kind: OwedFailing, Capped: true, Branch: name, PR: p.Number, Head: head,
				Reason: fmt.Sprintf("pull request #%d (%s) is failing its checks: fix them", p.Number, shownName(name))})
		}
		switch strings.ToUpper(p.MergeStateStatus) {
		case "BEHIND":
			reason := fmt.Sprintf("pull request #%d (%s) is behind its base: merge it in", p.Number, shownName(name))
			switch r.queueKeepsCurrent(p, head) {
			case queueArmed, queueCutShort, queueStacked:
				return
			case queueUnarmed:
				r.addArming(OwedItem{Kind: OwedBehind, Capped: true, Branch: name, PR: p.Number, Head: head,
					Reason: fmt.Sprintf("pull request #%d (%s) is behind its base, which a merge queue guards, and auto-merge is not armed: arm it", p.Number, shownName(name))})
				return
			}
			r.add(OwedItem{Kind: OwedBehind, Capped: true, Branch: name, PR: p.Number, Head: head, Reason: reason})
		case "DIRTY":
			if r.mergedLocally(b, p) {
				// Only the push is left; branchItems owes it as the unpushed
				// item, which a running preflight or a full gate excuses.
				// The item says it replaced the forge's conflict, for a
				// hand-back to name.
				r.mergedConfl[name] = p.Number
				return
			}
			r.add(OwedItem{Kind: OwedBehind, Capped: true, Branch: name, PR: p.Number, Head: head,
				Reason: fmt.Sprintf("pull request #%d (%s) conflicts with its base: merge it in and resolve the conflicts", p.Number, shownName(name))})
		case "UNKNOWN", "":
			r.unreadNote("the merge state of pull request #%d (%s) was not read (the forge has not computed it)", p.Number, shownName(name))
		}
		return
	}
	// The listing failed: a pushed branch is compared on disk with the
	// last-fetched default branch, naming when it was fetched.
	if !r.list.read && b != nil && b.upstream != "" && !b.upstreamGone && r.defTip != "" && r.notAncestor(r.defTip, b.head) {
		r.add(OwedItem{Kind: OwedBehind, Capped: true, Branch: name, Head: head,
			Reason: fmt.Sprintf("%s is behind %s as last fetched (fetched %s), compared on disk because the pull requests were not read: merge it in",
				shownName(name), r.shownDefaultRef(), r.fetchedAt())})
	}
}

// mergedLocally reports whether a pull request the forge reports as
// conflicting (DIRTY) has already been merged on the local branch, so that
// only the push is left: the local head strictly descends from the pull
// request's head and holds, as an ancestor, the default branch's tip as last
// fetched (r.defTip, the tip the hand-back reads too), and it is unpushed,
// which branchItems then owes as the unpushed item. It tests ancestry only:
// the preflight and the forge judge whether the merge is clean. After the
// push the forge judges again, so a base that moved since the last fetch
// brings the conflict item back once the local head equals the pull request's
// head.
func (r *owedReader) mergedLocally(b *localBranch, p pullRequest) bool {
	if b == nil || r.defTip == "" || !gitutil.IsFullSHA(p.HeadRefOid) || b.head == p.HeadRefOid {
		return false
	}
	return r.ancestor(p.HeadRefOid, b.head) && r.ancestor(r.defTip, b.head) && r.unpushed(b)
}

// queueStanding is what a merge queue makes of a behind pull request.
type queueStanding int

const (
	// queueNone: no queue is known to keep it current, so it is owed a merge.
	queueNone queueStanding = iota
	// queueArmed: the queue tests it against the latest base itself.
	queueArmed
	// queueUnarmed: a queue guards its base, but nobody has armed it.
	queueUnarmed
	// queueCutShort: a queue read the check's deadline ended cannot say, so
	// it owes nothing, and the reading is marked cut short.
	queueCutShort
	// queueStacked: nobody armed it, but its branch carries commits of
	// another queued or armed pull request that are not on the default
	// branch, so land refuses to arm it (iss-2611262226253325): it is
	// waiting on that base, named in a note, and owed nothing on its
	// account.
	queueStacked
)

// queueKeepsCurrent decides a behind pull request in a repository whose
// default branch a merge queue guards (iss-2610311339274372,
// dcn-2611081501502395). A queue tests every entry against the latest base, so
// merging the base in only moves the head and voids its receipts: a pull
// request into the default branch, not a draft, that is armed or already
// queued is not owed a merge (queueArmed), and one nobody armed is owed its
// arming instead (queueUnarmed). A draft, any other base, and a queue the
// forge's live rules do not prove read as before (queueNone), each read that
// fails, is late or cannot be read named in a note; a queued listing that
// fails leaves the pull request unarmed, so it stays owed. Either read the
// check's own deadline ended owes nothing (queueCutShort), as the receipt
// and ancestry reads do, and marks the reading cut short. One nobody armed
// whose branch, at head, carries commits of another armed or queued pull
// request that are not on the default branch is the one land refuses to arm
// (stackedOnArmed): it waits on that base (queueStacked). A stacked base never
// reaches here: stacked judges it, and a conflict and failing checks are owed
// apart from it.
func (r *owedReader) queueKeepsCurrent(p pullRequest, head string) queueStanding {
	if p.IsDraft || r.defName == "" || p.BaseRefName != r.defName || r.forge == nil {
		return queueNone
	}
	if !r.queueRead {
		r.queueRead = true
		r.queue = readQueueRule(r.ctx, r.forge, r.root, r.defName, r.rulesDeadline)
		switch {
		case r.cutShort(r.queue.unread != ""):
			r.queueCut = true
			r.note("whether a merge queue guards %s was not read from the forge: the check's deadline ended; the read's last answer: %s; so a pull request behind it is owed nothing on that account", r.shownDefault(), r.queue.unread)
		case r.queue.unread != "":
			r.note("whether a merge queue guards %s was not read from the forge (%s), so a pull request behind it is owed a merge as before", r.shownDefault(), r.queue.unread)
		}
	}
	if r.queueCut {
		return queueCutShort
	}
	if !r.queue.queue {
		return queueNone
	}
	if p.armed() {
		return queueArmed
	}
	if !r.armedRead {
		r.armedRead = true
		r.armedInto = readArmedInto(r.ctx, r.forge, r.root, r.defName, r.rulesDeadline)
		switch {
		case r.cutShort(r.armedInto.unread != ""):
			r.queueCut = true
			r.note("which pull requests into %s are already in its merge queue was not read from the forge: the check's deadline ended; the read's last answer: %s; so a behind one not armed is owed nothing on that account", r.shownDefault(), r.armedInto.unread)
		case r.armedInto.unread != "":
			r.note("which pull requests into %s are already in its merge queue was not read from the forge (%s), so each behind one not armed is owed its arming", r.shownDefault(), r.armedInto.unread)
		case !r.armedInto.complete:
			r.note("the forge listed a page of the pull requests into %s and more follow, so a behind one not on it and not armed is owed its arming", r.shownDefault())
		}
	}
	if r.queueCut {
		return queueCutShort
	}
	if r.armedInto.armed[p.Number] {
		return queueArmed
	}
	return r.stackedOnArmed(p, head)
}

// stackedOnArmed applies land's stacked check (landing.SharesCommitsContext,
// the one land asks before it arms) to a behind pull request nobody armed:
// one whose branch shares a commit not on the default branch with another
// armed or queued pull request is waiting on that base (queueStacked), said
// in a note, since land refuses to arm it until the base merges. land judges
// the share against the default branch as just fetched, and nothing fetches
// here, so a share found against the default branch as last fetched is
// checked against the forge's head of it (defaultHeadNow): the same head, it
// stands; a later one this checkout holds, it is judged again against that.
// A forge head this checkout does not hold, or not read, a base head the
// forge did not name as a commit or this checkout does not hold, a share git
// cannot read, or no default branch read proves nothing, so the pull request
// stays owed its arming as before (queueUnarmed), said in a note; a read the
// check's deadline ended owes nothing and marks the reading cut short
// (queueCutShort), as the other queue reads do.
func (r *owedReader) stackedOnArmed(p pullRequest, head string) queueStanding {
	if r.defTip == "" || len(r.armedInto.order) == 0 {
		return queueUnarmed
	}
	if gitutil.IsFullSHA(p.HeadRefOid) && r.holds(p.HeadRefOid) {
		head = p.HeadRefOid
	}
	if head == "" {
		return queueUnarmed
	}
	name := termsafe.Sanitize(shownName(p.HeadRefName))
	unarmed := func(unread []string) queueStanding {
		if len(unread) > 0 {
			r.note("whether pull request #%d (%s) carries commits of another armed or queued pull request was not read (%s), so it is owed its arming as before",
				p.Number, name, strings.Join(unread, "; "))
		}
		return queueUnarmed
	}
	var others []int
	for _, n := range r.armedInto.order {
		if n != p.Number {
			others = append(others, n)
		}
	}
	on, unread, cut := r.sharedWith(others, head, r.defTip)
	if cut {
		return queueCutShort
	}
	if len(on) == 0 {
		return unarmed(unread)
	}
	tip, why := r.defaultHeadNow()
	switch {
	case why == "" && tip != r.defTip:
		// The forge's default branch has moved on since the last fetch:
		// judged again against it, as land judges after its fetch.
		var again []string
		on, again, cut = r.sharedWith(on, head, tip)
		if cut {
			return queueCutShort
		}
		unread = append(unread, again...)
	case r.defHeadCut:
		return queueCutShort
	case why != "":
		return unarmed(append(unread, why))
	}
	if len(on) == 0 {
		return unarmed(unread)
	}
	named := make([]string, 0, len(on))
	for _, n := range on {
		named = append(named, r.armedNamed(n))
	}
	r.note("pull request #%d (%s) is waiting on its base: its branch carries commits of %s not on %s, so land arms it only once that base merges, or once it is rebased onto %s without them",
		p.Number, name, strings.Join(named, ", "), r.shownDefault(), r.shownDefault())
	return queueStacked
}

// sharedWith is which of the armed or queued pull requests nums share a
// commit with head that is not on tracking, and what could not be read of
// the rest; cut when the check's deadline ended a read, the reading then
// marked cut short.
func (r *owedReader) sharedWith(nums []int, head, tracking string) (on []int, unread []string, cut bool) {
	for _, n := range nums {
		other := r.armedInto.heads[n]
		if other == "" {
			unread = append(unread, fmt.Sprintf("#%d's head, which the forge did not name as a commit", n))
			continue
		}
		if !r.holds(other) {
			if r.cutShort(true) {
				return nil, nil, true
			}
			unread = append(unread, fmt.Sprintf("#%d's head %s, which this checkout does not hold", n, other[:12]))
			continue
		}
		shared, err := landing.SharesCommitsContext(r.ctx, r.root, tracking, other, head)
		if err != nil {
			if r.cutShort(true) {
				return nil, nil, true
			}
			unread = append(unread, fmt.Sprintf("what it shares with #%d, which git could not say", n))
			continue
		}
		if shared {
			on = append(on, n)
		}
	}
	return on, unread, false
}

// defaultHeadNow is the default branch's head as the forge answers it,
// read once a check under RulesetDeadline (readDefaultHead), and why it
// cannot stand for the default branch here instead: not read, or a commit
// this checkout does not hold. A read the check's deadline ended marks the
// reading cut short (defHeadCut).
func (r *owedReader) defaultHeadNow() (string, string) {
	if !r.defHeadRead {
		r.defHeadRead = true
		head, why := readDefaultHead(r.ctx, r.forge, r.root, r.defName, r.rulesDeadline)
		r.defHeadCut = r.cutShort(why != "")
		switch {
		case why != "":
			r.defHeadWhy = "the forge's head of " + r.shownDefault() + " was not read: " + why
		case head != r.defTip && !r.holds(head):
			r.defHeadWhy = fmt.Sprintf("the forge's %s is at %s, which this checkout does not hold, so what %s holds now was not read", r.shownDefault(), head[:12], r.shownDefault())
		}
		r.defHead = head
	}
	return r.defHead, r.defHeadWhy
}

// holds reports whether the checkout holds the commit sha, under the check's
// ctx.
func (r *owedReader) holds(sha string) bool {
	_, err := r.git("cat-file", "-e", sha+"^{commit}")
	return err == nil
}

// armedNamed names armed or queued pull request n as a note says it: its
// number, its branch and whether it is queued or armed.
func (r *owedReader) armedNamed(n int) string {
	ref := termsafe.Sanitize(shownName(strings.TrimSpace(r.armedInto.names[n])))
	if rs := []rune(ref); len(rs) > 80 {
		ref = string(rs[:80])
	}
	if ref == "" {
		ref = "an unnamed branch"
	}
	state := "armed"
	if r.armedInto.inQueue[n] {
		state = "in the merge queue"
	}
	return fmt.Sprintf("#%d (%s, %s)", n, ref, state)
}

// stacked applies the clearing rule (dcn-2610180936571036,
// dcn-2610181003488355): a branch stacked on a change still open is owed while
// it is behind its base, failing, with a review outstanding, or not verified;
// otherwise only its landing waits for its base.
func (r *owedReader) stacked(name, head, base, baseTip string, p pullRequest, hasPR bool) {
	var needs []string
	capped := false
	need := func(what string, forgeOnly bool) {
		needs = append(needs, what)
		capped = capped || !forgeOnly
	}
	notVerified := ""
	checks := checksNone
	if hasPR {
		checks = p.checks()
		switch strings.ToUpper(p.MergeStateStatus) {
		case "BEHIND", "DIRTY":
			need("the merge from its base", false)
		case "UNKNOWN", "":
			r.unreadNote("the merge state of pull request #%d (%s) was not read (the forge has not computed it)", p.Number, shownName(name))
		}
		if checks == checksFailing {
			need("the fixes for its failing checks", false)
		}
		if strings.EqualFold(p.ReviewDecision, "CHANGES_REQUESTED") {
			need("the review (changes are requested)", false)
		}
	} else if baseTip != "" && r.notAncestor(baseTip, head) {
		need(fmt.Sprintf("the merge from its base (%s as it stands on disk)", shownName(base)), false)
	}
	if isLane, passed := r.lanePassed(name, head); isLane && !passed {
		need("the review of its head", false)
	}
	preflight := false
	switch {
	case r.receiptsMinted:
		if r.owesPreflight(head) {
			need("the preflight (no receipt names its head)", false)
			preflight = true
		}
	case hasPR && checks == checksPending:
		need("its checks, still running", true)
	case hasPR && checks == checksNone:
		need("verification (no checks reported, and no receipts are minted here)", false)
	case !hasPR:
		notVerified = "it was not verified: no receipts are minted here and it has no pull request read"
	}
	if len(needs) == 0 {
		if notVerified != "" {
			r.note("%s is waiting on its base %s; %s", shownName(name), shownName(base), notVerified)
		}
		return
	}
	reason := fmt.Sprintf("%s is stacked on %s, still open, and needs now: %s; only its landing waits for its base",
		shownName(name), shownName(base), strings.Join(needs, ", "))
	if notVerified != "" {
		reason += "; " + notVerified
	}
	r.add(OwedItem{Kind: OwedStacked, Capped: capped, Branch: name, PR: p.Number, Head: head, Reason: reason,
		PreflightOnly: preflight && len(needs) == 1})
}

// unpushed reports whether b holds commits not on its upstream, or, with no
// upstream configured, not in any remote-tracking ref and not already landed
// in the default branch (r.landed). A branch whose upstream is gone never
// counts, and neither does one the default branch has superseded
// (r.superseded), which a note names for the person to delete.
func (r *owedReader) unpushed(b *localBranch) bool { return r.unpushedBy(b, false) > 0 }

// unpushedCount is how many commits b holds that unpushed counts it by: those
// not on its upstream, or, with none configured, those in no remote-tracking
// ref; 0 whenever unpushed is false.
func (r *owedReader) unpushedCount(b *localBranch) int { return r.unpushedBy(b, true) }

// unpushedBy is unpushed's judgement, answering the count of commits not
// pushed when count is set, else only whether there is one (1), so the plain
// judgement never walks more history than its first such commit.
func (r *owedReader) unpushedBy(b *localBranch, count bool) int {
	if b.upstream != "" {
		if b.upstreamGone {
			return 0
		}
		out, err := r.git("rev-list", "--count", b.upstream+".."+b.head, "--")
		n, _ := strconv.Atoi(strings.TrimSpace(out))
		if err != nil || n == 0 {
			return 0
		}
		// A branch tracking the default branch itself, as one cut with -b
		// from it does, is never pushed there: its commits ahead of it may
		// be work another branch's pull request has already landed.
		if b.upstream == r.def && r.superseded(b) {
			return 0
		}
		return n
	}
	n := 1
	if count {
		out, err := r.git("rev-list", "--count", b.head, "--not", "--remotes", "--")
		if n, _ = strconv.Atoi(strings.TrimSpace(out)); err != nil || n == 0 {
			return 0
		}
	} else if out, err := r.git("rev-list", "-n", "1", b.head, "--not", "--remotes", "--"); err != nil || strings.TrimSpace(out) == "" {
		return 0
	}
	verdict := r.landed(b)
	if verdict != landedYes && r.superseded(b) {
		return 0
	}
	switch verdict {
	case landedYes:
		return 0
	case landedUnknown:
		if r.expired() {
			r.ranOut("whether " + shownName(b.name) + " has landed")
			return 0
		}
		r.unreadNote("%s is not counted as unpushed: it could not be told whether it has landed in %s.",
			shownName(b.name), r.defLabel())
		return 0
	}
	return n
}

// landedness is whether a branch's work is already in the default branch.
type landedness int

const (
	landedNo landedness = iota
	landedYes
	landedUnknown
)

// maxLandedOutput bounds the merge and patch reads of r.landed.
const maxLandedOutput = 1 << 20

// landed decides whether a branch with no upstream and commits in no remote
// branch has nonetheless landed in the default branch as last fetched: the
// usual shape of a branch pushed without -u, squash- or rebase-merged, and
// its remote branch deleted and pruned. Merging it into the default branch
// (`merge-tree --write-tree`, with the repository's merge drivers replaced by
// git's built-in merge, as the conflict probe pins them; it moves no ref and no
// file of a checkout, though git stores the objects the merge makes)
// changing nothing is landed, which covers a squash of several commits; a
// clean merge that changes the tree is not landed. A merge that conflicts,
// or fails, falls to `git cherry`: every commit already upstream by patch id
// ('-' lines only), and each confirmed by worktree.Rebased, which replays it on
// what the landed commit was made from and takes no range with a merge commit
// in it and nothing in a shallow repository, is landed, which covers a single
// commit main has edited over since; otherwise it cannot be told, as with a git
// older than 2.40, which cannot replay. No default branch to compare with
// cannot be told either.
func (r *owedReader) landed(b *localBranch) landedness {
	if r.defTip == "" || r.expired() {
		return landedUnknown
	}
	if overrides, err := gitutil.MergeDriverOverridesContext(r.ctx, r.root); err == nil {
		args := append(overrides, "-c", "merge.union.driver="+gitutil.BuiltinMergeDriver(),
			"merge-tree", "--write-tree", "--name-only", "--no-messages", "-z", r.defTip, b.head)
		out, conflicted, err := gitutil.RunCappedExitOneContext(r.ctx, r.root, maxLandedOutput, args...)
		if err == nil && !conflicted {
			tree, _, _ := strings.Cut(string(out), "\x00")
			tree = strings.TrimSpace(tree)
			defTree, terr := r.git("rev-parse", "--verify", "--quiet", r.defTip+"^{tree}")
			if gitutil.IsFullSHA(tree) && terr == nil {
				if tree == strings.TrimSpace(defTree) {
					return landedYes
				}
				return landedNo
			}
		}
	}
	out, err := gitutil.RunLimitedContext(r.ctx, r.root, maxLandedOutput, "cherry", r.defTip, b.head)
	if err != nil {
		return landedUnknown
	}
	lines := 0
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines++
		if !strings.HasPrefix(line, "- ") {
			return landedUnknown
		}
	}
	if lines == 0 {
		return landedUnknown
	}
	// `git cherry` takes an equal patch id for an equal change and names no
	// merge commit, so its yes is confirmed by content.
	if !worktree.Rebased(r.ctx, r.root, r.defTip, b.head) {
		return landedUnknown
	}
	return landedYes
}

// maxSupersededPaths bounds how many paths a branch may change and still be
// read for r.superseded: each is a pathspec on one git command line.
const maxSupersededPaths = 2000

// superseded reports whether every change b makes since its merge base with
// the default branch, as last fetched, is already recorded in a commit the
// default branch contains: for each path b changes (read without rename
// detection, so a move is a delete and an add), some commit after the merge
// base reachable from the default branch, a merge's result against its first
// parent included, wrote that path with exactly b's mode and object, or
// deleted it as b does. Deleting b then loses none of its final content: only
// its own commits, their messages and any state a later commit of its own
// overwrote, which the default branch's history may not hold. That is not the claim that the default branch's tip ever
// held b's content: a commit inside a pull request that merged counts, so a
// change the pull request recorded and then dropped or moved before merging
// counts as recorded, and the merge that dropped it was the reviewed decision.
// The usual shape is a records branch whose records another branch's pull
// request landed, moving some before it merged, and which the ledger has since
// edited, moved or resolved (iss-2611160240149245): b's older copies change
// the merged tree and its commits carry other patch ids, so r.landed cannot
// call it landed. The test is never a guess from paths both sides touched: a
// change, to content or mode, that no commit the default branch contains ever
// wrote at that path keeps b from being superseded. When it is, a note names
// it for the person to delete. Any read that fails or runs past its bound, no
// default branch, or a branch changing more than maxSupersededPaths paths
// reads as not superseded, leaving the verdict as it was.
func (r *owedReader) superseded(b *localBranch) bool {
	if r.defTip == "" || r.expired() {
		return false
	}
	base, err := r.git("merge-base", r.defTip, b.head)
	base = strings.TrimSpace(base)
	if err != nil || !gitutil.IsFullSHA(base) || base == b.head {
		return false
	}
	out, err := gitutil.RunCappedContext(r.ctx, r.root, maxLandedOutput,
		"diff", "--no-renames", "--no-ext-diff", "--no-textconv", "--raw", "--no-abbrev", "-z", base, b.head, "--")
	if err != nil {
		return false
	}
	changes := rawChanges(out)
	if len(changes) == 0 || len(changes) > maxSupersededPaths {
		return false
	}
	args := []string{"--literal-pathspecs", "log", "--no-renames", "--no-ext-diff", "--no-textconv", "--raw", "--no-abbrev",
		"-z", "--format=", "--diff-merges=first-parent", base + ".." + r.defTip, "--"}
	for _, c := range changes {
		args = append(args, c.path)
	}
	out, err = gitutil.RunCappedContext(r.ctx, r.root, maxLandedOutput, args...)
	if err != nil {
		return false
	}
	made := map[rawChange]bool{}
	for _, c := range rawChanges(out) {
		made[c] = true
	}
	for _, c := range changes {
		if !made[c] {
			return false
		}
	}
	r.note("%s is superseded, not owed a push: every change it makes, to each path's exact content and mode, is already in a commit %s contains, so the person may delete it and lose none of its final content",
		shownName(b.name), r.defLabel())
	return true
}

// rawChange is one path's change in git's raw diff form: the path, and the
// mode and object it ends as, all zeros for a deletion. The mode is part of
// what a change writes, so a change of mode alone is a change of its own.
type rawChange struct{ path, mode, blob string }

// rawChanges reads `--raw -z` output, a diff's or a log's (with an empty
// format): each change is a header, ":<modes> <old> <new> <status>", then
// its path, NUL-separated. With rename detection off no change carries a
// second path. A header without a full object name, or a status naming a
// rename or a copy, is skipped with its path.
func rawChanges(out string) []rawChange {
	var changes []rawChange
	fields := strings.Split(out, "\x00")
	for i := 0; i+1 < len(fields); i++ {
		head := strings.TrimLeft(fields[i], "\n")
		if !strings.HasPrefix(head, ":") {
			continue
		}
		path := fields[i+1]
		i++
		f := strings.Fields(head)
		if len(f) != 5 || !gitutil.IsFullSHA(f[3]) || strings.ContainsAny(f[4][:1], "RC") {
			continue
		}
		changes = append(changes, rawChange{path: path, mode: f[1], blob: f[3]})
	}
	return changes
}

// defLabel names the default branch as last fetched, for a note.
func (r *owedReader) defLabel() string {
	if r.def == "" {
		return "the default branch"
	}
	return r.shownDefaultRef() + " as last fetched"
}

// shownDefault and shownDefaultRef are the default branch's name and its ref as
// last fetched, each as one word (shownName), for a note or a reason. Git and
// the forge are given the raw name.
func (r *owedReader) shownDefault() string { return shownName(r.defName) }

func (r *owedReader) shownDefaultRef() string { return shownName(gitutil.ShortRef(r.def)) }

// reservationItems judges this copy's live reservations: a renewal due
// halfway between the latest claim or renewal and the expiry, and, while away
// with the listing read, work no open pull request carries (a release
// subject, which no pull request carries, aside).
func (r *owedReader) reservationItems() {
	for _, res := range r.mine {
		// A reservation only another live session's runs are for is that
		// session's to renew and to carry (holders.go).
		if r.heldRes[res.Record] != "" {
			continue
		}
		half := claim.HalfThroughAt(res)
		if r.nextRenewal.IsZero() || half.Before(r.nextRenewal) {
			r.nextRenewal = half
		}
		need := half
		if !r.now.Before(half) {
			need = res.EffectiveExpiry
		}
		if r.wakeBy.IsZero() || need.Before(r.wakeBy) {
			r.wakeBy = need
		}
		if !r.now.Before(half) {
			r.add(OwedItem{Kind: OwedRenewal, Record: res.Record,
				Reason: fmt.Sprintf("the reservation of %s is due for renewal (it lapses %s): renew it with `abcd reserve %s`",
					res.Record, showTime(res.EffectiveExpiry), shellWord(res.Record))})
		}
		if !r.away || !r.list.read || strings.HasPrefix(res.Record, "rel-") {
			continue
		}
		carried := false
		for _, p := range r.list.prs {
			// Only a pull request findOwn would count carries: in this
			// repository, and the person's.
			if p.IsCrossRepository || !r.list.authoredBy(p, r.person) {
				continue
			}
			if r.prLinks(p, res.Record, r.own[p.HeadRefName]) {
				carried = true
				break
			}
		}
		if !carried && !r.list.truncated {
			r.add(OwedItem{Kind: OwedUncarried, Capped: true, Record: res.Record,
				Reason: fmt.Sprintf("no open pull request carries the work of %s yet: finish it and open one", res.Record)})
		}
	}
}

// handBack is the one hand-back (dcn-2610181035355741): only with
// --hold-pushes, a queued step naming an own branch hands back that branch's
// unpushed item, while its head contains its base's last-fetched tip and a
// preflight receipt names it where the repository mints receipts. Each is
// moved from the owed items to r.handed for the verdict, which accepts it;
// the stop hook records what the verdict accepted, once per branch and head,
// so the reader records nothing.
func (r *owedReader) handBack() {
	if !r.away || !r.rec.HoldPushes || r.rec.OpenCount() == 0 || !r.receiptsMinted {
		return
	}
	kept := r.items[:0]
	for _, it := range r.items {
		if it.Kind != OwedUnpushed || !r.queued(it.Branch) {
			kept = append(kept, it)
			continue
		}
		baseTip := r.defTip
		if t, ok := r.stackBase[it.Branch]; ok {
			baseTip = t
		}
		if baseTip == "" || !r.ancestor(baseTip, it.Head) || !r.hasReceipt(it.Head) {
			kept = append(kept, it)
			continue
		}
		if it.ReplacedConflictPR != 0 {
			// The merge was judged against the default branch as last
			// fetched, which may be stale: the hand-back says so.
			it.Reason = fmt.Sprintf("branch %s has commits not pushed; the forge reported pull request #%d conflicting with its base, and the merge is checked only against %s at %s as last fetched, which may differ from the base the forge judged (that ref last moved %s)",
				BranchWord(it.Branch, 128), it.ReplacedConflictPR, r.shownDefaultRef(), shortObject(r.defTip), r.fetchedAt())
		}
		r.handed = append(r.handed, it)
	}
	r.items = kept
}

// holdViewWindow bounds how old the reservations as last fetched may be for a
// release hold read from them to leave an arming out of the owed work
// (waitForCut). Nothing on the stop path fetches them, so the older the view,
// the likelier the tag has reached origin since and the hold has ended, and a
// session would wait on a cut already made. An idle wake fires within
// IdleCeiling, an hour, its lateness counted inside it (qualifyingWake), so a
// session waiting on the cut with nothing else owed is checked at least once
// an hour: a view stands for two hours after its fetch, and the session is
// told to fetch again at its first check after that, by two hours and one
// wake after the fetch at the latest. An older view, or none stamped, keeps
// the arming owed, as before.
const holdViewWindow = 2 * time.Hour

// holdRefCap bounds how many release reservations, as last fetched, the stop
// check judges the release hold from (waitForCut). Anyone who can push to
// origin can push a reservation ref, and the judgement reads every release
// tip listed, so the count is a pusher's to choose, not the person's. The
// tips are read in one batch of three git calls, but a tip the batch does not
// answer (past the object bound, or out of shape) is read on its own in up to
// three more, so in each checkout judged the judgement's git calls grow with
// this count by three a tip at most, beside the fixed calls every view makes.
// A tip dated ahead reads its kept first sighting from the local tier, with
// one tracked check for every sighting in the checkout, not one a tip. Releases
// are cut one at a time, and a cut's reservation is released at its tag and
// cleared by the sweep after it, so an honest checkout lists one, or a few
// spent ones not yet swept; sixteen leaves room for those. Past it the hold
// is not judged and the arming stays owed, said in a note. The judgement
// lists no worktree (claim.MergeHoldsContext names no sibling copy), so its
// cost does not grow with the worktrees the repository has; the worktrees it
// is made in are bounded by holdWorktreeCap.
const holdRefCap = 16

// holdWorktreeCap bounds the other worktrees the stop check judges the
// release hold in (waitForCut), one for each worktree an armed branch is
// checked out in, in the order the armings were found. Each costs a fetch
// stamp and a view of the release reservations, the calls holdRefCap bounds,
// so three keep the judgement well inside the check's deadline while
// covering the few worktrees a session's own pull requests waiting on one cut
// sit in. An arming whose branch is checked out in a worktree past it stays
// owed, said in a note.
const holdWorktreeCap = 3

// maxNoteBranch bounds the bytes of a branch name a release-hold note shows,
// and maxHeldNamed the pull requests it names, so the note's own words (when
// the reservations were fetched, abcd peers) stay within the maxReasonNote
// bytes the stop's reason gives each note however long the names run.
const maxNoteBranch = 48

// waitForCut leaves the arming of an own pull request (addArming) out of the
// owed work while a release being cut holds its merge (iss-2612021123210747):
// `abcd land` arms and queues nothing then, so a stop that owed the arming
// would ask for what land refuses, and hold a session waiting for the tag
// wake after wake. Only the arming waits. A push, a merge-in, the fixes for
// failing checks and a conflict stay owed: a branch may still be pushed during
// a cut, and a change ready mid-cut is handed to the cutting session as a pull
// request.
//
// The hold is the one land judges (claim.MergeHoldsContext, the judgement of
// claim.MergeHolds that land makes after its fetch), read from the
// reservations as last fetched, with no network and nothing written. land
// judges it for the checkout it runs in, whichever worktree has the branch
// checked out (commands/land.md), so an arming waits only while the hold holds
// this copy and, for a branch checked out in another worktree, that worktree
// too: the copy cutting the release is not held, and an arming it may make
// stays owed. The stop check keeps no first sighting in any worktree, so a
// release dated ahead of this clock that the copy judged has not sighted holds
// nothing here and the arming stays owed, said in a note; land, which keeps
// one, judges it in full. The note an arming waits under names the pull
// requests waiting, when the reservations were fetched and `abcd peers` to
// fetch them again, then each release holding, its holder, until when and
// what ends it. The view is dated by the newest fetch stamp of the copies
// judged (newestFetch): one older than holdViewWindow, or none stamped, is
// not trusted, and more than holdRefCap release reservations are not judged:
// the arming stays owed, said in a note. A hold that cannot be read leaves
// the arming owed, said in a note, and so does a copy whose kept first
// sightings could not be trusted (claim.ErrSightingsUntrusted): the stop
// check judges no hold there rather than count a release from its own date.
func (r *owedReader) waitForCut() {
	var armed []OwedItem
	for _, it := range r.items {
		if r.armings[it.key()] {
			armed = append(armed, it)
		}
	}
	if len(armed) == 0 {
		return
	}
	// The order is the bound. The fetch stamps are read first (newestFetch),
	// so a view too old to trust reads no reservation at all; then the release
	// reservations are counted, with one listing that stops past holdRefCap;
	// only then is the hold judged, its tip reads bounded by that count. Every
	// git these start runs under the check's ctx (claim.LastFetchedContext, r.git,
	// claim.MergeHoldsContext, which reads the reader's identity under it too
	// and lists no worktree) and none starts once it has ended, so the
	// judgement ends with the check's deadline; a read the deadline ends marks
	// the reading cut short and leaves the arming owed.
	if r.expired() {
		r.cutShort(true)
		return
	}
	// The other worktrees judged, holdWorktreeCap at most; an arming checked
	// out in one past them stays owed.
	var wts, past []string
	for _, it := range armed {
		wt := r.checkedOut[it.Branch]
		if wt == "" || sameDir(wt, r.root) || slices.Contains(wts, wt) || slices.Contains(past, wt) {
			continue
		}
		if len(wts) < holdWorktreeCap {
			wts = append(wts, wt)
		} else {
			past = append(past, wt)
		}
	}
	fetched, ok := r.newestFetch(append([]string{r.root}, wts...))
	if !ok {
		return
	}
	switch {
	case fetched.IsZero():
		r.note("whether a release cut holds the arming of %s is not read: no fetch of the reservations is stamped here or in a worktree the branch is in (one dated ahead of this clock counts as none), so the arming is owed as before; run abcd peers to fetch them",
			prList(armed))
		return
	case r.now.Sub(fetched) > holdViewWindow:
		r.note("whether a release cut holds the arming of %s is not read: the reservations were last fetched %s, more than %d hours ago, too old to trust, so the arming is owed as before; run abcd peers to fetch them again",
			prList(armed), showTime(fetched), int(holdViewWindow/time.Hour))
		return
	}
	refs, err := r.git("for-each-ref", "--count="+strconv.Itoa(holdRefCap+1), "--format=%(refname)", claim.ReleaseTracking, claim.LegacyReleaseTracking)
	if err != nil {
		if !r.cutShort(true) {
			r.note("the release reservations as last fetched could not be listed, so the arming of %s is owed as before", prList(armed))
		}
		return
	}
	if len(strings.Fields(refs)) > holdRefCap {
		r.note("whether a release cut holds the arming of %s is not read: more than %d release reservations are listed as last fetched, more than cuts leave, so the stop check does not judge them and the arming is owed as before; abcd peers --list names them",
			prList(armed), holdRefCap)
		return
	}
	read := r.mergeHold
	if read == nil {
		read = func(ctx context.Context, root string, now time.Time) (claim.MergeHold, error) {
			return claim.MergeHoldsContext(ctx, root, now, claim.Options{Home: r.home, Now: func() time.Time { return now }})
		}
	}
	m, err := read(r.ctx, r.root, r.now)
	if err != nil {
		switch {
		case r.cutShort(true):
		case errors.Is(err, claim.ErrSightingsUntrusted):
			r.noteSightingsUntrusted("", armed)
		default:
			r.note("the release holds as last fetched could not be read (%s), so the arming of %s is owed as before",
				readWhy(err), prList(armed))
		}
		return
	}
	if !m.Held() {
		r.noteUnsighted(m, "", armed)
		return
	}
	there := map[string]bool{} // a worktree another branch is checked out in -> whether the hold holds it
	held := map[string]bool{}
	var waiting, unjudged []OwedItem
	for _, it := range armed {
		if wt := r.checkedOut[it.Branch]; wt != "" && !sameDir(wt, r.root) {
			if slices.Contains(past, wt) {
				unjudged = append(unjudged, it)
				continue
			}
			holds, judged := there[wt]
			if !judged {
				wm, err := read(r.ctx, wt, r.now)
				switch {
				case err != nil && r.cutShort(true):
					return
				case errors.Is(err, claim.ErrSightingsUntrusted):
					r.noteSightingsUntrusted(wt, armed)
				case err != nil:
					r.note("the release holds as last fetched could not be read for the worktree %s (%s), so the arming of each pull request whose branch is checked out there is owed as before",
						termsafe.Sanitize(fsutil.RedactHome(wt)), readWhy(err))
				case !wm.Held():
					r.noteUnsighted(wm, wt, armed)
				}
				holds = err == nil && wm.Held()
				there[wt] = holds
			}
			if !holds {
				continue
			}
		}
		held[it.key()] = true
		waiting = append(waiting, it)
	}
	if len(unjudged) > 0 {
		r.note("whether a release cut holds the arming of %s is not read: its branch is checked out in a worktree past the %d the stop check judges the hold in, so the arming is owed as before; abcd land judges it there",
			prList(unjudged), holdWorktreeCap)
	}
	if len(waiting) == 0 {
		return
	}
	kept := r.items[:0]
	for _, it := range r.items {
		if !held[it.key()] {
			kept = append(kept, it)
		}
	}
	r.items = kept
	// The note's own words come first, the hold's after them: the stop's
	// reason cuts each note at maxReasonNote, and a hold's reason and wait
	// run long, so what is cut is the end of the hold's words, never when
	// the view was fetched or how to fetch it again.
	r.note("the arming of %s waits on the release cut and is not owed (reservations fetched %s; abcd peers fetches them again): %s; %s",
		prList(waiting), showTime(fetched), termsafe.Sanitize(m.Reason()), termsafe.Sanitize(m.Waits()))
}

// newestFetch is when the reservations were last fetched as the copies the
// hold is judged in stamp it: the newest fetch stamp of dirs, this copy and
// each other worktree judged. The reservations' tracking refs are one set for
// every worktree of the checkout, while a fetch stamps only the worktree it
// ran in (land and peers run in the branch's own worktree), so the newest
// stamp dates them all. A stamp more than lease.Skew ahead of this check's
// clock counts as none: it would never age past holdViewWindow. Zero when
// none counts; ok is false when a read the deadline ended marked the reading
// cut short.
func (r *owedReader) newestFetch(dirs []string) (newest time.Time, ok bool) {
	for _, d := range dirs {
		t := claim.LastFetchedContext(r.ctx, d)
		if r.cutShort(t.IsZero()) {
			return time.Time{}, false
		}
		if t.After(newest) && !lease.Ahead(t, r.now) {
			newest = t
		}
	}
	return newest, true
}

// noteUnsighted says why the arming of the items checked out at wt ("" for
// this copy, every item) stays owed when the hold judged there holds nothing
// but a release dated ahead of this clock whose first sighting is not kept
// there (claim.MergeHold.Ahead): the stop check keeps none, so it counts no
// such release, while land, which keeps one, may be held by it.
func (r *owedReader) noteUnsighted(m claim.MergeHold, wt string, items []OwedItem) {
	if len(m.Ahead) == 0 {
		return
	}
	rels := make([]string, 0, len(m.Ahead))
	for _, h := range m.Ahead {
		rels = append(rels, termsafe.Sanitize(h.Release))
	}
	sort.Strings(rels)
	if len(rels) > maxHeldNamed {
		rels = append(rels[:maxHeldNamed], fmt.Sprintf("and %d more", len(m.Ahead)-maxHeldNamed))
	}
	items, where := r.itemsAt(wt, items)
	// The place comes last: the stop's reason cuts each note at
	// maxReasonNote, and a worktree's path runs long.
	r.note("the arming of %s is owed as before: a release dated ahead of this clock (%s) counts only once a first sighting is kept, which abcd peers keeps and the stop check does not, and none is kept in %s; abcd land may be held by it",
		prList(items), strings.Join(rels, ", "), where)
}

// noteSightingsUntrusted says why the arming of the items checked out at wt
// ("" for this copy, every item) stays owed when the first sightings kept
// there could not be trusted (claim.ErrSightingsUntrusted): the stop check
// then judges no hold there, since a release counted from its own date in
// place of the sighting land counts from could look held while land finds it
// lapsed.
func (r *owedReader) noteSightingsUntrusted(wt string, items []OwedItem) {
	items, where := r.itemsAt(wt, items)
	// The place comes last, as noteUnsighted's does.
	r.note("the arming of %s is owed as before: whether a release cut holds it is not read, since the folder of first sightings of the reservations could not be trusted (git tracks a file in it, or could not say) in %s; abcd land judges it by each sighting",
		prList(items), where)
}

// itemsAt is the items whose branch is checked out at wt, and how a note names
// the place: for wt "", this copy and every item.
func (r *owedReader) itemsAt(wt string, items []OwedItem) ([]OwedItem, string) {
	if wt == "" {
		return items, "this copy"
	}
	var there []OwedItem
	for _, it := range items {
		if at := r.checkedOut[it.Branch]; at != "" && sameDir(at, wt) {
			there = append(there, it)
		}
	}
	return there, "the worktree " + termsafe.Sanitize(fsutil.RedactHome(wt))
}

// prList names each item's pull request and its branch, as a release-hold
// note does: maxHeldNamed of them at most, then how many more, each branch
// cut to maxNoteBranch bytes.
func prList(items []OwedItem) string {
	names := make([]string, 0, len(items))
	for _, it := range items {
		names = append(names, fmt.Sprintf("#%d (%s)", it.PR, noteBranch(it.Branch)))
	}
	sort.Strings(names)
	more := ""
	if len(names) > maxHeldNamed {
		names, more = names[:maxHeldNamed], fmt.Sprintf(" and %d more", len(names)-maxHeldNamed)
	}
	return strings.Join(names, ", ") + more
}

// noteBranch is branch as one terminal-safe word (shownName), cut to
// maxNoteBranch bytes, on a rune's start, with "..." marking the cut.
func noteBranch(branch string) string {
	s := termsafe.Sanitize(shownName(branch))
	if len(s) <= maxNoteBranch {
		return s
	}
	cut := maxNoteBranch
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "..."
}

// queued reports whether a queued step names branch as a whole name.
func (r *owedReader) queued(branch string) bool {
	for _, q := range r.rec.OpenSteps() {
		if namesBranch(q.Step, branch) {
			return true
		}
	}
	return false
}

// mentionsID reports whether text names the record id on word boundaries:
// iss-5 is never found in iss-50, and is found in feat/iss-5-x.
func mentionsID(text, id string) bool {
	if id == "" {
		return false
	}
	return regexp.MustCompile(`(?:^|[^A-Za-z0-9])` + regexp.QuoteMeta(id) + `(?:$|[^A-Za-z0-9])`).MatchString(text)
}

// namesBranch reports whether text names branch as a whole name: the
// characters around it cannot continue a branch name, so feat/p is never
// found in feat/p-2 or feat/p2.
func namesBranch(text, branch string) bool {
	if branch == "" {
		return false
	}
	return regexp.MustCompile(`(?:^|[^A-Za-z0-9._/-])` + regexp.QuoteMeta(branch) + `(?:$|[^A-Za-z0-9._/-]|[.](?:$|\s))`).MatchString(text)
}

var (
	closingKeys = []string{"resolves", "delivers"}
	refsKeys    = []string{"refs"}
)

// trailerMentions reports whether body has a line keyed by one of keys
// (`Resolves: …`, any case) naming id on word boundaries.
func trailerMentions(body string, keys []string, id string) bool {
	for _, line := range strings.Split(body, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		for _, want := range keys {
			if strings.EqualFold(strings.TrimSpace(k), want) && mentionsID(v, id) {
				return true
			}
		}
	}
	return false
}
