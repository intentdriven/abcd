package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// TestTheAutoTriageGrantLeavesOutAReportFromOutside
// (adr-2612241302351648, rules 1 and 5): wherever abcd tells an agent that
// auto gives it the triage verdict, the same text says a report from outside
// the project is left to the person.
func TestTheAutoTriageGrantLeavesOutAReportFromOutside(t *testing.T) {
	said := func(args ...string) string {
		t.Helper()
		so, se, err := runSplit(t, "", args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, se)
		}
		return so
	}
	page := func(name string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(repoRootFromTest(t), "commands", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for name, text := range map[string]string{
		"the away route on auto": autonomy.QuestionRoute(true),
		// The command's own --help is flag phrases and says nothing of auto;
		// its full account is where the grant is told.
		"the triage account":      said("explain", "embargo", "triage"),
		"the refusal's account":   said("explain", "embargo/not-on-auto"),
		"the embargo page":        page("embargo.md"),
		"the mode page":           page("mode.md"),
		"the guard page's reason": page("guard.md"),
	} {
		if !strings.Contains(strings.Join(strings.Fields(text), " "), "from outside the project") {
			t.Errorf("%s does not leave out a report from outside the project", name)
		}
	}
	// The usual case is that nobody has said who wrote a report, so each text
	// also says on which side that falls; so do the hint after an intake and
	// the next step named for it.
	var hint strings.Builder
	renderEmbargoIntake(&hint, embargo.IntakeResult{Minted: []embargo.MintedRecord{{}}})
	next, _ := surface.NextFor("abcd embargo intake")
	steps, err := json.Marshal(next)
	if err != nil {
		t.Fatal(err)
	}
	unknown := regexp.MustCompile(`(?i)unknown author|author is not known|author you do not know|author GitHub gives no answer|until its author is known`)
	for name, text := range map[string]string{
		"the away route on auto":  autonomy.QuestionRoute(true),
		"the triage account":      said("explain", "embargo", "triage"),
		"the refusal's account":   said("explain", "embargo/not-on-auto"),
		"the embargo page":        page("embargo.md"),
		"the mode page":           page("mode.md"),
		"the guard page's reason": page("guard.md"),
		"the hint after intake":   hint.String(),
		"the step after intake":   string(steps),
	} {
		if !unknown.MatchString(strings.Join(strings.Fields(text), " ")) {
			t.Errorf("%s does not say where a report of unknown author falls", name)
		}
	}
	// The embargo page tells no session to open such a report.
	if folded := strings.Join(strings.Fields(page("embargo.md")), " "); !strings.Contains(folded, "Open neither the advisory nor its private record") {
		t.Error("the embargo page does not keep a session from opening an outsider's report")
	}
}

// verdictTold marks a text that says whose a triage verdict is: it names the
// embargo triage's verdict, or says the technical facilitator records or owns
// one.
var verdictTold = regexp.MustCompile(`(?i)(embargo|advisory) triage verdict|technical-facilitator|technical facilitator's`)

// verdictScoped marks a text that says which reports it means.
var verdictScoped = regexp.MustCompile(`(?i)outside the project|project's own`)

// unscopedVerdict reports whether text says whose a triage verdict is and
// never says which reports it means.
func unscopedVerdict(text string) bool {
	text = strings.Join(strings.Fields(text), " ")
	return strings.Contains(strings.ToLower(text), "verdict") && verdictTold.MatchString(text) && !verdictScoped.MatchString(text)
}

// pageBlocks is a markdown page as the passages a reader takes one at a time:
// its paragraphs and list items, without the frontmatter and the fenced code.
func pageBlocks(page string) []string {
	if rest, cut := strings.CutPrefix(page, "---\n"); cut {
		if _, after, ok := strings.Cut(rest, "\n---\n"); ok {
			page = after
		}
	}
	var blocks []string
	var b strings.Builder
	fenced := false
	flush := func() {
		if b.Len() > 0 {
			blocks = append(blocks, b.String())
			b.Reset()
		}
	}
	for _, line := range strings.Split(page, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "```"):
			fenced = !fenced
			flush()
			continue
		case fenced:
			continue
		case trimmed == "", strings.HasPrefix(line, "- "):
			flush()
		}
		if trimmed != "" {
			b.WriteString(line + "\n")
		}
	}
	flush()
	return blocks
}

// TestEveryTextThatSaysWhoseAVerdictIsSaysForWhichReports
// (adr-2612241302351648, rule 5) finds the texts itself: every command and
// agent page, every bundled rule, the away route, every refusal's account and
// every command's help. One that says whose a triage verdict is, and not
// whether that covers an outsider's report, hands an agent all of them.
func TestEveryTextThatSaysWhoseAVerdictIsSaysForWhichReports(t *testing.T) {
	texts := map[string][]string{}
	for _, dir := range []string{"commands", "agents"} {
		pages, err := filepath.Glob(filepath.Join(repoRootFromTest(t), dir, "*.md"))
		if err != nil || len(pages) == 0 {
			t.Fatalf("no pages under %s: %v", dir, err)
		}
		for _, p := range pages {
			raw, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			texts[dir+"/"+filepath.Base(p)] = pageBlocks(string(raw))
		}
	}
	for name, d := range rules.Defaults().Domains {
		texts["the "+name+" rules"] = d.Rules
	}
	texts["the away route on auto"] = strings.Split(autonomy.QuestionRoute(true), "\n")
	texts["the away route off auto"] = strings.Split(autonomy.QuestionRoute(false), "\n")
	for _, e := range refusal.Entries() {
		texts["the account of "+string(e.Code)] = []string{e.Summary + "\n" + e.Explanation}
	}
	// A command's help is read whole, and each flag's line by itself.
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		texts["the help of "+c.CommandPath()] = []string{c.Short + "\n" + c.Long}
		c.LocalFlags().VisitAll(func(f *pflag.Flag) {
			texts["--"+f.Name+" of "+c.CommandPath()] = []string{f.Usage}
		})
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(NewRootCommand())

	told := map[string]bool{}
	for name, blocks := range texts {
		for _, b := range blocks {
			if unscopedVerdict(b) {
				t.Errorf("%s says whose a triage verdict is and not for which reports:\n%s", name, b)
			}
			if verdictTold.MatchString(strings.Join(strings.Fields(b), " ")) {
				told[name] = true
			}
		}
	}
	// The search reaches the places a verdict is known to be spoken of.
	for _, name := range []string{
		"commands/embargo.md", "commands/mode.md", "commands/guard.md", "commands/intent.md",
		"agents/question-drafter.md", "the GRILL rules", "the away route on auto",
		"the account of embargo/not-on-auto", "the help of abcd embargo triage",
	} {
		if !told[name] {
			t.Errorf("the search did not reach %s", name)
		}
	}
	// The mistake it looks for is one it can see.
	if !unscopedVerdict("Under auto, record each embargo triage verdict yourself.") {
		t.Error("a text that hands every verdict to an agent passes")
	}
}
