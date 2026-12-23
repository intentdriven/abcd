package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/core/surface"
)

// The next command the verb prints is one a shell reads back as the same path:
// single quotes, with a quote inside the path escaped, so a space, a quote or a
// dollar sign in it cannot split or expand.
func TestLandReviewNextCommandIsShellQuoted(t *testing.T) {
	var b bytes.Buffer
	renderLandReview(&b, landreview.Result{Head: strings.Repeat("a", 40), Provider: "p", Model: "m", Verdict: "SHIP",
		Path: "/tmp/it's a $dir/return.md"})
	want := `--record-review '/tmp/it'\''s a $dir/return.md' --record-review`
	if !strings.Contains(b.String(), want) {
		t.Fatalf("want %s in:\n%s", want, b.String())
	}
}

// The printed next command names the return as a shell reads it back: a return
// under the home folder is named with a ~/ the shell expands, and any other by
// its own path. The line is split as a shell would split it, never run.
func TestLandReviewNextCommandPathPastes(t *testing.T) {
	home := filepath.Join(t.TempDir(), "a home")
	t.Setenv("HOME", home)
	for name, path := range map[string]string{
		"under home":   filepath.Join(home, "my repo", "it's $here", "return.md"),
		"outside home": filepath.Join(home+"-other", "return.md"),
	} {
		var b bytes.Buffer
		renderLandReview(&b, landreview.Result{Head: strings.Repeat("a", 40), Provider: "p", Model: "m", Verdict: "SHIP", Path: path})
		_, rest, ok := strings.Cut(b.String(), "abcd land --record-review ")
		word, _, ok2 := strings.Cut(rest, " --record-review ")
		if !ok || !ok2 {
			t.Fatalf("%s: no next command in:\n%s", name, b.String())
		}
		if got := shellWordValue(t, word, home); got != path {
			t.Errorf("%s: a shell reads %s as %q, want %q", name, word, got, path)
		}
	}
}

// A receipt needs the pair, so the verb's next step names both returns: one
// return alone is refused.
func TestLandReviewNextStepNamesBothReturns(t *testing.T) {
	n, _ := surface.NextFor("abcd land review")
	if len(n.Steps) != 1 || n.Steps[0].Command != "abcd land --record-review <return> --record-review <return>" {
		t.Fatalf("the next step does not name both returns: %+v", n.Steps)
	}
}

// shellWordValue is the one word a POSIX shell reads in s: an unquoted leading
// ~/ expands to home, single quotes hold their bytes as they are, and outside
// them a backslash escapes the next byte. It fails on anything that would split
// the word or expand in it.
func shellWordValue(t *testing.T, s, home string) string {
	t.Helper()
	var b strings.Builder
	if rest, ok := strings.CutPrefix(s, "~/"); ok {
		b.WriteString(home + "/")
		s = rest
	}
	for s != "" {
		switch {
		case s[0] == '\'':
			in, rest, ok := strings.Cut(s[1:], "'")
			if !ok {
				t.Fatalf("an unclosed quote in %s", s)
			}
			b.WriteString(in)
			s = rest
		case s[0] == '\\' && len(s) > 1:
			b.WriteByte(s[1])
			s = s[2:]
		case strings.IndexByte(" \t\n\"$`&;|<>()*?[", s[0]) >= 0:
			t.Fatalf("a shell would not read %q as part of the word", s)
		default:
			b.WriteByte(s[0])
			s = s[1:]
		}
	}
	return b.String()
}
