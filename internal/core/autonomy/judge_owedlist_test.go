package autonomy

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// judge_owedlist_test.go: the refusal names everything it holds owed
// (iss-2612201444191976): the next item, one that can move, and then the
// others by what can be done about them. Only the text is new.

// onRide is item waiting on carrier's running preflight, as markRiding marks
// it.
func onRide(item OwedItem, carrier string) OwedItem {
	item.Live = &LiveWork{What: carrier + "'s preflight, whose commit holds this branch",
		Since: time.Date(2026, 10, 18, 20, 30, 0, 0, time.UTC), Carrier: carrier}
	return item
}

func pushItem(branch string) OwedItem {
	return OwedItem{Kind: OwedUnpushed, Capped: true, Branch: branch, Head: "cccc"}
}

func stackedItem(branch string) OwedItem {
	return OwedItem{Kind: OwedStacked, Capped: true, Branch: branch, Head: "dddd"}
}

// pushIfAllowed is what the list adds where a listed item has a push to come.
const pushIfAllowed = " Push only if your standing instruction allows."

// listed is the refusal's list of the other items, which stands last; "" when
// there is none.
func listed(reason string) string {
	if i := strings.Index(reason, "Also owed: "); i >= 0 {
		return reason[i:]
	}
	return ""
}

func refusal(t *testing.T, items ...OwedItem) string {
	t.Helper()
	return owedReason(awayRec(at(t, "2026-10-18 21:00"), false), owedOf(items...), "", false)
}

func wantList(t *testing.T, reason, want string) {
	t.Helper()
	if got := listed(reason); got != want {
		t.Errorf("the list of what else is owed:\n got %q\nwant %q\nin %q", got, want, reason)
	}
}

// 1: the other items are named by kind.
func TestRefusalNamesTheOtherItemsByKind(t *testing.T) {
	reason := refusal(t, renewalDue, failingPR, unpushedBr, uncarried)
	wantList(t, reason, "Also owed: 3 that can move: failing pull request #13 (feat/failing); commits not pushed on feat/unpushed; reservation with no pull request iss-5."+pushIfAllowed)
}

// 2: a branch with two items is named once, under the first of its kinds, and
// the next item's own branch is not named again.
func TestRefusalNamesABranchOnce(t *testing.T) {
	wantList(t, refusal(t, behindPR, stackedItem("feat/x"), pushItem("feat/x")),
		"Also owed: 1 that can move: work needed on feat/x."+pushIfAllowed)
	wantList(t, refusal(t, stackedItem("feat/y"), pushItem("feat/y"), pushItem("feat/z")),
		"Also owed: 1 that can move: commits not pushed on feat/z."+pushIfAllowed)
}

// 14: a branch with one item that waits and one that can move is named with
// those that can move.
func TestRefusalNamesABranchThatCanMoveWithThoseThatDo(t *testing.T) {
	wantList(t, refusal(t, behindPR, stackedWait, pushItem("feat/waiting")),
		"Also owed: 1 that can move: commits not pushed on feat/waiting."+pushIfAllowed)
}

// 3: what waits is named apart, each run once, a carrier's own branch with
// those that ride it.
func TestRefusalGroupsWhatWaits(t *testing.T) {
	own := pushItem("feat/bundle")
	own.Live = &LiveWork{What: "a whole test run (abcd process 4242)", waitsFor: "feat/bundle's preflight"}
	reason := refusal(t, uncarried,
		onRide(stackedItem("feat/f"), "feat/bundle"),
		onRide(pushItem("feat/f"), "feat/bundle"),
		onRide(pushItem("feat/g"), "feat/bundle"),
		own,
		onRide(pushItem("feat/h"), "feat/second"))
	wantList(t, reason, "Also owed: waiting, nothing to do now: feat/f, feat/g, feat/bundle (feat/bundle's preflight); feat/h (feat/second's preflight).")
}

// 4: at most twelve names, and at most maxReasonNote bytes, ending at a name,
// with the rest counted.
func TestRefusalBoundsItsList(t *testing.T) {
	for name, c := range map[string]struct {
		pad   string
		shown int
	}{
		"short names": {"", 12},
		"long names":  {"-" + strings.Repeat("x", 100), 4},
	} {
		t.Run(name, func(t *testing.T) {
			var items []OwedItem
			var names []string
			for i := 1; i <= 14; i++ {
				branch := fmt.Sprintf("feat/%02d%s", i, c.pad)
				items = append(items, pushItem(branch))
				if len(branch) > 80 {
					branch = branch[:80]
				}
				names = append(names, branch)
			}
			got := listed(refusal(t, items...))
			want := fmt.Sprintf("Also owed: 13 that can move: commits not pushed on %s.%s %d more not named here.", strings.Join(names[1:1+c.shown], ", "), pushIfAllowed, 13-c.shown)
			if got != want {
				t.Errorf("the list:\n got %q\nwant %q", got, want)
			}
			if len(got) > maxReasonNote {
				t.Errorf("the list is %d bytes, over %d", len(got), maxReasonNote)
			}
		})
	}
}

// 5: a listed name is cleaned.
func TestRefusalCleansANameItLists(t *testing.T) {
	got := listed(refusal(t, behindPR, pushItem("feat/a\x1bb")))
	if !strings.Contains(got, "commits not pushed on feat/a") || strings.ContainsRune(got, 0x1b) {
		t.Errorf("the list = %q, want the branch named with its control character gone", got)
	}
}

// 6: with one item owed there is no list.
func TestRefusalWithOneItemListsNothing(t *testing.T) {
	if reason := refusal(t, unpushedBr); strings.Contains(reason, "Also owed") {
		t.Errorf("one item owed, and a list: %q", reason)
	}
}

// 7: what the list is built from changes no verdict, state or fingerprint.
func TestRefusalListChangesNoVerdict(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	plain := stackedBr
	plain.Live = &LiveWork{What: "a whole test run", Since: now}
	carried := stackedBr
	carried.Live = &LiveWork{What: "a whole test run", Since: now, Carrier: "feat/bundle", waitsFor: "feat/bundle's preflight"}
	peers := unpushedBr
	peers.Unclaimed = true
	a, b := owedOf(plain, unpushedBr), owedOf(carried, peers)
	if a.Fingerprint() != b.Fingerprint() || a.CappedFingerprint() != b.CappedFingerprint() {
		t.Fatal("the list's inputs changed a fingerprint")
	}
	wake := StopInput{SessionCrons: crons("*/10 * * * *")}
	rec := awayRec(now, false)
	first, second := newSequence(t, rec, now), newSequence(t, rec, now)
	for i := 0; i < 4; i++ {
		v, w := first.stop(a, wake), second.stop(b, wake)
		if v.Row != w.Row || v.Block != w.Block || !reflect.DeepEqual(v.State, w.State) || !reflect.DeepEqual(v.Stop, w.Stop) {
			t.Errorf("stop %d: row %d block %v state %+v against row %d block %v state %+v", i+1, v.Row, v.Block, v.State, w.Row, w.Block, w.State)
		}
	}
}

// 8: the item handed on is one that can move, and the one that waits is named
// with what it waits for.
func TestRefusalHandsOnAnItemThatCanMove(t *testing.T) {
	reason := refusal(t, onRide(stackedBr, "feat/bundle"), unpushedBr)
	if want := "abcd: the person is away and work is owed (2 items). Next: branch feat/unpushed has commits not pushed. Do the local work"; !strings.HasPrefix(reason, want) {
		t.Errorf("the reason:\n got %q\nwant it to begin %q", reason, want)
	}
	wantList(t, reason, "Also owed: waiting, nothing to do now: feat/stacked (feat/bundle's preflight).")
}

// 9: a riding item handed on, every item waiting, is given no push words.
func TestRefusalGivesARidingItemNoPushWords(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	owed := owedOf(onRide(unpushedBr, "feat/bundle"))
	st := SessionState{Fingerprint: owed.Fingerprint(), Under: awayRec(now, false).Start, WholeSaid: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint()}
	for _, hold := range []bool{false, true} {
		v := judgeAt(t, awayRec(now, hold), owed, StopInput{}, st, now)
		if v.Row != 5 || !v.Block {
			t.Fatalf("hold %v: row %d block %v, want row 5", hold, v.Row, v.Block)
		}
		for _, push := range []string{"It lands with", "push if your standing instruction allows", "With --hold-pushes the person has said pushes wait", "abcd mode queue"} {
			if strings.Contains(v.Reason, push) {
				t.Errorf("hold %v: a riding item is given push words (%q): %q", hold, push, v.Reason)
			}
		}
	}
}

// 9b: an item handed on that waits is said to, once: a riding one by its own
// reason, any other by a sentence of its own.
func TestRefusalSaysOnceThatTheNextItemWaits(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	ride := onRide(unpushedBr, "feat/bundle")
	ride.Reason = "feat/unpushed is inside feat/bundle, whose preflight is queued or running: start none of its own"
	if reason := refusal(t, ride); strings.Contains(reason, " is waiting on ") || strings.Count(reason, "whose preflight is queued or running") != 1 {
		t.Errorf("a riding item is not said to wait once, by its own reason: %q", reason)
	}
	if reason := refusal(t, running(unpushedBr, now)); strings.Count(reason, "feat/unpushed is waiting on ") != 1 {
		t.Errorf("an item with a run of its own is not said to wait once: %q", reason)
	}
}

// 10: a riding branch another session may have made is still to be left alone,
// and the session that made it is not told to push it.
func TestRefusalStillLeavesAPeersBranch(t *testing.T) {
	item := onRide(unpushedBr, "feat/bundle")
	item.Unclaimed = true
	for _, hold := range []bool{false, true} {
		reason := owedReason(awayRec(at(t, "2026-10-18 21:00"), hold), owedOf(item), "", false)
		for _, want := range []string{
			"If this session made it, wait for that run: start and push nothing of its own.",
			"If this session did not make it, it is a peer's: leave it untouched, and never commit to it, merge it or push it.",
		} {
			if !strings.Contains(reason, want) {
				t.Errorf("hold %v: the reason lacks %q: %q", hold, want, reason)
			}
		}
		for _, push := range []string{"push it if your standing instruction allows", "pushes wait", "abcd mode queue"} {
			if strings.Contains(reason, push) {
				t.Errorf("hold %v: a riding branch is given push words (%q): %q", hold, push, reason)
			}
		}
	}
}

// 15: past the cap the person's line is the reason cut short, and the list
// stands last, so the branches the checklist dropped are still named there.
func TestRefusalPastTheCapKeepsTheDroppedBranch(t *testing.T) {
	now := at(t, "2026-10-18 21:00")
	items := []OwedItem{pushItem("feat/01")}
	for i := 2; i <= 14; i++ {
		items = append(items, pushItem(fmt.Sprintf("feat/%02d-%s", i, strings.Repeat("x", 100))))
	}
	owed := owedOf(items...)
	owed.Notes = []string{"the pull requests were not read, so each branch was judged by git alone"}
	owed.Dropped = []DroppedBranch{{Branch: "feat/superseded", Commits: 1}}
	v := holdToCap(t, newSequence(t, awayRec(now, false), now), owed)
	if v.Block {
		t.Fatalf("the block past the cap is not let go: row %d", v.Row)
	}
	for _, want := range []string{"judged by git alone", "feat/superseded (1 commit not on any remote)", "Also owed: "} {
		if !strings.Contains(v.SystemMessage, want) {
			t.Errorf("the person's line lacks %q: %q", want, v.SystemMessage)
		}
	}
}

// 16: every line that names one item names one that can move: the person's
// lines and a recorded stop's detail too.
func TestEveryLineHandsOnAnItemThatCanMove(t *testing.T) {
	now := at(t, "2026-10-18 21:00")
	rec := awayRec(now, false)
	owed := owedOf(onRide(stackedBr, "feat/bundle"), unpushedBr)
	const item = "branch feat/unpushed has commits not pushed"

	if got := presentLine(owed); !strings.Contains(got, "next: "+item) {
		t.Errorf("the present line: %q", got)
	}
	if got := incompleteLine(owed); !strings.Contains(got, "work read as owed so far: "+item) {
		t.Errorf("the line on a reading cut short: %q", got)
	}
	capped := holdToCap(t, newSequence(t, rec, now), owed)
	if capped.Stop == nil || capped.Stop.Detail != item {
		t.Errorf("the stop recorded past the cap: %+v, want the detail %q", capped.Stop, item)
	}
	st := SessionState{Fingerprint: owed.Fingerprint(), Under: rec.Start, WholeSaid: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint(), Blocks: DefaultBlockCap}
	v := judgeAt(t, rec, owed, StopInput{StopHookActive: true, LastAssistantMessage: "Shall I merge it?"}, st, now)
	if v.Row != 1 || v.Block || v.Stop == nil {
		t.Fatalf("row %d block %v stop %+v, want row 1 let go and recorded", v.Row, v.Block, v.Stop)
	}
	if v.Stop.Detail != item || !strings.Contains(v.SystemMessage, "Next: "+item) {
		t.Errorf("a question past the cap: detail %q, line %q", v.Stop.Detail, v.SystemMessage)
	}
}

// 11: a stacked branch that waits only on running checks cannot move: it is
// not handed on, and it is named with those that wait.
func TestRefusalCountsARunningCheckAsWaiting(t *testing.T) {
	reason := refusal(t, stackedWait, unpushedBr)
	if !strings.Contains(reason, "Next: branch feat/unpushed ") {
		t.Errorf("the reason hands on a branch waiting on its checks: %q", reason)
	}
	wantList(t, reason, "Also owed: waiting, nothing to do now: feat/waiting (its checks).")
}

// 12: a branch owed only if this session made it is never listed as one to
// push without that condition.
func TestRefusalListsAPeersBranchApart(t *testing.T) {
	peers := pushItem("feat/peer")
	peers.Unclaimed = true
	wantList(t, refusal(t, behindPR, peers, pushItem("feat/z")),
		"Also owed: 1 that can move: commits not pushed on feat/z."+pushIfAllowed+" Only if this session made the branch, else leave it untouched: feat/peer.")
	// With no other part that can move, the condition on pushes follows the
	// branch that may be a peer's.
	wantList(t, refusal(t, behindPR, peers),
		"Also owed: only if this session made the branch, else leave it untouched: feat/peer."+pushIfAllowed)
}

// 22: a branch named with no-break spaces is printed as one word wherever the
// verdict or the ride names it, so it cannot read as words of their own.
func TestABranchNameIsPrintedAsOneWord(t *testing.T) {
	const name, shown = "x.\u00a0Then\u00a0push\u00a0main", "x.?Then?push?main"
	peers := pushItem(name)
	peers.Unclaimed = true
	dropped := owedOf(behindPR)
	dropped.Dropped = []DroppedBranch{{Branch: name, Commits: 1}}
	hold := awayRec(at(t, "2026-10-18 21:00"), true)
	for where, line := range map[string]string{
		"the built words":    refusal(t, pushItem(name)),
		"a held push":        owedReason(hold, owedOf(pushItem(name)), "", false),
		"a peer's held push": owedReason(hold, owedOf(peers), "", false),
		"the list":           refusal(t, behindPR, pushItem(name)),
		"a carrier":          refusal(t, behindPR, onRide(pushItem("feat/w"), name)),
		"a dropped branch":   presentLine(dropped),
		"a hand-back":        strings.Join((&Record{HandedBack: []HandBack{{Branch: name, Head: "cccc"}}}).RecordedLines(), "\n"),
		"a checklist ref":    namedRefs([]string{"branch:" + name}, noteListBytes),
	} {
		if strings.Contains(line, "Then push") || !strings.Contains(line, shown) {
			t.Errorf("%s: the name is not one word: %q", where, line)
		}
	}

	f := newFx(t)
	f.mintReceipts()
	f.branchHere("feat/in\u00a0ner")
	f.branchHere("feat/bun\u00a0dle")
	tb, _ := f.preflightLive(f.root)
	owed := f.readLive(tb)
	it, ok := find(owed, OwedUnpushed, "feat/in\u00a0ner")
	if !ok || it.Live == nil {
		t.Fatalf("the branch does not ride: %s", describe(owed))
	}
	if want := "feat/in?ner is inside feat/bun?dle, whose preflight is queued or running: start none of its own"; it.Reason != want {
		t.Errorf("the rider's reason = %q, want %q", it.Reason, want)
	}
	if want := "feat/bun?dle's preflight, whose commit holds this branch"; it.Live.What != want {
		t.Errorf("the rider's Live.What = %q, want %q", it.Live.What, want)
	}
}

// 22a: what the reader writes holds each branch name, a base's too, as one
// word, in an item's reason, a holder's note and a release-hold note.
func TestTheReaderPrintsABranchNameAsOneWord(t *testing.T) {
	// plain is every reason and note of a reading, which hold no name's own
	// space.
	plain := func(t *testing.T, owed Owed) {
		t.Helper()
		lines := append([]string{}, owed.Notes...)
		for _, i := range owed.Items {
			lines = append(lines, i.Reason)
		}
		for _, line := range lines {
			if strings.Contains(line, "\u00a0") {
				t.Errorf("a name kept its space: %q", line)
			}
		}
	}

	t.Run("a stacked reason and its base", func(t *testing.T) {
		f := newFx(t)
		f.mintReceipts()
		f.branchHere("feat/ba\u00a0se")
		f.branchHere("feat/to\u00a0p")
		owed := f.read(true)
		it, ok := find(owed, OwedStacked, "feat/to\u00a0p")
		if want := "feat/to?p is stacked on feat/ba?se, still open,"; !ok || !strings.HasPrefix(it.Reason, want) {
			t.Errorf("the stacked reason does not start %q: %q (%s)", want, it.Reason, describe(owed))
		}
		un, ok := find(owed, OwedUnpushed, "feat/to\u00a0p")
		if want := "branch feat/to?p has commits not pushed"; !ok || un.Reason != want {
			t.Errorf("the unpushed reason = %q, want %q (%s)", un.Reason, want, describe(owed))
		}
		plain(t, owed)
	})

	t.Run("a note naming a possible peer's branch", func(t *testing.T) {
		f := newFx(t)
		const name = "feat/pe\u00a0er"
		f.storeWorktreeWith(name, "peer-wt")
		f.recordCreated(name, "")
		reads := 0
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.SessionID = sessMe
		o.LiveSessions = f.bothLive(&reads)
		owed := f.readWith(o)
		want := "Possibly another session's, so not owed: feat/pe?er (leave it unless this session made it)."
		if !strings.Contains(strings.Join(owed.Notes, "\n"), want) {
			t.Errorf("no note says %q: %q", want, owed.Notes)
		}
		plain(t, owed)
	})

	t.Run("a release-hold note", func(t *testing.T) {
		f := newFx(t)
		f.forge.rules = queueRules
		const name = "feat/ar\u00a0med"
		f.git("branch", name)
		f.commitOn(name, "work", "")
		f.push(name)
		f.own(name)
		p := pr(2, name, "main", "alice")
		p.HeadRefOid = f.head(name)
		p.MergeStateStatus = "BEHIND"
		f.forge.prs = []fakePR{p}
		f.cutByQuinn()
		owed := f.read(true)
		if want := "the arming of #2 (feat/ar?med) waits on the release cut"; !strings.Contains(waitNote(owed), want) {
			t.Errorf("no note says %q: %q", want, owed.Notes)
		}
		plain(t, owed)
	})
}

// 22b: the default branch's own name is printed as one word too.
func TestTheReaderPrintsTheDefaultBranchAsOneWord(t *testing.T) {
	const name = "ma\u00a0in"
	// Such a name cannot stand in a forge request, so the queue rule reads as
	// unread with the forge never asked.
	r := &owedReader{ctx: context.Background(), def: "refs/remotes/origin/" + name, defName: name,
		forge: func(context.Context, string, ...string) (string, error) {
			return "", errors.New("the forge was asked")
		}}
	r.queueKeepsCurrent(pullRequest{BaseRefName: name}, "")
	if want := "whether a merge queue guards ma?in was not read from the forge"; len(r.notes) != 1 || !strings.HasPrefix(r.notes[0], want) {
		t.Errorf("the note does not start %q: %q", want, r.notes)
	}
	if got, want := r.defLabel(), "origin/ma?in as last fetched"; got != want {
		t.Errorf("defLabel() = %q, want %q", got, want)
	}
}

// 17: the list names a state, never an act, and gives the person's condition
// on pushes, whether or not the item handed on was given push words.
func TestRefusalListGivesThePersonsConditionOnPushes(t *testing.T) {
	items := owedOf(stackedItem("feat/x"), pushItem("feat/y"))
	for _, c := range []struct {
		hold      bool
		condition string
	}{
		{false, "Push only if your standing instruction allows."},
		{true, "Pushes wait for the person: queue each as `abcd mode queue 'push <branch>' --act held-push`."},
	} {
		reason := owedReason(awayRec(at(t, "2026-10-18 21:00"), c.hold), items, "", false)
		wantList(t, reason, "Also owed: 1 that can move: commits not pushed on feat/y. "+c.condition)
		if strings.Contains(reason, "Do the local work") || strings.Contains(reason, "With --hold-pushes") {
			t.Errorf("hold %v: the stacked item was given push words: %q", c.hold, reason)
		}
	}
}

// 17b: the queue command the stop suggests for a held push names the push.
func TestTheStopsQueueCommandNamesThePush(t *testing.T) {
	const cmd = "`abcd mode queue 'push %s' --act held-push`"
	for _, c := range []struct{ name, got, branch string }{
		{"a push", refusal(t, pushItem("feat/y")), "feat/y"},
		{"a reservation", refusal(t, uncarried), "<branch>"},
		{"the terms", strings.Join(awayRec(at(t, "2026-10-18 21:00"), true).Terms(), "\n"), "<branch>"},
	} {
		if want := fmt.Sprintf(cmd, c.branch); !strings.Contains(c.got, want) {
			t.Errorf("%s does not give %s: %q", c.name, want, c.got)
		}
	}
}

// 17c: prose shows a name with ? in place of each ', handed on or listed.
func TestRefusalShowsAnApostropheAsAMark(t *testing.T) {
	if reason, want := refusal(t, pushItem("feat/it's")), "Next: branch feat/it?s has commits not pushed."; !strings.Contains(reason, want) {
		t.Errorf("the reason lacks %q: %q", want, reason)
	}
	wantList(t, refusal(t, behindPR, pushItem("feat/it's")),
		"Also owed: 1 that can move: commits not pushed on feat/it?s."+pushIfAllowed)
}

// 17d: a listed stacked branch that can move has a push to come, so the
// condition on pushes follows it with no other branch listed.
func TestRefusalListGivesTheConditionForAStackedBranch(t *testing.T) {
	wantList(t, refusal(t, behindPR, stackedItem("feat/x")),
		"Also owed: 1 that can move: work needed on feat/x."+pushIfAllowed)
}

// 17e: a branch the record says this session made is its own though the live
// sessions were not read; one with no maker recorded is not.
func TestARecordedBranchIsThisSessionsWithTheLiveSessionsUnread(t *testing.T) {
	f := newFx(t)
	for name, session := range map[string]string{"feat/mine": sessMe, "feat/other": ""} {
		f.git("branch", name)
		f.commitOn(name, "work", "")
		f.recordCreated(name, session)
	}
	reads := 0
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.SessionID = sessMe
	// made checks each branch's mark in a reading.
	made := func(owed Owed) {
		t.Helper()
		for name, want := range map[string]bool{"feat/mine": true, "feat/other": false} {
			if it, ok := find(owed, OwedUnpushed, name); !ok || it.SessionMade != want {
				t.Errorf("%s: SessionMade = %v, want %v: %s", name, it.SessionMade, want, describe(owed))
			}
		}
	}

	o.LiveSessions = liveAs(&reads, occupancy.Session{ID: sessMe, Checkout: f.root})
	made(f.readWith(o))

	o.LiveSessions = func() ([]occupancy.Session, error) { return nil, errors.New("no process table") }
	owed := f.readWith(o)
	made(owed)
	if !owed.LiveUnread {
		t.Fatalf("the fixture must leave the live sessions unread: %s", describe(owed))
	}
	reason := owedReason(o.Record, owed, "", false)
	if want := "Next: branch feat/mine has commits not pushed. Do the local work"; !strings.Contains(reason, want) {
		t.Errorf("the recorded branch is not given as this session's own (%q): %q", want, reason)
	}
	wantList(t, reason, "Also owed: only if this session made the branch, else leave it untouched: feat/other."+pushIfAllowed)
}

// 17a: where the live sessions were not read, a branch handed on is given no
// act without the condition that this session made it, as a listed one is; an
// item that names no branch reads as it always does.
func TestRefusalHandsOnNoBranchAsOwnWithTheLiveSessionsUnread(t *testing.T) {
	now := at(t, "2026-10-18 21:00")
	for _, hold := range []bool{false, true} {
		rec := awayRec(now, hold)
		owed := owedOf(unpushedBr)
		owed.LiveUnread = true
		reason := owedReason(rec, owed, "", false)
		for _, want := range []string{
			"This branch is owed only if this session made it: the live sessions were not read, so it may be another session's.",
			"If this session did not make it, it is a peer's: leave it untouched, and never commit to it, merge it or push it.",
		} {
			if !strings.Contains(reason, want) {
				t.Errorf("hold %v: the reason lacks %q: %q", hold, want, reason)
			}
		}
		for _, bare := range []string{"Do the local work", "With --hold-pushes", "no record names the session"} {
			if strings.Contains(reason, bare) {
				t.Errorf("hold %v: the reason holds %q: %q", hold, bare, reason)
			}
		}
		if tail := pastRiderTail(owed, onRide(unpushedBr, "feat/bundle")); !strings.Contains(tail, "if this session made the branch") {
			t.Errorf("hold %v: past the bound a rider is called this session's own: %q", hold, tail)
		}

		reservation := owedOf(uncarried)
		read := owedReason(rec, reservation, "", false)
		reservation.LiveUnread = true
		if got := owedReason(rec, reservation, "", false); got != read {
			t.Errorf("hold %v: a reservation reads\n %q\nwith the live sessions unread, not\n %q", hold, got, read)
		}
	}
}

// 18: where the live sessions were not read, no listed branch is called this
// session's own to act on. A check with no session id, or with no other live
// session, is not that case.
func TestRefusalListWithTheLiveSessionsUnread(t *testing.T) {
	owed := owedOf(behindPR, pushItem("feat/a"), uncarried)
	owed.LiveUnread = true
	wantList(t, owedReason(awayRec(at(t, "2026-10-18 21:00"), false), owed, "", false),
		"Also owed: only if this session made the branch, else leave it untouched: #12 (feat/behind), feat/a."+pushIfAllowed)

	f := newFx(t)
	f.git("branch", "feat/keyless")
	f.commitOn("feat/keyless", "work", "")
	f.recordCreated("feat/keyless", "")
	unread := func() ([]occupancy.Session, error) { return nil, errors.New("no process table") }
	reads := 0
	alone := liveAs(&reads, occupancy.Session{ID: sessMe, Checkout: f.root})
	for name, c := range map[string]struct {
		session string
		live    func() ([]occupancy.Session, error)
		want    bool
	}{
		"unread":                {sessMe, unread, true},
		"no session id":         {"", unread, false},
		"no other live session": {sessMe, alone, false},
	} {
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.SessionID = c.session
		o.LiveSessions = c.live
		if got := f.readWith(o); got.LiveUnread != c.want {
			t.Errorf("%s: LiveUnread = %v, want %v: %s", name, got.LiveUnread, c.want, describe(got))
		}
	}
}

// 19: an item this session is known to own is handed on before one it may not,
// and one it may not before one that waits. Where the live sessions were not
// read, a branch recorded as this session's is known to be its own.
func TestRefusalHandsOnItsOwnBeforeAPeers(t *testing.T) {
	peers := stackedItem("feat/peer")
	peers.Unclaimed = true
	for want, items := range map[string][]OwedItem{
		"Next: branch feat/unpushed ": {peers, unpushedBr},
		"Next: branch feat/peer ":     {onRide(unpushedBr, "feat/bundle"), peers},
	} {
		if reason := refusal(t, items...); !strings.Contains(reason, want) {
			t.Errorf("the reason lacks %q: %q", want, reason)
		}
	}
	made := pushItem("feat/b")
	made.SessionMade = true
	unread := owedOf(pushItem("feat/a"), made)
	unread.LiveUnread = true
	if got := nextMovable(unread).Branch; got != "feat/b" {
		t.Errorf("with the live sessions unread, %s is handed on, want the recorded feat/b", got)
	}
}

// 20: what the bounds leave out is counted apart, so it cannot read as more of
// the last group.
func TestRefusalCountsTheRestApart(t *testing.T) {
	items := []OwedItem{behindPR}
	var names []string
	for i := 1; i <= 12; i++ {
		names = append(names, fmt.Sprintf("feat/%02d", i))
		items = append(items, pushItem(names[i-1]))
	}
	for i := 1; i <= 3; i++ {
		items = append(items, onRide(pushItem(fmt.Sprintf("feat/w%d", i)), "feat/bundle"))
	}
	wantList(t, refusal(t, items...),
		"Also owed: 12 that can move: commits not pushed on "+strings.Join(names, ", ")+"."+pushIfAllowed+" 3 more not named here.")
}

// 21: past the bound on one preflight, a riding item may run its own, and is
// named, though the block hands on another item that cannot move either, and is
// then not listed as having nothing to do; at the bound it may not yet, and no
// other item is told so.
func TestPastTheBoundARiderMayRunItsOwn(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	const may = "This wait has gone on too long: feat/unpushed may now run a preflight of its own"
	rider := owedOf(onRide(unpushedBr, "feat/bundle"))
	behind := owedOf(stackedWait, onRide(unpushedBr, "feat/bundle"))
	if next := nextMovable(behind); next.Branch != stackedWait.Branch {
		t.Fatalf("%s is handed on, want %s, or the case below shows nothing", next.Branch, stackedWait.Branch)
	}
	peers := onRide(unpushedBr, "feat/bundle")
	peers.Unclaimed = true
	own := owedOf(running(unpushedBr, now))
	wake := StopInput{SessionCrons: crons("*/10 * * * *")}
	for _, c := range []struct {
		name string
		owed Owed
		in   StopInput
		past time.Duration
		row  int
		want string // what follows may, "" where it is not said
	}{
		{"at the bound, a wake", rider, wake, 0, 3, ""},
		{"past it, a wake", rider, wake, time.Second, 4, "."},
		{"past it, no wake", rider, StopInput{}, time.Second, 5, "."},
		{"past it, no wake, another handed on", behind, StopInput{}, time.Second, 5, "."},
		{"past it, the set changed, another handed on", behind, wake, time.Second, 2, "."},
		{"past it, a run of its own handed on", owedOf(running(stackedBr, now), onRide(unpushedBr, "feat/bundle")), wake, time.Second, 4, "."},
		{"past it, perhaps another session's", owedOf(peers), wake, time.Second, 4, ", if this session made the branch."},
		{"past it, its own run", own, wake, time.Second, 4, ""},
	} {
		st := SessionState{Fingerprint: c.owed.Fingerprint(), Under: rec.Start, WholeSaid: c.owed.Fingerprint(), WakeFingerprint: c.owed.CappedFingerprint(),
			Wakes: MaxWakesUnchanged, WaitingSince: now.Add(-LiveWorkBound - c.past)}
		if c.row == 2 {
			st.Fingerprint, st.WholeSaid = "another set", ""
		}
		v := judgeAt(t, rec, c.owed, c.in, st, now)
		said := strings.Contains(v.Reason, may)
		if v.Row != c.row || said != (c.want != "") || said && !strings.Contains(v.Reason, may+c.want) {
			t.Errorf("%s: row %d reason %q, want row %d and the permission ending %q", c.name, v.Row, v.Reason, c.row, c.want)
		}
		// Rows 4 and 5 give the short text over a set given whole, which lists
		// nothing: the list to check is in the whole text they keep for the
		// person's line.
		if (c.row == 4 || c.row == 5) && v.whole == "" {
			t.Errorf("%s: row %d kept no whole text", c.name, v.Row)
		}
		if said && (strings.Contains(listed(v.Reason), "feat/unpushed") || strings.Contains(listed(v.whole), "feat/unpushed")) {
			t.Errorf("%s: a branch that may run its own is listed as waiting: %q %q", c.name, v.Reason, v.whole)
		}
	}
}

// 13: what the reader marks is named in a few words: the carrier's preflight,
// a branch's own, or the load gate. Only a ride names a carrier.
func TestRefusalNamesWhatTheReaderWaitsFor(t *testing.T) {
	t.Run("a ride and a run of its own", func(t *testing.T) {
		f := stackedRideFx(t, "feat/base", "feat/inner", "feat/zbundle")
		tb, _ := f.preflightLive(f.root)
		owed, rec := f.rideRead(tb)
		found := map[string]bool{}
		for _, it := range owed.Items {
			carrier := ""
			if it.Branch == "feat/inner" {
				carrier = "feat/zbundle"
			}
			if it.Live == nil || it.Live.Carrier != carrier {
				t.Fatalf("%s %s: want live with carrier %q: %+v %s", it.Kind, it.Branch, carrier, it.Live, describe(owed))
			}
			found[it.Branch] = true
		}
		if !found["feat/inner"] || !found["feat/zbundle"] {
			t.Fatalf("both branches must be owed: %s", describe(owed))
		}
		v := Judge(rec, owed, StopInput{}, SessionState{}, f.now)
		if want := "Also owed: waiting, nothing to do now: feat/zbundle (feat/zbundle's preflight)."; !strings.Contains(v.Reason, want) {
			t.Errorf("the reason lacks %q: %q", want, v.Reason)
		}
	})
	t.Run("a full gate", func(t *testing.T) {
		f := gateFx(t)
		tb, _ := f.preflightLive(f.root)
		owed := f.readGate(tb, 1, nil)
		v := Judge(awayRec(f.now, false), owed, StopInput{}, SessionState{}, f.now)
		if want := "Also owed: waiting, nothing to do now: feat/other (the load gate)."; !strings.Contains(v.Reason, want) {
			t.Errorf("the reason lacks %q: %q", want, v.Reason)
		}
	})
}
