package ahoy

import (
	"strings"
	"testing"
)

// answerPipe answers every approval yes and each value question from its map,
// with "y" for a key it does not name, as `yes |` does.
type answerPipe map[string]string

func (answerPipe) Confirm(string) bool { return true }
func (p answerPipe) Prompt(key string, _ []string, _ string) string {
	if v, ok := p[key]; ok {
		return v
	}
	return "y"
}

// installNotes runs an adopting install in a fresh repository with the given
// flag values and answers, and returns its notes.
func installNotes(t *testing.T, overrides map[string]string, p Prompter) []string {
	t.Helper()
	setupHermetic(t)
	trufflehogResolves(t, false)
	repo := gitRepo(t)
	adopt := true
	res, err := Install(repo, InstallOptions{Adopt: &adopt, ValueOverrides: overrides}, p)
	if err != nil {
		t.Fatal(err)
	}
	return res.Notes
}

// refusalNotes is each note that says an answer to key named none of its
// choices.
func refusalNotes(notes []string, key string) []string {
	var got []string
	for _, n := range notes {
		if strings.Contains(n, "to "+key+" names none of") {
			got = append(got, n)
		}
	}
	return got
}

// wantRefusal fails unless exactly one note says the answer "y" to key was
// refused, naming its accepted answers and flag.
func wantRefusal(t *testing.T, notes []string, key, flag string, choices []string) {
	t.Helper()
	got := refusalNotes(notes, key)
	if len(got) != 1 {
		t.Fatalf("want one note refusing the %s answer \"y\", got %d: %q", key, len(got), notes)
	}
	n := got[0]
	if !strings.Contains(n, `"y"`) || !strings.Contains(n, flag) {
		t.Errorf("the %s refusal does not name the answer \"y\" and %s: %q", key, flag, n)
	}
	for _, c := range choices {
		if !strings.Contains(n, c) {
			t.Errorf("the %s refusal does not name the accepted %q: %q", key, c, n)
		}
	}
}

// TestARefusedVisibilityAnswerIsSaid is iss-2610121224332411 for visibility:
// `yes |` answers "y" to it, which is neither private nor public; the value
// is not saved and the install says so, naming the answer and --visibility.
func TestARefusedVisibilityAnswerIsSaid(t *testing.T) {
	notes := installNotes(t, map[string]string{"docs_target": "agents_md", "oracle_backend": "host-delegated"}, yesPipe{})
	wantRefusal(t, notes, "visibility", "--visibility", visibilityChoices)
}

// TestARefusedDocsTargetAnswerIsSaid is iss-2610121224332411 for docs_target,
// and a retired target given as the answer keeps its own note and draws no
// second one.
func TestARefusedDocsTargetAnswerIsSaid(t *testing.T) {
	notes := installNotes(t, map[string]string{"visibility": "public", "oracle_backend": "host-delegated"}, yesPipe{})
	wantRefusal(t, notes, "docs_target", "--docs-target", docsTargetWritable)

	notes = installNotes(t, map[string]string{"visibility": "public", "oracle_backend": "host-delegated"}, answerPipe{"docs_target": "claude_md"})
	if got := refusalNotes(notes, "docs_target"); len(got) != 0 {
		t.Errorf("a retired docs target drew a second note beside its own: %q", got)
	}
	var retired bool
	for _, n := range notes {
		retired = retired || strings.Contains(n, "`docs.target`")
	}
	if !retired {
		t.Errorf("a retired docs target lost its own note: %q", notes)
	}
}

// TestARefusedOracleBackendAnswerIsSaid is iss-2610121224332411 for
// oracle_backend, asked once a second answer has an adapter.
func TestARefusedOracleBackendAnswerIsSaid(t *testing.T) {
	oracleAdapterShipped["native"] = true
	t.Cleanup(func() { delete(oracleAdapterShipped, "native") })
	notes := installNotes(t, map[string]string{"visibility": "public", "docs_target": "agents_md"}, yesPipe{})
	wantRefusal(t, notes, "oracle_backend", "--oracle-backend", oracleBackendChoices)
}

// TestADeferredValueAnswerDrawsNoRefusalNote: an empty answer is "decide
// later", and draws no refusal note for any question.
func TestADeferredValueAnswerDrawsNoRefusalNote(t *testing.T) {
	oracleAdapterShipped["native"] = true
	t.Cleanup(func() { delete(oracleAdapterShipped, "native") })
	notes := installNotes(t, nil, laterPipe{})
	for _, key := range []string{"visibility", "docs_target", "oracle_backend", "scan_deep"} {
		if got := refusalNotes(notes, key); len(got) != 0 {
			t.Errorf("a deferred %s answer drew a refusal note: %q", key, got)
		}
	}
}
