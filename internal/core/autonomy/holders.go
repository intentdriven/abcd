package autonomy

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// holders.go — whose an item is, when several sessions work from one copy or
// from the worktrees beside it (iss-2611020719483054, iss-2610311406481214,
// iss-2611070830056851). The owed reading finds a copy's own work; this step
// leaves out of it what another live session holds, so a session is not held
// at its stop for work it can neither push nor finish, and names each holder
// once.
//
// The boundary: a session never loses sight of its own work. An item is this
// session's whatever else is said of it when the evidence names this session:
// the guard recorded this session creating the branch, or the branch is a lane
// of a run this session drives. Only then is another session's word read, and
// an item is another's only when that session is running now:
//
//   - a lane of a run whose control record names another session as its
//     driver (the loop's own record of who steps the run);
//   - a branch the guard recorded another session creating (CreatedBranch's
//     Session);
//   - a branch checked out in a worktree another session started in (that
//     session's occupancy marker), the work a peer has taken up there;
//   - a reservation only runs another session drives are for.
//
// One item is left out with no holder named (peersWorktree,
// iss-2611211734561033): a branch no record names a session for, checked out
// in a worktree of the machine-scoped store other than this copy, while
// another live session works in the repository. A store worktree is where one
// session works apart from its peers and nothing ties it to this one, so its
// branch is not this session's to finish or push; a note names it and says
// to leave it unless this session made it. The same branch anywhere but a
// store worktree (in this copy, in a worktree outside the store, or checked
// out nowhere), while another live session works in this copy, stays owed,
// its items marked Unclaimed (markUnclaimed): the stop names it as owed only
// if this session made it, tells that session how to push it or queue the
// push, says that otherwise it is a peer's to leave untouched, and leaves out
// the generic push sentence.
//
// A run whose control record names a process and no session, a drive
// started in a plain terminal (`abcd drain --drive`, which records its own
// process), is that process's while it runs, when it is neither the
// stopping check's own process nor one above it: its lanes, and a
// reservation only runs it drives are for, are left out and named as the
// drive's until it hands the lane back or stops (driveHolds,
// iss-2611150851542274). This holds whether or not the stopping session has
// an id abcd keys on, since it reads no session.
//
// Whatever the evidence cannot tell stays owed: a branch recorded before
// sessions were kept (outside the store worktree case above), a lane of a
// run with no session as its driver whose process has ended, is this check's
// own or one above it, or cannot be read,
// or with no driver at all, unless a live session started in the worktree
// the lane is checked out in (that session's, as above), a reservation made
// by hand, an item whose holder has ended, and every session's item when the
// stopping session has no id abcd keys on or the live sessions cannot be
// read. A peer's work returns to the sessions left once the peer ends, and a
// drive's once it ends. A branch a
// peer holds still serves as the base of this session's branch cut from it
// (stackIdx indexes the own set as findOwn found it). The live sessions are
// read once a check, whenever an owed item remains, so a copy another live
// session started in is named as a breach of one session per checkout once
// (breachNote).

// holding is what one other live session holds, in plain words, for its note.
type holding struct {
	session string
	items   []string
}

// claimant is a session the evidence names for an item, and how.
type claimant struct {
	session string
	why     string
}

// scope leaves out of the copy's own branches and reservations what another
// live session or a live drive holds, recording each holder for one note. It
// runs after findOwn and before the items are judged.
func (r *owedReader) scope() {
	r.driveScope()
	if ValidSessionID(r.me) {
		r.sessionScope()
	}
	r.holdNotes()
}

// driveScope leaves out the lanes, and the reservations only their runs are
// for, of each run a live drive holds (driveHolds).
func (r *owedReader) driveScope() {
	for _, name := range r.ownNames() {
		lane, ok := r.lanes[name]
		if !ok {
			continue
		}
		if p, held := r.driveHolds(runDriverRec{session: lane.driver, host: lane.driverHost}); held {
			delete(r.own, name)
			delete(r.lanes, name)
			r.holdDrive(p, fmt.Sprintf("%s (its run's lane)", shownName(name)))
		}
	}
	for _, res := range r.mine {
		drivers := r.runDrivers[res.Record]
		if len(drivers) == 0 {
			continue
		}
		drive := ""
		for _, d := range drivers {
			p, held := r.driveHolds(d)
			if !held {
				drive = ""
				break
			}
			if drive == "" {
				drive = p
			}
		}
		if drive != "" {
			r.heldRes[res.Record] = drive
			r.holdDrive(drive, fmt.Sprintf("the reservation of %s (its run's)", res.Record))
		}
	}
}

// driveHolds names the live drive d is, a process its run's control record
// names with no session (a plain terminal's drive records its own process):
// its process is running, as the process table proves by its id and start
// time; it is abcd, by its program name, running as this account; and it is
// neither this check's own process nor one above it, which the walk up from
// this process must reach the machine's first process to say. False when d
// names a session, names no process, the process has ended, is another
// program or another account's, or the table cannot be read or walked, all
// of which leave its items owed as before. The program and account checks
// keep a record naming some unrelated live process, a child of the session
// itself included, from passing for a drive.
func (r *owedReader) driveHolds(d runDriverRec) (string, bool) {
	if d.session != "" || d.host.PID <= 1 || r.expired() {
		return "", false
	}
	_, tab, err := r.readProcs()
	if err != nil || !tab.Alive(d.host) {
		return "", false
	}
	euid := uint32(os.Geteuid())
	i := slices.IndexFunc(tab.Procs, func(p machineload.Proc) bool { return p.PID == d.host.PID })
	if i < 0 || tab.Procs[i].UID != euid || !machineload.IsAbcdName(tab.Procs[i].Name) {
		return "", false
	}
	up := sessionname.Ancestors(tab, selfPID())
	if !up.Finished {
		return "", false
	}
	for _, h := range up.Hosts {
		if sessionname.SameHost(h, d.host) {
			return "", false
		}
	}
	return fmt.Sprintf("process %d", d.host.PID), true
}

// selfPID is the process the stopping check runs in; a test stands one in.
var selfPID = os.Getpid

// holdDrive records an item a live drive holds, for its note.
func (r *owedReader) holdDrive(process, item string) {
	if r.driveHeld == nil {
		r.driveHeld = map[string][]string{}
	}
	r.driveHeld[process] = append(r.driveHeld[process], item)
}

// sessionScope leaves out what another live session holds.
func (r *owedReader) sessionScope() {
	for _, name := range r.ownNames() {
		lane := r.lanes[name]
		if r.recordedBy[name] == r.me || lane.driver == r.me {
			continue
		}
		var claims []claimant
		if lane.driver != "" {
			claims = append(claims, claimant{lane.driver, "its run's lane"})
		}
		if s := r.recordedBy[name]; s != "" {
			claims = append(claims, claimant{s, "it created"})
		}
		if wt := r.elsewhere[name]; wt != "" {
			for _, s := range r.startedIn(wt) {
				claims = append(claims, claimant{s, "in its worktree"})
			}
		}
		if c, ok := r.holder(claims); ok {
			delete(r.own, name)
			delete(r.lanes, name)
			r.hold(c.session, fmt.Sprintf("%s (%s)", shownName(name), c.why))
			continue
		}
		if r.peersWorktree(name) {
			delete(r.own, name)
			r.unclaimed = append(r.unclaimed, shownName(name))
		}
	}
	for _, res := range r.mine {
		if r.heldRes[res.Record] != "" {
			continue
		}
		drivers := r.runDrivers[res.Record]
		if len(drivers) == 0 {
			continue
		}
		var claims []claimant
		ours := false
		for _, d := range drivers {
			if d.session == "" || d.session == r.me {
				ours = true
				break
			}
			claims = append(claims, claimant{d.session, "its run's"})
		}
		if ours {
			continue
		}
		if c, ok := r.holder(claims); ok {
			r.heldRes[res.Record] = c.session
			r.hold(c.session, fmt.Sprintf("the reservation of %s (%s)", res.Record, c.why))
		}
	}
}

// peersWorktree reports whether an own branch no evidence names a session
// for is the work of whichever peer took up the worktree it is checked out in
// (iss-2611211734561033): no session is recorded creating it (a record an
// older release wrote, or none), it is no lane of a run in this copy, it is
// checked out in a worktree of the machine-scoped store other than this copy,
// and another live session works in this repository, started in this copy or
// in any of its worktrees. A store worktree is the place one session works
// apart from its peers, and nothing says it is this session's, so its branch
// is not this session's to finish or push. With no other live session in the
// repository, or the live sessions unread, it stays owed: only this session,
// or one that has ended, can have made it.
func (r *owedReader) peersWorktree(name string) bool {
	if r.recordedBy[name] != "" {
		return false
	}
	if _, lane := r.lanes[name]; lane {
		return false
	}
	wt := r.elsewhere[name]
	if wt == "" || !r.inWorktreeStore(wt) {
		return false
	}
	live, ok := r.liveSessions()
	if !ok {
		return false
	}
	for id, checkout := range live {
		if id == r.me {
			continue
		}
		if sameDir(checkout, r.root) {
			return true
		}
		for _, p := range r.worktrees {
			if sameDir(checkout, p) {
				return true
			}
		}
	}
	return false
}

// markUnclaimed marks each branch item owed only if this session made the
// branch (OwedItem.Unclaimed, iss-2611211734561033): no record names a
// session for the branch and it is no lane of a run in this copy, it is not
// checked out in a store worktree (that case is left out, peersWorktree): it
// is checked out in this copy, in a worktree outside the store, or nowhere;
// and another live session started in this copy, where the
// record that keeps the branch was written. It stays owed, so this session's
// own unrecorded work is still caught; only the stop's words change. A branch
// whose creator is known, or a check with no session id, is left as it is, but
// that one recorded as this session's is marked so (OwedItem.SessionMade).
func (r *owedReader) markUnclaimed() {
	if !ValidSessionID(r.me) {
		return
	}
	memo := map[string]bool{}
	for i := range r.items {
		name := r.items[i].Branch
		if name == "" {
			continue
		}
		un, seen := memo[name]
		if !seen {
			un = r.unclaimedHere(name)
			memo[name] = un
		}
		r.items[i].Unclaimed = un
		r.items[i].SessionMade = r.recordedBy[name] == r.me
	}
}

// unclaimedHere reports whether the branch name meets markUnclaimed's case.
func (r *owedReader) unclaimedHere(name string) bool {
	if r.recordedBy[name] != "" {
		return false
	}
	if _, lane := r.lanes[name]; lane {
		return false
	}
	// A store worktree's branch is peersWorktree's to judge; checked out in
	// this copy, in another worktree or nowhere, the branch is marked.
	if wt := r.elsewhere[name]; wt != "" && r.inWorktreeStore(wt) {
		return false
	}
	live, ok := r.liveSessions()
	if !ok {
		return false
	}
	for id, checkout := range live {
		if id != r.me && sameDir(checkout, r.root) {
			return true
		}
	}
	return false
}

// inWorktreeStore reports whether the worktree at path stands in this
// repository's lane of the machine-scoped worktree store
// (~/.abcd.noindex/worktrees/<root-sha>/<name>/) under one of the homes the
// check reads; false when the root commit was not read.
func (r *owedReader) inWorktreeStore(path string) bool {
	_, ok := r.storeHome(path)
	return ok
}

// storeHome is the home, one of those the check reads, under whose lane of
// the machine-scoped worktree store the worktree at path stands; false when
// it stands in none, or the root commit was not read.
func (r *owedReader) storeHome(path string) (string, bool) {
	if r.rootSHA == "" {
		return "", false
	}
	parent := filepath.Dir(filepath.Clean(path))
	for _, h := range r.storeHomes {
		if sameDir(parent, filepath.Join(h, filepath.FromSlash(worktree.StoreRel), r.rootSHA)) {
			return h, true
		}
	}
	return "", false
}

// readRecuts keeps in r.recut each branch checked out now in a worktree of
// the machine-scoped store, this copy's included, whose start record names
// another branch as the one the store's add verb added it on, with that other
// branch (iss-2612011425290581): a branch cut inside the worktree later. The
// record outlives its worktree (start.go), so it is evidence only together
// with the proof that the branch was cut from the recorded one (cutFrom): its
// own history holds a commit the recorded branch's reflog set. A worktree
// made again at the same path by other means, or a reflog or history git
// cannot read, admits nothing. The record is a file read; the proof, one
// reflog and one history read, is asked only where the record names another
// branch.
func (r *owedReader) readRecuts() {
	r.recut = map[string]string{}
	names := make([]string, 0, len(r.checkedOut))
	for name := range r.checkedOut {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := r.checkedOut[name]
		h, ok := r.storeHome(path)
		if !ok {
			continue
		}
		added, ok := worktree.AddedOn(h, r.rootSHA, filepath.Base(filepath.Clean(path)))
		if ok && added != name && r.cutFrom(name, added) {
			r.recut[name] = added
		}
	}
}

// madeHere are the branches checked out now in a worktree of the
// machine-scoped store, other than this copy, that this copy's sessions made:
// the start record names the branch the worktree was added on, this copy's
// created-branch list holds that branch, the one checked out there now is not
// in it, and it was proved cut from the recorded one (r.recut,
// iss-2612011425290581). A branch cut inside such a
// worktree later is this copy's as the worktree is, so findOwn takes it as a
// candidate and the stack index holds it beside the branch it was cut from.
// No session is recorded for it, so scope judges it as a record with no
// session. Sorted, so each check reads them in one order.
func (r *owedReader) madeHere(isRecorded map[string]bool) []string {
	var out []string
	for name, added := range r.recut {
		if r.elsewhere[name] != "" && !isRecorded[name] && isRecorded[added] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// holder is the first claimant that is another session running now; false
// when none is, or the live sessions cannot be read.
func (r *owedReader) holder(claims []claimant) (claimant, bool) {
	for _, c := range claims {
		if c.session == "" || c.session == r.me {
			continue
		}
		if live, ok := r.liveSessions(); ok {
			if _, running := live[c.session]; running {
				return c, true
			}
		}
	}
	return claimant{}, false
}

// startedIn are the live sessions other than this one whose start checkout
// is the worktree at path.
func (r *owedReader) startedIn(path string) []string {
	live, ok := r.liveSessions()
	if !ok {
		return nil
	}
	var out []string
	for id, checkout := range live {
		if id != r.me && sameDir(checkout, path) {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func (r *owedReader) hold(session, item string) {
	if r.held == nil {
		r.held = map[string]*holding{}
	}
	h := r.held[session]
	if h == nil {
		h = &holding{session: session}
		r.held[session] = h
	}
	h.items = append(h.items, item)
}

// maxHeldNamed bounds the items one holder's note names, so the note stays
// within the line the stop's reason gives each note.
const maxHeldNamed = 3

// holdNotes names each holder once, with what it holds.
func (r *owedReader) holdNotes() {
	sessions := make([]string, 0, len(r.held))
	for s := range r.held {
		sessions = append(sessions, s)
	}
	sort.Strings(sessions)
	for _, s := range sessions {
		items := r.held[s].items
		named := items
		more := ""
		if len(named) > maxHeldNamed {
			named, more = named[:maxHeldNamed], fmt.Sprintf(" and %d more", len(items)-maxHeldNamed)
		}
		r.note("live session %s holds %s%s: that session's work, not owed here", s, strings.Join(named, ", "), more)
	}
	if len(r.unclaimed) > 0 {
		named, more := r.unclaimed, ""
		if len(named) > maxHeldNamed {
			named, more = named[:maxHeldNamed], fmt.Sprintf(" and %d more", len(r.unclaimed)-maxHeldNamed)
		}
		r.note("possibly another live session's work, so not owed here; leave it unless this session made it (checked out in a store worktree not this copy, with no recorded session, or a pull-request head never recorded): %s%s", strings.Join(named, ", "), more)
	}
	procs := make([]string, 0, len(r.driveHeld))
	for p := range r.driveHeld {
		procs = append(procs, p)
	}
	sort.Strings(procs)
	for _, p := range procs {
		items := r.driveHeld[p]
		named := items
		more := ""
		if len(named) > maxHeldNamed {
			named, more = named[:maxHeldNamed], fmt.Sprintf(" and %d more", len(items)-maxHeldNamed)
		}
		r.note("a live drive (%s) holds %s%s: the drive's work, not owed here until it hands the lane back or stops", p, strings.Join(named, ", "), more)
	}
}

// breachNote names, once a check, the breach of one session per checkout
// when another live session started in this very copy. It runs once the
// items are judged, and reads the live sessions whenever an owed item
// remains, not only when some item named another session: a peer's branch
// can reach this copy as a record with no session, which stays owed here, and
// the shared copy is then the reason this session is held for it. In the main
// checkout the shared HEAD reflog is not read as proof (sharedMain,
// iss-2612162309243963), and the note says so.
func (r *owedReader) breachNote() {
	if !ValidSessionID(r.me) {
		return
	}
	if !r.liveTried && (len(r.items) == 0 || r.expired()) {
		return
	}
	if _, ok := r.liveSessions(); !ok {
		return
	}
	var sharing []string
	for id, checkout := range r.live {
		if id != r.me && sameDir(checkout, r.root) {
			sharing = append(sharing, id)
		}
	}
	if len(sharing) == 0 {
		return
	}
	sort.Strings(sharing)
	reflog := ""
	if r.reflogShared {
		reflog = "; the HEAD reflog the sessions share was not read as proof that a branch is this session's"
	}
	r.note("this working copy is shared with %d other live session(s) (%s), against one session per checkout: each session works in a worktree of its own in the machine-scoped store (`abcd ahoy worktree add <name>`)%s",
		len(sharing), strings.Join(sharing, ", "), reflog)
}

// sharedMain reports whether this copy is the repository's main checkout (the
// worktree listing's first entry) and another live session started in it too,
// so that two or more live sessions share its HEAD reflog
// (iss-2612162309243963). False with no session id abcd keys on, the worktrees
// not listed, or the live sessions unread, all of which leave the reflog read
// as proof as before.
func (r *owedReader) sharedMain() bool {
	if !ValidSessionID(r.me) || len(r.worktrees) == 0 || !sameDir(r.worktrees[0], r.root) {
		return false
	}
	live, ok := r.liveSessions()
	if !ok {
		return false
	}
	for id, checkout := range live {
		if id != r.me && sameDir(checkout, r.root) {
			return true
		}
	}
	return false
}

// liveSessions is the live sessions by id, each with the checkout it started
// in, read once a check; false when they could not be read, which a note
// says, and which leaves every item owed. The read is given up when the
// check's budget ends first: the process table is read by a program of its
// own, which the check's context does not end.
func (r *owedReader) liveSessions() (map[string]string, bool) {
	if r.liveTried {
		return r.live, r.liveOK
	}
	r.liveTried = true
	type answer struct {
		sessions []occupancy.Session
		err      error
	}
	ch := make(chan answer, 1)
	go func() {
		s, err := r.liveRead()
		ch <- answer{s, err}
	}()
	var a answer
	select {
	case a = <-ch:
	case <-r.ctx.Done():
		a.err = r.ctx.Err()
	}
	if a.err != nil {
		// Unread, every item stays owed, another session's included.
		r.cutShort(true)
		r.note("the live sessions could not be read (%s), so no item was left out as another session's", fsutil.RedactHome(a.err.Error()))
		return nil, false
	}
	r.live = map[string]string{}
	for _, s := range a.sessions {
		if ValidSessionID(s.ID) {
			r.live[s.ID] = s.Checkout
		}
	}
	r.liveOK = true
	return r.live, true
}

// sameDir reports whether two paths name one directory: equal once their
// symlinks are resolved, or the same file to the filesystem.
func sameDir(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	ra, ea := filepath.EvalSymlinks(a)
	rb, eb := filepath.EvalSymlinks(b)
	if ea == nil && eb == nil && ra == rb {
		return true
	}
	fa, ea := os.Stat(a)
	fb, eb := os.Stat(b)
	return ea == nil && eb == nil && os.SameFile(fa, fb)
}
