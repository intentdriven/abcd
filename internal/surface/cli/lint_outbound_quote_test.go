package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// The person-quotation half of the outbound lint (iss-2611291032489366): a
// commit message or a pull-request body that gives the product thinker, the
// technical facilitator or the person a quoting word and then a quoted span is
// refused at exit 1, through the same verb the commit-msg hook and the
// attribution gate run. The pattern's own table is in internal/core/lint.

func TestLintOutboundRefusesAQuotedPerson(t *testing.T) {
	msg := "docs: put the dashboard first\n\n" +
		"The product thinker, verbatim: \"the dashboard comes first, then the queue\".\n\n" +
		"Refs: iss-2611291032489366\nAssisted-by: Claude:claude-opus-5-5\n"

	var stdout, stderr bytes.Buffer
	code := runOutbound(t, msg, &stdout, &stderr, "lint", "outbound", "--label", "commit-message")
	if code != 1 {
		t.Fatalf("want exit 1 for a message quoting a person, got %d\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "line 3") || !strings.Contains(out, personQuoteKind) {
		t.Errorf("the verdict does not name the line and the kind:\n%s", out)
	}
	if !strings.Contains(out, "own plain words") {
		t.Errorf("the verdict does not say how to fix it:\n%s", out)
	}
}

// A quoted phrase that ends in the role and its verb of saying quotes no one:
// its closing mark opens nothing, so the message passes.
func TestLintOutboundPassesAQuotedPhraseEndingInARole(t *testing.T) {
	msg := "docs: ask for a restatement\n\n" +
		"The page told agents to \"write down what the person said\" and now asks for a restatement.\n\n" +
		"Refs: iss-2611291032489366\nAssisted-by: Claude:claude-opus-5-5\n"

	var stdout, stderr bytes.Buffer
	if code := runOutbound(t, msg, &stdout, &stderr, "lint", "outbound", "--label", "commit-message"); code != 0 {
		t.Fatalf("want exit 0 for a quoted phrase ending in a role and its verb, got %d\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
}

// A quote wrapped over two lines of a commit body is still a quote: the
// message is judged a paragraph at a time.
func TestLintOutboundRefusesAWrappedQuote(t *testing.T) {
	msg := "docs: put the dashboard first\n\n" +
		"The product thinker said: \"the dashboard comes first,\n" +
		"then the queue\".\n\n" +
		"Refs: iss-2611291032489366\nAssisted-by: Claude:claude-opus-5-5\n"

	var stdout, stderr bytes.Buffer
	code := runOutbound(t, msg, &stdout, &stderr, "lint", "outbound", "--label", "commit-message")
	if code != 1 {
		t.Fatalf("want exit 1 for a wrapped quote of a person, got %d\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
	if out := stdout.String(); !strings.Contains(out, "line 3") {
		t.Errorf("the verdict does not name line 3, where the quote opens:\n%s", out)
	}
}

func TestLintOutboundReportsAQuotedPersonInJSON(t *testing.T) {
	msg := "Closes the gate.\n\nThe person asked, \"can the board show the queue?\"\n"

	var stdout, stderr bytes.Buffer
	code := runOutbound(t, msg, &stdout, &stderr, "lint", "outbound", "--label", "pr-body", "--json")
	if code != 1 {
		t.Fatalf("want exit 1, got %d\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
	var report struct {
		Findings []struct {
			Kind string `json:"kind"`
			Line int    `json:"line"`
		} `json:"findings"`
	}
	if err := json.NewDecoder(bytes.NewReader(stdout.Bytes())).Decode(&report); err != nil {
		t.Fatalf("the --json report does not parse: %v\n%s", err, stdout.String())
	}
	if len(report.Findings) != 1 || report.Findings[0].Kind != personQuoteKind || report.Findings[0].Line != 3 {
		t.Fatalf("want one %s finding on line 3; got %+v", personQuoteKind, report.Findings)
	}
}

// A press release's persona quote and an interface label are not a person's
// words, so a message carrying them passes.
func TestLintOutboundPassesPersonaQuotesAndLabels(t *testing.T) {
	msg := "feat: show the queue on the board\n\n" +
		"The press release quotes Iris: \"I stopped losing decisions,\" said Iris, a product thinker.\n" +
		"The person clicks the \"Ship\" button, and the product thinker ruled that the queue comes second.\n\n" +
		"Assisted-by: Claude:claude-opus-5-5\n"

	var stdout, stderr bytes.Buffer
	if code := runOutbound(t, msg, &stdout, &stderr, "lint", "outbound", "--label", "commit-message"); code != 0 {
		t.Fatalf("want exit 0, got %d\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
}
