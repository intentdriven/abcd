package sessionname

import "testing"

// TestBareTitleLeavesOnlyTheName is the title's version suffix
// (dcn-2612041812481804): display only, so every comparison of names reads
// the title without it, and a title the person wrote keeps all its words.
func TestBareTitleLeavesOnlyTheName(t *testing.T) {
	for in, want := range map[string]string{
		"Alice (v0.18.1)":           "Alice",
		"Alice (v0.17.1, outdated)": "Alice",
		"Alice (dev 4360bef39482)":  "Alice",
		"Alice (dev)":               "Alice",
		"Alice":                     "Alice",
		"":                          "",
		"Fix the parser (v2 plan)":  "Fix the parser (v2 plan)",
		"Alice (v0.18.1) notes":     "Alice (v0.18.1) notes",
	} {
		if got := BareTitle(in); got != want {
			t.Errorf("BareTitle(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Titled("Alice", " (v0.18.1)"); got != "Alice (v0.18.1)" {
		t.Fatalf("Titled = %q", got)
	}
	if got := Titled("", " (v0.18.1)"); got != "" {
		t.Fatalf("Titled of no name = %q, want none", got)
	}
}
