package cli

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/guard"
)

// The commands the host held for a person in unattended runs between 26 Nov and
// 14 Dec 2026 (iss-2612011407194598 and its recurrence section), rebuilt from
// the record without their absolute paths. Each waited hours on a confirmation
// nobody was there to give.
var hostHeldCommands = []struct {
	name, command string
	// attended is the hook's outcome for the session's own call while the
	// person is present, as the guard gave it before unattended sessions were
	// held to the stricter bar: allow, warn or deny. It must not change.
	attended string
}{
	{
		name: "a loop deleting a path built from variables",
		command: `for D in alpha beta gamma; do
  OUT="$WORK/$D/out"
  rm -rf $D
  mkdir -p "$OUT"
done`,
		attended: "allow",
	},
	{
		name:     "a bash -c payload setting IFS with type -P",
		command:  `bash -c 'IFS=:; for d in $PATH; do for w in rm git go; do p=$(type -P "$w"); [ -n "$p" ] && echo "$d $w $p"; done; done'`,
		attended: "warn",
	},
	{
		name: "a python3 heredoc of escaped backslashes editing a file",
		command: `python3 - <<'EOF'
import pathlib
p = pathlib.Path("docs/guard.md")
s = p.read_text()
s = s.replace("a \\\"quoted\\\" word", "a \\\\\"quoted\\\\\" word")
s = s.replace("\\n\\t", "\\n    ")
p.write_text(s)
EOF`,
		attended: "allow",
	},
	{
		name:     "a printf writing a makefile, then make run on it twice",
		command:  `T=.abcd/.work.local/scratch/mk; mkdir -p $T; printf 'all:\n\t@echo shell=$(shell true) seq=$${SEQ-unset}\n' > $T/Makefile; make -f $T/Makefile; G=env make -f $T/Makefile`,
		attended: "allow",
	},
	{
		name: "a quoted heredoc appending prose to a record, then a commit",
		command: `f=.abcd/work/issues/open/iss-1-held.md
cat >> $f <<'EOF'

## Recurrence

The held command wrote a makefile whose body held a make $(shell true) call and $${SEQ-unset},
beside a word about deleting.
EOF
git add $f && git commit -m "docs(issues): record the recurrence"`,
		attended: "allow",
	},
	{
		// 14 Dec 2026: a reviewer's read-only search, held fourteen minutes.
		name:     "a git grep for the pid before a brace in double quotes",
		command:  "git grep -n -F \"$${\" -- internal/core/guard/hostheld.go",
		attended: "allow",
	},
}

// hostHeldPlain are commands an unattended session runs every day: none of
// them may be refused for the host's sake.
var hostHeldPlain = []string{
	`git status`,
	`git log --oneline -5`,
	`git diff --stat origin/main...HEAD`,
	`make precheck-gates`,
	`make fmt-check`,
	`scripts/abcd.sh implement load --wait --narrow --timeout 90m -- go test -count=1 -run 'TestHostHeld' ./internal/core/guard/`,
	`git commit -m "fix(guard): refuse held shapes in unattended sessions" -m "Refs: iss-1"`,
	"git commit -F - <<'EOF'\nfix(guard): a plain message\n\nA body with no substitution in it.\nEOF",
	"cat > notes.txt <<'EOF'\nplain notes, nothing expanded\nEOF",
	"gh pr create --title \"guard: held shapes\" --body \"$(cat <<'EOF'\n## Summary\n1) the guard refuses `rm -rf $D` in a sub-agent\nEOF\n)\"",
	`git grep -n -F 'host-held-shape' -- internal/`,
	`grep -rn "a literal pattern" docs/`,
}

// heldHookOutcome runs the guard hook on payload and names what it answered:
// deny, warn or allow, with the deny's reason.
func heldHookOutcome(t *testing.T, payload string) (outcome, reason string) {
	t.Helper()
	so, se, code := runGuard(payload, "guard", "hook")
	switch {
	case isDeny(so):
		return "deny", mustDeny(t, so, se, code)
	case code == 1:
		return "warn", se
	case code == 0:
		return "allow", ""
	}
	t.Fatalf("the hook answered exit %d (stdout %q, stderr %q)", code, so, se)
	return "", ""
}

// assertHeldDeny checks that reason is the unattended refusal: it names the
// shape's id and the plain form to run instead.
func assertHeldDeny(t *testing.T, outcome, reason string) {
	t.Helper()
	if outcome != "deny" {
		t.Fatalf("an unattended session's held command was not denied: %s", outcome)
	}
	for _, want := range []string{"host-held-shape", "nobody", "editor tool", "separate plain commands"} {
		if !strings.Contains(reason, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, reason)
		}
	}
}

// TestHostHeldCommandsDeniedInASubagent: a sub-agent's call, which the host's
// payload marks with agent_id, is unattended, so each command the host held is
// refused with the plain form named.
func TestHostHeldCommandsDeniedInASubagent(t *testing.T) {
	for _, tc := range hostHeldCommands {
		t.Run(tc.name, func(t *testing.T) {
			f := newHoldFixture(t)
			f.says(t, "a1", readCallLine(t, "/w/AGENTS.md"))
			outcome, reason := heldHookOutcome(t, f.shell("a1", tc.command).payload(t))
			assertHeldDeny(t, outcome, reason)
		})
	}
}

// TestHostHeldCommandsDeniedWhileAway: while the away mode holds, the session's
// own call is unattended too.
func TestHostHeldCommandsDeniedWhileAway(t *testing.T) {
	for _, tc := range hostHeldCommands {
		t.Run(tc.name, func(t *testing.T) {
			root := awayCheckout(t)
			setAwayHere(t)
			outcome, reason := heldHookOutcome(t, preToolUse(t, "Bash", tc.command, root))
			assertHeldDeny(t, outcome, reason)
		})
	}
}

// TestHostHeldCommandsAttendedUnchanged: with the person present, the session's
// own call gets the verdict it got before, and no held-shape refusal.
func TestHostHeldCommandsAttendedUnchanged(t *testing.T) {
	for _, tc := range hostHeldCommands {
		t.Run(tc.name, func(t *testing.T) {
			// Some of these commit, which a main checkout refuses (itd-148).
			root := laneOf(t, awayCheckout(t))
			t.Chdir(root)
			outcome, reason := heldHookOutcome(t, preToolUse(t, "Bash", tc.command, root))
			if outcome != tc.attended {
				t.Errorf("attended outcome = %s, want %s (%s)", outcome, tc.attended, reason)
			}
			if strings.Contains(reason, "host-held-shape") {
				t.Errorf("an attended call was refused for the host's sake:\n%s", reason)
			}
		})
	}
}

// TestHostHeldDeepNestingKeepsTheRegistryVerdict: an attended call whose text
// nests a substitution and a double paren sixty-four times deep still gets the
// registry's verdict, promptly; the held reading is bounded, so it can never
// hold the hook (round 4).
func TestHostHeldDeepNestingKeepsTheRegistryVerdict(t *testing.T) {
	root := awayCheckout(t)
	command := "git status\n" + strings.Repeat("$( ((", 64)
	payload := preToolUse(t, "Bash", command, root)
	type answer struct {
		so, se string
		code   int
	}
	done := make(chan answer, 1)
	go func() {
		so, se, code := runGuard(payload, "guard", "hook")
		done <- answer{so, se, code}
	}()
	select {
	case a := <-done:
		// The registry blocks this text itself: its own reader finds the
		// nesting past what it reads (substitution-unread).
		if !isDeny(a.so) || !strings.Contains(a.so, "substitution-unread") {
			t.Errorf("an attended call lost the registry's verdict (exit %d):\n%s\n%s", a.code, a.so, a.se)
		}
		if strings.Contains(a.so+a.se, "host-held-shape") {
			t.Errorf("an attended call was refused for the host's sake:\n%s", a.so)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the hook did not answer within five seconds on a deeply nested command")
	}
}

// hookWithin runs the guard hook on payload and fails the test unless it
// answers within five seconds.
func hookWithin(t *testing.T, payload string) (so, se string, code int) {
	t.Helper()
	type answer struct {
		so, se string
		code   int
	}
	done := make(chan answer, 1)
	go func() {
		so, se, code := runGuard(payload, "guard", "hook")
		done <- answer{so, se, code}
	}()
	select {
	case a := <-done:
		return a.so, a.se, a.code
	case <-time.After(5 * time.Second):
		// The hook's route runs git lookups budgeted at five seconds.
		t.Fatal("the hook did not answer within five seconds")
	}
	return "", "", 0
}

// unreadableReason and overrunReason are what the hook's deny says for a
// reading that could not be finished, and for one past its deadline.
const (
	unreadableReason = "could not read to the end"
	overrunReason    = "could not finish reading the command in time"
)

// assertUnreadableDeny checks that so is the hook's deny naming why the
// reading did not finish: want is unreadableReason or overrunReason.
func assertUnreadableDeny(t *testing.T, so, se, want string) {
	t.Helper()
	if !isDeny(so) || !strings.Contains(so, "host-held-shape") || !strings.Contains(so, want) {
		t.Errorf("an unattended call was not refused with %q:\n%s\n%s", want, so, se)
	}
}

// TestHostHeldDeadlineKeepsTheRegistryVerdict (round 5): the registry's verdict
// never waits on the held reading. A reading that overruns its deadline, or
// panics, leaves an attended call its registry verdict; an unattended one is
// refused, with the deadline's own sentence for an overrun (round 6).
//
// No clock races either answer (iss-2612141004131844): the overrun's reading
// never returns, so its deadline fires at once through the timer seam, and
// the panic's answer arrives at once, so it keeps the hook's own 2 s
// deadline, which a loaded machine does not reach.
func TestHostHeldDeadlineKeepsTheRegistryVerdict(t *testing.T) {
	block := make(chan struct{})
	fireNow := func(time.Duration) <-chan time.Time {
		fired := make(chan time.Time, 1)
		fired <- time.Now()
		return fired
	}
	readers := []struct {
		name     string
		read     func(string) (guard.Decision, bool)
		timer    func(time.Duration) <-chan time.Time
		deadline time.Duration
		want     string
	}{
		{"a reading that overruns", func(string) (guard.Decision, bool) {
			<-block
			return guard.Decision{}, false
		}, fireNow, 2 * time.Second, overrunReason},
		{"a reading that panics", func(string) (guard.Decision, bool) {
			panic("a reading that panics")
		}, time.After, 2 * time.Second, unreadableReason},
	}
	saved, savedDeadline, savedTimer := hostHeldRead, hostHeldDeadline, hostHeldTimer
	t.Cleanup(func() {
		hostHeldRead, hostHeldDeadline, hostHeldTimer = saved, savedDeadline, savedTimer
		close(block)
	})
	// The registry warns on this command, attended (hostHeldCommands).
	command := hostHeldCommands[1].command
	for _, r := range readers {
		t.Run(r.name, func(t *testing.T) {
			hostHeldRead, hostHeldTimer, hostHeldDeadline = r.read, r.timer, r.deadline
			root := awayCheckout(t)
			so, se, code := hookWithin(t, preToolUse(t, "Bash", command, root))
			if isDeny(so) || code != 1 || strings.Contains(so+se, "host-held-shape") {
				t.Errorf("an attended call lost its registry verdict (warn, exit 1): exit %d\n%s\n%s", code, so, se)
			}
			f := newHoldFixture(t)
			f.says(t, "a1", readCallLine(t, "/w/AGENTS.md"))
			so, se, _ = hookWithin(t, f.shell("a1", command).payload(t))
			assertUnreadableDeny(t, so, se, r.want)
		})
	}
}

// TestHostHeldDeadlinePrefersAFinishedReading (round 6): when the reading has
// returned by the time the deadline fires, its answer is the one taken. The
// injected timer fires only once the reading's answer is in the hook's
// channel (hostHeldSent), so both are ready when the hook chooses, on any
// machine and under any load: no sleep stands in for that window. A plain
// command must pass unattended every time, never be refused as past its
// deadline. Each attempt must reach the timer seam, or the test would pass
// without testing the choice at all.
func TestHostHeldDeadlinePrefersAFinishedReading(t *testing.T) {
	savedTimer, savedSent := hostHeldTimer, hostHeldSent
	t.Cleanup(func() { hostHeldTimer, hostHeldSent = savedTimer, savedSent })
	var sent chan struct{}
	var timed atomic.Int32
	hostHeldSent = func() { close(sent) }
	hostHeldTimer = func(time.Duration) <-chan time.Time {
		timed.Add(1)
		<-sent
		fired := make(chan time.Time, 1)
		fired <- time.Now()
		return fired
	}
	f := newHoldFixture(t)
	f.says(t, "a1", readCallLine(t, "/w/AGENTS.md"))
	payload := f.shell("a1", "git status").payload(t)
	const attempts = 40
	for i := 0; i < attempts; i++ {
		sent = make(chan struct{})
		so, se, _ := hookWithin(t, payload)
		if isDeny(so) {
			t.Fatalf("attempt %d: a plain command whose reading had finished was refused:\n%s\n%s", i, so, se)
		}
	}
	if n := timed.Load(); n != attempts {
		t.Errorf("the deadline's timer was asked for %d times in %d attempts; want once each", n, attempts)
	}
}

// TestHostHeldLongCommandIsUnreadableUnattended (round 5): text past the
// length cap is not read; an unattended call is refused as unreadable and an
// attended one keeps its registry verdict, the registry's own refusal of a
// line longer than it reads (command-too-long), with nothing added.
func TestHostHeldLongCommandIsUnreadableUnattended(t *testing.T) {
	command := "echo " + strings.Repeat("a", 70*1024)
	root := awayCheckout(t)
	so, se, code := hookWithin(t, preToolUse(t, "Bash", command, root))
	if !isDeny(so) || !strings.Contains(so, "command-too-long") || strings.Contains(so+se, "host-held-shape") {
		t.Errorf("an attended 70 KiB plain command did not keep its registry verdict alone: exit %d\n%s\n%s", code, so, se)
	}
	f := newHoldFixture(t)
	f.says(t, "a1", readCallLine(t, "/w/AGENTS.md"))
	so, se, _ = hookWithin(t, f.shell("a1", command).payload(t))
	assertUnreadableDeny(t, so, se, unreadableReason)
}

// TestHostHeldPlainCommandsPassUnattended: everyday commands are not refused,
// in a sub-agent, while away, or attended.
func TestHostHeldPlainCommandsPassUnattended(t *testing.T) {
	for _, command := range hostHeldPlain {
		t.Run(command, func(t *testing.T) {
			f := newHoldFixture(t)
			f.says(t, "a1", readCallLine(t, "/w/AGENTS.md"))
			if outcome, reason := heldHookOutcome(t, f.shell("a1", command).payload(t)); outcome == "deny" {
				t.Errorf("a sub-agent's plain command was denied:\n%s", reason)
			}
			root := laneOf(t, awayCheckout(t))
			t.Chdir(root)
			if outcome, reason := heldHookOutcome(t, preToolUse(t, "Bash", command, root)); outcome == "deny" {
				t.Errorf("an attended plain command was denied:\n%s", reason)
			}
			setAwayHere(t)
			if outcome, reason := heldHookOutcome(t, preToolUse(t, "Bash", command, root)); outcome == "deny" {
				t.Errorf("a plain command was denied while away:\n%s", reason)
			}
		})
	}
}
