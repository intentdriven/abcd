package landreview

import "testing"

// The last look over what is sent names a path whose section would not tell
// the truth of it.
func TestEveryTouchedPathIsToldTruly(t *testing.T) {
	c := &change{path: "a.go", newMode: "100644", oldID: "1", newID: "2",
		diff: "\n@@ -3 +3 @@\n", changed: []lineRange{{3, 3}}}
	f := &touched{path: "a.go", shown: "a.go", text: "1\n2\n3\n4\n", lines: []string{"1", "2", "3", "4"}, change: c}
	part := func(from, to int) section {
		return section{text: "part", part: &filePart{ranges: []lineRange{{from, to}}}}
	}
	for name, one := range map[string]struct {
		s    section
		want string
	}{
		"whole":                        {whole("t", f), ""},
		"parts that hold the change":   {part(2, 4), ""},
		"parts that miss the change":   {part(1, 2), "a.go"},
		"left to a diff that lacks it": {section{text: "not repeated"}, "a.go"},
		"no section at all":            {section{}, "a.go"},
	} {
		if got := untold("t", []*change{c}, []*touched{f}, map[*touched]section{f: one.s}); got != one.want {
			t.Errorf("%s: %q, want %q", name, got, one.want)
		}
	}
	if got := untold("t", []*change{c}, nil, nil); got != "a.go" {
		t.Errorf("a path with no file: %q", got)
	}
	gone := &change{path: "b.go", newMode: noMode}
	if got := untold("t", []*change{gone}, nil, nil); got != "" {
		t.Errorf("a deleted path: %q", got)
	}
}
