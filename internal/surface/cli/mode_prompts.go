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
