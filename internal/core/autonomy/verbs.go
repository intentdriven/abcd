package autonomy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/identity"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// StoreName is the noun the checkout-root refusals are phrased with.
const StoreName = "the away store"

var (
	// ErrNoLocalTier is the set's refusal in a checkout abcd does not manage:
	// the mode store's own refusal, so a front door maps both alike.
	ErrNoLocalTier = mode.ErrNoLocalTier
	// ErrNotAway is a queued step with no away record holding.
	ErrNotAway = errors.New("autonomy: the person is not away")
)

// Options carry what the verbs read from the machine; the zero value reads
// the process's own home, clock and identity.
type Options struct {
	// Home is the home directory the away store lives under; "" means the
	// process's own.
	Home string
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// Who names the person acting in the checkout at root; nil means
	// resolveWho.
	Who func(root string) string
	// SessionID is the host session acting, which RecordCreated keeps on
	// each branch it records; "" (or an id ValidSessionID refuses) keeps none.
	SessionID string
	// SentinelErr, when set, is told why SetAway could not lay the away
	// sentinel, so the front door can say the check is off; nil says nothing.
	SentinelErr func(error)
	// HomeDirsErr, when set, is told why SetAway could not list the home
	// folder's top-level directories to watch (homewatch.go); nil says
	// nothing.
	HomeDirsErr func(error)
	// HomeDirsMissing, when set, is told the watched directories' alarm when
	// SetAway sets the mode again over a record not yet closed, held or
	// lapsed, and one of the directories it watches is already missing; the
	// whole watch is kept in the new record. nil says nothing.
	HomeDirsMissing func(alarm string)
	// SentinelGone, when set, is told when SetAway finds the away sentinel
	// of a record not yet ended or read gone, and lays it anew; the new
	// record keeps the same words (Record.Notices). nil says nothing.
	SentinelGone func(line string)
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func (o Options) home() (string, error) {
	if o.Home != "" {
		return o.Home, nil
	}
	h, err := os.UserHomeDir()
	if err != nil || h == "" {
		return "", ErrNoHome
	}
	return h, nil
}

func (o Options) who(root, home string) string {
	name := ""
	if o.Who != nil {
		name = o.Who(root)
	} else {
		name = resolveWho(root, home)
	}
	return strings.ToValidUTF8(name[:min(len(name), maxWhoBytes)], "")
}

// maxWhoBytes bounds the name a record keeps of who set, closed or
// acknowledged it, cut at a whole character: git sets no limit on user.name,
// and a long one would leave the closed record too large to write whole.
const maxWhoBytes = 128

// resolveWho names the person acting in the checkout at root: the holder
// name reservations resolve without a network read, else git's user.name,
// else "".
func resolveWho(root, home string) string {
	if h := claim.ReaderHolder(root, claim.Options{Home: home}); h != "" {
		return h
	}
	if id, err := identity.EffectiveIdentity(root); err == nil {
		return id.Name
	}
	return ""
}

// Resolve is the checkout root a caller standing in cwd acts from, the away
// store its repository keys, and the home it lives under.
func Resolve(cwd string, o Options) (root string, st Store, err error) {
	return resolveContext(context.Background(), cwd, o)
}

// resolveContext is Resolve bound to ctx, for a hook on a deadline: each git
// call it makes, the root's and the root commit's, is killed when ctx ends.
func resolveContext(ctx context.Context, cwd string, o Options) (root string, st Store, err error) {
	root, err = gitutil.CheckoutRootContext(ctx, cwd, StoreName)
	if err != nil {
		return "", Store{}, err
	}
	home, err := o.home()
	if err != nil {
		return "", Store{}, err
	}
	st, err = openStoreContext(ctx, home, root)
	return root, st, err
}

// Managed reports whether abcd manages the checkout at root: `.abcd/` is a
// directory at its root (a symbolic link is not), or root is a linked
// worktree of a repository whose main worktree has one. A worktree a session
// makes shares the repository's away store, and a branch cut before `.abcd/`
// was committed, or a `.abcd/` never committed, leaves it out of the
// worktree. The away mode's hooks and recorder act only in such a checkout,
// so a plugin installed for every repository reads nothing, writes nothing,
// runs no git past naming the roots, and says nothing in any other.
func Managed(root string) bool { return ManagedContext(context.Background(), root) }

// ManagedContext is Managed bound to ctx, for a hook on a deadline: the one
// git call a linked worktree takes is killed when ctx ends, and a call ctx
// ended answers false.
func ManagedContext(ctx context.Context, root string) bool {
	if root == "" {
		return false
	}
	if hasAbcd(root) {
		return true
	}
	if fi, err := os.Lstat(filepath.Join(root, ".git")); err != nil || !fi.Mode().IsRegular() {
		return false // not a linked worktree: there is no main worktree to ask
	}
	common, err := gitutil.RevParseAbsPathContext(ctx, root, "--git-common-dir")
	if err != nil || filepath.Base(common) != ".git" {
		return false
	}
	return hasAbcd(filepath.Dir(common))
}

func hasAbcd(root string) bool {
	fi, err := os.Lstat(filepath.Join(root, ".abcd"))
	return err == nil && fi.IsDir()
}

// SetAway is `abcd mode autonomous [--until <time>] [--hold-pushes]` from
// cwd: until "" is open-ended. A past or unreadable --until, one past seven
// days, no checkout, and a checkout without the local tier are refused with
// nothing written; so is a store whose record or lock fails the checks.
func SetAway(cwd, until string, holdPushes bool, o Options) (*Record, error) {
	now := o.now()
	var end time.Time
	if until != "" {
		t, err := parseUntil(until, now)
		if err != nil {
			return nil, err
		}
		end = t
	}
	root, err := gitutil.CheckoutRoot(cwd, StoreName)
	if err != nil {
		return nil, err
	}
	if fi, err := os.Lstat(filepath.Join(root, filepath.FromSlash(mode.TierRelPath))); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("%w: %s/ is not a directory in this checkout, so abcd does not manage it and the away mode is not set from it",
			ErrNoLocalTier, mode.TierRelPath)
	}
	_, st, err := Resolve(root, o)
	if err != nil {
		return nil, err
	}
	who := Who{Name: o.who(root, st.home), Copy: validText(root)}
	// Judge the window before anything is created on disk.
	if _, err := begin(nil, who, now, end, holdPushes); err != nil {
		return nil, err
	}
	return st.update(st.carryRead, func(cur *Record) (*Record, error) {
		r, err := begin(cur, who, now, end, holdPushes)
		if err != nil {
			return nil, err
		}
		// Laying the sentinel anew would end what its absence says, so that
		// is kept on the new record for the person, and told now.
		if line := st.sentinelGoneNote(cur, "the mode was set again", now); line != "" {
			r.notice(line)
			if o.SentinelGone != nil {
				o.SentinelGone(line)
			}
		}
		// The sentinel is laid under the store's lock, before the record
		// that says so is written, so no stop check reads the record
		// claiming a sentinel not yet there. One that cannot be laid leaves
		// the record without the claim, and the check without the look; the
		// caller is told why (Options.SentinelErr).
		if err := st.laySentinel(now); err != nil {
			if o.SentinelErr != nil {
				o.SentinelErr(err)
			}
		} else {
			r.SentinelLaid = true
		}
		// The home folder's top-level directories for the stop check to
		// watch: the whole watch of a record carried, first, then those
		// there now (homewatch.go). What is already missing is told
		// (Options.HomeDirsMissing); a home folder that cannot be listed
		// keeps the carried watch alone, and the caller is told why
		// (Options.HomeDirsErr). The store fits the whole record as it
		// writes it (Store.update), the list included.
		dirs, unwatched, alarm, err := st.watchHomeDirs(cur)
		if alarm != "" && o.HomeDirsMissing != nil {
			o.HomeDirsMissing(alarm)
		}
		if err != nil && o.HomeDirsErr != nil {
			o.HomeDirsErr(err)
		}
		r.HomeDirs, r.HomeDirsUnwatched = dirs, unwatched
		return r, nil
	})
}

// BackResult is what `abcd mode back` found and did.
type BackResult struct {
	// State is what the record was before: "away" (it held and is now
	// ended), "lapsed" (its time had passed and it is now closed), or "none"
	// (no record, or one already closed: nothing to end).
	State string
	// Record is the record after the verb, nil when there was none.
	Record *Record
	// Lines are the record's lines, printed one each.
	Lines []string
	// Queued are the open steps those lines hand to the person for the first
	// time, as read, before the record kept is fitted (Record.Fit can let the
	// oldest go): none when an agent's session closes the record, and never
	// a step the record already marks as shown (iss-2612222328489228).
	Queued []QueuedStep
	// AnswersErr is why the answers log did not take Queued's lines, nil
	// when it did or there were none (ErrNoLocalTier for a repository that
	// keeps no log). The lines are appended before the record marking the
	// steps shown is written, so a step is never marked shown with no line.
	AnswersErr error
	// Notes say what could not be read or done as usual on the way to
	// ending the mode (a record past its bound, unparsable or not safely
	// this account's; a lock held past its timeout), one line each.
	Notes []string
	// HomeDirsAlarm is the watched directories' alarm on the record ended,
	// held or lapsed, read before it was closed; "" when none is missing
	// (homewatch.go).
	HomeDirsAlarm string
	// Unreadable are the side files that do not read, by name, found by the
	// person's back over a record an agent's session closed: the
	// acknowledgement is refused until each is out of the folder, which is
	// Dir as shown.
	Unreadable []string
	Dir        string
}

// Back is `abcd mode back` from cwd: under the lock it reads the record's
// lines, records who ended it and from which copy, and closes it, on a
// record whose time has passed as on one that holds. It ends the mode
// whatever state the record is in (end.go): a record past its bound is
// printed whole and kept fitted; one it cannot read, or not safely this
// account's, is kept aside and replaced by a closed record, printing nothing from it; and a
// lock not had within its timeout, or not safe to take, is gone around,
// closing without it. Each is named in the result's notes.
//
// c says who runs it: the closing keeps c.Session and whether c.Agent was
// set. An agent's session is not refused (it ends the mode on the person's
// word), but the record it closes stays in front of the person, and is
// carried by setting the mode again, until they acknowledge it (Acknowledge;
// iss-2612222328489228).
func Back(cwd string, c Caller, o Options) (BackResult, error) {
	root, st, err := Resolve(cwd, o)
	if err != nil {
		return BackResult{}, err
	}
	now := o.now()
	who := Who{Name: o.who(root, st.home), Copy: validText(root)}
	res := BackResult{State: "none"}
	// Each step the close shows the person for the first time is a line of
	// the answers log, appended before the write that marks it shown.
	hand := func(steps []QueuedStep) {
		if e := RecordAnswers(cwd, now, handedAnswers(steps)...); e != nil {
			res.AnswersErr = e
		}
	}
	ran := false
	var rec *Record
	err = st.WithLock(func() error {
		ran = true
		var e error
		rec, e = st.endRecord(&res, who, c, now, hand, nil)
		return e
	})
	if err != nil && !ran {
		res = BackResult{State: "none", Notes: []string{fmt.Sprintf("the store's lock was not had (%s), so the record was closed without it", err)}}
		rec, err = st.endUnlocked(&res, who, c, now, hand)
	}
	res.Record = rec
	return res, err
}

// ErrAckAgent is an acknowledgement asked by an agent's session: reading a
// record an agent's session closed is the person's act.
var ErrAckAgent = errors.New("autonomy: acknowledging a record an agent's session closed is the person's act")

// AckResult is what `abcd mode back --ack` found and did.
type AckResult struct {
	// Record is the record as stored after the verb, nil when there is none.
	Record *Record
	// Acked says this call acknowledged an agent's closing; false when none
	// waited.
	Acked bool
	// Closing is the agent's closing acknowledged, nil when none was.
	Closing *Closing
	// Lines are the record's lines as `abcd mode back` prints them, read
	// before the acknowledgement.
	Lines []string
	// Shown are the open steps the acknowledgement shows the person for the
	// first time, each a line of the answers log (handedAnswers).
	Shown []QueuedStep
	// AnswersErr is as in BackResult, for Shown.
	AnswersErr error
	// Notes say what could not be written as usual, one line each.
	Notes []string
	// HomeDirsAlarm is what the acknowledged record says of the watched
	// home-folder directories: those missing at its close, and those
	// missing now (Store.ShownHomeDirsAlarm); "" when none was or is.
	HomeDirsAlarm string
}

// Acknowledge is `abcd mode back --ack` from cwd: under the store's lock, the
// agent's closing the record shows the person (AgentClosing) is marked
// acknowledged, with who, from which copy and when, and its open steps not
// yet shown are each a line of the answers log, appended before the write
// that marks them shown. That is a record an agent's session closed, or one
// carried from such a record that has lapsed unclosed, which the same write
// closes as the person's (c): either way the record is then neither shown
// nor carried, so its queue leaves every listing and setting the mode again
// starts an empty one. c.Agent set (an agent's session) is refused with
// ErrAckAgent before anything is read; with no such closing nothing is
// written, a carried record that still holds included, which the person's
// own `abcd mode back` ends.
func Acknowledge(cwd string, c Caller, o Options) (AckResult, error) {
	if c.Agent != "" {
		return AckResult{}, fmt.Errorf("%w, and an agent's session runs this (%s is set)", ErrAckAgent, c.Agent)
	}
	root, st, err := Resolve(cwd, o)
	if err != nil {
		return AckResult{}, err
	}
	now := o.now()
	who := Who{Name: o.who(root, st.home), Copy: validText(root)}
	var res AckResult
	rec, err := st.Update(func(cur *Record) (*Record, error) {
		closing := cur.AgentClosing(now)
		if closing == nil {
			return nil, nil
		}
		res.Lines = cur.Lines()
		res.HomeDirsAlarm = st.closingHomeDirsAlarm(cur, closing)
		if line := st.sentinelGoneNote(cur, "the record was acknowledged", now); line != "" {
			res.Notes = append(res.Notes, line)
		}
		closing.Acknowledged = &Acknowledging{By: who.Name, From: who.Copy, At: now.Truncate(time.Second)}
		res.Shown = cur.markShown()
		cur.settledPrinted = true
		res.AnswersErr = RecordAnswers(cwd, now, handedAnswers(res.Shown)...)
		if cur.Closed == nil {
			cur.Close(who, c, now)
		}
		cur.Fit()
		res.Acked, res.Closing = true, closing
		return cur, nil
	})
	if err != nil {
		return AckResult{}, err
	}
	res.Record = rec
	if res.Acked && rec.side.marker != "" {
		res.Notes = append(res.Notes, rec.side.marker)
	}
	return res, nil
}

// queueStep is `abcd mode queue "<step>"` from cwd: the step is kept for the
// person's return while the record holds, and refused otherwise.
func queueStep(cwd, step string, o Options) (*Record, error) {
	return QueueStepAct(cwd, step, "", false, o)
}

// QueueStepAct is queueStep for a step queued under a class of act reserved
// to the person (Acts), kept with the step. With actRequired (facilitator.mode
// auto) a step with no class is refused; a class outside Acts is refused
// either way. Both refusals come before anything is read or written.
func QueueStepAct(cwd, step, act string, actRequired bool, o Options) (*Record, error) {
	if err := checkAct(act, step, actRequired); err != nil {
		return nil, err
	}
	root, st, err := Resolve(cwd, o)
	if err != nil {
		return nil, err
	}
	now := o.now()
	return st.Update(func(cur *Record) (*Record, error) {
		if !cur.Holds(now) {
			return nil, fmt.Errorf("%w: no away record holds, so there is no return to queue the step for; ask the person instead", ErrNotAway)
		}
		if err := cur.AddStepAct(step, root, act, now); err != nil {
			return nil, err
		}
		return cur, nil
	})
}

// queueStepOnce is queueStep for a step a caller may offer more than once:
// the check that the record does not already hold the step (its words
// compared as AddStep keeps them) and the append are one update under the
// store's lock, so two callers racing queue it once. It reports whether this
// call queued it; a step already queued writes nothing.
func queueStepOnce(cwd, step string, o Options) (queued bool, rec *Record, err error) {
	return QueueStepOnceAct(cwd, step, "", o)
}

// QueueStepOnceAct is queueStepOnce for a step queued under an act class
// (Acts); a class outside Acts is refused before anything is read. A step
// already open under the same words with no class is given the class (nothing
// is queued, so queued is false); one under a class is left as it is.
func QueueStepOnceAct(cwd, step, act string, o Options) (queued bool, rec *Record, err error) {
	if err := checkAct(act, step, false); err != nil {
		return false, nil, err
	}
	root, st, err := Resolve(cwd, o)
	if err != nil {
		return false, nil, err
	}
	now := o.now()
	want := strings.Join(strings.Fields(validText(step)), " ")
	rec, err = st.Update(func(cur *Record) (*Record, error) {
		if !cur.Holds(now) {
			return nil, fmt.Errorf("%w: no away record holds, so there is no return to queue the step for; ask the person instead", ErrNotAway)
		}
		// The same words already open: under the same class nothing is
		// written, and with no class the step is given this one, so a step
		// a session queued bare is not left for a session to settle.
		if i := slices.IndexFunc(cur.Queue, func(q QueuedStep) bool { return q.Open() && q.Step == want }); i >= 0 {
			if act == "" || cur.Queue[i].Act != "" {
				return nil, nil
			}
			cur.Queue[i].Act = act
			return cur, nil
		}
		if err := cur.AddStepAct(step, root, act, now); err != nil {
			return nil, err
		}
		queued = true
		return cur, nil
	})
	if err != nil {
		queued = false
	}
	return queued, rec, err
}

// ShownHomeDirsAlarmAt is Store.ShownHomeDirsAlarm for rec, the record
// AwayAt read for root, at o's now: "" when rec shows the person nothing
// (there is none, or they ended or read it), or its store cannot be opened.
func ShownHomeDirsAlarmAt(root string, rec *Record, o Options) string {
	now := o.now()
	if !rec.Watched(now) && !rec.Lapsed(now) {
		return ""
	}
	home, err := o.home()
	if err != nil {
		return ""
	}
	st, err := openStore(home, root)
	if err != nil {
		return ""
	}
	return st.ShownHomeDirsAlarm(rec, now)
}

// ShownNotesAt is Store.ShownNotes for rec, the record AwayAt read for root:
// nil when there is none, or its store cannot be opened.
func ShownNotesAt(root string, rec *Record, o Options) []string {
	if rec == nil {
		return nil
	}
	home, err := o.home()
	if err != nil {
		return nil
	}
	st, err := openStore(home, root)
	if err != nil {
		return nil
	}
	return st.ShownNotes(rec)
}

// ShownNotes are the lines a view of rec adds for the person where it does
// not print the record's lines: what was lost or kept aside, while the
// record is unread, and the settled steps no back printed. None for a record
// shown as an agent's closing, whose lines carry them.
func (s Store) ShownNotes(rec *Record) []string {
	if rec == nil || rec.Unacknowledged() {
		return nil
	}
	notices := rec.Notices
	if rec.Closed != nil {
		notices = rec.side.fresh
	}
	var out []string
	if rec.Closed == nil && rec.carriedUnread() {
		out = append(out, carriedWords(rec.CarriedFromAgent))
	}
	for _, n := range notices {
		out = append(out, noticeWords(n))
	}
	if n := rec.UnshownSettled(); n > 0 {
		out = append(out, fmt.Sprintf("%s not yet shown to you, in %s; `abcd mode back` prints them", count(n, "settled step", "settled steps"), s.Display(SettledFile)))
	}
	return out
}

// AwayAt reads whether the person is away for the checkout at root, failing
// open: an unreadable record reads as not away, with the reason returned.
func AwayAt(root string, o Options) (*Record, bool, error) {
	home, err := o.home()
	if err != nil {
		return nil, false, err
	}
	st, err := openStore(home, root)
	if err != nil {
		return nil, false, err
	}
	return st.Away(o.now())
}
