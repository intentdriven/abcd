package cli

import (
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
// every marked session whose host has ended, then marks this one. A
// sub-agent's transcript has its own hook and no marker. captures is whether
// capture runs where this session started.
//
// line is for stdout and holds counts alone, so nothing a repository or a
// transcript wrote reaches the session's context; notices carry the reason a
// save failed, on stderr. Both are empty when there was nothing to save.
func recoverUnsavedSessions(cmd *cobra.Command, in hookInput, cwd string, host sessionname.Host, hosted bool, hookStart time.Time, captures bool) (line string, notices []string) {
	if in.AgentID != "" {
		return "", nil
	}
	// This session runs again, so a marker an earlier run of it left no longer
	// names an ended one. It goes first: where this start writes no new marker,
	// a later start would otherwise save the session while it runs. Nothing of
	// the earlier run is lost, since the resumed session's end stages the same
	// transcript.
	if err := history.ClearBegun(in.SessionID); err != nil {
		notices = append(notices, fmt.Sprintf("abcd history: this session's earlier start marker was not cleared (%s).",
			termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
	}
	if !captures {
		return "", notices
	}
	m, ok := sessionNameMachine()
	if !ok {
		return "", notices
	}
	res, err := history.RecoverBegun(in.SessionID, hookStart.Add(sessionStartRecoverBound), m.ReadTable)
	if err != nil {
		notices = append(notices, fmt.Sprintf("abcd history: sessions that ended without being stored were not looked for (%s).",
			termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
	}
	if res.Saved+res.Failed > 0 {
		line = fmt.Sprintf("abcd history: saved %d session transcript(s) that ended without being stored; %d could not be saved.",
			res.Saved, res.Failed)
		if res.Waiting > 0 {
			line += fmt.Sprintf(" %d more wait for the next session start.", res.Waiting)
		}
	}
	if res.Failed > 0 {
		notices = append(notices, fmt.Sprintf("abcd history: a session that ended without being stored could not be saved: %s.",
			termsafe.Sanitize(fsutil.RedactHome(res.Reason))))
	}
	// Without a host process there is no telling later whether this session
	// still runs, so it gets no marker. noteOccupancy has already said why.
	if hosted && in.TranscriptPath != "" {
		if cwd == "" {
			cwd, _ = os.Getwd()
		}
		if err := history.NoteBegun(in.SessionID, cwd, in.TranscriptPath, host); err != nil {
			notices = append(notices, fmt.Sprintf("abcd history: this session's start was not recorded (%s), so if its end hook does not run its transcript is not saved.",
				termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
		}
	}
	return line, notices
}
