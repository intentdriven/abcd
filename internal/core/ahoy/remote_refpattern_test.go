package ahoy

import (
	"strings"
	"testing"
)

// TestRefCoveredReadsPatternsAsGitHubDoes: a ruleset's ref patterns are read
// as Ruby's File.fnmatch reads them under FNM_PATHNAME, and a pattern GitHub
// does not support never counts as protection, whichever side it is on.
func TestRefCoveredReadsPatternsAsGitHubDoes(t *testing.T) {
	const v1 = "refs/tags/v1.0.0"
	includes := []struct {
		pattern, ref string
		want         bool
	}{
		{"refs/tags/**/*", v1, true},
		{"refs/tags/**/*", "refs/tags/a/b", true},
		{"refs/tags/**", v1, true},
		{"refs/tags/**", "refs/tags/a/b", false},
		{"refs/**", v1, false},
		{"refs/**", "refs/tags/a/b", false},
		{"refs/**/*", v1, true},
		{"refs/**/*", "refs/tags/a/b", true},
		{"refs/tags/v*", v1, true},
		{"refs/tags/v*", "refs/tags/v1/0", false},
		{"**/v1.0.0", v1, true},
		{"**/v1.0.0", "v1.0.0", true},
		{"**/tags/**/v*", "refs/tags/a/b/v1", true},
		{"**/tags/**/v*", "refs/heads/a/v1", false},
		{"refs/tags**/**/*", "refs/tags-old/a/b", true},
		{"refs/tags/qa**/x", "refs/tags/qa1/x", true},
		{"refs/tags/qa**/x", "refs/tags/qa/x", true},
		{"refs/tags/qa**/x", "refs/tags/qa1/a/x", false},
		{"refs/tags/**/", v1, false},
		{"refs/tags/v?.0.0", v1, true},
		{"refs/tags/v?.0.0", "refs/tags/v10.0.0", false},
		{"refs/tags?v1.0.0", v1, false},
		{"refs/tags/v[0-9]*", v1, true},
		{"refs/tags/v[0-9].*", v1, true},
		{"refs/tags/v[2-9].*", v1, false},
		{"refs/tags/[uv]1.0.0", v1, true},
		{"refs/tags/v1[.-]0.0", v1, true},
		{"refs/tags/v1[-.]0.0", "refs/tags/v1-0.0", true},
		{"refs/tags[+-9]v1.0.0", v1, false},
		{"refs/tags/v[+-9].0.0", v1, true},
		{"refs/tags/v1.0.0", v1, true},
		{"refs/tags/v1.0.0", "refs/tags/v1x0x0", false},
		{"refs/tags/v1", v1, false},
		{"tags/v*", v1, false},
		{"refs/tags/" + strings.Repeat("*", 1014), v1, true},
		{"~ALL", v1, true},
	}
	for _, c := range includes {
		if got := refCovered([]string{c.pattern}, nil, c.ref); got != c.want {
			t.Errorf("include %q covers %q = %v, want %v", c.pattern, c.ref, got, c.want)
		}
		if got := refCovered([]string{"~ALL"}, []string{c.pattern}, c.ref); got == c.want {
			t.Errorf("exclude %q leaves %q covered = %v, want %v", c.pattern, c.ref, got, !c.want)
		}
	}

	for _, pattern := range []string{
		"refs/tags/[^a]*", "refs/tags/[!a]*", `refs/tags/\v1.0.0`, "refs/tags/{v,w}*",
		"refs/tags/v[1*", "refs/tags/v[]*", "refs/tags/v[9-0]*", "refs/heads/v[1/2]",
		`refs/tags/[\-w]1.0.0`, `refs/tags/[\]v]1.0.0`, "refs/tags/" + strings.Repeat("*", 1100),
	} {
		if refCovered([]string{pattern}, nil, v1) {
			t.Errorf("the unsupported include %.40q counts as covering %q", pattern, v1)
		}
		if refCovered([]string{"refs/tags/v*"}, []string{pattern}, v1) {
			t.Errorf("%q counts as covered though the unsupported exclude %.40q may leave it out", v1, pattern)
		}
		if !refCovered([]string{pattern, "refs/tags/v*"}, nil, v1) {
			t.Errorf("the unsupported include %.40q hides the one beside it", pattern)
		}
	}

	for _, exclude := range []string{"refs/tags/v1*", "refs/tags/**/*"} {
		if refCovered([]string{"refs/tags/*"}, []string{exclude}, v1) {
			t.Errorf("the exclude %q does not win over an include", exclude)
		}
	}
	if !refCovered([]string{"refs/tags/**/*"}, []string{"refs/tags/v2*"}, v1) {
		t.Error("an exclude of another tag leaves this one uncovered")
	}
	if refCovered(nil, nil, v1) {
		t.Error("no include covers a ref")
	}
}

// TestRefCoveredEndsOnAHostilePattern: the patterns come from the forge, so
// one that makes a backtracking matcher try every split still ends.
func TestRefCoveredEndsOnAHostilePattern(t *testing.T) {
	for _, c := range []struct{ pattern, ref string }{
		{"refs/tags/" + strings.Repeat("*a", 100) + "b", "refs/tags/" + strings.Repeat("a", 200)},
		{strings.Repeat("**/a/", 100) + "b", strings.Repeat("a/", 200) + "c"},
		{strings.Repeat("**/", 300) + "b", strings.Repeat("a/", 200) + "c"},
		{strings.Repeat("*", 1_000) + "b", strings.Repeat("a", 200)},
	} {
		if refCovered([]string{c.pattern}, nil, c.ref) {
			t.Errorf("%.20q... covers %.20q...", c.pattern, c.ref)
		}
	}
}

// TestRemoteAuditReadsATagRulesetsPatternsAsGitHubDoes: the audit reports the
// release tags protected by a ruleset on every tag at any depth, and not by
// one whose pattern stops a level above them.
func TestRemoteAuditReadsATagRulesetsPatternsAsGitHubDoes(t *testing.T) {
	for _, c := range []struct{ pattern, current, state string }{
		{"refs/tags/**/*", "protected", "ok"},
		{"refs/**", "unprotected", "differs"},
	} {
		t.Run(c.pattern, func(t *testing.T) {
			setupHermetic(t)
			routes := dessauRoutes()
			routes["GET repos/"+auditRepo+"/rulesets?targets=tag&includes_parents=true"] = ghRoute{Body: `[{"id":7,"name":"every tag","target":"tag","enforcement":"active"}]`}
			routes["GET repos/"+auditRepo+"/rulesets/7?includes_parents=true"] = ghRoute{Body: `{"conditions":{"ref_name":{"include":["` + c.pattern + `"],"exclude":[]}},
"rules":[{"type":"deletion"},{"type":"update"},{"type":"non_fast_forward"}]}`}
			ghRoutedFake(t, routes)

			res, err := RemoteRead(dessauRepo(t))
			if err != nil {
				t.Fatal(err)
			}
			f := findingsBySetting(t, res)["release_tags"]
			if f.Current != c.current || f.State != c.state {
				t.Errorf("release_tags is %q (%s), want %q (%s)", f.Current, f.State, c.current, c.state)
			}
		})
	}
}
