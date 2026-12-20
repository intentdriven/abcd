package landing

import (
	"strings"
	"testing"
)

// providerReturn is a return abcd wrote for a provider's review: the head on
// the first line, the header naming who answered and which model was asked,
// then the answer.
func providerReturn(sha, provider, model, note string) string {
	return "Reviewed head: " + sha + "\n\n" + ReviewerLabel + "provider " + provider + "\n" + ModelAskedLabel + model +
		"\n\n" + note + "\n\n### Verdict\n\n**SHIP** " + sha + "\n"
}

// Two returns from one provider and one model are one reviewer twice, so a
// pair of them is refused and nothing is written; a pair from two models, or
// from a provider and an agent that wrote no such header, is recorded.
func TestAPairFromOneProviderAndModelIsRefused(t *testing.T) {
	repo, sha := reviewRepo(t)
	_, err := recordReview(repo.Root(), sha, []ReviewReturn{
		{Name: "return-work-gemini-1.md", Text: providerReturn(sha, "work-gemini", "gemini-2.5-flash", "first roll")},
		{Name: "return-work-gemini-2.md", Text: providerReturn(sha, "work-gemini", "gemini-2.5-flash", "second roll")},
	})
	if err == nil || !strings.Contains(err.Error(), "one reviewer") {
		t.Fatalf("a pair from one provider and model was not refused: %v", err)
	}
	if p, _ := reviewReceipt(repo.Root(), sha); p != "" {
		t.Fatalf("a receipt was written at %s", p)
	}
	// Two blocks serving one model are one judge twice, whatever the blocks
	// are named: the pair is two independent judges, not two accounts.
	if _, err := recordReview(repo.Root(), sha, []ReviewReturn{
		{Name: "a.md", Text: providerReturn(sha, "one", "m", "x")},
		{Name: "b.md", Text: providerReturn(sha, "two", "m", "y")},
	}); err == nil || !strings.Contains(err.Error(), "same model") {
		t.Errorf("two blocks of one model were not refused: %v", err)
	}
	for name, pair := range map[string][]ReviewReturn{
		"two models":       {{Name: "a.md", Text: providerReturn(sha, "work-gemini", "gemini-2.5-flash", "x")}, {Name: "b.md", Text: providerReturn(sha, "work-gemini", "gemini-2.5-pro", "y")}},
		"one and an agent": {{Name: "a.md", Text: providerReturn(sha, "one", "m", "x")}, {Name: "b.md", Text: reviewReturn(sha, "SHIP")}},
	} {
		if _, err := recordReview(repo.Root(), sha, pair); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
