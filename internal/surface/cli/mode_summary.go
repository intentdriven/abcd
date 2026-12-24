package cli

import (
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// modeSummary is bare `abcd mode` for a person at a terminal: the badge's
// state and whom it waits on, the away-until time with the queue beneath
// while an away record holds, and the approval prompts that met nobody in
// the last 24 hours, counted by outcome, their lines behind --list. Only this
// human view uses it: --json, the set form's notice, the hooks' away lines
// and the queue listing keep their own text.
func modeSummary(o modeOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd mode"}, Warnings: modeHomeDirsWarnings(o)}
	m.Facts = []summary.Fact{{Value: string(o.State), Sub: modeWaiting(o.State)}}
	if a := o.Away; a != nil {
		sub := countOf(a.Queued, "step") + " queued"
		if len(a.Settled) > 0 {
			sub += " · " + countOf(len(a.Settled), "settled step") + " kept"
		}
		if a.OpenEnded {
			sub += " · open-ended"
		}
		m.Facts = append(m.Facts, summary.Fact{Value: "away", Noun: "until " + modeWhen(a.Until), Sub: sub})
		if a.Queued > 0 {
			m.Run.Command = "abcd mode queue"
		}
		if a.ShedSettled > 0 {
			m.Body = append(m.Body, summary.Line{Text: autonomy.ShedSettledWords(a.ShedSettled)})
		}
	}
	m.Body = append(m.Body, modeNoteLines(o.Notes)...)
	if c := o.ClosedByAgent; c != nil {
		closed := "closed by an agent"
		if c.markLost {
			closed = "closed"
		}
		m.Facts = append(m.Facts, summary.Fact{Value: closed, Noun: "at " + modeWhen(c.ClosedAt),
			Sub: countOf(c.Queued, "step") + " queued · " + countOf(len(c.Settled), "settled step") + " kept"})
		m.Body = append(m.Body, modeClosedLines(c)...)
	}
	if len(o.Prompts) > 0 {
		waiting, refused := 0, 0
		for _, p := range o.Prompts {
			if p.Outcome == autonomy.PromptRefused {
				refused++
			} else {
				waiting++
			}
		}
		groups := []summary.Group{{Label: "Waited for an answer", Count: waiting}, {Label: "Refused, agent went on", Count: refused}}
		if refused > waiting {
			groups[0], groups[1] = groups[1], groups[0]
		}
		m.Facts = append(m.Facts, summary.Fact{Count: len(o.Prompts), Noun: nounFor(len(o.Prompts), "prompt", "prompts") + " met nobody",
			Sub: "last 24 hours", Groups: groups})
		m.Run.Command = "abcd mode --list"
	}
	return m
}

// modeNoteLines are the notes a view carries, one line each, drawn whole.
func modeNoteLines(notes []string) []summary.Line {
	var lines []summary.Line
	for _, n := range notes {
		lines = append(lines, summary.Line{Text: "note: " + termsafe.SanitizeLine(n), Whole: true})
	}
	return lines
}

// modeHomeDirsWarnings is the watched directories' alarm bare `abcd mode`
// carries, as warnings: while the away mode holds, while a record an agent's
// session closed waits for the person, or once a record has ended by its
// time unclosed.
func modeHomeDirsWarnings(o modeOutput) []summary.Warning {
	switch {
	case o.Away != nil:
		return homeDirsWarnings(o.Away.HomeDirsAlarm)
	case o.ClosedByAgent != nil:
		return homeDirsWarnings(o.ClosedByAgent.HomeDirsAlarm)
	}
	return homeDirsWarnings(o.HomeDirsAlarm)
}

// modeClosedLines are a record an agent's session closed as bare `abcd
// mode` draws it (iss-2612222328489228): who closed it, its open steps with
// their class, its settled steps with their settler, its items handed back
// and stops, and what it waits for, so nothing it held is hidden from the
// person.
func modeClosedLines(c *modeClosed) []summary.Line {
	var steps []summary.Line
	for _, q := range c.Steps {
		text := termsafe.SanitizeLine(q.Step)
		if q.Act != "" {
			text = "[" + termsafe.SanitizeLine(q.Act) + "] " + text
		}
		steps = append(steps, summary.Line{Text: "queued: " + text, Sub: "queued " + modeWhen(q.At) + " · handle " + termsafe.SanitizeLine(q.Handle), Whole: true})
	}
	for _, q := range c.Settled {
		text := termsafe.SanitizeLine(q.Step)
		if q.Act != "" {
			text = "[" + termsafe.SanitizeLine(q.Act) + "] " + text
		}
		steps = append(steps,
			summary.Line{Whole: true, Text: "settled: " + text, Sub: "settled by " + termsafe.SanitizeLine(q.By) + " from " + termsafe.SanitizeLine(q.From) + " · " + modeWhen(q.At) + " · handle " + termsafe.SanitizeLine(q.Handle)},
			summary.Line{Text: settledWho(q.Agent, q.Session), Indent: 2, Whole: true})
	}
	return c.summaryLines(steps...)
}

// modeWaiting is the grey line under the state: whom the loop waits on.
func modeWaiting(st mode.State) string {
	if w := st.WaitingOn(); w != "" {
		return w
	}
	return "nobody is waiting"
}

// modeWhen is a time as a person reads it on the clock in front of them,
// "Sat 12 Dec 09:15": the away mode lasts seven days at most, so the day and
// date place it.
func modeWhen(t time.Time) string { return t.Local().Format("Mon 2 Jan 15:04") }

// modePromptsSummary is `abcd mode --list`: while the away mode holds, the
// steps queued for the person's return under a heading of their own, oldest
// first, each with when it was queued beneath (iss-2612080930513119); then
// one line per recorded prompt, newest first, its outcome and what it wanted,
// with when and which session beneath; why it met nobody (away, or a build or
// drain running) is --json's reason. With steps queued the prompts take a
// heading too. No Run line names `abcd mode back`: it is the person's word
// alone, and its writer is not yet held to the summary's promise.
func modePromptsSummary(o modeOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd mode", Mode: "list"}, Warnings: modeHomeDirsWarnings(o)}
	var steps []modeQueuedStep
	if o.Away != nil {
		steps = o.Away.Steps
	}
	var settled []modeSettledStep
	if o.Away != nil {
		settled = o.Away.Settled
	}
	m.Body = append(m.Body, modeNoteLines(o.Notes)...)
	if len(steps) > 0 {
		m.Body = append(m.Body, summary.Line{Lead: "Queued for the person's return"})
		for _, q := range steps {
			m.Body = append(m.Body, summary.Line{Text: termsafe.SanitizeLine(q.Step), Sub: "queued " + modeWhen(q.At)})
		}
	}
	if len(settled) > 0 {
		if len(m.Body) > 0 {
			m.Body = append(m.Body, summary.Line{})
		}
		m.Body = append(m.Body, summary.Line{Lead: "Settled, kept and no longer owed"})
		for _, q := range settled {
			text := termsafe.SanitizeLine(q.Step)
			if q.Act != "" {
				text = "[" + termsafe.SanitizeLine(q.Act) + "] " + text
			}
			m.Body = append(m.Body,
				summary.Line{Text: text, Sub: "settled by " + termsafe.SanitizeLine(q.By) + " from " + termsafe.SanitizeLine(q.From) + " · " + modeWhen(q.At) + " · handle " + termsafe.SanitizeLine(q.Handle)},
				summary.Line{Text: settledWho(q.Agent, q.Session), Indent: 2, Whole: true})
		}
	}
	if o.Away != nil && o.Away.ShedSettled > 0 {
		if len(m.Body) > 0 {
			m.Body = append(m.Body, summary.Line{})
		}
		m.Body = append(m.Body, summary.Line{Text: autonomy.ShedSettledWords(o.Away.ShedSettled)})
	}
	if o.ClosedByAgent != nil {
		if len(m.Body) > 0 {
			m.Body = append(m.Body, summary.Line{})
		}
		m.Body = append(m.Body, modeClosedLines(o.ClosedByAgent)...)
	}
	if len(steps) > 0 || len(settled) > 0 || len(m.Body) > 0 {
		if len(o.Prompts) == 0 {
			return m
		}
		m.Body = append(m.Body, summary.Line{}, summary.Line{Lead: "Prompts that met nobody"})
	}
	if len(o.Prompts) == 0 {
		m.Facts = []summary.Fact{{Count: 0, Noun: "prompts met nobody", Sub: "last 24 hours"}}
		return m
	}
	for _, p := range o.Prompts {
		lead, who := "Waiting", "no session id"
		if p.Outcome == autonomy.PromptRefused {
			lead = "Refused"
		}
		if s := termsafe.SanitizeLine(p.Session); s != "" {
			who = "session " + s
		}
		what := termsafe.SanitizeLine(p.Summary)
		if what == "" {
			what = "an approval prompt"
			if tool := termsafe.SanitizeLine(p.Tool); tool != "" {
				what += " for " + tool
			}
		}
		m.Body = append(m.Body, summary.Line{Lead: lead, Text: what, Sub: modeWhen(p.At) + " · " + who})
	}
	return m
}

// modeQueueSummary is bare `abcd mode queue`: the count of steps queued in a
// record not yet ended, and each step on its own line, oldest first, cut to
// the width; --json carries each whole.
func modeQueueSummary(o queueListOutput) summary.Model {
	return withAwayRecord(modeQueueStepsSummary(o), o.ClosedByAgent, o.HomeDirsAlarm, o.Notes)
}

// withAwayRecord is m with what the away record adds to a listing: the
// watched directories' alarm of one that ended by its time unclosed (lapsed,
// iss-2612201912320408), the record's notes, and a record an agent's session
// closed drawn beneath it, when c is one (iss-2612222328489228).
func withAwayRecord(m summary.Model, c *closedByAgent, lapsed string, notes []string) summary.Model {
	m.Warnings = append(homeDirsWarnings(lapsed), m.Warnings...)
	m.Body = append(m.Body, modeNoteLines(notes)...)
	if c == nil {
		return m
	}
	m.Warnings = append(homeDirsWarnings(c.HomeDirsAlarm), m.Warnings...)
	if len(m.Body) > 0 {
		m.Body = append(m.Body, summary.Line{})
	}
	m.Body = append(m.Body, c.summaryLines()...)
	return m
}

// modeQueueStepsSummary is modeQueueSummary's count and steps.
func modeQueueStepsSummary(o queueListOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd mode", Mode: "queue"}}
	count := countOf(o.Queued, "queued step")
	if len(o.Steps) == 0 {
		m.Facts = []summary.Fact{{Count: o.Queued, Noun: nounFor(o.Queued, "queued step", "queued steps")}}
		return m
	}
	// The count opens the body rather than standing as a fact, so the steps
	// under it are cut to the summary's width, not to the count's.
	m.Body = []summary.Line{{Lead: count}, {}}
	for i, s := range o.Steps {
		if i < len(o.Acts) && o.Acts[i] != "" {
			s = "[" + o.Acts[i] + "] " + s
		}
		if i < len(o.Handles) {
			s = o.Handles[i] + " " + s
		}
		m.Body = append(m.Body, summary.Line{Text: s})
	}
	return m
}

// modeQueueSettledSummary is `abcd mode queue --settled`: the count of settled
// steps, and each with what settled it and when.
func modeQueueSettledSummary(o queueSettledOutput) summary.Model {
	steps := o
	if o.ClosedByAgent != nil {
		// The closed record's own lines say what was let go, once.
		steps.ShedSettled = 0
	}
	return withAwayRecord(modeQueueSettledStepsSummary(steps), o.ClosedByAgent, o.HomeDirsAlarm, o.Notes)
}

// modeQueueSettledStepsSummary is modeQueueSettledSummary's count and steps.
func modeQueueSettledStepsSummary(o queueSettledOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd mode", Mode: "queue"}}
	shed := summary.Line{Text: autonomy.ShedSettledWords(o.ShedSettled)}
	if len(o.Settled) == 0 {
		m.Facts = []summary.Fact{{Count: 0, Noun: "settled steps"}}
		if o.ShedSettled > 0 {
			m.Body = []summary.Line{shed}
		}
		return m
	}
	m.Body = []summary.Line{{Lead: countOf(o.Count, "settled step")}, {}}
	for _, s := range o.Settled {
		m.Body = append(m.Body,
			summary.Line{Text: fmt.Sprintf("%s %s (settled by %s from %s, %s)", s.Handle, s.Step, s.By, s.From, s.At.Local().Format("2006-01-02 15:04"))},
			summary.Line{Text: settledWho(s.Agent, s.Session), Indent: 2, Whole: true})
	}
	if o.ShedSettled > 0 {
		m.Body = append(m.Body, summary.Line{}, shed)
	}
	return m
}

// settledWho is what a settling recorded beside its words, in the words
// the settled line uses.
func settledWho(agent bool, session string) string {
	return (&autonomy.Settling{Agent: agent, Session: session}).Provenance()
}

// modeQueuedSummary is `abcd mode queue "<step>"`: the count queued now that
// the step is, and whom the queue waits on.
func modeQueuedSummary(o queueOutput) summary.Model {
	m := summary.Model{
		Title: summary.Title{Name: "abcd mode", Mode: "queue"},
		Facts: []summary.Fact{{Count: o.Queued, Noun: nounFor(o.Queued, "queued step", "queued steps"), Sub: "for the person's return"}},
	}
	if o.Handle != "" {
		m.Body = []summary.Line{{}, {Text: "settled " + o.Handle + " " + o.Settled}}
	}
	return m
}
