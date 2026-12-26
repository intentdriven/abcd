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
	seen := SessionState{Fingerprint: owed.Fingerprint(), Under: rec.Start, WholeSaid: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint(), Wakes: 2}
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
	// Once a stop lists no more than the bound, a prompt ends the mark.
	v = judgeAt(t, away, Owed{}, StopInput{SessionCrons: many[:3]}, v.State, now)
	endsTheMarkThenReads(t, away, v.State, now)
}

// endsTheMarkThenReads holds that in st, left by a stop listing no wake the mark
// covers, the first prompt opens nothing, since it may be that wake queued, and
// ends the mark, so the next one reads as the person's.
func endsTheMarkThenReads(t *testing.T, rec *Record, st SessionState, now time.Time) {
	t.Helper()
	copyRoot := t.TempDir()
	if err := SaveSession(copyRoot, "sess-1", st); err != nil {
		t.Fatal(err)
	}
	for i, want := range []bool{false, true} {
		opened, err := NotePrompt(context.Background(), copyRoot, "sess-1", "status?", "", rec, now)
		if err != nil {
			t.Fatal(err)
		}
		if opened != want {
			t.Errorf("prompt %d after the stop without the wake: opened %v, want %v", i+1, opened, want)
		}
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
	// Once a stop lists no such wake, a prompt ends the mark.
	v := judgeAt(t, away, Owed{}, slash, SessionState{}, now)
	v = judgeAt(t, away, Owed{}, StopInput{SessionCrons: slash.SessionCrons[:1]}, v.State, now)
	endsTheMarkThenReads(t, away, v.State, now)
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
			if again, changed := KeepWakes(v.State, in.SessionCrons, now); changed || !slices.Equal(again.CronPrompts, v.State.CronPrompts) {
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
			st, _ := KeepWakes(SessionState{}, []SessionCron{{ID: "a", Prompt: c.prompt}}, now)
			if st.CronPromptsUnmatched {
				t.Error("a short wake ending in the marker marked the session")
			}
			if personPrompt(st, c.prompt) {
				t.Error("the wake firing as listed reads as the person's prompt")
			}
			deleted, _ := KeepWakes(st, []SessionCron{}, now)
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
	st, _ := KeepWakes(SessionState{}, []SessionCron{{ID: "a", Prompt: at500 + "… [+5 chars]"}}, now)
	if personPrompt(st, at500+"bbbbb") {
		t.Error("a listed part of 500 characters was not read as cut")
	}
}

// TestMostlyBlankLongWakeMarksSession: a wake listed cut short with under 500
// characters left once its blank ends are off has no key that is safe to keep,
// so the session is marked, until a prompt after a stop without the wake ends
// the mark, and nothing of the wake is kept.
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
			st, _ := KeepWakes(SessionState{}, []SessionCron{plain, listedWake(t, c.prompt)}, now)
			if !st.CronPromptsUnmatched || personPrompt(st, "status?") {
				t.Error("a wake no key can match left the session's prompts readable")
			}
			if want := []string{promptHash(plain.Prompt)}; !slices.Equal(st.CronPrompts, want) {
				t.Errorf("kept %v, want only the plain wake %v", st.CronPrompts, want)
			}
			st, _ = KeepWakes(st, []SessionCron{plain}, now)
			// The first prompt after the deletion may be the wake, queued:
			// it ends the mark and opens nothing.
			ctx, copyRoot := context.Background(), t.TempDir()
			if err := SaveSession(copyRoot, "sess-1", st); err != nil {
				t.Fatal(err)
			}
			if opened, err := NotePrompt(ctx, copyRoot, "sess-1", "status?", "", awayRec(now, false), now); err != nil || opened {
				t.Errorf("the first prompt after the wake's deletion: opened %v, err %v; want nothing opened", opened, err)
			}
			st, err := LoadSession(ctx, copyRoot, "sess-1")
			if err != nil {
				t.Fatal(err)
			}
			for _, typed := range []string{"status?", "s", "look at the build"} {
				if !personPrompt(st, typed) {
					t.Errorf("with the wake deleted, %q still reads as no prompt of the person's", typed)
				}
			}
		})
	}
	st, _ := KeepWakes(SessionState{}, []SessionCron{listedWake(t, strings.Repeat(" ", 500)+strings.Repeat("a", 600))}, now)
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
	st, _ := KeepWakes(SessionState{}, listed, now)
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
	st, _ := KeepWakes(SessionState{}, listed[:maxCronPrompts], now)
	if st.CronPromptsUnmatched || !personPrompt(st, "status?") {
		t.Errorf("%d long wakes marked the session", maxCronPrompts)
	}
	for _, fired := range prompts[:maxCronPrompts] {
		if personPrompt(st, fired) {
			t.Fatalf("at the bound the wake %.7q was let go", fired)
		}
	}
	st, _ = KeepWakes(SessionState{}, listed, now)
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
	st, changed := KeepWakes(SessionState{CronPrompts: []string{promptHash(listed[0].Prompt)}}, listed, now)
	if !changed || personPrompt(st, prompt) || !personPrompt(st, "status?") {
		t.Errorf("changed %v, kept %v", changed, st.CronPrompts)
	}
	if _, again := KeepWakes(st, listed, now); again {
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
		{"mid-turn peer message", "Another Claude session sent a message while you were working:\nhi", false},
		{"external wake", "<wake reason=\"external-event\">\nbuild failed\n</wake>", false},
		{"relayed message", "<relay from=\"thread\">\nhello\n</relay>", false},
		{"teammate message", "<teammate-message teammate_id=\"a1\">\ndone\n</teammate-message>", false},
		{"artifact comment", "[Artifact comment sent to Claude]\nComment threads:", false},
		{"a peer session mid-turn", "A peer session sent a message while you were working:\nhi", false},
		{"coordinator message", "The coordinator sent a message while you were working:\nhi", false},
		{"usage reset", "Your claude.ai usage limit has reset. Continue the task", false},
		{"continued session", "This session is being continued from a previous conversation that ran out of context.", false},
		// Every tag but those a person's prompt opens with is the host's.
		{"system reminder", "<system-reminder>\nbuild failed\n</system-reminder>", false},
		{"system note", "<system-note>a stored prompt</system-note>", false},
		{"a tag no list names", "<later-envelope id=\"1\">\nhi\n</later-envelope>", false},
		{"a tag after white space", "\n  <ns:event_2>", false},
		{"a tag whose name opens as a person's does", "<command-messages>hi</command-messages>", false},
		// The host's headings.
		{"scheduled task heading", "[SCHEDULED TASK - AUTOMATED FIRING OF A CONFIGURED PROMPT]\nThis is a copy", false},
		{"system notification heading", "[SYSTEM NOTIFICATION - NOT USER INPUT]\nA report", false},
		{"not user input in a mixed heading", "[Note: NOT USER INPUT]\nhi", false},
		{"artifact comments heading", "[Artifact comments sent to Claude]\nComment threads:", false},
		{"a heading before a host tag", "[loop] <wake reason=\"external-event\">\nhi\n</wake>", false},
		{"idle notice heading", "[Cross-session idle notice] \"reviewer\" is idle now", false},
		{"delivery notice heading", "[Cross-session delivery notice] Your message to another session was held", false},
		{"an artifact page's heading", "[Sent to Claude from an artifact's page]\nArtifact: a page\nhi", false},
		{"a relayed thread heading", "[Verified human message relayed from the bound Slack thread]\nhi", false},
		{"a heading and a tab before a host tag", "[loop]\t<wake>hi</wake>", false},
		{"a heading before a tag with no space", "[abcd]<system-reminder>hi</system-reminder>", false},
		// The host's sentences.
		{"bound conversation activity", "Activity in the bound conversation, not a new message from a person and never approval", false},
		{"observed activity", "Activity was observed in the bound conversation:\nhi", false},
		{"continued from another machine", "This session is being continued from another machine. Application state may have changed.", false},
		{"restarted mid-turn", "Claude Code restarted in the middle of your last turn. Continue from where you left off.", false},
		{"restarted during work", "Claude Code restarted while this work was running:\nbuild", false},
		{"restarted by its supervisor", "Continue from where you left off. Note: this session was automatically restarted after its process exited", false},
		{"moved to a new runner", "Continue from where you left off. This session moved to a new runner", false},
		{"missed scheduled task", "The following one-shot scheduled task was missed", false},
		{"loop tick", "# Autonomous loop tick\nhi", false},
		{"loop check", "# Autonomous loop check\nhi", false},
		{"bound thread message", "A message arrived in the bound thread:\nhi", false},
		{"bound thread messages", "Messages arrived in the bound thread:\nhi", false},
		{"background observer", "Your background observer (watch) reports", false},
		{"following observer", "A background observer that follows your work (watch) reports", false},
		{"observer's note", "A background observer of your work sent a report.\nhi", false},
		{"observer's report after a turn", "Your previous turn had ended. An observer's report arrived afterwards and starts a new turn.", false},
		{"events after a turn", "Your previous turn had ended. These events arrived afterwards and start a new turn.", false},
		{"activity digest", "A new activity digest is in the result of the `ObservedActivity` tool call beside this note.", false},
		{"sub-agent's hand-back", "[Subagent hand-back] The text below is the final report of a subagent", false},
		{"a sub-agent's hand-back after white space", "\n  [Subagent hand-back] hi", false},
		{"a hand-back that names its sub-agent", "[Subagent hand-back from reviewer] hi", false},
		{"a page's short heading", "[Sent by the page in artifact 1]\nhi", false},
		{"a page's heading with no number", "[Sent by the page in artifact]\nhi", false},
		{"a page's heading past 80 characters", "[Sent by the page in artifact 1 " + strings.Repeat("- quoted ", 12) + "]\nhi", false},
		{"page data", "=== BEGIN PAGE DATA 0123456789abcdef ===\nhi", false},
		{"background agent", "Background agent \"reviewer\" completed", false},
		{"plugin message", "deploy-bot plugin sent a message:\nhi", false},
		{"plugin message mid-turn", "deploy bot plugin sent a message while you were working:\nhi", false},
		// What the person's prompts open with stays theirs.
		{"command name", "<command-name>/abcd:status</command-name>", true},
		{"command arguments", "<command-args>now</command-args>", true},
		{"pasted content", "<pasted_content id=\"1\">\n<wake>\n</pasted_content id=\"1\">", true},
		{"shell input", "<bash-input>ls</bash-input>", true},
		{"an open file", "<ide_opened_file>The user opened a.go</ide_opened_file>\nlook", true},
		{"a selection", "<ide_selection>x := 1</ide_selection>\nwhy?", true},
		{"an attached terminal", "<terminal name=\"zsh\">$ ls</terminal>\nwhy?", true},
		{"an attached browser tab", "<browser tabGroupId=\"1\">a page</browser>\nwhy?", true},
		{"a browser instruction", "<browser_instruction>open it</browser_instruction>", true},
		{"less than three", "<3 looks good", true},
		{"less than five", "< 5 files changed", true},
		{"an image", "[Image #1] what is this?", true},
		{"pasted text", "[Pasted text #1 +20 lines] why?", true},
		{"a tool's line", "[abcd] mode: what does this mean?", true},
		{"a one-word heading", "[TODO] fix the page", true},
		{"a heading in a script without capitals", "[修正 確認] この頁", true},
		{"a heading with one word in capitals", "[API 修正] この頁", true},
		{"a resumption the person types", "Continue from where you left off.", true},
		{"a checkbox", "[ ] fix the page", true},
		{"a number in a one-word heading", "[TODO 2] fix the page", true},
		{"a link", "[text](url) read this", true},
		{"a turn the person asks about", "Your previous turn had ended early, why?", true},
		{"a turn the person carries on", "Your previous turn had ended. Carry on with the tests.", true},
		{"a digest the person asks for", "A new activity digest would help", true},
		{"a hand-back further on", "why does [Subagent hand-back] show?", true},
		{"a restart the person reports", "Claude Code restarted, go on please", true},
		{"a tag further on", "why does <system-reminder> show here?", true},
		{"a heading further on", "see\n[SCHEDULED TASK - AUTOMATED FIRING OF A CONFIGURED PROMPT]", true},
		{"a tag on the line after a heading", "[abcd]\n<wake>", true},
		{"a tag of the person's after a heading", "[abcd] <div>", true},
		{"a heading past 80 characters", "[" + strings.Repeat("A ", 41) + "]", true},
		{"a plugin message quoted on a later line", "I saw this:\nx plugin sent a message", true},
		{"a plugin name past 80 characters", strings.Repeat("a", 81) + " plugin sent a message", true},
		{"empty", "   ", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := SaveSession(copyRoot, id, base); err != nil {
				t.Fatal(err)
			}
			opened, err := NotePrompt(ctx, copyRoot, id, c.prompt, "", rec, now)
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
	if opened, err := NotePrompt(ctx, copyRoot, id, "Build, regular look", "", rec, now); err != nil || opened {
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
	if opened, err := NotePrompt(ctx, copyRoot, id, "status?", "", rec, now); err != nil || opened {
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
// person's. No stop ends the mark, one listing an empty set or one whose
// payload carries no wakes field (the host's task list not reached) included,
// since the wakes it let go may still fire.
func TestWakesBound(t *testing.T) {
	now := at(t, "2026-11-26 06:00")
	listed := func(n int) []SessionCron {
		var out []SessionCron
		for i := 0; i < n; i++ {
			out = append(out, SessionCron{ID: "x", Schedule: "0 * * * *", Prompt: strings.Repeat("p", i+1)})
		}
		return out
	}
	at32, _ := KeepWakes(SessionState{}, listed(maxCronPrompts), now)
	if at32.CronPromptsUnmatched || !personPrompt(at32, "status?") {
		t.Errorf("%d wakes marked the session", maxCronPrompts)
	}
	for _, c := range listed(maxCronPrompts) {
		if !knownCronPrompt(at32, c.Prompt) {
			t.Fatalf("at the bound the wake %q was let go", c.Prompt)
		}
	}
	at33, _ := KeepWakes(SessionState{}, listed(maxCronPrompts+1), now)
	if !at33.CronPromptsUnmatched || personPrompt(at33, "status?") {
		t.Errorf("%d wakes left the session's prompts readable", maxCronPrompts+1)
	}
	if after, _ := KeepWakes(at33, nil, now); !after.CronPromptsUnmatched {
		t.Error("a stop whose payload carries no wakes field cleared the mark")
	}
	// An empty list is the host's task list read and holding no wake, and
	// however many stops list it, the mark is a prompt's to end.
	once, _ := KeepWakes(at33, []SessionCron{}, now)
	if after, _ := KeepWakes(once, []SessionCron{}, now); !after.CronPromptsUnmatched || personPrompt(after, "status?") {
		t.Error("a stop listing an empty set of wakes ended the mark")
	}
}

// TestNotePromptFromAFiredSchedule: a prompt whose origin field names a
// scheduled firing is a wake whatever its text: it opens no window and leaves
// the mark. An absent or unknown value proves nothing.
func TestNotePromptFromAFiredSchedule(t *testing.T) {
	ctx := context.Background()
	now := at(t, "2026-12-23 05:30")
	rec := awayRec(now, false)
	copyRoot := t.TempDir()
	const id = "sess-1"
	note := func(t *testing.T, st SessionState, source string) (bool, SessionState) {
		t.Helper()
		if err := SaveSession(copyRoot, id, st); err != nil {
			t.Fatal(err)
		}
		opened, err := NotePrompt(ctx, copyRoot, id, "status?", source, rec, now)
		if err != nil {
			t.Fatal(err)
		}
		after, err := LoadSession(ctx, copyRoot, id)
		if err != nil {
			t.Fatal(err)
		}
		return opened, after
	}
	marked := SessionState{CronPromptsUnmatched: true, CronPromptsUnmatchedGone: true}
	for _, c := range []struct {
		name, source string
		fired        bool
	}{
		{"a loop's wakeup", "loop_wakeup", true},
		{"a scheduled wakeup", "schedule_wakeup", true},
		{"no origin", "", false},
		{"an unknown origin", "a_later_value", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			opened, st := note(t, SessionState{}, c.source)
			if opened == c.fired || st.Conversing(rec, now) == c.fired {
				t.Errorf("opened = %v, Conversing = %v, want %v", opened, st.Conversing(rec, now), !c.fired)
			}
			opened, st = note(t, marked, c.source)
			if opened || st.CronPromptsUnmatched != c.fired || st.CronPromptsUnmatchedGone != c.fired {
				t.Errorf("marked session: opened %v, mark %v, gone %v; want nothing opened and the mark held = %v",
					opened, st.CronPromptsUnmatched, st.CronPromptsUnmatchedGone, c.fired)
			}
			_, st = note(t, SessionState{PersonPromptAt: now.Add(time.Hour)}, c.source)
			if st.PersonPromptAt.After(now) {
				t.Errorf("a stamp later than now was kept: %v", st.PersonPromptAt)
			}
		})
	}
}

// TestMarkEndsWithAPromptNothingAccountsFor: a one-shot wake the host has
// queued may be gone from a stop's list and still be submitted, so no stop ends
// the mark. Once a stop has listed the wakes without it, the first prompt that
// is not empty, not one of the host's own and not a known wake ends the mark and
// opens nothing, since it may be that wake; the next one is read.
func TestMarkEndsWithAPromptNothingAccountsFor(t *testing.T) {
	ctx := context.Background()
	now := at(t, "2026-12-23 05:30")
	away := awayRec(now, false)
	// A step is a stop whose payload lists crons (nil for no wakes field), or
	// a submitted prompt.
	type step struct {
		stop   bool
		crons  []SessionCron
		prompt string
		opens  bool
	}
	stop := func(crons ...SessionCron) step { return step{stop: true, crons: append([]SessionCron{}, crons...)} }
	noField := step{stop: true}
	shut := func(prompt string) step { return step{prompt: prompt} }
	opened := func(prompt string) step { return step{prompt: prompt, opens: true} }
	slash := SessionCron{ID: "s", Schedule: "0 6 23 12 *", Prompt: "/abcd:status"}
	look := SessionCron{ID: "k", Schedule: "0 * * * *", Prompt: "regular look"}
	const (
		fired   = "<command-message>abcd:status</command-message>\n<command-name>/abcd:status</command-name>"
		report  = "<task-notification>\n<task-id>a1</task-id>\n</task-notification>"
		message = "<agent-message from=\"a1\">\ndone\n</agent-message>"
		typed   = "status?"
	)
	for _, c := range []struct {
		name  string
		steps []step
	}{
		{"the wake, then the person", []step{stop(slash), stop(), shut(fired), opened(typed)}},
		{"a host prompt ahead of the queued wake", []step{stop(slash), stop(), shut(report), stop(), shut(fired), stop(), opened(typed)}},
		{"a known wake ahead of it", []step{stop(slash, look), stop(look), shut("regular look"), stop(look), shut(fired), stop(look), opened(typed)}},
		{"two of them in a row", []step{stop(slash, look), stop(look), shut(report), stop(look), shut("regular look"), stop(look), shut(fired), opened(typed)}},
		{"a host prompt submitted mid-turn", []step{stop(slash), stop(), shut(message), stop(), shut(fired), opened(typed)}},
		{"an empty prompt", []step{stop(slash), stop(), shut("  "), shut(fired), opened(typed)}},
		{"no stop ends it", []step{stop(slash), stop(), stop(), stop(), shut(typed), opened(typed)}},
		{"a wake still listed", []step{stop(slash), shut(typed), stop(slash), shut(typed), shut(fired), shut(typed)}},
		{"listed again", []step{stop(slash), stop(), stop(slash), shut(fired), stop(slash), shut(typed)}},
		{"a stop with no wakes field, the wake listed", []step{stop(slash), noField, shut(typed), shut(typed)}},
		{"a stop with no wakes field, the wake gone", []step{stop(slash), stop(), noField, shut(fired), opened(typed)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			// As the hooks do: the stop saves the state only when the check
			// says so, and every step reads what the last one left.
			copyRoot := t.TempDir()
			for i, s := range c.steps {
				if !s.stop {
					got, err := NotePrompt(ctx, copyRoot, "sess-1", s.prompt, "", away, now)
					if err != nil {
						t.Fatal(err)
					}
					if got != s.opens {
						t.Fatalf("step %d, %.40q: opened = %v, want %v", i+1, s.prompt, got, s.opens)
					}
					continue
				}
				st, err := LoadSession(ctx, copyRoot, "sess-1")
				if err != nil {
					t.Fatal(err)
				}
				if v := judgeAt(t, away, Owed{}, StopInput{SessionCrons: s.crons}, st, now); v.Save {
					if err := SaveSession(copyRoot, "sess-1", v.State); err != nil {
						t.Fatal(err)
					}
				}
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
	if opened, err := NotePrompt(ctx, copyRoot, "sess-1", "status?", "", rec, now); err != nil || opened {
		t.Errorf("a prompt in the record's first second: opened %v, err %v; want nothing reported open", opened, err)
	}
	later := now.Add(2 * time.Second)
	if opened, err := NotePrompt(ctx, copyRoot, "sess-1", "status?", "", rec, later); err != nil || !opened {
		t.Errorf("a prompt two seconds in: opened %v, err %v; want it open", opened, err)
	}
}
