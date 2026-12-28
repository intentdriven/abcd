package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/question"
)

// personCueRe finds the words a command page uses for a step it keeps for the
// person: the chip that names them, an answer or a yes that is theirs, and the
// ways a page says not to answer in their place.
var personCueRe = regexp.MustCompile(`(?i)` + strings.Join([]string{
	"`Tech` chip",
	`chip naming their role`,
	`never answer(?:ing)? (?:it|them|for)\b`,
	`(?:relay|pass on|record) (?:only )?(?:their|the user's|the person's) (?:answer|reply)`,
	`(?:person|technical facilitator)'s (?:to (?:give|answer)|word|choice to make)`,
	`ask (?:the )?(?:technical facilitator|same person)`,
	`ask, for each`,
	"puts? (?:each question|that question|the question|it|`offer\\.line`) to (?:them|the (?:user|person))",
	`let (?:the user|them) (?:decide|say)`,
	`(?:user|human)(?: explicitly)? confirms?\b`,
	`the human adopts`,
	`the person decides each`,
	`the person's yes`,
	`on their (?:word|yes)\b`,
	`once the person says yes`,
	`only when the user says`,
	`has read .{0,40}said yes`,
	`the person names`,
	`only with them`,
}, "|"))

// personStepsUnderAuto are the steps of abcd's own pages that stay the
// person's while the facilitator is on auto, each found by words of its
// paragraph. Each gives a line the rule accepts, or is asked under a chip the
// rule does not judge.
var personStepsUnderAuto = []struct{ page, at string }{
	{"docs.md", "confirm only on their"},
	{"ahoy.md", "it is never a licence to answer on their behalf"},
	{"ahoy.md", "put each question to the user"},
	{"ahoy.md", "Put that question to the user"},
	{"ahoy.md", "ahoy install --install-tool <tool> --json"},
	{"ahoy.md", "**The house-style question.**"},
	{"ahoy.md", "**The artefact kind.**"},
	{"ahoy.md", "**The status-line offer.**"},
	{"ahoy.md", "A repository with `core.ignoreStat` set"},
	{"ahoy.md", "Each routing question"},
	{"ahoy.md", "The confirmation is the fourth gate"},
	{"ahoy.md", "The setup is `abcd ahoy connect <provider>"},
	{"ahoy.md", "The walkthrough is `abcd ahoy credential <name> --home <home>`"},
	{"ahoy.md", "pass `--yes` only for a worktree the person names"},
	{"build.md", "for each held lane"},
	{"disembark.md", "Widening the scan is the technical facilitator's"},
	{"disembark.md", "**Never add `--replace` on your own.**"},
	{"embargo.md", "A verdict a person recorded stays theirs under auto"},
	{"embargo.md", "A close on `not-abcds` or `public-track` is not granted by auto"},
	{"embargo.md", "The close can still be approved from a session"},
	{"embargo.md", "They can still publish from a session"},
	{"history.md", "**Never run this on the user's behalf.**"},
	{"implement.md", "The person decides each held lane"},
	{"implement.md", "Accept a change only on their word"},
	{"intent.md", "the human confirms"},
	{"intent.md", "The human adopts the routing"},
	{"intent.md", "Read the draft record; summarise it back"},
	{"lab.md", "to run it in a plain terminal"},
	{"lab.md", "Show the candidates"},
	{"lab.md", "Never answer for it yourself"},
	{"launch.md", "do not add `--allow-dirty`"},
	{"library.md", "**Class.** Web content is usually public"},
	{"library.md", "The class is the person's to give"},
	{"mode.md", "In doubt, ask once"},
	{"reserve.md", "Pass `--take-over` only when"},
	{"site.md", "Both remote stages ask before they write"},
	{"update.md", "put to the person, in the session"},
	{"update.md", "**The offer is the person's to answer.**"},
	{"update.md", "It puts only the questions"},
}

// noLineSteps are the paragraphs the cue finds that give no line and name no
// chip the rule leaves alone, each with its reason.
var noLineSteps = []struct{ page, at, why string }{
	{"abcd.md", "The last line of the board's rows", "it reports what the board shows and asks nothing"},
	{"ahoy.md", "**The drain eligibility record offer.**", "abcd asks it only at a terminal"},
	{"ahoy.md", "**An agent tool's own conventions file.**", "abcd asks it only at a terminal"},
	{"capture.md", "Nothing is refused or dropped", "under auto the agent confirms the link itself and asks no one"},
	{"embargo.md", "has read that plan and said yes", "it is the step while the mode is not auto; where auto holds the digest back, the next bullet gives the line"},
	{"embargo.md", "there the approval is the person's to give", "it says whose the approval is and asks nothing; Close and Publish ask for it, each with its line"},
	{"guard.md", "**Never run `allow` yourself.**", "the person runs the command at their own terminal"},
	{"inbox.md", "## Promote one", "the person starts it, so nothing is asked of them"},
	{"intent.md", "An unattended run MAY prepare", "it writes a brief and asks nothing"},
	{"mode.md", "Use `facilitator` when the verdict", "it says which mode to set and asks nothing"},
	{"mode.md", "The person's word that they are away", "it defines the away mode and asks nothing"},
	{"reflect.md", "A thin answer", "the retrospective's questions are the product thinker's"},
	{"session.md", "The page never shows or asks", "these are the words of the web page, not a question an agent asks"},
	{"session.md", "Sign-in goes through a GitHub App alone", "these are the words of the web page, not a question an agent asks"},
	{"update.md", "**The plugin copies are levelled too**", "it says what the flag's yes covers and asks nothing"},
	{"update.md", "a tag the person names", "it says what a named tag records and asks nothing"},
	{"update.md", "To take the update", "it starts the check; the question is put in the step after it"},
	{"update.md", "`plugin-root`", "it says the choice is the person's and names no question"},
}

var (
	onlyYouRe = regexp.MustCompile("`(Only you: [^`]*)`")
	// unjudgedChipRe names a chip the rule does not judge.
	unjudgedChipRe = regexp.MustCompile("`(?:Setup|Product)` chip")
)

// staysThePersons reports whether an agent on auto can ask paragraph's step
// without a refusal: it gives a line the rule accepts, or it is asked only
// under a chip the rule does not judge.
func staysThePersons(paragraph string) bool {
	return acceptedLine(paragraph) || unjudgedChipRe.MatchString(paragraph) && !strings.Contains(paragraph, "`Tech` chip")
}

// acceptedLine reports whether paragraph gives a line the auto-facilitator
// rule itself accepts.
func acceptedLine(paragraph string) bool {
	return slices.ContainsFunc(onlyYouRe.FindAllStringSubmatch(paragraph, -1), func(m []string) bool {
		tab := question.Tab{Header: "Tech Q1", Text: "The material.\n" + m[1] + "\nShall it be done?"}
		fs := question.CheckLimits(question.Fields{Tabs: []question.Tab{tab}}, question.Default,
			question.Addressee{Auto: true, Acts: autonomy.Acts})
		return !slices.ContainsFunc(fs, func(f question.Finding) bool { return f.Rule == question.RuleAutoFacilitator })
	})
}

// paragraphsOf is a command page's paragraphs, each on one line, without the
// generated blocks.
func paragraphsOf(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	generated := false
	var cur []string
	for line := range strings.Lines(string(b) + "\n\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "<!-- generated:"):
			generated = true
		case strings.Contains(line, "<!-- /generated") || strings.Contains(line, "<!-- end generated"):
			generated = false
		case generated:
		case line != "":
			cur = append(cur, line)
		case len(cur) > 0:
			out = append(out, strings.Join(cur, " "))
			cur = nil
		}
	}
	return out
}

// TestCommandPagePersonStepsStayThePersons: abcd's own pages must not send an
// agent into a refusal on auto, so every step one of them keeps for the person
// gives a line the rule itself accepts, or is asked under a chip the rule does
// not judge, unless this file says why it needs neither.
func TestCommandPagePersonStepsStayThePersons(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "commands")
	pages, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatalf("no command pages: %v", err)
	}
	used := make([]bool, len(noLineSteps))
	for _, path := range pages {
		name := filepath.Base(path)
		for _, p := range paragraphsOf(t, path) {
			if !personCueRe.MatchString(p) {
				continue
			}
			listed := false
			for i, s := range noLineSteps {
				if s.page == name && strings.Contains(p, s.at) {
					used[i], listed = true, true
				}
			}
			if !listed && !staysThePersons(p) {
				t.Errorf("commands/%s keeps a step for the person with no line the rule accepts:\n%s", name, p)
			}
		}
	}
	for i, s := range noLineSteps {
		if !used[i] {
			t.Errorf("commands/%s is listed at %q (%s) and keeps no step there", s.page, s.at, s.why)
		}
	}
	for _, step := range personStepsUnderAuto {
		ps := paragraphsOf(t, filepath.Join(dir, step.page))
		found := false
		for i, p := range ps {
			if !strings.Contains(p, step.at) {
				continue
			}
			found = true
			// A step whose words stand in a command block is the paragraph
			// before the block.
			if strings.HasPrefix(p, "```") && i > 0 {
				p = ps[i-1]
			}
			if !staysThePersons(p) {
				t.Errorf("commands/%s: the step at %q gives no line the rule accepts", step.page, step.at)
			}
			break
		}
		if !found {
			t.Errorf("commands/%s has no paragraph holding %q", step.page, step.at)
		}
	}
}
