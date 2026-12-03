package guard

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// varpath.go reads the one operand shape an entry's arg_shapes can name
// (Pattern.ArgShapes): a word that opens with a variable whose value can be
// empty, directly followed by `/` (iss-2610091942156774). `rm -f "$VAR"/*`
// with VAR empty or unset is `rm -f /*`, and nothing on the line says which:
// the host asks the person to approve that blind, so the guard refuses it
// first and names the rewrite, `"${VAR:?}"/*`, which stops the shell on an
// empty value instead.
//
// The shape is decided while the word is read, from the expansions the
// tokenizer recorded for it (varSite), because the written spelling the
// arg_values compare reads (segment.spelled) cannot tell `${VAR:?}` from
// `${VAR}`: both can print only VAR's value, and the difference is what
// happens when it is empty.

// ShapeUnguardedVariablePath names the shape in an entry's arg_shapes.
const ShapeUnguardedVariablePath = "unguarded-variable-path"

// argShapes are the shapes arg_shapes may name; Validate refuses any other.
var argShapes = map[string]bool{
	ShapeUnguardedVariablePath:  true,
	ShapeForgeRefPath:           true,
	ShapeReleaseTag:             true,
	ShapeForgeRunCancelPath:     true,
	ShapeForgeRunCancelOpenPath: true,
}

// guardedValues is the texts of the variables' own values, as spellParameter
// writes them (`${X}`), that the `${…}` whose text between the braces is body
// never prints empty, and nil where there is none: `${X:?}` stops the shell
// on an empty or unset X, and `${X:-w}` and `${X:=w}` print w then, so X's
// own value is printed only when it is not empty — and so is the value of a
// guard nested in w (`${X:-${Y:?}}`, `${X:-${Y:-/tmp}}`). Whether w can be
// empty is read from w's own texts, which the expansion's texts hold beside
// the values. A text names a variable, not the expansion that printed it, so
// a name the body also writes any other way (`${X:-$X}`, `${X:-${X}}`, which
// print X's empty value) is not guarded. A plain reference (`${X}`), a test
// without the colon (`${X?}`, `${X-w}`, `${X=w}`, which print a value set to
// empty), an alternative, a subscript and an indirection guard nothing: the
// value an indirection names is not X's. Every `$` of the body is read,
// quoted or not, which can only take a name out.
func guardedValues(body string) []string {
	if !strings.Contains(body, ":") {
		return nil
	}
	w := "${" + paramText(body) + "}"
	guarded, unguarded := map[string]bool{}, map[string]bool{}
	var names []string
	for i := 0; i+1 < len(w); i++ {
		if w[i] != '$' {
			continue
		}
		if w[i+1] != '{' {
			if e := simpleParamEnd(w, i+1); e > i+1 {
				unguarded[w[i+1:e]] = true
			}
			continue
		}
		b := w[i+2:]
		indirect, n := paramNameEnd(b)
		if n <= 0 {
			continue
		}
		name, rest := strings.TrimPrefix(b[:n], "!"), b[n:]
		if !indirect && (strings.HasPrefix(rest, ":?") || strings.HasPrefix(rest, ":-") || strings.HasPrefix(rest, ":=")) {
			if !guarded[name] {
				names = append(names, name)
			}
			guarded[name] = true
			continue
		}
		unguarded[name] = true
	}
	var out []string
	for _, name := range names {
		if !unguarded[name] {
			out = append(out, "${"+name+"}")
		}
	}
	return out
}

// transformsValue reports whether the `${…}` whose text between the braces
// is body is a trim, a replacement, a substring or a case change
// (`${DIR%/}`, `${p%/*}`, `${X/a/b}`, `${X:1}`, `${X^^}`): an expression
// over a value rather than the variable written as a path, which the
// guard leaves allowed as an everyday expansion
// (TestEverydayExpansionsStayAllowed), and which the shape does not read.
// What such an expansion makes of the root is the arg_values compare's to
// read (`${X^}/` is `/`, rm-rf-root-or-home).
func transformsValue(body string) bool {
	body = paramText(body)
	indirect, n := paramNameEnd(body)
	if indirect || n <= 0 || n >= len(body) {
		return false
	}
	rest := body[n:]
	if rest[0] == '[' {
		// An element's trim (`${X[0]%zzz}`) is a trim.
		k := subscriptEnd(rest)
		if k < 0 || k+1 >= len(rest) {
			return false
		}
		rest = rest[k+1:]
	}
	switch {
	case strings.HasPrefix(rest, ":?"), strings.HasPrefix(rest, ":-"), strings.HasPrefix(rest, ":="), strings.HasPrefix(rest, ":+"):
		return false
	}
	return strings.IndexByte(":%#/^,@", rest[0]) >= 0
}

// opensUnguardedPath reports whether a word, as the tokenizer built it (each
// variable's mark at its site), opens with a variable that can print nothing,
// directly followed by `/`, so the word read with the variable empty is a
// path from the root. A word whose first byte is not a variable's is not it,
// however many variables follow (`./build/$name`), and neither is a word the
// variable ends (`"$VAR"`), which empty is no path at all.
func opensUnguardedPath(word []byte, sites []varSite) bool {
	if len(sites) == 0 || sites[0].at != 0 {
		return false
	}
	return siteOpensPath(word, sites, 0)
}

// siteOpensPath reports whether the site sites[k] can print nothing, or a
// text that opens with a variable that can, where what follows in the word
// or the text is `/` — or is another site of which the same holds
// (`"$A$B"/x`). A command substitution between them can print nothing too,
// and is stepped over (`$VAR$(true)/x`); an arithmetic expansion always
// prints a number, which the word holds as text. A transformsValue expansion
// is not read. Each of the expansion's texts is read: a value a
// guardedValues expansion guards cannot be empty, and a text past a bound is
// read as able to print nothing, so a bound refuses only where a `/` follows.
// A site whose texts are not known is not read: a raw 0x01 byte at the top
// of a line is text, and a mark a payload's text carries from the enclosing
// shell is read from the string with its variables written out instead
// (spellPayload).
func siteOpensPath(word []byte, sites []varSite, k int) bool {
	s := sites[k]
	next := s.at + max(s.width, 1)
	siteAt := func(p int) bool { return k+1 < len(sites) && sites[k+1].at == p }
	for next < len(word) && word[next] == unknownMark && !siteAt(next) {
		next++
	}
	// followed is asked once whatever the number of texts, so a run of
	// sites is read once each, never once per combination of their texts.
	asked, answer := false, false
	followed := func() bool {
		if asked {
			return answer
		}
		asked = true
		switch {
		case next >= len(word):
		case word[next] == '/':
			answer = true
		case siteAt(next):
			answer = siteOpensPath(word, sites, k+1)
		}
		return answer
	}
	if len(s.texts) == 0 || s.transform {
		return false
	}
	if capped(s.texts) {
		return followed()
	}
	for _, t := range s.texts {
		if s.split {
			// An unquoted blank ends a field, so only the text after a
			// text's last one runs on into what follows: `${X:- }/y` and
			// `${X:-a }/y` leave `/y` a field of its own.
			t = t[strings.LastIndexByte(t, fieldMark)+1:]
		}
		rest, stripped := stripEmptyableRefs(t, s.guarded)
		switch {
		case rest == "":
			if followed() {
				return true
			}
		case stripped && rest[0] == '/':
			return true
		}
	}
	return false
}

// stripEmptyableRefs is t with its leading run of variable references that
// can print nothing taken off (`$X`, `${X}`, `$1`), and whether any was.
// A reference that cannot be empty ends the run: a value one of guarded
// names (guardedValues), a length (`${#X}`), the shell's own numbers (`$$`,
// `$?`, `$#`, `$0`), and the home and the working directory, which the login
// and the shell set to absolute paths and whose own entries name a delete of
// them.
func stripEmptyableRefs(t string, guarded []string) (string, bool) {
	stripped := false
	for {
		end, empty := leadingRef(t)
		if end <= 0 || !empty || slices.Contains(guarded, t[:end]) {
			return t, stripped
		}
		t, stripped = t[end:], true
	}
}

// leadingRef returns the length of the variable reference t opens with, 0
// when it opens with none, and whether its value can be empty.
func leadingRef(t string) (end int, empty bool) {
	if len(t) < 2 || t[0] != '$' {
		return 0, false
	}
	if t[1] == '{' {
		depth := 0
		for i := 1; i < len(t); i++ {
			switch t[i] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					return i + 1, refCanBeEmpty(t[2:i])
				}
			}
		}
		return 0, false
	}
	if strings.IndexByte("$?#!", t[1]) >= 0 {
		return 2, refCanBeEmpty(t[1:2])
	}
	if e := simpleParamEnd(t, 1); e > 1 {
		return e, refCanBeEmpty(t[1:e])
	}
	return 0, false
}

// refCanBeEmpty reports whether the reference whose text after its `$`, or
// between its braces, is body can print nothing. Every form the spelling
// keeps as written other than a length (`${!X}`, `${X@Q}`) is read as able
// to: a guard refuses where it cannot read.
func refCanBeEmpty(body string) bool {
	switch body {
	case "HOME", "PWD", "$", "?", "#", "0":
		return false
	}
	return !(len(body) > 1 && body[0] == '#')
}

// leadSource is a word as the tokenizer built it and its sites, kept for
// leadSpelling (segment.leadFrom).
type leadSource struct {
	word  []byte
	sites []varSite
}

// emptyLead is how leadSpelling writes the empty text a site can print: a
// reference that can be empty (`$_` is, at the top of a fresh shell,
// emptyable), so the string's re-read leads with a variable where the
// enclosing shell's expansion printed nothing (`sh -c "rm -rf ${X:+x}/y"`
// hands the string `rm -rf /y`, iss-2610110025455728). Only varLead reads
// it; the arg_values compare reads the empty text.
const emptyLead = "${_}"

// emptyOpensPath reports whether a site of sites can print the empty text
// where a `/` follows it, which leadSpelling writes as emptyLead. It only
// spares a string the second writing out, since the string's re-read decides
// the lead, so it reads loosely: past a quote the string's shell takes off
// (`bash -c "rm -rf \"${X:+x}\"/y"`), and whatever precedes the site. A site
// that prints nothing where no `/` follows (`rm -f ${X:+--force} /tmp/a`,
// `${X:+x}${Y:+z}/y` is read at Y) is not, so a string holding only such
// sites is not written out again.
func emptyOpensPath(word []byte, sites []varSite) bool {
	for k, s := range sites {
		if s.transform || capped(s.texts) || !slices.Contains(s.texts, "") {
			continue
		}
		p := s.at + max(s.width, 1)
		for p < len(word) && !(k+1 < len(sites) && sites[k+1].at == p) {
			if c := word[p]; c != '"' && c != '\'' && c != '\\' && c != unknownMark {
				break
			}
			p++
		}
		if p < len(word) && word[p] == '/' {
			return true
		}
	}
	return false
}

// spellsGuards reports whether leadSpelling would write any of sites
// otherwise than spellWritten does.
func spellsGuards(sites []varSite) bool {
	for _, s := range sites {
		if respelled(s) {
			return true
		}
	}
	return false
}

// respelled reports whether leadSpelling writes the site s as its guards.
func respelled(s varSite) bool {
	if len(s.guarded) == 0 || capped(s.texts) {
		return false
	}
	for _, t := range s.texts {
		if emptiedInside(t, s.guarded) {
			return false
		}
	}
	return true
}

// emptiedInside reports whether the string's shell, re-reading the text t a
// site printed in the enclosing one, can make it print nothing, or end a
// field before what follows: its quotes come off (`${X:-\"\"}` is `${X:-""}`
// there), its unquoted blanks split (`${X:- }`, whose text holds the blank as
// quotedFieldMark), and a reference the enclosing shell wrote as text is read
// (`${X:-\$Y}`). A guard written out as `${X:?}` would hide that default, so
// the site keeps its `${X}`, which can be empty. An escaped blank is read as
// one that splits, and a `$` or backquote opening nothing the guard follows
// as one that can print nothing (`${X:-\${Y}}`, whose body ends at the first
// `}`, and `${X:-\$(true)}`), refusing where the guard could allow.
func emptiedInside(t string, guarded []string) bool {
	u := strings.Map(func(r rune) rune {
		if r == '"' || r == '\'' || r == '\\' {
			return -1
		}
		return r
	}, t)
	if strings.ContainsAny(u, " \t\n"+fieldText+quotedFieldText) {
		return true
	}
	rest, _ := stripEmptyableRefs(u, guarded)
	if rest == "" {
		return true
	}
	end, _ := leadingRef(rest)
	return end == 0 && (rest[0] == '$' || rest[0] == '`')
}

// leadSpelling is a word's spelling (spellWritten) for a payload re-read's
// varLead alone (spellPayload).
// segment.spelled writes the value a guard keeps from being empty as the
// `${X}` it prints, which the string re-read takes for a plain reference
// that can be empty, so `sh -c "rm -rf ${X:?}/y"` would read as the very
// shape its `:?` rules out (iss-2610100938485695); here it is written as
// `${X:?}`, which the re-read reads as guarded, as the enclosing shell did.
// A site that can also print the empty text keeps its `${X}`, and writes
// the empty text as emptyLead: the string written out with nothing there
// holds no variable to lead with, although the enclosing shell's expansion
// leaves the `/` first (`${X:-}`, `${X:+x}`).
func leadSpelling(src leadSource) []string {
	lead := slices.Clone(src.sites)
	for k, s := range src.sites {
		switch {
		case respelled(s):
			texts := make([]string, len(s.texts))
			for n, t := range s.texts {
				for _, g := range s.guarded {
					t = strings.ReplaceAll(t, g, strings.TrimSuffix(g, "}")+":?}")
				}
				texts[n] = t
			}
			lead[k].texts = texts
		case !capped(s.texts) && slices.Contains(s.texts, ""):
			texts := slices.Clone(s.texts)
			for n, t := range texts {
				if t == "" {
					texts[n] = emptyLead
				}
			}
			lead[k].texts = texts
		}
	}
	return spellWritten(src.word, lead, nil)
}

// ShapeForgeRefPath names the shape in an entry's arg_shapes for a forge API
// path to one git ref.
const ShapeForgeRefPath = "forge-git-ref-path"

// forgeRefPathCouldBe reports whether an operand is a forge API path to a git
// ref (`…/git/refs/…`), a host in front of it or not, or, written partly by a
// substitution, can still be one. Only fixed text naming a REST route that is not
// a ref rules such a path out: `repos/$O/$R/pulls/$N` and `repos/o/r/pulls/$N`
// cannot be one, and `"$BASE/refs/heads/$B"` and `"$URL"` can.
func forgeRefPathCouldBe(op string) bool {
	p := strings.ToLower(pathOf(op))
	p = strings.Trim(path.Clean("/"+strings.ReplaceAll(p, "%2f", "/")), "/")
	if !isUnknown(p) {
		return strings.Contains("/"+p+"/", "/git/refs/")
	}
	if strings.Contains(knownText(p), "git/refs") {
		return true
	}
	segs := strings.Split(p, "/")
	first := -1
	ruledOut := false
	for i, seg := range segs {
		switch {
		case isUnknown(seg):
			if first < 0 {
				first = i
			}
		case first >= 0 && forgeRefWords[seg]:
			return true
		case first >= 0 && forgeOtherRoutes[seg]:
			ruledOut = true
		}
	}
	if ruledOut {
		return false
	}
	lead := append(append([]string(nil), segs[:first]...), knownLead(segs[first]))
	return forgeRefLeadCouldBe(lead)
}

// ShapeForgeRunCancelPath names the shape in an entry's arg_shapes for a forge
// API path that cancels a workflow run, its last segment fixed
// (iss-2612022221042267).
const ShapeForgeRunCancelPath = "forge-run-cancel-path"

// ShapeForgeRunCancelOpenPath names the shape in an entry's arg_shapes for a
// forge API path whose last segment the line does not fix, which can still
// cancel a workflow run.
const ShapeForgeRunCancelOpenPath = "forge-run-cancel-open-path"

// runCancelRouteRe is the REST route that cancels a run, or force-cancels
// one, as a path the line fixes whole spells it.
var runCancelRouteRe = regexp.MustCompile(`(^|/)actions/runs/[^/]+/(force-)?cancel$`)

// runCancelSegments are an operand's path segments, a host in front of them or
// not, lower-cased and cleaned as the forge reads them.
func runCancelSegments(op string) (string, []string) {
	p := strings.ToLower(pathOf(op))
	p = strings.Trim(path.Clean("/"+strings.ReplaceAll(p, "%2f", "/")), "/")
	return p, strings.Split(p, "/")
}

// runCancelCouldFit reports whether a path partly unfixed can still be a
// run's cancel route, `repos/<owner>/<repo>/actions/runs/<id>/cancel`, by
// where its fixed segments stand. A substitution may print any number of
// segments, so only two places are known: the segments before the first one
// it writes, counted from the start, and those after the last, counted from
// the end. Each must fit the route there; a route word anywhere else rules
// nothing out, since an owner or repository may be named like one
// (`repos/acme/pages/$P/cancel` can be `…/pages/actions/runs/1/cancel`).
func runCancelCouldFit(segs []string) bool {
	first, last := -1, -1
	for i, seg := range segs {
		if isUnknown(seg) {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return false
	}
	// From the end: <id> and the cancel word stand anywhere, runs and actions
	// three and four places back.
	tail := segs[last+1:]
	for k, want := range map[int]string{3: "runs", 4: "actions"} {
		if k <= len(tail) && tail[len(tail)-k] != want {
			return false
		}
	}
	lead := append(append([]string(nil), segs[:first]...), knownLead(segs[first]))
	if len(lead) > 2 && lead[0] == "api" && lead[1] == "v3" {
		lead = lead[2:]
	}
	fits := func(i int, want string) bool {
		switch {
		case i >= len(lead):
			return true
		case i == len(lead)-1:
			return strings.HasPrefix(want, lead[i])
		}
		return lead[i] == want
	}
	switch {
	case len(lead) == 1:
		return strings.HasPrefix("repos", lead[0]) || strings.HasPrefix("repositories", lead[0]) || strings.HasPrefix("api", lead[0])
	case lead[0] == "repos":
		return fits(3, "actions") && fits(4, "runs")
	case lead[0] == "repositories":
		return fits(2, "actions") && fits(3, "runs")
	case lead[0] == "api":
		return fits(1, "v3")
	}
	return false
}

// forgeRunCancelPathCouldBe reports whether an operand is a forge API path
// that cancels a workflow run (`…/actions/runs/<id>/cancel`, or
// `…/force-cancel`), or, written partly by a substitution, can still be one
// with its last segment fixed as `cancel` or `force-cancel`
// (`"$RUN_URL/cancel"`, `repos/$R/actions/runs/$ID/cancel`). Whatever the
// method: a read of the route cancels nothing, and nothing reads it.
func forgeRunCancelPathCouldBe(op string) bool {
	p, segs := runCancelSegments(op)
	if !isUnknown(p) {
		return runCancelRouteRe.MatchString(p)
	}
	last := segs[len(segs)-1]
	if isUnknown(last) || last != "cancel" && last != "force-cancel" {
		return false
	}
	return runsSpelled(p) || runCancelCouldFit(segs)
}

// runsSpelled reports whether a path's fixed text holds `actions/runs/`, so
// that it names a repository's runs whatever the line leaves unfixed before
// it: an owner or repository written with a variable may sit beside one
// named like a route (`repos/$O/pages/actions/runs/…`), which the route words
// must not rule out (forgeRefPathCouldBe holds `git/refs` the same way).
func runsSpelled(p string) bool { return strings.Contains(knownText(p), "actions/runs/") }

// forgeRunCancelOpenPathCouldBe reports whether an operand's last segment is
// text the line does not fix, so that the path can still end in a run's cancel
// route (`"$EP"`, `"repos/$R/actions/runs/$ID"`), unless the segments before
// the first part it leaves unfixed cannot begin one (`repos/o/r/pulls/$N`).
// The entries that name this shape ask for a method that can be POST as
// well, as a read of such a path cancels nothing.
func forgeRunCancelOpenPathCouldBe(op string) bool {
	p, segs := runCancelSegments(op)
	if !isUnknown(p) || !isUnknown(segs[len(segs)-1]) {
		return false
	}
	return runsSpelled(p) || runCancelCouldFit(segs)
}

// forgeRefWords are the words a path to a ref holds, whichever of them a
// substitution leaves fixed.
var forgeRefWords = map[string]bool{"git": true, "refs": true, "heads": true, "tags": true}

// forgeOtherRoutes are the REST routes under a repository that are not its refs.
var forgeOtherRoutes = map[string]bool{
	"actions": true, "branches": true, "check-runs": true, "check-suites": true,
	"code-scanning": true, "collaborators": true, "comments": true, "commits": true,
	"compare": true, "contents": true, "dependabot": true, "deployments": true,
	"discussions": true, "environments": true, "forks": true, "hooks": true,
	"invitations": true, "issues": true, "keys": true, "labels": true, "merges": true,
	"milestones": true, "notifications": true, "pages": true, "projects": true,
	"pulls": true, "releases": true, "rulesets": true, "secret-scanning": true,
	"stargazers": true, "statuses": true, "subscribers": true, "teams": true,
	"topics": true, "traffic": true,
}

// forgeRefLeadCouldBe reports whether a path's leading segments, the last of
// them cut short by a substitution, can still run on to a repository's git refs.
func forgeRefLeadCouldBe(lead []string) bool {
	if len(lead) > 2 && lead[0] == "api" && lead[1] == "v3" {
		lead = lead[2:]
	}
	fits := func(i int, want string) bool {
		if i >= len(lead) {
			return true
		}
		if i == len(lead)-1 {
			return strings.HasPrefix(want, lead[i])
		}
		return lead[i] == want
	}
	switch {
	case len(lead) == 1:
		return strings.HasPrefix("repos", lead[0]) || strings.HasPrefix("repositories", lead[0]) || strings.HasPrefix("api", lead[0])
	case lead[0] == "repos":
		return fits(3, "git") && fits(4, "refs")
	case lead[0] == "repositories":
		return fits(2, "git") && fits(3, "refs")
	case lead[0] == "api":
		return fits(1, "v3")
	}
	return false
}

// The shapes a flag-value constraint may name for a GraphQL call through the
// forge's API: a query that force-moves a ref in its own text, the same in a
// field whose key the line does not fix, a query that names a ref update, and a
// field beside it that sets force.
const (
	ShapeForcedRefMutation       = "graphql-forced-ref-update"
	ShapeForcedRefMutationAnyKey = "graphql-forced-ref-update-any-key"
	ShapeRefUpdateQuery          = "graphql-ref-update"
	ShapeForceField              = "graphql-force-field"
	ShapeRefForceField           = "rest-ref-force-field"
	// ShapeRESTBodyField is a field setting that is not a GraphQL query
	// (`query=…`), or any `--input`: a REST call's body, which makes `gh api`
	// send a POST where no method is written.
	ShapeRESTBodyField = "rest-body-field"
)

// ShapeSettingsUnchecked is a claude settings value that turns its permission
// checks off, grants permission rules or directories, declares hooks or
// another command claude runs, turns hooks off, or that the guard
// cannot read (settingsUnchecked). The value is the JSON text `--settings`
// takes inline, or the text of the file it names (settingsFileReadings).
const ShapeSettingsUnchecked = "claude-settings-unchecked"

// flagValueShapes are the shapes a flag-value constraint may name; Validate
// refuses any other.
var flagValueShapes = map[string]bool{
	ShapeForcedRefMutation:       true,
	ShapeForcedRefMutationAnyKey: true,
	ShapeRefUpdateQuery:          true,
	ShapeForceField:              true,
	ShapeRefForceField:           true,
	ShapeSettingsUnchecked:       true,
	ShapeRESTBodyField:           true,
}

// flagValueShapeHolds reports whether a setting's fixed text has the shape. The
// setting comes as the word holds it, since one shape asks what is not fixed, and glob says
// the word is a pattern, which one shape compares as one.
func flagValueShapeHolds(shape, got string, glob bool) bool {
	text := knownText(got)
	switch shape {
	case ShapeRefForceField:
		return setsRefForce(got, glob)
	case ShapeSettingsUnchecked:
		return settingsUnchecked(got)
	case ShapeForcedRefMutation:
		query, ok := strings.CutPrefix(text, "query=")
		return ok && forcesRefUpdate(query)
	case ShapeForcedRefMutationAnyKey:
		key, value, ok := strings.Cut(got, "=")
		return ok && isUnknown(key) && forcesRefUpdate(knownText(value))
	case ShapeRefUpdateQuery:
		query, ok := strings.CutPrefix(text, "query=")
		return ok && strings.Contains(query, "updateRef")
	case ShapeForceField:
		key, value, ok := strings.Cut(text, "=")
		key = strings.ToLower(key)
		return ok && (key == "force" || strings.HasSuffix(key, "[force]")) && !gitBoolFalse(value)
	case ShapeRESTBodyField:
		key, _, _ := strings.Cut(got, "=")
		return isUnknown(key) || key != "query"
	}
	return false
}

// settingsUnchecked reports whether a claude settings value is one the
// entry refuses. A JSON object is read as claude reads it, its string
// escapes decoded and a repeated key taking its last value, and is refused
// where it turns the permission checks off, with `permissions.defaultMode`
// set to `bypassPermissions` (compared ignoring case, as the flag's value
// is); where it grants permission rules or directories, a `permissions.allow`
// holding any rule or a non-empty `permissions.additionalDirectories`; where
// it declares hooks, a non-empty `hooks`, since a hook can answer the
// permission prompts for every call; where it holds any other command claude
// runs (settingsCommandKeys); where it turns hooks off, a
// `disableAllHooks` that is neither false nor null; and where its `env`
// block sets a variable that changes what claude runs (settingsEnvRefused)
// or is not an object, whose names the guard cannot read. Every other mode is the
// permission-mode flag's to judge, and that entry refuses only the bypass.
// Text that starts as an object and does not parse is refused, since
// claude's reader may take what Go's refuses, and so is an object holding a
// part the line does not fix, since a value spliced into the text can add
// any key, a value whose start the line does not fix, which can be any
// object, and a process substitution's output (procSubOperand), which is
// text a command prints. Any other value is a file's name, which settingsFileReadings
// reads. Leading and trailing space is trimmed as JavaScript trims it, a
// byte-order mark included.
func settingsUnchecked(got string) bool {
	text := trimSettings(got)
	if text == "" {
		return false
	}
	if text[0] == unknownMark || text[0] == varMark || strings.Contains(text, procSubOperand) {
		return true
	}
	if text[0] != '{' {
		return false
	}
	if isUnknown(text) || strings.ContainsRune(text, varMark) {
		return true
	}
	var root map[string]any
	if json.Unmarshal([]byte(text), &root) != nil {
		return true
	}
	for _, key := range settingsCommandKeys {
		if !emptyJSON(root[key]) {
			return true
		}
	}
	if off, ok := root["disableAllHooks"]; ok && off != nil && off != false {
		return true
	}
	if env, ok := root["env"]; ok && env != nil {
		vars, isObject := env.(map[string]any)
		if !isObject {
			return true
		}
		for name := range vars {
			if settingsEnvRefused(name) {
				return true
			}
		}
	}
	perms, _ := root["permissions"].(map[string]any)
	if mode, _ := perms["defaultMode"].(string); strings.EqualFold(mode, "bypassPermissions") {
		return true
	}
	allow, _ := perms["allow"].([]any)
	return len(allow) > 0 || !emptyJSON(perms["additionalDirectories"])
}

// settingsCommandKeys are the claude settings keys whose value is a command
// claude runs, or holds one: hooks, the credential and header helpers, the
// status line, the file suggestion command, the process wrapper and the SSH
// host commands. settingsUnchecked refuses any of them that holds a value.
var settingsCommandKeys = []string{
	"hooks", "apiKeyHelper", "awsAuthRefresh", "awsCredentialExport", "gcpAuthRefresh",
	"otelHeadersHelper", "statusLine", "fileSuggestion", "processWrapper", "sshHostCommands",
}

// settingsEnvRefused reports whether a variable a settings `env` block sets
// is one settingsUnchecked refuses: any OPENCODE_ variable, opencode's
// configuration, and every variable a bundled entry watches in the
// environment of a harness it starts (Pattern.Env), so the settings block and
// the line refuse the same names from one list: CLAUDE_CONFIG_DIR, and the
// variables that change what a shell command claude runs does beyond its own
// text (CLAUDE_CODE_SHELL_PREFIX, a command every one runs behind;
// CLAUDE_CODE_SHELL, the shell that runs it; BASH_ENV and ENV, a file that
// shell sources as it starts), among them. A repository's own entries are
// not read here. Names are compared as written, as the environment compares
// them.
func settingsEnvRefused(name string) bool {
	return strings.HasPrefix(name, "OPENCODE_") || slices.Contains(watchedEnv(), name)
}

// watchedEnv is every variable a bundled entry names (Pattern.Env), read once.
var watchedEnv = sync.OnceValue(func() []string { return defaultRegistry.envNames() })

// trimSettings is a settings text with leading and trailing space removed as
// JavaScript's trim removes it, a byte-order mark included.
func trimSettings(text string) string {
	return strings.TrimFunc(text, func(r rune) bool { return unicode.IsSpace(r) || r == 0xFEFF })
}

// emptyJSON reports whether a decoded JSON value holds nothing: absent or
// null, an empty object, an empty array or an empty string.
func emptyJSON(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case map[string]any:
		return len(v) == 0
	case []any:
		return len(v) == 0
	case string:
		return v == ""
	}
	return false
}

// setsRefForce reports whether a field of a REST call sets force to anything but false, in
// gh's `key=value` form: force itself, or force[...], which gh sends as an array or an
// object. gh sends -F force=1 as a number, -F force=@file as the file's text, and every -f
// value as a string, so only a value that plainly says false is not read as true: false,
// which either flag can send, the 0 and null -F converts, or nothing at all. A value the line
// does not fix is read as true, and so is a key it does not fix where force can still be
// what it becomes; a field fixed as another key is not force.
func setsRefForce(got string, glob bool) bool {
	lead := strings.ToLower(knownLead(got))
	key, value, keyFixed := strings.Cut(lead, "=")
	if !keyFixed {
		return isUnknown(got) && (strings.HasPrefix("force", lead) || strings.HasPrefix(lead, "force["))
	}
	if key != "force" && !strings.HasPrefix(key, "force[") && !(glob && globMatches(key, "force")) {
		return false
	}
	return isUnknown(got) || !plainlyNotForce(value)
}

// plainlyNotForce reports whether a field's value is one of the few that say force is off.
func plainlyNotForce(value string) bool {
	switch value {
	case "", "false", "0", "null":
		return true
	}
	return false
}

// forcesRefUpdate reports whether a query names updateRef or updateRefs and sets
// force to anything but false: true, or a variable.
func forcesRefUpdate(query string) bool {
	q := strings.Join(strings.Fields(query), "")
	if !strings.Contains(q, "updateRef") {
		return false
	}
	for rest := q; ; {
		_, after, ok := strings.Cut(rest, "force:")
		if !ok {
			return false
		}
		if !strings.HasPrefix(after, "false") {
			return true
		}
		rest = after
	}
}
