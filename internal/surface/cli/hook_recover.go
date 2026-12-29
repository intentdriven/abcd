package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// sessionStartRecoverBound is how long after the binary's start in the
// session-start hook recovery may still begin another ended session; the first
// is always attempted. It stages only, so the bound is far inside the hook's
// limit and leaves the drain its time. A var only so a test can spend it.
var sessionStartRecoverBound = 5 * time.Second

// recoverUnsavedSessions is the session start's steps for a session whose
// end hook never runs (iss-2608210934566224): it stages the transcript of
// every marked session whose hosts have all ended, then marks this one. A
// sub-agent's transcript has its own hook and no marker. captures is whether
// capture runs where this session started.
//
// line is for stdout and holds counts alone, so nothing a repository or a
// transcript wrote reaches the session's context; notices name each session
// that could not be saved and why, on stderr. Both are empty when there was
// nothing to save.
func recoverUnsavedSessions(cmd *cobra.Command, in hookInput, cwd string, host sessionname.Host, hosted bool, hookStart time.Time, captures bool) (line string, notices []string) {
	if in.AgentID != "" {
		return "", nil
	}
	m, ok := sessionNameMachine()
	captures = captures && ok
	if captures {
		res, err := history.RecoverBegun(in.SessionID, hookStart.Add(sessionStartRecoverBound), m.ReadTable)
		if err != nil {
			notices = append(notices, fmt.Sprintf("abcd history: sessions that ended without being stored were not looked for (%s).",
				termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
		}
		if res.Saved+len(res.Failures) > 0 {
			line = fmt.Sprintf("abcd history: saved %d session transcript(s) that ended without being stored; %d could not be saved.",
				res.Saved, len(res.Failures))
			if res.Waiting > 0 {
				line += fmt.Sprintf(" %d more wait for a later session start.", res.Waiting)
			}
		}
		for _, f := range res.Failures {
			next := "a later session start tries again"
			if f.GivenUp {
				next = "it is not tried again, and `abcd history capture` takes its transcript by hand"
			}
			notices = append(notices, fmt.Sprintf("abcd history: session %s ended without being stored and could not be saved: %s; %s.",
				termsafe.Sanitize(f.SessionID), termsafe.Sanitize(fsutil.RedactHome(f.Reason)), next))
		}
	}
	// Without a host process there is no telling later whether this session
	// still runs, so it gets no marker. noteOccupancy has already said why.
	if captures && hosted && in.TranscriptPath != "" {
		if cwd == "" {
			cwd, _ = os.Getwd()
		}
		err := history.NoteBegun(in.SessionID, cwd, in.TranscriptPath, host, m.ReadTable)
		if err == nil {
			return line, notices
		}
		notices = append(notices, fmt.Sprintf("abcd history: this session's start was not recorded (%s), so if its end hook does not run its transcript is not saved.",
			termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
	}
	// This run is not in any marker, so one an earlier run left must go: a
	// later start would otherwise take the session for ended while it runs.
	if err := history.ForgetBegun(in.SessionID); err != nil {
		notices = append(notices, fmt.Sprintf("abcd history: this session's earlier start marker was not cleared (%s).",
			termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
	}
	return line, notices
}

// sessionEndTableBound bounds the session-end hook's read of the process
// table, inside the host's short budget for that hook.
const sessionEndTableBound = 500 * time.Millisecond

// endStartMarker takes the ending session's host out of its start marker, once
// its transcript is staged. The table is read only where a marker stands.
func endStartMarker(sessionID string) error {
	m, ok := sessionNameMachine()
	if !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), sessionEndTableBound)
	defer cancel()
	return history.EndBegun(sessionID, m.From, func() (sessionname.Table, error) {
		if m.ReadTableContext != nil {
			return m.ReadTableContext(ctx)
		}
		return m.ReadTable()
	})
}
