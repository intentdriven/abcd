package runner

// opencode_grant.go is the sealed configuration every opencode launch runs
// under, pinned or not, and the one permission it gives (iss-2612160104546713,
// dcn-2612160133564383).
//
// opencode asks before a tool touches a folder outside the one it runs in
// (its external_directory permission), run mode answers every question with a
// rejection, and a rejection ends the session. A role's brief and receipt sit
// outside its working tree, so without a grant a run could neither read the
// one nor write the other. Read in the installed opencode 1.18.31 on
// 2026-12-16, and held to it by opencode_live_test.go:
//
//   - a tool reaching <folder>/<file> asks for the pattern "<folder>/*", and
//     the last rule that matches decides, with "*" any run of characters and
//     "?" any one. The grant is "<folder>/?", which matches that one question
//     and no other: not a folder beside it, above it or inside it;
//   - a tool aimed at the folder itself (grep, glob, a listing, a shell
//     command naming it) asks that same question and then reaches everything
//     below it, so the grant is for what sits under the folder too, though a
//     file below it opened by its own path is another question. Only the
//     loop's lane folder holds more than its own run's files, the lane's
//     validators' briefs and returns (TestWhatSitsUnderEachFolderAnOpenCodeRunIsGiven);
//     a validator's, a fixing implementer's and a matrix copy's hold their
//     own alone;
//   - permission rules are merged key by key over the person's, and a rule of
//     theirs written as one word (external_directory: "deny") would be
//     replaced whole by an object under the same key. The grant is therefore
//     written under grantKey, a pattern that names the same permission, so
//     every rule the person wrote stands;
//   - the grant comes after the person's global rules, so it would win over a
//     denial there. opencode is asked first what its rules for the run are
//     (`debug agent`, which prints no key and calls no model), and a folder
//     they deny refuses the run; one they allow is granted nothing. A question
//     is the one thing a grant answers, the person's own "ask" for that folder
//     included, since headless it is a rejection;
//   - the rules a person gives an agent itself, ~/.opencode/opencode.json and
//     an organisation's configuration are read after the sealed file, so they
//     decide over the grant. opencode is asked again once the grant is
//     written, and a folder that does not come to allow refuses the run;
//   - experimental.continue_loop_on_deny keeps the session going after a
//     rejection: the tool call fails with opencode's own error, which the
//     model reads, and nothing the question covered is done. It covers every
//     question, not only a folder's: any tool the person set to ask, and
//     doom_loop, which opencode asks when a model makes one call three times
//     over. A model that keeps repeating is then stopped by the run's time
//     limit and nothing sooner, which is the accepted bound.
//
// A model-matrix cell's run is sealed with one rule more (iss-2612222330295177):
// the task tool, which starts a sub-agent, is denied. run mode prints nothing
// of a sub-agent's session, so what it spends no one could read, hold to the
// run's cap or put in its report. The denial is written under noDelegationKey,
// as the grant is under grantKey, so it is read after every rule the person
// wrote for the task tool; the rules read after the sealed file decide over it,
// so opencode is asked which tools the agent has, and a cell whose agent still
// has that one is not started.
//
// A cell's run names the agent asked about, so what was checked is what runs:
// the person's default_agent, so that the denials they keep for it hold the
// copy, or the build agent where they set none. A configuration that cannot be
// read, or a default_agent that is no name abcd can pass on, refuses the cell.
//
// The rules asked for a run that is no cell are the build agent's. Such a run
// names no agent, so a person's default_agent is the one that works, and no
// command of opencode's names it without printing the whole configuration, its
// keys included (`debug config`), which abcd asks for in a model-matrix cell
// alone and reads two settings of (cellkey.go and here). The grant cannot
// override that agent's own denial, which is read after it; but a question or a
// denial kept for that agent alone is not seen before such a run, and one kept
// for build alone refuses a run build would not have made.

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// externalDirectory is opencode's permission for a folder outside the one it
// runs in, and grantKey the key the run's grant is written under: a pattern
// that matches that permission alone and is no key a person writes.
const (
	externalDirectory = "external_directory"
	grantKey          = "external_director?"
)

// taskTool is opencode's tool that starts a sub-agent, noDelegationKey the key
// a cell's denial of it is written under, a pattern that matches that
// permission alone and is no key a person writes, and buildAgent opencode's
// agent for a run whose person sets no default_agent.
const (
	taskTool        = "task"
	noDelegationKey = "tas?"
	buildAgent      = "build"
)

// maxAgentName bounds the name of an agent abcd passes to opencode.
const maxAgentName = 200

// rulesTimeout bounds asking opencode for the rules a run would have.
const rulesTimeout = time.Minute

// openCodeConfig is a run's sealed configuration, whole: what its pin needs,
// the address of the key a cell is handed, the grant of its own folders, a
// cell's denial of the task tool, and the setting that keeps a refusal from
// ending the session. Nothing else is written.
type openCodeConfig struct {
	Schema       string                       `json:"$schema"`
	Provider     map[string]any               `json:"provider,omitempty"`
	Permission   map[string]map[string]string `json:"permission,omitempty"`
	Experimental openCodeExperimental         `json:"experimental"`
}

type openCodeExperimental struct {
	ContinueLoopOnDeny bool `json:"continue_loop_on_deny"`
}

// text is the configuration as it is written.
func (c openCodeConfig) text() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(c); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// handoffFolder is a folder a run's brief or receipt sits in, and which.
type handoffFolder struct{ holds, path string }

// handoffFolders are the folders req's brief and receipt sit in that opencode
// would ask about: each once, and none inside the directory the run works in,
// which opencode compares by its resolved name.
func handoffFolders(req Request) []handoffFolder {
	work := realPath(req.Dir)
	var out []handoffFolder
	for _, h := range []handoffFolder{{"brief", filepath.Dir(req.Brief)}, {"receipt", filepath.Dir(req.Receipt)}} {
		if fsutil.PathWithin(h.path, work, false) || slices.ContainsFunc(out, func(o handoffFolder) bool { return o.path == h.path }) {
			continue
		}
		out = append(out, h)
	}
	return out
}

// openCodeRule is one rule of opencode's ruleset for an agent, as `debug
// agent` prints it.
type openCodeRule struct {
	Permission string `json:"permission"`
	Pattern    string `json:"pattern"`
	Action     string `json:"action"`
}

// ruling is what rules decide for a tool reaching a file of folder, or aimed
// at folder itself; opencode asks where no rule matches.
func ruling(rules []openCodeRule, folder string) string {
	action := "ask"
	for _, r := range rules {
		if openCodeMatch(externalDirectory, r.Permission) && openCodeMatch(folder+"/*", r.Pattern) {
			action = r.Action
		}
	}
	return action
}

// grants is what folders need of opencode beyond rules, the ones a run would
// have without abcd's: one pattern for each folder the rules would ask about,
// none for one they allow, and a refusal for one they deny. A folder whose
// name holds a character opencode reads as a pattern or a substitution cannot
// be granted alone, so needing a grant refuses the run too.
func grants(folders []handoffFolder, rules []openCodeRule) (map[string]map[string]string, error) {
	give := map[string]string{}
	for _, f := range folders {
		switch ruling(rules, f.path) {
		case "allow":
		case "ask":
			if strings.ContainsAny(f.path, `*?{}\`) || strings.ContainsFunc(f.path, unicode.IsControl) {
				return nil, fail(OpenCode, ReasonFailed, "the folder the run's %s sits in has a name holding one of * ? { } \\ or a control "+
					"character, which opencode reads as a pattern or a substitution, so access to that folder alone cannot be given; "+
					"move it to a folder named without them", f.holds)
			}
			give[f.path+"/?"] = "allow"
		default:
			return nil, fail(OpenCode, ReasonFailed, "opencode's own configuration denies the folder the run's brief or receipt sits in "+
				"(its %s permission), and abcd never overrides a denial of yours, so the run is not started: allow that folder there, "+
				"or route the role to another runner", externalDirectory)
		}
	}
	if len(give) == 0 {
		return nil, nil
	}
	return map[string]map[string]string{grantKey: give}, nil
}

// granted refuses a run whose rules, read under its grant, do not come to
// allow for one of folders: a rule read after the sealed configuration decides
// over it, and the run would end with its brief unread or its receipt
// unwritten.
func granted(folders []handoffFolder, rules []openCodeRule) error {
	for _, f := range folders {
		if action := ruling(rules, f.path); action != "allow" {
			return fail(OpenCode, ReasonFailed, "opencode still answers %q for %q, the folder the run's %s sits in, under the access abcd "+
				"gives the run: an %s rule of yours that opencode reads after it decides (agent.build.permission, "+
				"~/.opencode/opencode.json or an organisation's configuration), so the run is not started: allow that folder there, "+
				"or route the role to another runner", action, fsutil.RedactHome(f.path), f.holds, externalDirectory)
		}
	}
	return nil
}

// openCodeMatch reports whether opencode 1.18.31 reads pattern as matching s:
// "*" any run of characters, "?" any one, "\" as "/", and a closing " *" also
// nothing.
func openCodeMatch(s, pattern string) bool {
	s, pattern = strings.ReplaceAll(s, `\`, "/"), strings.ReplaceAll(pattern, `\`, "/")
	re := strings.NewReplacer(`\*`, ".*", `\?`, ".").Replace(regexp.QuoteMeta(pattern))
	if cut, ok := strings.CutSuffix(re, " .*"); ok {
		re = cut + "( .*)?"
	}
	ok, err := regexp.MatchString("(?s)^(?:"+re+")$", s)
	return err == nil && ok
}

// openCodeAgent is what `debug agent` says of the agent a run would work as:
// its permission rules, and which tools it has.
type openCodeAgent struct {
	Permission []openCodeRule  `json:"permission"`
	Tools      map[string]bool `json:"tools"`
}

// defaultAgent asks bin, under seal, which agent a run that names none works
// as: the person's default_agent, or build where they set none. `debug config`
// prints the whole configuration, of which this reads that one member.
func (o *OpenCodeCLI) defaultAgent(ctx context.Context, bin string, seal []string, dir string) (string, error) {
	res, err := o.launch.run(ctx, OpenCode, bin, []string{"debug", "config", "--pure"}, seal, dir, rulesTimeout)
	if ctx.Err() != nil && err != nil {
		return "", err
	}
	var config map[string]json.RawMessage
	if err != nil || json.Unmarshal(res.stdout, &config) != nil || config == nil {
		return "", fail(OpenCode, ReasonFailed, "opencode did not say which agent a run would work as (default_agent, `opencode debug "+
			"config`), so which of your denials would hold the copy is not known, and it is not started")
	}
	raw, set := config["default_agent"]
	if !set {
		return buildAgent, nil
	}
	var name string
	// A name that opens with a hyphen would be read as a flag.
	if json.Unmarshal(raw, &name) != nil || len(name) > maxAgentName || strings.HasPrefix(name, "-") ||
		strings.ContainsFunc(name, unicode.IsControl) {
		return "", fail(OpenCode, ReasonFailed, "your opencode default_agent is no agent's name abcd can pass to opencode, so which of your "+
			"denials would hold the copy is not known, and it is not started: name the agent by its own name")
	}
	if name == "" {
		return buildAgent, nil
	}
	return name, nil
}

// rules asks bin, under seal, for the permission rules and tools a run working
// as the agent named would have.
func (o *OpenCodeCLI) rules(ctx context.Context, bin string, seal []string, dir, name string) (openCodeAgent, error) {
	res, err := o.launch.run(ctx, OpenCode, bin, []string{"debug", "agent", name, "--pure"}, seal, dir, rulesTimeout)
	if ctx.Err() != nil && err != nil {
		return openCodeAgent{}, err
	}
	var agent openCodeAgent
	if err != nil || json.Unmarshal(res.stdout, &agent) != nil || len(agent.Permission) == 0 {
		return openCodeAgent{}, fail(OpenCode, ReasonFailed, "opencode did not say which permission rules the run would have (`opencode debug "+
			"agent`), so whether you deny the folder its brief and receipt sit in is not known, and the run is not started")
	}
	return agent, nil
}

// undelegated refuses a cell whose agent has the task tool under the sealed
// configuration, or is not said to be without it.
func undelegated(agent openCodeAgent) error {
	if has, said := agent.Tools[taskTool]; said && !has {
		return nil
	}
	return fail(OpenCode, ReasonFailed, "opencode did not say the copy's agent is without the task tool, which starts a sub-agent whose "+
		"spending opencode prints nowhere, so no spending cap could hold the copy: a rule of yours that opencode reads after the one "+
		"abcd writes may allow it (your agent's own permission or tools, ~/.opencode/opencode.json or an organisation's "+
		"configuration), so the copy is not started: take that rule out, or run the cell on another runner")
}
