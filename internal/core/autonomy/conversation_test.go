package autonomy

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// conversation_test.go — iss-2611260602137306: a prompt the person types while
// away opens a window in which that session reads as present.

// TestConversationWindowStop: inside the window a stop with work owed is
// allowed with the present line while the session holds a wake that will
// have the checks read it again, and held, naming the window, when it holds
// none; the checks hold as before once the window ends, and a stamp from
// before the away record began, or one later than now, opens nothing.
func TestConversationWindowStop(t *testing.T) {
	now := at(t, "2026-11-26 06:00")
	rec := awayRec(now, false)
	owed := owedOf(behindPR)
	seen := SessionState{Fingerprint: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint(), Wakes: 2}
	wake := crons("*/10 * * * *")

	for _, c := range []struct {
		name   string
		prompt time.Time
		crons  []SessionCron
		block  bool
		window bool // the block is the window's, not an away row's
	}{
		{"no prompt", time.Time{}, nil, true, false},
		{"prompt five minutes ago, a wake held", now.Add(-5 * time.Minute), wake, false, false},
		{"prompt five minutes ago, no wake", now.Add(-5 * time.Minute), nil, true, true},
		{"prompt at the window's edge, a wake held", now.Add(-ConversationWindow), wake, false, false},
		{"prompt past the window", now.Add(-ConversationWindow - time.Minute), nil, true, false},
		{"prompt stamped in the future", now.Add(time.Hour), nil, true, false},
		{"prompt before the away record began", rec.Start.Add(-time.Minute), wake, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			st := seen
			st.PersonPromptAt = c.prompt
			if c.name == "prompt before the away record began" {
				// A prompt one minute before the record's start, still
				// inside the window's span of now.
				now := rec.Start.Add(5 * time.Minute)
				v := judgeAt(t, rec, owed, StopInput{StopHookActive: true, SessionCrons: c.crons}, st, now)
				if v.Row == 0 && !v.Block {
					t.Fatalf("a stamp from before the record opened the window: %+v", v)
				}
				return
			}
			v := judgeAt(t, rec, owed, StopInput{StopHookActive: true, SessionCrons: c.crons}, st, now)
			if v.Block != c.block {
				t.Fatalf("Block = %v, want %v (row %d, reason %q)", v.Block, c.block, v.Row, v.Reason)
			}
			if c.prompt.After(now) && !v.State.PersonPromptAt.IsZero() {
				t.Errorf("a stamp later than now was kept: %v", v.State.PersonPromptAt)
			}
			if c.window {
				if !strings.Contains(v.Reason, "typed a prompt in this session") || !strings.Contains(v.Reason, "feat/behind") {
					t.Errorf("reason %q does not name the window and the owed item", v.Reason)
				}
				if !v.State.PersonPromptAt.Equal(c.prompt) {
					t.Errorf("the window's stamp was not kept: %v", v.State.PersonPromptAt)
				}
				return
			}
			if c.block {
				return
			}
			if v.Row != 0 || v.Stop != nil {
				t.Errorf("row %d, stop %+v: a stop inside the window is the present one", v.Row, v.Stop)
			}
			if !strings.Contains(v.SystemMessage, "feat/behind") {
				t.Errorf("SystemMessage %q does not name the owed item", v.SystemMessage)
			}
			if !v.Save || !v.State.PersonPromptAt.Equal(c.prompt) {
				t.Errorf("Save %v, PersonPromptAt %v: the window's stamp must be kept", v.Save, v.State.PersonPromptAt)
			}
			if v.State.Fingerprint != st.Fingerprint || v.State.Wakes != st.Wakes {
				t.Errorf("the away counts moved inside the window: %+v", v.State)
			}
		})
	}
	// With nothing owed the stop inside the window needs no wake.
	st := SessionState{PersonPromptAt: now.Add(-time.Minute)}
	if v := judgeAt(t, rec, Owed{}, StopInput{}, st, now); v.Block {
		t.Errorf("nothing owed inside the window: blocked (%q)", v.Reason)
	}
}

// TestJudgeRemembersCronPrompts: every stop the check reads keeps the prompts
// of the session's wakes, the person present or away, inside the window and
// out, and a reading cut short too, so the prompt hook can tell a wake's
// prompt from the person's whenever the mode is set.
func TestJudgeRemembersCronPrompts(t *testing.T) {
	now := at(t, "2026-11-26 06:00")
	away := awayRec(now, false)
	in := StopInput{SessionCrons: []SessionCron{{ID: "a", Schedule: "*/10 * * * *", Recurring: true, Prompt: "  Build, regular look\n"}}}
	short := Owed{Items: []OwedItem{behindPR}, Incomplete: true}
	for _, c := range []struct {
		name string
		rec  *Record
		owed Owed
		st   SessionState
	}{
		{"away", away, owedOf(behindPR), SessionState{}},
		{"away, inside the window", away, owedOf(behindPR), SessionState{PersonPromptAt: now.Add(-time.Minute)}},
		{"present, work owed", nil, owedOf(behindPR), SessionState{}},
		{"present, nothing owed", nil, Owed{}, SessionState{}},
		{"away, the reading cut short", away, short, SessionState{}},
		{"present, the reading cut short", nil, short, SessionState{}},
	} {
		v := judgeAt(t, c.rec, c.owed, in, c.st, now)
		if !v.Save || !knownCronPrompt(v.State, "Build, regular look") {
			t.Errorf("%s: the wake's prompt was not kept (Save %v, %v)", c.name, v.Save, v.State.CronPrompts)
		}
	}
	// A present stop whose wakes are already known writes nothing.
	known := SessionState{SchemaVersion: SchemaVersion, CronPrompts: []string{promptHash("Build, regular look")}}
	if v := judgeAt(t, nil, Owed{}, in, known, now); v.Save {
		t.Errorf("a present stop with nothing new saved the state: %+v", v.State)
	}

	var many []SessionCron
	for i := 0; i < maxCronPrompts+5; i++ {
		many = append(many, SessionCron{ID: "x", Schedule: "0 * * * *", Prompt: strings.Repeat("p", i+1)})
	}
	v := judgeAt(t, away, Owed{}, StopInput{SessionCrons: many}, SessionState{}, now)
	if n := len(v.State.CronPrompts); n != maxCronPrompts {
		t.Errorf("kept %d wake prompts, want the bound %d", n, maxCronPrompts)
	}
	if !knownCronPrompt(v.State, many[len(many)-1].Prompt) {
		t.Error("the newest wake prompt was dropped for an older one")
	}
	// The wake the bound let go opens no window: past the bound no prompt
	// is taken for the person's.
	if personPrompt(v.State, many[0].Prompt) {
		t.Error("a wake past the bound reads as the person's prompt")
	}
	if personPrompt(v.State, "status?") {
		t.Error("a session listing more wakes than the state keeps took a prompt for the person's")
	}
	// Once the session lists no more than the bound, prompts read as before,
	// from the second stop that does.
	for range 2 {
		v = judgeAt(t, away, Owed{}, StopInput{SessionCrons: many[:3]}, v.State, now)
	}
	if !personPrompt(v.State, "status?") {
		t.Error("a session back within the bound still opens no window")
	}
}

// TestSlashWakeOpensNoWindow: a wake whose prompt is a slash command reaches
// the prompt hook expanded, not as the stop listed it, so its firing cannot be
// told from the person typing: while the session holds one, no prompt reads
// as the person's (dcn-2611262236204687).
func TestSlashWakeOpensNoWindow(t *testing.T) {
	now := at(t, "2026-11-26 06:00")
	away := awayRec(now, false)
	slash := StopInput{SessionCrons: []SessionCron{
		{ID: "a", Schedule: "*/10 * * * *", Recurring: true, Prompt: "plain look"},
		{ID: "b", Schedule: "*/10 * * * *", Recurring: true, Prompt: "  /abcd:status --json"},
	}}
	for _, rec := range []*Record{away, nil} {
		v := judgeAt(t, rec, Owed{}, slash, SessionState{}, now)
		if personPrompt(v.State, "status?") {
			t.Errorf("record %v: a session holding a slash-command wake took a prompt for the person's", rec != nil)
		}
		if personPrompt(v.State, "<command-message>abcd:status</command-message>\n<command-name>/abcd:status</command-name>") {
			t.Errorf("record %v: the slash-command wake's expanded prompt reads as the person's", rec != nil)
		}
	}
	// A loop's wake is set with a sentinel prompt the host resolves to the
	// loop's instructions when it fires, so it is marked the same way.
	for _, sentinel := range []string{"<<autonomous-loop>>", "  <<autonomous-loop-dynamic>>\n"} {
		in := StopInput{SessionCrons: []SessionCron{{ID: "l", Schedule: "*/10 * * * *", Recurring: true, Prompt: sentinel}}}
		v := judgeAt(t, away, Owed{}, in, SessionState{}, now)
		if personPrompt(v.State, "status?") {
			t.Errorf("a session holding the loop wake %q took a prompt for the person's", sentinel)
		}
	}
	// The host lists a long one cut short, which keeps its opening.
	for _, open := range []string{"/abcd:status ", "<<autonomous-loop>>"} {
		in := StopInput{SessionCrons: []SessionCron{listedWake(t, open+strings.Repeat("a", 1100))}}
		if v := judgeAt(t, away, Owed{}, in, SessionState{}, now); personPrompt(v.State, "status?") {
			t.Errorf("a session holding a long wake opening %q took a prompt for the person's", open)
		}
	}
	// Once the session holds no such wake, prompts read as before, from the
	// second stop that lists none.
	v := judgeAt(t, away, Owed{}, slash, SessionState{}, now)
	for range 2 {
		v = judgeAt(t, away, Owed{}, StopInput{SessionCrons: slash.SessionCrons[:1]}, v.State, now)
	}
	if !personPrompt(v.State, "status?") {
		t.Error("a session that no longer holds a slash-command wake still opens no window")
	}
}

// listedWake is a wake as the host's stop payload lists it: its prompt capped
// at 1000 characters, with a marker counting the rest
// (code.claude.com/docs/en/hooks, Stop input). It goes through the payload's
// JSON, so a character the cap splits arrives as it does from the host.
func listedWake(t *testing.T, prompt string) SessionCron {
	t.Helper()
	const limit = 1000
	units := utf16.Encode([]rune(prompt))
	var b strings.Builder
	for _, u := range units[:min(limit, len(units))] {
		fmt.Fprintf(&b, "\\u%04x", u)
	}
	if n := len(units) - limit; n > 0 {
		fmt.Fprintf(&b, "… [+%d chars]", n)
	}
	var c SessionCron
	if err := json.Unmarshal([]byte(`{"id":"a","schedule":"8,28,48 * * * *","recurring":true,"prompt":"`+b.String()+`"}`), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// TestLongWakeOpensNoWindow: a wake whose prompt is over the host's cap is
// listed cut short and fires whole, and is still known as the wake
// (iss-2612230531552747), while a prompt the person types stays theirs.
func TestLongWakeOpensNoWindow(t *testing.T) {
	now := at(t, "2026-12-23 05:30")
	away := awayRec(now, false)
	for _, c := range []struct{ name, prompt string }{
		{"under the cap", strings.Repeat("a", 999)},
		{"at the cap", strings.Repeat("a", 1000)},
		{"one past the cap", strings.Repeat("a", 1001)},
		{"only a space past the cap", strings.Repeat("a", 1000) + "\n"},
		{"999 characters and two line breaks", strings.Repeat("a", 999) + "\n\n"},
		{"998 characters and three line breaks", strings.Repeat("a", 998) + "\n\n\n"},
		{"990 characters and twenty line breaks", strings.Repeat("a", 990) + strings.Repeat("\n", 20)},
		{"well past the cap", "Look at the build.\n" + strings.Repeat("a line of the wake\n", 90)},
		{"space around it", "  \n" + strings.Repeat("a", 1100) + "\n"},
		{"cut after a space", strings.Repeat("a", 999) + " " + strings.Repeat("b", 50)},
		{"cut inside a character", strings.Repeat("a", 999) + "🙂" + strings.Repeat("b", 50)},
		{"wide characters before the cut", strings.Repeat("🙂", 400) + strings.Repeat("a", 400)},
		{"the marker's own text inside it", strings.Repeat("a", 500) + "… [+7 chars]" + strings.Repeat("b", 700)},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := StopInput{SessionCrons: []SessionCron{listedWake(t, c.prompt)}}
			v := judgeAt(t, away, Owed{}, in, SessionState{}, now)
			for _, fired := range []string{c.prompt, strings.TrimSpace(c.prompt)} {
				if personPrompt(v.State, fired) {
					t.Error("the wake firing reads as the person's prompt")
				}
			}
			// Text of the person's own, and the wake's opening short of the
			// cap with other words after it, are theirs.
			opening := string([]rune(strings.TrimSpace(c.prompt))[:300])
			for _, typed := range []string{"status?", opening, opening + " and then stop"} {
				if !personPrompt(v.State, typed) {
					t.Errorf("a prompt the person typed (%d characters) reads as the wake", len([]rune(typed)))
				}
			}
			if again, changed := KeepWakes(v.State, in.SessionCrons, false, now); changed || !slices.Equal(again.CronPrompts, v.State.CronPrompts) {
				t.Error("a stop listing the same wake again changed the state")
			}
		})
	}
}

// TestShortListedPartIsNotCut: the host cuts at 1000 characters, so a listed
// prompt ending in the marker after fewer than 500 is whole: it is kept as it
// is, and blocks no other prompt, listed or deleted.
func TestShortListedPartIsNotCut(t *testing.T) {
	now := at(t, "2026-12-23 05:30")
	for _, c := range []struct {
		name, prompt string
		typed        []string
	}{
		{"one character", "s… [+5 chars]", []string{"status?", "stop", "s"}},
		{"a word", "Report … [+3 chars]", []string{"status?", "Report the status", "Report"}},
		{"one under the floor", strings.Repeat("a", 499) + "… [+5 chars]", []string{"status?", strings.Repeat("a", 499) + " and then stop"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			st, _ := KeepWakes(SessionState{}, []SessionCron{{ID: "a", Prompt: c.prompt}}, false, now)
			if st.CronPromptsUnmatched {
				t.Error("a short wake ending in the marker marked the session")
			}
			if personPrompt(st, c.prompt) {
				t.Error("the wake firing as listed reads as the person's prompt")
			}
			deleted, _ := KeepWakes(st, []SessionCron{}, false, now)
			for _, after := range []SessionState{st, deleted} {
				for _, typed := range c.typed {
					if !personPrompt(after, typed) {
						t.Errorf("a prompt the person typed (%.20q) reads as the wake", typed)
					}
				}
			}
		})
	}
	at500 := strings.Repeat("a", 500)
	st, _ := KeepWakes(SessionState{}, []SessionCron{{ID: "a", Prompt: at500 + "… [+5 chars]"}}, false, now)
	if personPrompt(st, at500+"bbbbb") {
		t.Error("a listed part of 500 characters was not read as cut")
	}
}

// TestMostlyBlankLongWakeMarksSession: a wake listed cut short with under 500
// characters left once its blank ends are off has no key that is safe to keep,
// so the session is marked while it is listed, and nothing of it stays after.
func TestMostlyBlankLongWakeMarksSession(t *testing.T) {
	now := at(t, "2026-12-23 05:30")
	plain := SessionCron{ID: "p", Prompt: "plain look"}
	for _, c := range []struct{ name, prompt string }{
		{"999 blanks, then text", strings.Repeat(" ", 999) + "s" + strings.Repeat("b", 50)},
		{"blank up to the cap", strings.Repeat(" ", 1000) + "look at the build"},
		{"499 characters left after leading blanks", strings.Repeat(" ", 501) + strings.Repeat("a", 600)},
		{"499 characters left before trailing blanks", strings.Repeat("a", 499) + strings.Repeat("\n", 600)},
	} {
		t.Run(c.name, func(t *testing.T) {
			st, _ := KeepWakes(SessionState{}, []SessionCron{plain, listedWake(t, c.prompt)}, false, now)
			if !st.CronPromptsUnmatched || personPrompt(st, "status?") {
				t.Error("a wake no key can match left the session's prompts readable")
			}
			if want := []string{promptHash(plain.Prompt)}; !slices.Equal(st.CronPrompts, want) {
				t.Errorf("kept %v, want only the plain wake %v", st.CronPrompts, want)
			}
			for range 2 {
				st, _ = KeepWakes(st, []SessionCron{plain}, false, now)
			}
			for _, typed := range []string{"status?", "s", "look at the build"} {
				if !personPrompt(st, typed) {
					t.Errorf("with the wake deleted, %q still reads as no prompt of the person's", typed)
				}
			}
		})
	}
	st, _ := KeepWakes(SessionState{}, []SessionCron{listedWake(t, strings.Repeat(" ", 500)+strings.Repeat("a", 600))}, false, now)
	if st.CronPromptsUnmatched || personPrompt(st, strings.Repeat("a", 600)) {
		t.Error("a wake with 500 characters left in its listed part is not known by them")
	}
}

// TestLongWakesSharingAnOpening: two wakes listed with the same opening are one
// kept prompt, which both match, so they count once against the bound.
func TestLongWakesSharingAnOpening(t *testing.T) {
	now := at(t, "2026-12-23 05:30")
	opening := strings.Repeat("a", 1000)
	first, second := opening+"one", opening+"and another"
	listed := []SessionCron{listedWake(t, first), listedWake(t, second)}
	for i := 0; i < maxCronPrompts-1; i++ {
		listed = append(listed, SessionCron{ID: "x", Prompt: strings.Repeat("p", i+1)})
	}
	st, _ := KeepWakes(SessionState{}, listed, false, now)
	if st.CronPromptsUnmatched || !personPrompt(st, "status?") {
		t.Error("two wakes sharing their opening counted as two")
	}
	for _, fired := range []string{first, second} {
		if personPrompt(st, fired) {
			t.Error("a wake sharing its opening reads as the person's prompt")
		}
	}
	// The person's own prompt with that whole opening reads as the wake too.
	if personPrompt(st, opening+" and then stop") {
		t.Error("a prompt opening with a whole listed part reads as the person's")
	}
}

// TestLongWakesBound: wakes listed cut short are bounded as the others are.
func TestLongWakesBound(t *testing.T) {
	now := at(t, "2026-12-23 05:30")
	var prompts []string
	var listed []SessionCron
	for i := 0; i <= maxCronPrompts; i++ {
		prompts = append(prompts, fmt.Sprintf("wake %02d %s", i, strings.Repeat("a", 1100)))
		listed = append(listed, listedWake(t, prompts[i]))
	}
	st, _ := KeepWakes(SessionState{}, listed[:maxCronPrompts], false, now)
	if st.CronPromptsUnmatched || !personPrompt(st, "status?") {
		t.Errorf("%d long wakes marked the session", maxCronPrompts)
	}
	for _, fired := range prompts[:maxCronPrompts] {
		if personPrompt(st, fired) {
			t.Fatalf("at the bound the wake %.7q was let go", fired)
		}
	}
	st, _ = KeepWakes(SessionState{}, listed, false, now)
	if !st.CronPromptsUnmatched || personPrompt(st, "status?") {
		t.Errorf("%d long wakes left the session's prompts readable", maxCronPrompts+1)
	}
}

// TestKeptHashOfACutListing: a state holding the plain hash of a cut listing,
// marker and all, gains the wake's key at the next stop and keeps the person's
// prompts readable.
func TestKeptHashOfACutListing(t *testing.T) {
	now := at(t, "2026-12-23 05:30")
	prompt := strings.Repeat("a", 1100)
	listed := []SessionCron{listedWake(t, prompt)}
	st, changed := KeepWakes(SessionState{CronPrompts: []string{promptHash(listed[0].Prompt)}}, listed, false, now)
	if !changed || personPrompt(st, prompt) || !personPrompt(st, "status?") {
		t.Errorf("changed %v, kept %v", changed, st.CronPrompts)
	}
	if _, again := KeepWakes(st, listed, false, now); again {
		t.Error("a second stop listing the same wake changed the state")
	}
}

// TestKeptPromptsReadFromTheStateAreBounded: only the newest maxCronPrompts
// entries are read, and no key for a part shorter than a cut listing's.
func TestKeptPromptsReadFromTheStateAreBounded(t *testing.T) {
	long := strings.Repeat("a", 600)
	over := SessionState{CronPrompts: []string{promptHash("the oldest wake"), "600:" + promptHash(long)}}
	for i := 0; i < maxCronPrompts; i++ {
		over.CronPrompts = append(over.CronPrompts, promptHash(strings.Repeat("p", i+1)))
	}
	for _, typed := range []string{"the oldest wake", long + " and then stop"} {
		if !personPrompt(over, typed) {
			t.Errorf("an entry past the bound was read (%.20q)", typed)
		}
	}
	if personPrompt(over, "p") {
		t.Error("an entry within the bound was not read")
	}
	short := SessionState{CronPrompts: []string{"3:" + promptHash("sta"), "499:" + promptHash(long[:499])}}
	for _, typed := range []string{"status?", long[:499] + " and then stop"} {
		if !personPrompt(short, typed) {
			t.Errorf("a key under the floor was read (%.20q)", typed)
		}
	}
}

// TestNotePrompt: only a prompt the person typed opens the window.
func TestNotePrompt(t *testing.T) {
	ctx := context.Background()
	now := at(t, "2026-11-26 06:00")
	rec := awayRec(now, false)
	copyRoot := t.TempDir()
	const id = "sess-1"
	base := SessionState{CronPrompts: []string{promptHash("Build, regular look")}}
	for _, c := range []struct {
		name, prompt string
		opens        bool
	}{
		{"typed", "status?", true},
		{"slash command", "<command-message>abcd:ideate</command-message>", true},
		{"a known wake", "Build, regular look\n", false},
		{"background report", "<task-notification>\n<task-id>a1</task-id>", false},
		{"peer message", "Another Claude session sent a message: <cross-session-message from=\"x\">hi</cross-session-message>", false},
		{"agent message", "<agent-message from=\"a1\">\ndone\n</agent-message>", false},
		{"channel event", "<channel source=\"webhook\">\nbuild failed\n</channel>", false},
		{"usage reset", "Your claude.ai usage limit has reset. Continue the task", false},
		{"continued session", "This session is being continued from a previous conversation that ran out of context.", false},
		{"empty", "   ", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := SaveSession(copyRoot, id, base); err != nil {
				t.Fatal(err)
			}
			opened, err := NotePrompt(ctx, copyRoot, id, c.prompt, rec, now)
			if err != nil {
				t.Fatal(err)
			}
			if opened != c.opens {
				t.Fatalf("opened = %v, want %v", opened, c.opens)
			}
			st, err := LoadSession(ctx, copyRoot, id)
			if err != nil {
				t.Fatal(err)
			}
			if st.Conversing(rec, now) != c.opens {
				t.Errorf("Conversing = %v after the prompt, want %v", st.Conversing(rec, now), c.opens)
			}
			if len(st.CronPrompts) != 1 {
				t.Errorf("the known wakes were not kept: %v", st.CronPrompts)
			}
		})
	}
	// A stamp later than now is dropped by a prompt that opens nothing, so
	// it cannot open a window once the clock reaches it.
	future := base
	future.PersonPromptAt = now.Add(time.Hour)
	if err := SaveSession(copyRoot, id, future); err != nil {
		t.Fatal(err)
	}
	if opened, err := NotePrompt(ctx, copyRoot, id, "Build, regular look", rec, now); err != nil || opened {
		t.Fatalf("a wake's prompt: opened %v, err %v", opened, err)
	}
	st, err := LoadSession(ctx, copyRoot, id)
	if err != nil {
		t.Fatal(err)
	}
	if !st.PersonPromptAt.IsZero() {
		t.Errorf("a stamp later than now was kept: %v", st.PersonPromptAt)
	}
	// Past the wakes' bound no prompt opens the window.
	if err := SaveSession(copyRoot, id, SessionState{CronPromptsUnmatched: true}); err != nil {
		t.Fatal(err)
	}
	if opened, err := NotePrompt(ctx, copyRoot, id, "status?", rec, now); err != nil || opened {
		t.Errorf("past the wakes' bound: opened %v, err %v; want nothing opened", opened, err)
	}
}

// TestConversingNeedsTheHoldingRecord: the window is read only under the away
// record holding now, and only from a stamp made under it.
func TestConversingNeedsTheHoldingRecord(t *testing.T) {
	now := at(t, "2026-11-26 06:00")
	rec := awayRec(now, false)
	st := SessionState{PersonPromptAt: now.Add(-time.Minute + 300*time.Millisecond)}
	if !st.Conversing(rec, now) {
		t.Fatal("a stamp a minute old under the holding record reads as no window")
	}
	if st.Conversing(nil, now) {
		t.Error("with no record holding, the stamp reads as a window")
	}
	later := *rec
	later.Start = now.Add(-30 * time.Second)
	if st.Conversing(&later, now) {
		t.Error("a stamp from before the record began reads as a window under it")
	}
	// The record keeps its start to the second: a stamp within that second
	// may come from the record before it, and opens nothing.
	same := *rec
	same.Start = st.PersonPromptAt.Truncate(time.Second)
	if st.Conversing(&same, now) {
		t.Error("a stamp within the record's first second reads as a window under it")
	}
}

// TestConversationLineIsAReading: the agent's line says the prompt reads as
// the person's, which is what the check infers, never that the person typed
// it, which nothing proves.
func TestConversationLineIsAReading(t *testing.T) {
	line := ConversationLine()
	if strings.Contains(line, "the person typed this prompt") {
		t.Errorf("the line states as fact who typed the prompt: %q", line)
	}
	for _, want := range []string{"reads as the person's", "this session reads them as present"} {
		if !strings.Contains(line, want) {
			t.Errorf("the line %q lacks %q", line, want)
		}
	}
}

// TestWakesBound: up to maxCronPrompts distinct wakes are all kept and leave
// the session's prompts readable; one more marks it, so no prompt reads as the
// person's. A stop whose payload carries no wakes field (the host's task list
// not reached) leaves the mark as it was, since the wakes it let go may still
// fire; the second listing an empty set clears it.
func TestWakesBound(t *testing.T) {
	now := at(t, "2026-11-26 06:00")
	listed := func(n int) []SessionCron {
		var out []SessionCron
		for i := 0; i < n; i++ {
			out = append(out, SessionCron{ID: "x", Schedule: "0 * * * *", Prompt: strings.Repeat("p", i+1)})
		}
		return out
	}
	at32, _ := KeepWakes(SessionState{}, listed(maxCronPrompts), false, now)
	if at32.CronPromptsUnmatched || !personPrompt(at32, "status?") {
		t.Errorf("%d wakes marked the session", maxCronPrompts)
	}
	for _, c := range listed(maxCronPrompts) {
		if !knownCronPrompt(at32, c.Prompt) {
			t.Fatalf("at the bound the wake %q was let go", c.Prompt)
		}
	}
	at33, _ := KeepWakes(SessionState{}, listed(maxCronPrompts+1), false, now)
	if !at33.CronPromptsUnmatched || personPrompt(at33, "status?") {
		t.Errorf("%d wakes left the session's prompts readable", maxCronPrompts+1)
	}
	if after, _ := KeepWakes(at33, nil, false, now); !after.CronPromptsUnmatched {
		t.Error("a stop whose payload carries no wakes field cleared the mark")
	}
	// An empty list is the host's task list read and holding no wake: the
	// wakes that could not be matched are gone, and at the second such stop so
	// is the mark.
	once, _ := KeepWakes(at33, []SessionCron{}, false, now)
	if after, _ := KeepWakes(once, []SessionCron{}, false, now); after.CronPromptsUnmatched || !personPrompt(after, "status?") {
		t.Error("two stops listing an empty set of wakes left the mark")
	}
}

// TestMarkOutlastsOneListingWithoutItsWake: a one-shot wake the host has
// queued may be gone from the next stop's list and still be submitted, so the
// mark stands through that listing and clears at a later one with no such wake
// either, at a turn's first stop: a stop in a turn the hook already continued
// (stop_hook_active) never clears it. A payload with no wakes field counts for
// nothing.
func TestMarkOutlastsOneListingWithoutItsWake(t *testing.T) {
	ctx := context.Background()
	now := at(t, "2026-12-23 05:30")
	away := awayRec(now, false)
	type stop struct {
		crons     []SessionCron
		continued bool
	}
	slash := []SessionCron{{ID: "s", Schedule: "0 6 23 12 *", Prompt: "/abcd:status"}}
	listed, none, noField := stop{crons: slash}, stop{crons: []SessionCron{}}, stop{}
	noneContinued := stop{crons: []SessionCron{}, continued: true}
	const fired = "<command-message>abcd:status</command-message>\n<command-name>/abcd:status</command-name>"
	for _, c := range []struct {
		name   string
		stops  []stop
		prompt string
		opens  bool
	}{
		{"listed, absent, fired", []stop{listed, none}, fired, false},
		{"listed, absent, absent, typed", []stop{listed, none, none}, "status?", true},
		{"a stop with no wakes field is not the second", []stop{listed, none, noField}, fired, false},
		{"nor does it end the row", []stop{listed, none, noField, none}, "status?", true},
		{"listed again starts the count again", []stop{listed, none, listed, none}, fired, false},
		{"absent in the continued turn too, fired", []stop{listed, none, noneContinued}, fired, false},
		{"then absent at a turn's first stop, typed", []stop{listed, none, noneContinued, none}, "status?", true},
		{"first absent in a continued stop, then at a first stop", []stop{listed, noneContinued, none}, "status?", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			// As the stop hook does: the state is saved only when the check
			// says so.
			copyRoot := t.TempDir()
			var st SessionState
			for _, s := range c.stops {
				in := StopInput{SessionCrons: s.crons, StopHookActive: s.continued}
				if v := judgeAt(t, away, Owed{}, in, st, now); v.Save {
					if err := SaveSession(copyRoot, "sess-1", v.State); err != nil {
						t.Fatal(err)
					}
				}
				var err error
				if st, err = LoadSession(ctx, copyRoot, "sess-1"); err != nil {
					t.Fatal(err)
				}
			}
			if got := personPrompt(st, c.prompt); got != c.opens {
				t.Errorf("personPrompt = %v, want %v", got, c.opens)
			}
		})
	}
}

// TestNotePromptInTheRecordsFirstSecond: a prompt the window would not count
// (stamped within the record's first second) is not reported as opening it.
func TestNotePromptInTheRecordsFirstSecond(t *testing.T) {
	ctx := context.Background()
	now := at(t, "2026-11-26 06:00").Add(400 * time.Millisecond)
	rec := awayRec(now, false)
	rec.Start = now.Truncate(time.Second)
	copyRoot := t.TempDir()
	if opened, err := NotePrompt(ctx, copyRoot, "sess-1", "status?", rec, now); err != nil || opened {
		t.Errorf("a prompt in the record's first second: opened %v, err %v; want nothing reported open", opened, err)
	}
	later := now.Add(2 * time.Second)
	if opened, err := NotePrompt(ctx, copyRoot, "sess-1", "status?", rec, later); err != nil || !opened {
		t.Errorf("a prompt two seconds in: opened %v, err %v; want it open", opened, err)
	}
}
