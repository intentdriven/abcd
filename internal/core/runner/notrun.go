package runner

// notrun.go says whose failure a failed launch is (iss-2612160134060530): its
// model's, or something apart from the model that refused or ended it. The
// model matrix scores the first and never the second.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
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
	// NotRunCap: the route refused it for want of credit under its cap, or it
	// was ended over what it spends, the run's cap or its own limit
	// (ErrSpendCap).
	NotRunCap NotRun = "spending_cap"
	// NotRunProvider: the provider was down, or throttling, when it ended.
	NotRunProvider NotRun = "provider"
	// NotRunNamedPath: the harness refused the read of the brief or the write
	// of the receipt abcd told the model to make, and ended the session there
	// (EndedOn).
	NotRunNamedPath NotRun = "named_path"
)

// NotRun is why the launch is no failure of its model, however far the model
// had got, and "" where the failure is the model's own. A launch that reached
// its time limit is the model's, unless the provider was down before it spent
// anything (ProviderDown).
func (f *Failure) NotRun() NotRun {
	switch {
	case errors.Is(f, ErrOwnLimit):
		return ""
	case errors.Is(f, ErrSpendCap):
		return NotRunCap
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
	return f.EndedOn != "" || f.Worked || f.Seen != nil && f.Seen.Spent
}

// openCodeWorked reports whether an opencode launch's stream shows its model at
// work: something it said, reasoned or called a tool for.
func openCodeWorked(out []byte) bool {
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev openCodeEvent
		if json.Unmarshal(bytes.TrimSpace(line), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "tool_use":
			return true
		case "text", "reasoning":
			if strings.TrimSpace(ev.Part.Text) != "" {
				return true
			}
		}
	}
	return false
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
// shows it: for a failure of its model, so the copy's cost is counted, and for
// any other once the model had begun. A failure that carries its spend already,
// from a killed launch (Spent) or the answer the contract refused (Used), keeps
// it.
func keepUsed(fl *Failure, runner string, transcript []byte) {
	own := fl.NotRun() == ""
	if fl.Used != nil || own && fl.Spent != nil || !own && !fl.Began() {
		return
	}
	// The marker is a line of its own, which no event can hold.
	events, _, _ := bytes.Cut(append([]byte("\n"), transcript...), []byte("\n"+stderrMarker+"\n"))
	events, _, _ = bytes.Cut(events, []byte("\n"+SaidMarker+"\n"))
	ans := openCodeSpent(events)
	if runner == Claude {
		ans = claudeSpent(events)
		// A zero on an error result says nothing of the cost (claudeSpend).
		if ans.Cost != nil && ans.Cost.Amount == 0 && claudeErred(events) {
			ans.Cost = nil
		}
	}
	if ans.Usage != nil || ans.Cost != nil {
		fl.Used = spendOf(ans)
	}
}

// claudeErred reports whether the run's result event says it is an error.
func claudeErred(out []byte) bool {
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev claudeEvent
		if json.Unmarshal(bytes.TrimSpace(line), &ev) == nil && ev.Type == "result" && ev.IsError {
			return true
		}
	}
	return false
}

// openCodeRejected opens the error opencode 1.18.31 gives a tool call whose
// permission question was answered with a rejection, which run mode answers
// every question with. A call its rules deny outright carries another error,
// and ends no session.
const openCodeRejected = "The user rejected permission to use this specific tool call"

// openCodeTold is what each of opencode's file tools was told to do in a launch:
// read the brief, and write the receipt. Any other tool aimed at either, the
// folder they sit in, and whatever a shell was refused, which its command may
// reach anywhere, are the model's own choice.
var openCodeTold = map[string]string{"read": "brief", "write": "receipt", "edit": "receipt"}

// openCodeEndedOn is which of the two things req's launch told the model to do
// opencode refused and ended its session on, "brief" or "receipt", "" for
// neither. The folder both sit in is known to be open before the run starts
// (opencode_grant.go), so such a refusal is a rule abcd did not ask about: the
// person's on reads or edits, or one kept for an agent of their own.
//
// A rejection ends the session once the step it came in is over, where it ends
// one at all, so only a step no other follows is read. A path the session
// reached in any other call was open to it, so a refusal there is of what the
// model was doing, a call repeated over and over among them.
func openCodeEndedOn(req Request, out []byte) string {
	on, reached := "", map[string]bool{}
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
		if ev.Type == "step_start" {
			on = ""
		}
		var at string
		if ev.Type != "tool_use" || json.Unmarshal(ev.Part.State.Input["filePath"], &at) != nil {
			continue
		}
		switch path, st := req.named(at), ev.Part.State; {
		case path == "":
		case st.Status != "error" || !strings.HasPrefix(st.Error, openCodeRejected):
			reached[path] = true
		case on == "" && openCodeTold[ev.Part.Tool] == path:
			on = path
		}
	}
	if reached[on] {
		return ""
	}
	return on
}

// maxRefusedOn bounds the path a failure names, which the model wrote.
const maxRefusedOn = 300

// openCodeRefusedOn is the path of the file call opencode refused as the last
// thing its session did, as the model wrote it: the first rejected call of the
// last step, with the step's other calls and every earlier step left aside, the
// same end as openCodeEndedOn reads. "" where the session went on, ended on a
// call with no path (a shell), or ended on no refusal. It says nothing of whose
// path it is: Failure.EndedOn is set where abcd named it.
func openCodeRefusedOn(out []byte) string {
	on := ""
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev struct {
			Type string `json:"type"`
			Part struct {
				Tool  string `json:"tool"`
				State struct {
					Status string                     `json:"status"`
					Error  string                     `json:"error"`
					Input  map[string]json.RawMessage `json:"input"`
				} `json:"state"`
			} `json:"part"`
		}
		if json.Unmarshal(bytes.TrimSpace(line), &ev) != nil {
			continue
		}
		if ev.Type == "step_start" {
			on = ""
		}
		st := ev.Part.State
		if ev.Type != "tool_use" || on != "" || ev.Part.Tool == "bash" || st.Status != "error" || !strings.HasPrefix(st.Error, openCodeRejected) {
			continue
		}
		for _, key := range []string{"filePath", "path"} {
			var at string
			if json.Unmarshal(st.Input[key], &at) == nil && at != "" {
				on = strings.ToValidUTF8(at, "")
				break
			}
		}
	}
	if len(on) > maxRefusedOn {
		on = strings.ToValidUTF8(on[:maxRefusedOn], "") + "..."
	}
	return on
}

// namedPaths is what a launch named, as it stood just before the launch: the
// brief's file, and the folder each of the two paths leads to.
type namedPaths struct {
	brief, receipt string
	was            os.FileInfo
	folders        [2]string
}

// namedPathsOf looks at what req names.
func namedPathsOf(req Request) namedPaths {
	n := namedPaths{brief: req.Brief, receipt: req.Receipt}
	n.was, _ = os.Lstat(n.brief)
	for i, p := range []string{n.brief, n.receipt} {
		n.folders[i], _ = filepath.EvalSymlinks(filepath.Dir(p))
	}
	return n
}

// stand reports whether the two paths still hold what abcd put there: the brief
// the very file it wrote, unchanged, and the receipt nothing or a file, each in
// the folder it was in. A model can put a link, a folder or another file in
// their place, and a refusal of that is of the model's own making, whichever
// way a harness treats a link (opencode 1.18.31, tried by hand, judges the path
// as it is written).
func (n namedPaths) stand() bool {
	now, err := os.Lstat(n.brief)
	if err != nil || n.was == nil || !now.Mode().IsRegular() || !os.SameFile(n.was, now) ||
		now.Mode() != n.was.Mode() || now.Size() != n.was.Size() || !now.ModTime().Equal(n.was.ModTime()) {
		return false
	}
	if at, err := os.Lstat(n.receipt); err != nil && !errors.Is(err, fs.ErrNotExist) || err == nil && !at.Mode().IsRegular() {
		return false
	}
	for i, p := range []string{n.brief, n.receipt} {
		if at, err := filepath.EvalSymlinks(filepath.Dir(p)); err != nil || at != n.folders[i] {
			return false
		}
	}
	return true
}

// named is which path of the launch p is, as the model spelled it: "brief",
// "receipt", or "" for any other. A path is compared as written, from the role's
// directory where it is relative, and never resolved: a link to the receipt, and
// a spelling that climbs back through another folder, are paths the model chose.
func (r Request) named(p string) string {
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
	}
	return ""
}
