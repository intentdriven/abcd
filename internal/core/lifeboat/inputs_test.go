package lifeboat

import (
	"strings"
	"testing"
)

func TestSynthesisExamplesPassTheirChecks(t *testing.T) {
	cases := []struct {
		name, example string
		check         func(string, []byte) error
	}{
		{"lessons", LessonsExample, CheckLessons},
		{"principles", PrinciplesExample, CheckPrinciples},
		{"press release", PressReleaseExample, CheckPressRelease},
		{"review", ReviewExample, CheckReview},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.check(t.TempDir(), []byte(c.example)); err != nil {
				t.Fatalf("the example does not pass: %v", err)
			}
			if err := c.check(t.TempDir(), []byte(strings.Replace(c.example, `"schema_version"`, `"schema"`, 1))); err == nil {
				t.Error("the check accepted a payload with an undeclared member and no schema_version")
			}
		})
	}
}

// TestSynthesisPayloadsRefuseContentAfterTheDocument: each delegated payload
// followed by a stray '}' or ']', or by a second document, is refused as
// malformed, naming the content after the document, rather than ingested as
// the payload alone. Whitespace after the payload is not content.
func TestSynthesisPayloadsRefuseContentAfterTheDocument(t *testing.T) {
	cases := []struct {
		name, word, example string
		check               func(string, []byte) error
	}{
		{"lessons", "lessons", LessonsExample, CheckLessons},
		{"principles", "principles", PrinciplesExample, CheckPrinciples},
		{"press release", "press-release", PressReleaseExample, CheckPressRelease},
		{"review", "review", ReviewExample, CheckReview},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.check(t.TempDir(), []byte(c.example+"\n\t ")); err != nil {
				t.Fatalf("precondition: the example followed by whitespace was refused: %v", err)
			}
			for _, tail := range []string{`}`, `]`, "\n" + c.example} {
				err := c.check(t.TempDir(), []byte(c.example+tail))
				if err == nil || !strings.Contains(err.Error(), "malformed "+c.word+" JSON") || !strings.Contains(err.Error(), "content after the one JSON document") {
					t.Errorf("the example followed by %q: err = %v, want it refused as malformed %s JSON, naming the content after the document", tail, err, c.word)
				}
			}
		})
	}
}
