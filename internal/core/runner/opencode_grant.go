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
//   - permission rules are merged key by key over the person's, and a rule of
//     theirs written as one word (external_directory: "deny") would be
//     replaced whole by an object under the same key. The grant is therefore
//     written under grantKey, a pattern that names the same permission, so
//     every rule the person wrote stands;
//   - the grant comes after the person's rules, so it would win over a denial
//     of theirs. opencode is asked first what its rules for the run are
//     (`debug agent`, which prints no key and calls no model), and a folder
//     they deny refuses the run; one they allow is granted nothing. A question
//     is the one thing a grant answers, since headless it is a rejection;
//   - experimental.continue_loop_on_deny keeps the session going after a
//     rejection: the tool call fails with opencode's own error, which the
//     model reads, and nothing the question covered is done.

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

// rulesTimeout bounds asking opencode for the rules a run would have.
const rulesTimeout = time.Minute

// openCodeConfig is a run's sealed configuration, whole: what its pin needs,
// the grant of its own folders, and the setting that keeps a refusal from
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

// handoffFolders are the folders req's brief and receipt sit in that opencode
// would ask about: each once, and none inside the directory the run works in,
// which opencode compares by its resolved name. A folder whose name holds a
// character opencode reads as a pattern or a substitution cannot be granted
// alone, so it refuses the run before anything is written or launched.
func handoffFolders(req Request) ([]string, error) {
	work := realPath(req.Dir)
	var out []string
	for _, h := range []struct{ name, path string }{{"brief", req.Brief}, {"receipt", req.Receipt}} {
		folder := filepath.Dir(h.path)
		if fsutil.PathWithin(folder, work, false) || slices.Contains(out, folder) {
			continue
		}
		if strings.ContainsAny(folder, `*?[]{}\`) || strings.ContainsFunc(folder, unicode.IsControl) {
			return nil, fail(OpenCode, ReasonFailed, "the folder the run's %s sits in has a name holding one of * ? [ ] { } \\ or a control "+
				"character, which opencode reads as a pattern or a substitution, so access to that folder alone cannot be given; "+
				"move it to a folder named without them", h.name)
		}
		out = append(out, folder)
	}
	return out, nil
}

// openCodeRule is one rule of opencode's ruleset for an agent, as `debug
// agent` prints it.
type openCodeRule struct {
	Permission string `json:"permission"`
	Pattern    string `json:"pattern"`
	Action     string `json:"action"`
}

// grants is what folders need of opencode beyond rules, the ones a run would
// have without abcd's: one pattern for each folder the rules would ask about,
// none for one they allow, and a refusal for one they deny.
func grants(folders []string, rules []openCodeRule) (map[string]map[string]string, error) {
	give := map[string]string{}
	for _, folder := range folders {
		action := "ask"
		for _, r := range rules {
			if openCodeMatch(externalDirectory, r.Permission) && openCodeMatch(folder+"/*", r.Pattern) {
				action = r.Action
			}
		}
		switch action {
		case "allow":
		case "ask":
			give[folder+"/?"] = "allow"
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

// rules asks bin, under seal, for the permission rules a run would have.
func (o *OpenCodeCLI) rules(ctx context.Context, bin string, seal []string, dir string) ([]openCodeRule, error) {
	res, err := o.launch.run(ctx, OpenCode, bin, []string{"debug", "agent", "build", "--pure"}, seal, dir, rulesTimeout)
	if ctx.Err() != nil && err != nil {
		return nil, err
	}
	var agent struct {
		Permission []openCodeRule `json:"permission"`
	}
	if err != nil || json.Unmarshal(res.stdout, &agent) != nil || len(agent.Permission) == 0 {
		return nil, fail(OpenCode, ReasonFailed, "opencode did not say which permission rules the run would have (`opencode debug agent "+
			"build`), so whether you deny the folder its brief and receipt sit in is not known, and the run is not started")
	}
	return agent.Permission, nil
}
