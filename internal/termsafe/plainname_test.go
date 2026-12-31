package termsafe

import "testing"

func TestPlainNameKeepsOnlyAPlainShortName(t *testing.T) {
	for _, c := range []struct {
		in   string
		max  int
		want string
	}{
		{"abcd", 24, "abcd"},
		{"My Repo: two", 24, "My-Repo--two"},
		{".-_hidden", 24, "hidden"},
		{"a\u202eb\x1bc\nd", 24, "a-b-c-d"},
		{"abcdef", 4, "abcd"},
		{"...", 24, ""},
		{"", 24, ""},
	} {
		if got := PlainName(c.in, c.max); got != c.want {
			t.Errorf("PlainName(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
}
