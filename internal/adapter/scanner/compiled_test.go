package scanner

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// compiledProbeSet is the bundled set plus one repository-shaped pattern whose
// token is unique to the caller, so no other test has built its expressions.
func compiledProbeSet(token string) []Pattern {
	return append(DefaultPatterns(), Pattern{
		Name: "custom_" + token, Kind: "custom", Severity: SeverityHardFail,
		Re: regexp.MustCompile(`\b` + token + `[0-9]{8}`),
	})
}

func compiledProbeIdentity(user string) Identity {
	return Identity{
		HomePath: "/home/" + user, HomeUser: user,
		GitUserName: user + " Example", GitUserEmail: user + "@example.org",
		GitRemoteUsername: user + "-gh",
	}
}

// compiledProbeToken is assembled here so no token shape sits in the source.
func compiledProbeToken() string { return "ghp_" + strings.Repeat("a1B2", 9) }

// findingKeys is what a finding reports, without its functions.
func findingKeys(fs []Finding) []string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = fmt.Sprintf("%s %s %d:%d %q %q %q", f.Kind, f.Severity, f.Line, f.Column, f.Matched, f.Snippet, f.Suggested)
	}
	return out
}

// TestScanBuildsItsSearchPatternsOnce counts compiles, not time: a later scan
// of the same pattern set builds nothing.
func TestScanBuildsItsSearchPatternsOnce(t *testing.T) {
	patterns := compiledProbeSet("ONCE")
	text := "ONCE12345678ONCE12345678 and " + compiledProbeToken()
	// From nothing held, whatever ran before, a repeat of this test included.
	forgetCompiled()

	before := regexpBuilds.Load()
	first := ScanText(text, Identity{}, patterns, nil, "f")
	if regexpBuilds.Load() == before {
		t.Fatal("the first scan of an unseen pattern set counted no compile")
	}
	before = regexpBuilds.Load()
	for i := range 3 {
		ScanText(fmt.Sprintf("field %d", i), Identity{}, patterns, nil, "f")
	}
	again := ScanText(text, Identity{}, patterns, nil, "f")
	if n := regexpBuilds.Load() - before; n != 0 {
		t.Errorf("scans of an already-built pattern set compiled %d more expressions, want 0", n)
	}
	if !reflect.DeepEqual(findingKeys(first), findingKeys(again)) {
		t.Errorf("findings differ between the building scan and a later one:\n%v\n%v", findingKeys(first), findingKeys(again))
	}

	// A caller asking for the bundled set again builds nothing either: it is
	// handed the same regexps, in a slice of its own.
	one, two := DefaultPatterns(), DefaultPatterns()
	for i := range one {
		if one[i].Re != two[i].Re {
			t.Fatalf("DefaultPatterns compiled %s again", one[i].Name)
		}
	}
	one[0].Severity = SeverityWarn
	if DefaultPatterns()[0].Severity == SeverityWarn {
		t.Error("a caller's change to its set reached the next caller's")
	}
}

// TestChangedPatternsNeverUseTheOldBuild: what was built for one set must
// never answer for another.
func TestChangedPatternsNeverUseTheOldBuild(t *testing.T) {
	patterns := compiledProbeSet("BEFORE")
	last := len(patterns) - 1
	// Two tokens with nothing between them: the second is found only through
	// the probes and junction generators built from the set.
	text := "BEFORE12345678BEFORE12345678 AFTER12345678AFTER12345678"
	custom := func() (out []string) {
		for _, f := range ScanText(text, Identity{}, patterns, nil, "f") {
			if f.Kind == "custom" {
				out = append(out, f.Matched)
			}
		}
		return out
	}
	if got, want := custom(), []string{"BEFORE12345678", "BEFORE12345678"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("first set matched %v, want %v", got, want)
	}
	patterns[last].Re = regexp.MustCompile(`\bAFTER[0-9]{8}`)
	if got, want := custom(), []string{"AFTER12345678", "AFTER12345678"}; !reflect.DeepEqual(got, want) {
		t.Errorf("changed set matched %v, want %v", got, want)
	}
}

// TestEachIdentityMatchesOnlyItsOwnValues: patterns are reused across callers,
// so nothing built for one identity may answer for another, or for one that
// changed back.
func TestEachIdentityMatchesOnlyItsOwnValues(t *testing.T) {
	patterns := DefaultPatterns()
	var parts []string
	for _, user := range []string{"firstwren", "secondwren"} {
		id := compiledProbeIdentity(user)
		parts = append(parts, id.GitUserEmail, id.GitUserName, id.HomePath+"/notes")
	}
	text := strings.Join(parts, " , ")
	for _, user := range []string{"firstwren", "secondwren", "firstwren"} {
		id := compiledProbeIdentity(user)
		got := map[string]string{}
		for _, f := range ScanText(text, id, patterns, nil, "f") {
			switch f.Kind {
			case kindRealEmail, kindRealName, kindHomeSelf:
				got[f.Kind] += "[" + f.Matched + "]"
			}
		}
		want := map[string]string{
			kindRealEmail: "[" + id.GitUserEmail + "]",
			kindRealName:  "[" + id.GitUserName + "]",
			kindHomeSelf:  "[" + id.HomePath + "]",
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("identity %s matched %v, want %v", user, got, want)
		}
	}
}

// TestConcurrentScansShareOneBuild: eight scans at once, from nothing held,
// compile what one scan does. The race detector reads this too.
func TestConcurrentScansShareOneBuild(t *testing.T) {
	patterns := compiledProbeSet("TOGETHER")
	text := "TOGETHER12345678TOGETHER12345678"
	forgetCompiled()
	before := regexpBuilds.Load()
	alone := findingKeys(ScanText(text, Identity{}, patterns, nil, "f"))
	one := regexpBuilds.Load() - before
	if one == 0 {
		t.Fatal("a scan from nothing held counted no compile")
	}

	var wg sync.WaitGroup
	got := make([][]string, 8)
	forgetCompiled()
	before = regexpBuilds.Load()
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = findingKeys(ScanText(text, Identity{}, patterns, nil, "f"))
		}()
	}
	wg.Wait()
	if n := regexpBuilds.Load() - before; n != one {
		t.Errorf("eight concurrent scans compiled %d expressions, want the %d one scan compiles", n, one)
	}
	for _, g := range got {
		if !reflect.DeepEqual(g, alone) {
			t.Errorf("a concurrent scan disagrees with a lone one:\n%v\n%v", alone, g)
		}
	}
}

// forgetCompiled empties what is kept, so the next scan builds from nothing.
func forgetCompiled() {
	compiled.Lock()
	defer compiled.Unlock()
	clear(compiled.byExpr)
	compiled.recent.Init()
}

// TestReusedBuildFindsWhatAFreshOneFinds covers the set whose joined junction
// pattern does not compile: the failure is kept too, and the fallback answers
// the same.
func TestReusedBuildFindsWhatAFreshOneFinds(t *testing.T) {
	// Two tokens abutting, an address, and a token glued behind a word.
	text := compiledProbeToken() + "AKIA" + strings.Repeat("Q", 16) + " " +
		"KEPT12345678KEPT12345678 10.1.2.3 x_" + compiledProbeToken()
	for name, expr := range map[string]string{
		"joined":   `\bKEPT[0-9]{8}`,
		"unjoined": `\b+KEPT[0-9]{8}`,
	} {
		t.Run(name, func(t *testing.T) {
			patterns := append(DefaultPatterns(), Pattern{
				Name: "custom_kept", Kind: "custom", Severity: SeverityHardFail,
				Re: regexp.MustCompile(expr),
			})
			forgetCompiled()
			fresh := findingKeys(ScanText(text, Identity{}, patterns, nil, "f"))
			before := regexpBuilds.Load()
			reused := findingKeys(ScanText(text, Identity{}, patterns, nil, "f"))
			if n := regexpBuilds.Load() - before; n != 0 {
				t.Errorf("the second scan compiled %d expressions, want 0", n)
			}
			if len(fresh) == 0 || !reflect.DeepEqual(fresh, reused) {
				t.Errorf("a reused build answers differently:\n%v\n%v", fresh, reused)
			}
		})
	}
}

// TestCompiledRegexpsAreBounded: what is kept does not grow with the number of
// expressions seen.
func TestCompiledRegexpsAreBounded(t *testing.T) {
	forgetCompiled()
	defer forgetCompiled()
	for i := range maxCompiledRegexps + 50 {
		if _, err := compileRegexp(fmt.Sprintf("bounded-%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	compiled.Lock()
	defer compiled.Unlock()
	if len(compiled.byExpr) != maxCompiledRegexps || compiled.recent.Len() != maxCompiledRegexps {
		t.Errorf("held %d and %d entries, want %d", len(compiled.byExpr), compiled.recent.Len(), maxCompiledRegexps)
	}
}
