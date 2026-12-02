package cli

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// promptsShownFor is how far back bare `abcd mode` lists recorded prompts.
const promptsShownFor = 24 * time.Hour

// promptsHeading opens bare `abcd mode`'s list of recorded prompts.
const promptsHeading = "Approval prompts that met nobody at the terminal, the last 24 hours, newest first:"

// recentPrompts reads, for the bare print, the approval prompts recorded for
// cwd's repository within promptsShownFor of now, newest first. It fails
// open: outside a checkout, or in a repository with no root commit, there are
// none, and a list the store refuses is named in one line on errw.
func recentPrompts(errw io.Writer, cwd string, now time.Time) []autonomy.Prompt {
	_, st, err := autonomy.Resolve(cwd, autonomy.Options{})
	if err != nil {
		return nil
	}
	all, err := st.Prompts()
	if err != nil {
		if errors.Is(err, autonomy.ErrUnsafe) {
			fmt.Fprintf(errw, "abcd mode: %s; no prompts listed\n", termsafe.Sanitize(scrubPaths(err)))
		}
		return nil
	}
	return promptsWithin(all, now)
}

// promptsWithin is the prompts of all recorded within promptsShownFor of now,
// in their order: the window bare `abcd mode` lists and the status line counts.
func promptsWithin(all []autonomy.Prompt, now time.Time) []autonomy.Prompt {
	var out []autonomy.Prompt
	for _, p := range all {
		if now.Sub(p.At) < promptsShownFor {
			out = append(out, p)
		}
	}
	return out
}

// promptLine is one recorded prompt in plain words: when, which session,
// what it wanted, and whether abcd refused it and the agent went on or it was
// left waiting.
func promptLine(p autonomy.Prompt) string {
	when := p.At.Local().Format("2006-01-02 15:04 MST")
	who := "a session that gave no id"
	if p.Session != "" {
		who = "session " + termsafe.SanitizeLine(p.Session)
	}
	why := "the person was away"
	if p.Reason == autonomy.PromptReasonUnattended {
		why = "a build or drain was running"
	}
	what := termsafe.SanitizeLine(p.Summary)
	if p.Outcome == autonomy.PromptRefused {
		return fmt.Sprintf("  At %s, %s asked to run %q; abcd refused it (%s) and the agent went on.", when, who, what, why)
	}
	if what == "" {
		prompt := "an approval prompt"
		if tool := termsafe.SanitizeLine(p.Tool); tool != "" {
			prompt += " for " + tool
		}
		return fmt.Sprintf("  Since %s, %s has had %s open (%s). It is still waiting unless someone answered it; abcd does not see the answer.",
			when, who, prompt, why)
	}
	return fmt.Sprintf("  Since %s, %s has had an approval prompt open (%s): %q. It is still waiting unless someone answered it; abcd does not see the answer.",
		when, who, why, what)
}
