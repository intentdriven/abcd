package autonomy

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// conversation.go — the person talking while away (iss-2611260602137306). The
// away record holds for every session, but a prompt the person types in one
// session opens a window in which that session reads as present: its
// questions go to the person, and its stops are allowed with the present line
// when nothing is owed or the session holds a wake that has the checks read it
// again (dcn-2611262057069959). Every other session stays away. The window
// closes on its own, and with it the record it opened under, so autonomous
// work resumes without the person ending the mode and setting it again: at the
// session's first stop past the window, which a wake held at the window's last
// stop makes sure of while work is owed.
//
// Anything running as the same account can write the session's state or run
// the prompt hook by hand, so the window holds against other accounts and
// stale state, not against this account's own agent; nothing enforces more.

// ConversationWindow is how long after the person's last prompt a session reads
// as present while the away record holds.
const ConversationWindow = 15 * time.Minute

// maxCronPrompts bounds the wake prompts a session's state keeps. A session
// whose stop lists more wakes than this is marked (CronPromptsUnmatched), and
// no prompt opens its window while the mark holds (KeepWakes), so a wake the
// bound let go is never read as the person typing.
const maxCronPrompts = 32

// unmatchableWakes reports whether a stop's wakes cannot all be told from the
// person typing by their prompts' text: more of them than the state keeps, one
// listed cut short with too little text to know it by (wakeKey), or one whose
// prompt the host turns into other text when it fires, a slash command
// (expanded) or a loop's sentinel such as `<<autonomous-loop>>` (resolved to
// the loop's instructions), so it reaches the prompt hook other than as the
// stop lists it (dcn-2611262236204687). A plain-text wake's prompt arrives as it
// was set; one the host listed cut short is known by its opening (wakeKey).
func unmatchableWakes(crons []SessionCron) bool {
	if distinctPrompts(crons) > maxCronPrompts {
		return true
	}
	for _, c := range crons {
		p := strings.TrimSpace(c.Prompt)
		if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "<<") || (p != "" && wakeKey(c.Prompt) == "") {
			return true
		}
	}
	return false
}

// hostPromptPrefixes open the prompts the host submits on its own: a
// background task's report, a message from an agent this session started or
// from a teammate, another session's, a peer session's or a coordinator's
// message, between turns or during one, a usage-limit resumption, a continued
// session's summary, a host channel's event
// (code.claude.com/docs/en/channels-reference), a wake an external event fires,
// a relayed message and comments on an artifact. The host runs the prompt hook
// (code.claude.com/docs/en/hooks, UserPromptSubmit) with no field naming the
// prompt's origin, so their envelopes are what tells them apart. The peer
// session, coordinator, channel, wake, relay, teammate and artifact comment
// openings can carry text the person did not write, and are listed without
// having been seen at the hook: the installed host (2.1.357) holds each, and a
// person's prompt does not start that way. A tag alone does not mark a prompt
// as the host's: a slash command the person types reaches the hook as
// <command-message>.
var hostPromptPrefixes = []string{
	"<task-notification>",
	"<agent-message",
	"<teammate-message",
	"<channel",
	"<wake",
	"<relay",
	"[Artifact comment",
	"<cross-session-message",
	"Another Claude session sent a message",
	"A peer session sent a message",
	"The coordinator sent a message",
	"Your claude.ai usage limit has reset.",
	"This session is being continued from a previous conversation",
}

// Conversing reports whether the person typed a prompt in this session within
// ConversationWindow of now, under the away record rec holding now: no record
// holding is no window, and a stamp from before rec began opens nothing under
// it, so a prompt typed under one record opens nothing under the next. The
// record keeps its start to the second, so a stamp within that second is taken
// as before it: a prompt typed in a record's first second opens nothing, and
// one typed under the record before it in that second never does. A stamp
// later than now (the clock stepped back) opens nothing, and the next write of
// the state drops it (KeepWakes, NotePrompt).
func (s SessionState) Conversing(rec *Record, now time.Time) bool {
	if !rec.Holds(now) || s.PersonPromptAt.IsZero() || s.PersonPromptAt.After(now) || s.PersonPromptAt.Before(rec.Start.Add(time.Second)) {
		return false
	}
	return now.Sub(s.PersonPromptAt) <= ConversationWindow
}

// KeepWakes is st as a stop check leaves it for the prompt hook: the wakes the
// stop's payload lists remembered (and the mark of wakes that cannot all be
// matched set, unmatchableWakes), and a stamp later than now dropped.
// changed reports whether that differs from st, so a check with nothing new
// writes nothing. Every stop the check reads keeps them, the person present or
// away, so a wake set before the mode was is known at its first prompt.
func KeepWakes(st SessionState, crons []SessionCron, now time.Time) (next SessionState, changed bool) {
	next = st
	next.CronPrompts = rememberCrons(st.CronPrompts, crons)
	// A payload with no wakes field is one whose host did not reach its task
	// list, so it leaves the mark as it was. No stop ends the mark: a list
	// without a wake it covers only says so (CronPromptsUnmatchedGone), and a
	// prompt ends it from there (NotePrompt).
	if crons != nil {
		unmatched := unmatchableWakes(crons)
		next.CronPromptsUnmatched = unmatched || st.CronPromptsUnmatched
		next.CronPromptsUnmatchedGone = !unmatched && next.CronPromptsUnmatched
	}
	if next.PersonPromptAt.After(now) {
		next.PersonPromptAt = time.Time{}
	}
	changed = !slices.Equal(next.CronPrompts, st.CronPrompts) ||
		next.CronPromptsUnmatched != st.CronPromptsUnmatched ||
		next.CronPromptsUnmatchedGone != st.CronPromptsUnmatchedGone ||
		!next.PersonPromptAt.Equal(st.PersonPromptAt)
	if changed {
		next.SchemaVersion = SchemaVersion
	}
	return next, changed
}

// distinctPrompts counts the different keys (wakeKey) of the wakes crons lists.
func distinctPrompts(crons []SessionCron) int {
	seen := map[string]bool{}
	for _, c := range crons {
		if k := wakeKey(c.Prompt); k != "" {
			seen[k] = true
		}
	}
	return len(seen)
}

// promptHash is a prompt's hash as the state keeps it, surrounding space aside.
func promptHash(prompt string) string { return hashText(strings.TrimSpace(prompt)) }

// cutWake matches a wake's prompt the host listed cut short. The stop payload
// caps it at 1000 characters and ends it with a marker counting the rest
// (code.claude.com/docs/en/hooks, Stop input), while the wake fires with its
// whole prompt (iss-2612230531552747).
var cutWake = regexp.MustCompile(`(?s)^(.+)… \[\+[0-9]+ chars\]$`)

// minCutUnits is the shortest text, in UTF-16 units, read as a cut wake's: a
// shorter part before the marker is not the host's cut, and one shorter once
// trimmed is too little to know a wake by. A kept entry outlives its wake, so a
// short one would take the person's prompts for it. The cap itself is not read,
// but a host whose cap falls below this brings iss-2612230531552747 back.
const minCutUnits = 500

// utf16Units is s in the units the host counts a prompt's length in.
func utf16Units(s string) []uint16 { return utf16.Encode([]rune(s)) }

// wakeKey is a listed wake's prompt as the state keeps it: its hash, or for one
// cut short the length of the listed part, surrounding space aside, a colon and
// the hash of that text. It is "" for a blank prompt, and for a cut one with
// under minCutUnits of text, which no key can match safely.
func wakeKey(listed string) string {
	if m := cutWake.FindStringSubmatch(listed); m != nil && len(utf16Units(m[1])) >= minCutUnits {
		part := strings.TrimSpace(m[1])
		n := len(utf16Units(part))
		if n < minCutUnits {
			return ""
		}
		return strconv.Itoa(n) + ":" + promptHash(part)
	}
	if strings.TrimSpace(listed) == "" {
		return ""
	}
	return promptHash(listed)
}

// knownCronPrompt reports whether prompt is one of the session's wakes, by the
// newest maxCronPrompts entries: the same text, or for a wake listed cut short,
// text opening with the part the host listed. A prompt the person types with
// that same opening reads as the wake too: that costs them a window, where the
// other error reads an unattended session as attended.
func knownCronPrompt(st SessionState, prompt string) bool {
	known := st.CronPrompts[max(0, len(st.CronPrompts)-maxCronPrompts):]
	p := strings.TrimSpace(prompt)
	if slices.Contains(known, promptHash(p)) {
		return true
	}
	units := utf16Units(p)
	return slices.ContainsFunc(known, func(key string) bool {
		length, hash, cut := strings.Cut(key, ":")
		if !cut {
			return false
		}
		// A cut inside a character reaches the stop as a replacement
		// character, and cutting the same UTF-16 units here leaves the same.
		n, err := strconv.Atoi(length)
		return err == nil && n >= minCutUnits && n <= len(units) && promptHash(string(utf16.Decode(units[:n]))) == hash
	})
}

// rememberCrons adds the wakes' keys (wakeKey) to known, newest last, each
// once, and keeps the newest maxCronPrompts.
func rememberCrons(known []string, crons []SessionCron) []string {
	if len(crons) == 0 {
		return known
	}
	out := slices.Clone(known)
	for _, c := range crons {
		h := wakeKey(c.Prompt)
		if h == "" {
			continue
		}
		out = slices.DeleteFunc(out, func(k string) bool { return k == h })
		out = append(out, h)
	}
	if len(out) > maxCronPrompts {
		out = out[len(out)-maxCronPrompts:]
	}
	return out
}

// personPrompt reports whether a submitted prompt is the person's: one nothing
// else accounts for (unaccountedPrompt), in a session with no mark of wakes
// that cannot all be matched (CronPromptsUnmatched).
func personPrompt(st SessionState, prompt string) bool {
	return !st.CronPromptsUnmatched && unaccountedPrompt(st, prompt)
}

// unaccountedPrompt reports whether nothing accounts for a submitted prompt: it
// is not empty, not one of the host's own envelopes, and not a wake the stop
// checks have seen. It is the person's, or a wake no key can match.
func unaccountedPrompt(st SessionState, prompt string) bool {
	p := strings.TrimSpace(prompt)
	if p == "" || knownCronPrompt(st, p) {
		return false
	}
	for _, pre := range hostPromptPrefixes {
		if strings.HasPrefix(p, pre) {
			return false
		}
	}
	return true
}

// NotePrompt stamps the session's state with now when prompt is the person's,
// opening the conversation window, and reports whether it did. The prompt hook
// calls it only while the away record holds. The wakes are those every stop
// check of the session has kept (KeepWakes), present or away. A prompt that
// opens nothing drops a stamp later than now, so a clock stepped back cannot
// open a window later. It reports the window open only when the stamp counts
// under rec, the record holding now (Conversing): a prompt in the record's
// first second is stamped but opens nothing.
//
// The mark of wakes that cannot all be matched ends here and at no stop, since
// a one-shot wake the host has queued may be off a stop's list and still to be
// submitted behind other prompts. Once a stop has listed the session's wakes
// without one, the first prompt nothing else accounts for (unaccountedPrompt)
// ends the mark and opens no window, since it may be that wake; a host prompt,
// submitted mid-turn as well as between turns, a known wake and an empty prompt
// leave it. The accepted cost is prompts of the person's that open nothing:
// their first after a stop has listed the wakes without it, and any before that
// stop. For a wake gone while they were present, that first one is their first
// under a later away record.
func NotePrompt(ctx context.Context, copyRoot, sessionID, prompt string, rec *Record, now time.Time) (bool, error) {
	st, err := LoadSession(ctx, copyRoot, sessionID)
	if err != nil {
		return false, err
	}
	if !personPrompt(st, prompt) {
		ends := st.CronPromptsUnmatchedGone && unaccountedPrompt(st, prompt)
		if ends {
			st.CronPromptsUnmatched, st.CronPromptsUnmatchedGone = false, false
		}
		stale := st.PersonPromptAt.After(now)
		if stale {
			st.PersonPromptAt = time.Time{}
		}
		if ends || stale {
			if err := SaveSession(copyRoot, sessionID, st); err != nil {
				return false, err
			}
		}
		return false, nil
	}
	st.PersonPromptAt = now
	if err := SaveSession(copyRoot, sessionID, st); err != nil {
		return false, err
	}
	return st.Conversing(rec, now), nil
}

// ConversationLine is the agent's line on a prompt that opened or renewed the
// window: the person reads as here in this session, for now. It says the
// prompt reads as theirs, since that is inferred from what the prompt is not
// (personPrompt), never proved.
func ConversationLine() string {
	return "abcd: this prompt reads as the person's (it is not a wake of this session's nor one of the host's own prompts), so for " + shortDuration(ConversationWindow) +
		" after it this session reads them as present although the away record holds: answer them, and put a question to them on the host's question tool rather than routing it. Every other session stays away. While work is owed, a turn's end here is allowed only holding a scheduled wake (a cron that fires within the away check's deadline), so the away checks read this session again once the window ends: carry on with owed work after answering."
}
