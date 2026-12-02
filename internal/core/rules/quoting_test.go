package rules

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// quotingDomain is the domain that has a person's words restated, never
// quoted, in anything committed or queued (iss-2611291032489366). It is this
// repository's own, declared in its .abcd/rules.json: the bundled set has no
// room left under the injection budget (TestEveryBundledDomainTogetherFits).
const quotingDomain = "QUOTING"

// repoRuleSet is the bundled defaults with this repository's own
// .abcd/rules.json layered on, the set a session in this checkout loads, short
// of the machine's user layer, which a test must not read.
func repoRuleSet(t *testing.T) RuleSet {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", ".abcd", "rules.json"))
	if err != nil {
		t.Fatal(err)
	}
	over, err := parseLayer(data, RepoRelPath)
	if err != nil {
		t.Fatalf("this repository's .abcd/rules.json does not load: %v", err)
	}
	return Merge(Defaults(), over)
}

// TestQuotingDomainRecallsRecordWritingWork pins iss-2611291032489366: work
// that writes a record or outbound text (deciding, capturing, an intent, a
// spec, an interview, the waiting queue, a commit or a pull request) recalls
// the domain, and its rule asks for a person's words restated in the writer's
// own plain words, naming whose they were. Before it, no rule said so, and
// records carried the product thinker's messages as quotations.
func TestQuotingDomainRecallsRecordWritingWork(t *testing.T) {
	rs := repoRuleSet(t)
	for _, prompt := range []string{
		"decide which store wins",
		"we are deciding the layout",
		"record the decision",
		"capture this as an issue",
		"captured it already",
		"draft an intent for the dashboard",
		"close the spec",
		"run the planning interview",
		"queue the embargo close for my return",
		"commit the fix",
		"write the PR body",
		"open a pull request for it",
		"keep what they said verbatim",
	} {
		if got := rs.Match(prompt); !has(got, quotingDomain) {
			t.Errorf("%q does not recall %s: %v", prompt, quotingDomain, names(got))
		}
	}
	d, ok := rs.Domains[quotingDomain]
	if !ok {
		t.Fatalf("this repository's .abcd/rules.json declares no %s domain", quotingDomain)
	}
	if len(d.Rules) == 0 {
		t.Fatalf("%s has no rules", quotingDomain)
	}
	rule := strings.Join(d.Rules, "\n")
	for _, want := range []string{
		"the product thinker",
		"the technical facilitator",
		"own plain words",
		"naming whose",
		"no exceptions",
		"abcd mode queue",
		"grounds",
		"commit message",
		"pull-request body",
		"relayed",
		"persona",
		"on-screen label",
		"record or a document",
		"record-lint",
		"abcd lint outbound",
	} {
		if !strings.Contains(rule, want) {
			t.Errorf("the %s rule misses %q:\n%s", quotingDomain, want, rule)
		}
	}
	res := Inject(rs, "record the decision", SessionState{}, 0, BracketUnknown)
	if !slices.Contains(res.Injected, quotingDomain) {
		t.Fatalf("a decision prompt injected %v, want %s in it", res.Injected, quotingDomain)
	}
}

// TestRecordWritingPagesAskForARestatement holds the pages that tell an agent
// how to write down a person's answer to the QUOTING rule
// (iss-2611291032489366): each asks for the answer restated in the writer's own
// plain words, and none still asks for the person's words kept as given, the
// instruction the records copied.
func TestRecordWritingPagesAskForARestatement(t *testing.T) {
	for _, tc := range []struct {
		page    string
		retired []string
	}{
		{"commands/intent.md", []string{"<their words>", "write\ndown their answer, not a paraphrase"}},
		{"commands/capture.md", []string{"let them choose the words", "write\ndown their answer."}},
		{"commands/decide.md", nil},
		{"agents/planning-interviewer.md", nil},
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(tc.page)))
		if err != nil {
			t.Fatal(err)
		}
		page := string(data)
		flat := strings.Join(strings.Fields(page), " ")
		if !strings.Contains(flat, "own plain words") || !strings.Contains(flat, "never quoted") {
			t.Errorf("%s does not ask for a person's words restated in the writer's own plain words, never quoted", tc.page)
		}
		for _, r := range tc.retired {
			if strings.Contains(page, r) {
				t.Errorf("%s still asks for a person's words kept as given: %q", tc.page, r)
			}
		}
	}
}

// TestQuotingDomainIgnoresOtherWork holds recall to record-writing work: a
// prompt that writes no record and no outbound text recalls nothing of it.
func TestQuotingDomainIgnoresOtherWork(t *testing.T) {
	rs := repoRuleSet(t)
	for _, prompt := range []string{
		"paint a landscape",
		"fix the flaky parser test",
		"rename hook_away.go",
		"run the tests for the guard",
		"why is the build slow",
	} {
		if got := rs.Match(prompt); has(got, quotingDomain) {
			t.Errorf("%q recalls %s", prompt, quotingDomain)
		}
	}
}
