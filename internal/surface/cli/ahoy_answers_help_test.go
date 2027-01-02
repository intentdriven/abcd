package cli

import (
	"strings"
	"testing"
)

// TestAnswersHelpSaysWhatProceedTakes: a file answering the setup plan with
// proceed takes the plan's defaults, so the help for --answers says so rather
// than only that an unanswered question refuses.
func TestAnswersHelpSaysWhatProceedTakes(t *testing.T) {
	cmd, _, err := NewRootCommand().Find([]string{"ahoy", "install"})
	if err != nil {
		t.Fatal(err)
	}
	flag := cmd.Flags().Lookup("answers")
	if flag == nil {
		t.Fatal("ahoy install has no --answers flag")
	}
	for _, want := range []string{"proceed", "default", "visibility", "docs_target", "model routing"} {
		if !strings.Contains(flag.Usage, want) {
			t.Errorf("the --answers help does not say %q: %s", want, flag.Usage)
		}
	}
}
