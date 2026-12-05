package dashboard

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestRedactionMasksEveryShape: each control of the one redaction, fed the
// shape it exists for, and each failing when removed: a checkout's root
// becomes repository-relative (a worktree's too, in its own spelling and
// its resolved one), the home folder `~`, the root commit `<root>` in any
// case, a token sealed, a URL's credentials dropped, a control, bidi or
// zero-width rune masked, and a long text cut.
func TestRedactionMasksEveryShape(t *testing.T) {
	home := t.TempDir()
	root := t.TempDir()
	wt := filepath.Join(t.TempDir(), "wt")
	const commit = "89abcdef0123456789abcdef0123456789abcdef"
	r := newRedactor(home, []string{root, wt}, commit)
	realRoot, _ := filepath.EvalSymlinks(root)

	cases := []struct {
		name, in string
		gone     []string
		want     string
	}{
		{"the checkout's root", "saw " + root + "/internal/x.go", []string{root}, "saw ./internal/x.go"},
		{"the checkout's resolved root", "saw " + realRoot + "/a", []string{realRoot}, "saw ./a"},
		{"a linked worktree", wt + "/b", []string{wt}, "./b"},
		{"the home folder", "in " + home + "/notes", []string{home}, "in ~/notes"},
		{"abcd's home key", abcdhome.Path(home, "worktrees", commit, "x"), []string{home, commit}, abcdhome.Display("worktrees", "<root>", "x")},
		{"the root commit, upper case", "root " + strings.ToUpper(commit), []string{strings.ToUpper(commit)}, "root <root>"},
		{"a token", "token " + fakeToken + " here", []string{fakeToken}, ""},
		{"a URL's credentials", "https://someone:hunter2@example.com/repo.git", []string{"hunter2"}, ""},
		{"an escape and a bidi override", "a\x1b[2Jb‮c​d", []string{"\x1b", "‮", "​"}, ""},
		{"a line break", "one\ntwo three", []string{"\n", " "}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := r.Text(tc.in)
			for _, g := range tc.gone {
				if strings.Contains(got, g) {
					t.Errorf("Text(%q) = %q, still holding %q", tc.in, got, g)
				}
			}
			if tc.want != "" && got != tc.want {
				t.Errorf("Text(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
	long := strings.Repeat("é", maxTextRunes*3)
	if got := []rune(r.Text(long)); len(got) != maxTextRunes {
		t.Errorf("a long text kept %d runes, want %d", len(got), maxTextRunes)
	}
	if got := r.Text("plain words, v0.19.0, 41 %"); got != "plain words, v0.19.0, 41 %" {
		t.Errorf("plain words changed: %q", got)
	}
}

// redactShape is a model-shaped value with every kind of place a string can
// sit: a field, a nested struct, a slice of structs, a slice of strings, a
// pointer, an array, and the two kinds the model never holds.
type redactShape struct {
	Field  string
	Nested struct{ Inner string }
	Rows   []struct{ Words RoleWords }
	Lines  []string
	Ptr    *Words
	Arr    [2]string
	Map    map[string]string
	Any    any
}

// TestRedactionReachesEveryStringField: the walk over the model redacts a
// string wherever it sits, so a field a later panel adds is redacted
// without anyone listing it; a map or an interface, which the model never
// holds, is emptied rather than served as found.
func TestRedactionReachesEveryStringField(t *testing.T) {
	home := t.TempDir()
	r := newRedactor(home, nil, "")
	secret := home + "/x " + fakeToken
	v := redactShape{Field: secret, Lines: []string{secret}, Ptr: &Words{Label: secret}, Arr: [2]string{secret, secret},
		Map: map[string]string{"k": secret}, Any: secret}
	v.Nested.Inner = secret
	v.Rows = append(v.Rows, struct{ Words RoleWords }{RoleWords{PT: Words{Value: secret}, TF: Words{Line: secret}}})
	redactModel(r, &v)
	for name, got := range map[string]string{"field": v.Field, "nested": v.Nested.Inner, "row pt": v.Rows[0].Words.PT.Value,
		"row tf": v.Rows[0].Words.TF.Line, "line": v.Lines[0], "pointer": v.Ptr.Label, "array": v.Arr[1]} {
		if strings.Contains(got, home) || strings.Contains(got, fakeToken) {
			t.Errorf("the %s was not redacted: %q", name, got)
		}
	}
	if v.Map != nil || v.Any != nil {
		t.Errorf("a map or an interface was kept: %v, %v", v.Map, v.Any)
	}
}
