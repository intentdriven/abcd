package guard

import (
	"strconv"
	"strings"
)

// The GitHub settings rule (iss-2612251722010994). While facilitator.mode is
// auto no person watches a session, so a command that can loosen a GitHub
// setting is refused:
//
//   - `gh api` with DELETE, PUT or PATCH on a ruleset, of a repository or an
//     organisation, or on a branch's protection and anything below it; with
//     POST under the protection's restrictions; with DELETE on the
//     vulnerability alerts or the automated security fixes; with PATCH, or
//     POST (gh's method where a field or --input is given and none is named),
//     on the repository itself naming visibility, private or default_branch, or
//     setting any security_and_analysis field to disabled or to a value the
//     line does not fix, or with its body from --input, wherever that body is
//     typed; with POST on a branch's rename, whichever branch
//     it is; and a GraphQL call with a mutation, typed on the line, that
//     rewrites or deletes a ruleset, or creates, rewrites or deletes a branch
//     protection rule (an exact name beats a wildcard rule, so a new one can
//     loosen);
//   - `gh repo edit` changing the visibility or the default branch, or
//     turning secret scanning, push protection or advanced security off;
//   - `ahoy remote apply --yes`, under any program name.
//
// The mode is the one the merge rule reads (merge.go), and it is read only for
// a line holding one of these shapes. A mode that cannot be read counts as
// human there; here it warns on the same shapes, since a setting may be about
// to be loosened and nothing has said a person watches.
//
// It does not judge which way a change goes, so a change that only tightens
// is refused too; the refusal names the forms that only add.
//
// It catches mistakes, not intent: it judges what a gh command the guard can
// read spells out, and nothing else.

const (
	// githubSettingsEntryID is the reserved id the rule speaks under.
	githubSettingsEntryID = "github-settings-person"

	familyGitHubSettings = "github settings"

	// repoDeleteRouteEntryID is the registry's entry for deleting a repository
	// through gh api, the one the rule's refusal speaks for.
	repoDeleteRouteEntryID = "gh-api-repo-delete"

	// ModeUnreadPrefix is how a MergeMode's reading starts when
	// facilitator.mode cannot be read. The rule tells that reading apart
	// from a mode that reads as human by it.
	ModeUnreadPrefix = "facilitator.mode cannot be read ("

	githubSettingsRefused   = "facilitator.mode is auto, so no person watches this session, and a change that can loosen a GitHub setting is the person's. The guard cannot tell which way a change goes, so one that only tightens is refused too."
	githubSettingsSuccessor = "Where the change only tightens and one of these does it, use that, since these only add and are not refused: " +
		"a new ruleset, or a required status check or required signatures by POST. Otherwise ask the person, or while they are away " +
		"queue it with `abcd mode queue \"<step>\" --act ruleset`. Do not send the refused change another way."
	githubSettingsUnread          = "facilitator.mode cannot be read, so the guard did not check whether this GitHub settings change is the person's."
	githubSettingsUnreadSuccessor = "Ask the person if it loosens a setting."
)

// What a shape of the rule does, said first in a refusal.
const (
	rulesetChange     = "This call deletes or rewrites a ruleset."
	protectionChange  = "This call sets, rewrites or removes a branch's protection."
	restrictionChange = "This call adds who may push to a protected branch."
	alertsChange      = "This call switches vulnerability alerts or automated security fixes off."
	repositoryChange  = "This call can change the repository's visibility or default branch, or switch a security feature off."
	renameChange      = "This call renames a branch, which may be the default branch."
	mutationChange    = "This GraphQL mutation rewrites or deletes a ruleset, or creates, rewrites or deletes a branch protection rule."
	repoEditChange    = "This `gh repo edit` changes the repository's visibility or default branch, or switches a security feature off."
	remoteApplyChange = "`ahoy remote apply --yes` writes the repository's settings on GitHub without asking."
)

// settingsMutations are the GraphQL mutations that rewrite or delete a ruleset,
// or create, rewrite or delete a branch protection rule.
var settingsMutations = []string{
	"updateRepositoryRuleset", "deleteRepositoryRuleset",
	"createBranchProtectionRule", "updateBranchProtectionRule", "deleteBranchProtectionRule",
}

// githubSettingsSignals are the rule's verdicts for the segments of one
// reading: a block while the mode is auto, a warning while it cannot be read,
// nothing while it is human. A registry with no mode handed in judges nothing.
func (r Registry) githubSettingsSignals(segs []segment) []payloadSignal {
	if r.merge == nil {
		return nil
	}
	var out []payloadSignal
	for _, s := range segs {
		for _, what := range githubSettingsChanges(s) {
			human, reading := r.merge.mode()
			sig := payloadSignal{id: githubSettingsEntryID, family: familyGitHubSettings}
			switch {
			case !human:
				sig.verdict = VerdictBlock
				sig.reason, sig.successor = what+" "+githubSettingsRefused, githubSettingsSuccessor
			case strings.HasPrefix(reading, ModeUnreadPrefix):
				sig.verdict = VerdictWarn
				sig.reason, sig.successor = githubSettingsUnread, githubSettingsUnreadSuccessor
			default:
				continue
			}
			if !containsSignal(out, sig) {
				out = append(out, sig)
			}
		}
	}
	return out
}

// githubSettingsChanges are the shapes of the rule segment s holds, each as
// what it does.
func githubSettingsChanges(s segment) []string {
	var out []string
	add := func(what string) {
		if what != "" && !containsString(out, what) {
			out = append(out, what)
		}
	}
	for _, a := range sitesNamed(s, "gh") {
		// gh api's value flags hold gh's own (-R, --repo), and a method
		// written before `api` takes its value as cobra gives it one.
		readings, _ := operandReadings(s.tokens[a.idx+1:], ghAPIValueFlags, 2)
		read := map[int]bool{}
		for _, idx := range readings {
			if len(idx) == 0 {
				continue
			}
			at := a.idx + 1 + idx[0]
			group, _, ok := forgeWord(s, at)
			if !ok {
				continue
			}
			switch group {
			case "api":
				if !read[at] {
					read[at] = true
					add(ghAPIChange(s, a.idx+1, at+1))
				}
			case "repo":
				if len(idx) < 2 {
					continue
				}
				at = a.idx + 1 + idx[1]
				if verb, _, ok := forgeWord(s, at); ok && verb == "edit" && !read[at] {
					read[at] = true
					add(ghRepoEdit(s, at+1))
				}
			}
		}
	}
	if confirmedRemoteApply(s) {
		add(remoteApplyChange)
	}
	return out
}

// wordText is word i as the program receives it where the line fixes that,
// else the token with its unfixed parts still marked, so a flag or a key the
// line spells is read whatever its value.
func wordText(s segment, i int) string {
	if w, _, ok := forgeWord(s, i); ok {
		return w
	}
	return s.tokens[i]
}

// ghCall is what a `gh api` call's flags say: each method they name, whether
// they give it a body, whether that body is --input's, and each field's
// key=value.
type ghCall struct {
	methods []string
	body    bool
	input   bool
	fields  []string
}

// readGhCall reads the flags among the words from `from` on. A value flag's
// word is its value and never read as a flag.
func readGhCall(s segment, from int) ghCall {
	var c ghCall
	for i := from; i < len(s.tokens); i++ {
		flag, value, joined := splitGhFlag(wordText(s, i))
		if !containsString(ghAPIValueFlags, flag) {
			continue
		}
		if !joined {
			if i++; i >= len(s.tokens) {
				break
			}
			value = wordText(s, i)
		}
		switch flag {
		case "-X", "--method":
			c.methods = append(c.methods, value)
		case "-f", "-F", "--field", "--raw-field":
			c.body = true
			c.fields = append(c.fields, value)
		case "--input":
			c.body, c.input = true, true
		}
	}
	return c
}

// splitGhFlag reads a word as a flag: its name, and the value joined to it
// (`--method=PUT`, `-XPUT`, `-X=PUT`), with joined false where the value is
// the next word, a cluster led by -i read as unclusteredFlag reads it. The
// name is "" for a word that is no flag.
func splitGhFlag(w string) (flag, value string, joined bool) {
	if strings.HasPrefix(w, "--") {
		return strings.Cut(w, "=")
	}
	if w = unclusteredFlag(w); len(w) < 2 || w[0] != '-' {
		return "", "", false
	}
	rest := w[1:]
	if len(rest) == 1 {
		return "-" + rest, "", false
	}
	return "-" + rest[:1], strings.TrimPrefix(rest[1:], "="), true
}

// may reports whether the call may use one of methods: one it names in any
// case, one it names in a word the line does not fix, or, where it names
// none, gh's default, POST with a body and GET without.
func (c ghCall) may(methods ...string) bool {
	named := c.methods
	if len(named) == 0 {
		named = []string{"GET"}
		if c.body {
			named = []string{"POST"}
		}
	}
	for _, n := range named {
		for _, m := range methods {
			if unfixed(n) || strings.EqualFold(n, m) {
				return true
			}
		}
	}
	return false
}

// loosensRepository reports whether a PATCH's fields on the repository itself
// change its visibility or default branch, or can turn a security_and_analysis
// feature off: any field under it set to disabled, to a value the line does not
// fix, or to one gh reads from a file.
func (c ghCall) loosensRepository() bool {
	for _, f := range c.fields {
		key, value, ok := strings.Cut(f, "=")
		if !ok {
			continue
		}
		switch {
		case key == "visibility", key == "private", key == "default_branch":
			return true
		case strings.HasPrefix(key, "security_and_analysis["):
			if strings.EqualFold(value, "disabled") || unfixed(value) || strings.HasPrefix(value, "@") {
				return true
			}
		}
	}
	return false
}

// ghAPIChange is what a `gh api` call whose flags start at flags and whose
// words after `api` start at from does to a setting, "" for nothing the rule
// reads.
func ghAPIChange(s segment, flags, from int) string {
	eps := apiEndpoints(s, from)
	if graphqlCall(s, eps) || unknownEndpoint(s, eps) {
		for i := from; i < len(s.tokens); i++ {
			w := wordText(s, i)
			for _, m := range settingsMutations {
				if strings.Contains(w, m) {
					return mutationChange
				}
			}
		}
	}
	call := readGhCall(s, flags)
	for _, i := range eps {
		for _, t := range settingsRoutes(wordText(s, i)) {
			if what := t.change(call); what != "" {
				return what
			}
		}
	}
	return ""
}

// settingsRoute is what follows the repository, or the organisation, in an
// endpoint word; repository says it was a repository. nameOrSub marks a
// reading that takes a fixed word after a variable for the repository's name
// (`repos/$R/issues`), which may as well be a resource below it.
type settingsRoute struct {
	rest       []string
	repository bool
	nameOrSub  bool
}

// namedByThePerson reports whether a repository's resource takes, as the
// word after it, a name the person chose: a file's path, a label.
func namedByThePerson(resource string) bool {
	return strings.EqualFold(resource, "contents") || strings.EqualFold(resource, "labels")
}

// settingsRoutes are the ways an endpoint word may be read. Each part the line
// does not fix is marked, and may stand for more than one segment: a variable
// holding `owner/repo`, or the whole of the start of an address. A word that
// is nothing but a variable is read as no route. A route is read from its
// start, so a file whose path merely holds `rulesets` or `branches` is none,
// also where a variable stands for the repository (namedByThePerson).
func settingsRoutes(word string) []settingsRoute {
	p := strings.ReplaceAll(word, unknownText, varText)
	p, _, _ = strings.Cut(p, "?")
	p, _, _ = strings.Cut(p, "#")
	if _, rest, ok := strings.Cut(p, "://"); ok {
		_, p, _ = strings.Cut(rest, "/")
	}
	parts := strings.FieldsFunc(p, func(r rune) bool { return r == '/' })
	var out []settingsRoute
	add := func(from int, repository bool) {
		if from <= len(parts) {
			out = append(out, settingsRoute{rest: parts[from:], repository: repository})
		}
	}
	open := func(i int) bool { return i < len(parts) && strings.Contains(parts[i], varText) }
	for i, part := range parts {
		switch strings.ToLower(part) {
		case "repos":
			// After a variable, `contents` or `labels` with a word behind it
			// is not read as the repository's name: that word is a file or a
			// label, not the start of a route.
			if !open(i+1) || len(parts) <= i+3 || !namedByThePerson(parts[i+2]) {
				add(i+3, true)
			}
			if open(i + 1) {
				if len(out) > 0 && !open(i+2) {
					out[len(out)-1].nameOrSub = true
				}
				add(i+2, true)
			}
			return out
		case "repositories":
			add(i+2, true)
			return out
		case "orgs", "enterprises":
			add(i+2, false)
			return out
		}
	}
	// No start is spelled: a variable may hold it (`$BASE/rulesets/1`).
	if len(parts) > 1 && open(0) {
		add(1, false)
	}
	return out
}

// change is what call does to the setting the route names, "" for nothing the
// rule reads.
func (t settingsRoute) change(call ghCall) string {
	rest := make([]string, len(t.rest))
	for i, part := range t.rest {
		rest[i] = strings.ToLower(part)
	}
	rewrites := call.may("DELETE", "PUT", "PATCH")
	switch {
	case len(rest) == 0:
		// A body from --input is not read, whatever typed it, so it counts as
		// one that loosens, like a field read from a file.
		// The repository's address takes POST as it takes PATCH. Where the word
		// read as its name may be a resource below it, only PATCH counts:
		// posting to one (`repos/$R/issues`) is everyday work.
		methods := []string{"PATCH", "POST"}
		if t.nameOrSub {
			methods = methods[:1]
		}
		if t.repository && call.may(methods...) && (call.input || call.loosensRepository()) {
			return repositoryChange
		}
	case len(rest) == 1 && (rest[0] == "vulnerability-alerts" || rest[0] == "automated-security-fixes"):
		if call.may("DELETE") {
			return alertsChange
		}
	case len(rest) > 1 && rest[0] == "rulesets":
		if rewrites {
			return rulesetChange
		}
	case len(rest) > 2 && rest[0] == "branches":
		// A branch's name may hold slashes, so the protection is looked for
		// after its first segment.
		for i := 2; i < len(rest); i++ {
			if rest[i] != "protection" {
				continue
			}
			if rewrites {
				return protectionChange
			}
			if i+1 < len(rest) && rest[i+1] == "restrictions" && call.may("POST") {
				return restrictionChange
			}
			return ""
		}
		if rest[len(rest)-1] == "rename" && call.may("POST") {
			return renameChange
		}
	}
	return ""
}

// ghRepoEdit is what a `gh repo edit` whose words start at from does to a
// setting, "" for nothing the rule reads. A boolean the line does not fix
// counts as off.
func ghRepoEdit(s segment, from int) string {
	for i := from; i < len(s.tokens); i++ {
		name, value, joined := strings.Cut(wordText(s, i), "=")
		switch name {
		case "--visibility", "--default-branch":
			return repoEditChange
		case "--enable-advanced-security", "--enable-secret-scanning", "--enable-secret-scanning-push-protection":
			on, err := strconv.ParseBool(value)
			if joined && (unfixed(value) || (err == nil && !on)) {
				return repoEditChange
			}
		}
	}
	return ""
}

// confirmedRemoteApply reports whether segment s hands a program, whatever its
// name, the words `ahoy remote apply` with --yes anywhere among them: abcd
// runs under many names, and the three words side by side are its own.
func confirmedRemoteApply(s segment) bool {
	sites := commandSites(s)
	if len(sites) == 0 {
		return false
	}
	var operands []string
	yes := false
	for i := sites[0].idx + 1; i < len(s.tokens); i++ {
		w := wordText(s, i)
		if strings.HasPrefix(w, "-") {
			yes = yes || boolFlagOn(w, "--yes")
			continue
		}
		operands = append(operands, w)
	}
	if !yes {
		return false
	}
	for i := 0; i+2 < len(operands); i++ {
		if operands[i] == "ahoy" && operands[i+1] == "remote" && operands[i+2] == "apply" {
			return true
		}
	}
	return false
}
