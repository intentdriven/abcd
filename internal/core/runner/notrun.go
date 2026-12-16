package runner

// notrun.go says whose failure a failed launch is (iss-2612160134060530): its
// model's, or something apart from the model that refused or ended it. The
// model matrix scores the first and never the second.

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
)

// NotRun is why a failed launch is no failure of its model; "" for one that
// is. The list is closed: a failure nothing here explains is the model's.
type NotRun string

const (
	// NotRunUnstarted: the role's harness was never started: its program is
	// missing, refused or could not start, or abcd did not start the launch.
	NotRunUnstarted NotRun = "unstarted"
	// NotRunLogin: the login or the key the launch ran on was refused.
	NotRunLogin NotRun = "login"
	// NotRunCap: the route refused it for want of credit under its cap.
	NotRunCap NotRun = "spending_cap"
	// NotRunProvider: the provider was down, or throttling, when it ended.
	NotRunProvider NotRun = "provider"
	// NotRunNamedPath: the harness refused a path abcd itself named in the
	// launch, and ended the session there (EndedOn).
	NotRunNamedPath NotRun = "named_path"
)

// NotRun is why the launch is no failure of its model, however far the model
// had got, and "" where the failure is the model's own. A launch that reached
// its time limit is the model's, unless the provider was down before it spent
// anything (ProviderDown).
func (f *Failure) NotRun() NotRun {
	switch {
	case f.EndedOn != "":
		return NotRunNamedPath
	case f.Unstarted, f.Reason == ReasonAbsent, errors.Is(f, ErrNotStarted):
		return NotRunUnstarted
	case f.ProviderDown():
		return NotRunProvider
	case errors.Is(f, ErrKilled):
		return ""
	case f.Reason == ReasonLogin:
		return NotRunLogin
	case f.Seen == nil:
		return ""
	}
	switch status := f.Seen.APIStatus; {
	case status == "401", status == "403":
		return NotRunLogin
	case status == "402":
		return NotRunCap
	case serviceStatus(status), f.Seen.Retrying:
		return NotRunProvider
	}
	return ""
}

// Began reports whether the launch's model is known to have worked before it
// ended, so the launch may have spent.
func (f *Failure) Began() bool {
	return f.EndedOn != "" || f.Seen != nil && f.Seen.Spent
}

// unstarted marks the failure err is, if it is one, as a launch whose harness
// was never started on its role.
func unstarted(err error) {
	var fl *Failure
	if errors.As(err, &fl) {
		fl.Unstarted = true
	}
}

// keepUsed puts on fl what the launch of runner had spent, as its transcript
// shows it, where fl is no failure of its model and the model had begun.
func keepUsed(fl *Failure, runner string, transcript []byte) {
	if fl.NotRun() == "" || !fl.Began() {
		return
	}
	// The marker is a line of its own, which no event can hold.
	events, _, _ := bytes.Cut(append([]byte("\n"), transcript...), []byte("\n"+stderrMarker+"\n"))
	ans := openCodeSpent(events)
	if runner == Claude {
		ans = claudeSpent(events)
	}
	if ans.Usage != nil || ans.Cost != nil {
		fl.Used = spendOf(ans)
	}
}

// openCodeRejected opens the error opencode 1.18.31 gives a tool call whose
// permission question was answered with a rejection, which run mode answers
// every question with. A call its rules deny outright carries another error,
// and ends no session.
const openCodeRejected = "The user rejected permission to use this specific tool call"

// openCodePathKey is the input that names the path each of opencode's file
// tools is aimed at. Nothing else in a call is read as a path: what a tool
// writes, a shell command and a description are the model's own words.
var openCodePathKey = map[string]string{
	"read": "filePath", "write": "filePath", "edit": "filePath",
	"glob": "path", "grep": "path", "list": "path",
}

// openCodeEndedOn is which path of req's launch opencode refused and ended its
// session on, "" for none. A rejection ends the session once the step it came
// in is over, so only a step no other follows is read; every call refused in
// it would have ended the session by itself, so one aimed at a path abcd named
// is enough. A shell is asked about by the folder it is started in, so one
// started in the folder the brief or the receipt sits in was refused that
// folder; what its command reaches is not known, so it counts as no path.
func openCodeEndedOn(req Request, out []byte) string {
	on := ""
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev struct {
			Type string `json:"type"`
			Part struct {
				Tool  string `json:"tool"`
				State struct {
					Status string `json:"status"`
					Error  string `json:"error"`
					// Input is read by its exact keys: the model writes it, and
					// a struct would take a key that differs in case.
					Input map[string]json.RawMessage `json:"input"`
				} `json:"state"`
			} `json:"part"`
		}
		if json.Unmarshal(bytes.TrimSpace(line), &ev) != nil {
			continue
		}
		st := ev.Part.State
		switch {
		case ev.Type == "step_start":
			on = ""
		case ev.Type != "tool_use" || on != "" || st.Status != "error" || !strings.HasPrefix(st.Error, openCodeRejected):
		case ev.Part.Tool == "bash":
			var at string
			if json.Unmarshal(st.Input["workdir"], &at) == nil && filepath.Clean(at) != req.Dir && req.named(at) == "folder" {
				on = "folder"
			}
		default:
			var at string
			if json.Unmarshal(st.Input[openCodePathKey[ev.Part.Tool]], &at) == nil {
				on = req.named(at)
			}
		}
	}
	return on
}

// named is which path of the launch p is, as the model spelled it: "brief",
// "receipt", "folder" for the directory the role runs in or the one its brief
// or receipt sits in, or "" for any other. A path is compared as written, from
// the role's directory where it is relative, and never resolved: a link to the
// receipt, and a spelling that climbs back through another folder, are paths
// the model chose.
func (r Request) named(p string) string {
	if len(p) > 1 {
		p = strings.TrimSuffix(p, "/")
	}
	if p == "" || filepath.Clean(p) != p {
		return ""
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(r.Dir, p)
	}
	switch p {
	case r.Brief:
		return "brief"
	case r.Receipt:
		return "receipt"
	case r.Dir, filepath.Dir(r.Brief), filepath.Dir(r.Receipt):
		return "folder"
	}
	return ""
}
