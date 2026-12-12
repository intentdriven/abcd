package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/spf13/cobra"
)

// examples_test.go — every visible command carries one worked example, in its
// facts and its own --help (iss-2609100508565741, itd-2610301346085246 ac-1),
// and each example is held to the command it names, so it cannot drift into an
// invocation the verb refuses on its face.

// declaresRequiredInput reports whether a Use line, once every square-bracketed
// (optional) part is removed, still names an operand or a flag after the verb.
func declaresRequiredInput(use string) bool {
	var b strings.Builder
	depth := 0
	for _, r := range use {
		switch {
		case r == '[':
			depth++
		case r == ']' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	_, rest, _ := strings.Cut(strings.TrimSpace(b.String()), " ")
	return strings.ContainsAny(rest, `<"`) || strings.Contains(rest, "--")
}

// exampleTokens splits an example the way a POSIX shell would for these
// simple lines: whitespace-separated, with single or double quotes grouping.
func exampleTokens(s string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	in := false
	for _, r := range s {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '\'' || r == '"'):
			quote, in = r, true
		case quote == 0 && r == ' ':
			if in {
				out = append(out, cur.String())
				cur.Reset()
				in = false
			}
		default:
			cur.WriteRune(r)
			in = true
		}
	}
	if in {
		out = append(out, cur.String())
	}
	return out
}

// visibleCommands (sentences_test.go) is every command a reader can see.

// ownExamples are the visible commands whose builder writes an Example of its
// own, several lines long, which the manifest's one line would replace. Each
// still carries an example, which the test below holds it to.
var ownExamples = map[string]bool{"abcd drain": true}

// TestEveryVisibleCommandCarriesAWorkedExample holds every command `abcd
// explain` answers for to one worked example (itd-2610301346085246 ac-1): an
// entry in internal/core/surface/examples.go, which its --help and its facts
// render, or, for a command in ownExamples alone, the Example its builder
// writes.
func TestEveryVisibleCommandCarriesAWorkedExample(t *testing.T) {
	facts := CommandFacts()
	for _, c := range visibleCommands(NewRootCommand()) {
		path := c.CommandPath()
		want, ok := surface.ExampleFor(path)
		switch {
		case ownExamples[path]:
			if ok {
				t.Errorf("`%s` is in ownExamples and in examples.go; the manifest's line would replace its own Example", path)
			}
			if strings.TrimSpace(c.Example) == "" {
				t.Errorf("`%s` is in ownExamples but its builder writes no Example", path)
			}
			continue
		case !ok:
			t.Errorf("`%s` (%s) has no worked example in internal/core/surface/examples.go", path, c.Use)
			continue
		}
		if !strings.Contains(c.Example, want) {
			t.Errorf("`%s` does not carry its worked example %q (Example = %q)", path, want, c.Example)
		}
		if f, ok := factsFor(facts, path); !ok || f.Example != want {
			t.Errorf("`%s`'s facts carry the example %q, want %q", path, f.Example, want)
		}
	}
}

func TestEveryVerbWithARequiredInputCarriesAWorkedExample(t *testing.T) {
	root := NewRootCommand()
	for _, c := range visibleCommands(root) {
		if !declaresRequiredInput(c.Use) {
			continue
		}
		want, ok := surface.ExampleFor(c.CommandPath())
		if !ok {
			t.Errorf("`%s` (%s) takes a required input and has no worked example in internal/core/surface/examples.go", c.CommandPath(), c.Use)
			continue
		}
		if !strings.Contains(c.Example, want) {
			t.Errorf("`%s --help` does not render its worked example %q (Example = %q)", c.CommandPath(), want, c.Example)
		}
		help := string(runCLI(t, append([]string{"explain"}, strings.Fields(strings.TrimPrefix(c.CommandPath(), "abcd "))...)...))
		if !strings.Contains(help, want) {
			t.Errorf("`%s --help` output lacks the example:\n%s", c.CommandPath(), help)
		}
	}
}

func TestEachWorkedExampleIsShapedLikeItsCommand(t *testing.T) {
	root := NewRootCommand()
	byPath := map[string]*cobra.Command{}
	for _, c := range visibleCommands(root) {
		byPath[c.CommandPath()] = c
	}
	for _, path := range surface.ExamplePaths() {
		c, ok := byPath[path]
		if !ok {
			t.Errorf("examples.go names %q, which is not a visible command", path)
			continue
		}
		ex, _ := surface.ExampleFor(path)
		if !strings.HasPrefix(ex, path+" ") && ex != path {
			t.Errorf("%q's example does not begin with the command: %q", path, ex)
			continue
		}
		toks := exampleTokens(ex)
		given := map[string]bool{}
		for _, tok := range toks {
			if !strings.HasPrefix(tok, "--") {
				continue
			}
			name, _, _ := strings.Cut(strings.TrimPrefix(tok, "--"), "=")
			given["--"+name] = true
			if c.Flags().Lookup(name) == nil && c.InheritedFlags().Lookup(name) == nil {
				t.Errorf("%q's example passes --%s, which the command does not register", path, name)
			}
		}
		for _, group := range usageRequirements(c.Use) {
			met := false
			for _, f := range group {
				met = met || given[f]
			}
			if !met {
				t.Errorf("%q's example omits the required %s its Use line declares", path, strings.Join(group, " or "))
			}
		}
	}
}

// consentFlags are the flags that give a person's yes: a confirmation or
// prompt answered ahead (--yes, --confirm, --proceed, --replace-existing,
// --adopt), an approval or acceptance recorded (--approve,
// --accept-config-change), a source cited publicly (--flip), or a run taken
// over (--take).
var consentFlags = []string{
	"--yes", "--confirm", "--proceed", "--replace-existing", "--adopt",
	"--approve", "--accept-config-change", "--flip", "--take",
}

// TestNoWorkedExampleAnswersAConsentPromptAhead holds every worked example off
// each of consentFlags unless the command's Use line requires that flag. An
// agent reads a page's example as a call it may run as written, so an example
// passing one of them gives the person's yes before they have; where a command
// cannot run without the flag, its Use line says so and the example follows it.
func TestNoWorkedExampleAnswersAConsentPromptAhead(t *testing.T) {
	root := NewRootCommand()
	byPath := map[string]*cobra.Command{}
	for _, c := range visibleCommands(root) {
		byPath[c.CommandPath()] = c
	}
	for _, path := range surface.ExamplePaths() {
		c, ok := byPath[path]
		if !ok {
			continue
		}
		ex, _ := surface.ExampleFor(path)
		required := map[string]bool{}
		for _, group := range usageRequirements(c.Use) {
			for _, f := range group {
				required[f] = true
			}
		}
		for _, tok := range exampleTokens(ex) {
			for _, flag := range consentFlags {
				if required[flag] {
					continue
				}
				if tok == flag || strings.HasPrefix(tok, flag+"=") {
					t.Errorf("%q's example passes %s, which gives the person's yes before they have: %q", path, flag, ex)
				}
			}
		}
	}
}
