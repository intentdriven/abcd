package guard

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestStockActivateScriptsAreReadWhole: the activate script uv or virtualenv
// writes, as the tool wrote it, cannot change the shell's directory and sets
// PATH (sourcedTextCanCd); a copy edited to cd, to set CDPATH, to define an
// alias, to make pydoc a cd, or with a filled-in value that assigns, can. So
// can a copy whose folder differs between two places the tool writes it.
func TestStockActivateScriptsAreReadWhole(t *testing.T) {
	if got := len(stockMatchers()); got != len(stockTemplates) {
		t.Fatalf("%d of %d stock templates compiled", got, len(stockTemplates))
	}
	for _, name := range stockActivateFixtures {
		text := readStockActivate(t, name)
		if can, setsPath := sourcedTextCanCd(text); can || !setsPath {
			t.Errorf("%s: sourcedTextCanCd = %v, %v; want false, true", name, can, setsPath)
		}
		for how, tampered := range stockActivateTampered(text, abcdhome.Path("/h", "lab", "s", "lab-1")) {
			if tampered == text {
				t.Fatalf("%s %s: the edit changed nothing", name, how)
			}
			if can, _ := sourcedTextCanCd(tampered); !can {
				t.Errorf("%s edited (%s): sourcedTextCanCd = false; want true", name, how)
			}
		}
	}
	mixed := strings.Replace(readStockActivate(t, "virtualenv-21.17.5"), "VIRTUAL_ENV=/tmp/proj/.venv",
		"VIRTUAL_ENV=/tmp/other/.venv", 1)
	if stockActivate(mixed) {
		t.Error("stockActivate read a virtualenv script whose folder differs between its places as stock")
	}
}
