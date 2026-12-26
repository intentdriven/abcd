package autonomy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/shellquote"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// DefaultBlockCap is the host's cap on consecutive stop-hook continuations:
// after eight in a row it overrides the next block and ends the turn
// (CLAUDE_CODE_STOP_HOOK_BLOCK_CAP raises it). abcd does not rely on that: the
// stop whose block would pass the cap is let go by the check itself
// (iss-2611291415429473).
const DefaultBlockCap = 8

// MaxWakesUnchanged is how many wakes in a row may release an unchanged set
// of capped items (dcn-2610181035361997), while live work does not stand for
// every one of them (Owed.CappedAllLive).
const MaxWakesUnchanged = 2

// LiveWorkBound is how long a session waits on live work for one unchanged
// set of capped items before the set is held to MaxWakesUnchanged again:
// landing's bound on one `make preflight`, its wait at the load gate, its race
// stage's wait at the race gate and the run itself (12h + 2h + 4h), which
// landing's own test holds to the Makefile. It is measured from the first
// waiting check (SessionState.WaitingSince), and restarts when the capped set
// changes, so it does not hold against a set that keeps changing; the wake
// count has the same property.
const LiveWorkBound = landing.PreflightBound

// maxOwedReason bounds the whole owed text in bytes (owedReason). The count,
// the next item, its act, the tail and the declined-call line are never cut;
// the notes, the dropped branches and the list of other owed items are each
// kept whole or left out, and the text says how many were left out.
const maxOwedReason = 2000

// The session states while away (dcn-2610180936577720): working (the stop is
// blocked), waiting (allowed with a qualifying wake), and stopped (the stop
// was let go past the cap, recorded).
const (
	StateWorking = "working"
	StateWaiting = "waiting"
	StateStopped = "stopped"
)

// StopInput is what the Stop hook's payload carries, as the front door maps
// it, and the two values it reads from the machine for the verdict.
type StopInput struct {
	SessionID            string
	StopHookActive       bool
	LastAssistantMessage string
	SessionCrons         []SessionCron
	BackgroundTasks      []BackgroundTask
	// Cap is the host's continuation cap; 0 means DefaultBlockCap. The front
	// door reads CLAUDE_CODE_STOP_HOOK_BLOCK_CAP.
	Cap int
	// Location is the zone the host reads its tasks' schedules in; nil means
	// the machine's local time.
	Location *time.Location
	// FacilitatorAuto is whether facilitator.mode resolves to auto for the
	// repository (landing.AutoForSessions): the question reason's route then
	// grants the agent's own landing (QuestionRoute). A mode that could not
	// be read is false, read as human.
	FacilitatorAuto bool
}

// Verdict is the stop check's answer.
type Verdict struct {
	// Block holds the stop, with Reason handed to the agent.
	Block  bool
	Reason string
	// SystemMessage is the line shown to the person on an allow while
	// present with work owed (stopped, flagged), or on a stop let go past
	// the cap while away.
	SystemMessage string
	// Beside is a line shown to the person beside a held stop's reason: a
	// closing text's findings not put while the home-folder alarm holds the
	// stop (JudgeAlarm), which no other line would say.
	Beside string
	// Row is the away row that decided (1 to 7), or 0 while present.
	Row int
	// State is the session's state to save, when Save is set (while away).
	State SessionState
	Save  bool
	// Stop is a stop to record in the away record: the stop let go in place
	// of the block that would pass the host's cap, possibly forced by it.
	Stop *Stop
	// HandBacks are the hand-backs the verdict accepted, to record in the
	// away record under its lock, once per branch and head.
	HandBacks []OwedItem
	// whole is the whole owed text where Reason is the short repeat
	// (owedShort): the person's line past the cap is made from it, since the
	// person, unlike the agent, has not been given it turn after turn.
	whole string
	// wokeCounted is that State.Wakes holds a wake this check added for a
	// stop it let go (row 3); wakeTaken is that a later hold took that wake
	// back out (heldAfterAll).
	wokeCounted, wakeTaken bool
}

// Replaced is the state to save where the host is given another answer in v's
// place, prev being the session's state before this check and held whether that
// answer holds the stop. The marks of what a block of v said are put back
// (unmade). A wake v released the stop on is counted if the stop is let go and
// not if it is held.
func (v Verdict) Replaced(prev SessionState, stopHookActive, held bool) SessionState {
	next := v.State
	if v.Block {
		next = unmade(next, prev, stopHookActive)
	}
	switch {
	case held && v.wokeCounted:
		next.Wakes--
	case !held && v.wakeTaken:
		next.Wakes++
	}
	return next
}

// Judge is the stop verdict, pure over the away record, the owed set, the
// host's payload, the session's state and now. rec not holding at now is the
// person present: with owed work the stop is allowed with a line naming it,
// and with none silently. While away the rows of the plan are read in order
// and the first that matches decides:
//
//  1. the last message ends on a line ending in `?`, not yet blocked for
//     this message: block with the reroute's reason;
//  2. owed, the set's text not given in this chain, and the set changed (or
//     the first check) or no block that was made has given its whole text
//     (SessionState.WholeSaid): block with the repeat's text, naming the next
//     item and the count;
//  3. owed, not row 2, a qualifying wake, and the set's text already given by
//     a hold in this chain of held stops (SessionState.OwedSaid), or no capped
//     item owed, live work standing for every capped item (Owed.CappedAllLive)
//     within LiveWorkBound of the first check that found it, or the wake count
//     below two: allow (waiting; the wake count adds one if a capped item is
//     owed, live work does not stand for every one and the text was not given
//     in this chain);
//  4. owed, not row 2, a qualifying wake, a capped item owed, the wake count
//     at two and the text not given in this chain: block with the repeat's text,
//     saying the wait is past LiveWorkBound when live work stood
//     for every capped item, so it speaks once after each wake that fires;
//  5. owed, not row 2, no qualifying wake: block with the repeat's text, naming
//     the live work and since when when it stands for every capped item;
//  6. none owed, a qualifying wake: allow (waiting);
//  7. none owed, no qualifying wake: block, taking the next ready item first.
//
// The repeat's text is the short one (owedShort) for a set whose whole text a
// block that was made has given (SessionState.WholeSaid), and else the whole
// one (owedReason).
//
// Inside the session's conversation window (SessionState.Conversing) the
// rows are not read: the stop is allowed with the present line when nothing is
// owed or the session holds a qualifying wake, and otherwise blocked as row 5,
// naming the window, so a session the person spoke to is still read again once
// the window ends (dcn-2611262057069959); that block gives the repeat's text.
// A handed-back branch (settleHandBacks) is owed there no more than outside it,
// so every verdict of the window carries it in HandBacks to be recorded, as an
// away one does.
//
// stop_hook_active false opens a new chain of held stops, so rows 3 and 4 never
// read a text given in an earlier one (NewChain). It also drives the count of
// consecutive blocks (false sets it to one, true adds one, but sets it to one
// when the owed set moved since a stop the cap let go). A block whose count
// would pass the cap
// is not made: the stop is allowed, recorded as a stop possibly forced by the
// cap, with the owed reason as the person's line (iss-2611291415429473). The
// one exception is a question past the cap with nothing owed and a qualifying
// wake: it is allowed as row 6 allows a stop, waiting on that look, with no
// stop recorded and a line only where the reading has something to say of
// itself (readingWords).
func Judge(rec *Record, owed Owed, in StopInput, st SessionState, now time.Time) Verdict {
	away := rec.Holds(now)
	// Every check that reads the payload keeps the session's wakes, present or
	// away, cut short or not, so the prompt hook knows a wake set before the
	// mode was (iss-2611260602137306).
	kept, keptChanged := KeepWakes(st, in.SessionCrons, now)
	// A stop the host does not continue opens a new chain: the owed text an
	// earlier one gave is not this one's.
	if fresh, ended := NewChain(kept, in.StopHookActive); ended {
		kept, keptChanged = fresh, true
	}
	// A text given whole under another away record is given again: that
	// absence has ended since (iss-2612242131400579).
	if away && !kept.Under.Equal(rec.Start) {
		keptChanged = keptChanged || kept.WholeSaid != ""
		kept.WholeSaid, kept.Under = "", rec.Start
	}
	if owed.Incomplete {
		// The check ran out of its time budget: it fails open, allowing the
		// stop with a line naming what was not read, and, while away,
		// recording the stop. The session's state is left as it was but for
		// the wakes.
		v := Verdict{SystemMessage: incompleteLine(owed)}
		if away {
			v.Stop = &Stop{Kind: StopCheckIncomplete, Detail: incompleteDetail(owed)}
		}
		if keptChanged {
			v.Save, v.State = true, kept
		}
		return v
	}
	if st.Conversing(rec, now) {
		// The person typed a prompt in this session within the window, under
		// the record holding now (iss-2611260602137306): the session may wait
		// for them, so the stop is the present one, but while work is owed
		// only holding a wake, since nothing else would have the checks read
		// it again once the window ends (dcn-2611262057069959). The state is
		// kept as it was but for the wakes, so the away counts resume where
		// they stood once the window ends.
		next := kept
		next.SchemaVersion = SchemaVersion
		// The owed set is the away check's: a handed-back branch is not owed
		// here either, so the mark of the text given whole means one set. The
		// verdict carries the hand-back, since the session may not stop again.
		owed, handBacks := settleHandBacks(rec, owed, true)
		v := Verdict{Save: true, State: next, HandBacks: handBacks}
		if owed.Empty() {
			v.SystemMessage = allowedLine(owed)
			return v
		}
		deadline := wakeDeadline(owed, now)
		if _, _, wake := qualifyingWake(in.SessionCrons, now, deadline, in.Location); wake {
			v.SystemMessage = presentLine(owed)
			return v
		}
		tail := fmt.Sprintf("The person typed a prompt in this session, so you may stop to wait for their reply, but only holding a scheduled look: schedule one before %s (a cron that fires by then, the host's lateness included), so the away checks read this session again once the window ends; or carry on with the owed work.", clock(deadline, in.Location))
		v.Row, v.Reason = 5, owedReason(rec, owed, tail, false)
		if next.WholeSaid == owed.Fingerprint() {
			v.Reason, v.whole = owedShort(rec, owed, tail, false), v.Reason
		}
		return holdStop(v, next, in, owed, false, false, time.Time{})
	}
	owed, handBacks := settleHandBacks(rec, owed, away)
	if !away {
		v := Verdict{SystemMessage: droppedLine(owed)}
		if !owed.Empty() {
			v.SystemMessage = presentLine(owed)
		}
		if keptChanged {
			v.Save, v.State = true, kept
		}
		return v
	}

	next := kept
	next.SchemaVersion = SchemaVersion
	if cfp := owed.CappedFingerprint(); cfp != next.WakeFingerprint {
		next.Wakes, next.WakeFingerprint, next.WaitingSince = 0, cfp, time.Time{}
	}
	// Live work standing for every capped item makes the set waiting, not
	// stuck, within LiveWorkBound of the first check that found it.
	live, pastBound := owed.HasCapped() && owed.CappedAllLive(), false
	if live {
		// A span stored later than now (the clock stepped back) is moved to
		// now, the earlier of the two.
		if next.WaitingSince.IsZero() || next.WaitingSince.After(now) {
			next.WaitingSince = now
		}
		if now.Sub(next.WaitingSince) > LiveWorkBound {
			live, pastBound = false, true
		}
	}
	fp := owed.Fingerprint()
	changed := fp != st.Fingerprint
	next.Fingerprint = fp
	deadline := wakeDeadline(owed, now)
	_, look, wake := qualifyingWake(in.SessionCrons, now, deadline, in.Location)

	v := Verdict{Save: true, HandBacks: handBacks}
	// past is a block's tail, with what the bound now lets a riding item do,
	// whether or not that item is the one the block hands on.
	past := func(tail string) string {
		if !pastBound {
			return tail
		}
		return strings.TrimSpace(tail + " " + pastRiderTail(owed, pastRider(owed)))
	}
	if pastBound {
		owed.mayRun = pastRider(owed).Branch
	}
	qhash := ""
	if endsOnQuestion(in.LastAssistantMessage) {
		qhash = hashText(in.LastAssistantMessage)
	}
	// said is that a hold earlier in this chain already gave this set's text.
	said := next.OwedSaid == fp
	// repeat is rows 2, 4 and 5's text: the short one for a set whose whole
	// text a block gave, the whole one then kept for the person's line, and
	// else the whole one.
	repeat := func(tail string, waitSaid bool) (reason, whole string) {
		whole = owedReason(rec, owed, tail, waitSaid)
		if next.WholeSaid != fp {
			return whole, ""
		}
		return owedShort(rec, owed, tail, waitSaid), whole
	}
	switch {
	case qhash != "" && qhash != st.QuestionHash:
		v.Row, v.Reason = 1, questionReason(in.FacilitatorAuto)
		next.QuestionHash = qhash
		// The owed set is not taken as seen: the next check names it.
		next.Fingerprint = st.Fingerprint
	case !owed.Empty() && !said && (changed || next.WholeSaid != fp):
		// A set no made block gave whole is held, though it was seen: the cap
		// let its first hold go, or a hand-back undid it. A set this chain
		// already gave is not given again.
		v.Row = 2
		v.Reason, v.whole = repeat(past(""), false)
	case !owed.Empty() && wake && (said || !owed.HasCapped() || live || next.Wakes < MaxWakesUnchanged):
		v.Row = 3
		if owed.HasCapped() && !live && !said {
			next.Wakes++
			v.wokeCounted = true
		}
	case !owed.Empty() && wake:
		tail := "The set has not moved over two wakes: move the item, or take another."
		if pastBound {
			named := owed.liveNamed()
			tail = past(fmt.Sprintf("Live work has been waited on for %s since %s, longer than the bound of %s on one preflight: move the item, or take another.",
				BranchWord(named.Branch, 256), clock(next.WaitingSince, in.Location), shortDuration(LiveWorkBound)))
		}
		v.Row = 4
		v.Reason, v.whole = repeat(tail, pastBound)
	case !owed.Empty() && live:
		it := owed.liveNamed()
		v.Row = 5
		v.Reason, v.whole = repeat(
			fmt.Sprintf("%s is waiting on %s, live since %s: schedule a look before %s (a cron that fires by then, the host's lateness included), or take another meanwhile.",
				BranchWord(it.Branch, 256), termsafe.CleanProseLine(it.Live.What, 256), clock(it.Live.Since, in.Location), clock(deadline, in.Location)), true)
	case !owed.Empty():
		v.Row = 5
		v.Reason, v.whole = repeat(past(
			fmt.Sprintf("If it cannot move, take another or schedule a look before %s (a cron that fires by then, the host's lateness included).", clock(deadline, in.Location))), false)
	case wake:
		v.Row = 6
	default:
		v.Row = 7
		v.Reason = fmt.Sprintf("abcd: the person is away and nothing is owed: take the next ready item first (reserve it with `abcd reserve <id>`); only if none can be taken alone, schedule a look before %s (a cron that fires by then, the host's lateness included).",
			clock(deadline, in.Location))
		n := droppedNote(owed)
		if u := readingWords(owed, maxOwedReason-len(v.Reason)-len(n)-2); u != "" {
			v.Reason += " " + u
		}
		if n != "" {
			v.Reason += " " + n
		}
	}

	if v.Reason == "" {
		// Rows 3 and 6 allow the stop; the branches the checklist dropped
		// are still named, to the person (iss-2612162309243963), and what was
		// not read with them.
		v.SystemMessage = allowedLine(owed)
		v.Block = false
		next.State, next.NextLook, next.Blocks = StateWaiting, look, 0
		v.State = next
		return v
	}
	// A stop the cap let go is followed by a fresh count once the owed set
	// moves, though the host still says it continues; a question's block
	// keeps the set as last seen, so it restarts nothing.
	return holdStop(v, next, in, owed, st.State == StateStopped && next.Fingerprint != st.Fingerprint, wake, look)
}

// holdStop is the verdict v blocking the stop, with next the session's state:
// the session is working, and the count of consecutive blocks moves as
// stop_hook_active says, restarting at one when restart is set (the owed set
// changed since a stop the cap let go). The block that would pass the cap is
// not made: abcd lets the stop go itself, recording it as a stop possibly
// forced by the cap and giving the person the owed reason as their line
// (iss-2611291415429473), since a host that does not end the chain at its own
// cap resumes the session on every block. A block for owed work that is made
// marks the set's text as given in this chain (SessionState.OwedSaid), and as
// given whole (SessionState.WholeSaid) where its reason is the whole text. wake
// and look are the qualifying wake and its next fire time: a question let go past
// the cap with nothing owed and a wake waits on it, as row 6 does, recording
// nothing.
func holdStop(v Verdict, next SessionState, in StopInput, owed Owed, restart, wake bool, look time.Time) Verdict {
	v.Block = true
	next.State, next.NextLook = StateWorking, time.Time{}
	if in.StopHookActive && !restart {
		next.Blocks++
	} else {
		next.Blocks = 1
	}
	limit := in.Cap
	if limit <= 0 {
		limit = DefaultBlockCap
	}
	if next.Blocks > limit {
		// The person's line keeps the owed reason, less the line addressed to
		// the agent alone.
		full := v.Reason
		if v.whole != "" {
			full = v.whole
		}
		row, body := v.Row, strings.Replace(strings.TrimPrefix(full, "abcd: "), " "+DeclinedCallLine(), "", 1)
		if row == 1 && owed.Empty() && wake {
			// Nothing owed and a qualifying wake: the question is let go
			// as row 6 lets a stop go, waiting on that look, with nothing
			// recorded.
			v.Block = false
			next.State, next.NextLook, next.Blocks = StateWaiting, look, 0
			v.State = next
			if u := readingWords(owed, maxStopLine-len("abcd: ")); u != "" {
				v.SystemMessage = "abcd: " + u
			}
			return v
		}
		if row == 1 {
			// A question blocked past the cap is a stop like any other:
			// with work owed, or with none and no look scheduled. Its
			// reason speaks to the agent of the question, so the person's
			// line names what the stop leaves instead.
			row, body = 7, "the person is away, nothing is owed and no look is scheduled."
			if !owed.Empty() {
				row, body = 2, fmt.Sprintf("the person is away and work is owed (%s). Next: %s.", count(len(owed.Items), "item", "items"), describeItem(nextMovable(owed)))
			} else if u := readingWords(owed, maxStopLine/2); u != "" {
				body += " " + u
			}
			if n := droppedNote(owed); n != "" {
				body += " " + n
			}
		}
		switch row {
		case 2, 4, 5:
			v.Stop = &Stop{Kind: StopWorkOwed, Detail: describeItem(nextMovable(owed)), PossiblyForcedByCap: true}
		case 7:
			// With nothing owed, the stop's detail is the branches the
			// checklist dropped, when it dropped any still unpushed.
			detail := ""
			if w := droppedWords(owed); w != "" {
				detail = "dropped by the checklist: " + w
			}
			v.Stop = &Stop{Kind: StopNoNextLook, Detail: detail, PossiblyForcedByCap: true}
		}
		next.State = StateStopped
		v.Block = false
		v.SystemMessage = termsafe.CleanProseLine(fmt.Sprintf("abcd: the stop was let go, the cap of %d holds in a row being reached: %s", limit, body), maxStopLine)
	} else if v.Row == 2 || v.Row == 4 || v.Row == 5 {
		next.OwedSaid = owed.Fingerprint()
		if v.whole == "" {
			next.WholeSaid = next.OwedSaid
		}
	}
	v.State = next
	return v
}

// maxStopLine bounds the person's line on a stop the cap let go, as the stop
// hook bounds every systemMessage it writes.
const maxStopLine = 1024

// heldAfterAll is v held after all, by a hold that comes once Judge has let the
// stop go: one block more, counted from st, the session's state before this
// check, and false, with v as it was, where that block would pass the host's
// cap. A held stop is no stop, so none is recorded, and a wake this check
// counted for the release is taken back (iss-2612230851374779).
func heldAfterAll(v Verdict, in StopInput, st SessionState) (Verdict, bool) {
	blocks := 1
	if in.StopHookActive {
		blocks = st.Blocks + 1
	}
	limit := in.Cap
	if limit <= 0 {
		limit = DefaultBlockCap
	}
	if blocks > limit {
		return v, false
	}
	v.State.State, v.State.NextLook, v.State.Blocks = StateWorking, time.Time{}, blocks
	if v.wokeCounted {
		v.State.Wakes--
		v.wokeCounted, v.wakeTaken = false, true
	}
	v.Block, v.Stop = true, nil
	return v, true
}

// settleHandBacks applies the hand-back rule at the verdict (F1,
// dcn-2610181035355741): only while away and only under --hold-pushes is an
// item handed back, and then only an unpushed branch's item with its head;
// every other item the reader handed back is put back among the owed items.
func settleHandBacks(rec *Record, owed Owed, away bool) (Owed, []OwedItem) {
	if len(owed.HandedBack) == 0 {
		return owed, nil
	}
	items := append([]OwedItem(nil), owed.Items...)
	var accepted []OwedItem
	for _, h := range owed.HandedBack {
		if away && rec.HoldPushes && h.Kind == OwedUnpushed && h.Branch != "" && h.Head != "" {
			accepted = append(accepted, h)
			continue
		}
		items = append(items, h)
	}
	owed.Items, owed.HandedBack = items, nil
	return owed, accepted
}

// endsOnQuestion reports whether the message's last line, trailing space and
// emphasis marks aside, ends in a question mark.
func endsOnQuestion(msg string) bool {
	return strings.HasSuffix(strings.TrimRight(msg, " \t\r\n*_"), "?")
}

func hashText(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:16])
}

func questionReason(auto bool) string {
	return "abcd: your last message ends on a question, and the person is away, so no one will answer it. Do not ask it.\n" + QuestionRoute(auto)
}

// pastRider is the item a block past LiveWorkBound tells it may run a preflight
// of its own: of those that ride another branch's run, the first in Next's
// order, which is the one handed on where that one rides. The zero item with
// none.
func pastRider(owed Owed) OwedItem {
	var riders []OwedItem
	for _, i := range owed.Items {
		if i.Live != nil && i.Live.Carrier != "" {
			riders = append(riders, i)
		}
	}
	item, _ := Owed{Items: riders}.Next()
	return item
}

// pastRiderTail is what a block says of item once the wait is past
// LiveWorkBound and item rides another branch's run: its reason says to start
// no preflight of its own, which no longer holds. It names the branch, since
// the block may hand on another item. "" for any other item.
func pastRiderTail(owed Owed, item OwedItem) string {
	switch {
	case item.Live == nil || item.Live.Carrier == "":
		return ""
	case mayBeAnothers(owed, item):
		return "This wait has gone on too long: " + BranchWord(item.Branch, 256) + " may now run a preflight of its own, if this session made the branch."
	}
	return "This wait has gone on too long: " + BranchWord(item.Branch, 256) + " may now run a preflight of its own."
}

// DeclinedCallLine is the one line the stop's whole owed text and the away
// block both carry (iss-2612022221066637): a tool call the person or a hook
// declined stays declined until the person says otherwise, and is not to be
// reached by another route, but it never stops the rest of the work, so a
// session told work is owed takes other work rather than holding every lane.
// The judge does not know which item a declined call served, so the line
// never sends the session to the next item it names, which may be that one.
func DeclinedCallLine() string {
	return "A declined tool call stays declined until the person says otherwise: do not reach that act another way; take other owed work, passing over any item that needs it."
}

// owedReason is the whole text a stop held for owed work gives the first time
// for a set: owedShort's words, that a declined call stays declined, the
// reading's notes, the dropped branches, and last the other owed items by name
// (alsoOwed): the person's line on a stop the cap let go is this reason cut at
// maxStopLine, so the cut takes the list before anything else. The whole is
// held to maxOwedReason (fitted).
func owedReason(rec *Record, owed Owed, tail string, waitSaid bool) string {
	head := owedShort(rec, owed, tail, waitSaid) + " " + DeclinedCallLine()
	var parts []string
	for _, n := range owed.Notes {
		parts = append(parts, termsafe.CleanProseLine(n, maxReasonNote))
	}
	notes := len(parts)
	if n := droppedNote(owed); n != "" {
		parts = append(parts, n)
	}
	if s := alsoOwed(rec, owed, nextMovable(owed)); s != "" {
		parts = append(parts, s)
	}
	return head + fitted(parts, notes, maxOwedReason-len(head))
}

// fitted joins those of parts that fit in room bytes, each after a space, in
// their order, each whole or left out. The parts from index first on (the
// dropped branches and the list of other items) are fitted before the notes
// ahead of them. Where any is left out, the text ends by saying how many.
func fitted(parts []string, first, room int) string {
	total := 0
	for _, p := range parts {
		total += len(p) + 1
	}
	if total > room {
		room -= len(" 9999 parts left out for length.")
	}
	keep := make([]bool, len(parts))
	for k := range parts {
		i := (first + k) % len(parts)
		if n := len(parts[i]) + 1; n <= room {
			keep[i], room = true, room-n
		}
	}
	var b strings.Builder
	left := 0
	for i, p := range parts {
		if keep[i] {
			b.WriteString(" " + p)
		} else {
			left++
		}
	}
	if left > 0 {
		b.WriteString(" " + count(left, "part", "parts") + " left out for length.")
	}
	return b.String()
}

// owedShort is what a stop repeats over an owed set whose text was given: the
// count, the next item, one that can move, that it waits where none can, what
// to do about it and the caller's tail, and nothing else. waitSaid is set where
// the caller's tail already speaks of the named item's wait.
func owedShort(rec *Record, owed Owed, tail string, waitSaid bool) string {
	item := nextMovable(owed)
	var b strings.Builder
	fmt.Fprintf(&b, "abcd: the person is away and work is owed (%s). Next: %s.", count(len(owed.Items), "item", "items"), describeItem(item))
	var follow string
	switch {
	case mayBeAnothers(owed, item):
		follow = unclaimedWords(rec, item)
	case needsPush(item.Kind) && item.Live != nil && item.Live.Carrier != "":
		// A push now would need a preflight of its own, and the carrier's
		// run covers the branch: it is given no push words.
	case needsPush(item.Kind):
		follow = pushWords(rec, item)
	}
	// The named item is waiting on live work: said here, naming the branch,
	// unless the row's own tail already speaks of that wait (waitSaid, set by
	// the row, never read from the text). The advice to take another item is
	// not repeated when the sentence after already gives it. A riding item's
	// own reason says what it waits for, so it is not said again.
	if item.Live != nil && item.Live.Carrier == "" && !waitSaid {
		w := fmt.Sprintf("%s is waiting on %s.", BranchWord(item.Branch, 256), termsafe.CleanProseLine(item.Live.What, 256))
		if !strings.Contains(follow, "take another item meanwhile") {
			w = strings.TrimSuffix(w, ".") + ": take another item meanwhile."
		}
		b.WriteString(" " + w)
	}
	if follow != "" {
		b.WriteString(" " + follow)
	}
	if tail != "" {
		b.WriteString(" " + tail)
	}
	return b.String()
}

// canMove reports whether there is something to do for i now: no live work
// stands for it, and it is not a stacked branch waiting only on checks still
// running (never capped; a renewal, never capped either, is the session's to
// make).
func canMove(i OwedItem) bool {
	return i.Live == nil && (i.Capped || i.Kind != OwedStacked)
}

// nextMovable is the item every line of the stop's that names one item to work
// on names: in Next's order, the first that can move and is not perhaps
// another session's (mayBeAnothers), else the first that can move, else Next's
// own.
func nextMovable(owed Owed) OwedItem {
	var mine, movable []OwedItem
	for _, i := range owed.Items {
		if !canMove(i) {
			continue
		}
		movable = append(movable, i)
		if !mayBeAnothers(owed, i) {
			mine = append(mine, i)
		}
	}
	for _, set := range [][]OwedItem{mine, movable} {
		if item, ok := (Owed{Items: set}).Next(); ok {
			return item
		}
	}
	item, _ := owed.Next()
	return item
}

// mayBeAnothers reports whether item's branch may be another session's: it is
// owed only if this session made it (Unclaimed), or the live sessions were not
// read (Owed.LiveUnread) and no record names this session as its maker
// (SessionMade). The stop gives it no act to take without that condition,
// handed on or listed.
func mayBeAnothers(owed Owed, item OwedItem) bool {
	return item.Unclaimed || owed.LiveUnread && item.Branch != "" && !item.SessionMade
}

// The bounds on alsoOwed's sentence, which maxReasonNote bounds in bytes too:
// how many names it gives, the rest counted, and each name's own cap.
const (
	maxOwedNames  = 12
	owedNameBytes = 80
)

// The parts of alsoOwed's sentence, in the order it gives them.
const (
	owedMoves = iota // can move
	owedMaybe        // only if this session made the branch
	owedWaits        // waiting, nothing to do now
	owedParts
)

// owedGroup is names alsoOwed gives together, in its part, after head and
// before tail.
type owedGroup struct {
	part       int
	head, tail string
	names      []string
}

// alsoOwed is the sentence naming the owed items beside next, by the state
// each is in, never an act to take; "" with none. A branch is named once, under
// the first of its kinds in owedKinds' order that can move, or that waits where
// none can, and next's own, or one the tail tells it may run its own preflight
// (Owed.mayRun), not at all. Where the live sessions were not read,
// every branch that can move, but one the record says this session made, is
// named as owed only if this session made it.
// Where one that can move has a push to come (a stacked branch counted as
// one), the person's condition on pushes follows the names (pushCondition). It
// ends at a name or that condition, and counts apart the names its bounds leave
// out.
func alsoOwed(rec *Record, owed Owed, next OwedItem) string {
	seen := map[string]bool{owedSubject(next): true}
	if owed.mayRun != "" {
		seen[owedSubject(OwedItem{Branch: owed.mayRun})] = true
	}
	var groups []owedGroup
	total, moving := 0, 0
	// Of every item, not only the one that names its branch: a branch listed
	// as stacked may hold commits not pushed too. A stacked branch counts, its
	// merge having a push to come.
	pushes := slices.ContainsFunc(owed.Items, func(i OwedItem) bool {
		return canMove(i) && (needsPush(i.Kind) || i.Kind == OwedStacked) && owedSubject(i) != owedSubject(next)
	})
	// The items that can move first, so a branch with one of each is named with
	// them.
	for _, moves := range []bool{true, false} {
		for _, kind := range owedKinds() {
			for _, i := range owed.Items {
				if i.Kind != kind || canMove(i) != moves || seen[owedSubject(i)] {
					continue
				}
				seen[owedSubject(i)] = true
				g := owedGroup{part: owedMoves, head: owedHead(kind)}
				switch {
				case !moves:
					g = owedGroup{part: owedWaits, tail: " (" + waitLabel(i) + ")"}
				case mayBeAnothers(owed, i):
					g = owedGroup{part: owedMaybe}
				default:
					moving++
				}
				at := slices.IndexFunc(groups, func(o owedGroup) bool {
					return o.part == g.part && o.head == g.head && o.tail == g.tail
				})
				if at < 0 {
					at, groups = len(groups), append(groups, g)
				}
				groups[at].names = append(groups[at].names, owedListName(i))
				total++
			}
		}
	}
	// By part, so the names left out are the waiting ones first.
	slices.SortStableFunc(groups, func(a, b owedGroup) int { return a.part - b.part })
	heads := [owedParts]string{
		fmt.Sprintf("%d that can move: ", moving),
		"only if this session made the branch, else leave it untouched: ",
		"waiting, nothing to do now: ",
	}
	sentence := func(shown int) string {
		var parts [owedParts][]string
		left := shown
		for _, g := range groups {
			if n := min(left, len(g.names)); n > 0 {
				left -= n
				parts[g.part] = append(parts[g.part], g.head+strings.Join(g.names[:n], ", ")+g.tail)
			}
		}
		var said []string
		for p, names := range parts {
			if len(names) == 0 {
				continue
			}
			head := heads[p]
			if len(said) > 0 {
				head = strings.ToUpper(head[:1]) + head[1:]
			}
			said = append(said, head+strings.Join(names, "; "))
		}
		// The first part said is one that can move whenever a push is to
		// come, so the condition ends it, and the bound never leaves it out.
		if pushes && len(said) > 0 {
			said[0] += ". " + pushCondition(rec)
		}
		s := "Also owed: " + strings.Join(said, ". ") + "."
		if more := total - shown; more > 0 {
			s += fmt.Sprintf(" %d more not named here.", more)
		}
		return s
	}
	for shown := min(total, maxOwedNames); shown > 0; shown-- {
		if s := sentence(shown); len(s) <= maxReasonNote {
			return s
		}
	}
	return ""
}

// pushCondition is the person's condition on the pushes the listed items have
// to come, with no full stop.
func pushCondition(rec *Record) string {
	if rec != nil && rec.HoldPushes {
		return "Pushes wait for the person: queue each as `abcd mode queue 'push <branch>' --act held-push`"
	}
	return "Push only if your standing instruction allows"
}

// owedSubject is what an item is about: its branch, or its record.
func owedSubject(i OwedItem) string {
	if i.Branch != "" {
		return "branch\x00" + i.Branch
	}
	return "record\x00" + i.Record
}

// owedHead is the words before the items of kind that can move.
func owedHead(kind OwedKind) string {
	switch kind {
	case OwedRenewal:
		return "reservation to renew "
	case OwedFailing:
		return "failing pull request "
	case OwedBehind:
		return "behind its base "
	case OwedStacked:
		return "work needed on "
	case OwedUnpushed:
		return "commits not pushed on "
	case OwedUncarried:
		return "reservation with no pull request "
	}
	return ""
}

// owedListName is an item's name in alsoOwed's sentence.
func owedListName(i OwedItem) string {
	if i.Branch == "" {
		return termsafe.CleanProseLine(i.Record, owedNameBytes)
	}
	name := BranchWord(i.Branch, owedNameBytes)
	if i.PR > 0 && (i.Kind == OwedFailing || i.Kind == OwedBehind) {
		return fmt.Sprintf("#%d (%s)", i.PR, name)
	}
	return name
}

// waitLabel is what an item that cannot move waits for, in a few words.
func waitLabel(i OwedItem) string {
	switch {
	case i.Live == nil:
		return "its checks"
	case i.Live.Carrier != "":
		return BranchWord(i.Live.Carrier, owedNameBytes) + "'s preflight"
	case i.Live.waitsFor != "":
		return i.Live.waitsFor
	}
	return termsafe.CleanProseLine(i.Live.What, owedNameBytes)
}

// droppedWords names the branches the checklist dropped that still hold
// commits not pushed (Owed.Dropped), each with how many, at most
// maxHeldNamed of them whole and a count of the rest; "" with none.
func droppedWords(owed Owed) string {
	if len(owed.Dropped) == 0 {
		return ""
	}
	named, more := owed.Dropped, ""
	if len(named) > maxHeldNamed {
		named, more = named[:maxHeldNamed], fmt.Sprintf(" and %d more", len(owed.Dropped)-maxHeldNamed)
	}
	parts := make([]string, len(named))
	for i, d := range named {
		where := "not on any remote"
		if d.Upstream {
			where = "not on its upstream"
		}
		parts[i] = fmt.Sprintf("%s (%s %s)", BranchWord(d.Branch, echoCap*2), count(d.Commits, "commit", "commits"), where)
	}
	return strings.Join(parts, ", ") + more
}

// droppedNote is the agent's sentence naming the branches the checklist
// dropped (iss-2612162309243963), carried once by the whole owed text and by
// the nothing-owed reason; "" with none.
func droppedNote(owed Owed) string {
	w := droppedWords(owed)
	if w == "" {
		return ""
	}
	return termsafe.CleanProseLine("dropped by your checklist, so not owed: "+w+"; deleting a branch is the person's act, so leave it.", maxReasonNote)
}

// droppedPerson is the person's clause naming the branches the checklist
// dropped; "" with none.
func droppedPerson(owed Owed) string {
	w := droppedWords(owed)
	if w == "" {
		return ""
	}
	return "the session's checklist dropped " + w + ", so the stop does not count it as owed; deleting a branch is yours to decide"
}

// unreadWords names the sources of owed work a reading did not read
// (Owed.Unread), for the texts that would otherwise say only that nothing is
// owed: within room bytes, each note cut to maxReasonNote, those that do not
// fit counted, the first always said; "" where all were read. It is taken from
// Owed.Unread, never from the reason's text, which leaves notes out for length
// (iss-2612230851399298).
func unreadWords(owed Owed, room int) string {
	if len(owed.Unread) == 0 {
		return ""
	}
	const lead = "Not all was read, so more may be owed than the check counted:"
	spare := len("; and 9999 more not said here.")
	var b strings.Builder
	b.WriteString(lead)
	for i, n := range owed.Unread {
		sep := " "
		if i > 0 {
			sep = "; "
		}
		note := strings.TrimSuffix(termsafe.CleanProseLine(n, min(maxReasonNote, room-len(lead)-spare)), ".")
		if i > 0 && b.Len()+len(sep)+len(note)+spare > room {
			fmt.Fprintf(&b, "; and %d more not said here", len(owed.Unread)-i)
			break
		}
		b.WriteString(sep + note)
	}
	return b.String() + "."
}

// readingWords reports on the reading for a text that has no owed work to name.
// Unread sources come first, in unreadWords' form, and the lines of
// Owed.NotOwed, work that was looked at and left out, follow unchanged but for
// being cut to fit room. It returns "" when there is nothing of either kind.
func readingWords(owed Owed, room int) string {
	words := unreadWords(owed, room)
	for _, n := range owed.NotOwed {
		sep := ""
		if words != "" {
			sep = " "
		}
		if left := min(maxReasonNote, room-len(words)-len(sep)); left > 0 {
			words += sep + termsafe.CleanProseLine(n, left)
		}
	}
	return words
}

// allowedLine is the person's line on a stop allowed with nothing owed to name,
// by rows 3 and 6 and inside the conversation window: the branches the checklist
// dropped, then what the reading says of itself (readingWords); "" with neither.
func allowedLine(owed Owed) string {
	line, lead := droppedLine(owed), "abcd: "
	if line != "" {
		lead = line + " "
	}
	u := readingWords(owed, maxStopLine-len(lead))
	if u == "" {
		return line
	}
	return lead + u
}

// droppedLine is the person's line on a stop allowed with nothing else to
// name, naming the branches the checklist dropped; "" with none.
func droppedLine(owed Owed) string {
	p := droppedPerson(owed)
	if p == "" {
		return ""
	}
	return "abcd: " + p + "."
}

// needsPush reports whether an item's next act, once the local work is done,
// is a push (or opening a pull request, the same kind of act).
func needsPush(k OwedKind) bool {
	switch k {
	case OwedUnpushed, OwedUncarried, OwedBehind, OwedFailing:
		return true
	}
	return false
}

// pushWords is the reason's sentence for an item that needs a push
// (dcn-2610181016510153, refined by dcn-2610181035355741). It defers to the
// person's standing instruction and never names the away mode as leave.
func pushWords(rec *Record, item OwedItem) string {
	if rec != nil && rec.HoldPushes {
		return fmt.Sprintf("With --hold-pushes the person has said pushes wait: finish the local work (the merge from the base, the preflight), then queue the push naming the branch, as %s.", queuedPush(item))
	}
	return fmt.Sprintf("Do the local work, then push if your standing instruction allows; queue only if the person has said pushes wait. A push you may not send stays owed: queue it with %s for the person and take another item meanwhile.", queuedPush(item))
}

// queuedPush is the command that queues item's push for the person, naming its
// branch, or <branch> where the item names none.
func queuedPush(item OwedItem) string {
	target := "<branch>"
	if item.Branch != "" {
		target = clean(oneWord(item.Branch))
	}
	return "`abcd mode queue " + shellWord("push "+target) + " --act held-push`"
}

// maxReasonNote bounds each note the stop's reason carries. A note naming up
// to maxHeldNamed branches whole needs more than 256 bytes once the names are
// long, so it is 512, the bound the away mode's own report gives each note.
const maxReasonNote = 512

// unclaimedWords is the reason's words for an item owed only if this session
// made its branch (OwedItem.Unclaimed, iss-2611211734561033), in place of
// pushWords: it says the item is owed only on that condition, tells the
// session that made it how to discharge it as pushWords would (push it if its
// standing instruction allows, or, with --hold-pushes, queue the push naming
// the branch, the queued step the hand-back releases), and tells any other
// session that the branch is a peer's, to be left untouched. A riding branch
// is given no push words here either: the session that made it is told to
// wait for the run it rides. An item not marked Unclaimed is here because the
// live sessions were not read (mayBeAnothers), so the words give that ground.
func unclaimedWords(rec *Record, item OwedItem) string {
	made := "If this session made it, do the local work, then push it if your standing instruction allows."
	switch {
	case item.Live != nil && item.Live.Carrier != "":
		made = "If this session made it, wait for that run: start and push nothing of its own."
	case rec != nil && rec.HoldPushes:
		made = fmt.Sprintf("If this session made it, the person has said pushes wait: finish the local work, then queue the push as usual, as %s.", queuedPush(item))
	}
	ground := "no record names the session that did, and another live session works in this copy"
	if !item.Unclaimed {
		ground = "the live sessions were not read, so it may be another session's"
	}
	return "This branch is owed only if this session made it: " + ground + ". " +
		made + " If this session did not make it, it is a peer's: leave it untouched, and never commit to it, merge it or push it."
}

// shellWord is s as one word of a command the reason suggests: as it is when
// it holds only characters no shell reads specially, else single-quoted
// (shellquote.Single), so a branch name or record id holding `$(…)`, a
// backquote or a quote cannot run anything when the suggestion is pasted.
func shellWord(s string) string {
	if s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._/-", r))
	}) < 0 {
		return s
	}
	return shellquote.Single(s)
}

// describeItem names an owed item in plain words: the reader's reason when it
// wrote one, which already names the item, each branch in it as one word
// (shownName), else words built from its fields.
func describeItem(i OwedItem) string {
	if i.Reason != "" {
		return termsafe.CleanProseLine(i.Reason, 256)
	}
	pr := ""
	if i.PR > 0 {
		pr = fmt.Sprintf("pull request #%d", i.PR)
		if i.Branch != "" {
			pr += " (" + BranchWord(i.Branch, echoCap*2) + ")"
		}
	}
	var s string
	switch i.Kind {
	case OwedRenewal:
		s = "the reservation on " + clean(i.Record) + " is due for renewal"
	case OwedFailing:
		s = orBranch(pr, i.Branch) + " is failing its checks"
	case OwedBehind:
		s = orBranch(pr, i.Branch) + " is behind its base"
	case OwedStacked:
		s = "branch " + BranchWord(i.Branch, echoCap*2) + " is stacked on a change still open and needs work"
	case OwedUnpushed:
		s = "branch " + BranchWord(i.Branch, echoCap*2) + " has commits not pushed"
	case OwedUncarried:
		s = "the reservation on " + clean(i.Record) + " has no open pull request carrying its work"
	default:
		s = clean(string(i.Kind)) + " " + BranchWord(i.Branch+i.Record, echoCap*2)
	}
	return s
}

func orBranch(pr, branch string) string {
	if pr != "" {
		return pr
	}
	return "branch " + BranchWord(branch, echoCap*2)
}

// shownName is a branch or ref name as prose shows it: one word (oneWord), with
// each ' in it shown as '?' too. A command's own word keeps the ' (queuedPush).
func shownName(name string) string { return strings.ReplaceAll(oneWord(name), "'", "?") }

// oneWord is a branch or ref name with every Unicode space in it shown as '?'.
// git allows a name the spaces that cleaning a line turns into plain ones, so a
// name could read as words of the line's own.
func oneWord(name string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsSpace(c) {
			return '?'
		}
		return c
	}, name)
}

// BranchWord is a branch or ref name as a line prints it: one word, cleaned
// and cut to capBytes. Keys, comparisons and git arguments keep the raw name.
func BranchWord(name string, capBytes int) string {
	return termsafe.CleanProseLine(shownName(name), capBytes)
}

// incompleteDetail is what an incomplete reading's notes say was not read.
func incompleteDetail(owed Owed) string {
	for _, n := range owed.Notes {
		if strings.Contains(n, "ran out of its time budget") {
			return termsafe.CleanProseLine(n, 256)
		}
	}
	return "the check ran out of its time budget"
}

// incompleteLine is the person's line on a stop allowed because the check ran
// out of its time budget.
func incompleteLine(owed Owed) string {
	line := "abcd: the stop was allowed: " + incompleteDetail(owed)
	if !owed.Empty() {
		line += "; work read as owed so far: " + describeItem(nextMovable(owed))
	}
	return line + "."
}

// presentLine is the person's line on a stop while present with work owed,
// naming too the branches the checklist dropped.
func presentLine(owed Owed) string {
	line := fmt.Sprintf("abcd: stopped with work owed (%s); next: %s", count(len(owed.Items), "item", "items"), describeItem(nextMovable(owed)))
	if p := droppedPerson(owed); p != "" {
		line += "; " + p
	}
	return line + "."
}

// shortDuration is d as a person reads it: 18h, not 18h0m0s.
func shortDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}

func clock(t time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.Local
	}
	return t.In(loc).Format("15:04 MST")
}
