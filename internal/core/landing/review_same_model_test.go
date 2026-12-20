package landing

import (
	"strings"
	"testing"
)

// One model under another spelling is still one model: a provider prefix, a
// version suffix and case do not make a second reviewer, and a model the
// provider reported is compared as well as the one asked.
func TestOneModelUnderAnotherSpellingIsOneReviewer(t *testing.T) {
	repo, sha := reviewRepo(t)
	withReported := func(ret, reported string) string {
		return strings.Replace(ret, "\n\nx\n", "\n"+ReportedLabel+reported+"\n\nx\n", 1)
	}
	for name, pair := range map[string][]ReviewReturn{
		"provider prefix":  {{Name: "a.md", Text: providerReturn(sha, "one", "google/gemini-2.5-flash", "x")}, {Name: "b.md", Text: providerReturn(sha, "two", "gemini-2.5-flash", "y")}},
		"dash version":     {{Name: "a.md", Text: providerReturn(sha, "one", "gemini-2.5-flash-001", "x")}, {Name: "b.md", Text: providerReturn(sha, "two", "gemini-2.5-flash", "y")}},
		"at version":       {{Name: "a.md", Text: providerReturn(sha, "one", "gemini-2.5-flash@001", "x")}, {Name: "b.md", Text: providerReturn(sha, "two", "Gemini-2.5-Flash", "y")}},
		"one base name":    {{Name: "review.md", Text: providerReturn(sha, "one", "gemini-2.5-flash", "x")}, {Name: "review.md", Text: providerReturn(sha, "two", "gemini-2.5-flash", "y")}},
		"reported matches": {{Name: "a.md", Text: withReported(providerReturn(sha, "one", "alias-a", "x"), "gemini-2.5-flash-002")}, {Name: "b.md", Text: withReported(providerReturn(sha, "two", "alias-b", "x"), "gemini-2.5-flash")}},
	} {
		if _, err := recordReview(repo.Root(), sha, pair); err == nil || !strings.Contains(err.Error(), "same model") {
			t.Errorf("%s: not refused: %v", name, err)
		}
	}
	if _, err := recordReview(repo.Root(), sha, []ReviewReturn{
		{Name: "a.md", Text: providerReturn(sha, "one", "gemini-2.5-flash", "x")},
		{Name: "b.md", Text: providerReturn(sha, "two", "gemini-2.5-pro", "y")},
	}); err != nil {
		t.Errorf("two models: %v", err)
	}
}
