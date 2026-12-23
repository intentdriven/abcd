package autonomy

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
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

// listed is the refusal's sentence naming the other items, which stands last
// where the reading has no notes; "" when there is none.
func listed(reason string) string {
	if i := strings.Index(reason, "Also owed: "); i >= 0 {
		return reason[i:]
	}
	return ""
}

func refusal(t *testing.T, items ...OwedItem) string {
	t.Helper()
	return owedReason(awayRec(at(t, "2026-10-18 21:00"), false), owedOf(items...), "")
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
	wantList(t, reason, "Also owed: 3 that can move: failing pull request #13 (feat/failing); to push feat/unpushed; reservation with no pull request iss-5.")
}

// 2: a branch with two items is named once, under the first of its kinds, and
// the next item's own branch is not named again.
func TestRefusalNamesABranchOnce(t *testing.T) {
	wantList(t, refusal(t, behindPR, stackedItem("feat/x"), pushItem("feat/x")),
		"Also owed: 1 that can move: work needed on feat/x.")
	wantList(t, refusal(t, stackedItem("feat/y"), pushItem("feat/y"), pushItem("feat/z")),
		"Also owed: 1 that can move: to push feat/z.")
}

// 14: a branch with one item that waits and one that can move is named with
// those that can move.
func TestRefusalNamesABranchThatCanMoveWithThoseThatDo(t *testing.T) {
	wantList(t, refusal(t, behindPR, stackedWait, pushItem("feat/waiting")),
		"Also owed: 1 that can move: to push feat/waiting.")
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
		"long names":  {"-" + strings.Repeat("x", 100), 5},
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
			want := fmt.Sprintf("Also owed: 13 that can move: to push %s and %d more.", strings.Join(names[1:1+c.shown], ", "), 13-c.shown)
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
	if !strings.Contains(got, "to push feat/a") || strings.ContainsRune(got, 0x1b) {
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

// 9: a riding item handed on, every item waiting, is told where it lands and
// not to push.
func TestRefusalGivesARidingItemNoPushWords(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	owed := owedOf(onRide(unpushedBr, "feat/bundle"))
	st := SessionState{Fingerprint: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint()}
	for _, hold := range []bool{false, true} {
		v := judgeAt(t, awayRec(now, hold), owed, StopInput{}, st, now)
		if v.Row != 5 || !v.Block {
			t.Fatalf("hold %v: row %d block %v, want row 5", hold, v.Row, v.Block)
		}
		if !strings.Contains(v.Reason, "It lands with feat/bundle.") {
			t.Errorf("hold %v: the reason does not say where the branch lands: %q", hold, v.Reason)
		}
		for _, push := range []string{"push if your standing instruction allows", "With --hold-pushes the person has said pushes wait", "abcd mode queue"} {
			if strings.Contains(v.Reason, push) {
				t.Errorf("hold %v: a riding item is given push words (%q): %q", hold, push, v.Reason)
			}
		}
	}
}

// 10: a riding branch another session may have made is still to be left alone,
// and the session that made it is not told to push it.
func TestRefusalStillLeavesAPeersBranch(t *testing.T) {
	item := onRide(unpushedBr, "feat/bundle")
	item.Unclaimed = true
	for _, hold := range []bool{false, true} {
		reason := owedReason(awayRec(at(t, "2026-10-18 21:00"), hold), owedOf(item), "")
		for _, want := range []string{
			"If this session made it, it lands with feat/bundle, so start and push nothing of its own.",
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
	st := SessionState{Fingerprint: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint(), Blocks: DefaultBlockCap}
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
		"Also owed: 1 that can move: to push feat/z. Only if this session made the branch, else leave it untouched: feat/peer.")
}

// 13: what the reader marks is named in a few words: the carrier's preflight,
// a branch's own, or the full gate. Only a ride names a carrier.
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
		if want := "Also owed: waiting, nothing to do now: feat/other (a full load gate)."; !strings.Contains(v.Reason, want) {
			t.Errorf("the reason lacks %q: %q", want, v.Reason)
		}
	})
}
