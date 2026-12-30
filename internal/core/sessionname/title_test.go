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
}

// TestTitledPutsTheRepositoryInFront: a title with no version names no
// repository, since it could not be told from one the person gave.
func TestTitledPutsTheRepositoryInFront(t *testing.T) {
	for _, c := range []struct{ repository, name, suffix, want string }{
		{"abcd", "Alice", " (v0.18.1)", "abcd: Alice (v0.18.1)"},
		{"", "Alice", " (v0.18.1)", "Alice (v0.18.1)"},
		{"abcd", "Alice", "", "Alice"},
		{"abcd", "", " (v0.18.1)", ""},
	} {
		if got := Titled(c.repository, c.name, c.suffix); got != c.want {
			t.Errorf("Titled(%q, %q, %q) = %q, want %q", c.repository, c.name, c.suffix, got, c.want)
		}
	}
}

// TestBareTitleReadsOffTheRepository: the repository in front is abcd's only on
// a title that has the shape Label writes, then a name abcd could hand out, then
// a version.
func TestBareTitleReadsOffTheRepository(t *testing.T) {
	for in, want := range map[string]string{
		"abcd: Dave (v0.19.3)":                       "Dave",
		"my.repo_x-1: Alice Two (v0.19.3, outdated)": "Alice Two",
		"site: Alice (dev)":                          "Alice",
		"notes: Alice":                               "notes: Alice",
		"the notes: Alice (v1.0.0)":                  "the notes: Alice",
		"abcd:Alice (v1.0.0)":                        "abcd:Alice",
		".abcd: Alice (v1.0.0)":                      ".abcd: Alice",
		"abcdefghijklmnopqrstuvwxy: Alice (v1.0.0)":  "abcdefghijklmnopqrstuvwxy: Alice",
		"one: two: Alice (v1.0.0)":                   "one: two: Alice",
		"fix: the parser (v1.2.3)":                   "fix: the parser",
	} {
		if got := BareTitle(in); got != want {
			t.Errorf("BareTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestRowNameDropsTheRepository is the status line's read of a title.
func TestRowNameDropsTheRepository(t *testing.T) {
	for in, want := range map[string]string{
		"abcd: Dave (v0.19.3)":  "Dave (v0.19.3)",
		"Dave (v0.19.3)":        "Dave (v0.19.3)",
		"notes: Dave":           "notes: Dave",
		"api: cleanup (v2.0.0)": "api: cleanup (v2.0.0)",
		"":                      "",
	} {
		if got := RowName(in); got != want {
			t.Errorf("RowName(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestSplitReadsTheRepositoryAndWhatStandsBeforeTheVersion: the name is
// returned as it is, so only a title abcd could have written names a session.
func TestSplitReadsTheRepositoryAndWhatStandsBeforeTheVersion(t *testing.T) {
	for in, want := range map[string][2]string{
		"Alice (v0.18.1)":           {"", "Alice"},
		"Alice (v0.17.1, outdated)": {"", "Alice"},
		"Alice (dev)":               {"", "Alice"},
		"Alice  (v0.18.1)":          {"", "Alice "},
		"abcd: Alice (v0.18.1)":     {"abcd", "Alice"},
		"abcd:  Alice (v0.18.1)":    {"", "abcd:  Alice"},
		"api: cleanup (v2.0.0)":     {"", "api: cleanup"},
	} {
		if repository, name, ok := Split(in); !ok || repository != want[0] || name != want[1] {
			t.Errorf("Split(%q) = %q, %q, %v, want %q", in, repository, name, ok, want)
		}
	}
	for _, in := range []string{"", "Alice", "Alice ", "abcd: Alice", "Fix the parser (v2 plan)", "Alice (v0.18.1) notes"} {
		if repository, name, ok := Split(in); ok {
			t.Errorf("Split(%q) = %q, %q, want no version", in, repository, name)
		}
	}
}
