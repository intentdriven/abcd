package cli

import (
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
	m := summary.Model{Title: summary.Title{Name: "abcd mode"}}
	m.Facts = []summary.Fact{{Value: string(o.State), Sub: modeWaiting(o.State)}}
	if a := o.Away; a != nil {
		sub := countOf(a.Queued, "step") + " queued"
		if a.OpenEnded {
			sub += " · open-ended"
		}
		m.Facts = append(m.Facts, summary.Fact{Value: "away", Noun: "until " + modeWhen(a.Until), Sub: sub})
		if a.Queued > 0 {
			m.Run.Command = "abcd mode queue"
		}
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

// modePromptsSummary is `abcd mode --list`: one line per recorded prompt,
// newest first, its outcome and what it wanted, with when and which session
// beneath; why it met nobody (away, or a build or drain running) is --json's
// reason.
func modePromptsSummary(o modeOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd mode", Mode: "list"}}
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
