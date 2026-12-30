package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/spendlimit"
)

// TestTheConnectedReviewExamplesFitTogetherAndNameAPricedModel: the
// configuration chapter's Vertex block and its connected-review setting name one
// provider and one model, the block lists the model, and abcd's own rate table
// prices it, so a person who copies them gets a reviewer that is sent.
func TestTheConnectedReviewExamplesFitTogetherAndNameAPricedModel(t *testing.T) {
	page := filepath.Join(repoRootFromTest(t), ".abcd", "development", "brief", "05-internals", "03-configuration.md")
	raw, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	found := func(what, pattern string) []string {
		m := regexp.MustCompile(pattern).FindStringSubmatch(string(raw))
		if m == nil {
			t.Fatalf("the chapter has no %s", what)
		}
		return m[1:]
	}
	block := found("Vertex block example", `"([a-z0-9-]+)": \{\s*"api": "vertex",[^}]*?"models": \[([^\]]*)\]`)
	setting := found("connected_review example", `"connected_review": \{[^}]*?"provider": "([^"]+)",[^}]*?"model": "([^"]+)"`)
	provider, models := block[0], regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(block[1], -1)
	if setting[0] != provider {
		t.Errorf("the setting names provider %q, the block is %q", setting[0], provider)
	}
	if !slices.ContainsFunc(models, func(m []string) bool { return m[1] == setting[1] }) {
		t.Errorf("the block lists %s, not the setting's model %q", strings.TrimSpace(block[1]), setting[1])
	}
	table, err := spendlimit.ShippedRates()
	if err != nil {
		t.Fatal(err)
	}
	if _, none := table.Entry(setting[1]); none != "" {
		t.Errorf("the documented model %q has no price: %s", setting[1], none)
	}
}

// TestTheProvidersBoardSaysTheListDecidesAConnectedReview: the board is where a
// person looks to see what listing a provider means.
func TestTheProvidersBoardSaysTheListDecidesAConnectedReview(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	out, err := runCLIErr(t, "ahoy", "--providers")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	said := string(out)
	if !strings.Contains(said, "a build's connected review") || !strings.Contains(said, "oracle.bundled_context_providers") {
		t.Errorf("the board does not say the list decides a connected review:\n%s", said)
	}
	if strings.Contains(said, "(none yet)") {
		t.Errorf("the board still says the list serves nothing yet:\n%s", said)
	}
}
