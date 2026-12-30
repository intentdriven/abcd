package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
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

// TestTheSetUpStepsOfTheBuildPageCanBeCopied: the command in the build page's
// steps and the settings under it name one provider and one priced model, and
// beside the block that command writes abcd reads the settings, lists the
// provider and admits the model.
func TestTheSetUpStepsOfTheBuildPageCanBeCopied(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRootFromTest(t), "commands", "build.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, steps, found := strings.Cut(string(raw), "To set it up")
	if !found {
		t.Fatal("the page has no set-up steps")
	}
	command := regexp.MustCompile("`abcd ahoy connect ([a-z0-9-]+) --api vertex[^`]*?--model\\s+([a-z0-9.-]+)").FindStringSubmatch(steps)
	if command == nil {
		t.Fatal("the steps have no connect command")
	}
	provider, model := command[1], command[2]
	block := regexp.MustCompile("(?s)```json\n(.*?)\n\\s*```").FindStringSubmatch(steps)
	if block == nil {
		t.Fatal("the steps have no JSON block")
	}
	var file struct {
		Oracle map[string]any `json:"oracle"`
	}
	if err := json.Unmarshal([]byte(block[1]), &file); err != nil || file.Oracle == nil {
		t.Fatalf("the steps' block is not an oracle object: %v\n%s", err, block[1])
	}
	// What the first step writes: the provider's block, beside which the person
	// adds the page's two members.
	file.Oracle["api"] = map[string]any{provider: map[string]any{"api": "vertex",
		"base_url": "https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global",
		"key":      provider, "models": []string{model}}}
	whole, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, "config.json"), whole, 0o600); err != nil {
		t.Fatal(err)
	}
	roots := layered.Roots{Home: home}
	set, _, err := oracle.LoadConnected(roots)
	if err != nil || set == nil {
		t.Fatalf("abcd does not read the page's settings: %v\n%s", err, whole)
	}
	if set.Provider != provider || set.Model != model {
		t.Errorf("the settings name %s/%s, the command %s/%s", set.Provider, set.Model, provider, model)
	}
	api, err := oracle.LoadAPI(roots)
	if err != nil {
		t.Fatalf("abcd does not read the provider beside the page's settings: %v", err)
	}
	if !slices.Contains(api.BundledContextProviders(), provider) {
		t.Errorf("the page's list does not name %s", provider)
	}
	if err := api.Admit(set.Provider, set.Model); err != nil {
		t.Errorf("the model the settings name is not admitted: %v", err)
	}
	table, err := spendlimit.ShippedRates()
	if err != nil {
		t.Fatal(err)
	}
	if _, none := table.Entry(model); none != "" {
		t.Errorf("the documented model %q has no price: %s", model, none)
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
