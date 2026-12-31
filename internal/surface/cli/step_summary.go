package cli

import (
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// stepFullFlag is `implement step`'s detail flag: the step is taken as without
// it, and its text is the whole result (renderStepResult) instead of the
// summary.
const stepFullFlag = "full"

// stepSummary is `implement step`'s plain text for a person at a terminal:
// the title with the decision taken in grey (a discard or a release), the
// outage the step waits on in a few words, what the step did in one fact, the
// lanes it found blocked, the paths an agent's work and a discard's bundle
// are at, what became of the run's reservation, and the one command to run
// next. now places a time on the reader's clock. The routes, fallbacks,
// retries, rate-limit checkpoints and the result's own next-step prose are
// --full's and --json's.
func stepSummary(mode string, res loop.StepResult, now time.Time) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd implement step", Mode: mode}}
	if o := res.Outage; o != nil {
		w := summary.Warning{Text: strings.Join(o.Down, " and ") + " down", Sub: "abcd implement outage"}
		if len(o.Down) == 0 {
			w.Text = "Connection lost"
		}
		m.Warnings = append(m.Warnings, w)
	}
	again := summary.Run{Command: "abcd implement step --run " + res.RunID}
	m.Run = again
	lane := termsafe.SanitizeLine(res.Lane)
	connected := false
	switch {
	case res.Stage == loop.StageDiscarded:
		m.Facts = []summary.Fact{{Value: lane, Noun: "discarded", Sub: "its worktree and branch removed"}}
	case mode == "release":
		// loop.Release returns the lane at land with no stage performed and
		// nothing awaited: its landing resumes on the next step.
		m.Facts = []summary.Fact{{Value: lane, Noun: "released", Sub: "its landing resumes"}}
	case res.HandBack != nil:
		m.Facts = []summary.Fact{{Value: lane, Noun: "handed back", Sub: handBackStoppedAs(res.HandBack)}}
		m.Run = summary.Run{Command: "abcd implement status"}
	case res.RateLimit != nil && res.NextEligibleAt != nil:
		m.Facts = []summary.Fact{{Value: "Paused", Noun: "until " + drainClock(*res.NextEligibleAt, now), Sub: "a runner's rate limit"}}
		m.Run.Sub = "at " + drainClock(*res.NextEligibleAt, now)
	case res.NextEligibleAt != nil:
		m.Facts = []summary.Fact{{Value: "Paused", Noun: "until " + drainClock(*res.NextEligibleAt, now), Sub: "the run's window has elapsed"}}
		m.Run.Sub = "at " + drainClock(*res.NextEligibleAt, now)
	case res.CeilingReached:
		m.Facts = []summary.Fact{{Count: res.Slots, Noun: nounFor(res.Slots, "agent out", "agents out"), Sub: "the run's ceiling"}}
		m.Run = summary.Run{Command: "abcd implement status"}
	case res.PerformedStage != "":
		m.Facts = []summary.Fact{{Value: string(res.PerformedStage), Noun: "stage done", Sub: lane}}
	case res.Paused != nil && res.Paused.Paused != nil:
		m.Facts = []summary.Fact{{Value: lane, Noun: "paused", Sub: "waits for the " + termsafe.SanitizeLine(res.Paused.Paused.Runner) + " runner"}}
	case res.Awaiting != nil:
		m.Facts = []summary.Fact{{Value: lane, Noun: "awaits the " + termsafe.SanitizeLine(res.Awaiting.Role), Sub: string(res.Stage) + " stage"}}
		m.Body = append(m.Body,
			summary.Line{Lead: "Brief", Text: res.Awaiting.Brief, Whole: true},
			summary.Line{Lead: "Receipt", Text: res.Awaiting.Receipt, Whole: true})
		m.Run = summary.Run{Command: "abcd implement status"}
	case res.Complete:
		m.Facts = []summary.Fact{{Value: "Run", Noun: "complete"}}
		m.Run = summary.Run{}
	case res.Connected != nil:
		called := "Connected review"
		if res.Connected.Codex {
			called = "Codex review"
		}
		m.Facts = []summary.Fact{{Value: called, Noun: termsafe.SanitizeLine(res.Connected.Status), Sub: connectedPlaceOf(res.Connected.Role)}}
		m.Run = summary.Run{Command: "abcd implement status"}
		connected = true
	default:
		m.Facts = []summary.Fact{{Value: "Nothing", Noun: "moved"}}
	}
	// Beside another fact, the connected review's status alone: a body line
	// is cut to the table, and its reason is under --full.
	if c := res.Connected; c != nil && !connected {
		text := c.Status
		if c.Verdict != "" {
			text += ", " + c.Verdict
		}
		lead := "Connected"
		if c.Codex {
			lead = "Codex"
		}
		m.Body = append(m.Body, summary.Line{Lead: lead, Text: termsafe.SanitizeLine(text)})
	}
	if u := res.WaitingUntil; u != nil {
		m.Body = append(m.Body, summary.Line{Lead: "Look again", Text: "at or after " + drainClock(*u, now)})
	}
	if n := len(res.Blocked); n > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: nounFor(n, "lane blocked", "lanes blocked"), Sub: "abcd implement status"})
	}
	if res.Bundle != "" {
		m.Body = append(m.Body, summary.Line{Lead: "Bundle", Text: res.Bundle, Whole: true})
	}
	// What became of the run's reservation once a discard left no lane of it
	// at work: abcd's own clause, cut to the width; --full has it whole.
	if res.Released != "" {
		m.Body = append(m.Body, summary.Line{Lead: "Reservation", Text: res.Released})
	}
	return m
}

// connectedSaid is what came of a connected review, in one line: its status,
// then the verdict it filed or why it has none.
func connectedSaid(c *loop.ConnectedResult) string {
	switch {
	case c.Verdict != "":
		return c.Status + ", " + c.Verdict
	case c.Why != "":
		return c.Status + ": " + c.Why
	}
	return c.Status
}

// connectedPlaceOf names whose place a connected review takes.
func connectedPlaceOf(role string) string {
	if role == loop.RoleSecurity {
		return "the security reviewer's place"
	}
	return "the code reviewer's place"
}

// stepMode is the title's grey mode for the decision a step was given.
func stepMode(release, discard string) string {
	switch {
	case discard != "":
		return "discard"
	case release != "":
		return "release"
	}
	return ""
}
