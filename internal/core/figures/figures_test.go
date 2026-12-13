package figures

import (
	"regexp"
	"strings"
	"testing"
)

var idShape = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// TestRegistryEntriesAreComplete: every entry has a dotted id held by no
// other entry, every word field filled, a reader named by package, and one
// of the two kinds; so a consumer never draws a figure it cannot explain.
func TestRegistryEntriesAreComplete(t *testing.T) {
	if len(registry) == 0 {
		t.Fatal("the registry is empty")
	}
	seen := map[string]bool{}
	for _, f := range registry {
		if !idShape.MatchString(f.ID) {
			t.Errorf("%q: the id is not dotted lower-case words", f.ID)
		}
		if seen[f.ID] {
			t.Errorf("%q: the id is held by two entries", f.ID)
		}
		seen[f.ID] = true
		for field, v := range map[string]string{"name": f.Name, "definition": f.Definition, "basis": f.Basis, "source": f.Source, "reader": f.Reader} {
			if strings.TrimSpace(v) == "" {
				t.Errorf("%q: the %s is empty", f.ID, field)
			}
		}
		if !strings.Contains(f.Reader, ".") {
			t.Errorf("%q: the reader %q is not package-qualified", f.ID, f.Reader)
		}
		if f.Kind != Stated && f.Kind != Derived {
			t.Errorf("%q: the kind %q is neither stated nor derived", f.ID, f.Kind)
		}
	}
	for _, id := range []string{CheckoutState, SessionModel, SessionContext, AccountUsageFive, AccountUsageSeven,
		LaunchesKeySpend, LaunchesEstimate, ReleaseNext, ReleaseBlockingFor} {
		if _, ok := Lookup(id); !ok {
			t.Errorf("the id constant %q names no entry", id)
		}
	}
}

// handleRe is what the plain words of an entry never hold, since a product
// thinker reads them: a record handle, a command, a flag, a path, a code
// name or a markup character.
var handleRe = regexp.MustCompile("(?i)\\b(iss|itd|spc|dcn|adr|cond|lch)-[0-9a-z]|\\babcd [a-z]|--[a-z]|[~/\\\\]|`|<|>|\\b[a-z]+\\.[A-Z][A-Za-z]+\\b|\\blanes?\\b")

// TestRegistryWordsCarryNoHandles: the name, definition, basis and source of
// every entry are plain words; the reader alone names code.
func TestRegistryWordsCarryNoHandles(t *testing.T) {
	for _, f := range registry {
		for field, v := range map[string]string{"name": f.Name, "definition": f.Definition, "basis": f.Basis, "source": f.Source} {
			if m := handleRe.FindString(v); m != "" {
				t.Errorf("%q: the %s carries %q: %s", f.ID, field, m, v)
			}
		}
	}
	// The check is armed: each shape it refuses is caught.
	for _, bad := range []string{"see iss-12", "run abcd launch", "the --dry-run", "~/x", "a/b", "`x`", "launch.ReadLatestPreview", "a lane"} {
		if !handleRe.MatchString(bad) {
			t.Errorf("the check passes %q", bad)
		}
	}
}

// TestLookupHandsBackACopy: an entry a caller looked up and changed changes
// no other caller's entry, and an id the registry does not hold is not found.
func TestLookupHandsBackACopy(t *testing.T) {
	f, ok := Lookup(ReleaseNext)
	if !ok {
		t.Fatal("release.next is not in the registry")
	}
	f.Name, f.Kind = "changed", Derived
	if again, _ := Lookup(ReleaseNext); again.Name == "changed" || again.Kind != Stated {
		t.Errorf("a caller's change reached the registry: %+v", again)
	}
	if _, ok := Lookup("no.such.figure"); ok {
		t.Error("an id the registry does not hold was found")
	}
}
